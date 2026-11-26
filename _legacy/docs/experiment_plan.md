# Experiment Plan — Causal Consistency in Distributed Key-Value Stores

This document defines the evaluation methodology for the research paper. It is designed
to work with the existing `cmd/bench`, `cmd/checker`, and `scripts/run_experiments.sh`
tooling in this repository.

---

## 1. Research goal

**Title (working):** *Evaluating the Performance–Consistency Trade-off in a Multi-Mode
Distributed Key-Value Store*

**Objective:** Measure and compare how three consistency models — **eventual**,
**causal**, and **strong** — affect throughput, latency, convergence time, and
correctness under controlled workloads on a replicated 3-node cluster.

**Positioning:** This is an **empirical systems paper**. The contribution is not a new
consistency protocol, but a **unified implementation and reproducible comparison** of
three guarantees on identical architecture, with causal consistency implemented via HLC
timestamps and a dependency buffer.

---

## 2. Research questions (RQs)

| ID | Question |
|----|----------|
| **RQ1** | How much throughput and latency does **strong consistency** sacrifice compared to **eventual** and **causal** under standard KV workloads? |
| **RQ2** | Does **causal consistency** incur measurably higher cost than **eventual** when dependency tracking and buffering are enabled? |
| **RQ3** | How quickly do replicas **converge** after writes in each mode, and how often do clients observe **stale reads**? |
| **RQ4** | Does **causal mode** preserve **read-your-writes** and **causal ordering** where eventual mode violates them? |
| **RQ5** | How do results change with **read-heavy vs. write-heavy** workloads and with **hot-key (zipfian)** access patterns? |

---

## 3. Hypotheses

| ID | Hypothesis | Expected outcome |
|----|------------|------------------|
| **H1** | Strong mode has **lower throughput** and **higher write latency** than eventual and causal. | Strong waits for quorum acks before returning. |
| **H2** | Causal mode has **slightly lower throughput** than eventual due to dependency metadata and buffer overhead. | Small gap on uniform workloads; larger on dependency-heavy traces. |
| **H3** | Eventual mode has the **fastest writes** but the **highest stale-read rate** on cross-node reads. | Measurable staleness window before convergence. |
| **H4** | Causal mode **eliminates causal anomalies** (read-then-write chains) that eventual allows. | Checker + targeted causal tests pass only in causal mode. |
| **H5** | All modes **eventually converge** to identical state when the system is stable. | Checker reports CONSISTENT within settle window. |

---

## 4. System under test

| Parameter | Value |
|-----------|-------|
| Cluster size | 3 nodes (default), optional 5-node extension |
| Replication | Full replica on every node |
| Transport | gRPC over TCP (insecure) |
| Storage | In-memory |
| Clock | Hybrid Logical Clock per node |
| Modes | `eventual`, `causal`, `strong` |
| Quorum (strong) | ⌊n/2⌋ + 1 (2 of 3 for default cluster) |
| Deployment | Docker Compose (`docker-compose.yml`) or local 3-process cluster |

**Hardware (record for paper):** CPU model, cores, RAM, OS, Go version, Docker version.
Run all experiments on the **same machine** to keep hardware constant.

---

## 5. Independent variables (factors)

| Factor | Levels | Notes |
|--------|--------|-------|
| **Consistency mode** | eventual, causal, strong | Restart cluster per mode |
| **Workload** | A (50/50), B (95/5 read), C (100% read) | YCSB CoreWorkload YAML in `bench/workloads/` |
| **Key distribution** | zipfian (default), uniform (ablation) | Set in workload YAML |
| **Record count** | 1 000 (default), 5 000 (scale) | Vary `record_count` |
| **Operation count** | 10 000 per run (default) | Vary for longer runs |
| **Cluster size** | 3 nodes (required), 5 nodes (optional) | Requires docker-compose extension |
| **RNG seed** | 1, 2, 3, 4, 5 | Five repetitions per configuration |

---

## 6. Dependent variables (metrics)

### 6.1 Performance (from `cmd/bench` → CSV)

| Metric | CSV column | Paper use |
|--------|------------|-----------|
| Throughput | `throughput_ops` | Bar chart by mode |
| Mean latency | `latency_avg_ns` | Table |
| p50 / p95 / p99 latency | `latency_p50_ns`, etc. | Line/box plots |
| Error rate | `errors / operations` | Table |
| Read/write mix | `reads`, `writes` | Verify workload fidelity |

### 6.2 Correctness (from `cmd/checker` and custom tests)

| Metric | How to measure | Paper use |
|--------|----------------|-----------|
| **Convergence time** | Time until checker reports CONSISTENT after benchmark | Table |
| **Convergence success rate** | % of runs where all keys match within settle window | Table |
| **Stale read rate** | % of reads on a non-origin node that return an older value than the latest write | Key result for RQ3 |
| **Causal violation rate** | % of read→write chains where ordering is broken cross-node | Key result for RQ4 |

### 6.3 Strong-mode specific

| Metric | How to measure |
|--------|----------------|
| Quorum failure rate | `errors` in strong mode under simulated peer delay |
| Write latency inflation | p99 write latency strong vs. eventual |

---

## 7. Workloads

| Workload | File | Mix | Purpose |
|----------|------|-----|---------|
| **A — balanced** | `workload_a.yaml` | 50% read, 50% update | Default YCSB Workload A |
| **B — read-heavy** | `workload_b.yaml` | 95% read, 5% update | YCSB Workload B |
| **C — read-only** | `workload_c.yaml` | 100% read | YCSB Workload C (read latest) |
| **Write-heavy** | `workload_write_heavy.yaml` | 10% read, 90% update | Replication stress |
| **Uniform balanced** | `workload_uniform_a.yaml` | 50% read, 50% update, uniform keys | Hot-key ablation |

All zipfian workloads use **ScrambledZipfian** (YCSB CoreWorkload default, θ=0.99).

### Causal-specific micro-workload (manual)

The standard bench driver issues independent reads and writes. For **RQ4**, run a
**read-then-write chain** test separately:

1. Client writes `key_a` on node1.
2. Client reads `key_a` on node1 (records dependency in causal mode).
3. Client writes `key_b` on node1 (depends on read of `key_a`).
4. Immediately read `key_b` on node2 and node3.

**Record:** whether node2/node3 return the new `key_b` value before `key_a` is visible
(eventual violation) vs. correct ordering (causal).

Document results in a table: *anomaly observed (yes/no) by mode*.

---

## 8. Experimental procedure

### Phase 0 — Environment setup (once)

```bash
# Record environment
uname -a
go version
docker --version

# Build
go build -o bin/node ./cmd/node
go build -o bin/bench ./cmd/bench
go build -o bin/checker ./cmd/checker
```

Record machine specs in the paper's **Experimental Setup** section.

### Phase 1 — Performance matrix (RQ1, RQ2, RQ5)

For **each mode** in `{eventual, causal, strong}`:

1. Start a fresh 3-node cluster in that mode.
2. Wait until all ports respond (`scripts/wait_grpc.go`).
3. Run the experiment matrix:

```bash
chmod +x scripts/run_experiments.sh

# Eventual
MODE=eventual ./scripts/run_experiments.sh

# Causal — update docker-compose --mode=causal on all nodes, restart, then:
MODE=causal ./scripts/run_experiments.sh

# Strong — update docker-compose --mode=strong on all nodes, restart, then:
MODE=strong ./scripts/run_experiments.sh
```

This produces:
- `bench/results/paper/summary_eventual.csv`
- `bench/results/paper/summary_causal.csv`
- `bench/results/paper/summary_strong.csv`

Each CSV has **5 seeds × 3 workloads = 15 rows** per mode.

4. Between modes: `docker compose down`, change `--mode`, `docker compose up --build -d`.

### Phase 2 — Staleness measurement (RQ3)

After a single write to `user0` on node1:

1. Poll `Get(user0)` on node2 every 10 ms for up to 5 s.
2. Record **time-to-visible** (latency of replication).
3. Repeat 50 times per mode (different keys).

**Report:** mean, p95 time-to-visible; compare across modes.

### Phase 3 — Causal correctness (RQ4)

Run the read-then-write chain test (Section 7) **30 times** per mode.

**Report:** violation count / 30.

### Phase 4 — Convergence after load (RQ3, H5)

After each benchmark run, the checker already verifies convergence. Additionally:

1. Run workload A (balanced) for 10 000 ops.
2. Immediately run checker with `--settle=10s --key-count=1000`.
3. Record pass/fail and time to CONSISTENT.

### Phase 5 — Ablation studies (strengthens paper)

| Ablation | What to vary | Why |
|----------|--------------|-----|
| **Uniform vs. zipfian keys** | `workload_uniform_a.yaml` vs `workload_a.yaml` | Hot-key contention |
| **Simulated network delay** | `bin/node --peer-delay=5ms` or `PEER_DELAY=5ms docker compose up` | Strong quorum RTT vs causal CPU overhead |
| **Larger record set** | `record_count: 5000`, `operation_count: 50000` | Scale sensitivity |
| **5-node cluster** | Add node4, node5 to docker-compose | Quorum cost at larger n |

### Phase 6 — Failure scenario (optional, high value for reviewers)

Using `tc netem` inside Docker or `iptables` to drop packets between nodes:

1. Run write-heavy workload.
2. Partition one node for 10 s mid-run.
3. Heal partition; measure convergence time and inconsistency window.

*Note: requires manual network tooling; document procedure in paper appendix.*

---

## 9. Repetitions and statistics

| Rule | Value |
|------|-------|
| Repetitions per (mode, workload) | **5** (seeds 1–5) |
| Report | **mean ± 95% confidence interval** |
| Outliers | Discard run if `errors > 1%` of operations; re-run |
| Significance | Paired t-test or Mann–Whitney U between modes (α = 0.05) |

**Post-processing:** aggregate CSV rows with a spreadsheet or short Python/R script:

```python
# Group by mode + workload; compute mean, std, 95% CI for throughput and p99 latency
```

Include the aggregation script in `scripts/aggregate_results.py` (to be added) or
document the spreadsheet formulas.

---

## 10. Figures and tables for the paper

### Required tables

| Table | Content |
|-------|---------|
| **Table 1** | Experimental setup (hardware, cluster, workloads) |
| **Table 2** | Throughput (ops/s) mean ± CI by mode × workload |
| **Table 3** | Write latency p50/p95/p99 (µs) by mode × workload |
| **Table 4** | Staleness: time-to-visible on replica (ms) by mode |
| **Table 5** | Causal anomaly rate (%) by mode |
| **Table 6** | Convergence: checker pass rate and settle time |

### Required figures

| Figure | Type | Content |
|--------|------|---------|
| **Fig. 1** | Architecture | `docs/architecture.png` |
| **Fig. 2** | Bar chart | Throughput by mode (workload A) |
| **Fig. 3** | Grouped bar | p99 latency by mode across workloads A/B/C |
| **Fig. 4** | Line chart | Time-to-visible CDF on replica node |
| **Fig. 5** | Bar chart | Causal violation rate (eventual vs. causal) |

Generate Fig. 2–3 from CSV using `scripts/plot.gnuplot` (extend as needed).

---

## 11. Execution checklist

```
[ ] Phase 0: Record hardware / software versions
[ ] Phase 1a: Run experiments — eventual  (15 runs)
[ ] Phase 1b: Run experiments — causal    (15 runs)
[ ] Phase 1c: Run experiments — strong    (15 runs)
[ ] Phase 2:  Staleness — 50 writes × 3 modes (150 measurements)
[ ] Phase 3:  Causal chains — 30 × 3 modes
[ ] Phase 4:  Convergence after write-heavy load
[ ] Phase 5:  At least one ablation (uniform keys OR 5-node)
[ ] Phase 6:  (Optional) partition experiment
[ ] Aggregate results with CI
[ ] Generate figures
[ ] Write Evaluation section from tables/figures
```

**Estimated wall time:** ~2–4 hours for Phase 1 (45 benchmark runs), plus ~2 hours for
Phases 2–4.

---

## 12. Threats to validity (write in paper)

| Threat | Mitigation |
|--------|------------|
| **Single machine** | All modes run on same hardware; order randomized |
| **In-memory only** | Acknowledge; no disk I/O noise |
| **Small cluster (n=3)** | Report as limitation; optional 5-node ablation |
| **Per-node causal tracking** | Document; not full session causality |
| **No baseline system** | Compare modes against each other; cite COPS/Dynamo in related work |
| **gRPC overhead** | Same stack for all modes — comparison is fair |

---

## 13. Paper outline (where experiments go)

1. **Abstract** — RQ1 answer in one sentence + key numbers
2. **Introduction** — motivation, contributions (unified system + empirical comparison)
3. **Related work** — Dynamo, COPS, Bayou, Spanner, HLC literature
4. **Background** — consistency definitions, HLC
5. **System design** — architecture, modes, buffer (use `docs/` specs)
6. **Implementation** — Go, gRPC, Docker
7. **Evaluation** — this experiment plan (Sections 4–10)
8. **Discussion** — interpret H1–H5, surprises, limitations
9. **Conclusion** — summary + future work (persistence, partitions, session causality)
10. **References**

Target length: **8–10 pages** (IEEE two-column) or **12–15 pages** (single-column report).

---

## 14. Target venues (realistic)

| Venue type | Examples | Fit after this plan |
|------------|----------|---------------------|
| University journal | TU Purwanchal campus journal | Strong |
| National conference (Nepal) | COSNET, etc. | Good with full write-up |
| IEEE student / regional workshop | COMSNETS workshops | Possible |
| International systems conference | ICDCS, Middleware | Needs novelty angle + Phase 6 |

---

## 15. Quick-start commands

```bash
# 1. Start cluster (eventual)
docker compose up --build -d

# 2. Run full matrix for one mode
chmod +x scripts/run_experiments.sh
MODE=eventual ./scripts/run_experiments.sh

# 3. Check convergence
bin/checker --nodes=localhost:50051,localhost:50052,localhost:50053 \
  --key-count=200 --settle=5s

# 4. Plot (after all three modes collected)
gnuplot -f scripts/plot.gnuplot

# 5. Network delay ablation (tests strong vs causal under simulated RTT)
chmod +x scripts/run_network_delay_bench.sh
./scripts/run_network_delay_bench.sh

# 6. CPU profile causal handler during benchmark
chmod +x scripts/profile_causal.sh
./scripts/profile_causal.sh
# Interactive: go tool pprof -http=:8081 bench/results/paper/causal_cpu.prof
```

Change `--mode=` in `docker-compose.yml` for each mode block, or maintain three
compose override files (`docker-compose.causal.yml`, etc.).
