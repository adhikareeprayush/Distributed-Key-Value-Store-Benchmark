#!/usr/bin/env bash
# Run the experiment campaign and build the report.
#
#   scripts/run_experiments.sh                 # full campaign E1–E7 (≈ 8.5 h) -> results/latest/
#   PILOT=1 scripts/run_experiments.sh         # 1 rep, short runs (≈ 40 min) -> results/pilot-latest/
#   scripts/run_experiments.sh e8              # only experiments whose file starts with e8
#   OUT=results/e8-run scripts/run_experiments.sh e8   # explicit output directory
#
# Runs are resumable: re-running with the same OUT skips finished runs. Keep the
# machine otherwise idle and on AC power while it runs (frequency scaling and
# thermal throttling add noise). When a campaign is complete, freeze it:
#   scripts/freeze_results.sh campaign-<date>
set -euo pipefail
cd "$(dirname "$0")/.."

go build -o bin/node ./cmd/node
go build -o bin/runner ./cmd/runner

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
  specs=(experiments/e[1-7]_*.yaml)
fi

for spec in "${specs[@]}"; do
  name="$(basename "$spec" .yaml)"
  echo "=== $name ==="
  bin/runner -spec "$spec" -out "$OUT/$name" "${EXTRA[@]}"
done

python3 analysis/report.py "$OUT"
echo "Report: $OUT/REPORT.md"
