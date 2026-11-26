#!/usr/bin/env bash
# End-to-end check: unit + integration tests, then one short verified run per
# mode through the real runner (process cluster, emulated 2 ms links). Fails if
# strong mode is not linearizable or causal mode shows a causal violation.
set -euo pipefail
cd "$(dirname "$0")/.."

go vet ./...
go test ./... -count=1
go build -o bin/node ./cmd/node
go build -o bin/runner ./cmd/runner

out="$(mktemp -d)"
trap 'rm -rf "$out"' EXIT
bin/runner -spec experiments/e0_smoke.yaml -out "$out/e0"

python3 - "$out/e0/runs.csv" <<'PY'
import csv, sys
rows = {r["mode"]: r for r in csv.DictReader(open(sys.argv[1]))}
fail = []
for m, r in rows.items():
    if r["error"]:
        fail.append(f"{m}: run error {r['error']}")
if rows["strong"]["linearizable"] != "true":
    fail.append("strong mode history is not linearizable")
if int(rows["causal"]["causal_violations"] or 0) != 0:
    fail.append("causal mode has causal violations")
for m, r in rows.items():
    print(f"{m:9s} tput={float(r['throughput']):8.0f} ops/s  lin={r['linearizable']:5s} causal-viol={r['causal_violations']}")
if fail:
    sys.exit("E2E FAILED: " + "; ".join(fail))
print("E2E PASSED")
PY
