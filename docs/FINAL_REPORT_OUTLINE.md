# Final report — chapter-by-chapter outline

For the team. Each section lists what to write and where the material already exists.
"Fig N" / "Tab N" refer to files produced by `analysis/report.py` in
`results/campaign-2026-10-06/figures` and `.../tables` (LaTeX versions are ready to `\input`);
Fig 15 / Tab 12 (E8) are in `results/e8-2026-10-06/`. Format: A4, 12 pt Times New Roman,
1.5 spacing, IEEE references — confirm the exact template with the department (Thapathali's
public LaTeX template is a good starting point).

## Front matter
Cover page · Certificate of approval (supervisor, external examiner, head of department) ·
Declaration · Copyright · Acknowledgement · **Abstract** (≤ 300 words: problem, what was built,
how it was evaluated, 3–4 headline numbers, conclusion) · Contents · List of figures ·
List of tables · Abbreviations (ABD, CC, CCv, HLC, LWW, PBS, RYW, MR, YCSB, …).

## 1 Introduction (≈ 5 pages)
- 1.1 Background — replication, consistency spectrum, CAP. *(Mid-term §1.1 is reusable.)*
- 1.2 Problem statement — choices are made without controlled, verified evidence.
- 1.3 Gap — **use the revised statement in RESEARCH_PLAN §3.3**; never the mid-term claim.
- 1.4 Objectives — (1) build the three-protocol testbed; (2) verify each mode's guarantee on
  every run; (3) quantify the cost of each step (latency, throughput, messages, metadata,
  availability) under emulated network conditions.
- 1.5 Scope and limitations — single host, emulated WAN, in-memory, full replication, N ≤ 5.
- 1.6 Report organisation.

## 2 Literature review (≈ 6 pages)
Use RESEARCH_PLAN §3.1 table as the backbone; one paragraph per group:
consistency models and surveys (Viotti & Vukolić, Terry's session guarantees) → causal systems
(COPS, CausalSpartan, Cure, MongoDB) → multi-level systems (Pileus, Quelea, Correctables) →
two-tier comparisons (DKVF, Anna, Bolt-on, TCCStore, UniStore, Indigo, RedBlue, PoR) →
benchmarking studies (YCSB, Ferreira et al. — *within* each engine) → consistency checking
(Porcupine, Bouajjani et al., Elle, PBS, Golab). End with the gap and how this project fills it.

## 3 Theory (≈ 8 pages)
Source: `docs/DESIGN.md`.
- 3.1 Histories, happens-before, causal order co = (so ∪ wr)+.
- 3.2 Consistency models: linearizability, causal (CC) and causal+ (CCv), eventual; session
  guarantees.
- 3.3 Hybrid logical clocks — rules, properties; the receive-rule bug found in the mid-term
  code as a worked example of why the max(c, c_m) term matters.
- 3.4 Last-writer-wins and convergence (why the node-id tie-breaker is needed).
- 3.5 Causal delivery with dependency vectors (proof sketch of causal closure from DESIGN §3).
- 3.6 ABD quorum register (why two phases; why write-back; latency model 2d / 4d).
- 3.7 Checking: Porcupine/linearizability, bad patterns, PBS staleness.

## 4 Methodology (≈ 8 pages)
- 4.1 Development methodology (iterative prototyping; audit → fix → verify cycle).
- 4.2 Requirements (functional / non-functional — update the mid-term lists: verification,
  reproducibility, isolation of variables).
- 4.3 System design — Fig 1 architecture, Fig 2 sequence diagrams, Tab 3 protocol comparison.
- 4.4 Testbed — Tab 1 (from `manifest.json`), core pinning, network emulation and its measured
  overhead, topologies.
- 4.5 Workloads — Tab 2 (YCSB A/B/C/F + W; scrambled Zipfian).
- 4.6 Metrics — RESEARCH_PLAN §5.4 table.
- 4.7 Experimental design — E1–E7 table (RESEARCH_PLAN §6), repetitions, randomization.
- 4.8 Statistical analysis — CIs, Mann–Whitney/Holm, effect sizes.
- 4.9 Tools — Go, gRPC/protobuf, Porcupine, Python (numpy/scipy/pandas/matplotlib), Docker.

## 5 Implementation (≈ 6 pages)
Package-by-package (README "Repository layout"), with short code excerpts for: HLC receive,
causal buffer `readyLocked`/`drainLocked`, ABD `query`/`store`, outbox retransmission,
netem delayed connection, causal checker vector clocks. Testing strategy: README "Testing"
table, and the discriminating tests.

**Audit subsection** (important for the defence): RESEARCH_PLAN §2 table — what the mid-term
prototype got wrong, how each issue was found, and how it was fixed and tested.

## 6 Results and discussion (≈ 15 pages)
One section per experiment, each: setup line → figure → table → what it shows → hypothesis
accepted/rejected → explanation.
- 6.1 E1 throughput–latency — Fig 3/4, Tab 4.
- 6.2 E2 delay sweep — Fig 5/6, Tab 5, fitted slopes vs model (H1), pairwise tests Tab 9.
- 6.3 Cost per operation — Fig 9, Tab 3 (CPU, messages, bytes, dependency entries).
- 6.4 E3 causal cost — Fig 7/8, Tab 7 (H2).
- 6.5 E4 anomaly matrix — Fig 10/11, Tab 6 (H3) — include one Porcupine visualisation
  (`results/e4_anomalies/runs/*/linearizability-*.html`, screenshot) as an example violation.
- 6.6 E5 partition — Fig 12, Tab 8 (H4).
- 6.7 E6 cluster size, E7 skew — Fig 13/14 (H5, H6).
- 6.7a E8 triangle-inequality sweep — Fig 15, Tab 12 (the candidate novel finding; frame it
  according to the literature check).
- 6.8 Comparison with the mid-term results — why they differed.
- 6.9 Threats to validity — RESEARCH_PLAN §5.6.
- 6.10 Summary table — every hypothesis with verdict and the evidence.

## 7 Conclusion and future work (≈ 2 pages)
Answer each research question in one or two sentences; contributions; future work (sharding,
real multi-region deployment, durability/WAL, transactional causal consistency, Raft-based
strong mode as a second strong baseline, tc-netem cross-validation).

## References
`paper/references.bib` (IEEE style). Resolve the TODO entries before submission.

## Appendices
A. Reproducing the results (README Quick start + `scripts/run_experiments.sh`).
B. Experiment specifications (`experiments/*.yaml`).
C. Additional figures/tables (`results/campaign-2026-10-06/REPORT.md`).
D. Gantt chart (RESEARCH_PLAN §9). E. Plagiarism report.
