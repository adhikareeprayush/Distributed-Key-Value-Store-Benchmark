Confidence intervals for the cost of moving clients (E3): causal throughput with clients that switch every n operations relative to sticky clients, the same as a percentage below sticky, and the slowdown eventual/causal. Ratios of geometric means over runs with 95% CIs from Welch's t on log throughput

| Topology | n | Causal(n) / causal(sticky) | Below sticky (%) | Slowdown (ev./causal) |
|---|---|---|---|---|
| uniform | 1 | 0.14 [0.13, 0.15] | 85.9 [85.0, 86.7] | 7.48 [7.06, 7.93] |
| uniform | 4 | 0.29 [0.27, 0.31] | 71.0 [69.3, 72.7] | 3.73 [3.55, 3.93] |
| uniform | 16 | 0.69 [0.66, 0.74] | 30.5 [26.4, 34.5] | 1.53 [1.41, 1.65] |
| uniform | 64 | 0.91 [0.85, 0.98] | 8.7 [1.9, 15.0] | 1.22 [1.14, 1.31] |
| uniform | 256 | 0.96 [0.90, 1.03] | 3.8 [-2.8, 10.0] | 1.15 [1.06, 1.24] |
| uniform | 1,024 | 1.03 [0.97, 1.11] | -3.4 [-10.7, 3.4] | 1.07 [0.99, 1.15] |
| uniform | never | -- | -- | 1.16 [1.08, 1.23] |
| geo3 | 1 | 0.03 [0.03, 0.03] | 96.9 [96.7, 97.1] | 32.67 [30.55, 34.94] |
| geo3 | 4 | 0.07 [0.07, 0.07] | 93.0 [92.6, 93.4] | 15.21 [14.36, 16.11] |
| geo3 | 16 | 0.25 [0.23, 0.26] | 75.2 [73.6, 76.7] | 4.39 [4.24, 4.55] |
| geo3 | 64 | 0.65 [0.62, 0.70] | 34.5 [30.4, 38.4] | 1.64 [1.54, 1.75] |
| geo3 | 256 | 0.87 [0.82, 0.94] | 12.6 [6.4, 18.4] | 1.24 [1.16, 1.32] |
| geo3 | 1,024 | 0.99 [0.93, 1.06] | 0.7 [-6.3, 7.2] | 1.11 [1.04, 1.18] |
| geo3 | never | -- | -- | 1.15 [1.08, 1.22] |
