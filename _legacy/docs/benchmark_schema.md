# Benchmark CSV schema
#
# Summary rows are appended to bench/results/summary.csv by cmd/bench.
# One row per benchmark run (each seed is a separate row).

# Columns
# mode             - consistency mode label (eventual | causal | strong)
# workload         - workload name from YAML (e.g. workload_a)
# seed             - RNG seed for this run
# peer_delay_ms    - simulated network delay configured on servers (0 if none)
# operations       - total operations executed
# reads            - read/get operations
# writes           - put operations
# errors           - failed RPCs
# duration_ms      - benchmark wall time in milliseconds
# throughput_ops   - operations per second
# latency_p50_ns   - 50th percentile latency in nanoseconds
# latency_p95_ns   - 95th percentile latency in nanoseconds
# latency_p99_ns   - 99th percentile latency in nanoseconds
# latency_avg_ns   - mean latency in nanoseconds

# Example row
# eventual,workload_a,42,0,10000,5000,5000,0,1234.567,8097.12,1500000,4500000,9000000,2100000

# Experiments CSV (cmd/experiments): one row per trial
# mode, test, trial, staleness_ms, violation

# Network delay sweep: scripts/run_network_delay_bench.sh
# Zipfian keys use YCSB ScrambledZipfianGenerator (θ=0.99); uniform uses uniform random.

# CPU profiling: scripts/profile_causal.sh
# Captures bin/node --pprof output during a causal-mode benchmark run.
