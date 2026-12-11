#!/usr/bin/env bash
# Put this machine into a quiet, fixed-speed state for a citable campaign and
# record what was changed, so that scripts/restore_machine.sh can undo it.
#
#   sudo scripts/prepare_machine.sh                    # clock capped at 2.8 GHz (default)
#   sudo FREQ_CAP_MHZ=0 scripts/prepare_machine.sh     # no cap
#
# 1. Stops daemons that rewrite governor, EPP or boost (power-profiles-daemon
#    switched cpu11 back to powersave after the governor had been set for
#    campaign-2026-11-28) and system services that restart in a loop.
# 2. Sets the governor to performance on every CPU and turns boost off.
# 3. Caps the clock (scaling_max_freq) below the level to which this laptop
#    throttled when hot (≈ 2.8–2.9 GHz at Tctl ≈ 100 °C on 2026-11-28), so that
#    every run of the campaign sees the same frequency.
# 4. Checks the result twice, 5 s apart (a daemon acting late shows up).
#
# Running it again re-applies the settings and keeps the originally saved state.
set -euo pipefail
cpu="${SYSFS_CPU:-/sys/devices/system/cpu}"   # SYSFS_CPU: a fake tree, for testing only
[[ $EUID -eq 0 || "$cpu" != /sys/* ]] || { echo "run as root: sudo $0" >&2; exit 1; }
cd "$(dirname "$0")/.."
state="${MACHINE_STATE:-.machine-state}"
cap_mhz="${FREQ_CAP_MHZ:-2800}"
fresh=0
if [[ ! -e "$state" ]]; then fresh=1; : > "$state"; fi
save() { if (( fresh )); then echo "$*" >> "$state"; fi; }

# 1. daemons and crash-looping services
for u in power-profiles-daemon tuned tlp auto-cpufreq thermald; do
  if systemctl is-active --quiet "$u" 2>/dev/null; then
    systemctl stop "$u"; save "unit $u"; echo "stopped $u"
  fi
done
counts() { systemctl show '*.service' -p Id -p NRestarts 2>/dev/null \
  | awk -F= '/^Id=/ {id = $2} /^NRestarts=/ {print id, $2}' | LC_ALL=C sort; }
before="$(counts)"; sleep 6; after="$(counts)"
looping="$( { LC_ALL=C join <(echo "$before") <(echo "$after") | awk '$3 > $2 {print $1}'
              systemctl list-units --state=auto-restart --no-legend --plain 2>/dev/null | awk '{print $1}'; } | sort -u)"
for u in $looping; do
  systemctl stop "$u"; save "unit $u"; echo "stopped $u (was restarting in a loop)"
done

# 2–3. governor, boost, clock cap
for d in "$cpu"/cpu[0-9]*/cpufreq; do
  n="${d#"$cpu"/}"; n="${n%%/*}"
  save "gov $n $(<"$d/scaling_governor")"
  save "max $n $(<"$d/scaling_max_freq")"
done
if [[ -w "$cpu/cpufreq/boost" ]]; then
  save "boost $(<"$cpu/cpufreq/boost")"
  echo 0 > "$cpu/cpufreq/boost"
elif [[ -w "$cpu/intel_pstate/no_turbo" ]]; then
  save "no_turbo $(<"$cpu/intel_pstate/no_turbo")"
  echo 1 > "$cpu/intel_pstate/no_turbo"
fi
for d in "$cpu"/cpu[0-9]*/cpufreq; do
  echo performance > "$d/scaling_governor"
  if [[ -w "$d/boost" ]]; then echo 0 > "$d/boost" 2>/dev/null || true; fi
  if (( cap_mhz > 0 )); then
    echo $(( cap_mhz * 1000 )) > "$d/scaling_max_freq"
  else
    cat "$d/cpuinfo_max_freq" > "$d/scaling_max_freq"
  fi
done

# 4. check
check() {
  local bad=0 g m
  g="$(cat "$cpu"/cpu[0-9]*/cpufreq/scaling_governor | sort | uniq -c | awk '{printf "%s%s:%d", (NR>1?" ":""), $2, $1}')"
  m="$(cat "$cpu"/cpu[0-9]*/cpufreq/scaling_max_freq | sort -u | awk '{printf "%s%.0f", (NR>1?"/":""), $1/1000}')"
  [[ "$g" == performance:* && "$g" != *" "* ]] || bad=1
  if grep -qsx 1 "$cpu"/cpufreq/boost "$cpu"/cpu[0-9]*/cpufreq/boost; then bad=1; fi
  echo "  governors: $g   max clock: $m MHz   boost: $(cat "$cpu"/cpufreq/boost 2>/dev/null || echo n/a)"
  return $bad
}
echo "check:"; check || { echo "FAILED: settings did not apply" >&2; exit 1; }
sleep 5
echo "check after 5 s:"; check || { echo "FAILED: something changed the settings again — find the daemon (journalctl -n 50)" >&2; exit 1; }
sed -i '/^cap /d' "$state"; echo "cap $cap_mhz" >> "$state"   # the choice, for the preflight
chown --reference=. "$state" 2>/dev/null || true
echo "Prepared (saved state in $state). Now: close the browser and media, then run"
echo "  scripts/run_experiments.sh"
echo "and afterwards: sudo scripts/restore_machine.sh"
