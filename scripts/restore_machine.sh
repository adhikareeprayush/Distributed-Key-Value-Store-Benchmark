#!/usr/bin/env bash
# Undo scripts/prepare_machine.sh: restore every CPU's governor and clock limit,
# boost, and start the services it stopped.
#
#   sudo scripts/restore_machine.sh
set -euo pipefail
cpu="${SYSFS_CPU:-/sys/devices/system/cpu}"   # SYSFS_CPU: a fake tree, for testing only
[[ $EUID -eq 0 || "$cpu" != /sys/* ]] || { echo "run as root: sudo $0" >&2; exit 1; }
cd "$(dirname "$0")/.."
state="${MACHINE_STATE:-.machine-state}"
[[ -f "$state" ]] || { echo "nothing to restore ($state not found)" >&2; exit 1; }

while read -r kind a b; do
  case "$kind" in
    boost)    echo "$a" > "$cpu/cpufreq/boost" ;;
    no_turbo) echo "$a" > "$cpu/intel_pstate/no_turbo" ;;
  esac
done < "$state"
while read -r kind a b; do
  case "$kind" in
    max) echo "$b" > "$cpu/$a/cpufreq/scaling_max_freq" ;;
    gov) echo "$b" > "$cpu/$a/cpufreq/scaling_governor" ;;
  esac
done < "$state"
while read -r kind a b; do
  if [[ "$kind" == unit ]]; then systemctl start "$a" && echo "started $a"; fi
done < "$state"
rm -f "$state"
echo "restored: governors $(cat "$cpu"/cpu[0-9]*/cpufreq/scaling_governor | sort | uniq -c | awk '{printf "%s%s:%d", (NR>1?" ":""), $2, $1}'), boost $(cat "$cpu"/cpufreq/boost 2>/dev/null || echo n/a)"
