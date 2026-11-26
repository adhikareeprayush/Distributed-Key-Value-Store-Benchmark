# Codebase documentation index

Descriptive guides for every source file (what it does, not line-by-line dumps).

**Start:** [PROJECT.md](PROJECT.md) · **Deep dives:** [server-node.md](server-node.md) · [replication.md](replication.md)

Regenerate: `python3 scripts/generate_codebase_docs.py`

## All files

- [.gitignore](.gitignore.md)
- [Dockerfile](Dockerfile.md)
- [bench/workload.go](bench/workload.go.md)
- [bench/workload_test.go](bench/workload_test.go.md)
- [bench/workloads/smoke.yaml](bench/workloads/smoke.yaml.md)
- [bench/workloads/workload_a.yaml](bench/workloads/workload_a.yaml.md)
- [bench/workloads/workload_b.yaml](bench/workloads/workload_b.yaml.md)
- [bench/workloads/workload_c.yaml](bench/workloads/workload_c.yaml.md)
- [bench/workloads/workload_uniform_a.yaml](bench/workloads/workload_uniform_a.yaml.md)
- [bench/workloads/workload_write_heavy.yaml](bench/workloads/workload_write_heavy.yaml.md)
- [bench/ycsb_driver.go](bench/ycsb_driver.go.md)
- [cmd/bench/main.go](cmd/bench/main.go.md)
- [cmd/checker/main.go](cmd/checker/main.go.md)
- [cmd/dashboard/main.go](cmd/dashboard/main.go.md)
- [cmd/dashboard/web/app.js](cmd/dashboard/web/app.js.md)
- [cmd/dashboard/web/index.html](cmd/dashboard/web/index.html.md)
- [cmd/dashboard/web/style.css](cmd/dashboard/web/style.css.md)
- [cmd/experiments/main.go](cmd/experiments/main.go.md)
- [cmd/node/main.go](cmd/node/main.go.md)
- [docker-compose.yml](docker-compose.yml.md)
- [go.mod](go.mod.md)
- [internal/buffer/buffer.go](internal/buffer/buffer.go.md)
- [internal/buffer/buffer_test.go](internal/buffer/buffer_test.go.md)
- [internal/checker/checker.go](internal/checker/checker.go.md)
- [internal/checker/checker_test.go](internal/checker/checker_test.go.md)
- [internal/experiments/experiments.go](internal/experiments/experiments.go.md)
- [internal/hlc/hlc.go](internal/hlc/hlc.go.md)
- [internal/hlc/hlc_test.go](internal/hlc/hlc_test.go.md)
- [internal/replication/replication.go](internal/replication/replication.go.md)
- [internal/replication/replication_test.go](internal/replication/replication_test.go.md)
- [internal/server/node.go](internal/server/node.go.md)
- [internal/server/node_test.go](internal/server/node_test.go.md)
- [internal/store/store.go](internal/store/store.go.md)
- [internal/store/store_test.go](internal/store/store_test.go.md)
- [proto/kv/kv.proto](proto/kv/kv.proto.md)
- [proto/replication/replication.proto](proto/replication/replication.proto.md)
- [scripts/e2e_test.sh](scripts/e2e_test.sh.md)
- [scripts/generate_codebase_docs.py](scripts/generate_codebase_docs.py.md)
- [scripts/plot.gnuplot](scripts/plot.gnuplot.md)
- [scripts/profile_causal.sh](scripts/profile_causal.sh.md)
- [scripts/run_bench.sh](scripts/run_bench.sh.md)
- [scripts/run_experiments.sh](scripts/run_experiments.sh.md)
- [scripts/run_network_delay_bench.sh](scripts/run_network_delay_bench.sh.md)
- [scripts/run_paper_experiments.sh](scripts/run_paper_experiments.sh.md)
- [scripts/start_dashboard.sh](scripts/start_dashboard.sh.md)
- [scripts/test_client.go](scripts/test_client.go.md)
- [scripts/wait_grpc.go](scripts/wait_grpc.go.md)

## Folders

- [bench/](bench/README.md) · [cmd/](cmd/README.md) · [internal/](internal/README.md)
- [proto/](proto/README.md) · [scripts/](scripts/README.md) · [root/](root/README.md)

Design specs: [hlc_spec.md](../../hlc_spec.md) · [experiment_plan.md](../../experiment_plan.md)
