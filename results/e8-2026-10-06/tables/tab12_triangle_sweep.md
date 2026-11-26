Triangle-inequality sweep: one link k times slower (base 10 ms one-way), sticky clients, Workload A.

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
