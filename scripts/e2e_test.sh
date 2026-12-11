#!/usr/bin/env bash
# End-to-end check: unit + integration tests, then the smoke experiment through
# the real runner (process cluster, triangle-violating 2/12 ms links, sticky and
# moving clients). Fails if a causal history has a causal or session violation,
# if eventual mode shows no anomaly at all (the checkers would not be
# discriminating), or if any history was not checked in full.
set -euo pipefail
cd "$(dirname "$0")/.."
source scripts/python.sh

go vet ./...
go test ./... -count=1
go build -o bin/node ./cmd/node
go build -o bin/runner ./cmd/runner

out="$(mktemp -d)"
trap 'rm -rf "$out"' EXIT
bin/runner -spec experiments/e0_smoke.yaml -out "$out/e0"

"$PY" - "$out/e0/runs.csv" <<'PY'
import csv, sys
rows = list(csv.DictReader(open(sys.argv[1])))
fail = []
n = lambda r, k: int(float(r[k] or 0))
for r in rows:
    tag = f"{r['mode']}/switch={r['switch_every']}"
    if r["error"]:
        fail.append(f"{tag}: run error {r['error']}")
    if r["history_truncated"] != "false":
        fail.append(f"{tag}: history not checked in full")
    if r["mode"] == "causal" and n(r, "causal_violations") + n(r, "ryw_violations") + n(r, "mr_violations"):
        fail.append(f"{tag}: causal mode has causal or session violations")
    print(f"{tag:20s} tput={float(r['throughput']):8.0f} ops/s  checked={r['verified_ops']:>7s}  "
          f"causal-viol={r['causal_violations']:>5s}  ryw={r['ryw_violations']:>4s}  mr={r['mr_violations']:>4s}  "
          f"buffered={r['buffered_fraction'] or '-':>8s}  predicted-held={r['predicted_held'] or '-'}")
ev = [r for r in rows if r["mode"] == "eventual"]
if sum(n(r, "causal_violations") + n(r, "ryw_violations") + n(r, "mr_violations") for r in ev) == 0:
    fail.append("eventual mode showed no anomaly: checkers not discriminating")
if fail:
    sys.exit("E2E FAILED: " + "; ".join(fail))
print("E2E PASSED")
PY
