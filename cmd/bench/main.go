// Command bench drives a YCSB-style workload against an already running
// cluster (e.g. started with docker compose) and prints a JSON result. For
// controlled experiments use cmd/runner, which also manages the cluster.
//
//	bench -mode=causal -nodes=localhost:50051,localhost:50052,localhost:50053 \
//	      -workload=bench/workloads/workload_a.yaml -threads=16 -duration=20s
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/adhikareeprayush/kv-store/bench"
	"github.com/adhikareeprayush/kv-store/internal/client"
	"github.com/adhikareeprayush/kv-store/internal/history"
	"github.com/adhikareeprayush/kv-store/internal/verify"
)

func main() {
	mode := flag.String("mode", "eventual", "Cluster mode: eventual | causal | strong (must match the replicas)")
	nodes := flag.String("nodes", "localhost:50051,localhost:50052,localhost:50053", "Replica addresses in id order")
	workloadPath := flag.String("workload", "bench/workloads/workload_a.yaml", "Workload YAML")
	threads := flag.Int("threads", 16, "Client sessions")
	affinity := flag.String("affinity", "sticky", "sticky | random")
	warmup := flag.Duration("warmup", 2*time.Second, "Warm-up excluded from statistics")
	duration := flag.Duration("duration", 10*time.Second, "Measured duration")
	seed := flag.Int64("seed", 1, "Random seed")
	skipLoad := flag.Bool("skip-load", false, "Skip the load phase")
	doVerify := flag.Bool("verify", false, "Record the history and run the consistency checkers")
	histOut := flag.String("history", "", "Save the history to this file (.jsonl.gz)")
	out := flag.String("out", "", "Write the JSON result here instead of stdout")
	flag.Parse()

	w, err := bench.LoadWorkload(*workloadPath)
	if err != nil {
		log.Fatalf("workload: %v", err)
	}
	cl, err := client.Dial(*mode, strings.Split(*nodes, ","))
	if err != nil {
		log.Fatal(err)
	}
	defer cl.Close()
	if err := cl.WaitReady(10 * time.Second); err != nil {
		log.Fatal(err)
	}

	cfg := bench.RunConfig{Threads: *threads, Affinity: client.Affinity(*affinity), Warmup: *warmup,
		Duration: *duration, Seed: *seed, History: *doVerify || *histOut != ""}
	ctx := context.Background()
	t0 := time.Now()
	var loadOps []history.Op
	if !*skipLoad {
		log.Printf("loading %d records...", w.RecordCount)
		if loadOps, err = bench.Load(ctx, cl, w, cfg, t0); err != nil {
			log.Fatal(err)
		}
		time.Sleep(time.Second) // let replication settle
	}
	log.Printf("running %s for %s with %d sessions (%s)...", w.Name, *duration, *threads, *affinity)
	res, err := bench.Run(ctx, cl, w, cfg, t0)
	if err != nil {
		log.Fatal(err)
	}

	type output struct {
		Result bench.Result   `json:"result"`
		Verify *verify.Report `json:"verify,omitempty"`
	}
	o := output{Result: res}
	ops := append(loadOps, res.History...)
	if *doVerify {
		rep := verify.Check(ops, verify.Options{Linearizability: *mode == "strong", Truncated: *skipLoad})
		o.Verify = &rep
	}
	if *histOut != "" {
		if err := history.Save(*histOut, ops); err != nil {
			log.Fatal(err)
		}
	}
	o.Result.Hist = nil // keep stdout readable; histograms are in runner results
	enc := json.NewEncoder(os.Stdout)
	if *out != "" {
		fh, err := os.Create(*out)
		if err != nil {
			log.Fatal(err)
		}
		defer fh.Close()
		enc = json.NewEncoder(fh)
	}
	enc.SetIndent("", "  ")
	if err := enc.Encode(o); err != nil {
		log.Fatal(err)
	}
	fmt.Fprintf(os.Stderr, "throughput %.0f ops/s, p50 %s, p99 %s, errors %d\n", res.Throughput,
		time.Duration(res.Latency["all"].P50), time.Duration(res.Latency["all"].P99), res.Errors)
}
