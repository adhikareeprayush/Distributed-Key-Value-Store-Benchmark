Cost of causal consistency with sticky clients (E1): throughput in ops/s (mean ± 95% CI over runs), throughput cost of causal relative to eventual with 95% CI, CPU time and inter-replica bytes per operation (eventual / causal), and dependency entries per update

| Topology | Wl. | Eventual | Causal | Cost (%) | CPU \mus/op | Bytes/op | Deps |
|---|---|---|---|---|---|---|---|
| uniform | B | 64,000 ± 365 | 61,976 ± 417 | 3.2 [2.4, 3.9] | 80.3 / 82.8 | 14 / 18 | 3.00 |
| uniform | A | 49,075 ± 277 | 45,511 ± 578 | 7.3 [6.1, 8.4] | 111.1 / 122.4 | 133 / 176 | 3.00 |
| uniform | W | 44,896 ± 119 | 40,002 ± 183 | 10.9 [10.5, 11.3] | 124.6 / 144.7 | 236 / 313 | 3.00 |
| geo3 | B | 64,093 ± 342 | 62,100 ± 435 | 3.1 [2.4, 3.8] | 80.0 / 82.6 | 14 / 18 | 3.00 |
| geo3 | A | 49,115 ± 256 | 45,432 ± 518 | 7.5 [6.5, 8.5] | 111.5 / 123.0 | 133 / 176 | 3.00 |
| geo3 | W | 45,137 ± 245 | 39,853 ± 186 | 11.7 [11.2, 12.2] | 124.5 / 145.8 | 236 / 313 | 3.00 |
| asym6 | B | 64,333 ± 458 | 62,133 ± 398 | 3.4 [2.6, 4.2] | 79.8 / 82.8 | 14 / 18 | 3.00 |
| asym6 | A | 49,137 ± 330 | 45,375 ± 327 | 7.7 [6.9, 8.4] | 111.4 / 123.2 | 133 / 176 | 3.00 |
| asym6 | W | 45,128 ± 150 | 39,548 ± 264 | 12.4 [11.8, 12.9] | 124.6 / 146.1 | 236 / 313 | 3.00 |
