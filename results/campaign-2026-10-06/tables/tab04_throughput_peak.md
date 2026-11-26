Throughput and p99 latency at 64 clients (mean ± 95% CI over runs).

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
