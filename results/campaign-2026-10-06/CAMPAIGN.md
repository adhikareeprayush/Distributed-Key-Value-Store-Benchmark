# Campaign campaign-2026-10-06

Frozen 2026-10-06T08:50:42+05:45 by scripts/freeze_results.sh.

| Item | Value |
|---|---|
| Experiments | e1_throughput_latency e2_delay_sweep e3_causal_cost e4_anomalies e5_partition e6_cluster_size e7_skew  |
| Runs | 1080 |
| Git commit | 9b3bb8a2aca4573f48886e574392567dacd9fbc8 (uncommitted changes: yes) |
| Source snapshot | results/archives/campaign-2026-10-06-source.tar.gz |
| cpu | AMD Ryzen 7 5800H with Radeon Graphics |
| num_cpu | 16 |
| mem_total | 14149568 kB |
| kernel | Linux 7.1.4-arch1-1 x86_64 |
| go_version | go1.26.5-X:nodwarf5 |
| cpu_governor | performance |
| cpu_boost | 1 |

Regenerate figures, tables and REPORT.md: `python3 analysis/report.py results/campaign-2026-10-06`.
Verify integrity: `(cd results/campaign-2026-10-06 && sha256sum -c SHA256SUMS)`.

## Notes

- Full campaign E1–E7: 1 080 runs, 5 repetitions each, run 2026-10-06 00:50–06:34 (+05:45; one run re-run at 08:39),
  CPU governor `performance`, every replica pinned to its own physical core.
- One E1 run (`eventual-bb90ff5a-r4`) failed to start because replica 2's admin port (60052)
  collided with an ephemeral port; it was re-run at 08:38 after moving the runner's replica
  ports below the ephemeral range (27051/28051) and adding a start-up retry. Port numbers
  do not affect measurements. `e1_throughput_latency/manifest.json` was rewritten by that
  re-run (hence its later start time).
- Histories were capped at 400 000 run-phase operations per run (the cap was reached in fast
  runs); checks on capped histories are sound lower bounds (see tab06).
- Analysis code changed after the campaign (testbed table source, Welch tests with ratio CIs,
  number formatting); measurement code (node, protocols, driver) did not.
