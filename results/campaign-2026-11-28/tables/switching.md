Cost of moving clients (E3, workload A): every client moves to another replica after every n operations. Throughput in ops/s (mean ± 95% CI), slowdown (eventual/causal), the lower bound C/(L_0 + \bar d/n), mean wait per switch in causal mode (measured and predicted by replaying the history), session violations of eventual consistency per 1{,}000 operations, and causal and session violations in causal mode

| Topology | n | Eventual | Causal | Slowdown | (ops/s) | measured | replay | viol./1k | viol. |
|---|---|---|---|---|---|---|---|---|---|
| uniform | 1 | 43,780 ± 2,463 | 5,846 ± 34 | 7.49 | 2,972 | 5.2 | 5.0 | 6.02 | 0 |
| uniform | 4 | 44,881 ± 2,212 | 12,013 ± 131 | 3.74 | 9,792 | 9.2 | 9.1 | 5.80 | 0 |
| uniform | 16 | 44,055 ± 3,611 | 28,795 ± 861 | 1.53 | 22,975 | 9.5 | 9.3 | 3.69 | 0 |
| uniform | 64 | 46,243 ± 2,234 | 37,887 ± 2,407 | 1.22 | 34,629 | 9.3 | 9.1 | 1.01 | 0 |
| uniform | 256 | 45,835 ± 3,220 | 39,900 ± 2,244 | 1.15 | 39,658 | 9.2 | 9.0 | 0.25 | 0 |
| uniform | 1,024 | 45,823 ± 3,252 | 42,893 ± 2,374 | 1.07 | 41,152 | 9.3 | 9.1 | 0.06 | 0 |
| uniform | never | 47,921 ± 2,329 | 41,487 ± 2,513 | 1.16 | -- | -- | -- | 0.00 | 0 |
| geo3 | 1 | 42,821 ± 2,850 | 1,309 ± 6 | 32.71 | 710 | 24.2 | 23.9 | 13.97 | 0 |
| geo3 | 4 | 44,955 ± 2,512 | 2,954 ± 19 | 15.22 | 2,704 | 42.1 | 41.8 | 13.93 | 0 |
| geo3 | 16 | 46,067 ± 1,625 | 10,480 ± 73 | 4.40 | 9,082 | 44.1 | 43.9 | 12.45 | 0 |
| geo3 | 64 | 45,491 ± 2,919 | 27,692 ± 857 | 1.64 | 22,138 | 43.9 | 43.7 | 7.67 | 0 |
| geo3 | 256 | 45,751 ± 2,353 | 36,982 ± 2,060 | 1.24 | 34,558 | 43.6 | 43.4 | 2.01 | 0 |
| geo3 | 1,024 | 46,439 ± 2,365 | 42,025 ± 2,158 | 1.11 | 40,196 | 43.7 | 43.5 | 0.51 | 0 |
| geo3 | never | 48,623 ± 662 | 42,323 ± 2,652 | 1.15 | -- | -- | -- | 0.00 | 0 |
