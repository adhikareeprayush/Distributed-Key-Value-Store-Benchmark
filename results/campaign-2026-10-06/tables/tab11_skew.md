Key-skew sensitivity.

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
