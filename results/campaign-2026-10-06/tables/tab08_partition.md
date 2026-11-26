Availability during a partition isolating replica 3.

| mode | majority throughput during partition (% of before) | isolated replica (% of before) | recovery after heal, majority / isolated (s) | linearizable runs | causal viol. |
|---|---|---|---|---|---|
| eventual | 110 ± 0 | 128 ± 1 | 0.7 ± 0.3 / 1.2 ± 0.1 | 0/5 | 0 |
| causal | 111 ± 1 | 132 ± 2 | 1.1 ± 0.1 / 1.7 ± 0.1 | 0/5 | 0 |
| strong | 101 ± 2 | 0 ± 0 | 0.0 ± 0.0 / 0.3 ± 0.1 | 5/5 | 0 |
