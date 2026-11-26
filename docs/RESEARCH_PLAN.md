# TriConsist — Research & Completion Plan

*Major project, BCT, IOE Purwanchal Campus — plan prepared 2026-10-05.*
*Audience: the project team (Prayush, Rajesh, Riva, Sagar) and supervisor.*

This document is the single source of truth for finishing the project: what was wrong,
what the research says we can and cannot claim, the final system design, the experiments,
the exact figures/tables to produce, where to publish, and the schedule. Section 10 tracks
implementation status.

---

## 0. Summary — what changes after the mid-term

1. **The mid-term implementation had validity bugs that invalidate its numbers.** "Strong"
   mode was not strong (reads were local), causal mode was not causal (dependencies were
   tracked per node, not per client), the HLC receive rule was wrong, and the "Zipfian"
   generator was effectively uniform. The surprising mid-term finding ("strong beats causal")
   was an artefact of these bugs plus a single-threaded client. All are now fixed (§2).
2. **The mid-term novelty claim is false as worded.** Pileus (SOSP'13) and Quelea (PLDI'15)
   already benchmark eventual, causal and strong side by side in one system. A narrower,
   defensible contribution remains and is stronger: *distinct* protocols on one stack, with
   **every benchmark run machine-verified** against each consistency model (§3).
3. **Methodology upgraded to publication standard**: multi-client closed-loop load over all
   replicas, emulated WAN links (both directions, FIFO, jitter, partitions), correct YCSB
   generators, warm-up exclusion, ≥5 randomized repetitions with confidence intervals, and
   history-based correctness checking (linearizability, causal, session, staleness) (§5).
4. **Seven experiments (E1–E7)** answer six research questions; each has a fixed spec file,
   one command to run, and generated figures/tables (§6–§7).
5. **The full campaign (1 080 runs, 2026-10-06) confirms H1–H4 with strong statistics** and
   produced a candidate novel finding: causal buffering and eventual-mode causal anomalies
   occur only when link delays violate the triangle inequality; migrating clients are causal
   consistency's main cost (§11). E8 confirmed the threshold at exactly the triangle
   inequality (k = 2); the literature check shows the mechanism is classical in causal multicast,
   so the contribution is stating and measuring it for causal key-value stores (§3.4).
6. **Publication path**: COMSNETS 2027 Graduate Forum (Nov 2026) → PaPoC 2027 at EuroSys
   (≈ late Jan 2027) → journal or ICDCN 2028 full paper; local IEEE/IOE venues as safety (§8).

---

## 1. Project in one paragraph

We built a replicated in-memory key-value store in Go in which three consistency protocols —
**eventual** (async multi-master, last-writer-wins on Hybrid Logical Clock timestamps),
**causal** (HLC-stamped updates carrying per-client dependency vectors, delivered through a
causal buffer; CausalSpartan/Cure-style for full replication), and **strong** (multi-writer
ABD majority-quorum register: linearizable) — share one storage layer, one gRPC transport,
one client API and one YCSB-style driver. We measure what each step up the consistency
spectrum costs (latency, throughput, messages, metadata, CPU, availability) under identical,
emulated network conditions, and we **verify every run's history** to show which guarantee
was actually delivered and which anomalies the weaker modes exhibit.

---

## 2. Audit of the mid-term system (evidence and fixes)

| # | Problem (mid-term code) | Evidence | Consequence | Fix (now implemented) |
|---|---|---|---|---|
| A1 | **Strong mode read locally**; writes waited for all peers then wrote locally with an unconditional `Put` | `internal/server/node.go` (old) `Get` read `n.Store` directly | Not linearizable: a read after a completed write could miss it (W=2, R=1, R+W = N). Local `Put` after quorum could overwrite a newer replicated value → **replica divergence** | Multi-writer **ABD**: two-phase quorum writes, quorum reads with write-back; returns at the first majority. Verified linearizable by Porcupine (`internal/verify/e2e_test.go`) |
| A2 | **Causal dependencies tracked per node, not per client**; every read by any client was appended to one global list, cleared by any client's write; session order (own writes) not tracked | old `ReadTracker` in `internal/server/node.go` | Causal violations possible (a client's read cleared by another's write); unbounded dependency growth on read-heavy workloads (Workload C grew the list forever) — the real cause of causal's lower mid-term throughput | **Per-client causal context** (dependency vector, one HLC entry per origin replica) in the client library; per-origin FIFO streams; causal buffer applies an update only when the local version vector covers its dependencies; replicas make migrated clients wait for their causal past |
| A3 | **HLC `Receive` wrong** when `l == l_m`: used `c+1` instead of `max(c, c_m)+1` | Unit test reproduces: receive of `(L,5)` at `(L,0)` returned `(L,1)` — *earlier than the message* | Violates the HLC guarantee e→f ⇒ ts(e) < ts(f); can make LWW drop a causally later write → divergence | Exact Kulkarni et al. rule; property test over 20 000 random events with clock skew (`internal/hlc/hlc_test.go`) |
| A4 | **LWW ties** not broken; equal `(l,c)` on two nodes kept different values | `Apply` rejected `<=` | Possible permanent divergence | Timestamp = `(l, c, node-id)`, a strict total order (`internal/store`) |
| A5 | **"Zipfian θ=0.99" was ~uniform**: `n·u^(1/θ)` | Hottest key got **0.11 %** of requests (uniform = 0.10 %; YCSB scrambled zipfian ≈ 3.8 %) | Mid-term "zipfian" results were uniform-key results | Exact YCSB `ZipfianGenerator` (Gray et al. SIGMOD'94) and `ScrambledZipfianGenerator` (`bench/generator.go`, tests vs Zipf's law and the YCSB ζ constant) |
| A6 | **One client thread, one target node** | `cmd/bench` | Throughput = 1/latency; all writes originated at node 1; no cross-replica reads, so replication effects (staleness, causal anomalies) were invisible | N closed-loop sessions spread over all replicas, sticky or random (load-balancer) affinity, warm-up excluded |
| A7 | **Network delay only on one direction of replication** (`time.Sleep` before send); quorum replies and client traffic undelayed | `sleepBeforeReplicate` | Strong-mode RTT under-estimated; not a network model | User-space link emulator under gRPC: one-way delay + jitter in both directions, in-order (TCP-like), per-link matrix, partitions (`internal/netem`) |
| A8 | Fire-and-forget goroutine per replicated write; no retry | `EventualHandler.OnWrite` | Lost updates never repaired → eventual consistency not guaranteed after failures | Per-peer FIFO outbox with batching, cumulative acks, reconnect + retransmit, receiver dedup (`internal/replication/outbox.go`) |
| A9 | Causal-ordering test found 0 violations in **every** mode | mid-term Table 5.7 | Test not discriminating | Discriminating tests: eventual shows the anomaly 5/5 times under asymmetric links, causal 0/5 (`internal/cluster/cluster_test.go`); plus full history checking |
| A10 | Report errors: "Workload C = read latest" (that is YCSB **D**; C is read-only zipfian); Ferreira et al. described as comparing levels *across* engines (they compare levels *within* each engine) | mid-term §5.2, §1.2 | Reviewer-visible factual errors | Corrected in this plan; fix in final report |

**What to say about the mid-term numbers in the final report:** present them as preliminary
results from a prototype whose audit (Table above) revealed four protocol bugs and three
methodology flaws; explain each and show the corrected results. Honest audit + correction is
a strength in a defence, not a weakness.

---

## 3. Literature position and the defensible contribution

### 3.1 What prior work already does (verified, see §12 references)

| Work | Levels in one system | Shared codebase | Side-by-side benchmark | Per-run history check |
|---|---|---|---|---|
| Pileus (Terry et al., SOSP'13) [1] | strong, causal, bounded, RMW, monotonic, eventual | yes — one primary-backup scheme; levels differ only in which replica serves a read | **yes** (YCSB, per-level Get latency) | no |
| Quelea (Sivaramakrishnan et al., PLDI'15) [2] | EC, CC, SC per operation | yes — shim over Cassandra; SC via leases | **yes** (latency vs throughput) | no |
| Paxi (Ailijiang et al., SIGMOD'19) [3] | ABD, Dynamo-style, Paxos family (Go) | yes | strong protocols only | **linearizability** only |
| DKVF [15], Cure [6], Anna [5], Bolt-on [7], TCCStore [16] | eventual vs causal | yes | yes | no |
| UniStore [4], Indigo [13], RedBlue [11], PoR [12] | causal vs strong | yes | yes | no |
| ChainReaction [14] | causal+, eventual, linearizable | **no** (different engines) | yes | no |
| MongoDB [9][10] | causal sessions (HLC cluster time), majority/linearizable reads | yes | no three-way benchmark | no |
| Ferreira et al. 2025 [17] | weak vs strong within Cassandra, MongoDB, Redis | per engine | yes | no |
| Hu et al. [29], Zennou et al. [28], Ouyang et al. [27], Jepsen/Elle [26] | — | — | **no performance comparison** | yes |

### 3.2 Verdict on the mid-term gap claim

*"No prior study combines a single codebase with all three tiers benchmarked side by side"*
is **false** (Pileus, Quelea). So are "first controlled YCSB comparison isolating the
consistency mechanism", "first HLC-based causal store" (CausalSpartan, MongoDB), "first to
measure buffer/visibility delay" (GentleRain/Cure lineage), and "first linearizability check
in a benchmark harness" (Paxi). **Do not use any of these sentences again.**

### 3.3 Revised gap statement (use this wording)

> Prior systems expose several consistency levels over **one** replication scheme (Pileus:
> primary-backup with level-dependent read routing; Quelea: a shim over Cassandra), or compare
> only two tiers in one codebase (DKVF, Cure, Anna: eventual vs causal; UniStore, Indigo:
> causal vs strong). Testbeds such as Paxi check linearizability but implement no causal
> protocol. To our knowledge, no study benchmarks **distinct** eventual, causal-delivery and
> quorum-linearizable **replication protocols** over a shared stack while **verifying every
> run** against each consistency model.

### 3.4 Contributions (paper and report)

1. **Controlled multi-protocol testbed** (open source): LWW-async, HLC causal delivery, and
   ABD majority quorums sharing storage, transport, client API, driver and emulated network —
   so differences are attributable to the protocol. Explicitly positioned against Pileus/Quelea.
2. **Verified benchmarking**: every run's history is checked for linearizability (Porcupine),
   causal consistency (Bouajjani et al. bad patterns for CC, plus causal+ under the store's LWW
   order), session guarantees and PBS staleness; each performance number is paired with the
   guarantee actually observed, and the weaker modes act as negative controls.
3. **The price of each step up the spectrum** under emulated LAN/WAN delays: eventual→causal
   costs metadata and visibility (buffering) delay; causal→strong costs quorum round trips and
   availability — reported with the anomaly rate each step removes, with confidence intervals,
   and checked against a simple analytical latency model.
4. **When causal consistency costs visibility, and when it costs throughput** (literature-checked
   2026-10-06): (a) with sticky clients, dependency waiting — and eventual consistency's causal
   anomalies — occur only when the one-way delay matrix violates the triangle inequality,
   d(i,k) > d(i,j) + τ + d(j,k) (τ = the client's read-to-write gap). This is the
   "triangle inequality" form of causal-order violation known from causal *multicast* [39][40],
   implicit in Saturn's optimal-visibility definition [41]; to our knowledge it has not been
   stated or measured as the determinant of dependency waiting in causally consistent
   geo-replicated stores, and it explains when the "naturally consistent order" assumed by
   optimistic designs [42] holds. Inter-region TIVs are common in real clouds [45][46].
   (b) Consistent with the stickiness requirement [43] and prior migration measurements [41][44],
   per-request replica switching, not dependency tracking, dominates causal consistency's cost —
   quantified here on one stack against eventual and strong.
5. **Reproducible artifact** (scripts, specs, raw data, Zenodo DOI) usable for teaching.

### 3.5 Claims to avoid / qualify

- Call strong mode linearizable *because* Porcupine confirms it on every run, and say ABD,
  not "quorum writes". Report Porcupine timeouts as **unknown**, never as passes.
- State which causal model is checked (CC bad patterns; causal+ with LWW arbitration) and that
  the polynomial check relies on differentiated histories (unique written values — ours are).
- Visibility latency uses HLC wall time; valid because all replicas share one physical clock
  on our single-host testbed — say so.
- "Emulated WAN", never "WAN"; no claims about geo-distributed absolute numbers.
- Never "we discovered the triangle-inequality effect" — it is classical in causal multicast
  [39][40]; claim the *statement and measurement for causal key-value stores*. State its scope:
  fixed delays (with jitter, near-equal triangles can still be violated), explicit-dependency or
  vector protocols (scalar-GST designs such as GentleRain wait for the farthest replica anyway),
  and one-way delays (cloud TIV datasets are RTT-based).
- Never "first to show migration is expensive" — HAT [43] argues it qualitatively; Saturn and
  Gesto [41][44] measure migration. Report latency alongside throughput (closed-loop clients turn
  per-operation waits into throughput loss via Little's law) and mention known mitigations
  (migration labels, K-stability, client-side checks).

---

## 4. Research questions and hypotheses

| RQ | Question | Hypothesis (testable prediction) | Experiment |
|---|---|---|---|
| RQ1 | What latency and throughput does each mode deliver, from LAN to WAN delays? | **H1** Eventual and causal client latency are independent of inter-replica delay *d*; strong writes cost ≈ 2 RTT (query + store) and reads ≈ 1 RTT (+1 RTT when write-back is needed) to the nearest majority. | E1, E2 |
| RQ2 | What does causal consistency cost relative to eventual, and where does the cost come from? | **H2** With sticky clients, causal throughput is within a small margin of eventual; its cost appears as (a) O(N) bytes of dependency metadata per update, (b) extra visibility delay from buffering that grows with link-delay **asymmetry**, not with delay itself, (c) client wait when sessions migrate. | E3 |
| RQ3 | Which anomalies does each mode actually exhibit? | **H3** Eventual: causal, session and staleness anomalies. Causal: zero causal and session anomalies, but stale (non-linearizable) reads. Strong: linearizable, zero anomalies — on every run. | E4 (and every run) |
| RQ4 | How do modes behave under a network partition? | **H4** Strong is unavailable on the minority side and available on the majority; eventual/causal stay available everywhere; all converge after healing within ≈ one RTT plus retransmission backoff. | E5 |
| RQ5 | How do costs scale with cluster size? | **H5** Going from 3 to 5 replicas raises strong-mode latency (majority of 3 instead of 2) and message count; causal metadata grows linearly in N. | E6 |
| RQ6 | How sensitive are results to workload mix and key skew? | **H6** Write-heavy and skewed (zipfian) workloads amplify strong's write-back rate and causal buffering; read-only workloads remove eventual/causal differences. | E1, E7 |

---

## 5. Methodology

### 5.1 System under test (final design)

| Mode | Client write | Client read | Inter-replica messages | Guarantee |
|---|---|---|---|---|
| eventual | apply locally (LWW), enqueue to every peer's FIFO stream, return | local | 1 streamed update per peer (batched) | eventual consistency (convergence via LWW) |
| causal | wait until local state covers client context; apply locally; stream update + dependency vector | wait for context; local | as eventual + ≤ N timestamps per update | causal+ (causal consistency + convergence) |
| strong | ABD: query majority for max version → new HLC version → store at majority | query majority; write back if replies disagree | 2 RPC rounds per write, 1–2 per read, to all peers; return at first majority | linearizability |

Common to all modes: sharded in-memory store with LWW on `(l, c, node)` versions; HLC per
node; gRPC transport; same client library (only causal mode sends context); same driver.

### 5.2 Testbed

- One host: AMD Ryzen 7 5800H (8 cores/16 threads), 13 GB RAM, Arch Linux, Go 1.26.
- Each replica is a separate OS process **pinned to its own physical core** (2 hardware
  threads, `GOMAXPROCS=2`), emulating one 2-vCPU machine per replica; the load generator gets
  the remaining cores; core 0 is left for the OS. Record CPU governor/boost state per run.
- **Network emulation**: every inter-replica connection passes through `internal/netem`
  (both directions delayed by the configured one-way latency ± uniform jitter, in-order
  delivery, partitions by blocking). Client↔replica traffic is not delayed (clients are
  co-located with their replica, as in COPS/GentleRain-style evaluations). Measured emulator
  overhead: ≈ 0.2 ms per hop (Go timer wake-up), e.g. configured 2 ms one-way → 4.43 ms RTT;
  report it. HTTP/2 flow-control windows are WAN-sized (4 MB/stream), as a geo-deployment
  would configure them.
- Topologies: `uniform(d)` for d ∈ {0, 1, 5, 10, 25, 50} ms one-way; `asym(k)`: one slow link
  k× slower; `geo3`: one-way delays modelled on inter-region RTTs (e.g. 30/40/70 ms one-way).
  Optional cross-validation: repeat one configuration with Linux `tc netem` in Docker.

### 5.3 Workloads (YCSB CoreWorkload definitions)

| Name | Mix | Keys | Purpose |
|---|---|---|---|
| A | 50 % read / 50 % update | scrambled zipfian θ=0.99 | update-heavy |
| B | 95 / 5 | zipfian | read-mostly |
| C | 100 % read | zipfian | read-only (YCSB C is **not** "read latest"; that is D) |
| F | 50 % read / 50 % read-modify-write | zipfian | creates read→write causal chains |
| W | 10 / 90 | zipfian | replication stress (ours) |
| A-uniform | as A | uniform | skew ablation |

Defaults: 1 000 records (YCSB default), 100-byte values (each embeds a unique id so reads can
be traced to writes), closed loop with zero think time, 5 s warm-up + 20 s measured window.

### 5.4 Metrics

| Metric | Definition | Source |
|---|---|---|
| Throughput | successful ops / measured window | driver |
| Latency p50/p95/p99/p99.9 per op type | HDR-style histogram (≤0.8 % error) | driver |
| Error/availability rate | failed ops / attempted, per 100 ms slice | driver timeline |
| Messages & bytes per op | inter-replica gRPC messages and wire bytes / client ops | node gRPC stats handler |
| CPU per op | (user+sys CPU of all replicas) / ops | node `getrusage` |
| Dependency metadata | dependency entries (and bytes) per replicated update | node counters |
| Visibility latency | apply time at replica − creation time at origin (shared clock) | node histogram |
| Buffer depth / wait | sampled causal-buffer size; time an update waited | node histograms |
| Session wait | time a migrated client waited for its causal context | node histogram |
| Write-back rate | fraction of ABD reads needing phase 2 | node counters |
| Convergence time | time from end of load until all replicas hold identical versions | runner (`/state`) |
| Linearizability | per-key Porcupine verdict: ok / illegal / unknown | `internal/verify` |
| Causal violations | reads matching a CC bad pattern or causally stale under LWW | `internal/verify` |
| Session violations | read-your-writes, monotonic-reads | `internal/verify` |
| Staleness | stale-read rate; k- and t-staleness (PBS) | `internal/verify` |

### 5.5 Statistical protocol

- The **run** is the unit of replication. ≥ 5 repetitions per configuration (10 for headline
  numbers), fresh cluster per run, **randomized run order**, different seed per repetition.
- Report mean ± 95 % CI (Student t over runs) for throughput and mean latency; median of
  per-run percentiles with bootstrap 95 % CI for tail latency.
- Pairwise mode comparisons: Welch's t-test on log values, Holm-adjusted over all comparisons;
  the effect size is the ratio of geometric means with its 95% CI. (Rank tests do not work with
  5 runs per group: Mann–Whitney cannot go below p = 0.0079, which no multiple-comparison
  correction survives — the first analysis made this mistake.) Count outcomes (runs with
  anomalies) use Fisher's exact test.
- Discard nothing silently: runs with errors > 1 % outside fault experiments are reported and
  re-run; all raw data is kept.
- Closed-loop generators under-report tail latency at saturation (coordinated omission); we
  therefore present full throughput–latency curves and read tails only below the knee.

### 5.6 Threats to validity

| Threat | Mitigation / statement |
|---|---|
| Single host, shared CPU and memory bandwidth | core pinning; same host for all modes; report CPU per op |
| Emulated network ≠ real WAN (no loss, no bandwidth cap) | delays in both directions with jitter, FIFO like TCP; optional netem cross-check; claims limited to emulated settings |
| Shared physical clock (visibility metric; HLC near-perfect sync) | stated; clock-skew injection flag exists for a sensitivity run |
| In-memory, full replication, no sharding, N ≤ 5 | deliberate scope: isolates replication protocol; listed as future work |
| No anti-entropy / reconfiguration; ABD without leader | reliable retransmitting links give eventual delivery; strong mode safety does not depend on failure detection |
| Checker completeness | differentiated histories; per-key Porcupine with timeouts reported as unknown; checkers validated on hand-built anomalous histories and negative controls |

---

## 6. Experiments

Each experiment is a spec file in `experiments/` run by `bin/runner -spec <file>`; results land
in `results/<experiment>/` (one directory per run plus `runs.csv`) and
`analysis/report.py` turns them into figures and tables. Runtime estimates assume ≈ 35 s/run.

| ID | Question | Factors (levels) | Fixed | Runs (5 reps) | Main outputs |
|---|---|---|---|---|---|
| **E1** throughput–latency | RQ1, RQ6 | mode (3) × workload (A, B, F) × clients (1, 4, 16, 64) × one-way delay (0, 10 ms) | 15 s measured, 3 s warm-up | 360 | Fig 3–4, Tab 4 |
| **E2** delay sweep | RQ1 (H1) | mode × delay (0, 1, 5, 10, 25, 50 ms) × workload (A, C) | 32 clients | 180 | Fig 5–6, Tab 5, Tab 9, Fig 9, Tab 3 |
| **E3** causal cost | RQ2 (H2) | {eventual, causal} × topology (uniform, asym3, asym6, geo3) × workload (B, A, W) × affinity (sticky, random) | 32 clients, base delay 10 ms | 240 | Fig 7–8, Tab 7 |
| **E4** anomaly matrix | RQ3 (H3) | mode × topology (uniform, asym6, geo3; base 5 ms) × affinity × workload (A, F); Porcupine on every run; histories saved (rep 0) | 16 clients, 10 s | 180 | Fig 10–11, Tab 6 |
| **E5** partition | RQ4 (H4) | mode; replica 3 isolated during 10–20 s of a 30 s run | A, 5 ms, 15 clients, 0.5 s op timeout | 15 | Fig 12, Tab 8 |
| **E6** cluster size | RQ5 (H5) | mode × N (3, 5) × delay (0, 10 ms) | A, 30 clients | 60 | Fig 13, Tab 10 |
| **E7** skew | RQ6 | mode × keys (uniform, zipfian θ = 0.5, θ = 0.99) | A, 10 ms, 32 clients | 45 | Fig 14, Tab 11 |
| **E8** triangle sweep | RQ2 (new finding) | {eventual, causal} × slow-link factor k ∈ {1, 1.5, 1.75, 2, 2.25, 2.5, 3, 4, 6} (d13 = k·10 ms, others 10 ms); triangle inequality violated for k > 2 | A, sticky, 32 clients, no jitter | 90 | Fig 15, Tab 12 |

E1–E7: 1 080 runs in 5 h 44 min; E8: 90 runs in 31 min (both done 2026-10-06). Pilot first (`PILOT=1 scripts/run_experiments.sh`: 1 repetition,
4 s runs, ≈ 40 min; E5 keeps its 30 s schedule), then the full campaign overnight. Every run in
every experiment records its history and runs the causal, session and staleness checkers;
Porcupine (linearizability) runs on every E4 and E5 run.

---

## 7. What reports and figures to produce

### 7.1 Figures (paper uses a subset; the final report uses all)

| Fig | Content | Type |
|---|---|---|
| 1 | System architecture (shared stack, three protocols) | diagram |
| 2 | Message sequence per mode (write and read) | sequence diagrams |
| 3 | Throughput vs p99 latency as clients increase, per workload, LAN | line (one per mode) |
| 4 | Same at 10 ms one-way delay | line |
| 5 | Read and write p50 latency vs one-way delay, with the analytical model (0, 2d, 4d) | line + dashed model |
| 6 | Throughput vs delay | line |
| 7 | Visibility-latency CDF: eventual vs causal, symmetric vs asymmetric links | CDF |
| 8 | Causal buffer depth and wait vs link asymmetry | bars with CI |
| 9 | Bytes, messages and CPU per operation by mode | grouped bars |
| 10 | Anomaly matrix: mode × check (linearizable, causal, RYW, MR, stale) | annotated heat table |
| 11 | t-staleness CDF (eventual, causal) | CDF |
| 12 | Availability timeline during a partition, per side | time series |
| 13 | 3 vs 5 replicas | grouped bars |
| 14 | Skew sensitivity | grouped bars |

### 7.2 Tables

1 testbed and software versions · 2 workloads · 3 protocol comparison (round trips, messages,
metadata per op — analytical) · 4 throughput mean ± CI · 5 latency percentiles · 6 anomaly
counts/rates per mode · 7 causal-cost decomposition · 8 availability and convergence after
partition · 9 statistical tests (effect size, CI, adjusted p).

### 7.3 Final report structure (IOE BCT format)

Front matter (cover, certificate of approval with supervisor/external examiner/HoD,
declaration, copyright, acknowledgement, abstract, contents, lists of figures/tables,
abbreviations) → **1 Introduction** (background, problem, objectives, scope) → **2 Literature
review** (use §3 of this plan; the revised gap) → **3 Theory** (consistency models, HLC, ABD,
causal delivery, history checking) → **4 Methodology** (requirements, design §5.1, testbed,
workloads, metrics, statistics) → **5 Implementation** (packages, protocols, tooling, testing)
→ **6 Results and discussion** (E1–E7, figures 3–14, hypotheses accepted/rejected, threats)
→ **7 Conclusion and future work** → references (IEEE) → appendices (audit table §2, extra
results, how to reproduce, Gantt chart, plagiarism report). A4, 12 pt Times, 1.5 spacing.
Confirm details with the department (no IOE-wide template is published).

### 7.4 Paper structure (6-page workshop / 4-page forum version)

Abstract → Introduction (gap §3.3, contributions §3.4) → Background → System → Methodology
(testbed, verification) → Evaluation (Fig 5, 7, 10, 12 + Table 4/6) → Related work → Conclusion.

---

## 8. Publication strategy

| Priority | Venue | Type / length | Deadline | Fit / notes |
|---|---|---|---|---|
| (optional, urgent) | ICDCN 2027 posters (ACM, NITK Surathkal) | 2-page poster | **15 Oct 2026** | only if pilot results are ready; ACM OA free for Nepal (EIFL); in-person |
| 1 | **COMSNETS 2027 Graduate Forum** (IEEE Xplore) | 4 pages + refs | **8–9 Nov 2026** | explicitly accepts Bachelor's students; Bengaluru, no visa |
| 2 | **PaPoC 2027** (EuroSys workshop, ACM DL) | 6-page short paper / experience report | ≈ late Jan 2027 (not yet announced) | best topical fit: consistency trade-offs, performance studies |
| 3 | ICICT 2027 (Pulchowk, IEEE Xplore) / IOE Graduate Conference / KEC Conference | 8 pages | 12 Jan 2027 / TBA / ≈ Feb 2027 | local, low cost, safety |
| 4 | ApPLIED 2027 (PODC workshop) | 8 pages | ≈ May 2027 | implementation/evaluation of distributed algorithms |
| 5 | ICDCN 2028 full paper; or journal: Concurrency & Computation: P&E, J. Systems & Software, IEEE Access (APC, 50 % Nepal discount) | 10+ pages | ≈ Jul–Aug 2027 | extended version after the project |

Supporting actions: put the code under an open-source licence with `CITATION.cff`, archive
releases on Zenodo (DOI) for artifact badges; arXiv needs an endorsement (an endorsed
supervisor or co-author should submit). Check each venue's preprint policy first.

---

## 9. Schedule (updated 2026-10-06)

| Week(s) | Dates | Work | Owner (suggested) |
|---|---|---|---|
| 1 | 5–11 Oct | ✅ Protocol/methodology fixes, runner, analysis, pilot, **full campaign E1–E7 and E8 (frozen)**, literature check, project clean-up. Next: decide on ICDCN poster (15 Oct) | Prayush, Sagar |
| 2 | 12–18 Oct | Final E8 analysis; draft results chapter (report ch. 6) and COMSNETS paper; optional real-machine validation on team laptops (free) | Rajesh, Riva |
| 3–4 | 19 Oct–1 Nov | Optional geo validation on Azure for Students; polish figures; supervisor review of the paper | all |
| 5 | 2–8 Nov | Finalise and submit COMSNETS Graduate Forum (deadline 8–9 Nov) | all |
| 6–10 | Nov–Dec | Final-report chapters 1–5; 10-rep headline runs if needed | Riva, Prayush |
| 11–14 | Jan 2027 | PaPoC short paper; ICICT (12 Jan) if chosen; chapter 6 final | all |
| 15–20 | Feb–Mar 2027 | Final report complete, plagiarism check, supervisor review, artifact release (Zenodo) | all |
| — | per department | Final defence; then extended paper | all |

Suggested ownership follows the mid-term defence roles: Prayush — protocols & verification;
Sagar — testbed, runner, reproducibility; Rajesh — experiments, statistics, figures;
Riva — literature, report and paper writing. Everyone must be able to explain §2 and §3.

---

## 10. Implementation work packages and status

| WP | Item | Status | Location |
|---|---|---|---|
| 1 | Correct HLC + total-order versions | **done** | `internal/hlc` |
| 2 | Sharded LWW store | **done** | `internal/store` |
| 3 | Protocol redesign (FIFO streams, ABD RPCs, client context) | **done** | `proto/` |
| 4 | Network emulator (delay, jitter, partitions) | **done** | `internal/netem` |
| 5 | Causal buffer with dependency vectors | **done** | `internal/buffer` |
| 6 | Eventual / causal / ABD protocols, reliable outbox | **done** | `internal/replication` |
| 7 | Node server + admin HTTP (metrics, state, partition) | **done** | `internal/server`, `cmd/node` |
| 8 | Client library with sessions & affinity | **done** | `internal/client` |
| 9 | In-process cluster + discriminating integration tests | **done** | `internal/cluster` |
| 10 | YCSB generators, multi-session driver, histories | **done** | `bench/`, `internal/history` |
| 11 | Checkers: linearizability, causal, session, staleness (+ validation tests) | **done** | `internal/verify` |
| 12 | Experiment runner (process cluster, core pinning, specs, randomization, manifest, partitions) | **done** | `cmd/runner`, `internal/runner`, `experiments/` |
| 13 | Analysis: aggregation, statistics, figures, tables, report | **done** | `analysis/` |
| 14 | CLI tools (bench, verify, checker), Docker, scripts, README, design doc, paper skeleton | **done** | `cmd/`, `scripts/`, `docs/`, `paper/` |
| 15 | Pilot campaign (1 rep, short runs) | **done** | `results/pilot-2026-10-06/` (do not cite) |
| 16 | Full campaign E1–E7 (5 reps, 1 080 runs) | **done, frozen and archived** | `results/campaign-2026-10-06/`, `results/archives/` |
| 17 | E8 triangle-inequality sweep (90 runs) | **done, frozen and archived** — threshold at k = 2 confirmed | `results/e8-2026-10-06/` |
| 18 | Targeted literature check of the two new findings | **done** (§3.4–3.5, §11) | — |
| 19 | Write results into report chapter 6 and the COMSNETS paper | started (`paper/main.tex`) | `paper/`, `docs/` |
| 20 | Real-machine validation (team laptops / Azure for Students) | planned, after E8 | — |
| 21 | Optional: tc-netem cross-check; clock-skew run; 10-rep headline runs | to do | — |
| 22 | Team decisions: licence + `CITATION.cff`, public repository, Zenodo DOI (archive is ready) | to do | — |

---

## 11. Results of the full campaign (2026-10-06)

*1 080 runs (E1–E7), 5 repetitions per configuration, randomized order, fresh cluster per run,
every replica pinned to its own core, `performance` governor. Frozen in
`results/campaign-2026-10-06/` (report: `REPORT.md`, notes: `CAMPAIGN.md`); raw data and
source snapshot in `results/archives/`. Means ± 95% CI over runs; confidence intervals are
mostly within 1–2% of the mean, so 5 repetitions were sufficient.*

| Question | Result | Verdict |
|---|---|---|
| RQ1 latency vs delay (E2) | Strong p50 grows **2.00 ms (reads) and 4.00 ms (writes) per ms** of one-way delay (R² = 1.000) — exactly the ABD model (2d, 4d). Eventual and causal p50 stay at 0.60–0.67 ms from 0 to 50 ms. Strong throughput (Workload A) falls from 11 992 to 209 ops/s; eventual ≈ 50 k and causal ≈ 46.5 k at every delay. | **H1 supported** |
| Cost per step (E1, E2) | Causal vs eventual: **−7.4% throughput** (ratio 1.074, 95% CI [1.060, 1.089], Holm p = 9·10⁻⁶) on A, −3.1% on read-only C (p = 4·10⁻⁴); +11% CPU per op (115.7 vs 104.5 µs), +32% bytes per op (176 vs 133), 3.0 dependency entries per update. Strong vs eventual: 4.3× lower throughput on a LAN, 51× at 10 ms, 241× at 50 ms; 4.6× CPU and 5× messages per op. All 36 pairwise throughput comparisons are significant (largest Holm p = 4·10⁻⁴). | — |
| RQ2 causal cost (E3) | With sticky clients, causal visibility equals eventual on uniform links and on geo3, with ≤ 0.01% of updates buffered; on asym3 12–29% and on asym6 34% of updates wait in the buffer and median visibility rises from 10.5 to 44.2 ms. Eventual mode's causal anomalies follow the same pattern (sticky clients: 0 on uniform and geo3, 76 on asym3, 15 112 on asym6). **Migrating clients** keep every guarantee in causal mode by waiting (p99 session wait ≈ slowest link: 11 / 31 / 61 / 63 ms) and throughput drops from 46.2 k to 7.3 / 3.7 / 1.9 / 1.7 k ops/s. | **H2 supported and refined** |
| RQ3 anomalies (E4 + all runs) | **680 causal and strong runs: 0 causal and 0 session violations.** 280 strong runs: 0 stale reads; 65/65 Porcupine-checked strong runs linearizable, 0 unknown keys. Eventual (60 E4 runs): 479 204 causal and 178 670 session violations; with sticky clients only on asym6 (10/10 runs vs 0/20 on uniform and geo3, Fisher p = 3·10⁻⁸). Causal still serves 10–36% stale reads (sticky) — causally consistent but not linearizable, as expected. | **H3 supported** |
| RQ4 partition (E5) | Strong: clients of the isolated replica get 0% throughput, majority side 101 ± 2%, history linearizable in 5/5 runs. Eventual/causal: both sides available (110–132%), backlog drained 0.7–1.7 s after the heal, causal history still free of causal violations. | **H4 supported** |
| RQ5 cluster size (E6) | 3 → 5 replicas: strong messages per op double (3.0 → 6.0), LAN throughput −23% (12.0 k → 9.3 k), write p50 2.9 → 3.8 ms; at 10 ms uniform delay latency is unchanged (42.9 vs 43.1 ms) because a majority is still one round to equally distant peers. | **H5 partly supported** |
| RQ6 skew (E7) | Throughput insensitive to skew; stale reads rise with θ = 0.99 (eventual 14.5% → 20.3%); ABD write-back rate rises 0.59% → 1.85%. | H6: weak effect |

**Triangle-inequality finding — confirmed by E8 (`results/e8-2026-10-06/`, 90 runs).** One
link is made k times slower than the other two (base 10 ms one-way); the triangle inequality
d₁₃ ≤ d₁₂ + d₂₃ holds for k ≤ 2. With sticky clients:

| k | 1 | 1.5 | 1.75 | 2 | 2.25 | 2.5 | 3 | 4 | 6 |
|---|---|---|---|---|---|---|---|---|---|
| causal: updates buffered (%) | 0.00 | 0.00 | 0.00 | 0.01 | 1.49 | 8.84 | 27.7 | 33.8 | 33.7 |
| causal: median visibility (ms) | 10.4 | 10.7 | 10.7 | 10.7 | 10.7 | 10.9 | 14.0 | 23.8 | 43.7 |
| eventual: runs with causal violations | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 4/5 | 5/5 | 5/5 |
| eventual: violations per run (mean) | 0 | 0 | 0 | 0 | 0 | 0 | 3 | 52 | 1 192 |

Every causal run at k ≤ 2 buffered ≤ 0.018% of updates and every run at k > 2 buffered
≥ 1.08% — complete separation, a ~100× jump between k = 2 and 2.25. Eventual-mode anomalies:
0/20 runs for k ≤ 2 vs 14/25 for k > 2 (Fisher p = 4·10⁻⁵), growing by orders of magnitude with
the size of the violation (the window k·d − 2d − τ in which a dependent update can overtake its
cause). Causal mode: 0 violations in all 45 runs. The tiny residue at k = 2 (0.01%) is the
near-equality caveat: small delay variations (≈ 0.2 ms emulator timer noise per hop) can violate
an exactly-equal triangle. Buffering saturates near one third of deliveries for k ≥ 4.

**Novelty verdict (literature check):** partially known — the mechanism is the classical
"triangle inequality" causal-order violation of causal multicast [39][40] and is implicit in
Saturn [41]; what is new is stating and measuring it as the determinant of dependency waiting and
anomalies in causal key-value stores (wording and caveats in §3.4–3.5). The migration finding is
qualitatively known [43][41][44]; our contribution is the same-stack quantification.

**Fixes made after the campaign (analysis only; measurements unaffected):** the report's
testbed table read an old smoke-test manifest; pairwise tests switched from Mann–Whitney to
Welch on log values (§5.5); capped histories are now disclosed in Tab 6; one E1 run failed on an
ephemeral-port collision and was re-run after moving replica ports below the ephemeral range.

The pilot's methodology catches (core pinning, partition schedule vs short runs, HTTP/2 window
size, E4 topology coverage) are documented in `results/pilot-2026-10-06/NOTES.md` and were
fixed before the campaign.

---

## 12. References (verified; IEEE style)

[1] D. B. Terry *et al.*, "Consistency-based service level agreements for cloud storage," *SOSP*, 2013, pp. 309–324, doi:10.1145/2517349.2522731.
[2] K. C. Sivaramakrishnan, G. Kaki, S. Jagannathan, "Declarative programming over eventually consistent data stores," *PLDI*, 2015, pp. 413–424, doi:10.1145/2737924.2737981.
[3] A. Ailijiang, A. Charapko, M. Demirbas, "Dissecting the performance of strongly-consistent replication protocols," *SIGMOD*, 2019, pp. 1696–1710, doi:10.1145/3299869.3319893.
[4] M. Bravo, A. Gotsman, B. de Régil, H. Wei, "UniStore: A fault-tolerant marriage of causal and strong consistency," *USENIX ATC*, 2021, pp. 923–937.
[5] C. Wu, J. Faleiro, Y. Lin, J. Hellerstein, "Anna: A KVS for any scale," *ICDE*, 2018, pp. 401–412, doi:10.1109/ICDE.2018.00044.
[6] D. D. Akkoorath *et al.*, "Cure: Strong semantics meets high availability and low latency," *ICDCS*, 2016, pp. 405–414, doi:10.1109/ICDCS.2016.98.
[7] P. Bailis, A. Ghodsi, J. M. Hellerstein, I. Stoica, "Bolt-on causal consistency," *SIGMOD*, 2013, pp. 761–772, doi:10.1145/2463676.2465279.
[8] R. Guerraoui, M. Pavlovic, D.-A. Seredinschi, "Incremental consistency guarantees for replicated objects," *OSDI*, 2016, pp. 169–184.
[9] W. Schultz, T. Avitabile, A. Cabral, "Tunable consistency in MongoDB," *PVLDB* 12(12), 2019, pp. 2071–2081, doi:10.14778/3352063.3352125.
[10] M. Tyulenev *et al.*, "Implementation of cluster-wide logical clock and causal consistency in MongoDB," *SIGMOD*, 2019, pp. 636–650, doi:10.1145/3299869.3314049.
[11] C. Li *et al.*, "Making geo-replicated systems fast as possible, consistent when necessary," *OSDI*, 2012, pp. 265–278.
[12] C. Li, N. Preguiça, R. Rodrigues, "Fine-grained consistency for geo-replicated systems," *USENIX ATC*, 2018, pp. 359–371.
[13] V. Balegas *et al.*, "Putting consistency back into eventual consistency," *EuroSys*, 2015, doi:10.1145/2741948.2741972.
[14] S. Almeida, J. Leitão, L. Rodrigues, "ChainReaction: A causal+ consistent datastore based on chain replication," *EuroSys*, 2013, pp. 85–98, doi:10.1145/2465351.2465361.
[15] M. Roohitavaf, S. Kulkarni, "DKVF: A framework for rapid prototyping and evaluating distributed key-value stores," *ASE*, 2018, pp. 912–915, doi:10.1145/3238147.3240476.
[16] X. Jiang, H. Wei, Y. Huang, "Tunable causal consistency: Specification and implementation," *ICPADS*, 2022, pp. 169–176, doi:10.1109/ICPADS56603.2022.00030.
[17] S. Ferreira *et al.*, "Benchmarking consistency levels of cloud-distributed NoSQL databases using YCSB," *IEEE Access* 13, 2025, pp. 63428–63438, doi:10.1109/ACCESS.2025.3558923.
[18] M. Roohitavaf, M. Demirbas, S. Kulkarni, "CausalSpartan: Causal consistency for distributed data stores using hybrid logical clocks," *SRDS*, 2017, pp. 184–193, doi:10.1109/SRDS.2017.27.
[19] S. S. Kulkarni *et al.*, "Logical physical clocks," *OPODIS*, 2014, LNCS, pp. 17–32, doi:10.1007/978-3-319-14472-6_2.
[20] H. Attiya, A. Bar-Noy, D. Dolev, "Sharing memory robustly in message-passing systems," *J. ACM* 42(1), 1995, pp. 124–142, doi:10.1145/200836.200869.
[21] M. P. Herlihy, J. M. Wing, "Linearizability: A correctness condition for concurrent objects," *TOPLAS* 12(3), 1990, pp. 463–492, doi:10.1145/78969.78972.
[22] A. Bouajjani, C. Enea, R. Guerraoui, J. Hamza, "On verifying causal consistency," *POPL*, 2017, pp. 626–638, doi:10.1145/3009837.3009888.
[23] A. Horn, D. Kroening, "Faster linearizability checking via P-compositionality," *FORTE*, 2015, pp. 50–65, doi:10.1007/978-3-319-19195-9_4.
[24] A. Athalye, "Porcupine: A fast linearizability checker in Go," https://github.com/anishathalye/porcupine.
[25] W. Lloyd, M. J. Freedman, M. Kaminsky, D. G. Andersen, "Don't settle for eventual: Scalable causal consistency for wide-area storage with COPS," *SOSP*, 2011, pp. 401–416.
[26] K. Kingsbury, P. Alvaro, "Elle: Inferring isolation anomalies from experimental observations," *PVLDB* 14(3), 2020, pp. 268–280, doi:10.14778/3430915.3430918.
[27] H.-R. Ouyang *et al.*, "Checking causal consistency of MongoDB," *J. Comput. Sci. Technol.* 37(1), 2022, pp. 128–146, doi:10.1007/s11390-021-1662-8.
[28] R. Zennou *et al.*, "Checking causal consistency of distributed databases," *Computing* 104(10), 2022, pp. 2181–2201, doi:10.1007/s00607-021-00911-3.
[29] G. Hu, A. Arpaci-Dusseau, R. Arpaci-Dusseau, "A unified, practical, and understandable model of non-transactional consistency levels in distributed replication," arXiv:2409.01576, 2025.
[30] P. Bailis *et al.*, "Probabilistically bounded staleness for practical partial quorums," *PVLDB* 5(8), 2012, pp. 776–787, doi:10.14778/2212351.2212359.
[31] W. Golab, X. Li, M. A. Shah, "Analyzing consistency properties for fun and profit," *PODC*, 2011, pp. 197–206, doi:10.1145/1993806.1993834.
[32] D. B. Terry *et al.*, "Session guarantees for weakly consistent replicated data," *PDIS*, 1994, pp. 140–149, doi:10.1109/PDIS.1994.331722.
[33] B. F. Cooper *et al.*, "Benchmarking cloud serving systems with YCSB," *SoCC*, 2010, pp. 143–154.
[34] J. Gray *et al.*, "Quickly generating billion-record synthetic databases," *SIGMOD*, 1994, pp. 243–252.
[35] P. Viotti, M. Vukolić, "Consistency in non-transactional distributed storage systems," *ACM Comput. Surv.* 49(1), 2016, doi:10.1145/2926965.
[36] T. Hoefler, R. Belli, "Scientific benchmarking of parallel computing systems," *SC*, 2015, doi:10.1145/2807591.2807644.
[37] A. V. Papadopoulos *et al.*, "Methodological principles for reproducible performance evaluation in cloud computing," *IEEE TSE* 47(8), 2021, pp. 1528–1543, doi:10.1109/TSE.2019.2927908.
[38] D. Bermbach, S. Tai, "Benchmarking eventual consistency: Lessons learned from long-term experimental studies," *IC2E*, 2014, pp. 47–56, doi:10.1109/IC2E.2014.37.

[39] F. Adelstein, M. Singhal, "Real-time causal message ordering in multimedia systems," *ICDCS*, 1995, pp. 36–43, doi:10.1109/ICDCS.1995.500000. (abstract verified)
[40] F. Mattern, S. Fünfrocken, "A non-blocking lightweight implementation of causal order message delivery," *Theory and Practice in Distributed Systems*, LNCS, 1995, pp. 197–213, doi:10.1007/3-540-60042-6_14. (They credit the term to Charron-Bost, Mattern & Tel, *Distributed Computing* 9(4):173–191, 1996, doi:10.1007/s004460050018 — not read.)
[41] M. Bravo, L. Rodrigues, P. Van Roy, "Saturn: A distributed metadata service for causal consistency," *EuroSys*, 2017, pp. 111–126, doi:10.1145/3064176.3064210.
[42] K. Spirovska, D. Didona, W. Zwaenepoel, optimistic causal consistency (POCC), *ICDCS*, 2017, pp. 2626–2629, doi:10.1109/ICDCS.2017.192; extended in *IEEE TPDS* 32(3):527–542, 2021, doi:10.1109/TPDS.2020.3026778. (verify exact title)
[43] P. Bailis *et al.*, "Highly available transactions: Virtues and limitations," *PVLDB* 7(3), 2013, pp. 181–192, doi:10.14778/2732232.2732237.
[44] N. Afonso, M. Bravo, L. Rodrigues, Gesto (client migration for causal consistency; exact title to be copied from the DOI), *ICCCN*, 2020, doi:10.1109/ICCCN49398.2020.9209720.
[45] D. Xu *et al.*, "Performant synchronization in geo-distributed databases," *Proc. ACM Manag. Data* 4(1), 2026, doi:10.1145/3786677 — 28–57% of node pairs violate the triangle inequality.
[46] C. Lumezanu *et al.*, "Triangle inequality variations in the Internet," *IMC*, 2009, pp. 177–183, doi:10.1145/1644893.1644914. (abstract verified)
Also relevant, preprints/unverified venue: CloudCast (Rotman *et al.*, arXiv:2201.06989), Aspen (Qian *et al.*, arXiv:2601.03390), CausalSpartanX (Roohitavaf *et al.*, arXiv:1812.07123).

Still to verify before citing: page numbers for [34]; the Papadopoulos et al. volume/issue [37]; titles of [42] and [44].
