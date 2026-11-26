# TriConsist — eventual, causal and strong consistency on one stack

A replicated in-memory key-value store in Go in which three consistency protocols share
one storage layer, one gRPC transport, one client API and one YCSB-style driver:

| Mode | Protocol | Guarantee |
|---|---|---|
| `eventual` | write locally, stream to peers asynchronously, last-writer-wins on HLC versions | eventual consistency |
| `causal` | per-client causal context, dependency vectors, causal delivery buffer | causal+ (causal + convergence) |
| `strong` | multi-writer ABD: quorum writes (2 round trips), quorum reads with write-back | linearizability |

Every benchmark run records the client history and **checks it** for linearizability
(Porcupine), causal consistency, session guarantees and staleness, so each performance
number comes with the guarantee that was actually delivered.

Major project, BCT, IOE Purwanchal Campus — Prayush Adhikari, Rajesh Thapa, Riva Koirala,
Sagar Mainali.

- **Plan, literature position, experiments, venues, schedule:** [docs/RESEARCH_PLAN.md](docs/RESEARCH_PLAN.md)
- **Protocol and measurement design:** [docs/DESIGN.md](docs/DESIGN.md)
- **What changed since the mid-term and why:** [docs/RESEARCH_PLAN.md §2](docs/RESEARCH_PLAN.md) and [_legacy/README.md](_legacy/README.md)

## Quick start

Requirements: Go ≥ 1.25, Linux (for `taskset` core pinning), Python 3 with numpy, scipy,
pandas and matplotlib for the analysis.

```bash
go test ./...                       # unit, integration and end-to-end consistency tests
scripts/e2e_test.sh                 # + one verified run per mode through the real runner

go build -o bin/node ./cmd/node && go build -o bin/runner ./cmd/runner
bin/runner -spec experiments/e0_smoke.yaml    # 3 short runs, results/e0_smoke/
```

Run the experiment campaign and build the report (figures, LaTeX/Markdown tables,
`REPORT.md`):

```bash
PILOT=1 scripts/run_experiments.sh   # 1 repetition, short runs (~40 min) -> results/pilot-latest/
scripts/run_experiments.sh           # full campaign E1–E7 (~8.5 h)     -> results/latest/
scripts/run_experiments.sh e8        # selected experiments only; runs are resumable
scripts/freeze_results.sh campaign-<date>   # freeze results/latest, checksums, archives
python3 analysis/report.py results/campaign-2026-10-06   # rebuild figures/tables/REPORT.md
```

**Current results:** `results/campaign-2026-10-06/` (E1–E7, 1 080 runs) — start with its
`REPORT.md` and `CAMPAIGN.md`; summary in [docs/RESEARCH_PLAN.md §11](docs/RESEARCH_PLAN.md).

Before a full campaign: plug in AC power, close other programs, and if possible set the
CPU governor to `performance` (`sudo cpupower frequency-set -g performance`); the governor
is recorded in each campaign's `manifest.json`.

### Manual cluster

```bash
# three local replicas (or: MODE=causal DELAY=5ms docker compose up --build -d)
for i in 1 2 3; do
  bin/node --id=$i --mode=causal --delay=5ms --admin=localhost:6005$i \
    --cluster=1=localhost:50051,2=localhost:50052,3=localhost:50053 &
done
go build -o bin/bench ./cmd/bench && bin/bench -mode=causal -threads=16 -duration=10s -verify
go build -o bin/checker ./cmd/checker && bin/checker -admins=localhost:60051,localhost:60052,localhost:60053
curl -s localhost:60051/metrics | head            # replica metrics
curl -s -X POST 'localhost:60053/partition?peers=1,2'   # isolate replica 3 (needs --netem or a delay)
```

## Repository layout

| Path | Contents |
|---|---|
| `cmd/node` | replica process (`--id --mode --cluster --admin --delay --jitter --link-delay --netem --clock-skew`) |
| `cmd/runner` | experiment runner: spec → randomized runs → process clusters → results |
| `cmd/bench`, `cmd/verify`, `cmd/checker` | manual load generator, history checker, convergence checker |
| `internal/hlc` | hybrid logical clock with node-id tie-breaker |
| `internal/store` | sharded last-writer-wins store |
| `internal/replication` | eventual / causal / ABD protocols, reliable FIFO outbox |
| `internal/buffer` | causal delivery buffer (version vector, per-origin queues) |
| `internal/server` | replica wiring, gRPC services, admin HTTP |
| `internal/netem` | user-space link emulation (delay, jitter, partitions) |
| `internal/client` | client library: sessions, affinity, causal context |
| `internal/history`, `internal/verify` | operation histories and consistency checkers |
| `internal/metrics` | HDR-style histograms, per-replica counters |
| `internal/cluster` | in-process cluster for tests |
| `internal/runner` | campaign execution, manifest, `runs.csv` |
| `bench/` | YCSB generators, workloads (`bench/workloads/*.yaml`), driver |
| `experiments/` | experiment specs E0 (smoke) – E8 |
| `analysis/` | statistics, figures, tables, report |
| `docs/` | research plan, design, final-report outline; `docs/reference/` holds the mid-term report |
| `paper/` | paper draft (`main.tex`) and verified references (`references.bib`) |
| `scripts/` | `run_experiments.sh`, `freeze_results.sh`, `e2e_test.sh` |
| `results/` | frozen campaigns, pilots and archives (see below) |
| `proto/` | gRPC definitions (regenerate: `protoc --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative proto/*/*.proto`) |
| `_legacy/` | mid-term code, scripts, docs and results (ignored by Go) |

## Results layout

Each campaign lives in its own frozen directory `results/<name>/`:

| Path | Contents |
|---|---|
| `CAMPAIGN.md`, `NOTES.md` | when it ran, environment, code version, anything unusual |
| `REPORT.md`, `figures/` (PDF + PNG), `tables/` (Markdown + LaTeX) | generated by `analysis/report.py` |
| `<experiment>/runs.csv` | one row per run, ~80 columns |
| `<experiment>/manifest.json`, `spec.yaml` | machine, kernel, Go, governor, git commit; the spec used |
| `<experiment>/runs/<id>/` | `summary.json` (all metrics and histograms), node logs; E4 also `history.jsonl.gz` and a Porcupine visualisation of a non-linearizable key |
| `SHA256SUMS` | checksums of every file |

`results/archives/<name>.tar.gz` holds the complete campaign (raw data included) and
`<name>-source.tar.gz` the exact source tree that produced it — upload both to Zenodo for a
citable DOI. Git tracks the small files of frozen campaigns; per-run directories, archives,
`results/latest/` and pilots are ignored.

## Testing

| Test | What it shows |
|---|---|
| `internal/hlc` | HLC rules incl. the receive case fixed after the mid-term; property test with clock skew |
| `internal/store` | LWW convergence under any delivery order; node-id tie-break |
| `internal/buffer` | causal delivery: holds, FIFO per origin, transitive chains; randomized causal-closure test |
| `internal/netem` | RTT = 2 × one-way delay; ordering under jitter; partitions hold then deliver |
| `internal/cluster` | per-mode behaviour on a live cluster: deletes, stale reads only in weak modes, the causal anomaly in eventual but not causal, read-your-writes across replicas, partition availability, convergence after heal |
| `internal/verify` | every checker on hand-built anomalous histories; end-to-end: strong histories linearizable, causal histories free of causal violations, eventual histories not |
| `bench` | YCSB Zipf generator matches Zipf's law and the YCSB constant; driver end-to-end in every mode |
| `internal/runner` | every experiment spec expands; topologies; partition specs |
