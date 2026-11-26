package hlc

import (
	"math/rand"
	"testing"
	"time"
)

func fixed(t *int64) func() int64 { return func() int64 { return *t } }

func TestCompareOrdering(t *testing.T) {
	older := Timestamp{WallTime: 100, Logical: 1}
	newer := Timestamp{WallTime: 100, Logical: 2}
	muchNewer := Timestamp{WallTime: 200, Logical: 0}

	if Compare(older, newer) >= 0 {
		t.Fatal("expected older < newer")
	}
	if Compare(newer, muchNewer) >= 0 {
		t.Fatal("expected newer < muchNewer")
	}
	if Compare(older, older) != 0 {
		t.Fatal("expected equal timestamps")
	}
}

func TestCompareNodeTieBreak(t *testing.T) {
	a := Timestamp{WallTime: 100, Logical: 3, Node: 1}
	b := Timestamp{WallTime: 100, Logical: 3, Node: 2}
	if !a.Before(b) || !b.After(a) {
		t.Fatalf("node id must break ties: %v vs %v", a, b)
	}
}

func TestSendMonotonic(t *testing.T) {
	c := New(1)
	ts1, err := c.Send()
	if err != nil {
		t.Fatal(err)
	}
	ts2, err := c.Send()
	if err != nil {
		t.Fatal(err)
	}
	if Compare(ts1, ts2) >= 0 {
		t.Fatalf("expected strictly increasing timestamps: %v then %v", ts1, ts2)
	}
	if ts1.Node != 1 {
		t.Fatalf("timestamp not stamped with node id: %v", ts1)
	}
}

func TestSendWithStalledPhysicalClock(t *testing.T) {
	pt := int64(1000)
	c := NewWithSource(1, fixed(&pt))
	a, _ := c.Send()
	b, _ := c.Send()
	if a.WallTime != 1000 || b.WallTime != 1000 || b.Logical != a.Logical+1 {
		t.Fatalf("logical counter should advance when pt stalls: %v %v", a, b)
	}
	pt = 2000
	d, _ := c.Send()
	if d.WallTime != 2000 || d.Logical != 0 {
		t.Fatalf("counter should reset when pt advances: %v", d)
	}
}

func TestReceiveNewerRemote(t *testing.T) {
	pt := int64(1000)
	c := NewWithSource(2, fixed(&pt))
	remote := Timestamp{WallTime: 5000, Logical: 4, Node: 1}

	ts, err := c.Receive(remote)
	if err != nil {
		t.Fatal(err)
	}
	want := Timestamp{WallTime: 5000, Logical: 5, Node: 2}
	if ts != want {
		t.Fatalf("got %+v, want %+v", ts, want)
	}
}

// Regression: when l == l_m, the counter must be max(c, c_m)+1. The original
// implementation used c+1 and could return a timestamp *before* the message.
func TestReceiveEqualWallTimeTakesMaxCounter(t *testing.T) {
	pt := int64(1000)
	c := NewWithSource(2, fixed(&pt))
	pt = 500 // physical clock now behind l
	msg := Timestamp{WallTime: 1000, Logical: 7, Node: 1}

	got, err := c.Receive(msg)
	if err != nil {
		t.Fatal(err)
	}
	if !got.After(msg) || got.Logical != 8 {
		t.Fatalf("receive(%v) = %v, want (1000, 8)", msg, got)
	}
}

func TestReceiveRejectsNegativeLogical(t *testing.T) {
	c := New(1)
	if _, err := c.Receive(Timestamp{WallTime: 1, Logical: -1}); err == nil {
		t.Fatal("expected error for negative logical counter")
	}
}

func TestObserveMakesNextSendLarger(t *testing.T) {
	pt := int64(100)
	c := NewWithSource(1, fixed(&pt))
	future := Timestamp{WallTime: 9999, Logical: 3, Node: 3}
	if err := c.Observe(future); err != nil {
		t.Fatal(err)
	}
	next, _ := c.Send()
	if !next.After(future) {
		t.Fatalf("send after observe(%v) = %v, want greater", future, next)
	}
}

// TestHappensBeforeProperty simulates random message exchange among nodes with
// skewed physical clocks and checks the three HLC guarantees: per-node strict
// monotonicity, receive-after-send, and bounded divergence from physical time.
func TestHappensBeforeProperty(t *testing.T) {
	const nodes = 4
	const maxSkew = int64(5 * time.Millisecond)
	rng := rand.New(rand.NewSource(7))

	base := int64(1_000_000_000)
	offsets := make([]int64, nodes)
	clocks := make([]*Clock, nodes)
	for i := range clocks {
		offsets[i] = rng.Int63n(2*maxSkew) - maxSkew
		off := offsets[i]
		clocks[i] = NewWithSource(uint32(i+1), func() int64 { return base + off })
	}

	type msg struct {
		to int
		ts Timestamp
	}
	var inflight []msg
	last := make([]Timestamp, nodes)

	for step := 0; step < 20000; step++ {
		base += rng.Int63n(2000) // physical time advances in small, irregular steps
		i := rng.Intn(nodes)
		var ts Timestamp
		var err error
		if len(inflight) > 0 && rng.Intn(2) == 0 {
			k := rng.Intn(len(inflight))
			m := inflight[k]
			inflight = append(inflight[:k], inflight[k+1:]...)
			i = m.to
			ts, err = clocks[i].Receive(m.ts)
			if err == nil && !ts.After(m.ts) {
				t.Fatalf("step %d: receive %v not after message %v", step, ts, m.ts)
			}
		} else {
			ts, err = clocks[i].Send()
			inflight = append(inflight, msg{to: rng.Intn(nodes), ts: ts})
		}
		if err != nil {
			t.Fatal(err)
		}
		if !ts.After(last[i]) {
			t.Fatalf("step %d: node %d not monotonic: %v then %v", step, i+1, last[i], ts)
		}
		last[i] = ts
		// l never exceeds the largest physical clock in the system.
		if ts.WallTime > base+maxSkew {
			t.Fatalf("step %d: l=%d drifted beyond max physical time %d", step, ts.WallTime, base+maxSkew)
		}
	}
}
