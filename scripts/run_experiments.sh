#!/usr/bin/env bash
# Run the experiment campaign and build the report.
#
#   scripts/run_experiments.sh                 # full campaign E1–E3, 320 runs (≈ 2.5 h) -> results/latest/
#   PILOT=1 scripts/run_experiments.sh         # 1 rep, short runs (≈ 15 min) -> results/pilot-latest/
#   scripts/run_experiments.sh e2              # only experiments whose file starts with e2
#   OUT=results/e2-run scripts/run_experiments.sh e2   # explicit output directory
#
# Runs are resumable: re-running with the same OUT skips finished runs (stop
# with Ctrl-C at any time). When a campaign is complete:
#   scripts/freeze_results.sh campaign-<date>
#
# A citable campaign (not PILOT) refuses to start on a noisy machine — the
# conditions that disturbed the trial in results/trial-2026-11-26: governor not
# "performance", CPU boost on (speed drifts as the laptop heats up), services
# restarting in a loop, audio/video playing, a busy machine, battery power.
# Each problem is printed with its fix. NOISY_OK=1 runs anyway; the conditions
# are recorded (manifest.json per experiment; other programs' CPU use and the
# cores' frequency per run), and REPORT.md flags unstable runs either way.
#
#   PREFLIGHT_ONLY=1 scripts/run_experiments.sh   # only check the machine (exit 1 if noisy)
#
# Prepare the machine with one command (stops frequency daemons and looping
# services, sets the governor on every CPU, turns boost off, caps the clock so
# the laptop cannot throttle), and undo it afterwards:
#   sudo scripts/prepare_machine.sh  ...  sudo scripts/restore_machine.sh
set -euo pipefail
cd "$(dirname "$0")/.."
source scripts/python.sh

if [[ "${PREFLIGHT_ONLY:-0}" == "1" ]]; then PILOT=0; fi   # check as for a citable campaign, run nothing
cpu=/sys/devices/system/cpu
# Governor and boost of every CPU, not just cpu0 (on 2026-11-28 one CPU was
# found on powersave while cpu0 was on performance).
gov="$(cat "$cpu"/cpu[0-9]*/cpufreq/scaling_governor 2>/dev/null | sort | uniq -c \
       | awk '{printf "%s%s(%d CPUs)", (NR > 1 ? "/" : ""), $2, $1}' || true)"
not_perf=""
for f in "$cpu"/cpu[0-9]*/cpufreq/scaling_governor; do
  [[ -r "$f" ]] || continue
  g="$(<"$f")"
  if [[ "$g" != "performance" ]]; then c="${f#"$cpu"/cpu}"; not_perf+=" cpu${c%%/*}=$g"; fi
done
boost="$(cat "$cpu"/cpufreq/boost 2>/dev/null || true)"
if grep -qsx 1 "$cpu"/cpu[0-9]*/cpufreq/boost; then boost=1; fi   # per-CPU switches (amd-pstate)
if [[ -z "$boost" && -r "$cpu"/intel_pstate/no_turbo ]]; then
  boost=$(( 1 - $(<"$cpu"/intel_pstate/no_turbo) ))
fi
boost="${boost:-unknown}"
# Clock limit: capped when every CPU's scaling_max_freq is below its hardware
# maximum (this laptop throttled to ~2.85 GHz at 100 °C without a cap).
uncapped=0; maxes=""
for d in "$cpu"/cpu[0-9]*/cpufreq; do
  [[ -r "$d/scaling_max_freq" && -r "$d/cpuinfo_max_freq" ]] || continue
  m="$(<"$d/scaling_max_freq")"; maxes+="$m"$'\n'
  if (( m >= $(<"$d/cpuinfo_max_freq") )); then uncapped=1; fi
done
clock="$(printf '%s' "$maxes" | sort -u | awk 'NF {printf "%s%.0f", (NR>1?"/":""), $1/1000}')"
load="$(cut -d' ' -f1 /proc/loadavg)"
ac="$(cat /sys/class/power_supply/A*/online 2>/dev/null | head -1 || true)"
looping="$( { systemctl list-units --state=auto-restart --no-legend --plain 2>/dev/null || true
              systemctl --user list-units --state=auto-restart --no-legend --plain 2>/dev/null || true; } \
            | awk '{print $1}' | tr '\n' ' ')"
looping="${looping% }"
audio=0
if command -v pactl >/dev/null; then audio="$(pactl list sink-inputs short 2>/dev/null | wc -l)"; fi
# Daemons that rewrite governor/EPP/boost behind our back (power-profiles-daemon
# reset cpu11 to powersave right after the governor was set for campaign-2026-11-28).
freqd=""
for u in power-profiles-daemon tuned tlp auto-cpufreq thermald; do
  if systemctl is-active --quiet "$u" 2>/dev/null; then freqd+="${freqd:+ }$u"; fi
done

# A crash-looping service is in state auto-restart only between its runs, so a
# single look can miss it: also compare restart counters over a few seconds.
restart_counts() { # "<unit> <NRestarts>", system units then user units ("user:<unit>")
  { systemctl show '*.service' -p Id -p NRestarts 2>/dev/null || true; echo
    systemctl --user show '*.service' -p Id -p NRestarts 2>/dev/null | sed 's/^Id=/Id=user:/' || true; } \
    | awk -F= '/^Id=/ {id = $2} /^NRestarts=/ {n = $2}
               /^$/ {if (id != "") print id, n; id = ""; n = ""} END {if (id != "") print id, n}' \
    | LC_ALL=C sort
}
if [[ "${PILOT:-0}" != "1" ]]; then
  window="${RESTART_WINDOW:-10}"
  echo "preflight: watching service restarts for ${window} s ..."
  before="$(restart_counts)"
  sleep "$window"
  after="$(restart_counts)"
  restarted="$(LC_ALL=C join <(echo "$before") <(echo "$after") | awk '$3 > $2 {printf "%s%s", sep, $1; sep = " "}')"
  for u in $restarted; do [[ " $looping " == *" ${u#user:} "* ]] || looping+="${looping:+ }$u"; done
fi
echo "preflight: governor=${gov:-unknown} boost=$boost max_clock=${clock:-?}MHz load=$load ac_online=${ac:-unknown} audio_streams=$audio restarting=[${looping}]"

if [[ "${PILOT:-0}" != "1" ]]; then
  problems=()
  if [[ -z "$gov" || -n "$not_perf" ]]; then
    problems+=("CPU governor is not 'performance' on every CPU:${not_perf:- unreadable}.  Fix: sudo scripts/prepare_machine.sh")
  fi
  if [[ "$boost" == "1" ]]; then
    problems+=("CPU boost is on.  Fix: sudo scripts/prepare_machine.sh")
  elif [[ "$boost" != "0" ]]; then
    problems+=("cannot tell whether CPU boost is off ($cpu/cpufreq/boost missing).  Fix: disable turbo/boost for this CPU driver")
  fi
  if [[ -n "$freqd" ]]; then
    problems+=("CPU frequency daemon(s) running: $freqd (they can change the governor during the campaign).  Fix: sudo scripts/prepare_machine.sh")
  fi
  capchoice="$(awk '$1 == "cap" {print $2}' .machine-state 2>/dev/null || true)"
  if [[ "$clock" == */* ]]; then
    problems+=("clock limit differs between CPUs ($clock MHz).  Fix: sudo scripts/prepare_machine.sh")
  elif (( uncapped )) && [[ "$capchoice" == "0" ]]; then
    echo "preflight: clock not capped (prepared with FREQ_CAP_MHZ=0) — throttling is detected per run, not prevented"
  elif (( uncapped )); then
    problems+=("clock not capped (max ${clock:-?} MHz); a hot laptop throttles mid-campaign.  Fix: sudo scripts/prepare_machine.sh  (FREQ_CAP_MHZ=0 for no cap, e.g. to match an earlier uncapped campaign)")
  fi
  if [[ -n "$looping" ]]; then
    problems+=("services restarting in a loop: $looping.  Fix: sudo scripts/prepare_machine.sh  (user units: systemctl --user stop <name>)")
  fi
  if (( audio > 0 )); then
    problems+=("$audio audio/video stream(s) playing.  Fix: stop the media player, close the browser")
  fi
  if awk -v l="$load" 'BEGIN { exit !(l > 2) }'; then
    problems+=("load average $load.  Fix: close other programs and wait a minute")
  fi
  if [[ "$ac" == "0" ]]; then
    problems+=("running on battery.  Fix: plug in AC power")
  fi
  if [[ "${PREFLIGHT_ONLY:-0}" == "1" ]]; then
    if (( ${#problems[@]} )); then printf 'PREFLIGHT: %s\n' "${problems[@]}" >&2; exit 1; fi
    echo "preflight: machine is ready for a citable campaign"
    exit 0
  fi
  if (( ${#problems[@]} )); then
    printf 'PREFLIGHT: %s\n' "${problems[@]}" >&2
    if [[ "${NOISY_OK:-0}" != "1" ]]; then
      echo "Refusing to start a citable campaign. Fix the above, or set NOISY_OK=1 to run anyway." >&2
      exit 1
    fi
    echo "NOISY_OK=1: running anyway." >&2
  fi
  echo "Leave the machine alone until the campaign ends (no browser, media or builds)."
fi

go build -o bin/node ./cmd/node
go build -o bin/runner ./cmd/runner
go build -o bin/verify ./cmd/verify

OUT="${OUT:-results/latest}"
EXTRA=()
if [[ "${PILOT:-0}" == "1" ]]; then
  OUT="${OUT/latest/pilot-latest}"
  EXTRA=(-reps 1 -duration 4s -warmup 1s)
fi

specs=()
if [[ $# -gt 0 ]]; then
  for p in "$@"; do specs+=(experiments/"$p"*.yaml); done
else
  specs=(experiments/e[1-3]_*.yaml)
fi

# Warm-up (discarded): bring the machine to a steady temperature with the real
# load before the first measured run. WARMUP=0 skips it.
if [[ "${PILOT:-0}" != "1" && "${WARMUP:-1}" != "0" ]]; then
  echo "=== warm-up: 18 short runs of e1_topology, discarded (≈ 4 min) ==="
  warm="$(mktemp -d)"
  trap 'rm -rf "$warm"' EXIT
  bin/runner -spec experiments/e1_topology.yaml -out "$warm" -reps 1 -duration 8s -warmup 1s >/dev/null
fi

for spec in "${specs[@]}"; do
  name="$(basename "$spec" .yaml)"
  echo "=== $name ==="
  bin/runner -spec "$spec" -out "$OUT/$name" "${EXTRA[@]}"
done

"$PY" analysis/report.py "$OUT"
echo "Report: $OUT/REPORT.md"
