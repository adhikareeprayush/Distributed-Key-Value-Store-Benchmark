# Legacy (mid-term) code and documents

Kept for reference and for the final report's audit section; the Go toolchain ignores this
directory (its name starts with `_`). Everything here is **superseded** — see
`docs/RESEARCH_PLAN.md` §2 for why.

| Item | Superseded by |
|---|---|
| `cmd/experiments`, `internal/experiments` (staleness / causal-chain trials) | `internal/verify` (history checkers) and `internal/cluster` tests |
| `internal/checker` (convergence via client `Get`) | `cmd/checker` (compares replica state via admin `/state`) and the runner's convergence timing |
| `scripts/run_*.sh`, `profile_causal.sh`, `plot.gnuplot`, `wait_grpc.go`, `test_client.go` | `cmd/runner` + `experiments/*.yaml` + `analysis/` |
| `scripts/generate_codebase_docs.py`, `docs/codebase/` (describes the mid-term code) | `README.md`, `docs/DESIGN.md` |
| `docs/experiment_plan.md`, `benchmark_schema.md`, `handler_selection.md`, `buffer_spec.md`, `hlc_spec.md` | `docs/RESEARCH_PLAN.md`, `docs/DESIGN.md` |
| `README-midterm.md` | the mid-term README (its Go-basics tutorial sections are still useful) — superseded by `README.md` |
| `midterm-results/` | raw CSVs behind mid-term Tables 5.2–5.5 (pre-fix numbers; see audit) |
