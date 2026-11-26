# TriConsist — experiment report

Generated 2026-10-06 11:24 from `results/e8-2026-10-06`. Numbers are mean ± 95% CI over repetitions (no CI when a configuration ran once).

## Testbed

| Check | Measured |
|---|---|
| CPU | AMD Ryzen 7 5800H with Radeon Graphics (16 logical CPUs) |
| Memory | 14149568 kB |
| Kernel | Linux 7.1.4-arch1-1 x86_64 |
| Go | go1.26.5-X:nodwarf5 |
| CPU governor / boost | performance / 1 |
| Git commit | 9b3bb8a2aca4 (dirty) |
| Experiments | 1 (e8_triangle_sweep) |

## E8 — Triangle-inequality sweep

![Fig. 15: causal buffering, visibility and eventual-mode anomalies as one link slows down; the dotted line marks k = 2, beyond which the triangle inequality is violated.](figures/fig15_triangle_sweep.png)

*Fig. 15: causal buffering, visibility and eventual-mode anomalies as one link slows down; the dotted line marks k = 2, beyond which the triangle inequality is violated.*

| Check | Measured |
|---|---|
| eventual runs with causal violations, k > 2 vs k ≤ 2 | 14/25 vs 0/20 (Fisher exact p = 3.9e-05) |
| causal buffered fraction, k ≤ 2 (max) vs k > 2 (min) | 0.018% vs 1.08% |

| k | TIV | causal buffered (%) | causal visibility p50 (ms) | eventual visibility p50 (ms) | eventual runs with causal violations | causal violations (causal mode) |
|---|---|---|---|---|---|---|
| 1 | no | 0.00 ± 0.00 | 10.43 ± 0.04 | 10.40 ± 0.04 | 0/5 | 0 |
| 1.5 | no | 0.00 ± 0.01 | 10.68 ± 0.04 | 10.64 ± 0.07 | 0/5 | 0 |
| 1.75 | no | 0.00 ± 0.00 | 10.66 ± 0.07 | 10.61 ± 0.07 | 0/5 | 0 |
| 2 | no | 0.01 ± 0.01 | 10.66 ± 0.04 | 10.61 ± 0.07 | 0/5 | 0 |
| 2.25 | yes | 1.49 ± 0.30 | 10.68 ± 0.04 | 10.62 ± 0.04 | 0/5 | 0 |
| 2.5 | yes | 8.84 ± 1.90 | 10.87 ± 0.12 | 10.58 ± 0.06 | 0/5 | 0 |
| 3 | yes | 27.72 ± 1.51 | 13.97 ± 0.40 | 10.62 ± 0.11 | 4/5 | 0 |
| 4 | yes | 33.78 ± 0.12 | 23.79 ± 0.45 | 10.61 ± 0.07 | 5/5 | 0 |
| 6 | yes | 33.74 ± 0.18 | 43.65 ± 0.61 | 10.62 ± 0.07 | 5/5 | 0 |
