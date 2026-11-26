# kvstore — Distributed Key-Value Store

A university major project: a **distributed key-value store** (like a simplified Redis spread across multiple machines) that can run in three **consistency modes** — eventual, causal, and strong.

This README explains **everything built** and teaches the **Go and distributed-systems concepts** used throughout the project. The core system is complete: a working 3-node cluster in all three modes, a benchmark driver, and a correctness checker, all covered by tests.

---

## Table of Contents

1. [The big picture](#the-big-picture)
2. [Implementation status](#implementation-status)
3. [How each mode works](#how-each-mode-works)
4. [Repository layout](#repository-layout)
5. [Go basics you need right now](#go-basics-you-need-right-now)
6. [Distributed systems concepts](#distributed-systems-concepts)
7. [File-by-file walkthrough](#file-by-file-walkthrough)
8. [How to run the project](#how-to-run-the-project)
9. [Testing and benchmarking](#testing-and-benchmarking)
10. [Architecture diagram](#architecture-diagram)
11. [Known limitations and future work](#known-limitations-and-future-work)
12. [Further reading in this repo](#further-reading-in-this-repo)

---

## The big picture

Imagine three computers (called **nodes**) that each hold a copy of a database:

```
Client  ──writes/reads──►  Node 1  ◄──replicate──►  Node 2
                              ▲
                              └──replicate──►  Node 3
```

- A **client** sends `Put`, `Get`, or `Delete` requests over the network.
- Each **node** stores key-value pairs in memory.
- When one node receives a write, it **replicates** (copies) that write to the other nodes.
- **How** replication works depends on the **consistency mode** you choose at startup.

| Mode | Plain English | Trade-off |
|------|---------------|-----------|
| **Eventual** | Writes spread quickly; reads may be briefly stale | Fast, simple |
| **Causal** | Related operations stay in the right order across nodes | Slower, smarter ordering |
| **Strong** | A write only succeeds after enough nodes confirm it | Slowest, strongest guarantees |

---

## Implementation status

Everything below is **implemented and tested**. The system builds, all unit tests pass
(`go test ./...`), and an end-to-end script exercises all three modes on a live 3-node cluster.

| Area | Status | Where |
|------|--------|-------|
| Project structure, `go.mod`, `.gitignore` | Done | repo root |
| Protocol definitions (`.proto`) + generated gRPC code | Done | `proto/kv`, `proto/replication` |
| Node entry point + gRPC server startup | Done | `cmd/node/main.go` |
| Thread-safe in-memory store (Put/Get/Delete, LWW apply) | Done | `internal/store/store.go` |
| Hybrid Logical Clock (`Send`/`Receive`/`Compare`) | Done | `internal/hlc/hlc.go` |
| Causal delivery buffer (hold + drain) | Done | `internal/buffer/buffer.go` |
| Replication handlers (eventual / causal / strong) | Done | `internal/replication/replication.go` |
| gRPC servers (client `KVStore` + node `Replication`) | Done | `internal/server/node.go` |
| Benchmark driver (YCSB-style) + CLI | Done | `bench/`, `cmd/bench` |
| Correctness / convergence checker + CLI | Done | `internal/checker`, `cmd/checker` |
| Unit tests with real assertions | Done | `*_test.go` across packages |
| End-to-end + Docker cluster | Done | `scripts/e2e_test.sh`, `docker-compose.yml` |
| Design docs (HLC, buffer, handler selection, bench schema) | Done | `docs/` |

---

## How each mode works

All three modes share the same `OnWrite(ctx, key, val)` handler contract. The mode is chosen
once at startup via `--mode` and never changes at runtime.

### Eventual
`Put` writes locally, assigns an HLC timestamp, then **fires replication to all peers
asynchronously** (fire-and-forget) and returns immediately. Peers apply incoming writes with
**last-write-wins** on the HLC timestamp, so replicas converge quickly.

### Causal
Like eventual, but each `Put` carries **dependencies** — the keys/timestamps the client read
before writing (tracked per node in a `ReadTracker`). Peers pass incoming writes through the
**causal buffer**: a write is applied only once every dependency is satisfied in the local
store, otherwise it is held and re-checked when the store changes.

### Strong
`Put` **replicates first and blocks** until a write quorum (`⌊n/2⌋ + 1`, counting the local
node) acknowledges, then applies locally and returns. If the quorum is not reached, the write
returns an error.

---

## Repository layout

```
kvstore/
├── cmd/                        ← runnable programs (one folder each)
│   ├── node/main.go          ← the node process (starts the gRPC servers)
│   ├── bench/main.go         ← YCSB-style benchmark client
│   └── checker/main.go       ← cross-node consistency checker
├── internal/                 ← private application code (not imported by outsiders)
│   ├── hlc/                  ← Hybrid Logical Clock
│   ├── buffer/               ← Causal delivery buffer
│   ├── store/                ← In-memory key-value map
│   ├── replication/          ← How writes are copied to peers
│   ├── server/               ← gRPC service implementation (Node)
│   └── checker/              ← Convergence-checking library
├── proto/                      ← API contracts + generated Go code
│   ├── kv/                   ← Client-facing gRPC API
│   └── replication/          ← Node-to-node gRPC API
├── bench/                      ← Workload definitions + benchmark driver
│   └── workloads/            ← YAML workload files
├── docs/                       ← Design documents and diagrams
├── scripts/                    ← run_bench.sh, e2e_test.sh, plotting
├── docker-compose.yml          ← Runs 3 nodes in containers
├── Dockerfile                  ← Builds the node binary into a container image
└── go.mod                      ← Module name and dependencies
```

### Why `internal/`?

In Go, code under a folder named `internal` **cannot be imported by other projects**. It signals “this is private to our app.” Only `cmd/node` and packages inside `internal/` should talk to each other.

### Why `cmd/node/`?

Go convention: each runnable program gets its own folder under `cmd/`. Our single binary is the **node** process.

---

## Go basics you need right now

You do not need to be a Go expert yet. These are the ideas already used in this repo.

### 1. Packages

Every `.go` file starts with:

```go
package store
```

A **package** is a group of related code. The folder name usually matches the package name. `package main` is special — it means “this folder builds an executable program.”

### 2. Imports

```go
import (
    "fmt"           // standard library — printing
    "github.com/.../internal/store"  // our own code
)
```

Imports bring in code from other packages. The long `github.com/adhikareeprayush/kv-store/...` path comes from `go.mod` (the **module path**).

### 3. `func main()`

```go
func main() {
    // runs when you execute the program
}
```

Only `package main` has a `main` function. That is the entry point — like `if __name__ == "__main__"` in Python.

### 4. Types and structs

A **struct** groups related fields (like a class with only data fields, no inheritance):

```go
type Value struct {
    Data      []byte
    Timestamp hlc.Timestamp
    Deps      []Dependency
}
```

- `[]byte` — a slice (dynamic array) of bytes. Good for arbitrary binary data.
- `[]Dependency` — a slice of `Dependency` structs.

### 5. Capitalization = public vs. private

In Go, **exported** (public) names start with a **capital letter**:

| Name | Who can use it |
|------|----------------|
| `Value`, `OnWrite`, `New` | Any package that imports this one |
| `onWrite`, `data` | Only inside this package |

That is why the interface method is `OnWrite`, not `onWrite`.

### 6. Pointers (`*`)

```go
Store *store.Store
```

A **pointer** holds the memory address of a value, not a copy. We pass pointers when:
- Multiple parts of the program must share the **same** store or clock.
- Structs are large and copying would be wasteful.

`store.New()` returns `*Store` — a pointer to a new `Store`.

### 7. Interfaces

```go
type Handler interface {
    OnWrite(ctx context.Context, key string, val store.Value) error
}
```

An **interface** is a contract: “anything that has an `OnWrite` method with this signature is a `Handler`.”

All three handler structs implement the same interface. That lets `main.go` pick one at startup without caring which concrete type it got:

```go
handler := replication.NewHandler(modeVal, ...)  // returns Handler
```

This is **polymorphism** without class inheritance.

### 8. Methods on structs

```go
func (h *EventualHandler) OnWrite(ctx context.Context, key string, val store.Value) error {
    return nil
}
```

`(h *EventualHandler)` means “this function belongs to `EventualHandler`.” `h` is like `self` in Python or `this` in Java.

### 9. Constructor pattern: `New()`

Go has no constructors. The convention is a package-level function:

```go
func New() *Store { return &Store{} }
```

`&Store{}` creates a new `Store` and returns a pointer to it.

### 10. `switch` and factory functions

```go
func NewHandler(mode string, ...) Handler {
    switch mode {
    case "eventual":
        return &EventualHandler{...}
    case "causal":
        return &CausalHandler{...}
  ...
    }
}
```

`NewHandler` is a **factory** — it builds the right handler based on the mode string.

### 11. Command-line flags

```go
mode := flag.String("mode", "eventual", "Consistency mode...")
flag.Parse()
modeVal := *mode
```

- `flag.String` returns a **pointer to string** (`*string`).
- `*mode` **dereferences** the pointer to get the actual string value.
- Users run: `./node --mode=causal --port=50051 --peers=host:50052`

### 12. Error handling

```go
func OnWrite(...) error {
    return nil  // nil means "no error"
}
```

Go functions often return `error` as the last value. `nil` means success. Later you will see:

```go
if err != nil {
    log.Fatal(err)
}
```

### 13. `context.Context`

```go
OnWrite(ctx context.Context, key string, val store.Value) error
```

**Context** carries deadlines, cancellation signals, and request-scoped values across API boundaries. gRPC passes a context into every RPC handler. You will use it when replication calls time out or are cancelled.

### 14. The blank identifier `_`

```go
_, _ = peer.Replicate(context.Background(), req)
```

`_` means “I am intentionally ignoring this value.” Eventual replication is fire-and-forget, so we discard the response and error from a peer call.

### 15. Channels and signals (in `main.go`)

```go
quit := make(chan os.Signal, 1)
signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
<-quit
```

- A **channel** is Go’s way for goroutines to communicate (like a typed queue).
- `signal.Notify` sends Ctrl+C (`SIGINT`) into `quit`.
- `<-quit` **blocks** until something is received — the program waits until you press Ctrl+C.

### 16. Slices and `append`

```go
var peerList []string
peerList = append(peerList, "node2:50052")
```

A **slice** is a growable array. `append` adds elements.

### 17. Import aliases

```go
pb "github.com/adhikareeprayush/kv-store/proto/replication"
```

`pb` is a short name for the long import path. Generated protobuf code lives there; `pb.ReplicationClient` is the gRPC client type for talking to peers.

### 18. Tests

Files ending in `_test.go` hold tests. Each core package has real assertions — for example
`internal/hlc` checks monotonicity, `internal/store` checks last-write-wins, and
`internal/server` spins up two in-process nodes and verifies a write replicates:

```go
func TestApplyLastWriteWins(t *testing.T) { /* ... */ }
```

Run all tests with:

```bash
go test ./...
```

---

## Distributed systems concepts

### Key-value store

A database that maps **keys** (strings) to **values** (bytes). Example: `Put("user:42", "Alice")`, then `Get("user:42")` returns `"Alice"`.

Our store lives in RAM (in-memory), not on disk — fine for a research project.

### Replication

Copying a write from the node that received it to **peer nodes**, so every replica eventually holds the same data. The replication handler’s `OnWrite` is called **after** a local `Put` succeeds on the originating node.

### Eventual consistency

Replicate as fast as possible; do not wait for peers. Reads on another node might return old data for a short time, but updates **eventually** converge.

### Causal consistency

If operation B **depends on** operation A (e.g. you read a value, then write based on it), every node must apply A before B. We track this with:

- **Dependencies** (`Deps`) attached to each value
- A **causal buffer** that holds writes whose dependencies are not ready yet

### Strong consistency (quorum writes)

A write only succeeds after a **quorum** (majority) of nodes acknowledge it — e.g. 2 out of 3. Slower, but you know the write is durable on multiple machines before the client gets a response.

### Hybrid Logical Clock (HLC)

Physical clocks on different machines are never perfectly synchronized. A **logical clock** counts events instead. An **HLC** combines:

- **Wall time** (`WallTime`) — nanoseconds from the real clock
- **Logical counter** (`Logical`) — increments when two events happen at the same wall time

Together they give timestamps that respect causal order **and** stay close to real time. See `docs/hlc_spec.md` for the `Send()` and `Receive()` rules.

### gRPC

A high-performance **RPC** (Remote Procedure Call) framework. Instead of REST JSON over HTTP, the client calls functions that look local but run on another machine:

```
client.Put(PutRequest{...})  →  network  →  server.Put(...)
```

gRPC uses **HTTP/2** and **Protocol Buffers** for compact binary messages.

### Protocol Buffers (protobuf)

A language for describing message shapes and services in `.proto` files:

```protobuf
service KVStore {
  rpc Put(PutRequest) returns (PutResponse);
}
```

The `protoc` compiler generates Go structs and gRPC client/server code (the `*.pb.go` and `*_grpc.pb.go` files). **Do not edit generated files by hand** — change `.proto` and regenerate.

### Docker & Docker Compose

- **Docker** packages the app into a **container** (lightweight isolated environment).
- **Docker Compose** runs multiple containers from one config file.

Our `docker-compose.yml` starts three nodes on a shared network `kvnet`:

| Container | Host port | Peers |
|-----------|-----------|-------|
| node1 | 50051 | node2, node3 |
| node2 | 50052 | node1, node3 |
| node3 | 50053 | node1, node2 |

Inside Docker, nodes reach each other by **service name** (`node1`, `node2`, `node3`), not `localhost`.

---

## File-by-file walkthrough

### `cmd/node/main.go`

The runnable node program. It:

1. Parses `--mode`, `--port`, `--peers`
2. Validates the mode string
3. Creates a `Store`, `Clock`, and (in causal mode) a `Buffer`
4. Dials the peer nodes as `Replication` gRPC clients
5. Builds the right `Handler` and a `server.Node`
6. Registers both gRPC services and serves until Ctrl+C, then shuts down gracefully

### `internal/store/store.go`

The thread-safe in-memory store. `Value` holds:

| Field | Meaning |
|-------|---------|
| `Data` | The value bytes |
| `Timestamp` | When this version was written (HLC) |
| `Deps` | Keys+timestamps this write must come after (causal mode) |
| `Deleted` | Tombstone flag for deletes |

`Put` writes unconditionally (local client writes). `Apply` / `ApplyDelete` implement
**last-write-wins**: a replicated write is only accepted if its HLC timestamp is newer than the
stored one. Reads are protected by an `RWMutex`.

### `internal/hlc/hlc.go`

The per-node Hybrid Logical Clock. Implements `Send()`, `Receive()`, and `Compare()` per
`docs/hlc_spec.md`, with mutex-protected state and overflow checks on the logical counter.

### `internal/buffer/buffer.go`

The causal hold queue. `Receive()` applies a write immediately if its dependencies are
satisfied, otherwise holds it; `drain` re-scans the held queue until no more progress can be
made (applying one write may unblock others).

### `internal/replication/replication.go`

- **`Handler` interface** — one method: `OnWrite`
- **`EventualHandler`** — fire-and-forget replicate to all peers
- **`CausalHandler`** — replicate with dependency metadata for the peer buffer
- **`StrongHandler`** — block until a write quorum acknowledges
- **`NewHandler`** — factory used by `main.go`

### `internal/server/node.go`

Implements both gRPC services. `Node` handles client `Put`/`Get`/`Delete` (assigning HLC
timestamps and invoking the handler) and the peer `Replicate` RPC (merging the incoming HLC and
applying via the store or causal buffer). In causal mode a `ReadTracker` records reads so the
next write can attach them as dependencies.

### `proto/kv/kv.proto`

Client API. Messages: `PutRequest`, `GetRequest`, `DeleteRequest`, and responses that include `HLCTimestamp`.

### `proto/replication/replication.proto`

Internal node API. `ReplicateRequest` carries `key`, `value`, `timestamp`, and optional `deps` (for causal mode).

### `docs/handler_selection.md`

Table mapping `--mode` → handler type and behavior rules.

### `docs/architecture.mmd` / `docs/architecture.png`

Visual diagram: Client → gRPC → Node internals (HLC, Store, Buffer, Handler) → Peers.

### `bench/` + `cmd/bench`

`bench/workload.go` loads a YAML workload (record count, operation mix, key distribution).
`bench/ycsb_driver.go` loads records, runs the operation mix, records latency percentiles, and
appends a summary row to a CSV (schema in `docs/benchmark_schema.md`). `cmd/bench` is the CLI.

### `internal/checker` + `cmd/checker`

Reads the same keys from every node and reports whether the values match, with a
`WaitForConvergence` helper that polls until replicas agree or a timeout expires. `cmd/checker`
is the CLI used by the benchmark and e2e scripts.

### `docker-compose.yml` + `Dockerfile`

Builds the node binary and runs three fully-functional nodes on a shared `kvnet` network. The
`Dockerfile` uses a Go toolchain matching `go.mod` and produces a small Alpine image.

### `go.mod`

Declares the module path `github.com/adhikareeprayush/kv-store` and dependencies (`grpc`,
`protobuf`, `yaml.v3`). Run `go mod tidy` after adding imports.

---

## How to run the project

### Prerequisites

- [Go](https://go.dev/dl/) 1.25+ (matching `go.mod`)
- [Docker](https://docs.docker.com/get-docker/) + Docker Compose (for the 3-node cluster)

### Build and run locally (single node)

```bash
cd /path/to/kvstore
go build -o bin/node ./cmd/node
./bin/node --mode=eventual --port=50051 --peers=localhost:50052,localhost:50053
```

You should see:

```
Node starting...
Mode: eventual
Port: 50051
Peers: [localhost:50052 localhost:50053]
Node running. Press Ctrl+C to stop.
```

The node is now serving the client `KVStore` API and the peer `Replication` API on the port.
Press Ctrl+C to exit (it shuts down gracefully).

### Run three nodes in Docker

```bash
docker compose up --build
```

Three fully-functional nodes start on ports 50051–50053, replicating to each other over the
`kvnet` network. Ctrl+C (or `docker compose down`) stops them.

### Dashboard

With the cluster running, start the web dashboard to **test Put/Get/Delete** and **view
benchmark charts** comparing all three modes:

```bash
chmod +x scripts/start_dashboard.sh
./scripts/start_dashboard.sh
```

Open **http://localhost:8080**. Benchmark charts load from `bench/results/paper/` (generate
data first with `./scripts/run_paper_experiments.sh` if the charts are empty).

### Regenerate the architecture PNG

Source: `docs/architecture.mmd`. Options:

```bash
# Option A: Kroki (no Chrome needed)
curl -sS -X POST "https://kroki.io/mermaid/png" \
  -H "Content-Type: text/plain" \
  --data-binary @docs/architecture.mmd \
  -o docs/architecture.png

# Option B: mermaid-cli (requires Chromium)
npx @mermaid-js/mermaid-cli -i docs/architecture.mmd -o docs/architecture.png
```

---

## Testing and benchmarking

### Unit tests

```bash
go test ./...            # all packages
go test ./... -race      # with the race detector
```

Covers the store (LWW, tombstones), HLC (monotonicity, receive rules), causal buffer
(hold/drain), replication handlers (async replicate, quorum), and an in-process two-node
replication test in `internal/server`.

### End-to-end (local 3-node cluster)

```bash
./scripts/e2e_test.sh
```

For each mode (eventual, causal, strong) this builds the binaries, starts a 3-node cluster,
runs a basic Put/Get/Delete check, runs a short benchmark, and verifies replica convergence
with the checker. It prints a pass/fail summary.

### Benchmark a running cluster

```bash
# Start a cluster first (locally or via docker compose), then:
./bin/bench \
  --target=localhost:50051 \
  --workload=bench/workloads/workload_a.yaml \
  --mode=eventual \
  --output=bench/results/summary.csv
```

`scripts/run_bench.sh` wraps building the binaries, running the benchmark, and checking
convergence. Results are appended to a CSV (columns documented in
[`docs/benchmark_schema.md`](docs/benchmark_schema.md)) and can be plotted with
`scripts/plot.gnuplot`.

### Check convergence across nodes

```bash
./bin/checker \
  --nodes=localhost:50051,localhost:50052,localhost:50053 \
  --key-prefix=user --key-count=100 --settle=3s
```

Exits non-zero if the nodes do not converge to matching values within the settle window.

---

## Architecture diagram

```
Client
  │
  │ gRPC (Put / Get / Delete)
  ▼
┌─────────────────────────────────────────┐
│  Node                                   │
│  ┌─────────────────────────────────┐    │
│  │ Client-facing gRPC (KVStore)    │    │
│  └──────────────┬──────────────────┘    │
│                 │ after Put             │
│                 ▼                       │
│  ┌──────────────────────────────────┐   │
│  │ Replication Handler              │   │
│  │ (Eventual / Causal / Strong)     │   │
│  └──────────────┬───────────────────┘   │
│                 │ Replicate RPC         │
│                 ▼                       │
│  HLC ◄──► Store ◄── Buffer (causal)     │
└─────────────────┬───────────────────────┘
                  │
                  ▼
            Peer nodes (2 & 3)
```

Full diagram: [`docs/architecture.png`](docs/architecture.png).

---

## Known limitations and future work

The core system is complete, but a few deliberate simplifications remain (reasonable for a
research/coursework project):

- **In-memory only** — no persistence; data is lost when a node restarts.
- **Delete encoding** — deletes replicate as an empty value; a key can't store a genuinely
  empty byte value distinct from a tombstone.
- **Causal dependency scope** — dependencies are tracked **per node** via a `ReadTracker`,
  not per client session, so it best matches sequential single-client workloads.
- **No membership changes** — the peer set is fixed at startup; there is no dynamic
  join/leave, failure detection, or re-sync after a partition heals.
- **Static security** — gRPC uses insecure (plaintext) transport, fine for local/Docker use.

Natural next steps: on-disk persistence, per-session causal contexts, anti-entropy/gossip to
repair divergence, and TLS between nodes.

---

## Further reading in this repo

- **[Midterm defense guide](docs/codebase/GUIDES/PROJECT.md)** — architecture, modes, experiment pipeline  
- **[Full codebase index](docs/codebase/GUIDES/INDEX.md)** — what each file does and why it exists  
- **[Semantic guides](docs/codebase/GUIDES/)** — `server-node`, `replication` deep dives  
- `docs/hlc_spec.md`, `docs/buffer_spec.md`, `docs/experiment_plan.md` — design specs

| Document | What it explains |
|----------|------------------|
| [`docs/hlc_spec.md`](docs/hlc_spec.md) | Hybrid Logical Clock rules |
| [`docs/buffer_spec.md`](docs/buffer_spec.md) | Causal buffer apply/hold logic |
| [`docs/handler_selection.md`](docs/handler_selection.md) | How `--mode` picks a handler |
| [`docs/benchmark_schema.md`](docs/benchmark_schema.md) | Benchmark CSV column definitions |

### Useful external resources

- [A Tour of Go](https://go.dev/tour/) — interactive Go introduction
- [Go by Example](https://gobyexample.com/) — short snippets for each language feature
- [gRPC Go quick start](https://grpc.io/docs/languages/go/quickstart/)
- [Protocol Buffers overview](https://protobuf.dev/overview/)

---

## Team & project context

**Project:** Causal Consistency in Distributed Key-Value Stores  
**Institution:** Tribhuvan University, Purwanchal Campus  
**Team:** Prayush Adhikari · Rajesh Thapa · Riva Koirala · Sagar Mainali
