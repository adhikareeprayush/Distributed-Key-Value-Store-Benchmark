# Folder: `cmd`

CLI entrypoints → `bin/<name>`.

| Binary | Doc |
|--------|-----|
| `node` | [node/main.go.md](node/main.go.md) |
| `bench` | [bench/main.go.md](bench/main.go.md) |
| `checker` | [checker/main.go.md](checker/main.go.md) |
| `experiments` | [experiments/main.go.md](experiments/main.go.md) |
| `dashboard` | [dashboard/main.go.md](dashboard/main.go.md) |

Web UI: [dashboard/web/](dashboard/web/)

## `bin/node` flags

| Flag | Meaning |
|------|---------|
| `--mode` | eventual \| causal \| strong |
| `--peer-delay` | Simulated network RTT per Replicate |
| `--pprof` | CPU profiling endpoint |
