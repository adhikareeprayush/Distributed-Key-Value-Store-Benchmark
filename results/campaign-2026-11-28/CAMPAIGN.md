# Campaign campaign-2026-11-28

Frozen 2026-11-28T14:06:17+05:45 by scripts/freeze_results.sh.

| Item | Value |
|---|---|
| Experiments | e1_topology e2_triangle e3_switching  |
| Runs | 320 |
| Git commit | 27e583ad2902469a616752bc18ee886dc75aff45 (uncommitted changes: yes) |
| Source snapshot | results/archives/campaign-2026-11-28-source.tar.gz |
| cpu | AMD Ryzen 7 5800H with Radeon Graphics |
| num_cpu | 16 |
| mem_total | 14149264 kB |
| kernel | Linux 7.2.11-arch1-1 x86_64 |
| go_version | go1.27.3-X:nodwarf5 |
| cpu_governor | performance |
| cpu_boost | 0 |

Regenerate figures, tables and REPORT.md: `python3 analysis/report.py results/campaign-2026-11-28`.
Verify integrity: `(cd results/campaign-2026-11-28 && sha256sum -c SHA256SUMS)`.

## Notes

The citable campaign of the refocused study (E1–E3, 320 runs, 5 repetitions), run
2026-11-28 12:03–14:02 local time with governor `performance`, boost off, 18 discarded warm-up
runs, the crash-looping `discord-bridge.service` stopped and no media playing. It replaces the
noisy trial `results/trial-2026-11-26` (not citable).

- **Code version.** The manifests record commit 27e583a with uncommitted changes: the refocus
  was not yet committed. `results/archives/campaign-2026-11-28-source.tar.gz` holds the exact
  source tree; no source file changed between the start of the campaign and freezing.
- **`other_cpu_cores` is invalid in this campaign — ignore it.** This runner version computed
  other programs' CPU use as tick-sampled busy time (user+nice+system from `/proc/stat`) minus
  the precise CPU time of the runner and the replicas. With a tickless kernel, short bursts of
  work between ticks are missed by the tick sample, so the estimate came out negative
  (−0.41 cores on average). Later runners compute it from precise idle time and mark it with
  `cpu_accounting = idle`; `analysis/report.py` uses only marked values.
- **Timing stability.** E1 and E2 repeat runs varied by 0.5% and 1.3% (relative standard
  deviation); E3, the last ~50 minutes, by 4.1%, with a slower stretch at about 13:35–13:45. The
  variation moved with the measured frequency of the replicas' cores (r = 0.94; below the
  3.2 GHz base at times, i.e. power or thermal limits after ~1.5 h of load). The system log
  shows no other activity (no service restarts, no media). See REPORT.md "Timing stability".
