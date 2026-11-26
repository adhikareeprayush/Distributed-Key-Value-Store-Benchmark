#!/usr/bin/env python3
"""Generate descriptive docs in docs/codebase/GUIDES/ (not line-by-line dumps)."""
from __future__ import annotations

import os
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
OUT = ROOT / "docs" / "codebase" / "GUIDES"

# Rich per-file guides: what the file does, key pieces, how it fits together.
FILE_GUIDES: dict[str, str] = {}

def _g(key: str, body: str) -> None:
    FILE_GUIDES[key] = body.strip()


_g("cmd/node/main.go", """
## Role

Entry point for a **kvstore node**. Parses CLI flags, constructs the in-memory store, HLC clock, causal buffer (if needed), replication handler, and gRPC server. This is what runs when you execute `bin/node` or start a Docker container.

## Startup sequence

1. Parse flags: `--mode`, `--port`, `--peers`, optional delay/pprof flags
2. Create `store.Store`, `hlc.Clock`, and `buffer.Buffer` (causal mode only)
3. Dial peer addresses and build `ReplicationClient` stubs
4. Call `replication.NewHandler(mode, …)` — selects eventual, causal, or strong handler
5. Wrap everything in `server.Node` and register gRPC services (`KVStore` + `Replication`)
6. Optionally start pprof HTTP server on `--pprof` address
7. Listen on `--port` and block until SIGINT/SIGTERM

## CLI flags

| Flag | Purpose |
|------|---------|
| `--mode` | `eventual`, `causal`, or `strong` — fixed for lifetime of process |
| `--port` | gRPC listen port (50051, 50052, …) |
| `--peers` | Comma-separated peer host:ports for replication |
| `--peer-delay` | Artificial sleep before each outbound `Replicate` RPC (network simulation) |
| `--replicate-delay-prefix` / `--replicate-delay` | Extra delay for specific key prefixes (causal-chain experiments) |
| `--pprof` | Enable Go CPU profiling endpoint |

## Dependencies

Wires together packages documented in `internal/server`, `internal/replication`, `internal/store`, `internal/hlc`, `internal/buffer`.
""")

_g("internal/server/node.go", """
## Role

Implements both gRPC services a node exposes: **client-facing KVStore** (Put/Get/Delete) and **peer-facing Replication** (Replicate). This is where consistency mode behavior diverges on the request path.

## ReadTracker (causal only)

Tracks keys the client has read so the next Put can attach **dependencies**. When a client Get succeeds, the key and its timestamp are recorded. On the next Put, `SnapshotAndClear()` copies deps into the write value, then clears the tracker.

## Put / Delete ordering by mode

- **Eventual & causal:** write to local store first, then call `Handler.OnWrite` to replicate
- **Strong:** replicate and wait for quorum **first**, then write locally — client only succeeds after quorum ack

## Get

Reads from local store. In causal mode, records read dependency for subsequent Put.

## Replicate (incoming from peers)

1. Merge remote HLC timestamp via `Clock.Receive`
2. Build `store.Value` including dependency list from protobuf
3. **Causal:** pass to `Buffer.Receive` — may hold write until deps visible
4. **Eventual/strong:** apply directly with last-write-wins (`Store.Apply`)

See also: [server-node.md](../server-node.md) for defense-oriented walkthrough.
""")

_g("internal/replication/replication.go", """
## Role

Defines how writes leave the origin node toward peers. One **Handler** implementation is chosen at startup based on `--mode`. There is no runtime mode switching.

## Handler implementations

| Handler | Behavior | Client Put latency |
|---------|----------|-------------------|
| `EventualHandler` | Fire-and-forget async `Replicate` to all peers, no deps | Local write only |
| `CausalHandler` | Async `Replicate` **with** dependency metadata from read tracker | Local write only |
| `StrongHandler` | Sync parallel `Replicate`, blocks until quorum acks | Includes quorum RTT |

## Options (experiments)

- `PeerDelay` — simulated network latency on every outbound Replicate (all handlers)
- `DelayPrefix` + `Delay` — extra delay for keys matching a prefix (causal-chain test)

## Quorum (strong)

For 3 nodes, quorum = 2. Origin counts as 1; needs 1 remote ack by default. `NewHandler` sets `Quorum = len(peers)+1 / 2 + 1`.

See also: [replication.md](../replication.md).
""")

_g("internal/buffer/buffer.go", """
## Role

**Causal delivery buffer** on replica nodes. When a replicated write arrives with dependencies (e.g. “I depend on key A at timestamp T”), the buffer either applies it immediately or **holds** it until all dependency keys exist in the local store at ≥ the required timestamps.

## Receive flow

1. Check `depsSatisfied` — for each dependency, `store.GetVersion(key)` must be ≥ `MinTS`
2. If satisfied: apply write, then `drainLocked()` to release any held writes that became ready
3. If not: append to `held` slice

## Why it exists

In causal mode, write B may arrive at a replica before write A (async replication). Without buffering, B could become visible before A — a causal violation. The buffer prevents exposing B until A is applied.

## drainLocked

Iterates held writes; any whose deps are now satisfied get applied. Repeats until no progress — handles chains of dependent writes.
""")

_g("internal/hlc/hlc.go", """
## Role

**Hybrid Logical Clock (HLC)** — assigns monotonically increasing timestamps combining wall time and a logical counter. Used to order writes and resolve conflicts (last-write-wins in the store).

## Timestamp

Pair of `(WallTime nanos, Logical int32)`. Compared lexicographically: wall time first, then logical.

## Send (local event)

Called on every local Put/Delete. Advances clock: if wall time caught up, increment logical; if wall jumped forward, reset logical to 0.

## Receive (remote event)

Called when a replicated timestamp arrives. Merges: `l' = max(local, remote, wall_now)`, then adjusts logical per HLC rules so the clock stays ahead of all seen events.

## Used by

- `server.Node` on every client write and incoming Replicate
- `store` for LWW conflict resolution
- Dependency checks in causal buffer (`AfterOrEqual`)

Full algorithm spec: [hlc_spec.md](../../hlc_spec.md).
""")

_g("internal/store/store.go", """
## Role

Thread-safe **in-memory key-value map**. Each key maps to a `Value`: bytes, HLC timestamp, optional dependency list, optional tombstone.

## Write paths

| Method | When | Conflict rule |
|--------|------|---------------|
| `Put` | Local client write | Unconditional overwrite |
| `Apply` | Replicated write | Last-write-wins: accept only if new TS > existing |
| `Delete` / `ApplyDelete` | Tombstone | Same LWW on timestamp |

## Get vs GetVersion

- `Get` — returns value only if key exists and not deleted (client reads)
- `GetVersion` — returns timestamp even for tombstones; used by buffer to check dependencies

## Dependencies

`Dependency{Key, MinTS}` travels with causal writes. Not used for conflict resolution in eventual/strong modes.
""")

_g("internal/checker/checker.go", """
## Role

Library to verify **all nodes return the same value** for a set of keys. Used after benchmarks to confirm replicas converged.

## CheckKeys

For each key, Get from every node. Compare found/value against first node. Builds a report listing any mismatches.

## WaitForConvergence

Polls `CheckKeys` every 100ms until all keys match or timeout. Used by `cmd/checker` and benchmark scripts with `--settle`.
""")

_g("internal/experiments/experiments.go", """
## Role

Measurement helpers for **correctness experiments** (not throughput benchmarks).

## MeasureStaleness

1. Put a fresh key on origin node
2. Poll replica until the value appears (or 5s timeout)
3. Record time-to-visible in milliseconds

Answers: “How stale are reads on a replica after a write?”

## MeasureCausalChains

Tests read-then-write causal chains:

1. Put key A, Get key A (establishes dependency in causal mode)
2. Put key B (depends on A in causal mode)
3. Poll replica for up to 500ms — violation if B is visible but A is not

Requires origin started with `--replicate-delay-prefix=chain-a-` so eventual mode can exhibit B-before-A races. Causal mode should show zero violations (buffer holds B).

## Client wrapper

`Dial` / `Client` — thin gRPC wrapper for experiment CLIs.
""")

_g("bench/workload.go", """
## Role

Loads **YCSB-style workload** definitions from YAML files in `bench/workloads/`.

## Workload struct

Defines: record count, operation count, read/update/insert proportions, key prefix, field length, key distribution (`uniform` or `zipfian`), zipfian θ (default 0.99).

## Validation

Ensures proportions sum to 1.0, counts are positive, distribution is supported.

## KeyFor

Generates keys like `user0`, `user1`, … from index and prefix.
""")

_g("bench/ycsb_driver.go", """
## Role

**YCSB benchmark driver** — runs load phase + mixed operation phase against a gRPC node, records per-op latency, writes CSV summary.

## Phases

1. **Load** — insert `record_count` keys with fixed-size values
2. **Run** — execute `operation_count` ops sampled from workload proportions

## Key selection

- `uniform` — random key index
- `zipfian` — YCSB ScrambledZipfian (Zipfian sample + FNV hash permute) for hot-key skew

## Result / CSV

One row per run: mode, workload, seed, peer_delay_ms, throughput, p50/p95/p99 latency. Schema in [benchmark_schema.md](../../benchmark_schema.md).
""")

_g("cmd/bench/main.go", """
## Role

CLI for running a single YCSB benchmark against one node.

## Flow

1. Load workload YAML
2. Dial `--target` gRPC address
3. Optional load phase (skip with `--skip-load`)
4. Run mixed operations, append one CSV row to `--output`

## Key flags

`--workload`, `--mode` (label only), `--seed`, `--peer-delay-ms` (metadata column), `--output`.
""")

_g("cmd/checker/main.go", """
## Role

CLI wrapper around `internal/checker`. Connects to all `--nodes`, builds key list from `--key-prefix` + `--key-count`, waits for convergence up to `--settle`, prints report, exits non-zero if inconsistent.
""")

_g("cmd/experiments/main.go", """
## Role

CLI for **staleness** and **causal-chain** experiments. Writes one CSV row per trial to `--output`.

## Tests

- `staleness` — time until replica sees each write
- `causal` — B-before-A violation detection
- `all` — both

Output columns: `mode, test, trial, staleness_ms, violation`.
""")

_g("cmd/dashboard/main.go", """
## Role

HTTP server on port 8080 (default) with embedded web UI.

## API routes

| Route | Purpose |
|-------|---------|
| `/api/health` | Ping each node gRPC port |
| `/api/kv` | Proxy Put/Get/Delete to a selected node |
| `/api/benchmarks` | Read `bench/results/paper/summary_*.csv` |
| `/api/experiments` | Read experiments CSV |

Serves static files from embedded `web/` folder.
""")

_g("proto/kv/kv.proto", """
## Role

**Client-facing gRPC API** — what benchmark clients and the dashboard use.

## Service: KVStore

| RPC | Request | Response |
|-----|---------|----------|
| Put | key, value | assigned HLC timestamp |
| Get | key | value, timestamp, found flag |
| Delete | key | tombstone timestamp |

## HLCTimestamp

Wall time (nanos since epoch) + logical counter — mirrors `internal/hlc.Timestamp`.
""")

_g("proto/replication/replication.proto", """
## Role

**Inter-node replication API** — origin calls peers after local writes.

## Replicate request

Carries key, value bytes, HLC timestamp, and optional **Dependency** list (causal mode). Empty value with timestamp = delete tombstone.

## Dependency

`key` + `min_ts` — replica must have that key at ≥ timestamp before applying the write (enforced by buffer in causal mode).
""")

_g("docker-compose.yml", """
## Role

Runs a **3-node cluster** in Docker on bridge network `kvnet`.

## Services

- `node1` — ports 50051 (gRPC) and 6060 (pprof)
- `node2` — port 50052
- `node3` — port 50053

## Environment

- `MODE` — consistency mode (default eventual)
- `PEER_DELAY` — passed as `--peer-delay` to each node

Peers use Docker service names (`node2:50052`, etc.).
""")

_g("Dockerfile", """
## Role

Multi-stage build: compile `cmd/node` with Go, copy static binary into Alpine image. Entrypoint is `node` with pass-through CLI args.
""")

_g("go.mod", """
## Role

Go module definition: `github.com/adhikareeprayush/kv-store`.

## Direct dependencies

- `google.golang.org/grpc` — gRPC server/client
- `google.golang.org/protobuf` — protobuf runtime
- `gopkg.in/yaml.v3` — workload YAML parsing
""")

_g(".gitignore", """
## Role

Ignores build artifacts (`bin/`, stray `node` binary), generated benchmark output (`bench/results/*`), CPU profiles (`*.prof`), editor junk.
""")

# Workloads
for name, mix, dist in [
    ("workload_a", "50% read / 50% update", "ScrambledZipfian θ=0.99"),
    ("workload_b", "95% read / 5% update", "ScrambledZipfian"),
    ("workload_c", "100% read", "ScrambledZipfian"),
    ("workload_write_heavy", "10% read / 90% update", "ScrambledZipfian"),
    ("workload_uniform_a", "50% read / 50% update", "Uniform"),
    ("smoke", "50% / 50%, 20 records, 100 ops", "Uniform — e2e only"),
]:
    _g(f"bench/workloads/{name}.yaml", f"""
## Role

YCSB workload definition consumed by `cmd/bench`.

## Mix

{mix}

## Key distribution

{dist}

## Typical use

Paper experiments and `{name.replace('workload_', '')}` comparisons in evaluation section.
""")

# Scripts
_g("scripts/run_paper_experiments.sh", """
## Role

**Main evaluation pipeline** for the midterm/paper: build, unit test, run all three consistency modes with full benchmark matrix + staleness + causal-chain experiments, write `bench/results/paper/REPORT.md`.

## Per mode

1. Start 3-node local cluster with causal-chain delay flags on origin
2. Run 5 workloads × 5 seeds → append CSV rows
3. Run checker for convergence
4. Run staleness + causal-chain experiments
5. Append throughput/latency summaries to report
""")

_g("scripts/run_network_delay_bench.sh", """
## Role

Benchmark throughput at **0ms, 5ms, 20ms** simulated peer delay. Tests hypothesis that strong mode degrades faster than causal when network RTT increases.
""")

_g("scripts/profile_causal.sh", """
## Role

Start causal cluster with pprof on node1, run workload A benchmark, capture 15s CPU profile to `causal_cpu.prof`, write top functions report.
""")

_g("scripts/run_experiments.sh", """
## Role

Run benchmark matrix for one `MODE`: 5 workloads × 5 seeds, append to `summary_${MODE}.csv`, then convergence check.
""")

_g("scripts/run_bench.sh", """
## Role

Quick single benchmark: one workload, one seed, convergence check. For ad-hoc runs.
""")

_g("scripts/e2e_test.sh", """
## Role

End-to-end smoke test: starts 3 nodes, runs smoke workload in all three modes, verifies basic Put/Get and convergence.
""")

_g("scripts/start_dashboard.sh", """
## Role

Build `bin/dashboard` and start web UI on port 8080.
""")

_g("scripts/plot.gnuplot", """
## Role

Gnuplot script to bar-chart throughput from `bench/results/summary.csv`.
""")

_g("scripts/test_client.go", """
## Role

Standalone smoke test: Put, Get, Delete on a single key against localhost:50051. Used for manual verification.
""")

_g("scripts/wait_grpc.go", """
## Role

Blocks until a TCP/gRPC port accepts connections. Used by shell scripts to wait for nodes to start.
""")

_g("scripts/generate_codebase_docs.py", """
## Role

Regenerates descriptive markdown guides in `docs/codebase/GUIDES/` from source files and embedded content catalog.
""")

_g("cmd/dashboard/web/app.js", """
## Role

Dashboard frontend logic: fetch node health, render Chart.js benchmark charts, aggregate experiment CSV, proxy KV operations via `/api/kv`.
""")

_g("cmd/dashboard/web/index.html", """
## Role

HTML shell for the dashboard: node status pills, benchmark charts, experiment table, live KV browser form.
""")

_g("cmd/dashboard/web/style.css", """
## Role

Dark-theme CSS for dashboard cards, charts, node pills, and layout.
""")

FOLDER_README: dict[str, str] = {
    "bench": "YCSB benchmark driver — loads workloads, runs mixed ops, writes CSV results.",
    "bench/workloads": "YAML files defining operation mix and key distribution for benchmarks.",
    "cmd": "Executables built with `go build -o bin/<name> ./cmd/<name>`. Each subfolder is one binary.",
    "internal": "Core library code — HLC, store, buffer, replication, gRPC server, checker, experiments.",
    "proto": "Protobuf schemas; `*.pb.go` files are generated and not documented here.",
    "scripts": "Shell and helper Go programs for build, test, benchmarks, and doc generation.",
    "": "Root config: module, Docker, gitignore.",
}

PROTECTED = {"PROJECT.md", "server-node.md", "replication.md",
             "bench/README.md", "bench/workloads/README.md", "cmd/README.md",
             "internal/README.md", "proto/README.md", "scripts/README.md", "root/README.md"}


def rel(path: Path) -> str:
    return str(path.relative_to(ROOT)).replace("\\", "/")


def parse_go_symbols(lines: list[str]) -> tuple[list[str], list[tuple[str, str]]]:
    """Return (type_names, [(func_name, doc_comment)])."""
    types: list[str] = []
    funcs: list[tuple[str, str]] = []
    pending_doc: list[str] = []
    for line in lines:
        stripped = line.strip()
        if stripped.startswith("//"):
            pending_doc.append(stripped[2:].strip())
            continue
        if stripped.startswith("type ") and " struct" in stripped:
            m = re.match(r"type (\w+)", stripped)
            if m:
                types.append(m.group(1))
            pending_doc = []
        elif stripped.startswith("func "):
            m = re.match(r"func (?:\([^)]+\) )?(\w+)\(", stripped)
            if m:
                doc = " ".join(pending_doc) if pending_doc else ""
                funcs.append((m.group(1), doc))
            pending_doc = []
        elif stripped and not stripped.startswith(")"):
            pending_doc = []
    return types, funcs


def parse_proto(lines: list[str]) -> tuple[list[str], list[str]]:
    services, messages = [], []
    for line in lines:
        m = re.match(r"service (\w+)", line.strip())
        if m:
            services.append(m.group(1))
        m = re.match(r"message (\w+)", line.strip())
        if m:
            messages.append(m.group(1))
    return services, messages


def fallback_body(key: str, lines: list[str], suffix: str) -> str:
    if suffix == ".go":
        if key.endswith("_test.go"):
            return "## Role\n\nGo **unit or integration tests** for the corresponding package. Run with `go test ./...`.\n"
        types, funcs = parse_go_symbols(lines)
        parts = ["## Overview\n", f"Go source file in package `{lines[0].replace('package ', '').strip() if lines else '?'}`.", ""]
        if types:
            parts += ["## Types", ""] + [f"- `{t}`" for t in types] + [""]
        if funcs:
            parts += ["## Functions", ""]
            for name, doc in funcs:
                if doc:
                    parts.append(f"- **`{name}`** — {doc}")
                else:
                    parts.append(f"- **`{name}`**")
            parts.append("")
        return "\n".join(parts)
    if suffix in (".yaml", ".yml"):
        parts = ["## Configuration\n", "```yaml", *lines[:20], "```", ""]
        if len(lines) > 20:
            parts.append("*(truncated)*\n")
        return "\n".join(parts)
    if suffix == ".proto":
        svcs, msgs = parse_proto(lines)
        parts = ["## Schema\n"]
        if svcs:
            parts += ["### Services"] + [f"- `{s}`" for s in svcs] + [""]
        if msgs:
            parts += ["### Messages"] + [f"- `{m}`" for m in msgs] + [""]
        return "\n".join(parts)
    if suffix == ".sh":
        comments = [l.strip("# ").strip() for l in lines if l.strip().startswith("#")][:8]
        parts = ["## Purpose\n", *comments, ""]
        return "\n".join(parts)
    return "## Overview\n\nSee source file for details.\n"


def write_file_doc(src: Path) -> None:
    key = rel(src)
    out = OUT / f"{key}.md"
    out.parent.mkdir(parents=True, exist_ok=True)

    try:
        lines = src.read_text(encoding="utf-8", errors="replace").splitlines()
    except OSError:
        lines = []

    title = f"# `{key}`"
    body = FILE_GUIDES.get(key)
    if not body:
        body = fallback_body(key, lines, src.suffix)

    content = f"{title}\n\n{body.strip()}\n\n---\n*Generated by `scripts/generate_codebase_docs.py`*\n"
    out.write_text(content, encoding="utf-8")


def collect_files() -> list[Path]:
    skip_dirs = {".git", "bin", "docs"}
    exts = {".go", ".proto", ".yaml", ".yml", ".sh", ".mmd", ".js", ".css", ".html", ".gnuplot", ".py"}
    names = {"Dockerfile", ".gitignore", "go.mod"}
    files: list[Path] = []
    for dirpath, dirnames, filenames in os.walk(ROOT):
        dirnames[:] = [d for d in dirnames if d not in skip_dirs and not d.startswith(".")]
        for fn in filenames:
            p = Path(dirpath) / fn
            r = rel(p)
            if r.startswith("docs/") or r == "README.md":
                continue
            if r.startswith("bench/results/") and fn != ".gitkeep":
                continue
            if fn.endswith(".pb.go") or fn == "go.sum":
                continue
            if fn.endswith("_test.go") or p.suffix in exts or fn in names:
                files.append(p)
    return sorted(files, key=lambda p: rel(p))


def write_folder_readme(folder: str, children: list[str]) -> None:
    if folder in FOLDER_README:
        desc = FOLDER_README[folder]
    else:
        desc = f"Contains `{Path(folder).name}/` package or component files."
    out = (OUT / folder / "README.md") if folder else (OUT / "root" / "README.md")
    out.parent.mkdir(parents=True, exist_ok=True)
    depth = len(Path(folder).parts) if folder else 0
    prefix = "../" * depth if folder else "../"

    lines = [f"# `{folder or '.'}`", "", desc, "", "## Files", ""]
    for c in sorted(children):
        name = Path(c).name
        link_depth = len(Path(c).parent.parts)
        link_prefix = "../" * (link_depth - depth) if folder else "../" * link_depth
        if not folder:
            link_prefix = "../" * link_depth
        lines.append(f"- **{name}** — [{c}.md]({link_prefix}{c}.md)")
    lines.append("")
    out.write_text("\n".join(lines), encoding="utf-8")


def write_index(files: list[Path]) -> None:
    body = [
        "# Codebase documentation index",
        "",
        "Descriptive guides for every source file (what it does, not line-by-line dumps).",
        "",
        "**Start:** [PROJECT.md](PROJECT.md) · **Deep dives:** [server-node.md](server-node.md) · [replication.md](replication.md)",
        "",
        "Regenerate: `python3 scripts/generate_codebase_docs.py`",
        "",
        "## All files",
        "",
    ]
    seen: set[str] = set()
    for src in files:
        k = rel(src)
        if k not in seen:
            body.append(f"- [{k}]({k}.md)")
            seen.add(k)
    for yf in sorted((ROOT / "bench" / "workloads").glob("*.yaml")):
        k = rel(yf)
        if k not in seen:
            body.append(f"- [{k}]({k}.md)")
    body += [
        "",
        "## Folders",
        "",
        "- [bench/](bench/README.md) · [cmd/](cmd/README.md) · [internal/](internal/README.md)",
        "- [proto/](proto/README.md) · [scripts/](scripts/README.md) · [root/](root/README.md)",
        "",
        "Design specs: [hlc_spec.md](../../hlc_spec.md) · [experiment_plan.md](../../experiment_plan.md)",
        "",
    ]
    (OUT / "INDEX.md").write_text("\n".join(body), encoding="utf-8")


def is_protected(path: Path) -> bool:
    try:
        return str(path.relative_to(OUT)) in PROTECTED
    except ValueError:
        return False


def main() -> None:
    OUT.mkdir(parents=True, exist_ok=True)
    files = collect_files()
    wl = ROOT / "bench" / "workloads"

    for src in files:
        write_file_doc(src)
    for yf in sorted(wl.glob("*.yaml")):
        write_file_doc(yf)

    folders: dict[str, list[str]] = {}
    all_keys = [rel(p) for p in files] + [rel(yf) for yf in wl.glob("*.yaml")]
    for key in all_keys:
        folder = str(Path(key).parent)
        if folder == ".":
            folder = ""
        folders.setdefault(folder, []).append(key)

    for folder, items in folders.items():
        readme = (OUT / folder / "README.md") if folder else (OUT / "root" / "README.md")
        if not is_protected(readme):
            write_folder_readme(folder, items)

    if not is_protected(OUT / "INDEX.md"):
        write_index(files)
    print(f"Generated descriptive docs in {OUT} ({len(files)} files)")


if __name__ == "__main__":
    main()
