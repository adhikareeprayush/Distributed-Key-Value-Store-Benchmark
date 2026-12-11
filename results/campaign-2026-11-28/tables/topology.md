Dependency waiting depends on the triangle inequality, not on the size of the delays (E1, sticky clients): share of updates held in the causal buffer (measured and predicted), update visibility (eventual / causal, ms) and causal anomalies of eventual consistency

| Topology | Wl. | violated | measured | predicted | p50 (ms) | p99 (ms) | runs | per run |
|---|---|---|---|---|---|---|---|---|
| uniform | B | no | 0.00 ± 0.00 | 0.00 | 10.3 / 10.3 | 11.1 / 11.2 | 0/5 | 0 |
| uniform | A | no | 0.00 ± 0.00 | 0.00 | 10.4 / 10.5 | 12.0 / 12.1 | 0/5 | 0 |
| uniform | W | no | 0.00 ± 0.00 | 0.00 | 10.5 / 10.5 | 12.1 / 12.2 | 0/5 | 0 |
| geo3 | B | no | 0.00 ± 0.00 | 0.00 | 37.4 / 37.4 | 62.8 / 62.8 | 0/5 | 0 |
| geo3 | A | no | 0.00 ± 0.00 | 0.00 | 37.4 / 37.4 | 63.3 / 63.4 | 0/5 | 0 |
| geo3 | W | no | 0.00 ± 0.00 | 0.00 | 37.4 / 37.6 | 63.4 / 63.6 | 0/5 | 0 |
| asym6 | B | yes | 33.77 ± 0.12 | 33.77 | 10.4 / 39.4 | 60.7 / 60.9 | 5/5 | 3,881 |
| asym6 | A | yes | 33.82 ± 0.04 | 33.82 | 10.6 / 44.1 | 61.3 / 61.5 | 5/5 | 3,487 |
| asym6 | W | yes | 33.95 ± 0.13 | 33.96 | 10.6 / 38.4 | 61.4 / 61.7 | 5/5 | 24 |
