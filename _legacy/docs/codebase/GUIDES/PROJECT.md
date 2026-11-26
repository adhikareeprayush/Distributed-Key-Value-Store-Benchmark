# kvstore — project guide (midterm defense)

**Module:** `github.com/adhikareeprayush/kv-store`  
**Purpose:** A 3-node replicated in-memory key-value store comparing three consistency modes — **eventual**, **causal**, and **strong** — using Hybrid Logical Clocks (HLC) and a causal delivery buffer.

---

## What this system does

Clients talk to any node over gRPC (`Put`, `Get`, `Delete`). Writes are timestamped with a local HLC, stored in memory, and replicated to peer nodes. The behavior on replicate depends on `--mode`:

| Mode | Write path | Read path | Replication |
|------|------------|-----------|-------------|
| **eventual** | Local store, async fire-and-forget to peers | Direct store read | No dependency metadata; last-write-wins on peers |
| **causal** | Local store + attach read-deps; async replicate with deps | Records read keys in per-node tracker | Peers buffer writes until dependencies visible |
| **strong** | Quorum replicate **then** local store | Direct store read | Blocks until ⌊n/2⌋+1 nodes ack (including origin) |

---

## Architecture (request flow)

```
Client ──gRPC──► Node (cmd/node)
                    │
                    ├─ HLC.Send() on write
                    ├─ Store (in-memory map)
                    ├─ ReadTracker (causal only)
                    ├─ replication.Handler.OnWrite()
                    │     ├─ EventualHandler  → async Replicate RPC
                    │     ├─ CausalHandler    → async Replicate + deps
                    │     └─ StrongHandler    → sync quorum Replicate
                    └─ Buffer.Receive() on incoming Replicate (causal peers)
```

See also: [`docs/architecture.mmd`](../../architecture.mmd), [`docs/architecture.png`](../../architecture.png).

---

## Repository layout

| Path | Doc | Role |
|------|-----|------|
| `cmd/node/` | [cmd/node/main.go.md](cmd/node/main.go.md) | Server binary |
| `cmd/bench/` | [cmd/bench/main.go.md](cmd/bench/main.go.md) | YCSB benchmark client |
| `cmd/checker/` | [cmd/checker/main.go.md](cmd/checker/main.go.md) | Consistency verifier |
| `cmd/experiments/` | [cmd/experiments/main.go.md](cmd/experiments/main.go.md) | Staleness + causal trials |
| `internal/server/` | [internal/server/node.go.md](internal/server/node.go.md) | gRPC services |
| `internal/replication/` | [internal/replication/replication.go.md](internal/replication/replication.go.md) | Mode handlers |
| `internal/buffer/` | [internal/buffer/buffer.go.md](internal/buffer/buffer.go.md) | Causal buffer |
| `internal/hlc/` | [internal/hlc/hlc.go.md](internal/hlc/hlc.go.md) | Hybrid Logical Clock |
| `bench/` | [bench/ycsb_driver.go.md](bench/ycsb_driver.go.md) | YCSB driver |

Full index: **[INDEX.md](INDEX.md)**

---

## Build & run

```bash
go build -o bin/node ./cmd/node
go build -o bin/bench ./cmd/bench
go build -o bin/checker ./cmd/checker
go build -o bin/experiments ./cmd/experiments

./scripts/run_paper_experiments.sh
docker compose up --build -d
```

---

## Regenerate docs

```bash
python3 scripts/generate_codebase_docs.py
```

Output: `docs/codebase/GUIDES/<path>.md`
