# Guide: `internal/server/node.go`

Semantic walkthrough (companion to [line-by-line doc](internal/server/node.go.md)).

---

## Types

### `ReadTracker` (lines 15–37)

Per-node list of `(key, min_timestamp)` from client **Get** calls (causal mode only).

| Method | Lines | Behavior |
|--------|-------|----------|
| `Record` | 25–29 | Append dependency after Get |
| `SnapshotAndClear` | 31–36 | Copy deps and reset on next Put |

### `Node` (lines 39–63)

gRPC service implementation. Creates `ReadTracker` only when `mode == "causal"`.

---

## Client RPCs

### `Put` (lines 65–92)

1. `HLC.Send()` → timestamp  
2. Build `store.Value`; causal: attach `Deps` from tracker  
3. **Strong:** replicate first, then local Put  
4. **Eventual/causal:** local Put first, then replicate  

### `Get` (lines 94–109)

Local store read. Causal: `Tracker.Record(key, ts)`.

### `Delete` (lines 111–135)

Same ordering rules as Put (tombstone).

---

## `Replicate` (lines 137–166)

Incoming peer write: merge HLC → causal uses `Buffer.Receive()` → else LWW `Apply`.

---

## Mode comparison

| Step | Eventual | Causal | Strong |
|------|----------|--------|--------|
| Put local | Before replicate | Before replicate | After quorum |
| Get tracking | No | Yes | No |
| Peer apply | LWW | Buffer | LWW |
