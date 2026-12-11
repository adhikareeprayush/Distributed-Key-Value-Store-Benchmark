# TriConsist — Research Plan (refocused 2026-11-26)

*Major project, BCT, IOE Purwanchal Campus. Audience: the project team and supervisor.*
*The previous, three-mode plan (E1–E8, strong consistency) is in git tag `pre-refocus`.*

## 0. Why the project was narrowed

Reviewer feedback on the report (2026-11-26) found overstated verification, a wrong run
count, a wrong overhead range, an over-broad claim about client movement, and limited
novelty (see [REVIEW_RESPONSE.md](REVIEW_RESPONSE.md)). Looking at the whole study, only
one line of results went beyond textbook expectations: **when causal consistency costs
anything**. Strong consistency (ABD costs one or two round trips; a minority partition is
unavailable), load curves, cluster size and key skew confirmed known theory and were
dropped — from the code, the report and the paper.

## 1. The study in one paragraph

Eventual and causal replication share one store, transport, client library, driver and
emulated network. With **sticky clients**, causal consistency costs a few percent — unless
the delay matrix violates the triangle inequality (some direct link slower than a two-hop
path), the only case in which an update can overtake its dependency. We sweep one link
across that threshold (E2), compare large delays that satisfy it with ones that violate it
(E1), and **predict the share of waiting updates without fitted parameters** by replaying
each run's history with the configured delays. With **moving clients**, each switch waits
about one link delay; we measure how the cost depends on how often clients switch (E3) and
compare with the bound `C / (L0 + d̄/n)`. The complete history of every run is checked;
eventual mode is the negative control.

## 2. Contribution — and what not to claim

**Claim:**
1. Measurement, in a causally consistent key-value store with an eventual control, of the
   triangle-inequality threshold for dependency waiting and causal anomalies.
2. A parameter-free replay predicting held updates and session waits from the delay matrix
   and the history, validated on every run; a closed-form ceiling.
3. Cost of moving clients as a function of the switching interval, with an approximate
   closed-form bound.
4. Verified benchmarking: complete histories of every run checked; every number in the
   documents generated from data (`numbers.tex`).

**Never claim:**
- "We discovered the triangle-inequality effect." It is known for causal message delivery
  (Adelstein & Singhal 1995; Mattern & Fünfrocken 1995) and implicit in Saturn (2017).
- "No prior work does X." Say: *our search found no study that …; a search cannot prove
  that none exists.*
- "Client movement dominates the cost of causal consistency" without the switching
  interval — it does only for clients that switch every few operations.
- Real-WAN numbers. Say "emulated", and that delays were fixed (no jitter).
- Any number not in `numbers.tex`.

## 3. Research questions, hypotheses, experiments

| RQ | Hypothesis | Experiment | Runs |
|---|---|---|---|
| RQ1 sticky-client cost | H1: a few % of throughput, growing with the write share | E1, E2, E3 (n = ∞) | — |
| RQ2 when updates wait; predictable? | H2: zero waiting/anomalies if the triangle inequality holds (however large the delays); for one slow link at k× the others, only for k > 2, rising to the ceiling; replay predicts it | E1 topology (uniform, geo3, asym6 × B, A, W), E2 triangle sweep (k = 1 … 6) | 90 + 90 |
| RQ3 moving clients | H3: throughput ≈ C/(L0 + d̄/n); negligible cost once d̄/n ≪ L0; eventual pays in session violations | E3 switching (uniform, geo3 × n = 1 … 1024, ∞) | 140 |
| RQ4 guarantees | H4: causal — 0 causal and 0 session violations in every run | every run | 320 |

5 repetitions, randomized order, fresh cluster per run, 32 closed-loop clients, 15 s
measured after 3 s warm-up, replicas pinned to their own cores; governor `performance`, boost
off, clock capped at 2.8 GHz (`scripts/prepare_machine.sh`), 18 discarded warm-up runs first.
Total ≈ 2.8 h.

## 4. Running the campaign

```bash
# 1. Prepare the machine: AC power; close the browser, media players and editors, then
sudo scripts/prepare_machine.sh                 # stops CPU daemons + looping services, governor
                                                # performance on every CPU, boost off, clock 2.8 GHz
# 2. Check, run (~2.8 h incl. a 4-min warm-up; do not use the machine meanwhile), restore
scripts/e2e_test.sh                             # ~2 min; must print E2E PASSED
scripts/run_experiments.sh                      # -> results/latest/ (resumable: rerun to continue)
sudo scripts/restore_machine.sh                 # puts every setting and service back
# 3. Freeze and publish
scripts/freeze_results.sh campaign-$(date +%F)  # moves results/latest, checksums, archives
scripts/publish.sh results/campaign-<date>      # updates report + paper
```

`run_experiments.sh` refuses to start while a CPU is not on `performance`, boost is on, the
clock is not capped (or capped unevenly), a CPU daemon is running, a service restarts in a
loop, audio/video is playing, the load is above 2 or the machine is on battery (`NOISY_OK=1`
overrides). Every run records other programs' CPU use (from exact idle time), the governors of
all CPUs, the clock limit, the replicas' core frequency and the peak temperature;
`REPORT.md` → "Timing stability" lists runs more than 10% from their configuration's median and
runs that throttled, and a campaign in which a CPU left `performance` or the clock limit
changed is marked not citable.

The clock cap exists because in `campaign-2026-11-28` (performance, boost off, uncapped) the
laptop reached Tctl ≈ 100 °C and throttled from 3.1 to ≈ 2.9 GHz in two windows during E3; by
chance six causal sticky runs and one eventual fell into them, inflating E3's sticky cost to
13% (E1: 7.3–7.7%) and lowering its switching baseline. power-profiles-daemon had also put
cpu11 back on `powersave`. That campaign's correctness results stand; its E3 throughput does
not.

Not citable, kept for reference only: `results/pilot-latest/` (1 repetition, short runs) and
`results/trial-2026-11-26/` (the full 320 runs under `powersave` with boost on; 44 runs more
than 10% off — media playback halved throughput for its last 10 minutes, the first minutes ran
10–17% fast, and a crash-looping service restarted Node.js every 6 s throughout). Its
correctness results (0 violations, threshold, replay error) agree with the pilot. The report and
paper show a red banner whenever the published campaign has fewer than 5 repetitions or did not
run under `performance`.

### After the campaign — re-read these statements against `REPORT.md`

The numbers update themselves; the *words* around them were written from the pilot and the
October campaign. Check each and edit the sentence if the data disagree:

- [ ] Report §6.1 / paper §V-A: "0 histories capped, 0 runs failed" (REPORT.md "Verification").
- [ ] REPORT.md "Timing stability": no (or very few) runs flagged, other programs well under
      0.5 cores. If a block of runs is flagged, find the cause, then rerun that experiment.
- [ ] §6.2: sticky cost is positive and **grows with the write share** (B < A < W). If a
      range is negative or overlapping, rewrite H1's verdict, and the abstract's
      "cost X–Y% throughput" (a negative minimum reads badly: say "at most Y%").
- [ ] §6.3: uniform and geo3 hold ~0% of updates and eventual has **no** causal anomaly
      there; asym6 holds "about a third" and eventual has anomalies "in every run".
- [ ] §6.4: "the threshold is sharp": max held for k ≤ 2 is ≪ min held for k > 2;
      Fisher p < 0.05 for eventual runs with violations.
- [ ] §6.5: replay error is small (MAE well under 1 percentage point).
- [ ] §6.6: wait per switch ≈ d̄ for n ≥ 4, shorter at n = 1; bound shortfall small
      (a few %); eventual throughput drop small (≈ 10% on clean trial runs); causal/eventual at
      n = 256 should be ≥ 1 (the trial's 0.9× on geo3 came from disturbed eventual runs).
- [ ] Abstract, conclusion, hypothesis table: re-read once with numbers filled in.

## 5. Publication path (check each call for papers; dates are estimates)

| Venue | Type | Deadline (approx.) | Fit |
|---|---|---|---|
| PaPoC 2027 (EuroSys workshop) | 6-page short paper | late Jan 2027 | best topical fit: consistency, measurement |
| ICICT 2027 (Pulchowk, IEEE Xplore) / IOE Graduate Conference | 8 pages | Jan 2027 / TBA | local, low cost |
| ApPLIED 2027 (PODC workshop) | 8 pages | ≈ May 2027 | evaluation of distributed algorithms |
| ICDCN 2028 / journal (CCPE, JSS, IEEE Access) | full paper | 2027 | extended version: real cloud latency matrices, jitter |

Before submitting: open-source licence + `CITATION.cff`, Zenodo DOI for the frozen campaign
(`results/archives/`), fill the paper's artifact TODO.

## 6. History

- Mid-term (Aug 2026): prototype with eventual/causal/"strong"; the audit (report §5.11)
  found per-node instead of per-client causal dependencies, a wrong HLC receive rule, no
  LWW tie-break, a near-uniform "Zipfian" generator, and a single-threaded client.
- 2026-10-06: first campaign, 1 170 runs over three modes (E1–E8); found the triangle
  threshold and the client-movement cost. Histories capped at 400 000 operations.
- 2026-11-26: reviewer feedback; refocus to causal consistency; switching sweep and replay
  added; histories uncapped. Old data: `results/archives/{campaign,e8,pilots}-2026-10-06*`.
- 2026-11-26: first full campaign of the refocused study (`results/trial-2026-11-26`):
  correctness results clean, throughput disturbed (powersave, boost, media playback, a
  crash-looping service). 2026-11-28: preflight made strict, warm-up added, per-run
  interference and frequency recorded, stability check in REPORT.md; campaign to be rerun.
