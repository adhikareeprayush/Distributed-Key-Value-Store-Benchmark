package buffer

import (
	"context"
	"fmt"
	"math/rand"
	"testing"
	"time"

	"github.com/adhikareeprayush/kv-store/internal/hlc"
	"github.com/adhikareeprayush/kv-store/internal/store"
)

func ts(l int64, node uint32) hlc.Timestamp { return hlc.Timestamp{WallTime: l, Node: node} }

func upd(key string, version hlc.Timestamp, deps ...hlc.Timestamp) Update {
	return Update{Key: key, Value: store.Value{Data: []byte(key), Version: version}, Deps: deps}
}

func TestHoldsUntilCrossOriginDependencyArrives(t *testing.T) {
	s := store.New()
	b := New(3, s)

	// y (from node 2) depends on x (from node 1); y arrives first.
	if b.Deliver(2, upd("y", ts(20, 2), ts(10, 1))) {
		t.Fatal("y applied before its dependency")
	}
	if _, ok := s.Get("y"); ok || b.Depth() != 1 {
		t.Fatal("y must be buffered")
	}
	if !b.Deliver(1, upd("x", ts(10, 1))) {
		t.Fatal("x has no deps and should apply immediately")
	}
	if _, ok := s.Get("y"); !ok || b.Depth() != 0 {
		t.Fatal("y should drain once x is applied")
	}
}

func TestPerOriginFIFO(t *testing.T) {
	s := store.New()
	b := New(3, s)
	b.Deliver(2, upd("a", ts(20, 2), ts(10, 1))) // blocked on node 1
	b.Deliver(2, upd("b", ts(21, 2)))            // no deps, but must stay behind a
	if _, ok := s.Get("b"); ok {
		t.Fatal("later update from the same origin overtook a held one")
	}
	b.Deliver(1, upd("x", ts(10, 1)))
	if _, ok := s.Get("b"); !ok {
		t.Fatal("b should apply after a")
	}
}

func TestTransitiveChainAcrossOrigins(t *testing.T) {
	s := store.New()
	b := New(4, s)
	// c(3) -> depends on b(2) -> depends on a(1); delivered in reverse.
	b.Deliver(3, upd("c", ts(30, 3), ts(20, 2)))
	b.Deliver(2, upd("b", ts(20, 2), ts(10, 1)))
	if b.Depth() != 2 {
		t.Fatalf("depth %d, want 2", b.Depth())
	}
	b.Deliver(1, upd("a", ts(10, 1)))
	for _, k := range []string{"a", "b", "c"} {
		if _, ok := s.Get(k); !ok {
			t.Fatalf("%s not applied after chain resolved", k)
		}
	}
}

func TestOwnOriginEntryIsImplied(t *testing.T) {
	b := New(3, store.New())
	// Dependency on an earlier update of the same origin is covered by FIFO.
	if !b.Deliver(1, upd("k", ts(50, 1), ts(40, 1))) {
		t.Fatal("same-origin dependency should not block")
	}
}

func TestWaitUnblocksAndTimesOut(t *testing.T) {
	b := New(3, store.New())
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	if err := b.Wait(ctx, []hlc.Timestamp{ts(10, 1)}); err == nil {
		t.Fatal("wait should time out when dependency never arrives")
	}

	done := make(chan error, 1)
	go func() { done <- b.Wait(context.Background(), []hlc.Timestamp{ts(10, 1)}) }()
	time.Sleep(10 * time.Millisecond)
	b.Deliver(1, upd("x", ts(10, 1)))
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("wait did not unblock")
	}
}

// TestRandomExecutionsStayCausallyClosed generates causally related updates at
// three origins (clients read and write across origins), delivers them to a
// fourth replica in random FIFO-respecting interleavings, and checks after
// every step that each applied update's dependencies are applied too.
func TestRandomExecutionsStayCausallyClosed(t *testing.T) {
	for trial := 0; trial < 50; trial++ {
		rng := rand.New(rand.NewSource(int64(trial)))
		const origins = 3
		perOrigin := make(map[uint32][]Update)
		var clock int64
		// Each origin's "client context" evolves as it observes others' updates.
		ctxs := make([]map[uint32]hlc.Timestamp, origins+1)
		for i := range ctxs {
			ctxs[i] = map[uint32]hlc.Timestamp{}
		}
		var all []Update
		for i := 0; i < 60; i++ {
			o := uint32(1 + rng.Intn(origins))
			if len(all) > 0 && rng.Intn(2) == 0 { // read something written elsewhere
				seen := all[rng.Intn(len(all))].Value.Version
				ctxs[o][seen.Node] = hlc.Max(ctxs[o][seen.Node], seen)
			}
			clock++
			v := ts(clock, o)
			var deps []hlc.Timestamp
			for _, d := range ctxs[o] {
				deps = append(deps, d)
			}
			u := upd(fmt.Sprintf("k%d", i), v, deps...)
			perOrigin[o] = append(perOrigin[o], u)
			all = append(all, u)
			ctxs[o][o] = v
		}

		s := store.New()
		b := New(9, s)
		applied := map[hlc.Timestamp]bool{}
		b.OnApply = func(origin uint32, u Update, _ time.Time, _ bool) {
			for _, d := range u.Deps {
				if d.Node != origin && !applied[d] {
					t.Fatalf("trial %d: applied %v before dependency %v", trial, u.Value.Version, d)
				}
			}
			applied[u.Value.Version] = true
		}
		for remaining := len(all); remaining > 0; remaining-- {
			var choices []uint32
			for o, q := range perOrigin {
				if len(q) > 0 {
					choices = append(choices, o)
				}
			}
			o := choices[rng.Intn(len(choices))]
			b.Deliver(o, perOrigin[o][0])
			perOrigin[o] = perOrigin[o][1:]
		}
		if b.Depth() != 0 || len(applied) != len(all) {
			t.Fatalf("trial %d: %d held, %d/%d applied", trial, b.Depth(), len(applied), len(all))
		}
	}
}
