# Handler Selection

Each node process reads `--mode` once at startup. The mode selects a
`replication.Handler` implementation via `replication.NewHandler()`:

| --mode    | Handler            | Replication behavior                          |
|-----------|--------------------|-----------------------------------------------|
| eventual  | EventualHandler    | Async replicate to all peers; no deps         |
| causal    | CausalHandler      | Async replicate with deps; peers use buffer   |
| strong    | StrongHandler      | Block until quorum acks                       |

Rules:
- Mode is validated before handler creation; invalid values exit fatally.
- There is no runtime mode switching; changing mode requires restart.
- All three handlers share the same `OnWrite(ctx, key, val)` contract.
- `main.go` passes store, HLC, optional buffer, and peer clients to `NewHandler`.