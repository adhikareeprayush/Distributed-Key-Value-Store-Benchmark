# TriConsist — External Examiner / IEEE Reviewer Report

*Reviewer role on the four-agent team. Date: 2026-11-28. Branch `refocus-causal`, working tree as found
(uncommitted refocus). Read: README.md, docs/RESEARCH_PLAN.md, docs/DESIGN.md, docs/REVIEW_RESPONSE.md, every
chapter included by latex-project-report/main.tex, paper/main.tex, the generated tables and numbers.tex,
results/campaign-2026-11-28/{CAMPAIGN,NOTES,REPORT}.md and runs.csv, experiments/*.yaml, internal/predict,
internal/buffer, internal/replication, internal/verify (headers), internal/runner/spec.go, analysis/report.py
(overhead, prediction, switching), and Lima et al. (J Grid Comput 21:8, 2023). `go test` was run on four packages.*

---

## 0. Two corrections to the brief

1. **The clean campaign has already been run and published.** `results/campaign-2026-11-28` (run 12:03–14:02,
   governor `performance`, boost off, 5 repetitions, 320 runs) is frozen, and `latex-project-report/numbers.tex`
   and `paper/generated/numbers.tex` both say `% campaign: campaign-2026-11-28` with `\Dpilot{0}`. The red banner
   is therefore **off**. The documents do not show trial-2026-11-26 numbers. So I checked every outcome-dependent
   sentence against the real campaign (§4.6). Several sentences are now **false for this data**.
2. **Every experiment uses three replicas.** In `asym6`, the 6 is the slow-link factor k = 6 (`e1_topology.yaml`:
   "asym6 (one link 60 ms, the others 10 ms)"). No run uses 6 replicas. Introduction.tex:112 ("a fixed membership of
   three replicas") is correct. Do not write "3 and 6 replicas" anywhere.

---

## 1. Overall verdict

**Accept with major revisions (thesis: pass, conditional on the blocking items; paper: weak accept at a
workshop such as PaPoC after revision, reject at a main-track venue as is).**

What is strong, and should be said at the defence:
- One stack with the protocol as the only switch. I checked the code: `replication.go` Eventual and Causal share
  the outbox, the store, the HLC and `broadcast`. Causal adds only the dependency vector, the buffer and the session
  wait.
- A fresh cluster for every run, randomized order within each experiment, and nothing excluded; deviant runs are
  flagged instead.
- Complete histories, with 0 capped and 0 failed runs (REPORT.md "Verification").
- Every number is generated (`numbers.tex`), with frozen campaigns, checksums and a source tarball.
- The eventual mode is a working negative control: 928,524 causal violations, with 0 on sticky triangle-satisfying
  topologies.
- A well-chosen contrast in E1: geo3 has *larger* delays than asym6, both mean and max, yet holds no update.
- An honest gap statement.

What is weak:
- **The framing.** Causal consistency is never "free" in this data. It costs 3–12% throughput, +32% bytes and
  +10% CPU on every topology (tables/overhead.tex).
- **The H1 evidence pools experiments run at different times.** The same configuration gives 7.3% in E1 and 13.4%
  in E3.
- **E3 ran during a power- or thermal-limited stretch**, and two of its headline results flip under a reasonable
  alternative baseline.
- **The replay's accuracy is reported mostly over runs where waiting is impossible by construction.**
- **The triangle argument silently assumes that all causality passes through the store** (Lima et al. 2023).
- **"A few percent" and similar words are never defined**, and they contradict the numbers.

---

## 2. Validity assessment

### 2.1 Internal validity — **sound with caveats; one problem (cross-experiment comparisons, E3)**

| Aspect | Finding | Verdict |
|---|---|---|
| Protocol is the only change | Verified in code: `internal/replication/replication.go` Eventual.Write vs Causal.Write share the `seq` lock, HLC, store, `broadcast`. Causal adds the wait, `Observe(deps)`, the deps on the wire and the buffer. One implementation-specific asymmetry: every causal read calls `c.buf.Covers(deps)` (replication.go:113-115), which takes the **replica-wide buffer mutex**. An eventual read takes only a 64-way sharded store lock. Part of the sticky "cost of causal consistency" is therefore lock contention in this implementation, not something causality requires (see Q8). The client also sends the own-origin entry, which the receiver ignores (`buffer.go` readyLocked: `if d.Node == origin { continue }`). That is 1 of 3 dependency entries wasted. | sound with caveats |
| Randomisation | `spec.go:172-178`: full factorial × reps, shuffled with `BaseSeed` (=1). **Randomised within an experiment only**: `run_experiments.sh:82` runs `e[1-3]_*.yaml` in sequence, so E3 always runs last, in the slowest stretch. Seeds are unique per run (`BaseSeed*1_000_003 + i`), so modes are not paired (no common random numbers). | caveat |
| Fresh cluster, warm-up | Fresh processes per run; 3 s warm-up excluded; 18 discarded warm-up runs. Fine. | sound |
| Temporal drift | NOTES.md: "E3, the last ~50 minutes, by 4.1%, with a slower stretch at about 13:35–13:45 … below the 3.2 GHz base … power or thermal limits after ~1.5 h". All 4 flagged runs are E3 (REPORT.md "Timing stability"), and 17 of 64 configurations have a > 10% fastest/slowest spread. | **problem for E3 and for pooled H1** |
| Built-in reproducibility check | E1 and E3 both contain uniform / A / sticky / 32 clients. E1: eventual 49,075, causal 45,511, cost 7.3%. E3 "never": eventual 47,921, causal 41,487, cost 13.4%. REPORT.md says it outright: "Workload A in E1 and E2 only: 7.2–8.8% (E3's sticky runs: geo3 13.0%, uniform 13.4%)". In a properly controlled campaign the two should agree. | **problem** |
| Consequence for E3 conclusions | E3's relative results use E3's own (depressed) sticky baseline, L0 = 0.77 ms. With E1's baseline (45,511 ops/s, so L0 = 32/45,511 = 0.703 ms) the results change. (a) Uniform causal at n = 64 (37,887) is 16.8% below sticky, not 9%, so `\DswUniNten` would become 1,024, not 64. (b) The bound C/(L0 + d̄/n) becomes 43,116 at n = 256 (measured 39,900, 7.5% *below*) and 44,889 at n = 1,024 (measured 42,893, 4.4% below). For geo3 it becomes 42,802 at n = 1,024 (measured 42,025, 1.8% below). "At or above it in 12 of the 12" becomes 9 of 12. Also `\DswUniRelThousandTwentyFour = -3`: switching every 1,024 operations was *faster* than never switching, which only makes sense if the sticky baseline is low. I do not claim E1's baseline is the right one. My point is that **the two E3 headlines are within the noise of the baseline.** | **problem** |
| Load generator not the bottleneck | Not shown. Replica CPU ≈ 111 µs/op × 49 k ops/s ≈ 5.4 of 6 hardware threads, so the replicas look saturated. The generator's own CPU use is not reported, and `other_cpu_cores` is invalid in this campaign (NOTES.md). | caveat |

### 2.2 Construct validity — **sound with caveats; one problem (what "cost" means)**

- **"Throughput cost" (RQ1)** is the capacity loss of a **CPU-saturated closed loop with zero think time and
  co-located clients**. It measures CPU and bytes per operation; it is not latency. That is legitimate, but it
  must be said: an under-loaded causal store with sticky clients pays almost nothing in latency. The data also
  show that **the triangle does not change the throughput cost**: asym6/A 7.7% vs uniform/A 7.3%, with overlapping
  CIs (tables/overhead.tex). So the "practical rule" (Conclusion.tex:31-32: "causal consistency costs a few percent
  unless some direct link is slower than a two-hop path") **wrongly implies that a triangle violation raises the
  throughput cost.** It does not. It raises *visibility delay*.
- **"Buffered share" (RQ2)** is a valid measure of *whether* updates wait, but not of *what it costs*. In
  tables/triangle.tex the share is flat from k = 4 to k = 6 (33.72 → 33.76%), while the median causal visibility
  nearly doubles (24.0 → 44.0 ms). The cost metric that answers "when does causal cost anything" is the **added
  visibility delay** (causal − eventual, mean and p50/p99). It is measured, but it appears in neither the abstract
  nor the RQ. Note also that p99 is unchanged (61.3/61.5 ms on asym6/A): a held update never waits longer than the
  slow direct path. That is a clean, citable bound, and it is unused.
- **"Switch cost" (RQ3)** is throughput relative to sticky, and it depends on L0 = 0.77 ms. L0 is that small only
  because "Client connections are not delayed" (Methodology.tex:177). With realistic client latency the n at
  which switching becomes negligible changes by orders of magnitude. A **portable** form exists in the team's own
  model. With T = n·L0 the time between switches, the relative cost is d̄/(T + d̄). "Within 10%" ⇔ T ≥ 9·d̄,
  i.e. *switch at most once every ~9 mean link delays*, whatever the client latency. Report this, and treat
  "every few hundred operations" as a property of this testbed only.
- **"Visibility"** uses HLC wall time against `time.Now()` on one host (replication.go `CausalApplyHook`,
  `recordApply`). This is valid because the clock is shared, and the threats section says so (Results.tex:224-225).
- **Emulated user-space network as a proxy for geo-replication.** It is valid for *relative* delay structure, which
  is all the threshold, ceiling and replay need. It is not valid for absolute numbers, and the team states this.
  Two unstated gaps:
  - netem sits *above* the kernel TCP, so TCP itself sees a loopback RTT. There is no congestion-window or
    slow-start dynamics; the 4 MB gRPC windows emulate only the application-level part of the bandwidth–delay
    product.
  - A real replication pipeline adds variable sender-queue, batching and storage delays. The delay that matters for
    the triangle is the **replication-propagation delay, not the network RTT**. This is exactly Lima et al.'s
    observation (§3.1: "If this relationship extended to message processing and propagation times, C2 would
    always find the right … version … This is, however, not the case"). Xu et al.'s 28–57% violating pairs are
    measured on network latency, so they do not transfer one-to-one.

### 2.3 Statistical validity — **sound with caveats**

Good practice:
- The run, not the operation, is the unit.
- 5 repetitions.
- Student-t 95% CIs.
- Welch on log throughput, so the effect is a ratio with a CI.
- Holm over the 20 sticky comparisons.
- Fisher for run counts.
- No outlier exclusion, with deviant runs flagged (Methodology.tex:309-310; REPORT.md).

Problems:
1. **Time-correlated drift breaks independence.** CIs in E3 under-cover, and pooled comparisons across E1/E2/E3
   are confounded with time of day (§2.1).
2. **There are no CIs on the derived quantities that carry the conclusions**: slowdown, relative throughput,
   `\DswUniNten`/`\DswGeoNten`, measured/bound ratio. `report.py:537-538` picks `min(n)` with `rel ≥ 0.9` from
   point means. E3 CIs are ±5–6% of the mean (tables/switching.tex), so "within 10% at n = 64 (9%)" is not
   resolved. Use a criterion such as "upper 95% bound of the relative cost < 10%". Also state that n is sampled at
   ×4 steps, so "from n = 1,024" means "somewhere in (256, 1,024]".
3. **The replay MAE is diluted by trivially zero runs.** `report.py:289-299` averages over all 160 causal runs.
   120 of them (uniform, geo3, k ≤ 2, all of E3) cannot wait by construction, and predicted = measured = 0. On the
   40 runs where waiting is possible (asym6 in E1, k > 2 in E2) I recomputed from runs.csv: MAE 0.030 pp, max
   0.19 pp, mean relative error 1.2%, max 11%. The replay is still excellent, but report these numbers.
   `r = 1.0000` is likewise inflated by the bimodal 0 / ≈33% structure and says little.
4. **The threshold is a deterministic claim.** "Max held below ≤ 0.014% vs min held above ≥ 1.59%" is the right
   evidence and is reported. The Fisher test (eventual runs with violations, 0/20 vs 16/25) is correct but
   secondary; say so.
5. **Rare-event counts**: eventual anomalies at k = 2.25 are 0/5 runs. Report anomalies per million reads with a
   Poisson upper bound, so that "none" has a confidence statement.

### 2.4 External validity — **sound only if the claims are restricted (currently overstated)**

What generalises:
- The threshold condition, for dependency-checking protocols with direct sends and fixed delays.
- The ceiling: held deliveries can occur only on violating (origin, destination) pairs. This holds including
  head-of-line and transitive holds, for sticky *and* waiting-moving clients. The team hedges with "ignoring
  head-of-line effects" (RelatedTheory.tex:174), which is unnecessary: an update queued behind a held one comes
  from the same origin and therefore travels on the same violating pair.
- Session wait ≈ d(a,b) per switch.

What does not generalise, and is untested:
1. **Out-of-band causality** (Lima et al.): any channel between clients outside the store acts as a nearly
   zero-delay edge, so it violates the triangle on *every* topology.
2. **Jitter.** It is 0 in all runs (DESIGN.md:19), so the "sharp" threshold is guaranteed by construction.
3. **Workload, key space and load.** E2 and E3 use only workload A, 1,000 keys, Zipf 0.99, 32 clients and zero
   think time. The rise from the threshold to the ceiling (1.6 → 10 → 28 → 33.7% for k = 2.25 … 4) depends on
   dependency *freshness* (RelatedTheory.tex Eq. 2.3), and freshness depends on all of these. Only the threshold
   location and the ceiling are workload-independent.
4. **Three replicas; full replication; no sharding.** In sharded stores (COPS-style), dependency checks span
   partitions.
5. **No failures or partitions.** The motivating claim "available under partition" is never exercised.
6. **Protocol class.** Global-stable-time protocols (GentleRain, Cure's stabilisation) are acknowledged
   (Results.tex:227-228).
7. **One laptop, shared clock, CPU saturation.**
8. **Client–replica latency is zero**, which governs the n-threshold of E3 (§2.2).

### 2.5 Reproducibility — **sound with caveats**

Good: specs, fixed shuffle seed, per-run seeds, `numbers.tex`, `SHA256SUMS`, source tarball, `CAMPAIGN.md`,
histories saved for E2 repetition 1, and a resumable runner.

Gaps:
- CAMPAIGN.md: "Git commit | 27e583a… (uncommitted changes: yes)". The refocused code that produced the citable
  data has no commit. **Commit and tag it** (e.g. `campaign-2026-11-28`) before the defence.
- `go test ./internal/runner` **does not build**: `internal/runner/host_test.go:21:14: undefined: hostBusy`
  (host.go was edited at 14:36, after the campaign). Implementation.tex:197 says "All tests pass."
- No LICENSE or CITATION.cff, yet paper/main.tex:73 says "The artifact is open source." Line 240 is a TODO.
- `other_cpu_cores` is invalid in this campaign (NOTES.md), but README.md:56-57 says "every run records the CPU
  time of other programs".
- The Go toolchain string is `go1.27.3-X:nodwarf5` (custom experiment flag). Fine, but record why.
- A few measured constants are typed by hand, against RESEARCH_PLAN.md:49 ("Never claim any number not in
  numbers.tex"): "about 0.2 ms per one-way hop … 4.43 ms round trip" (Methodology.tex:178-179); "11 of the 32
  clients" (Results.tex:87, a configuration fact and acceptable); "0.11% … about 4%" (Implementation.tex:244).
  Either generate them or cite the test or pilot they come from.

---

## 3. Research question and title

**Is the RQ well posed?** "When does causal consistency cost anything?" (README.md:6) is not well posed, and the
data answer it with "always". With sticky clients, on every topology, causal costs 3.1–12.4% throughput (E1),
+32% bytes and +10% CPU per operation (Results.tex:43-44 macros). What the study actually establishes is **when
causal consistency makes updates or clients *wait***, how much, and whether that waiting can be bounded and
predicted. The four report RQs (Introduction.tex:99-107) are closer to this and are answered by E1–E3. RQ1,
however, omits visibility, which is the cost the triangle actually controls.

**Is the title right?** "When Is Causal Consistency Free? Triangle-Inequality Violations and Client Switching in
a Replicated Key-Value Store" (main.tex:16; paper/main.tex:16) promises a regime where the cost is zero, and the
results contradict that. A committee member will open with this (Q1).

**Proposed titles** (first is my recommendation; check main.tex:14-15 — the department may require the registered
title, in which case use one of these as the subtitle):
1. *When Does Causal Consistency Wait? Triangle-Inequality Violations and Client Switching in a Replicated
   Key-Value Store*
2. *Measuring and Predicting Dependency and Session Waiting in a Causally Consistent Key-Value Store*
3. *The Triangle Inequality and the Switching Interval: A Verified Measurement of the Waiting Costs of Causal
   Consistency*

**Reformulated RQ.** *In a dependency-checking causal key-value store, beyond the fixed cost of its metadata,
under which network and client-movement conditions do updates and clients have to wait, how large is that
waiting, and can it be bounded and predicted from the delay matrix and a workload trace?*

| Sub-question | Experiment(s) | Primary metric |
|---|---|---|
| SQ1 What is the fixed (metadata) cost with sticky clients, and how does it grow with the write share? Does the topology change it? | **E1 only** (factorial: topology × workload) | throughput ratio with CI; CPU/op, bytes/op |
| SQ2 Does dependency waiting follow the triangle structure rather than the size of the delays, where is the threshold, and what does the waiting add to visibility? | E1 (geo3 vs asym6), E2 (k sweep) | held share; added visibility delay (mean, p50, p99); eventual anomalies per M reads |
| SQ3 How well do the a-priori ceiling and a trace replay with configured delays bound and predict waiting, including from an *eventual* trace (before deploying causal)? | E1 asym6 + E2 k > 2 (40 runs); cross-mode replay on eventual runs | MAE and relative error on non-trivial runs; ceiling vs measured |
| SQ4 How does the session waiting of moving clients scale with the switching interval, and does C/(L0 + d̄/n) bound throughput? | E3 | wait per switch / d̄; relative throughput with CI; T_switch/d̄ |
| SQ5 Did every run deliver its mode's guarantee, and where do eventual anomalies occur? | all | violation counts |

---

## 4. Overclaims, unsupported statements and inconsistencies

### 4.1 Overclaims and unsupported statements (quote, location, problem, fix)

| # | Location | Exact text | Problem | Fix |
|---|---|---|---|---|
| O1 | Abstract.tex:4-5; paper/main.tex:27-28; RelatedTheory.tex:41-42 | "Causal consistency is the strongest consistency model that a replicated data store can provide while remaining available during network partitions" | Stated as fact, with no citation in the abstract. The result is Mahajan, Alvisi & Dahlin (2011), *real-time* causal, under specific assumptions (see also Attiya et al. 2015). Introduction.tex:25-26 hedges correctly ("Lloyd et al. argue"). | "…is widely regarded as the strongest model that remains available under partitions [Mahajan 2011]" |
| O2 | Methodology.tex:292; Results.tex:48-49; Results.tex:203; Conclusion.tex:31; paper/main.tex:233; README.md:15; RESEARCH_PLAN.md:19 | "costs a few percent of throughput" / "the cost of causal consistency is a few percent of throughput" | Not defined. E1 gives 3.1–12.4%; pooled 3.1–13.4%. 11–13% is not "a few". This is the same kind of mismatch the earlier reviewer flagged (REVIEW_RESPONSE §3). | Replace with numbers: "3% (5% writes) to 12% (90% writes)". Or define the term in §4.10 ("a few percent" ≤ 5%) and then H1 is only partially supported. |
| O3 | Conclusion.tex:31-33; paper/main.tex:233-236 | "with sticky clients, causal consistency costs a few percent unless some direct link is slower than a two-hop path; and moving clients cost about one link delay per switch, which matters only if they switch every few hundred operations or more often." | (a) It implies that a triangle violation raises the throughput cost. It does not (asym6 ≈ uniform, tables/overhead.tex); it adds visibility delay. (b) "Few percent", see O2. (c) The n-threshold is testbed-specific (L0 = 0.77 ms, zero client latency). (d) It omits the assumptions (sticky, FIFO, direct sends, fixed delays, all causality through the store). | "With sticky clients, causal consistency costs 3–12% throughput (metadata) on any topology; updates additionally wait, delaying visibility by at most the slow direct path, only when some direct link is slower than a two-hop path, and then only on the pairs that violate it. A moving client waits about one link delay per switch, so switching costs under 10% once a client switches less often than about every nine mean link delays." |
| O4 | Results.tex:125-127; paper/main.tex:174-175 | "it is fully determined by the delay matrix and by how fresh the clients' dependencies are, and an operator who knows the delay matrix can bound it in advance (the ceiling) or predict it from a trace" / "Dependency waiting is thus fully determined by the delay matrix and dependency freshness." | (a) "Fully determined" is a claim about all systems, drawn from an emulator with fixed delays and no jitter. (b) Out-of-band dependencies (Lima et al.) are not determined by the matrix. (c) The ceiling also needs per-origin write shares (it is 33.8%, not 33.3%, precisely because of the 11/11/10 client split). (d) A causal trace is not available before deploying causal. | "…in our testbed is explained, to within 0.03 pp on the runs where it occurs, by the configured delays and the freshness of the recorded dependencies. A trace from the eventual mode predicts it to within ~2 pp (§4.7)." |
| O5 | Results.tex:165-166 | "the slowdown is entirely explained by waiting for the client's causal past." | It contradicts Results.tex:162-163 three lines earlier: "clients that move at random also leave some replicas briefly busier than others, which costs a little more". Also, eventual throughput itself drops 9–12% with switching (`\DswUniEvDrop`, `\DswGeoEvDrop`), and that drop is unexplained. | "…the total session wait is predicted to within 1.5%; the residual slowdown includes load imbalance from random moves, which also lowers eventual throughput by up to 12%." |
| O6 | Results.tex:174-177 | "it holds for clients that switch replica every few operations … but not for clients reassigned every few hundred operations or less often, for which the cost approaches the few percent of the sticky case." | **False for this data on geo3.** At n = 256 causal is still `\DswGeoRelTwoFiftySix` = 13% below sticky and 1.24× slower than eventual; within 10% only from n = 1,024. On geo3 at n = 16 and n = 64, causal is 4.4× and 1.64× slower, so movement dominates well beyond "every few operations". The "sticky case" is itself 13%. | State it per topology, and in time units (T ≥ ~9·d̄). |
| O7 | paper/main.tex:194-195 | "Client movement therefore dominates causal consistency's cost only when clients switch every few operations, as with per-request load balancing." | Same as O6 (geo3, n = 16: 4.4×; n = 64: 1.64×). It also contradicts paper/main.tex:235-236 ("matters only when they switch every few hundred operations or more often"). | Same as O6. |
| O8 | Abstract.tex:21-23; paper/main.tex:39-41; Conclusion.tex:23 | "the cost falls with the number $n$ of operations between switches as a closed-form bound predicts" / "the cost follows a closed-form bound" / "as the bound … predicts" | The bound is loose by up to 97% at small n (REPORT.md: "measured exceeds it by up to 97%"; n = 1 uniform: bound 2,972 vs measured 5,846). It "holds" 12/12 only with E3's own baseline (§2.1). | "…stays above (within 7% for n ≥ 256) an approximate closed-form lower bound." |
| O9 | paper/main.tex:103 | "$C$ clients achieve at least about" | "At least about" is self-contradictory. | "approximately at least" → choose one: "approximately" (model) or "at least (if L0 does not grow)" |
| O10 | Methodology.tex:294-297 (H2); paper/main.tex:86; RelatedTheory.tex:145-147 | "no update waits for a dependency … on any topology that satisfies the triangle inequality" / "On any topology without one, however large its delays, sticky clients never wait." | k = 2 satisfies the triangle inequality with equality, yet 0.01% of updates were held (max `\DtriMaxBelow` = 0.014%). Strictly, the hypothesis as written is falsified. | Write "strictly satisfies (by more than the timing noise)". Add jitter to the assumptions. |
| O11 | Results.tex:89-90; paper/main.tex:157-158 | "The tiny residue at $k \leq 2$ reflects timing variations of about 0.2~ms per hop in the emulator" / "The residue at $k = 2$ comes from $\approx$0.2\,ms emulator timer noise per hop, which breaks exactly-equal triangles." | Unsupported causal attribution, and the paper states it as fact. 0.2 ms is the *mean* overhead (Methodology.tex:178). A constant overhead makes the 2-hop path *slower* (2 × 0.2 vs 1 × 0.2 ms), which prevents overtaking. Only the *spread* could cause the residue, and the spread was not measured. Goroutine scheduling delay on saturated replicas (GOMAXPROCS = 2) is an equally plausible cause. The residue occurs only at k = 2 (k = 1.5 and 1.75: 0.00). | "We attribute the residue at k = 2 (exact equality) to variable delivery delays (timer wake-up or scheduling on saturated replicas); the replay, which assumes exact delays, predicts 0." |
| O12 | Results.tex:217-219 | "which points to the laptop's power management during the last hour of the campaign rather than to the protocols. Because the order of runs was randomized, this variation widens the confidence intervals of E3 but favours neither mode." | (a) Randomisation removes bias only in expectation. With 5 runs and a 10-minute slow stretch it can and does shift a cell. RESEARCH_PLAN.md:113 itself records that the trial's 0.9× on geo3 "came from disturbed eventual runs". (b) Randomisation was within experiments only, so E3 as a whole is confounded with the slow period, and its sticky baseline differs from E1's (§2.1). | Rewrite: "…E3 ran last, during a period of reduced core frequency; its sticky cost (13%) is higher than E1's (7%) for the same configuration, so we compare E3 configurations only with E3's own baseline and give the sensitivity in Table X." Better: rerun E3 (B3). |
| O13 | Methodology.tex:307-308 | "after 18 discarded short runs that bring the machine to a steady temperature." | Contradicted by NOTES.md (power or thermal limits after ~1.5 h). | "…to warm the machine up (this did not prevent a slowdown after ~1.5 h, §6.10)." |
| O14 | LiteratureReview.tex:40-43 | "Their visibility measurements are, in addition, mostly taken on topologies whose triangle structure is not reported, so a reader cannot tell whether the waiting they observed was a property of the protocol or of the network." | A sweeping claim about other papers, with no evidence. Cure, Saturn and POCC run on named EC2 regions whose latencies are public. | Soften to "…do not analyse their topologies' triangle structure" and give two concrete examples, or delete. |
| O15 | Introduction.tex:44-45; Results.tex:104-105; paper/main.tex:58 | "such violations are common between cloud regions and on the Internet" → "the condition is likely to matter in real deployments" | Network-RTT violations ≠ replication-delay violations (Lima et al. §3.1). Small violations matter only if dependencies are fresher than the violation margin (Eq. 2.3). | Add: "…provided the replication delay follows the network delay and dependencies are fresher than the violation margin." |
| O16 | Conclusion.tex:42-44; paper/main.tex:67-69 | "A parameter-free prediction … validated against the buffer's and the replicas' own counters on every run" | "Validated on every run" includes 120 runs where 0 = 0 trivially (§2.3). The replay re-implements the buffer rules and is fed the run's own history, whose read timings already reflect the real deliveries. It is a trace-driven consistency check, not an a-priori prediction. | "a trace-driven replay that reproduces the buffer's holds from configured delays alone (MAE 0.03 pp on the 40 runs where holds occur) and predicts them from an eventual-mode trace (§…)". |
| O17 | paper/main.tex:73 | "The artifact is open source." | No LICENSE file; URL is a TODO (line 240). | Add a licence and a URL, or say "will be released". |
| O18 | Implementation.tex:197 | "All tests pass." | Currently false: `internal/runner` test build fails (`host_test.go:21: undefined: hostBusy`). | Fix the build, then keep the sentence. |
| O19 | Abstract.tex:17; paper/main.tex:35-36 | "rising to the ceiling of \DtriCeil\% that the topology allows" / "a ceiling of \DtriCeil\% set by the topology" | 33.8% is computed from the run's write mix (`predict.go` `Possible`). The topology alone gives 1/3 (`TIVPairFraction`). Results.tex:86-87 explains this correctly. | "…the ceiling set by the topology and the per-replica write share (33.8%)". |

### 4.2 Are "few percent", "small", "negligible" defined? — **No.**

| Term | Where | Data | Recommendation |
|---|---|---|---|
| "a few percent" | see O2 (7 places) | 3.1–13.4% | Replace with numbers. |
| "small" | README.md:22 ("is small unless they switch every few hundred operations"); RESEARCH_PLAN.md §4 ("replay error is small", "bound shortfall small") | — | Use the analysis's own 10% criterion and name it. |
| "negligible" | Methodology.tex:299-300 (H3: "the cost becomes negligible once $\bar d/n$ is small compared with $L_0$"); RESEARCH_PLAN.md:57 | operationalised in analysis as "within 10%" (report.py:537) | State in H3: "within 10% of sticky throughput (upper 95% bound)". 10% is not "negligible"; call it "within 10%". |
| "sharp" | Results.tex:82 | 0.014% vs 1.59%, a 161× jump | Fine. Define it once as "max below < min above". |
| "about a third" | Results.tex:57 | 33.8–34.0% | Fine. |

### 4.3 Are the theory's assumptions stated where the claims are made?

Assumptions the triangle claim needs: **A1** sticky clients, **A2** FIFO links, **A3** every update sent directly
from its origin (no relaying), **A4** fixed delays (no jitter) and equal processing on both paths, **A5** all
causality passes through the store (no out-of-band channel), **A6** dependency-checking (not GST) protocol, **A7**
full replication.

| Location of claim | A1 | A2 | A3 | A4 | A5 | A6 | A7 |
|---|---|---|---|---|---|---|---|
| RelatedTheory.tex:143-147 | ✓ | ✓ | ✓ | ✓ | ✗ | ✓ (l. 200-203) | implicit |
| DESIGN.md:77-80 | ✓ | ✓ (l. 61) | ✗ | ✗ | ✗ | ✗ | ✗ |
| paper/main.tex:77-86 (Condition) | ✓ | ✓ | ✗ | ✗ | ✗ | ✗ (only in Threats l. 228) | ✗ |
| Abstract.tex:15-18; paper abstract | observational wording, acceptable | | | | | | |
| README.md:15-17 (finding 1) | ✓ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ |
| Conclusion.tex:31-33; paper/main.tex:233-235 (practical rule) | ✓ | ✗ | ✗ | ✗ | ✗ | ✗ | ✗ |
| Switching bound, RelatedTheory.tex:221-225 | triangle ✓ | — | — | — | ✗ | — | — |

**A5 is missing everywhere.** A4 is missing in the paper's theory; RESEARCH_PLAN.md:48 itself requires "say … that
delays were fixed (no jitter)". The switching model's assumptions are unstated: L0 does not change with n, clients
are uniformly spread over replicas, and the client–replica latency is zero.

### 4.4 Inconsistencies between the report and the paper

| Topic | Report | Paper | Fix |
|---|---|---|---|
| Residue at k = 2 | hedged, "reflects" (Results.tex:89) | stated as fact, "comes from" (l. 157) | Use O11's wording in both. |
| When movement dominates | "every few operations … not … every few hundred" (Results.tex:175-176); "matters only if … every few hundred operations or more often" (Conclusion.tex:33) | "only when clients switch every few operations" (l. 194-195) and "every few hundred operations or more often" (l. 236) | Three different thresholds. Use one data-based statement (O6). |
| Theory assumptions | A1–A4 stated | A1, A2 only | Add A3–A5 to paper §II. |
| Related work | Paxi, Vogels; no Anna, Bolt-on, Zennou, Ouyang, Viotti | Anna, Bolt-on, Zennou, Ouyang, Viotti; no Paxi | Align the two; the report should be a superset. |
| Bound wording | "lower bound … apart from second-order effects" (RelatedTheory.tex:223-225) | "at least about" (l. 103) | O9. |
| Contribution 5 (audit) | present (Conclusion.tex:51-52) | absent | Fine for the paper, but say why. |

### 4.5 Inconsistencies between the docs and the code or specs

| Item | Docs | Code / spec | Verdict |
|---|---|---|---|
| Run counts | 90 + 90 + 140 = 320 (README:68-70, Methodology Table 4.6, paper l. 126-128) | e1: 2×3×3×5 = 90; e2: 2×9×5 = 90; e3: 2×2×7×5 = 140 | **consistent** |
| E2 levels | README:69 "k ∈ {1 … 6}" | 9 levels {1, 1.5, 1.75, 2, 2.25, 2.5, 3, 4, 6} | README is imprecise; list them (as Methodology.tex:322 does). |
| Switching formula | C/(L0 + d̄/n), with d̄ = mean link delay (DESIGN:89-91, RelatedTheory.tex:217, report.py:489, 508) | e3_switching.yaml:7-8: "C / (L0 + W/n), where … W the mean wait per switch" | **inconsistent**. Pick one. Better: report both — the d̄ version (a-priori bound) and the W version (consistency check with the measured wait). |
| Derivation of C/(L0 + d̄/n) | Little's law, wait ≤ d(a,b) under the triangle inequality (RelatedTheory.tex:208-229) | — | **Defined and derived.** Missing: the assumption that L0 is independent of n, and the 0.2 ms emulator overhead per hop. The "9 d̄/L0" corollary is correct. |
| Triangle-pair ceiling | "2 of 6 pairs (≈ 1/3)" (DESIGN:81-82) | `TIVPairFraction` (topology only) vs `Possible` (run's write mix); the text uses the latter | Name which one is meant. |
| Ceiling and head-of-line blocking | "ignoring head-of-line effects" (RelatedTheory.tex:174) | `predict.go` Held ≤ Possible always for sticky clients | Drop the hedge; add a one-line proof. |
| "Every run records the CPU time of other programs" | README:56-57; RESEARCH_PLAN:83-84 | invalid in this campaign (NOTES.md) | Qualify. |
| Netem jitter | "± optional uniform jitter, 0 in all experiments" (DESIGN:19) | `--jitter` flag exists | consistent |
| Outbox | "batched (≤ 256) … FIFO" | outbox.go: no flush timer, no in-flight cap, sends as soon as pending | consistent; good (no artificial queueing) |
| Session wait | notification-based (`buffer.Wait`), not polling | consistent | good |
| Campaign duration | "≈ 2.5 h" (README:43, Appendix l. 14), "≈ 2.6 h" (RESEARCH_PLAN:62, 71) | 12:03–14:02, plus warm-up | trivial; harmonise |

### 4.6 RESEARCH_PLAN.md §4 checklist — status against campaign-2026-11-28, and completeness

| Checklist item | Data | Status |
|---|---|---|
| "0 histories capped, 0 runs failed" | 0 / 0 | ✓ holds |
| Timing stability: "no (or very few) runs flagged … If a block of runs is flagged, find the cause, then rerun that experiment." | 4 runs flagged, **all E3**; 17/64 configs > 10% spread; frequency correlation r = 0.94; other-CPU invalid | ✗ **The plan's own rule says rerun E3.** |
| §6.2: "sticky cost is positive and grows with the write share (B < A < W). If a range is negative or overlapping, rewrite H1's verdict, and the abstract's 'cost X–Y%'" | Pooled: A 7.2–13.4% overlaps W 10.9–12.4%. E1 alone: B < A < W on every topology | ✗ **Triggered.** Rewrite on E1 only. |
| §6.3: uniform/geo3 ~0%, no anomaly; asym6 ~1/3, anomalies in every run | 0.00 / 0.00; 0/30 runs; 33.8–34.0%; 15/15 | ✓ holds |
| §6.4: sharp threshold; Fisher p < 0.05 | 0.014% vs 1.59%; p = 3.8 × 10⁻⁶ | ✓ holds |
| §6.5: MAE well under 1 pp | 0.01 pp (all), 0.03 pp (non-trivial) | ✓ holds; report the non-trivial figure |
| §6.6: wait ≈ d̄ for n ≥ 4; shorter at n = 1; bound shortfall small; eventual drop ≈ 10%; causal/eventual at n = 256 ≥ 1 | 93% / 98% of d̄; 52% / 55% at n = 1; 0.0%; 9% / 12%; 1.15 / 1.24 | ✓ holds, but bound and Nten are baseline-sensitive (§2.1) |
| Abstract, conclusion, hypothesis table re-read | — | ✗ several sentences fail (below) |

**The checklist is incomplete.** These outcome-dependent sentences are not on it, and several fail on the current
data:
- Results.tex:174-177 "not for clients reassigned every few hundred operations … approaches the few percent of the
  sticky case" — **fails** on geo3 (O6).
- paper/main.tex:194-195 "only when clients switch every few operations" — **fails** (O7).
- Conclusion.tex:31-33 and paper/main.tex:233-236, the practical rule — **fails** (O2, O3).
- Methodology.tex:292, Results.tex:48-49 and 203, README.md:15: "few percent" — **fails** for A/W.
- Results.tex:89-90 and paper/main.tex:157-158: residue explanation — unverified (O11).
- Results.tex:113-115 "The direct overtaking condition alone accounts for most of the waiting" — holds (31.3 of
  33.8%), but it is outcome-dependent.
- Results.tex:146-153, the explanation of the shorter wait at n = 1 — post hoc; holds.
- Results.tex:162-166 "costs a little more" vs "entirely explained" — internally inconsistent (O5).
- Results.tex:168-170, the eventual drop, unexplained.
- Results.tex:213-219, "last hour", "widens the confidence intervals of E3 but favours neither mode" — **fails**
  (O12).
- Methodology.tex:307-308 "steady temperature" — **fails** (O13).
- Results.tex:84-87 "levels off at … k = 6 … slightly above one third because 11 of the 32 clients start on the
  middle replica" — holds (it already levels off at k = 4).
- Conclusion.tex:26-28, RQ4: "only on triangle-violating topologies … only when clients moved" — holds.
- Abstract.tex:20-21: "\DswUniSlowOne{} to \DswGeoSlowOne{}" assumes uniform < geo3 — holds (7.5 < 32.7).
- REVIEW_RESPONSE.md:45-47 "within 10% of sticky-client throughput from n = …" — baseline-sensitive.

### 4.7 Lima et al. (2023) — what it changes and where to add it

Lima et al. observe on S3, DynamoDB and MongoDB, with two replicas, that a writer client that tells another
client about an object out of band can outrun replication. In their notation, the path S → C1 → C2 → R is faster
than S → R, because the triangle inequality does not extend to "message processing and propagation times"
(§3.1). They propose client-side read strategies (source-first, local-then-source, both at once) that trade
latency against per-request cost.

It does not overlap C1–C3, but it bounds the scope of C1 and of the practical rule.

1. **Missing assumption A5.** TriConsist's triangle argument assumes every dependency is created through the
   store: read-from or session order. An out-of-band channel adds a third path with delay ≈ 0. Its triangle,
   d(origin, m) > 0 + d_client→m, is violated on every topology with non-zero replication delay. A causal store
   cannot enforce such a dependency unless the application passes the causal context along with the message.
   (COPS-style context passing does this; Lima et al. pass "name, version, source region and creation time".)
   **Without that, "no waiting and no anomaly under the triangle inequality" holds only for anomalies observable
   in the store's own history.**
2. **Replication delay ≠ network delay.** Lima's violations come from replication pipelines, not geometry. This
   supports adding a "replication-delay matrix" caveat to O15.
3. **Positive link to E3.** A moving client is the in-band version of Lima's scenario: the dependency travels
   with the client, the store sees it, and it makes the client wait (≈ d(a,b)). Lima measures the case where the
   dependency travels outside the client's session and the reader must find the version itself. Saying this in
   one sentence makes E3's framing stronger.

Where to add it:
- **RelatedTheory.tex §2.5.1** after l. 146: add A5 to the list of assumptions, plus one sentence on out-of-band
  channels.
- **LiteratureReview.tex §3.3** after l. 56, and Table 3.1: add a row "Lima et al. 2023 | client-side causal
  reads on S3/DynamoDB/MongoDB | observes client-path violations | – | – | –".
- **Results.tex §6.10 Threats.**
- **paper/main.tex**: §II Condition (one clause), §V Related Work ("Topology and client movement"), §VI Threats.
- **README.md:15-17** (finding 1) and Conclusion.tex:31.

Suggested sentence for the theory chapter: *"The argument assumes that every causal dependency is created through
the store. If clients also communicate directly, for example by sending a link to a newly written object, that
channel is a path of almost zero delay, which violates the triangle inequality on any topology; Lima et
al.~\cite{lima2023efficient} observe exactly this on commercial geo-replicated stores. A causal store can respect
such dependencies only if the application forwards its causal context with the message; our experiments contain
no such channel."*

### 4.8 Missing related work the committee may know

- **Mahajan, Alvisi, Dahlin, "Consistency, Availability, and Convergence"** (UTCS TR 2011): the source of the
  "strongest available model" claim (O1).
- **Didona, Guerraoui, Wang, Zwaenepoel, "Causal Consistency and Latency Optimality: Friend or Foe?"**
  (PVLDB 2018): directly about *what causal consistency costs* (throughput vs latency-optimal reads). Its absence
  is the most conspicuous gap for this RQ.
- **Bailis, Fekete, Ghodsi, Hellerstein, Stoica, "The Potential Dangers of Causal Consistency and an Explicit
  Solution"** (SoCC 2012): metadata and visibility costs; explicit vs potential causality, which is relevant to A5
  as well.
- **Du et al., GentleRain (SoCC 2014)** and **Orbe (SoCC 2013)**: GentleRain is discussed in the text
  (RelatedTheory.tex:201) but not cited directly.
- **Ahamad et al., "Causal Memory" (Distrib. Comput. 1995)** and **Ladin et al., lazy replication (TOCS 1992)**:
  the protocol lineage. DESIGN.md:68 names Ladin, but the report does not cite it.
- Optional: Occult (NSDI 2017, slowdown cascades, a visibility-waiting effect); Okapi / Wren (Didona,
  Spirovska).

---

## 5. Earlier review (REVIEW_RESPONSE.md): is each point resolved?

| # | Earlier criticism | Response | Verdict |
|---|---|---|---|
| 1 | Verification overstated; capped histories | Uncapped; counts generated; warning in REPORT.md | **Resolved.** 0 capped, 250 M operations checked. Small caveat: "causal+" is checked as CC bad patterns plus an LWW-arbitration check (`verify/causal.go:21-26`) plus final-state convergence, not as a full CCv characterisation. Say so once in §2.7. |
| 2 | Wrong run count | Counts generated from data | **Resolved** (320 = 90 + 90 + 140, matching the specs). |
| 3 | Wrong overhead range | min–max generated; per workload; Holm | **Partially resolved.** The numbers are generated, but the *words* ("a few percent", O2) contradict them again, which is the same failure mode. The pooled range mixes E3's drifted sticky runs (13.4%) with E1's (7.3%) for the same configuration. The response's "The text explains that the cost grows with the share of writes" is true for E1 only. |
| 4 | Client-movement claim too broad | E3 switching sweep; bound; replay | **Partially resolved.** E3 is the right experiment, but the new qualifier is again over-broad and inconsistent between documents (O6, O7). The "within 10% from n = …" values promised in the response are baseline-sensitive (§2.1). |
| 5 | Limited novelty | Condition credited to 1995 work and Saturn; replay and switching added | **Partially resolved.** The credit is now honest. But (a) the replay's accuracy is advertised over 160 runs, 120 of them trivial; (b) the replay re-implements the buffer's rules, so its agreement mainly shows that the emulator and runtime add no other source of waiting; (c) the related-work gap misses Didona 2018, Bailis 2012 and Lima 2023. The contribution is a careful, verified measurement plus a model-consistency check. That is publishable at a workshop if framed honestly. |

---

## 6. The 15 hardest committee questions

Each entry has three parts: the question, what a strong answer must contain, and where the evidence is (or that
it is missing).

**Q1. "Your title asks when causal consistency is free. Your Table 6.2 shows 3–12% throughput, +32% bytes and
+10% CPU on every topology. When is it free?"**
- *Strong answer:* "Never in CPU and bytes. The point is that it is free of **waiting**, and therefore of visibility
  cost, whenever the triangle inequality holds and clients are sticky. We have retitled accordingly." Then give the
  fixed-cost numbers by write share.
- *Evidence:* tables/overhead.tex, Results.tex §6.2. The title change is missing (§3).

**Q2. "With fixed emulated delays and no jitter, isn't E2 a tautology? The 1995 papers already prove that no
message can overtake. What did you learn that the theorem did not tell you?"**
- *Strong answer:* "The theorem says *whether*. We measured *how much* and *what it costs*." Then give:
  - the rise from the threshold to the ceiling (1.6% → 10% → 28% → 33.7% for k = 2.25 … 4), which depends on
    dependency freshness;
  - that eventual anomalies lag buffering (0/5 runs at 2.25, 1/5 at 2.5, 5/5 at 3) because of the freshness
    window;
  - that visibility cost keeps growing after the share saturates (p50 24 → 44 ms from k = 4 to 6), while p99 stays
    bounded by the slow link;
  - that the implementation adds no other waiting (the replay matches).
  Acknowledge that jitter is the untested, non-trivial case.
- *Evidence:* tables/triangle.tex. Jitter is **missing** (the code supports `--jitter`).

**Q3. "The replay applies the same rules as your buffer. Isn't 0.01 pp agreement just your code agreeing with
itself? And 120 of your 160 runs cannot wait at all."**
- *Strong answer:*
  - The replay is independent code. It uses configured delays, not measured arrival times, so agreement means the
    emulator, gRPC, batching and CPU scheduling add no extra holds.
  - On the 40 runs where holds occur, the MAE is 0.03 pp (max 0.19 pp, mean relative error 1.2%).
  - It is a trace-driven consistency check, not an a-priori model.
  - The genuinely predictive result is the *eventual-trace* replay (Q4).
- *Evidence:* predict.go; the non-trivial-subset figures are **missing** from the documents (I computed them from
  runs.csv).

**Q4. "Can an operator predict waiting before switching to causal? Your replay needs a trace of the causal
system."**
- *Strong answer:*
  - The ceiling needs only the delay matrix and the per-replica write shares.
  - The replay can run on an **eventual-mode** trace: "in eventual mode its result says how many deliveries
    *would* have been held" (Implementation.tex:176-177).
  - On this campaign, eventual traces predict causal's measured share as 1.93 vs 1.63% (k = 2.25), 11.79 vs 10.05%
    (2.5), 29.31 vs 27.85% (3), 33.67 vs 33.72% (4) and 33.73 vs 33.76% (6), from E2 runs.csv. The slight
    overestimate is plausible because causal waiting makes dependencies slightly older.
- *Evidence:* data exist in `results/campaign-2026-11-28/e2_triangle/runs.csv` (`predicted_held` for eventual
  rows), but they are **not reported anywhere**. This is the cheapest strong upgrade to C2.

**Q5. "Alice posts a photo and sends Bob the link on WhatsApp. Bob's replica hasn't got it. Does your 'no
waiting, no anomaly under the triangle inequality' still hold?"**
- *Strong answer:*
  - No. The out-of-band channel is a near-zero-delay path, so the triangle is violated on every topology.
  - Causal consistency covers this only if the application forwards its causal context.
  - Lima et al. (2023) observed exactly this on S3, DynamoDB and MongoDB.
  - Our claim is restricted to dependencies created through the store.
  - E3 is the in-band analogue: the context travels with the client, and the store makes it wait.
- *Evidence:* **missing** (§4.7).

**Q6. "The same configuration, uniform/A/sticky, costs 7.3% in E1 and 13.4% in E3. Which is right, and what does
that do to your H1 range of 3.1–13.4%?"**
- *Strong answer:*
  - E3 ran last, during a stretch of reduced core frequency (r = 0.94 between throughput deviation and frequency).
  - Randomisation was within experiments, not across them.
  - H1 is therefore evaluated on E1, the factorial design built for it: 3.1–3.4% (B), 7.3–7.7% (A),
    10.9–12.4% (W), monotonic in the write share on every topology.
  - E3's sticky runs serve only as E3's internal baseline.
- *Evidence:* REPORT.md "Workload A in E1 and E2 only"; NOTES.md. The documents still pool (**fix**).

**Q7. "Your 'within 10% of sticky from n = 64' and 'measured ≥ bound in 12/12': do they survive if E3's sticky
baseline is as low as Q6 suggests?"**
- *Strong answer:* Either the rerun E3 data, or a sensitivity table. With E1's baseline, n_10% on uniform moves to
  1,024 and the bound fails in 3 of 12 configurations, by up to 7.5%. CIs on the relative throughput show that
  n = 64 (9 ± ~6%) is not resolved. Then state which conclusion is robust: the wait per switch ≈ d̄ (93–98%), the
  qualitative 1/n decay, and the session-wait replay within 1.5%.
- *Evidence:* **missing** (§2.1 arithmetic). This is blocking.

**Q8. "Where exactly do the 7–12% go? Is it intrinsic to causal consistency or to your implementation?"**
- *Strong answer:* A CPU profile of the causal vs eventual write and read paths. Candidates:
  - encoding of the 3 dependency entries (+32% bytes/op);
  - `Covers` taking the replica-wide buffer mutex on **every read**, while eventual reads take a sharded lock;
  - `Observe(deps)` under the write lock;
  - an own-origin dependency entry that receivers ignore.
  Then say which could be removed: atomic VV reads, sending N−1 entries.
- *Evidence:* **missing**. CPU/op is reported (+10%), but there is no attribution.

**Q9. "One laptop, user-space delays, clients with zero latency: why should anyone believe this says anything about
geo-replication?"**
- *Strong answer:*
  - The claims that matter depend only on the relative delay structure: the threshold, the ceiling, the replay
    and the wait per switch ≈ d(a,b).
  - Absolute throughput and the n-threshold are testbed-specific.
  - Name the specific gaps: the kernel TCP sees loopback (no cwnd dynamics), no jitter, loss or bandwidth limits,
    a shared clock, CPU-saturated replicas, and replication-pipeline delays that are absent here (Lima).
  - Point to future work with a measured cloud matrix.
- *Evidence:* partly in Results.tex §6.10. The TCP and pipeline points are **missing**.

**Q10. "Who switches replicas every operation across 10–60 ms links? And with L0 = 0.77 ms because clients sit next
to the replica, your 'few hundred operations' is meaningless for real clients."**
- *Strong answer:*
  - Switching every operation happens only with per-request load balancing across distant replicas, which is
    unusual. It serves as the worst case.
  - State the result in time: relative cost = d̄/(T + d̄), with T the time between a client's switches. "Within
    10%" needs T ≥ ~9·d̄ (≈ 90 ms on uniform, ≈ 400 ms on geo3), independent of client latency.
  - The measurements agree: uniform is within 10% from one switch per ~49 ms of work, geo3 from ~771 ms (with the
    resolution caveat).
- *Evidence:* RelatedTheory.tex:226-227 has "n ≥ 9 d̄/L0", and `\DswUniNtenMs` exists. The time-based framing is
  **missing**.

**Q11. "How does the curve between the threshold and the ceiling depend on the workload? You only used workload A,
1,000 hot keys and 32 clients."**
- *Strong answer:* Eq. 2.3: a write waits if its dependency is younger than (k−1)·d. More keys, less skew, think
  time or fewer clients make dependencies older, so the curve shifts right. The threshold and the ceiling do not
  move. Best: show it, for example by replaying the same E2 histories with other k, or by a small E2 variant with
  uniform keys or 10,000 keys.
- *Evidence:* **missing** (a stated limitation at best).

**Q12. "Your result is for a dependency-vector protocol. COPS, Cure, GentleRain and Saturn are what people deploy.
What carries over?"**
- *Strong answer:*
  - COPS-style explicit dependency checking: the triangle condition carries over, and the ceiling still holds.
  - GST protocols (GentleRain, Cure's stabilisation): waiting is governed by the farthest replica and does not
    follow the triangle at all.
  - Saturn: the tree's paths define the effective matrix.
  - Partial replication or sharding: dependency checks across partitions are not covered.
- *Evidence:* Results.tex:226-228 (one sentence). Expand it.

**Q13. "How do you know your checker would catch a violation, and what exactly does 'causal+' mean in your
checker?"**
- *Strong answer:*
  - The four CC bad patterns are checked for differentiated histories (Bouajjani).
  - CausalStale (an LWW read older than a same-key write in its causal past) catches the classic anomaly under
    blind writes.
  - Final-state convergence is checked via `/state`.
  - Hand-built anomalous histories exercise each pattern (`verify_test.go`), and the negative control reports
    928 k violations.
  - Limits: not a complete CCv characterisation; monotonic writes and writes-follow-reads are only implied.
  - Break down the counts by pattern.
- *Evidence:* verify/causal.go:11-26; tables/verification.tex (no per-pattern split).

**Q14. "Five runs, drift correlated in time, Welch tests, Holm over 20 comparisons: why not a blocked or paired
design, and why a Fisher test for a deterministic threshold?"**
- *Strong answer:*
  - The run is the unit (Hoefler & Belli). Cells are 5 runs each; E1/E2 have a CV of 0.5–1.3%, so the tests
    have ample power there.
  - Drift affects E3, and the fix is blocking: run each (configuration, repetition) pair eventual and causal
    back-to-back in random order, analyse the paired ratio, and interleave experiments.
  - The threshold claim rests on max-below vs min-above. Fisher only confirms that the eventual anomaly onset is
    not chance.
- *Evidence:* Methodology.tex §4.9; the design change is **missing**.

**Q15. "The motivation is that causal consistency stays available under partitions, yet you never partition the
network or crash a replica. And is causal really 'the strongest' such model?"**
- *Strong answer:*
  - Partitions are out of scope: availability under partition is a known property (COPS, Mahajan et al.), and
    this study measures cost in normal operation.
  - The outbox's reconnect and retransmit path is tested but not exercised in the campaign.
  - Cite Mahajan et al. for "strongest", with its precise assumptions.
- *Evidence:* Introduction.tex §1.7 (scope). Mahajan is **not cited** (O1).

*Reserve questions:*
- "Eventual throughput falls 9–12% when clients switch. Why, and doesn't that same effect sit inside causal's
  slowdown?"
- "Is the 33.8% ceiling a closed form or an empirical count?" (O19)
- "Your campaign code isn't committed. Which code produced the numbers?" (CAMPAIGN.md)
- "With 5 replicas and a real matrix with 28–57% violating pairs, what ceiling would you predict?"
  (`TIVPairFraction` is general, but no such case was run.)

---

## 7. Ranked required changes

### Blocking (before the defence and before any submission)

| # | Change | Files / sections |
|---|---|---|
| B1 | **Reframe the title and the RQ** around waiting, not "free" (§3). **Delete every "a few percent"** and replace it with numbers. Rewrite the practical rule to separate the fixed metadata cost (any topology) from waiting (triangle-violating pairs; visibility, bounded by the slow path), and state the switching threshold in time units. | main.tex:16; paper/main.tex:16; README.md:1, 6, 15-23; RESEARCH_PLAN.md:19, 55-57; Introduction.tex §1.6; Methodology.tex:292-301 (H1, H3); Results.tex:48-49, 174-177, 203; Conclusion.tex:12-33; paper/main.tex:27-43, 194-195, 233-237 |
| B2 | **Evaluate H1 on E1 only** (the factorial design for it). Report E3's n = ∞ cost separately with the drift explanation. Change `report.py overhead()` so that `\DovhMin`/`\DovhMax` and the per-workload ranges come from E1, keeping a separate macro for the pooled range if wanted. | analysis/report.py:220-241; Abstract.tex:13-14; Results.tex §6.2 l. 37-44; Table 6.x (hypotheses) l. 190; paper/main.tex:33, 144-146 |
| B3 | **Make E3's conclusions robust.** Preferred: rerun E3 alone after a cool-down, as the plan's own rule requires (RESEARCH_PLAN.md:101-102). The user runs benchmarks; the lead prepares. Alternatively, interleave or block eventual and causal pairs. At minimum, add (a) CIs on relative throughput and slowdown, (b) an n_10% criterion based on the CI, (c) a statement that n is sampled at ×4, and (d) a sensitivity line with E1's sticky baseline. Remove "favours neither mode" and "steady temperature". | experiments/e3_switching.yaml (unchanged); analysis/report.py:480-545; Results.tex §6.6 l. 155-172, §6.10 l. 211-219; Methodology.tex:305-310; paper/main.tex:185-195, 224-226 |
| B4 | **Add assumption A5 (all causality through the store) and cite Lima et al. 2023**, wherever the triangle claim is made (§4.3, §4.7). Add A3/A4 to the paper's theory section. | RelatedTheory.tex §2.5.1 (after l. 146); LiteratureReview.tex §3.3 and Table 3.1; Results.tex §6.10; README.md:15-17; Conclusion.tex:31; paper/main.tex:77-86, 212-217, 223-230; refe.bib and references.bib |
| B5 | **Report the replay honestly.** Give the MAE and relative error on the 40 runs where holds can occur, plus the all-runs figure. Add the **eventual-trace → causal prediction** (data exist). Rename it a "trace-driven replay", and remove "fully determined" and "entirely explained". | analysis/report.py:289-304; Results.tex §6.5 l. 107-127, l. 164-166; Conclusion.tex:42-44; paper/main.tex:67-69, 170-175; Abstract.tex:18-20 |
| B6 | **Fix false or unsupported sentences**: O11 (residue cause), O12 (randomisation), O13 (temperature), O10 (H2 "strictly"), O5 (internal contradiction), O6/O7 (geo3). | as listed in §4.1 |
| B7 | **Artifact integrity before the defence**: fix the build break in `internal/runner/host_test.go:21`; commit and tag the exact campaign source; add a LICENSE (or drop "open source"). | internal/runner/host.go, host_test.go; repo root; paper/main.tex:73, 240; Implementation.tex:197 |

### Should (strongly recommended)

| # | Change | Files / sections |
|---|---|---|
| S1 | Make **added visibility delay** (causal − eventual: mean, p50, p99) the primary cost metric for RQ2, alongside the held share. Mention it in the abstract (e.g. asym6/A median 10.6 → 44.1 ms, p99 unchanged). | Abstract.tex; Results.tex §6.3-6.4; tables/topology, triangle; paper §IV-B |
| S2 | Hedge the "strongest model" sentence and cite Mahajan et al. 2011. Add Didona et al. 2018, Bailis et al. 2012 ("potential dangers"), GentleRain, Ahamad 1995 and Ladin 1992 (§4.8). | Abstract.tex:4-5; RelatedTheory.tex:41-42; LiteratureReview.tex §3.2-3.3; paper/main.tex:27, 205-221 |
| S3 | Name the switching formula consistently as an **approximate lower bound**. State its assumptions (L0 independent of n, uniform spread of clients, zero client latency). Fix "at least about". Reconcile the spec's W/n with d̄/n. | RelatedTheory.tex:208-229; DESIGN.md:89-91; e3_switching.yaml:7-8; paper/main.tex:100-108 |
| S4 | Complete the RESEARCH_PLAN §4 checklist with every sentence listed in §4.6, and keep it as the post-rerun gate. | docs/RESEARCH_PLAN.md:95-114 |
| S5 | Add the missing threats: out-of-band causality; replication delay vs network delay; kernel TCP sees no delay; closed-loop saturation (the throughput cost is CPU efficiency); zero client–replica latency; workload, key-space and load sensitivity of freshness; experiments not randomised across each other; implementation-specific overhead (global buffer mutex, redundant own entry); no failures or partitions. | Results.tex §6.10; paper §VI; Conclusion.tex §7.3 |
| S6 | Align the report and paper: residue wording, assumptions, related-work set, single "when movement dominates" statement (§4.4). | Results.tex; paper/main.tex |
| S7 | Soften LiteratureReview.tex:40-43 (O14). Qualify the "common between cloud regions" sentences (O15). Reword the ceiling as "topology + write share" (O19). Drop the "ignoring head-of-line effects" hedge and give the one-line proof. | LiteratureReview.tex; Introduction.tex:44-45; Results.tex:104-105; Abstract.tex:17; RelatedTheory.tex:172-177 |
| S8 | README hygiene: list the 9 k levels; qualify "records the CPU time of other programs" for this campaign; harmonise 2.5 / 2.6 h; never say "6 replicas". | README.md:43, 55-57, 69 |
| S9 | Report the load generator's CPU use (to show it is not the bottleneck), and fix `other_cpu_cores` for the rerun. | internal/runner; Results.tex §6.10 |
| S10 | Break down causal violations by pattern (CyclicCO, ThinAir, WriteCOInitRead, WriteCORead, CausalStale) in the verification table, and state what "causal+" means in the checker. | analysis/report.py; tables/verification; RelatedTheory.tex §2.7 |

### Nice to have (strengthens the paper; only if time allows)

| # | Change |
|---|---|
| N1 | **Jitter experiment**: E2 near k = 2 (e.g. k ∈ {1.5, 1.75, 2, 2.25}) with 1–2 ms uniform jitter, and the replay extended to sampled delays. It turns the "tautological" threshold into a non-trivial measurement (Q2). About 20 runs. |
| N2 | **A measured cloud latency matrix** with a triangle violation (3–5 replicas, if `nodes` > 3 is supported), plus a ceiling prediction from `TIVPairFraction`. |
| N3 | **Out-of-sample cross-k replay**: replay the saved E2 histories (repetition 1) with other k values and compare with the measured runs at those k. This is a genuine prediction from another run's trace. |
| N4 | Small freshness sensitivity: E2 at k = 2.5 and 3 with uniform keys or 10,000 keys, to show that the curve shifts while the threshold and ceiling do not. |
| N5 | A CPU profile attributing the sticky overhead; optionally send N−1 dependency entries and read VV atomically, to show which part is intrinsic. |
| N6 | Paired / blocked run order (eventual and causal of the same configuration and repetition back-to-back) and shared seeds across modes; analyse paired log-ratios. |
| N7 | Generate or cite the hand-typed measured constants (0.2 ms per hop, 4.43 ms RTT, 0.11% / 4% Zipf). |
| N8 | Explain the 9–12% drop in eventual throughput under switching (load imbalance? connection change?) with one measurement of per-replica load. |

---

## 8. What is fine and should not be changed

- The scope reduction and the honest statement of what is *not* claimed (Introduction.tex:61-72; RESEARCH_PLAN.md §2).
- The E1 design contrast (geo3 vs asym6) and the E2 sweep levels, which are dense around k = 2.
- The ceiling argument and its general implementation (`TIVPairFraction`).
- The derivation of C/(L0 + d̄/n) and the 9·d̄/L0 corollary, which are correct.
- Checking the complete histories with a working negative control.
- The audit of the mid-term prototype (Implementation.tex §5.11), a genuine contribution to the thesis.
- The reproducibility pipeline (`numbers.tex`, freeze, checksums, source tarball).
- The verification, topology and triangle tables, which are clear and complete.
- Generated run counts, with no mismatch between specs, README, report and paper.
