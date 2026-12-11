package runner

import (
	"path/filepath"
	"testing"
	"time"
)

func TestAllExperimentSpecsExpand(t *testing.T) {
	files, _ := filepath.Glob("../../experiments/*.yaml")
	if len(files) == 0 {
		t.Fatal("no specs")
	}
	for _, f := range files {
		s, err := LoadSpec(f)
		if err != nil {
			t.Fatal(err)
		}
		runs, err := s.Expand()
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		seen := map[string]bool{}
		for _, r := range runs {
			if seen[r.ID] {
				t.Fatalf("%s: duplicate run id %s", f, r.ID)
			}
			seen[r.ID] = true
		}
		t.Logf("%s: %d runs", filepath.Base(f), len(runs))
	}
}

// The run counts quoted in README.md and docs/RESEARCH_PLAN.md: E1–E3 make the
// 320-run campaign (scripts/run_experiments.sh runs e[1-3]_*); the E0 smoke
// test is separate. A change to a spec's factors must be reflected there.
func TestCampaignRunCounts(t *testing.T) {
	want := map[string]int{"e0_smoke": 4, "e1_topology": 90, "e2_triangle": 90, "e3_switching": 140}
	campaign := 0
	for name, n := range want {
		s, err := LoadSpec(filepath.Join("../../experiments", name+".yaml"))
		if err != nil {
			t.Fatal(err)
		}
		runs, err := s.Expand()
		if err != nil {
			t.Fatal(err)
		}
		if len(runs) != n {
			t.Errorf("%s: %d runs, want %d", name, len(runs), n)
		}
		if name != "e0_smoke" {
			campaign += len(runs)
		}
		for _, r := range runs {
			// The theory (package predict) assumes fixed delays; see the e2 spec.
			if r.Spec.Jitter != 0 {
				t.Errorf("%s: run %s has jitter %v", name, r.ID, r.Spec.Jitter.D())
			}
			if !r.Spec.History {
				t.Errorf("%s: run %s does not record its history", name, r.ID)
			}
		}
	}
	if campaign != 320 {
		t.Errorf("campaign has %d runs, want 320", campaign)
	}
}

func TestExpandFactorialExcludeAndShuffle(t *testing.T) {
	s := &Spec{Name: "t", Repetitions: 2, BaseSeed: 1,
		Factors: map[string][]any{"mode": {"eventual", "causal"}, "distribution": {"uniform", "zipfian"}, "theta": {0.5, 0.99}},
		Exclude: []map[string]any{{"distribution": "uniform", "theta": 0.5}},
	}
	runs, err := s.Expand()
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 2*3*2 {
		t.Fatalf("got %d runs, want 12", len(runs))
	}
	again, _ := s.Expand()
	for i := range runs {
		if runs[i].ID != again[i].ID {
			t.Fatal("expansion order must be deterministic")
		}
	}
}

func TestTopologies(t *testing.T) {
	r := RunSpec{Nodes: 3, Delay: Duration(10 * time.Millisecond), Topology: "asym6"}
	if r.LinkDelay(1, 3) != 60*time.Millisecond || r.LinkDelay(3, 1) != 60*time.Millisecond || r.LinkDelay(1, 2) != 10*time.Millisecond {
		t.Fatalf("asym6 delays wrong: %v %v", r.LinkDelay(1, 3), r.LinkDelay(1, 2))
	}
	g := RunSpec{Nodes: 3, Topology: "geo3"}
	if g.LinkDelay(2, 3) != 62*time.Millisecond {
		t.Fatal("geo3 delay wrong")
	}
	// geo3 has large delays but satisfies the triangle inequality on every link.
	for _, e := range [][3]uint32{{1, 2, 3}, {1, 3, 2}, {2, 3, 1}} {
		if g.LinkDelay(e[0], e[1]) > g.LinkDelay(e[0], e[2])+g.LinkDelay(e[2], e[1]) {
			t.Fatalf("geo3 violates the triangle inequality on %d-%d", e[0], e[1])
		}
	}
	if err := (RunSpec{Mode: "strong", Nodes: 3, Threads: 1, Duration: 1, Topology: "uniform"}).Validate(); err == nil {
		t.Fatal("strong mode accepted")
	}
	if err := (RunSpec{Mode: "causal", Nodes: 3, Threads: 1, Duration: 1, Topology: "uniform", SwitchEvery: -1}).Validate(); err == nil {
		t.Fatal("negative switch_every accepted")
	}
}
