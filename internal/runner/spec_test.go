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

func TestExpandFactorialExcludeAndShuffle(t *testing.T) {
	s := &Spec{Name: "t", Repetitions: 2, BaseSeed: 1,
		Factors: map[string][]any{"mode": {"eventual", "strong"}, "distribution": {"uniform", "zipfian"}, "theta": {0.5, 0.99}},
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
	if _, _, _, err := parsePartition("3@10s-20s"); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := parsePartition("3@20s-10s"); err == nil {
		t.Fatal("empty interval accepted")
	}
}
