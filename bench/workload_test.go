package bench

import (
	"context"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"

	"github.com/adhikareeprayush/kv-store/internal/client"
	"github.com/adhikareeprayush/kv-store/internal/cluster"
	"github.com/adhikareeprayush/kv-store/internal/history"
)

func TestLoadAllWorkloadFiles(t *testing.T) {
	files, _ := filepath.Glob("workloads/*.yaml")
	if len(files) == 0 {
		t.Fatal("no workload files")
	}
	for _, f := range files {
		if _, err := LoadWorkload(f); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
	}
}

func TestValidateRejectsBadMix(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.yaml")
	os.WriteFile(path, []byte("name: bad\nrecord_count: 10\nread_proportion: 0.5\nupdate_proportion: 0.2\nfield_length: 10\nrequest_distribution: uniform\n"), 0o644)
	if _, err := LoadWorkload(path); err == nil {
		t.Fatal("expected error for proportions not summing to 1")
	}
}

func shares(c KeyChooser, n, draws int) []float64 {
	r := rand.New(rand.NewSource(1))
	cnt := make([]int, n)
	for i := 0; i < draws; i++ {
		cnt[c.Next(r)]++
	}
	out := make([]float64, n)
	for i, c := range cnt {
		out[i] = float64(c) / float64(draws)
	}
	sort.Sort(sort.Reverse(sort.Float64Slice(out)))
	return out
}

// The unscrambled generator follows Zipf's law p(rank k) ∝ 1/k^θ. Gray et
// al.'s algorithm (as in YCSB) is exact for the two hottest items and an
// approximation beyond them, so later ranks get a looser tolerance.
func TestZipfianMatchesZipfLaw(t *testing.T) {
	const n, theta = 1000, 0.99
	s := shares(NewZipfian(n, theta), n, 2_000_000)
	z := zeta(n, theta)
	for _, c := range []struct {
		rank int
		tol  float64
	}{{1, 0.03}, {2, 0.03}, {3, 0.25}, {10, 0.25}, {100, 0.35}} {
		want := 1 / math.Pow(float64(c.rank), theta) / z
		if got := s[c.rank-1]; math.Abs(got-want)/want > c.tol {
			t.Fatalf("rank %d share %.5f, want %.5f (±%.0f%%)", c.rank, got, want, 100*c.tol)
		}
	}
}

// YCSB's scrambled zipfian over 1000 keys: hottest key ≈ 1/ζ(10^10,0.99) ≈ 3.8%
// (plus hash collisions), far above uniform's 0.1%.
func TestScrambledZipfianSkew(t *testing.T) {
	s := shares(NewScrambledZipfian(1000, 0.99), 1000, 1_000_000)
	if s[0] < 0.03 || s[0] > 0.06 {
		t.Fatalf("hottest key share %.4f, want ~0.038", s[0])
	}
	top10 := 0.0
	for _, v := range s[:10] {
		top10 += v
	}
	if top10 < 0.12 {
		t.Fatalf("top-10 keys get %.3f of requests; distribution is not skewed", top10)
	}
}

func TestZetaApproximation(t *testing.T) {
	if got := zetaApprox(scrambledItemCount, 0.99); math.Abs(got-scrambledZetan) > 1e-3 {
		t.Fatalf("zetaApprox(1e10, 0.99) = %.6f, YCSB constant %.6f", got, scrambledZetan)
	}
}

func TestValueEncodingRoundTrip(t *testing.T) {
	id := history.ValueID(42, 123456)
	v := history.EncodeValue(id, 100)
	if len(v) != 100 || history.DecodeValue(v) != id || history.ValueClient(id) != 42 {
		t.Fatalf("round trip failed: len=%d decoded=%d", len(v), history.DecodeValue(v))
	}
}

func TestDriverEndToEnd(t *testing.T) {
	for _, mode := range []string{"eventual", "causal"} {
		t.Run(mode, func(t *testing.T) {
			c, err := cluster.Start(cluster.Options{N: 3, Mode: mode})
			if err != nil {
				t.Fatal(err)
			}
			defer c.Stop()
			cl, err := client.Dial(mode, c.Addrs)
			if err != nil {
				t.Fatal(err)
			}
			defer cl.Close()

			w := Workload{Name: "t", RecordCount: 50, ReadProportion: 0.5, UpdateProportion: 0.3, RMWProportion: 0.2,
				FieldLength: 32, RequestDistribution: "zipfian", ZipfianConstant: 0.99, KeyPrefix: "user"}
			cfg := RunConfig{Threads: 4, Warmup: 100 * time.Millisecond, Duration: 400 * time.Millisecond, History: true, Seed: 1,
				SwitchEvery: 5}
			t0 := time.Now()
			loadOps, err := Load(context.Background(), cl, w, cfg, t0)
			if err != nil {
				t.Fatal(err)
			}
			if len(loadOps) != 50 {
				t.Fatalf("load recorded %d ops", len(loadOps))
			}
			res, err := Run(context.Background(), cl, w, cfg, t0)
			if err != nil {
				t.Fatal(err)
			}
			if res.Ops == 0 || res.Errors != 0 || res.Throughput <= 0 {
				t.Fatalf("bad result: ops=%d errors=%d tput=%.1f", res.Ops, res.Errors, res.Throughput)
			}
			if res.Counts["read"] == 0 || res.Counts["update"] == 0 || res.Counts["rmw"] == 0 {
				t.Fatalf("op mix not exercised: %v", res.Counts)
			}
			if res.Latency["all"].P50 <= 0 || len(res.History) == 0 {
				t.Fatalf("missing latency/history")
			}
			// Sessions move every 5 operations: about one switch per 5 ops, and
			// each session's requests are served by more than one replica.
			if res.Switches == 0 {
				t.Fatal("no replica switches recorded")
			}
			served := map[int32]map[uint32]bool{}
			for _, op := range res.History {
				if served[op.Client] == nil {
					served[op.Client] = map[uint32]bool{}
				}
				served[op.Client][op.Node] = true
			}
			for c, nodes := range served {
				if len(nodes) < 2 {
					t.Fatalf("session %d never left replica %v", c, nodes)
				}
			}
			// Every read observes either a loaded value or a value some session wrote.
			written := map[int64]bool{}
			for _, op := range append(loadOps, res.History...) {
				if op.Kind == history.Write {
					written[op.Value] = true
				}
			}
			for _, op := range res.History {
				if op.Kind == history.Read && op.Value != 0 && !written[op.Value] {
					t.Fatalf("read observed unknown value id %d", op.Value)
				}
			}
		})
	}
}
