# TriConsist — when is causal consistency free?

A replicated in-memory key-value store in Go in which an **eventual** and a **causal**
replication protocol share one storage layer, one gRPC transport, one client API, one
YCSB-style driver and one emulated network, built to answer one question: *when does causal
consistency cost anything?*

| Mode | Protocol | Guarantee |
|---|---|---|
| `eventual` | write locally, stream to peers asynchronously (FIFO), last-writer-wins on HLC versions | eventual consistency |
| `causal` | per-client causal context, dependency vectors, causal delivery buffer, wait for moving clients | causal+ |

Findings the experiments test (numbers in `results/<campaign>/REPORT.md`):

1. With **sticky clients**, causal consistency costs a few percent of throughput — and updates
   wait for dependencies **only if the delay matrix violates the triangle inequality** (some
   direct link slower than a two-hop path), however large the delays are.
2. How many updates then wait is **predicted without fitted parameters** by replaying each
   run's history with the configured delays (`internal/predict`), and bounded by the share of
   origin–destination pairs that violate the inequality.
3. **Moving clients** wait about one link delay per switch; the cost depends on how often they
   switch (≈ `C / (L0 + d̄/n)`), and is small unless they switch every few hundred operations or
   more often.
4. The **complete history of every run** is checked for causal consistency and session
   guarantees; eventual mode is the negative control.

Major project, BCT, IOE Purwanchal Campus — Prayush Adhikari, Rajesh Thapa, Riva Koirala,
Sagar Mainali. Plan and scope: [docs/RESEARCH_PLAN.md](docs/RESEARCH_PLAN.md); design:
[docs/DESIGN.md](docs/DESIGN.md); response to the review:
[docs/REVIEW_RESPONSE.md](docs/REVIEW_RESPONSE.md). The earlier three-mode version (with a
strong ABD mode and experiments E1–E8) is git tag `pre-refocus`.

## Quick start

Requirements: Go ≥ 1.25, Linux (for `taskset` core pinning), Python 3 with numpy, scipy,
pandas and matplotlib (the scripts find a suitable `python3`, or set `PYTHON=`).

```bash
go test ./...                 # unit, integration, consistency and replay tests
scripts/e2e_test.sh           # + the smoke experiment through the real runner (~2 min)
```

Run the campaign (320 runs, ≈ 2.5 h) and update the report and the paper:

```bash
sudo scripts/prepare_machine.sh                 # governor, boost off, clock cap, stop daemons
scripts/run_experiments.sh                      # -> results/latest/ (resumable); refuses a noisy machine
sudo scripts/restore_machine.sh                 # undo the machine settings
scripts/freeze_results.sh campaign-$(date +%F)  # freeze, checksums, archive + source snapshot
scripts/publish.sh results/campaign-<date>        # figures, tables, numbers -> report + paper
```

`prepare_machine.sh` stops daemons that change CPU settings (power-profiles-daemon, tuned, …) and
services that restart in a loop, sets the `performance` governor on every CPU, turns boost off
and caps the clock at 2.8 GHz (`FREQ_CAP_MHZ`) so a hot laptop cannot throttle mid-campaign; it
saves what it changed for `restore_machine.sh`. `run_experiments.sh` refuses to start a citable
campaign if any of that is not in place, or audio/video is playing, the load average is above 2
or the machine is on battery (`NOISY_OK=1` overrides). It warms the machine up with 18
discarded runs; every run records other programs' CPU use, the governors of all CPUs, the clock
limit, the cores' frequency and the peak temperature, and `REPORT.md` flags unstable or
throttled runs. Leave the machine alone while it runs.

`PILOT=1 scripts/run_experiments.sh` runs 1 repetition of short runs (≈ 15 min) into
`results/pilot-latest/` to test the pipeline; pilot numbers are not citable and the
documents show a red banner while they contain them.

## Experiments

| Spec | Question | Factors | Runs |
|---|---|---|---|
| `e1_topology` | sticky-client cost; delay size vs triangle inequality | mode × {uniform 10 ms, geo3 34/37/62 ms, asym6} × workload {B, A, W} | 90 |
| `e2_triangle` | the threshold, and the prediction | mode × slow-link factor k ∈ {1 … 6} (link 1–3 = k × 10 ms) | 90 |
| `e3_switching` | cost of moving clients vs how often they move | mode × {uniform, geo3} × switch every n ∈ {1, 4, 16, 64, 256, 1024, never} | 140 |
| `e0_smoke` | pipeline check | mode × {sticky, switch every 16} on asym6 | 4 |

## Repository layout

| Path | Contents |
|---|---|
| `cmd/node` | replica process (`--id --mode --cluster --admin --delay --jitter --link-delay`) |
| `cmd/runner` | experiment runner: spec → randomized runs → process clusters → checked + replayed results |
| `cmd/verify` | re-check a saved history |
| `internal/hlc` | hybrid logical clock with node-id tie-breaker |
| `internal/store` | sharded last-writer-wins store |
| `internal/replication` | eventual and causal protocols, reliable FIFO outbox |
| `internal/buffer` | causal delivery buffer (version vector, per-origin queues) |
| `internal/server` | replica wiring, gRPC services, admin HTTP |
| `internal/netem` | user-space link emulation (per-link one-way delay) |
| `internal/client` | client library: sessions, causal context, `Move` |
| `internal/history`, `internal/verify` | operation histories and consistency checkers |
| `internal/predict` | replay of a history through the buffer rules; triangle ceiling |
| `internal/metrics`, `internal/cluster`, `internal/runner` | histograms and counters; in-process test cluster; campaign execution |
| `bench/` | YCSB generators, workloads (A, B, W), closed-loop driver with switching |
| `experiments/` | experiment specs |
| `analysis/report.py` | statistics, figures, tables, `numbers.tex` (every number in the documents), `REPORT.md` |
| `latex-project-report/` | final report (IOE format); `tables/`, `Graphics/results/`, `numbers.tex` are generated |
| `paper/` | paper draft (IEEE); `generated/` is written by `report.py --publish` |
| `results/` | `archives/` (frozen campaigns + source snapshots, incl. the October three-mode data); campaigns; `trial-2026-11-26/` (full campaign on a noisy machine, not citable) |
| `docs/` | plan, design, review response, mid-term report |

## Results layout

Each frozen campaign `results/<name>/` holds `CAMPAIGN.md` (environment, code version),
`REPORT.md`, `figures/`, `tables/`, `numbers.tex`, and per experiment `runs.csv` (one row per
run), `manifest.json`, `spec.yaml` and `runs/<id>/summary.json` (all metrics, the check
report and the replay prediction); E2's first repetition also keeps `history.jsonl.gz`.
`SHA256SUMS` covers every file. Git tracks the small files; per-run directories, archives,
`results/latest/` and pilots are ignored.

## Testing

| Test | What it shows |
|---|---|
| `internal/hlc` | HLC rules incl. the receive case fixed after the mid-term; property test with clock skew |
| `internal/store` | LWW convergence under any delivery order; node-id tie-break |
| `internal/buffer` | causal delivery: holds, FIFO per origin, transitive chains; randomized causal-closure test |
| `internal/netem` | RTT = 2 × one-way delay; ordering under jitter |
| `internal/cluster` | replication, deletes and convergence; the causal anomaly in eventual but not causal mode on a triangle-violating topology; read-your-writes for a moving client; `Move` |
| `internal/verify` | every checker on hand-built anomalous histories; end to end: causal histories clean, eventual not |
| `internal/predict` | ceiling; overtaking on both sides of the threshold; head-of-line blocking; session wait after a move |
| `bench` | YCSB Zipf generator; driver end to end in both modes with switching clients |
| `internal/runner` | every spec expands; topologies (geo3 satisfies the triangle inequality); mode validation |
