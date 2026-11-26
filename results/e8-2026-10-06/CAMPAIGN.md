# Campaign e8-2026-10-06

Frozen 2026-10-06T11:24:11+05:45 by scripts/freeze_results.sh.

| Item | Value |
|---|---|
| Experiments | e8_triangle_sweep  |
| Runs | 90 |
| Git commit | 9b3bb8a2aca4573f48886e574392567dacd9fbc8 (uncommitted changes: yes) |
| Source snapshot | results/archives/e8-2026-10-06-source.tar.gz |
| cpu | AMD Ryzen 7 5800H with Radeon Graphics |
| num_cpu | 16 |
| mem_total | 14149568 kB |
| kernel | Linux 7.1.4-arch1-1 x86_64 |
| go_version | go1.26.5-X:nodwarf5 |
| cpu_governor | performance |
| cpu_boost | 1 |

Regenerate figures, tables and REPORT.md: `python3 analysis/report.py results/e8-2026-10-06`.
Verify integrity: `(cd results/e8-2026-10-06 && sha256sum -c SHA256SUMS)`.

## Notes

- E8 triangle-inequality sweep: 90 runs (eventual and causal × slow-link factor
  k ∈ {1, 1.5, 1.75, 2, 2.25, 2.5, 3, 4, 6} × 5 repetitions), run 2026-10-06 09:11–09:42
  (+05:45), `performance` governor, every replica pinned, 0 failed runs.
- Same measurement code as campaign-2026-10-06; runner replica ports 27051/28051.
- While E8 ran, the project directory was cleaned (no files E8 used were touched) and
  short analysis/test commands ran pinned to cores 0–1, which E8 does not use.
- The figure's third panel plots eventual-mode causal violations per run on a symmetric log
  scale (analysis change after the run).
