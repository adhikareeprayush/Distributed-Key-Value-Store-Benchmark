# Programmer report — pre-defense audit (2026-11-28)

Scope: code under `cmd/ internal/ bench/ experiments/ scripts/ analysis/`, checked against README,
RESEARCH_PLAN, DESIGN, REVIEW_RESPONSE and the campaign `results/campaign-2026-11-28`
(320 runs, frozen 14:06). Nothing under `results/` or `results/archives/` was modified;
campaign data were only read or copied into the scratchpad. No campaign, pilot, publish or
freeze was run on the real tree.

## 1. Build and test results (final state)

| Check | Result |
|---|---|
| `gofmt -l` | clean |
| `go vet ./...` | OK |
| `go test -count=1 ./...` | all 10 packages with tests pass |
| `go test -race -count=1 ./...` | all pass, no races |
| `scripts/e2e_test.sh` | **E2E PASSED** (causal: 0 causal and 0 session violations; eventual: 2 causal violations sticky, 554 causal + 487 session with switching; buffered 0.151 vs predicted 0.151) |

The reviewer's report that `go test ./internal/runner` did not build (`hostBusy` undefined)
was a transient state of mine. I had briefly replaced `hostBusy` in host.go before updating
host_test.go, then reverted it (see 3.4). `host.go` and `host_test.go` are byte-identical to
the campaign source snapshot.

## 2. Audit findings

### a. `\D…` macros
- Every macro used in `latex-project-report/*.tex` and `paper/main.tex` is produced by
  `analysis/report.py`. None is missing from the published `latex-project-report/numbers.tex`.
- 120+ produced macros are unused (per-k / per-n variants, CPU and bytes for B/W, etc.).
  That is harmless.
- report.py was edited at 14:08, after the freeze, adding `ovhAminOneTwo`,
  `ovhAmaxOneTwo`, `swBoundMaxPct` and `swBoundRarePct`. Someone then re-ran it on the frozen
  directory, so **`results/campaign-2026-11-28/{numbers.tex,REPORT.md}` no longer match its
  SHA256SUMS** (all raw data still verify). The published numbers.tex (14:06) lacks those 4
  macros. No .tex file uses them yet.

### b. Run counts
- E1 = 2 × 3 × 3 × 5 = 90, E2 = 2 × 9 k-levels × 5 = 90, E3 = 2 × 2 × 7 × 5 = 140. Campaign
  = 320 (E1–E3; `run_experiments.sh` runs `e[1-3]_*`). E0 smoke = 4, not included. The warm-up is
  18 discarded runs (E1 × 1 rep).
- Specs match the plan's factors, levels and repetitions. A new test pins these counts
  (`TestCampaignRunCounts`).
- Actual duration: E1 12:03, E2 12:36, E3 13:11, end ≈ 14:02. That is about **2 h plus 4 min
  warm-up**; README says 2.5 h and the plan 2.6 h.

### c. Assumptions (sticky, FIFO, direct send, fixed delays)
- **Jitter:** every spec uses jitter 0 (the default); the new test enforces this. Jitter can
  create waiting on a topology that satisfies the triangle inequality. Overtaking needs
  d(i,m)+e₁ > d(i,j)+e₂+d(j,m)+e₃, so with uniform ±J it is possible once the slack
  s = d(i,j)+d(j,m)−d(i,m) < ~3J. Slack is 10 ms for uniform, 9 ms for geo3 (34+37−62) and
  (2−k)·10 ms in E2, so **zero at k = 2**. The replay uses configured delays only, so it would
  under-predict under jitter. The documents must say "fixed delays".
- **Measured, with jitter 0:** sticky causal runs on triangle-satisfying topologies are not
  exactly zero.
  - 10 of 60 runs held 13–113 of about 815k deliveries (≤ 0.014%).
  - 5 of the 10 are E2 k = 2 (slack 0); the others are k = 1, 1.5, 1.75 and one E3 uniform
    run. E1 uniform and geo3 are exactly 0.
  - The replay predicts exactly 0 for all of them.
  - Likely cause: implementation timing noise (scheduling, GC) acting like sub-ms jitter.
- FIFO: there is one outbox stream per ordered pair. netem preserves order, the receiver
  de-duplicates by sequence number, and timestamps and enqueueing are serialised under one
  lock. Every update is broadcast from its origin; nothing is forwarded.
- **No client-to-client channel exists.** Sessions share only atomic counters (issued and
  recorded ops); there is a separate loader phase; the checkers use so ∪ wr, not real time.

### d. internal/predict
- The replay uses only `RunSpec.LinkDelay` (configured delays), recorded HLC versions and
  call times, and the runner's t0. There are no fitted parameters.
- Ceiling: `Possible` counts deliveries on (origin, destination) pairs that have a third
  replica i with d(i,m) > d(i,j)+d(j,m). This matches the definition (delivery-weighted;
  `TIVPairFraction` is the unweighted version and is used only as the yes/no column).
- For **3 replicas**, Held ≤ Possible follows from the argument; all experiments use 3.
  With n > 3, multi-hop causal chains can make a non-violating pair wait, so the bound must be
  stated "for three replicas".

### e. internal/verify
- Histories are uncapped: `-history-limit` defaults to 0 everywhere, the loader is never
  capped, and the campaign has 0 truncated, 0 errors, 0 thin-air and 0 cyclic.
- Negative control:
  - `verify/e2e_test.go` asserts eventual causal violations (25 ms / 2 ms links).
  - `cluster_test` covers the anomaly.
  - `e2e_test.sh` requires eventual anomalies.
  - Campaign: eventual has 0 causal violations with sticky clients under the triangle
    inequality (expected), violations in 31 of 40 sticky runs that violate it, and session
    violations in 60 of 60 moving runs.

### f. Preflight (fixed, see 3.1)
Problems found:
1. Only cpu0's governor was checked and recorded. **cpu11 is on `powersave`/EPP
   `balance_performance` right now.** This matches power-profiles-daemon's `balanced` profile,
   and PPD logged writes to policy11 at 12:00:01 (10 s after the user's `tee`), 13:32:12 and
   13:48:12. So cpu11, a load-generator core (replicas use 2–7), was probably on powersave for
   the whole campaign.
2. Boost was checked only through the global file; a missing file passed silently.
3. Crash loops were seen only if the unit happened to be in `auto-restart` at that instant.
4. Frequency daemons (PPD) were not checked.

The journal during 12:03–14:03 also shows a PostgreSQL client connecting every minute plus
autovacuum, Wi-Fi DHCP restarts, and the `daysherpa` bot. NOTES.md's "no other activity" is
not accurate (no media and no restart loop is correct).

### g. Code hygiene
- No TODO/FIXME/XXX and no build tags.
- The only strong-mode remnant is a test asserting `strong` is rejected.
- Every README flag exists.

### Other
- **`other_cpu_cores` is invalid in this campaign** (mean −0.41), as NOTES says. But NOTES'
  statement that "later runners compute it from precise idle time" is not true of the code.
  My experiment showed the idle-based method is also biased on this kernel: −0.41 to −0.49 s
  over 1.5 s with many short sleeps (NO_HZ_FULL with VIRT_CPU_ACCOUNTING_GEN). So I did not
  implement it. report.py already prints "--" for these macros.
- The identical configuration (uniform, workload A, sticky) costs 7.3% in E1, 7.7% in E2 and
  **13.4% in E3**. In E3 the causal runs averaged 2932 MHz against 3031 MHz for eventual. So
  `\DovhMax` = 13.4% is a throttling artefact of E3.
- The Markdown copies of tables with `\cmidrule` had a broken header (fixed).

## 3. Changes (all postdate the campaign)

None touches protocol, buffer, predict or verify semantics. The frozen raw results are
unaffected. Re-running report.py on the campaign leaves every existing macro and every
existing `.tex` table byte-identical (verified). It only adds macros and tables and changes
REPORT.md and the `tables/*.md` headers.

1. `scripts/run_experiments.sh` (preflight):
   - checks every CPU's governor (names the offending CPUs);
   - checks per-policy boost and intel `no_turbo`, and reports "unknown" boost;
   - detects crash loops from NRestarts deltas over 10 s (`RESTART_WINDOW`);
   - refuses while power-profiles-daemon, tuned, tlp, auto-cpufreq or thermald is active;
   - new `PREFLIGHT_ONLY=1` checks the machine and exits 0/1 without running anything (it also
     forces citable checks under `PILOT=1`).
   - Tested on a truncated copy with a fake `systemctl`.
2. `internal/runner/results.go`: the manifest records `cpu_governor` across all CPUs
   (e.g. `performance/powersave`, which report.py already marks NOT CITABLE), adds
   `cpu_governors` (CPU lists) and a robust `cpu_boost`. Tests: `results_test.go`
   (fake sysfs). Verified on the real machine: `performance/powersave`, cpu11.
3. `internal/runner/spec_test.go`: `TestCampaignRunCounts` (90/90/140/4, total 320, jitter 0,
   history on).
4. `scripts/publish.sh`:
   - refuses if a frozen campaign's raw data fail SHA256SUMS;
   - after regenerating, warns if derived files differ from SHA256SUMS and says how to resolve
     it. It never rewrites checksums.
   - Tested in scratch (clean / changed analysis / tampered / unfrozen).
5. `scripts/freeze_results.sh`: new `BASE=<frozen campaign>` for partial reruns.
   - Experiments missing from the new campaign are copied from BASE after every file is checked
     against BASE's SHA256SUMS (a count mismatch or a bad hash refuses before anything moves).
   - CAMPAIGN.md gets a "Reused experiments" row.
   - Tested with the smoke experiment standing in for E3, in a scratch tree: positive case,
     tampered file, unlisted file.
6. `analysis/report.py` (new macros and tables only):
   - `ratio_ci()`.
   - Table `switching_ci` (causal(n)/causal(sticky), % below sticky, slowdown, each with 95% CI
     = ratio of geometric means, Welch t on log throughput).
   - Macros `\Dsw{Uni,Geo}{Slow,Rel}<n>{Lo,Hi}` and `\Dsw{Uni,Geo}NtenCI` (smallest n whose
     whole CI is within 10%: 1,024 for both).
   - Table `replay` (8 configurations where waiting can occur: measured, replay, error, plus the
     eventual-trace replay and eventual anomalies).
   - Macros `\DpredTiv{Runs,MAE,MaxErr,RelErr,R}`: 40 runs, 0.03 pp, max 0.19, 1.2%,
     r = 1.0000.
   - Macros `\DpredTi{Runs,MaxMeasured,MaxPred,HeldRuns}`: sticky, triangle holds: 60 runs,
     0.014%, 0.000%, 10.
   - Macros `\DevReplay{Runs,Cfgs,CfgMAE,CfgMaxErr,TiMax,ViolRho}`: eventual-trace replay
     against causal measured per configuration: 0.51 pp mean, 1.74 max; 0.000% on sticky
     triangle-satisfying runs; Spearman 0.89 with eventual's violations.
   - The Markdown header fix.
7. Reverted (not kept): idle-based CPU accounting in host.go, because it is biased too (see 2).

## 4. Remaining gaps

| Gap | Blocking? |
|---|---|
| `results/campaign-2026-11-28` numbers.tex and REPORT.md fail SHA256SUMS (regenerated at 14:08) | Blocking for the integrity claim and for archiving; the user must restore or refresh (checklist A) |
| Published numbers.tex lacks the 4 post-freeze macros and all macros/tables from 3.6 | Only if the documents use them; then the user runs publish.sh |
| cpu11 was probably on powersave during the campaign; the manifest cannot prove it either way | Non-blocking for correctness claims; a caveat for throughput |
| E3 throughput unstable (4 flagged runs, RSD 4.1%, throttling and PPD around 13:32–13:48) | Reviewer recommends a rerun of E3 (checklist B) |
| `other_cpu_cores` invalid; no unbiased /proc/stat method on this kernel | Non-blocking (shown as "--"); per-process schedstat accounting would be future work |
| Replica metrics are scraped before final convergence, so a few ms of in-flight updates are uncounted | Negligible (fractions unaffected) |

## 5. Proposals for the supervisor (wording, not design changes)

1. Claim 1, "a few percent": the data say 3.1–3.4% (B), 7.2–8.8% (A, E1/E2) and 10.9–12.4% (W).
   Say "≈3% read-heavy to ≈12% write-heavy". Exclude E3's throttled 13.4% or explain it
   (`\DovhAminOneTwo`/`\DovhAmaxOneTwo`).
2. "No waiting under the triangle inequality": write "essentially none (≤ `\DpredTiMaxMeasured`%,
   in `\DpredTiHeldRuns` of `\DpredTiRuns` runs, from timing noise; the replay predicts
   exactly 0)". Note that k = 2 is the boundary with zero slack.
3. State the ceiling "for three replicas" and the theory "with fixed delays (no jitter)".
4. Cite the replay error on the 40 waiting-capable runs (`\DpredTivMAE`), not only the
   160-run `\DpredMAE`.
5. Experiments run in a fixed order E1 → E2 → E3, so E3 always runs hottest. For a rerun, stop
   PPD and other services, and consider a cool-down. (A cross-experiment shuffle would be a
   design change; I am only proposing it.)
6. Correct NOTES and the documents: "later runners use idle accounting" is false. Background
   activity existed: PostgreSQL, Wi-Fi, a bot and PPD.
7. Document `PREFLIGHT_ONLY=1` and `BASE=` in the README. Time estimates: full campaign ≈ 2 h
   05 min; E3 alone ≈ 56 min.

## 6. Checklist for the user

### A. Keep campaign-2026-11-28 as it is (no rerun)
```bash
cd ~/Projects/kvstore
# integrity: raw data OK; derived files were regenerated at 14:08 by a newer report.py
(cd results/campaign-2026-11-28 && sha256sum -c --quiet SHA256SUMS)   # shows numbers.tex, REPORT.md FAILED
# either restore the frozen derived files ...
tmp=$(mktemp -d); tar -xzf results/archives/campaign-2026-11-28.tar.gz -C "$tmp" \
  campaign-2026-11-28/numbers.tex campaign-2026-11-28/REPORT.md
cp "$tmp"/campaign-2026-11-28/{numbers.tex,REPORT.md} results/campaign-2026-11-28/
# ... or, to use the new macros/tables: publish (verifies raw data, then warns about derived files),
# add a line to results/campaign-2026-11-28/NOTES.md, and refresh the checksums as the warning says
scripts/publish.sh results/campaign-2026-11-28
```

### B. Rerun only E3 and publish it with E1/E2 of campaign-2026-11-28 (≈ 1 h 05 min in total)
```bash
cd ~/Projects/kvstore
# 0. machine: AC power; close browser, media, editors; stop background services
sudo systemctl stop power-profiles-daemon      # it reset cpu11 to powersave last time
sudo systemctl stop postgresql daysherpa       # ran every minute during the last campaign (optional, recommended)
echo performance | sudo tee /sys/devices/system/cpu/cpu*/cpufreq/scaling_governor
echo 0 | sudo tee /sys/devices/system/cpu/cpufreq/boost
PREFLIGHT_ONLY=1 scripts/run_experiments.sh   # ~10 s; must print "machine is ready for a citable campaign"
# 1. check (~1-2 min), then wait until the load average is below 2 (~2 min)
scripts/e2e_test.sh                           # must print E2E PASSED
# 2. run E3 only (≈ 4 min warm-up + 51 min); results/latest must not exist yet
test ! -e results/latest && OUT=results/latest scripts/run_experiments.sh e3
# 3. note why, freeze with E1/E2 reused (checksums verified), publish
echo "E3 rerun of campaign-2026-11-28 (unstable block 13:35-13:45); E1/E2 reused." > results/latest/NOTES.md
BASE=results/campaign-2026-11-28 scripts/freeze_results.sh campaign-2026-11-28-e3rerun   # a name that does not exist yet
scripts/publish.sh results/campaign-2026-11-28-e3rerun
# 4. restore the laptop
echo powersave | sudo tee /sys/devices/system/cpu/cpu*/cpufreq/scaling_governor
echo 1 | sudo tee /sys/devices/system/cpu/cpufreq/boost
sudo systemctl start power-profiles-daemon postgresql daysherpa
# 5. re-read the statements in docs/RESEARCH_PLAN.md §4 against the new REPORT.md
```
For a full rerun of all three experiments, use the same steps with
`scripts/run_experiments.sh` (no argument) and no `BASE=` (≈ 2 h 05 min).
