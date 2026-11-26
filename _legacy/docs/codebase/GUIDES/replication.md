# Guide: `internal/replication/replication.go`

Semantic walkthrough (companion to [line-by-line doc](internal/replication/replication.go.md)).

---

## `Options` (lines 16–34)

| Field | Purpose |
|-------|---------|
| `PeerDelay` | Simulated RTT on every Replicate RPC |
| `DelayPrefix` + `Delay` | Extra delay for causal-chain experiment keys |

---

## Handlers

### EventualHandler (lines 42–61)

Async Replicate, no deps. Returns immediately.

### CausalHandler (lines 63–83)

Async Replicate **with** `val.Deps`. Peers buffer until deps satisfied.

### StrongHandler (lines 85–133)

Waits for quorum acks (`⌊n/2⌋+1` including origin). Put blocks on slowest peer.

---

## Factory

`NewHandler(mode, ...)` selects handler at startup — no runtime switching.

---

## Defense note

On localhost with `PeerDelay=0`, strong quorum is near-free; causal pays CPU for deps + buffer. See `run_network_delay_bench.sh`.
