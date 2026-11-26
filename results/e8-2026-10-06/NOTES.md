## Notes

- E8 triangle-inequality sweep: 90 runs (eventual and causal × slow-link factor
  k ∈ {1, 1.5, 1.75, 2, 2.25, 2.5, 3, 4, 6} × 5 repetitions), run 2026-10-06 09:11–09:42
  (+05:45), `performance` governor, every replica pinned, 0 failed runs.
- Same measurement code as campaign-2026-10-06; runner replica ports 27051/28051.
- While E8 ran, the project directory was cleaned (no files E8 used were touched) and
  short analysis/test commands ran pinned to cores 0–1, which E8 does not use.
- The figure's third panel plots eventual-mode causal violations per run on a symmetric log
  scale (analysis change after the run).
