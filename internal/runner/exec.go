package runner

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/adhikareeprayush/kv-store/bench"
	"github.com/adhikareeprayush/kv-store/internal/client"
	"github.com/adhikareeprayush/kv-store/internal/history"
	"github.com/adhikareeprayush/kv-store/internal/metrics"
	"github.com/adhikareeprayush/kv-store/internal/predict"
	"github.com/adhikareeprayush/kv-store/internal/verify"
)

// Options control a campaign. Zero-valued overrides keep the spec's values.
type Options struct {
	SpecPath string
	OutDir   string // default results/<spec name>
	NodeBin  string // default bin/node
	Reps     int    // override repetitions (e.g. 1 for a pilot)
	Duration time.Duration
	Warmup   time.Duration
	Only     string // run only runs whose ID contains this substring
	DryRun   bool
	Log      io.Writer
	// HistoryLimit caps recorded operations per run (0 = unlimited, the
	// default: every operation of every run is checked).
	HistoryLimit int
}

// Result is written to <run dir>/summary.json.
type Result struct {
	ID       string                 `json:"id"`
	Spec     string                 `json:"spec"`
	Rep      int                    `json:"rep"`
	Seed     int64                  `json:"seed"`
	Factors  map[string]string      `json:"factors"`
	Run      RunSpec                `json:"run"`
	Pinned   bool                   `json:"pinned"`
	Started  time.Time              `json:"started"`
	WallSec  float64                `json:"wall_sec"`
	Bench    bench.Result           `json:"bench"`
	Nodes    []metrics.NodeSnapshot `json:"nodes"`
	LoadConv float64                `json:"converge_after_load_ms"` // -1 = timeout
	RunConv  float64                `json:"converge_after_run_ms"`  // -1 = timeout
	Verify   *verify.Report         `json:"verify,omitempty"`
	// Predict is the history-based prediction of deliveries that overtake a
	// causal dependency; TIVPairs is the topology's ceiling (package predict).
	Predict  *predict.Report `json:"predict,omitempty"`
	TIVPairs float64         `json:"tiv_pairs"`
	// Host shows interference from other programs and frequency drift.
	Host  *Host  `json:"host,omitempty"`
	Error string `json:"error,omitempty"`
}

func Campaign(ctx context.Context, opt Options) error {
	if opt.Log == nil {
		opt.Log = os.Stdout
	}
	if opt.NodeBin == "" {
		opt.NodeBin = "bin/node"
	}
	spec, err := LoadSpec(opt.SpecPath)
	if err != nil {
		return err
	}
	if opt.Reps > 0 {
		spec.Repetitions = opt.Reps
	}
	runs, err := spec.Expand()
	if err != nil {
		return err
	}
	if opt.OutDir == "" {
		opt.OutDir = filepath.Join("results", spec.Name)
	}
	if err := os.MkdirAll(filepath.Join(opt.OutDir, "runs"), 0o755); err != nil {
		return err
	}
	if err := writeManifest(opt.OutDir, opt.SpecPath, spec, len(runs)); err != nil {
		return err
	}
	if _, err := os.Stat(opt.NodeBin); err != nil && !opt.DryRun {
		return fmt.Errorf("node binary %s not found (go build -o bin/node ./cmd/node)", opt.NodeBin)
	}

	start := time.Now()
	done := 0
	for _, r := range runs {
		if !strings.Contains(r.ID, opt.Only) {
			continue
		}
		if opt.Duration > 0 {
			r.Spec.Duration = Duration(opt.Duration)
		}
		if opt.Warmup > 0 {
			r.Spec.Warmup = Duration(opt.Warmup)
		}
		dir := filepath.Join(opt.OutDir, "runs", r.ID)
		if _, err := os.Stat(filepath.Join(dir, "summary.json")); err == nil {
			fmt.Fprintf(opt.Log, "[%d/%d] %s exists, skipping\n", r.Index+1, len(runs), r.ID)
			continue
		}
		fmt.Fprintf(opt.Log, "[%d/%d] %s %v\n", r.Index+1, len(runs), r.ID, r.Factor)
		if opt.DryRun {
			continue
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		res := execute(ctx, opt, spec.Name, r, dir)
		if err := writeJSON(filepath.Join(dir, "summary.json"), res); err != nil {
			return err
		}
		done++
		line := fmt.Sprintf("    tput=%.0f ops/s p50=%s p99=%s errs=%d", res.Bench.Throughput,
			time.Duration(res.Bench.Latency["all"].P50), time.Duration(res.Bench.Latency["all"].P99), res.Bench.Errors)
		if v := res.Verify; v != nil {
			line += fmt.Sprintf(" causal-viol=%d session-viol=%d stale=%.3f checked=%d",
				v.Causal.Violations, v.Session.RYWViolations+v.Session.MRViolations, v.Staleness.StaleRate, v.Ops)
			if v.Truncated {
				line += " TRUNCATED"
			}
		}
		if res.Error != "" {
			line += " ERROR: " + res.Error
		}
		elapsed := time.Since(start)
		remaining := len(runs) - r.Index - 1
		fmt.Fprintf(opt.Log, "%s  (eta %s)\n", line, (elapsed / time.Duration(done) * time.Duration(remaining)).Round(time.Second))
		if err := WriteRunsCSV(opt.OutDir); err != nil {
			return err
		}
	}
	return WriteRunsCSV(opt.OutDir)
}

func execute(ctx context.Context, opt Options, specName string, r Run, dir string) Result {
	s := r.Spec
	res := Result{ID: r.ID, Spec: specName, Rep: r.Rep, Seed: r.Seed, Factors: r.Factor, Run: s,
		Started: time.Now(), Pinned: s.Pin && CanPin(s.Nodes), LoadConv: -1, RunConv: -1,
		TIVPairs: predict.TIVPairFraction(s.Nodes, s.LinkDelay)}
	fail := func(err error) Result {
		res.Error = err.Error()
		res.WallSec = time.Since(res.Started).Seconds()
		return res
	}

	w, err := bench.LoadWorkload(s.Workload)
	if err != nil {
		return fail(err)
	}
	if s.Distribution != "" {
		w.RequestDistribution = s.Distribution
	}
	if s.Theta > 0 {
		w.ZipfianConstant = s.Theta
	}
	if s.RecordCount > 0 {
		w.RecordCount = s.RecordCount
	}
	if err := w.Validate(); err != nil {
		return fail(err)
	}

	pc, err := startCluster(ctx, opt.NodeBin, s, r.Seed, dir)
	for attempt := 1; err != nil && attempt < 3 && ctx.Err() == nil; attempt++ {
		time.Sleep(time.Second) // e.g. a port briefly held by the previous run
		pc, err = startCluster(ctx, opt.NodeBin, s, r.Seed, dir)
	}
	if err != nil {
		return fail(err)
	}
	defer pc.stop()

	cl, err := client.Dial(s.Mode, pc.addrs)
	if err != nil {
		return fail(err)
	}
	defer cl.Close()
	if err := cl.WaitReady(15 * time.Second); err != nil {
		return fail(err)
	}

	cfg := bench.RunConfig{
		Threads: s.Threads, SwitchEvery: s.SwitchEvery,
		Warmup: s.Warmup.D(), Duration: s.Duration.D(), OpTimeout: s.OpTimeout.D(),
		Seed: r.Seed, History: s.History, HistoryLimit: opt.HistoryLimit,
	}
	t0 := time.Now()
	loadOps, err := bench.Load(ctx, cl, w, cfg, t0)
	if err != nil {
		return fail(fmt.Errorf("load: %w", err))
	}
	if d := pc.waitConverged(w.KeyPrefix, 60*time.Second); d >= 0 {
		res.LoadConv = float64(d.Microseconds()) / 1000
	} else {
		return fail(fmt.Errorf("replicas did not converge after load"))
	}
	if err := pc.resetMetrics(); err != nil {
		return fail(err)
	}
	probe := startHostProbe(replicaCPUs(s.Nodes, res.Pinned))

	br, err := bench.Run(ctx, cl, w, cfg, t0)
	if err != nil {
		probe.finish(0)
		return fail(err)
	}
	res.Bench = br
	if res.Nodes, err = pc.metrics(); err != nil {
		probe.finish(0)
		return fail(err)
	}
	var nodesSec float64
	for _, n := range res.Nodes {
		nodesSec += n.CPUSec
	}
	res.Host = probe.finish(nodesSec)
	if d := pc.waitConverged(w.KeyPrefix, 30*time.Second); d >= 0 {
		res.RunConv = float64(d.Microseconds()) / 1000
	}
	cl.Close()
	pc.stop()

	if s.History {
		ops := append(loadOps, br.History...)
		rep := verify.Check(ops, verify.Options{Truncated: br.HistoryTruncated})
		res.Verify = &rep
		pr := predict.Replay(ops, s.Nodes, s.LinkDelay, bench.LoaderBase, t0.UnixNano())
		res.Predict = &pr
		if s.SaveHistory && r.Rep == 0 { // first repetition only: histories are large
			if err := history.Save(filepath.Join(dir, "history.jsonl.gz"), ops); err != nil {
				return fail(err)
			}
		}
	}
	res.WallSec = time.Since(res.Started).Seconds()
	return res
}

func writeJSON(path string, v any) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	enc.SetIndent("", " ")
	return enc.Encode(v)
}
