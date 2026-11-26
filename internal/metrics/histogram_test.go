package metrics

import (
	"math"
	"math/rand"
	"sort"
	"sync"
	"testing"
)

func TestBucketRoundTripPrecision(t *testing.T) {
	for _, v := range []int64{0, 1, 127, 128, 129, 1000, 123456, 1 << 40, math.MaxInt64 / 3} {
		got := bucketValue(bucketOf(v))
		if v < subCount && got != v {
			t.Fatalf("small value %d not exact: %d", v, got)
		}
		if rel := math.Abs(float64(got-v)) / math.Max(1, float64(v)); rel > 1.0/subCount {
			t.Fatalf("value %d -> %d, relative error %.4f too large", v, got, rel)
		}
	}
}

func TestQuantilesMatchExact(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	h := NewHistogram()
	var vals []int64
	for i := 0; i < 100000; i++ {
		v := int64(rng.ExpFloat64() * 250000) // ~250µs mean, long tail
		vals = append(vals, v)
		h.Record(v)
	}
	sort.Slice(vals, func(i, j int) bool { return vals[i] < vals[j] })
	s := h.Snapshot()
	for _, q := range []float64{0.5, 0.9, 0.99, 0.999} {
		exact := vals[int(math.Ceil(q*float64(len(vals))))-1]
		got := s.Quantile(q)
		if rel := math.Abs(float64(got-exact)) / float64(exact); rel > 0.01 {
			t.Fatalf("q%.3f = %d, exact %d (rel err %.4f)", q, got, exact, rel)
		}
	}
	if s.Min != vals[0] || s.Max != vals[len(vals)-1] {
		t.Fatalf("min/max not exact: %d/%d vs %d/%d", s.Min, s.Max, vals[0], vals[len(vals)-1])
	}
}

func TestMergeEqualsCombinedRecording(t *testing.T) {
	a, b, both := NewHistogram(), NewHistogram(), NewHistogram()
	for i := int64(0); i < 5000; i++ {
		a.Record(i * 7)
		b.Record(i * 13)
		both.Record(i * 7)
		both.Record(i * 13)
	}
	m := Merge(a.Snapshot(), b.Snapshot())
	w := both.Snapshot()
	if m.Count != w.Count || m.Sum != w.Sum || m.Quantile(0.99) != w.Quantile(0.99) || m.Min != w.Min || m.Max != w.Max {
		t.Fatalf("merge mismatch: %+v vs %+v", m.Summary(), w.Summary())
	}
}

func TestConcurrentRecord(t *testing.T) {
	h := NewHistogram()
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 10000; i++ {
				h.Record(int64(i))
			}
		}()
	}
	wg.Wait()
	if s := h.Snapshot(); s.Count != 80000 || s.Max != 9999 || s.Min != 0 {
		t.Fatalf("bad concurrent snapshot: %+v", s.Summary())
	}
}

func TestEmptySnapshot(t *testing.T) {
	s := NewHistogram().Snapshot()
	if s.Count != 0 || s.Quantile(0.99) != 0 || s.Min != 0 || s.Mean() != 0 {
		t.Fatalf("empty snapshot not zero: %+v", s)
	}
}
