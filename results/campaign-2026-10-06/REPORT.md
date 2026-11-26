# TriConsist — experiment report

Generated 2026-10-06 08:50 from `results/campaign-2026-10-06`. Numbers are mean ± 95% CI over repetitions (no CI when a configuration ran once).

## Testbed

| Check | Measured |
|---|---|
| CPU | AMD Ryzen 7 5800H with Radeon Graphics (16 logical CPUs) |
| Memory | 14149568 kB |
| Kernel | Linux 7.1.4-arch1-1 x86_64 |
| Go | go1.26.5-X:nodwarf5 |
| CPU governor / boost | performance / 1 |
| Git commit | 9b3bb8a2aca4 (dirty) |
| Experiments | 7 (e1_throughput_latency, e2_delay_sweep, e3_causal_cost, e4_anomalies, e5_partition, e6_cluster_size, e7_skew) |

## E1 — Throughput vs latency

![Fig. 3/4: throughput vs p99 latency (log–log); points along each line are 1, 4, 16 and 64 closed-loop clients, left to right.](figures/fig03_throughput_latency.png)

*Fig. 3/4: throughput vs p99 latency (log–log); points along each line are 1, 4, 16 and 64 closed-loop clients, left to right.*

| workload | delay (ms) | mode | throughput (ops/s) | p99 (ms) | runs |
|---|---|---|---|---|---|
| A (50/50) | 0 | causal | 58,827 ± 334 | 2.44 ± 0.01 | 5 |
| A (50/50) | 0 | eventual | 63,594 ± 228 | 2.27 ± 0.03 | 5 |
| A (50/50) | 0 | strong | 12,817 ± 69 | 9.27 ± 0.08 | 5 |
| A (50/50) | 10 | causal | 57,874 ± 281 | 2.71 ± 0.03 | 5 |
| A (50/50) | 10 | eventual | 63,295 ± 478 | 2.48 ± 0.04 | 5 |
| A (50/50) | 10 | strong | 1,945 ± 4 | 45.22 ± 0.23 | 5 |
| B (95/5) | 0 | causal | 79,757 ± 971 | 1.94 ± 0.03 | 5 |
| B (95/5) | 0 | eventual | 82,735 ± 607 | 1.89 ± 0.03 | 5 |
| B (95/5) | 0 | strong | 17,951 ± 161 | 6.90 ± 0.07 | 5 |
| B (95/5) | 10 | causal | 80,357 ± 844 | 1.96 ± 0.04 | 5 |
| B (95/5) | 10 | eventual | 83,787 ± 339 | 1.88 ± 0.02 | 5 |
| B (95/5) | 10 | strong | 2,796 ± 6 | 43.91 ± 0.00 | 5 |
| F (read-modify-write) | 0 | causal | 42,279 ± 148 | 3.41 ± 0.03 | 5 |
| F (read-modify-write) | 0 | eventual | 45,122 ± 591 | 3.21 ± 0.06 | 5 |
| F (read-modify-write) | 0 | strong | 9,514 ± 61 | 13.68 ± 0.09 | 5 |
| F (read-modify-write) | 10 | causal | 41,711 ± 299 | 3.96 ± 0.06 | 5 |
| F (read-modify-write) | 10 | eventual | 44,541 ± 227 | 3.69 ± 0.06 | 5 |
| F (read-modify-write) | 10 | strong | 1,463 ± 6 | 85.41 ± 0.36 | 5 |

## E2 — Latency vs network delay (H1)

![Fig. 5/6: p50 read and write latency and throughput vs one-way delay, Workload A; dotted grey lines are the ABD model (read 2d, write 4d).](figures/fig05_latency_vs_delay.png)

*Fig. 5/6: p50 read and write latency and throughput vs one-way delay, Workload A; dotted grey lines are the ABD model (read 2d, write 4d).*

| Check | Measured |
|---|---|
| eventual read: slope of p50 vs d (model 0) | 0.00 (95% CI ± 0.00), intercept 0.60 ms, R² 0.018 |
| eventual write: slope of p50 vs d (model 0) | 0.00 (95% CI ± 0.00), intercept 0.61 ms, R² 0.025 |
| causal read: slope of p50 vs d (model 0) | 0.00 (95% CI ± 0.00), intercept 0.64 ms, R² 0.024 |
| causal write: slope of p50 vs d (model 0) | 0.00 (95% CI ± 0.00), intercept 0.66 ms, R² 0.031 |
| strong read: slope of p50 vs d (model 2) | 2.00 (95% CI ± 0.00), intercept 1.66 ms, R² 1.000 |
| strong write: slope of p50 vs d (model 4) | 4.00 (95% CI ± 0.00), intercept 3.08 ms, R² 1.000 |

| workload | d (ms) | mode | read p50 (ms) | write p50 (ms) | throughput (ops/s) | runs |
|---|---|---|---|---|---|---|
| A (50/50) | 0 | causal | 0.63 ± 0.01 | 0.65 ± 0.01 | 47,877 ± 493 | 5 |
| A (50/50) | 0 | eventual | 0.59 ± 0.01 | 0.60 ± 0.01 | 51,442 ± 636 | 5 |
| A (50/50) | 0 | strong | 1.86 ± 0.02 | 3.11 ± 0.03 | 11,992 ± 107 | 5 |
| A (50/50) | 1 | causal | 0.65 ± 0.01 | 0.67 ± 0.01 | 46,497 ± 304 | 5 |
| A (50/50) | 1 | eventual | 0.61 ± 0.00 | 0.62 ± 0.00 | 50,024 ± 156 | 5 |
| A (50/50) | 1 | strong | 3.71 ± 0.01 | 7.40 ± 0.02 | 5,734 ± 18 | 5 |
| A (50/50) | 5 | causal | 0.64 ± 0.00 | 0.67 ± 0.00 | 46,353 ± 145 | 5 |
| A (50/50) | 5 | eventual | 0.60 ± 0.00 | 0.62 ± 0.00 | 50,349 ± 289 | 5 |
| A (50/50) | 5 | strong | 11.41 ± 0.07 | 22.71 ± 0.07 | 1,851 ± 3 | 5 |
| A (50/50) | 10 | causal | 0.64 ± 0.00 | 0.67 ± 0.00 | 46,350 ± 331 | 5 |
| A (50/50) | 10 | eventual | 0.60 ± 0.01 | 0.61 ± 0.00 | 50,364 ± 489 | 5 |
| A (50/50) | 10 | strong | 21.54 ± 0.07 | 42.97 ± 0.18 | 986 ± 3 | 5 |
| A (50/50) | 25 | causal | 0.64 ± 0.00 | 0.67 ± 0.00 | 46,522 ± 339 | 5 |
| A (50/50) | 25 | eventual | 0.61 ± 0.00 | 0.62 ± 0.00 | 50,233 ± 474 | 5 |
| A (50/50) | 25 | strong | 51.56 ± 0.15 | 103.02 ± 0.00 | 411 ± 2 | 5 |
| A (50/50) | 50 | causal | 0.64 ± 0.00 | 0.66 ± 0.00 | 46,565 ± 273 | 5 |
| A (50/50) | 50 | eventual | 0.60 ± 0.00 | 0.62 ± 0.00 | 50,274 ± 270 | 5 |
| A (50/50) | 50 | strong | 101.45 ± 0.00 | 202.90 ± 0.00 | 209 ± 1 | 5 |
| C (read-only) | 0 | causal | 0.44 ± 0.00 | – | 69,675 ± 636 | 5 |
| C (read-only) | 0 | eventual | 0.43 ± 0.00 | – | 71,867 ± 800 | 5 |
| C (read-only) | 0 | strong | 1.73 ± 0.01 | – | 17,294 ± 144 | 5 |
| C (read-only) | 1 | causal | 0.44 ± 0.00 | – | 70,194 ± 246 | 5 |
| C (read-only) | 1 | eventual | 0.42 ± 0.00 | – | 72,482 ± 271 | 5 |
| C (read-only) | 1 | strong | 3.75 ± 0.02 | – | 8,474 ± 34 | 5 |
| C (read-only) | 5 | causal | 0.44 ± 0.00 | – | 70,184 ± 592 | 5 |
| C (read-only) | 5 | eventual | 0.42 ± 0.00 | – | 72,526 ± 305 | 5 |
| C (read-only) | 5 | strong | 11.69 ± 0.07 | – | 2,732 ± 8 | 5 |
| C (read-only) | 10 | causal | 0.44 ± 0.00 | – | 70,480 ± 512 | 5 |
| C (read-only) | 10 | eventual | 0.42 ± 0.00 | – | 72,727 ± 594 | 5 |
| C (read-only) | 10 | strong | 21.61 ± 0.09 | – | 1,478 ± 3 | 5 |
| C (read-only) | 25 | causal | 0.44 ± 0.00 | – | 70,263 ± 293 | 5 |
| C (read-only) | 25 | eventual | 0.42 ± 0.00 | – | 72,773 ± 397 | 5 |
| C (read-only) | 25 | strong | 51.77 ± 0.00 | – | 619 ± 0 | 5 |
| C (read-only) | 50 | causal | 0.44 ± 0.00 | – | 70,388 ± 361 | 5 |
| C (read-only) | 50 | eventual | 0.42 ± 0.00 | – | 72,779 ± 315 | 5 |
| C (read-only) | 50 | strong | 101.97 ± 0.00 | – | 314 ± 0 | 5 |

| workload | delay (ms) | a | b | throughput ratio a/b [95% CI] | p (Holm) |
|---|---|---|---|---|---|
| workload_a | 0 | eventual | causal | 1.074 [1.060, 1.089] | 8.9e-06 |
| workload_a | 0 | eventual | strong | 4.290 [4.235, 4.345] | 2.3e-14 |
| workload_a | 0 | causal | strong | 3.992 [3.947, 4.038] | 1.4e-15 |
| workload_a | 1 | eventual | causal | 1.076 [1.069, 1.083] | 1.6e-06 |
| workload_a | 1 | eventual | strong | 8.724 [8.692, 8.756] | 3.3e-21 |
| workload_a | 1 | causal | strong | 8.109 [8.057, 8.162] | 2.7e-14 |
| workload_a | 5 | eventual | causal | 1.086 [1.080, 1.092] | 2.5e-07 |
| workload_a | 5 | eventual | strong | 27.199 [27.047, 27.353] | 1.8e-13 |
| workload_a | 5 | causal | strong | 25.041 [24.963, 25.119] | 7e-19 |
| workload_a | 10 | eventual | causal | 1.087 [1.076, 1.098] | 1.4e-06 |
| workload_a | 10 | eventual | strong | 51.093 [50.605, 51.585] | 1.3e-12 |
| workload_a | 10 | causal | strong | 47.021 [46.692, 47.352] | 2.1e-14 |
| workload_a | 25 | eventual | causal | 1.080 [1.069, 1.091] | 1.6e-06 |
| workload_a | 25 | eventual | strong | 122.258 [121.129, 123.396] | 3.1e-14 |
| workload_a | 25 | causal | strong | 113.227 [112.414, 114.047] | 1.6e-16 |
| workload_a | 50 | eventual | causal | 1.080 [1.073, 1.087] | 5.5e-08 |
| workload_a | 50 | eventual | strong | 240.776 [239.015, 242.549] | 7.2e-21 |
| workload_a | 50 | causal | strong | 223.015 [221.336, 224.706] | 2.4e-21 |
| workload_c | 0 | eventual | causal | 1.031 [1.019, 1.044] | 0.00038 |
| workload_c | 0 | eventual | strong | 4.156 [4.107, 4.205] | 7.3e-15 |
| workload_c | 0 | causal | strong | 4.029 [3.988, 4.071] | 4.3e-16 |
| workload_c | 1 | eventual | causal | 1.033 [1.028, 1.037] | 1.3e-06 |
| workload_c | 1 | eventual | strong | 8.553 [8.514, 8.593] | 2.8e-20 |
| workload_c | 1 | causal | strong | 8.283 [8.246, 8.321] | 4.4e-20 |
| workload_c | 5 | eventual | causal | 1.033 [1.025, 1.042] | 0.00016 |
| workload_c | 5 | eventual | strong | 26.545 [26.430, 26.661] | 4.1e-20 |
| workload_c | 5 | causal | strong | 25.687 [25.476, 25.901] | 3.7e-13 |
| workload_c | 10 | eventual | causal | 1.032 [1.023, 1.041] | 0.00015 |
| workload_c | 10 | eventual | strong | 49.216 [48.819, 49.616] | 3.2e-12 |
| workload_c | 10 | causal | strong | 47.695 [47.355, 48.039] | 1.3e-12 |
| workload_c | 25 | eventual | causal | 1.036 [1.030, 1.042] | 5.6e-06 |
| workload_c | 25 | eventual | strong | 117.656 [117.017, 118.299] | 1.9e-12 |
| workload_c | 25 | causal | strong | 113.598 [113.127, 114.072] | 6.8e-13 |
| workload_c | 50 | eventual | causal | 1.034 [1.028, 1.040] | 5.6e-06 |
| workload_c | 50 | eventual | strong | 232.006 [231.009, 233.008] | 3.1e-13 |
| workload_c | 50 | causal | strong | 224.382 [223.239, 225.531] | 7e-13 |

### Cost per operation

![Fig. 9: CPU, messages and bytes per client operation.](figures/fig09_cost_per_op.png)

*Fig. 9: CPU, messages and bytes per client operation.*

| d (ms) | mode | CPU per op (µs, all replicas) | inter-replica messages per op | inter-replica bytes per op | dependency entries per update |
|---|---|---|---|---|---|
| 0 | causal | 115.70 ± 1.20 | 0.55 ± 0.00 | 175.86 ± 0.22 | 3.00 ± 0.00 |
| 0 | eventual | 104.48 ± 1.19 | 0.60 ± 0.00 | 133.43 ± 0.14 | 0.00 ± 0.00 |
| 0 | strong | 481.40 ± 5.07 | 3.01 ± 0.00 | 159.75 ± 0.31 | – |
| 10 | causal | 120.64 ± 0.61 | 0.52 ± 0.00 | 175.55 ± 0.28 | 3.00 ± 0.00 |
| 10 | eventual | 108.52 ± 1.19 | 0.56 ± 0.00 | 133.08 ± 0.23 | 0.00 ± 0.00 |
| 10 | strong | 774.11 ± 13.14 | 3.02 ± 0.01 | 159.90 ± 1.15 | – |

## E3 — Where causal consistency's cost comes from (H2)

![Fig. 8: visibility, buffering and session-wait cost of causal mode by topology.](figures/fig08_causal_cost.png)

*Fig. 8: visibility, buffering and session-wait cost of causal mode by topology.*

![Fig. 7: update-visibility CDFs, eventual vs causal.](figures/fig07_visibility_cdf.png)

*Fig. 7: update-visibility CDFs, eventual vs causal.*

| topology | mode | affinity | throughput (ops/s) | visibility p50 (ms) | visibility p99 (ms) | buffered (%) | session wait p99 (ms) | bytes/op |
|---|---|---|---|---|---|---|---|---|
| asym3 | causal | random | 3,694.1 ± 27.9 | 19.07 ± 0.12 | 31.13 ± 0.00 | 27.1 ± 0.4 | 30.87 ± 0.00 | 178.4 ± 0.6 |
| asym3 | causal | sticky | 46,220.6 ± 231.6 | 14.18 ± 0.04 | 31.37 ± 0.07 | 28.5 ± 0.2 | – | 175.7 ± 0.2 |
| asym3 | eventual | random | 47,302.4 ± 330.3 | 10.58 ± 0.00 | 31.60 ± 0.09 | – | – | 133.1 ± 0.3 |
| asym3 | eventual | sticky | 49,758.3 ± 175.0 | 10.52 ± 0.00 | 31.29 ± 0.07 | – | – | 132.8 ± 0.1 |
| asym6 | causal | random | 1,857.5 ± 13.0 | 47.58 ± 0.76 | 61.21 ± 0.00 | 31.8 ± 0.6 | 60.95 ± 0.00 | 178.3 ± 1.1 |
| asym6 | causal | sticky | 46,251.1 ± 171.2 | 44.17 ± 0.00 | 61.21 ± 0.00 | 33.8 ± 0.1 | – | 175.5 ± 0.2 |
| asym6 | eventual | random | 47,416.7 ± 233.8 | 10.58 ± 0.00 | 61.47 ± 0.00 | – | – | 133.2 ± 0.1 |
| asym6 | eventual | sticky | 49,743.3 ± 246.5 | 10.53 ± 0.04 | 61.21 ± 0.00 | – | – | 132.9 ± 0.2 |
| geo3 | causal | random | 1,669.9 ± 24.3 | 37.36 ± 0.00 | 63.05 ± 0.00 | 0.0 ± 0.0 | 63.05 ± 0.00 | 178.7 ± 2.2 |
| geo3 | causal | sticky | 46,123.5 ± 177.9 | 37.36 ± 0.00 | 63.31 ± 0.00 | 0.0 ± 0.0 | – | 175.6 ± 0.2 |
| geo3 | eventual | random | 47,291.8 ± 305.3 | 37.36 ± 0.00 | 63.57 ± 0.00 | – | – | 133.1 ± 0.2 |
| geo3 | eventual | sticky | 49,956.7 ± 270.8 | 37.36 ± 0.00 | 63.15 ± 0.18 | – | – | 133.0 ± 0.2 |
| uniform | causal | random | 7,319.8 ± 21.3 | 10.26 ± 0.00 | 11.19 ± 0.04 | 0.0 ± 0.0 | 10.98 ± 0.00 | 178.7 ± 0.2 |
| uniform | causal | sticky | 46,200.5 ± 98.5 | 10.45 ± 0.00 | 11.88 ± 0.07 | 0.0 ± 0.0 | – | 175.6 ± 0.1 |
| uniform | eventual | random | 47,261.4 ± 238.6 | 10.39 ± 0.00 | 12.29 ± 0.10 | – | – | 133.1 ± 0.3 |
| uniform | eventual | sticky | 49,954.7 ± 234.6 | 10.39 ± 0.00 | 11.76 ± 0.10 | – | – | 133.0 ± 0.1 |

## E4 — Anomaly matrix (H3)

![Fig. 10: anomaly rates per mode and client affinity (mean over runs; 0 = never observed).](figures/fig10_anomaly_matrix.png)

*Fig. 10: anomaly rates per mode and client affinity (mean over runs; 0 = never observed).*

![Fig. 11: how stale the stale reads were.](figures/fig11_staleness_cdf.png)

*Fig. 11: how stale the stale reads were.*

| Check | Measured |
|---|---|
| eventual: runs linearizable / causal violations / session violations | 0/60 / 479204 / 178670 |
| causal: runs linearizable / causal violations / session violations | 0/60 / 0 / 0 |
| strong: runs linearizable / causal violations / session violations | 60/60 / 0 / 0 |

| mode | clients | topology | runs | linearizable runs | causal viol. | RYW viol. | MR viol. | stale reads (%) | unknown keys | histories capped |
|---|---|---|---|---|---|---|---|---|---|---|
| causal | random | asym6 | 10 | 0/10 | 0 | 0 | 0 | 1.57 ± 0.13 | 0 | 0/10 |
| causal | random | geo3 | 10 | 0/10 | 0 | 0 | 0 | 1.91 ± 0.14 | 0 | 0/10 |
| causal | random | uniform | 10 | 0/10 | 0 | 0 | 0 | 1.65 ± 0.12 | 0 | 0/10 |
| causal | sticky | asym6 | 10 | 0/10 | 0 | 0 | 0 | 20.89 ± 1.37 | 0 | 10/10 |
| causal | sticky | geo3 | 10 | 0/10 | 0 | 0 | 0 | 35.23 ± 2.10 | 0 | 10/10 |
| causal | sticky | uniform | 10 | 0/10 | 0 | 0 | 0 | 10.33 ± 0.79 | 0 | 10/10 |
| eventual | random | asym6 | 10 | 0/10 | 86419 | 34045 | 9831 | 16.75 ± 1.18 | 0 | 10/10 |
| eventual | random | geo3 | 10 | 0/10 | 361947 | 81096 | 28434 | 35.36 ± 2.11 | 0 | 10/10 |
| eventual | random | uniform | 10 | 0/10 | 25265 | 20929 | 4335 | 10.39 ± 0.84 | 0 | 10/10 |
| eventual | sticky | asym6 | 10 | 0/10 | 5573 | 0 | 0 | 17.39 ± 1.21 | 0 | 10/10 |
| eventual | sticky | geo3 | 10 | 0/10 | 0 | 0 | 0 | 36.16 ± 2.22 | 0 | 10/10 |
| eventual | sticky | uniform | 10 | 0/10 | 0 | 0 | 0 | 10.70 ± 0.84 | 0 | 10/10 |
| strong | random | asym6 | 10 | 10/10 | 0 | 0 | 0 | 0.00 ± 0.00 | 0 | 0/10 |
| strong | random | geo3 | 10 | 10/10 | 0 | 0 | 0 | 0.00 ± 0.00 | 0 | 0/10 |
| strong | random | uniform | 10 | 10/10 | 0 | 0 | 0 | 0.00 ± 0.00 | 0 | 0/10 |
| strong | sticky | asym6 | 10 | 10/10 | 0 | 0 | 0 | 0.00 ± 0.00 | 0 | 0/10 |
| strong | sticky | geo3 | 10 | 10/10 | 0 | 0 | 0 | 0.00 ± 0.00 | 0 | 0/10 |
| strong | sticky | uniform | 10 | 10/10 | 0 | 0 | 0 | 0.00 ± 0.00 | 0 | 0/10 |

## E5 — Partition (H4)

![Fig. 12: successful operations per second on each side of the partition (mean over runs).](figures/fig12_partition_timeline.png)

*Fig. 12: successful operations per second on each side of the partition (mean over runs).*

| mode | majority throughput during partition (% of before) | isolated replica (% of before) | recovery after heal, majority / isolated (s) | linearizable runs | causal viol. |
|---|---|---|---|---|---|
| eventual | 110 ± 0 | 128 ± 1 | 0.7 ± 0.3 / 1.2 ± 0.1 | 0/5 | 0 |
| causal | 111 ± 1 | 132 ± 2 | 1.1 ± 0.1 / 1.7 ± 0.1 | 0/5 | 0 |
| strong | 101 ± 2 | 0 ± 0 | 0.0 ± 0.0 / 0.3 ± 0.1 | 5/5 | 0 |

## E6 — Cluster size (H5)

![Fig. 13: effect of cluster size.](figures/fig13_cluster_size.png)

*Fig. 13: effect of cluster size.*

| d (ms) | replicas | mode | throughput | write p50 (ms) | msgs/op |
|---|---|---|---|---|---|
| 0 | 3 | causal | 45,228 ± 107 | 0.64 ± 0.00 | 0.59 ± 0.00 |
| 0 | 3 | eventual | 48,298 ± 405 | 0.60 ± 0.00 | 0.62 ± 0.00 |
| 0 | 3 | strong | 12,023 ± 44 | 2.91 ± 0.02 | 3.01 ± 0.00 |
| 0 | 5 | causal | 45,685 ± 137 | 0.62 ± 0.00 | 1.17 ± 0.00 |
| 0 | 5 | eventual | 50,076 ± 107 | 0.56 ± 0.00 | 1.17 ± 0.00 |
| 0 | 5 | strong | 9,299 ± 94 | 3.77 ± 0.02 | 6.04 ± 0.01 |
| 10 | 3 | causal | 44,230 ± 289 | 0.65 ± 0.00 | 0.56 ± 0.00 |
| 10 | 3 | eventual | 47,218 ± 249 | 0.61 ± 0.00 | 0.59 ± 0.00 |
| 10 | 3 | strong | 925 ± 4 | 42.91 ± 0.15 | 3.02 ± 0.01 |
| 10 | 5 | causal | 43,805 ± 218 | 0.65 ± 0.00 | 1.13 ± 0.00 |
| 10 | 5 | eventual | 48,021 ± 169 | 0.59 ± 0.00 | 1.12 ± 0.00 |
| 10 | 5 | strong | 920 ± 4 | 43.12 ± 0.00 | 6.04 ± 0.02 |

## E7 — Key skew

![Fig. 14: sensitivity to key skew (Workload A, d = 10 ms).](figures/fig14_skew.png)

*Fig. 14: sensitivity to key skew (Workload A, d = 10 ms).*

| keys | mode | throughput | write-back rate (%) | stale reads (%) | causal viol. |
|---|---|---|---|---|---|
| uniform | causal | 47,171 ± 217 | – | 13.80 ± 0.10 | 0 |
| uniform | eventual | 50,536 ± 515 | – | 14.53 ± 0.27 | 0 |
| uniform | strong | 990 ± 7 | 0.59 ± 0.11 | 0.00 ± 0.00 | 0 |
| zipf 0.5 | causal | 47,009 ± 200 | – | 13.67 ± 0.13 | 0 |
| zipf 0.5 | eventual | 50,508 ± 452 | – | 14.58 ± 0.19 | 0 |
| zipf 0.5 | strong | 992 ± 2 | 0.64 ± 0.15 | 0.00 ± 0.00 | 0 |
| zipf 0.99 | causal | 46,793 ± 381 | – | 19.47 ± 0.18 | 0 |
| zipf 0.99 | eventual | 50,348 ± 249 | – | 20.33 ± 0.15 | 0 |
| zipf 0.99 | strong | 985 ± 4 | 1.85 ± 0.26 | 0.00 ± 0.00 | 0 |
