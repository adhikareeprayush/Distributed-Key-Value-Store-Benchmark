Anomalies found by the history checkers (sums over runs). Capped histories were verified on their first 400 000 operations; dropping operations cannot create violations, so counts are lower bounds.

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
