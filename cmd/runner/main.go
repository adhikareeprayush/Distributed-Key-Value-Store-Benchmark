// Command runner executes an experiment campaign described by a spec file.
//
//	go build -o bin/node ./cmd/node && go build -o bin/runner ./cmd/runner
//	bin/runner -spec experiments/e2_triangle.yaml              # full campaign
//	bin/runner -spec experiments/e2_triangle.yaml -reps 1 -duration 5s -warmup 1s -out results/pilot/e2
//
// Results go to results/<name>/ (resumable: finished runs are skipped).
// When replicas are pinned to cores, the runner re-executes itself pinned to
// the remaining cores so that the load generator never shares a core with a
// replica.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"syscall"

	"github.com/adhikareeprayush/kv-store/internal/runner"
)

const pinnedEnv = "TRICONSIST_CLIENT_PINNED"

func main() {
	specPath := flag.String("spec", "", "Experiment spec (YAML)")
	out := flag.String("out", "", "Output directory (default results/<spec name>)")
	nodeBin := flag.String("node-bin", "bin/node", "Path to the node binary")
	reps := flag.Int("reps", 0, "Override repetitions")
	duration := flag.Duration("duration", 0, "Override measured duration")
	warmup := flag.Duration("warmup", 0, "Override warm-up")
	only := flag.String("only", "", "Run only runs whose id contains this string")
	dry := flag.Bool("dry-run", false, "List runs without executing them")
	csvOnly := flag.Bool("csv", false, "Only rebuild runs.csv in -out")
	noPin := flag.Bool("no-client-pin", false, "Do not pin the load generator")
	histLimit := flag.Int("history-limit", 0, "Max recorded operations per run (0 = unlimited: check every operation)")
	flag.Parse()

	if *csvOnly {
		if *out == "" {
			log.Fatal("-csv needs -out")
		}
		if err := runner.WriteRunsCSV(*out); err != nil {
			log.Fatal(err)
		}
		return
	}
	if *specPath == "" {
		flag.Usage()
		os.Exit(2)
	}

	spec, err := runner.LoadSpec(*specPath)
	if err != nil {
		log.Fatal(err)
	}
	runs, err := spec.Expand()
	if err != nil {
		log.Fatal(err)
	}
	maxNodes, pin := 0, false
	for _, r := range runs {
		maxNodes = max(maxNodes, r.Spec.Nodes)
		pin = pin || r.Spec.Pin
	}
	if pin && !*noPin && !*dry && os.Getenv(pinnedEnv) == "" && runner.CanPin(maxNodes) {
		if cpus := runner.ClientCPUs(maxNodes); cpus != "" {
			taskset, _ := exec.LookPath("taskset")
			args := append([]string{"taskset", "-c", cpus}, os.Args...)
			fmt.Printf("pinning load generator to CPUs %s\n", cpus)
			if err := syscall.Exec(taskset, args, append(os.Environ(), pinnedEnv+"=1")); err != nil {
				log.Fatalf("re-exec under taskset: %v", err)
			}
		}
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	err = runner.Campaign(ctx, runner.Options{
		SpecPath: *specPath, OutDir: *out, NodeBin: *nodeBin, Reps: *reps,
		Duration: *duration, Warmup: *warmup, Only: *only, DryRun: *dry, HistoryLimit: *histLimit,
	})
	if err != nil {
		log.Fatal(err)
	}
}
