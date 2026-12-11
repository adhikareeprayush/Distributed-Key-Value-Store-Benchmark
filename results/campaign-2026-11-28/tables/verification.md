Every run's complete history was checked for causal consistency and session guarantees (read-your-writes, monotonic reads). Eventual consistency is the negative control.

| Exp. | Mode | Runs | Errors | capped | checked (M) | runs | total | runs | total |
|---|---|---|---|---|---|---|---|---|---|
| E1 | eventual | 45 | 0 | 0 | 42.8 | 15 | 36,961 | 0 | 0 |
| E1 | causal | 45 | 0 | 0 | 39.9 | 0 | 0 | 0 | 0 |
| E2 | eventual | 45 | 0 | 0 | 39.7 | 16 | 17,987 | 0 | 0 |
| E2 | causal | 45 | 0 | 0 | 36.6 | 0 | 0 | 0 | 0 |
| E3 | eventual | 70 | 0 | 0 | 57.6 | 60 | 873,576 | 60 | 271,863 |
| E3 | causal | 70 | 0 | 0 | 33.7 | 0 | 0 | 0 | 0 |
