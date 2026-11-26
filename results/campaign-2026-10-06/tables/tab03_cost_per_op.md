Resource cost per client operation, Workload A.

| d (ms) | mode | CPU per op (µs, all replicas) | inter-replica messages per op | inter-replica bytes per op | dependency entries per update |
|---|---|---|---|---|---|
| 0 | causal | 115.70 ± 1.20 | 0.55 ± 0.00 | 175.86 ± 0.22 | 3.00 ± 0.00 |
| 0 | eventual | 104.48 ± 1.19 | 0.60 ± 0.00 | 133.43 ± 0.14 | 0.00 ± 0.00 |
| 0 | strong | 481.40 ± 5.07 | 3.01 ± 0.00 | 159.75 ± 0.31 | – |
| 10 | causal | 120.64 ± 0.61 | 0.52 ± 0.00 | 175.55 ± 0.28 | 3.00 ± 0.00 |
| 10 | eventual | 108.52 ± 1.19 | 0.56 ± 0.00 | 133.08 ± 0.23 | 0.00 ± 0.00 |
| 10 | strong | 774.11 ± 13.14 | 3.02 ± 0.01 | 159.90 ± 1.15 | – |
