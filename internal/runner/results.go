package runner

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/adhikareeprayush/kv-store/internal/metrics"
)

// Manifest records the environment of a campaign for the paper's setup table.
type Manifest struct {
	Spec      string    `json:"spec"`
	SpecFile  string    `json:"spec_file"`
	Runs      int       `json:"runs"`
	Started   time.Time `json:"started"`
	GitCommit string    `json:"git_commit"`
	GitDirty  bool      `json:"git_dirty"`
	GoVersion string    `json:"go_version"`
	Kernel    string    `json:"kernel"`
	CPU       string    `json:"cpu"`
	NumCPU    int       `json:"num_cpu"`
	MemTotal  string    `json:"mem_total"`
	// Governor is the scaling governor of every CPU: one name if all agree,
	// otherwise the distinct names joined by "/" (analysis/report.py marks
	// anything but "performance" as not citable). GovernorCPUs lists which CPUs
	// use which governor.
	Governor     string            `json:"cpu_governor"`
	GovernorCPUs map[string]string `json:"cpu_governors,omitempty"`
	Boost        string            `json:"cpu_boost"` // "0" off, "1" on, "mixed", "" unknown
	Taskset      bool              `json:"taskset_available"`
}

const sysCPU = "/sys/devices/system/cpu"

// cpuSetting reads one cpufreq attribute (e.g. "cpufreq/scaling_governor")
// of every online CPU: value -> CPU numbers.
func cpuSetting(root, attr string) map[string][]int {
	out := map[string][]int{}
	paths, _ := filepath.Glob(filepath.Join(root, "cpu[0-9]*", attr))
	for _, p := range paths {
		n, err := strconv.Atoi(strings.TrimPrefix(filepath.Base(filepath.Dir(filepath.Dir(p))), "cpu"))
		if err != nil {
			continue
		}
		if v := readFirstLine(p); v != "" {
			out[v] = append(out[v], n)
		}
	}
	for _, cpus := range out {
		sort.Ints(cpus)
	}
	return out
}

// governorSummary returns the manifest's Governor and GovernorCPUs.
func governorSummary(root string) (string, map[string]string) {
	byGov := cpuSetting(root, "cpufreq/scaling_governor")
	names := make([]string, 0, len(byGov))
	cpus := make(map[string]string, len(byGov))
	for g, cs := range byGov {
		names = append(names, g)
		parts := make([]string, len(cs))
		for i, c := range cs {
			parts[i] = strconv.Itoa(c)
		}
		cpus[g] = strings.Join(parts, ",")
	}
	sort.Strings(names)
	return strings.Join(names, "/"), cpus
}

// boostState is the global boost switch (acpi-cpufreq, amd-pstate), else the
// per-CPU switches (cpufreq/boost), else intel_pstate's no_turbo inverted.
// It reports "1" if boost is on anywhere, "mixed" if global and per-CPU
// switches disagree.
func boostState(root string) string {
	global := readFirstLine(filepath.Join(root, "cpufreq", "boost"))
	per := cpuSetting(root, "cpufreq/boost")
	switch {
	case len(per["1"]) > 0 && global == "0":
		return "mixed"
	case len(per["1"]) > 0:
		return "1"
	case global != "":
		return global
	case len(per["0"]) > 0:
		return "0"
	}
	switch readFirstLine(filepath.Join(root, "intel_pstate", "no_turbo")) {
	case "1":
		return "0"
	case "0":
		return "1"
	}
	return ""
}

func sh(name string, args ...string) string {
	out, err := exec.Command(name, args...).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func readFirstLine(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(strings.SplitN(string(b), "\n", 2)[0])
}

func procField(path, prefix string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(line, prefix) {
			if _, v, ok := strings.Cut(line, ":"); ok {
				return strings.TrimSpace(v)
			}
		}
	}
	return ""
}

func writeManifest(dir, specPath string, s *Spec, runs int) error {
	m := Manifest{
		Spec: s.Name, SpecFile: specPath, Runs: runs, Started: time.Now(),
		GitCommit: sh("git", "rev-parse", "HEAD"),
		GitDirty:  sh("git", "status", "--porcelain") != "",
		GoVersion: runtime.Version(),
		Kernel:    sh("uname", "-srm"),
		CPU:       procField("/proc/cpuinfo", "model name"),
		NumCPU:    SystemCPUs(),
		MemTotal:  procField("/proc/meminfo", "MemTotal"),
		Boost:     boostState(sysCPU),
	}
	m.Governor, m.GovernorCPUs = governorSummary(sysCPU)
	_, err := exec.LookPath("taskset")
	m.Taskset = err == nil
	if b, err := os.ReadFile(specPath); err == nil {
		_ = os.WriteFile(filepath.Join(dir, "spec.yaml"), b, 0o644)
	}
	return writeJSON(filepath.Join(dir, "manifest.json"), m)
}

// Columns of runs.csv, the flat table consumed by analysis/.
var csvColumns = []string{
	"id", "spec", "rep", "seed", "mode", "nodes", "workload", "distribution", "theta", "threads", "switch_every",
	"topology", "delay_ms", "asym", "jitter_ms", "pinned", "duration_s", "error",
	"throughput", "ops", "errors", "error_rate",
	"lat_p50_us", "lat_p95_us", "lat_p99_us", "lat_mean_us",
	"read_p50_us", "read_p99_us", "read_mean_us", "update_p50_us", "update_p99_us", "update_mean_us",
	"rmw_p50_us", "rmw_p99_us",
	"cpu_sec", "cpu_us_per_op", "peer_msgs_per_op", "peer_bytes_per_op", "dep_entries_per_update",
	"updates_sent", "retransmits",
	"visibility_p50_us", "visibility_p99_us", "visibility_mean_us",
	"buffer_wait_p99_us", "buffer_wait_mean_us", "buffered_fraction", "buffer_depth_mean", "buffer_depth_max",
	"switches", "session_wait_count", "session_wait_mean_us", "session_wait_p99_us", "session_wait_total_ms",
	"tiv_pairs", "predicted_possible", "predicted_overtaking", "predicted_held",
	"predicted_session_waits", "predicted_session_wait_total_ms",
	"converge_load_ms", "converge_run_ms", "started", "other_cpu_cores", "cpu_accounting", "cpu_mhz_mean",
	"cpu_temp_max_c", "governors", "max_mhz",
	"verified_ops", "history_truncated", "causal_violations", "causal_violation_rate", "causal_stale",
	"write_co_read", "write_co_init_read", "thin_air", "cyclic_ops",
	"ryw_violations", "ryw_rate", "mr_violations", "mr_rate",
	"stale_rate", "stale_reads", "k_stale_mean", "t_stale_p50_ms", "t_stale_p99_ms",
}

func us(ns int64) string    { return strconv.FormatFloat(float64(ns)/1e3, 'f', 2, 64) }
func usf(ns float64) string { return strconv.FormatFloat(ns/1e3, 'f', 2, 64) }
func f(v float64) string    { return strconv.FormatFloat(v, 'g', 8, 64) }

func row(r Result) []string {
	b := r.Bench
	s := r.Run
	m := map[string]string{
		"id": r.ID, "spec": r.Spec, "rep": fmt.Sprint(r.Rep), "seed": fmt.Sprint(r.Seed),
		"mode": s.Mode, "nodes": fmt.Sprint(s.Nodes), "workload": strings.TrimSuffix(filepath.Base(s.Workload), ".yaml"),
		"distribution": s.Distribution, "theta": f(s.Theta), "threads": fmt.Sprint(s.Threads), "switch_every": fmt.Sprint(s.SwitchEvery),
		"topology": s.Topology, "delay_ms": f(float64(s.Delay.D().Microseconds()) / 1000), "asym": f(s.Asym),
		"jitter_ms": f(float64(s.Jitter.D().Microseconds()) / 1000), "switches": fmt.Sprint(b.Switches),
		"pinned": fmt.Sprint(r.Pinned), "duration_s": f(b.MeasuredSec), "error": r.Error,
		"throughput": f(b.Throughput), "ops": fmt.Sprint(b.Ops), "errors": fmt.Sprint(b.Errors),
		"converge_load_ms": f(r.LoadConv), "converge_run_ms": f(r.RunConv),
		"tiv_pairs": f(r.TIVPairs), "started": r.Started.Format(time.RFC3339),
	}
	if r.Predict != nil {
		m["predicted_overtaking"], m["predicted_held"] = f(r.Predict.Fraction), f(r.Predict.HeldFrac)
		m["predicted_possible"] = f(r.Predict.PossibleFrac)
		m["predicted_session_waits"] = fmt.Sprint(r.Predict.SessionWaits)
		m["predicted_session_wait_total_ms"] = f(float64(r.Predict.SessionWaitNs) / 1e6)
	}
	if h := r.Host; h != nil {
		m["other_cpu_cores"], m["cpu_accounting"] = f(h.OtherCores), h.Accounting
		if h.MHzSamples > 0 {
			m["cpu_mhz_mean"] = f(h.MHzMean)
		}
		if h.TempMaxC > 0 {
			m["cpu_temp_max_c"] = f(h.TempMaxC)
		}
		m["governors"] = h.Governors
		if h.MaxMHz > 0 {
			m["max_mhz"] = f(h.MaxMHz)
		}
	}
	if b.Ops+b.Errors > 0 {
		m["error_rate"] = f(float64(b.Errors) / float64(b.Ops+b.Errors))
	}
	if l, ok := b.Latency["all"]; ok {
		m["lat_p50_us"], m["lat_p95_us"], m["lat_p99_us"], m["lat_mean_us"] = us(l.P50), us(l.P95), us(l.P99), usf(l.Mean)
	}
	if l, ok := b.Latency["read"]; ok {
		m["read_p50_us"], m["read_p99_us"], m["read_mean_us"] = us(l.P50), us(l.P99), usf(l.Mean)
	}
	if l, ok := b.Latency["update"]; ok {
		m["update_p50_us"], m["update_p99_us"], m["update_mean_us"] = us(l.P50), us(l.P99), usf(l.Mean)
	}
	if l, ok := b.Latency["rmw"]; ok {
		m["rmw_p50_us"], m["rmw_p99_us"] = us(l.P50), us(l.P99)
	}

	if len(r.Nodes) > 0 {
		var cpu float64
		c := map[string]uint64{}
		var vis, bw, sw, depth metrics.Snapshot
		var depthMax int64
		for _, n := range r.Nodes {
			cpu += n.CPUSec
			for k, v := range n.Counters {
				c[k] += v
			}
			vis = metrics.Merge(vis, n.Histograms["visibility_ns"])
			bw = metrics.Merge(bw, n.Histograms["buffer_wait_ns"])
			sw = metrics.Merge(sw, n.Histograms["session_wait_ns"])
			depth = metrics.Merge(depth, n.Histograms["buffer_depth"])
			depthMax = max(depthMax, n.BufferMax)
		}
		clientOps := float64(c["client_puts"] + c["client_gets"] + c["client_deletes"])
		m["cpu_sec"] = f(cpu)
		if clientOps > 0 {
			m["cpu_us_per_op"] = f(cpu * 1e6 / clientOps)
			m["peer_msgs_per_op"] = f(float64(c["peer_msgs_sent"]) / clientOps)
			m["peer_bytes_per_op"] = f(float64(c["peer_bytes_sent"]) / clientOps)
		}
		if c["updates_sent"] > 0 {
			m["dep_entries_per_update"] = f(float64(c["dep_entries_sent"]) / float64(c["updates_sent"]))
		}
		m["updates_sent"], m["retransmits"] = fmt.Sprint(c["updates_sent"]), fmt.Sprint(c["retransmits"])
		if vis.Count > 0 {
			m["visibility_p50_us"], m["visibility_p99_us"], m["visibility_mean_us"] = us(vis.Quantile(0.5)), us(vis.Quantile(0.99)), usf(vis.Mean())
		}
		if bw.Count > 0 {
			m["buffer_wait_p99_us"], m["buffer_wait_mean_us"] = us(bw.Quantile(0.99)), usf(bw.Mean())
			var zero uint64
			if len(bw.Buckets) > 0 && bw.Buckets[0][0] == 0 {
				zero = uint64(bw.Buckets[0][1])
			}
			m["buffered_fraction"] = f(1 - float64(zero)/float64(bw.Count))
		}
		if depth.Count > 0 {
			m["buffer_depth_mean"], m["buffer_depth_max"] = f(depth.Mean()), fmt.Sprint(depthMax)
		}
		m["session_wait_count"] = fmt.Sprint(sw.Count)
		if sw.Count > 0 {
			m["session_wait_mean_us"], m["session_wait_p99_us"] = usf(sw.Mean()), us(sw.Quantile(0.99))
			m["session_wait_total_ms"] = f(sw.Mean() * float64(sw.Count) / 1e6)
		}
	}

	if v := r.Verify; v != nil {
		m["verified_ops"], m["history_truncated"] = fmt.Sprint(v.Ops), fmt.Sprint(v.Truncated)
		m["causal_violations"], m["causal_violation_rate"] = fmt.Sprint(v.Causal.Violations), f(v.Causal.ViolationRate)
		m["causal_stale"], m["write_co_read"] = fmt.Sprint(v.Causal.CausalStale), fmt.Sprint(v.Causal.WriteCORead)
		m["write_co_init_read"], m["thin_air"], m["cyclic_ops"] = fmt.Sprint(v.Causal.WriteCOInitRead), fmt.Sprint(v.Causal.ThinAirReads), fmt.Sprint(v.Causal.CyclicCOOps)
		m["ryw_violations"], m["ryw_rate"] = fmt.Sprint(v.Session.RYWViolations), f(v.Session.RYWRate)
		m["mr_violations"], m["mr_rate"] = fmt.Sprint(v.Session.MRViolations), f(v.Session.MRRate)
		m["stale_rate"], m["stale_reads"] = f(v.Staleness.StaleRate), fmt.Sprint(v.Staleness.StaleReads)
		m["k_stale_mean"] = f(v.Staleness.K.Mean)
		m["t_stale_p50_ms"], m["t_stale_p99_ms"] = f(float64(v.Staleness.TNanos.P50)/1e6), f(float64(v.Staleness.TNanos.P99)/1e6)
	}

	out := make([]string, len(csvColumns))
	for i, c := range csvColumns {
		out[i] = m[c]
	}
	return out
}

// WriteRunsCSV rebuilds <dir>/runs.csv from every runs/*/summary.json.
func WriteRunsCSV(dir string) error {
	paths, err := filepath.Glob(filepath.Join(dir, "runs", "*", "summary.json"))
	if err != nil {
		return err
	}
	sort.Strings(paths)
	tmp := filepath.Join(dir, "runs.csv.tmp")
	fh, err := os.Create(tmp)
	if err != nil {
		return err
	}
	w := csv.NewWriter(fh)
	_ = w.Write(csvColumns)
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			fh.Close()
			return err
		}
		var r Result
		if err := json.Unmarshal(b, &r); err != nil {
			fh.Close()
			return fmt.Errorf("%s: %w", p, err)
		}
		_ = w.Write(row(r))
	}
	w.Flush()
	if err := w.Error(); err != nil {
		fh.Close()
		return err
	}
	if err := fh.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(dir, "runs.csv"))
}
