Replay prediction where dependency waiting can occur (topologies that violate the triangle inequality; sticky clients). Causal runs: share of updates the buffer held (mean ± 95% CI), the replay of the same runs' histories, and its absolute error (mean / max over runs, percentage points). Eventual runs: the replay of their histories (what a causal buffer would have held; deliveries that overtake a dependency) and the causal anomalies observed

| Configuration | measured | replay | error | held | overtaking | runs | per run |
|---|---|---|---|---|---|---|---|
| E1 asym6 A | 33.82 ± 0.04 | 33.82 | 0.00 / 0.00 | 33.67 | 31.92 | 5/5 | 3,487 |
| E1 asym6 B | 33.77 ± 0.12 | 33.77 | 0.00 / 0.00 | 33.71 | 30.84 | 5/5 | 3,881 |
| E1 asym6 W | 33.95 ± 0.13 | 33.96 | 0.00 / 0.01 | 33.66 | 16.24 | 5/5 | 24 |
| E2 k=2.25 | 1.63 ± 0.04 | 1.48 | 0.14 / 0.19 | 1.93 | 0.39 | 0/5 | 0 |
| E2 k=2.5 | 10.05 ± 0.09 | 10.06 | 0.01 / 0.02 | 11.79 | 1.96 | 1/5 | 0 |
| E2 k=3 | 27.85 ± 0.53 | 27.93 | 0.08 / 0.10 | 29.31 | 7.35 | 5/5 | 5 |
| E2 k=4 | 33.72 ± 0.14 | 33.72 | 0.00 / 0.01 | 33.67 | 19.92 | 5/5 | 141 |
| E2 k=6 | 33.76 ± 0.21 | 33.76 | 0.00 / 0.00 | 33.73 | 31.93 | 5/5 | 3,451 |
