package store

import (
	"fmt"
	"math/rand"
	"sync"
	"testing"

	"github.com/adhikareeprayush/kv-store/internal/hlc"
)

func ts(l int64, c int32, node uint32) hlc.Timestamp {
	return hlc.Timestamp{WallTime: l, Logical: c, Node: node}
}

func TestApplyGet(t *testing.T) {
	s := New()
	if !s.Apply("k", Value{Data: []byte("v"), Version: ts(100, 1, 1)}) {
		t.Fatal("first write should be accepted")
	}
	val, ok := s.Get("k")
	if !ok || string(val.Data) != "v" {
		t.Fatalf("unexpected get: ok=%v val=%+v", ok, val)
	}
}

func TestApplyLastWriteWins(t *testing.T) {
	s := New()
	s.Apply("k", Value{Data: []byte("new"), Version: ts(100, 2, 1)})
	if s.Apply("k", Value{Data: []byte("old"), Version: ts(100, 1, 1)}) {
		t.Fatal("older write should be rejected")
	}
	if s.Apply("k", Value{Data: []byte("dup"), Version: ts(100, 2, 1)}) {
		t.Fatal("equal version should be rejected (idempotent re-delivery)")
	}
	val, _ := s.Get("k")
	if string(val.Data) != "new" {
		t.Fatalf("expected newer value, got %q", val.Data)
	}
}

func TestNodeIDBreaksTies(t *testing.T) {
	a, b := New(), New()
	w1 := Value{Data: []byte("from-1"), Version: ts(100, 0, 1)}
	w2 := Value{Data: []byte("from-2"), Version: ts(100, 0, 2)}
	a.Apply("k", w1)
	a.Apply("k", w2)
	b.Apply("k", w2)
	b.Apply("k", w1)
	va, _ := a.Get("k")
	vb, _ := b.Get("k")
	if string(va.Data) != "from-2" || string(vb.Data) != "from-2" {
		t.Fatalf("replicas diverged on equal (l,c): %q vs %q", va.Data, vb.Data)
	}
}

func TestTombstoneBlocksOlderWrites(t *testing.T) {
	s := New()
	s.Apply("k", Value{Data: []byte("v"), Version: ts(50, 0, 1)})
	s.Apply("k", Value{Version: ts(100, 0, 1), Deleted: true})
	if _, ok := s.Get("k"); ok {
		t.Fatal("expected key to be deleted")
	}
	if s.Apply("k", Value{Data: []byte("late"), Version: ts(70, 0, 2)}) {
		t.Fatal("write older than tombstone must not resurrect the key")
	}
	v, ok := s.Lookup("k")
	if !ok || !v.Deleted || v.Version.WallTime != 100 {
		t.Fatalf("expected tombstone version, got %+v ok=%v", v, ok)
	}
}

// TestConvergenceUnderReordering applies the same writes to several replicas in
// different random orders and checks that every replica ends identical.
func TestConvergenceUnderReordering(t *testing.T) {
	rng := rand.New(rand.NewSource(3))
	var writes []struct {
		key string
		val Value
	}
	for i := 0; i < 2000; i++ {
		writes = append(writes, struct {
			key string
			val Value
		}{
			key: fmt.Sprintf("k%d", rng.Intn(50)),
			val: Value{Data: []byte(fmt.Sprint(i)), Version: ts(int64(rng.Intn(300)), int32(rng.Intn(3)), uint32(1+rng.Intn(3))), Deleted: rng.Intn(10) == 0},
		})
	}
	var ref map[string]hlc.Timestamp
	for r := 0; r < 5; r++ {
		s := New()
		for _, i := range rng.Perm(len(writes)) {
			s.Apply(writes[i].key, writes[i].val)
		}
		got := s.Versions("")
		if ref == nil {
			ref = got
			continue
		}
		if len(got) != len(ref) {
			t.Fatalf("replica %d has %d keys, want %d", r, len(got), len(ref))
		}
		for k, v := range ref {
			if got[k] != v {
				t.Fatalf("replica %d key %s = %v, want %v", r, k, got[k], v)
			}
		}
	}
}

func TestConcurrentApply(t *testing.T) {
	s := New()
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < 1000; i++ {
				s.Apply(fmt.Sprintf("k%d", i%10), Value{Version: ts(int64(i), 0, uint32(g+1))})
			}
		}(g)
	}
	wg.Wait()
	for i := 0; i < 10; i++ {
		v, _ := s.Lookup(fmt.Sprintf("k%d", i))
		if v.Version.WallTime != int64(990+i) || v.Version.Node != 8 {
			t.Fatalf("k%d = %v, want (%d, 0, 8)", i, v.Version, 990+i)
		}
	}
}
