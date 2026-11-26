# TriConsist — Design

This document specifies the system precisely enough to write the report's theory and
methodology chapters from it. Code references are given per section. Diagram source:
`docs/architecture.mmd` (render at https://mermaid.live or with `mmdc`).

## 1. Shared substrate (identical in every mode)

| Component | Behaviour | Code |
|---|---|---|
| Versions | HLC timestamp `(l, c, node)`; `l` = max physical time seen (ns), `c` = counter, `node` = tie-breaker. Strict total order. | `internal/hlc` |
| HLC rules | send: `l' = max(l, pt)`; `c = c+1` if `l' = l` else 0. receive(m): `l' = max(l, l_m, pt)`; `c = max(c, c_m)+1` if `l' = l = l_m`; `c+1` if `l' = l`; `c_m+1` if `l' = l_m`; else 0 (Kulkarni et al. 2014). | `hlc.Send`, `hlc.Receive` |
| Store | 64-shard in-memory map; **every** write (local or remote) goes through `Apply`, which keeps the larger version (last-writer-wins). Deletes are tombstones. | `internal/store` |
| Transport | gRPC; one connection per ordered replica pair; client connections undelayed. HTTP/2 flow-control windows are WAN-sized (4 MB per stream, 16 MB per connection) — the 64 KB default is below the bandwidth–delay product of a 100 ms link and added up to 70 ms of queueing in the pilot. | `internal/server` (`PeerWindow`) |
| Network emulation | Each inter-replica connection is wrapped by a link that delays every byte chunk in **both** directions by the one-way delay ± uniform jitter, delivering in order (like TCP). Blocking a link emulates a partition (bytes queue, then flow after the heal). Measured overhead: +0.2 ms per hop from timer wake-up. | `internal/netem` |
| Client API | `Put`, `Get`, `Delete` with an optional dependency list (used only in causal mode). | `proto/kv/kv.proto`, `internal/client` |

## 2. Eventual mode

```mermaid
sequenceDiagram
  participant C as Client
  participant R1 as Replica 1
  participant R2 as Replica 2
  C->>R1: Put(k, v)
  R1->>R1: ts = HLC.send(); Apply(k, v, ts)
  R1-->>C: ok(ts)
  R1->>R2: stream Batch{k, v, ts} (FIFO, async)
  R2->>R2: HLC.receive(ts); Apply(k, v, ts)
  R2-->>R1: Ack(seq)
  C->>R1: Get(k)
  R1-->>C: local value
```

- Writes return after the local apply; replication is asynchronous through a per-peer
  **outbox**: updates get consecutive sequence numbers, are batched (≤ 256) on one gRPC
  stream, and are kept until cumulatively acknowledged. On a stream failure the outbox
  reconnects with exponential backoff and retransmits; receivers drop duplicates by
  sequence number. Delivery is therefore reliable and FIFO per link (`replication/outbox.go`).
- Guarantee: **eventual consistency** — once writes stop and links work, replicas apply the
  same set of writes and LWW makes them identical.

## 3. Causal mode

State per replica: applied **version vector** `VV[j]` = newest timestamp applied from origin
`j`, and one FIFO queue per origin for updates waiting on dependencies.

State per client session: **causal context** `ctx[j]` = newest version from origin `j` the
session has read or written.

| Step | Rule |
|---|---|
| Client write at replica i | wait until `VV ≥ ctx` (only if the client moved replicas); `HLC.observe(ctx)`; `ts = HLC.send()`; apply locally; `VV[i] = ts`; send update with `deps = ctx` to every peer (same FIFO stream as eventual). Client sets `ctx[i] = ts`. |
| Client read at replica i | wait until `VV ≥ ctx`; return the local value and its version `v`; client sets `ctx[v.node] = max(ctx[v.node], v)`. |
| Remote update u from origin j | if j's queue is empty and `VV[k] ≥ u.deps[k]` for all `k ≠ j`, apply it and set `VV[j] = u.ts`; otherwise append it to j's queue. After every apply, repeatedly apply queue heads whose deps are now covered. |

Why it is causal: timestamps from one origin increase in send order and links are FIFO, so
`VV[j] ≥ t` means every update from `j` up to `t` is applied. An update is applied only after
everything in its writer's context, and that context covers everything the writer read or
wrote, transitively (each value read was itself applied only after its own dependencies).
So a replica's visible state is always causally closed, and a session never observes a
version older than its context (read-your-writes, monotonic reads, writes-follow-reads,
monotonic writes). Combined with LWW this is **causal+** consistency. The scheme is the
dependency-vector approach of lazy replication (Ladin et al.) used per data centre by Cure
and CausalSpartan; here every replica plays the role of a data centre.

Metadata: ≤ N timestamps per update (16 bytes each on the wire before compression).
Costs measured: dependency entries per update, buffered fraction, buffer wait, buffer depth,
session wait (`internal/buffer`, `replication.Causal`).

## 4. Strong mode — multi-writer ABD

```mermaid
sequenceDiagram
  participant C as Client
  participant R1 as Replica 1 (coordinator)
  participant R2 as Replica 2
  participant R3 as Replica 3
  C->>R1: Put(k, v)
  par query phase
    R1->>R2: QuorumRead(k)
    R1->>R3: QuorumRead(k)
  end
  R2-->>R1: (v2, ts2)
  Note over R1: majority = self + first reply; ts = HLC.send() after observe(max ts)
  par store phase
    R1->>R2: QuorumWrite(k, v, ts)
    R1->>R3: QuorumWrite(k, v, ts)
  end
  R2-->>R1: ack
  R1-->>C: ok(ts)
  Note over R3: late reply still applied (background)
```

- **Write**: query a majority for the highest version, choose a strictly larger HLC
  version (node id breaks ties, as the writer id does in ABD tags), store at a majority.
  2 round trips.
- **Read**: query a majority; if every reply carries the same version, return it (1 round
  trip); otherwise write the newest value back to a majority first (2 round trips).
- The coordinator counts itself as one quorum member and returns at the first majority;
  calls to slower replicas continue in the background so minorities also converge.
- Guarantee: **linearizability** per key (Attiya, Bar-Noy & Dolev 1995; multi-writer form
  of Lynch & Shvartsman). Availability needs a majority: an isolated replica cannot serve.

Analytical latency with one-way delay *d* to the nearest majority peer: read ≈ 2d (4d with
write-back), write ≈ 4d; eventual and causal ≈ 0 network latency (local).

## 5. Verification (every run)

Each benchmark session records every operation (invoke/return time, key, unique value id,
version, replica). Values are unique, so every read identifies the write it observed.
`internal/verify` then computes:

| Check | Definition | Must hold for |
|---|---|---|
| Linearizability | Porcupine search for a legal total order per key (register model); timeouts reported as *unknown* | strong |
| Causal (CC) | Bouajjani et al. bad patterns over `co = (so ∪ wr)+`: CyclicCO, ThinAirRead, WriteCOInitRead, WriteCORead | causal, strong |
| Causal+ under LWW | no read returns a version older than a same-key write in its causal past | causal, strong |
| Session | read-your-writes, monotonic reads | causal, strong |
| Staleness | a read is stale if a newer version had *completed* before it started; k = versions missed, t = how long the newer one had been complete (PBS) | 0 for strong |

The checkers are validated on hand-built anomalous histories (`verify_test.go`) and by
negative controls: eventual-mode runs under asymmetric links must show causal violations,
causal-mode runs must show stale reads (`e2e_test.go`).

## 6. Measurement

- Driver: closed-loop sessions (YCSB thread model, zero think time), round-robin home
  replicas, sticky or random affinity; warm-up excluded; per-operation-type HDR-style
  histograms (≤ 0.8 % error); 100 ms throughput timelines, also split by home replica.
- Keys: YCSB scrambled-zipfian (θ = 0.99 uses YCSB's ζ(10¹⁰) constant) or uniform.
- Replicas: one process each, pinned to one physical core (2 SMT threads, `GOMAXPROCS=2`);
  the load generator is pinned to the remaining cores.
- Replica metrics are reset after the load phase and scraped after the run; convergence time
  is measured by comparing every replica's `/state`.
