// Package runner executes experiment campaigns: it expands a spec file into a
// randomized list of runs, starts a fresh process cluster for each run, drives
// the benchmark, scrapes replica metrics, verifies the history, and writes one
// result directory per run plus a flat runs.csv for analysis.
package runner

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"math/rand"
	"os"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Duration parses YAML strings such as "250ms" or "5s".
type Duration time.Duration

func (d *Duration) UnmarshalYAML(n *yaml.Node) error {
	if n.Value == "0" || n.Value == "" {
		*d = 0
		return nil
	}
	v, err := time.ParseDuration(n.Value)
	if err != nil {
		return fmt.Errorf("line %d: %w", n.Line, err)
	}
	*d = Duration(v)
	return nil
}

func (d Duration) MarshalYAML() (any, error) { return time.Duration(d).String(), nil }
func (d Duration) D() time.Duration          { return time.Duration(d) }

// RunSpec fully describes one run (one cluster lifetime).
type RunSpec struct {
	Mode         string   `yaml:"mode" json:"mode"`
	Nodes        int      `yaml:"nodes" json:"nodes"`
	Workload     string   `yaml:"workload" json:"workload"`         // path to a workload YAML
	Distribution string   `yaml:"distribution" json:"distribution"` // overrides request_distribution
	Theta        float64  `yaml:"theta" json:"theta"`               // overrides zipfian_constant
	RecordCount  int      `yaml:"record_count" json:"record_count"` // overrides record_count
	Threads      int      `yaml:"threads" json:"threads"`
	Affinity     string   `yaml:"affinity" json:"affinity"` // sticky | random
	Warmup       Duration `yaml:"warmup" json:"warmup"`
	Duration     Duration `yaml:"duration" json:"duration"`
	OpTimeout    Duration `yaml:"op_timeout" json:"op_timeout"`
	Topology     string   `yaml:"topology" json:"topology"` // uniform | asym<k> (one link k× slower) | geo3
	Delay        Duration `yaml:"delay" json:"delay"`       // one-way, per link (uniform/asym base)
	Asym         float64  `yaml:"asym" json:"asym"`         // slow-link multiplier for topology asym
	Jitter       Duration `yaml:"jitter" json:"jitter"`
	Partition    string   `yaml:"partition" json:"partition"`             // "3@10s-20s": isolate node 3 during [10s,20s) of the run phase
	History      bool     `yaml:"history" json:"history"`                 // record and verify the history
	SaveHistory  bool     `yaml:"save_history" json:"save_history"`       // keep history.jsonl.gz (first repetition only)
	Linearizable bool     `yaml:"linearizability" json:"linearizability"` // run Porcupine (expensive)
	Pin          bool     `yaml:"pin" json:"pin"`                         // pin each replica to its own physical core
	ClockSkew    Duration `yaml:"clock_skew" json:"clock_skew"`           // skew applied to the last replica's clock
}

// Spec is an experiment: defaults, factors (full factorial), repetitions.
type Spec struct {
	Name        string           `yaml:"name"`
	Description string           `yaml:"description"`
	Repetitions int              `yaml:"repetitions"`
	BaseSeed    int64            `yaml:"base_seed"`
	Shuffle     *bool            `yaml:"shuffle"`
	Defaults    map[string]any   `yaml:"defaults"`
	Factors     map[string][]any `yaml:"factors"`
	// Exclude drops factor combinations matching all listed key/values.
	Exclude []map[string]any `yaml:"exclude"`
}

// Run is one expanded run.
type Run struct {
	Index  int               // position in execution order
	ID     string            // stable id: factor hash + repetition
	Rep    int               // repetition number (0-based)
	Seed   int64             //
	Factor map[string]string // factor values for this run (for result tables)
	Spec   RunSpec
}

var defaultRun = map[string]any{
	"mode": "eventual", "nodes": 3, "workload": "bench/workloads/workload_a.yaml",
	"threads": 16, "affinity": "sticky", "warmup": "5s", "duration": "20s", "op_timeout": "2s",
	"topology": "uniform", "delay": "0", "asym": 1.0, "jitter": "0", "history": true, "pin": true,
}

func LoadSpec(path string) (*Spec, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var s Spec
	if err := yaml.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if s.Name == "" {
		return nil, fmt.Errorf("%s: name is required", path)
	}
	if s.Repetitions <= 0 {
		s.Repetitions = 5
	}
	if s.BaseSeed == 0 {
		s.BaseSeed = 1
	}
	return &s, nil
}

// Expand returns the full factorial design × repetitions, shuffled unless
// the spec disables it. Order is deterministic for a given spec.
func (s *Spec) Expand() ([]Run, error) {
	keys := make([]string, 0, len(s.Factors))
	for k := range s.Factors {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	combos := []map[string]any{{}}
	for _, k := range keys {
		var next []map[string]any
		for _, c := range combos {
			for _, v := range s.Factors[k] {
				m := make(map[string]any, len(c)+1)
				for ck, cv := range c {
					m[ck] = cv
				}
				m[k] = v
				next = append(next, m)
			}
		}
		combos = next
	}

	var runs []Run
	for _, combo := range combos {
		if s.excluded(combo) {
			continue
		}
		merged := map[string]any{}
		for k, v := range defaultRun {
			merged[k] = v
		}
		for k, v := range s.Defaults {
			merged[k] = v
		}
		for k, v := range combo {
			merged[k] = v
		}
		raw, err := yaml.Marshal(merged)
		if err != nil {
			return nil, err
		}
		var rs RunSpec
		dec := yaml.NewDecoder(strings.NewReader(string(raw)))
		dec.KnownFields(true)
		if err := dec.Decode(&rs); err != nil {
			return nil, fmt.Errorf("spec %s: %w", s.Name, err)
		}
		if err := rs.Validate(); err != nil {
			return nil, fmt.Errorf("spec %s: %w", s.Name, err)
		}
		factor := map[string]string{}
		for k, v := range combo {
			factor[k] = fmt.Sprint(v)
		}
		id := comboID(factor)
		for rep := 0; rep < s.Repetitions; rep++ {
			runs = append(runs, Run{
				ID: fmt.Sprintf("%s-r%d", id, rep), Rep: rep, Factor: factor, Spec: rs,
				Seed: s.BaseSeed*1_000_003 + int64(len(runs)), // unique per run
			})
		}
	}
	if s.Shuffle == nil || *s.Shuffle {
		rng := rand.New(rand.NewSource(s.BaseSeed))
		rng.Shuffle(len(runs), func(i, j int) { runs[i], runs[j] = runs[j], runs[i] })
	}
	for i := range runs {
		runs[i].Index = i
	}
	return runs, nil
}

func (s *Spec) excluded(combo map[string]any) bool {
	for _, ex := range s.Exclude {
		match := true
		for k, v := range ex {
			if fmt.Sprint(combo[k]) != fmt.Sprint(v) {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

func comboID(f map[string]string) string {
	keys := make([]string, 0, len(f))
	for k := range f {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, k := range keys {
		fmt.Fprintf(&b, "%s=%s;", k, f[k])
	}
	sum := sha1.Sum([]byte(b.String()))
	short := f["mode"]
	if short == "" {
		short = "run"
	}
	return short + "-" + hex.EncodeToString(sum[:])[:8]
}

func (r RunSpec) Validate() error {
	switch r.Mode {
	case "eventual", "causal", "strong":
	default:
		return fmt.Errorf("bad mode %q", r.Mode)
	}
	if r.Nodes < 1 {
		return fmt.Errorf("nodes must be >= 1")
	}
	if r.Threads < 1 {
		return fmt.Errorf("threads must be >= 1")
	}
	if r.Duration <= 0 {
		return fmt.Errorf("duration must be > 0")
	}
	switch {
	case r.Topology == "uniform":
	case strings.HasPrefix(r.Topology, "asym"):
		if r.asymFactor() <= 0 {
			return fmt.Errorf("bad topology %q: want asym<factor>, e.g. asym3", r.Topology)
		}
	case r.Topology == "geo3":
		if r.Nodes != 3 {
			return fmt.Errorf("topology geo3 needs nodes: 3")
		}
	default:
		return fmt.Errorf("bad topology %q (uniform | asym<k> | geo3)", r.Topology)
	}
	if r.Affinity != "sticky" && r.Affinity != "random" {
		return fmt.Errorf("bad affinity %q", r.Affinity)
	}
	if r.Partition != "" {
		_, _, to, err := parsePartition(r.Partition)
		if err != nil {
			return err
		}
		if to > (r.Warmup + r.Duration).D() {
			return fmt.Errorf("partition %q ends after the run (warmup+duration = %s)", r.Partition, (r.Warmup + r.Duration).D())
		}
	}
	return nil
}

// geo3OneWay approximates one-way latencies between three cloud regions
// (≈ half of typical published inter-region RTTs: N. Virginia–Oregon ~68 ms,
// N. Virginia–Ireland ~74 ms, Oregon–Ireland ~124 ms). Verify against a current
// RTT dataset (e.g. cloudping) before citing exact values.
var geo3OneWay = map[[2]uint32]time.Duration{
	{1, 2}: 34 * time.Millisecond,
	{1, 3}: 37 * time.Millisecond,
	{2, 3}: 62 * time.Millisecond,
}

// LinkDelay returns the one-way delay between replicas a and b.
func (r RunSpec) LinkDelay(a, b uint32) time.Duration {
	if a > b {
		a, b = b, a
	}
	switch r.Topology {
	case "geo3":
		return geo3OneWay[[2]uint32{a, b}]
	}
	if strings.HasPrefix(r.Topology, "asym") && a == 1 && b == uint32(r.Nodes) {
		return time.Duration(float64(r.Delay) * r.asymFactor())
	}
	return r.Delay.D()
}

// asymFactor is the slow-link multiplier of topology "asym<k>" (k from the
// name, or the asym field for plain "asym"): the link between replica 1 and
// the last replica is k times slower than the others.
func (r RunSpec) asymFactor() float64 {
	if suffix := strings.TrimPrefix(r.Topology, "asym"); suffix != "" {
		var k float64
		if _, err := fmt.Sscanf(suffix, "%g", &k); err != nil {
			return -1
		}
		return k
	}
	return r.Asym
}

// parsePartition parses "3@10s-20s".
func parsePartition(p string) (node uint32, from, to time.Duration, err error) {
	at := strings.SplitN(p, "@", 2)
	if len(at) != 2 {
		return 0, 0, 0, fmt.Errorf("partition %q: want node@from-to", p)
	}
	var n int
	if _, err := fmt.Sscanf(at[0], "%d", &n); err != nil || n < 1 {
		return 0, 0, 0, fmt.Errorf("partition %q: bad node", p)
	}
	span := strings.SplitN(at[1], "-", 2)
	if len(span) != 2 {
		return 0, 0, 0, fmt.Errorf("partition %q: want from-to", p)
	}
	if from, err = time.ParseDuration(span[0]); err != nil {
		return 0, 0, 0, err
	}
	if to, err = time.ParseDuration(span[1]); err != nil {
		return 0, 0, 0, err
	}
	if to <= from {
		return 0, 0, 0, fmt.Errorf("partition %q: empty interval", p)
	}
	return uint32(n), from, to, nil
}
