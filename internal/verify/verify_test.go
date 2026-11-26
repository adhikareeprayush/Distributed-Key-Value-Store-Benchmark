package verify

import (
	"testing"

	"github.com/adhikareeprayush/kv-store/internal/history"
	"github.com/adhikareeprayush/kv-store/internal/hlc"
)

// hb builds histories by hand. Versions grow with the order ops are written
// unless set explicitly; times are given as (call, return).
type hb struct {
	ops []history.Op
	ver int64
}

func (b *hb) w(client int32, key string, val int64, call, ret int64) *hb {
	b.ver++
	b.ops = append(b.ops, history.Op{Client: client, Kind: history.Write, Key: key, Value: val,
		Version: hlc.Timestamp{WallTime: b.ver, Node: 1}, Call: call, Return: ret})
	return b
}

// r records a read of val; ver is the version of the write that produced val (0 = absent).
func (b *hb) r(client int32, key string, val int64, ver int64, call, ret int64) *hb {
	op := history.Op{Client: client, Kind: history.Read, Key: key, Value: val, Call: call, Return: ret}
	if val != 0 {
		op.Version = hlc.Timestamp{WallTime: ver, Node: 1}
	}
	b.ops = append(b.ops, op)
	return b
}

func check(b *hb) Report { return Check(b.ops, Options{Linearizability: true}) }

func TestSequentialHistoryIsClean(t *testing.T) {
	b := &hb{}
	b.w(1, "x", 11, 0, 10).r(2, "x", 11, 1, 20, 30).w(2, "x", 21, 40, 50).r(1, "x", 21, 2, 60, 70)
	rep := check(b)
	if !rep.Linearizability.Linearizable || rep.Causal.Violations != 0 || rep.Staleness.StaleReads != 0 ||
		rep.Session.RYWViolations != 0 || rep.Session.MRViolations != 0 {
		t.Fatalf("clean history flagged: %+v", rep)
	}
}

func TestStaleReadBreaksLinearizabilityOnly(t *testing.T) {
	b := &hb{}
	// x=11 completes at 10; a later read (starts at 20) still returns absent.
	b.w(1, "x", 11, 0, 10).r(2, "x", 0, 0, 20, 30)
	rep := check(b)
	if rep.Linearizability.Linearizable || rep.Linearizability.Illegal != 1 {
		t.Fatalf("stale read must be non-linearizable: %+v", rep.Linearizability)
	}
	if rep.Staleness.StaleReads != 1 || rep.Staleness.K.Max != 1 || rep.Staleness.TNanos.Max != 10 {
		t.Fatalf("staleness: %+v", rep.Staleness)
	}
	if rep.Causal.Violations != 0 {
		t.Fatal("a stale read with no causal link is causally consistent")
	}
}

func TestConcurrentReadMayReturnEitherValue(t *testing.T) {
	b := &hb{}
	b.w(1, "x", 11, 0, 10).w(1, "x", 12, 20, 40).r(2, "x", 11, 1, 25, 30) // read overlaps the second write
	if rep := check(b); !rep.Linearizability.Linearizable || rep.Staleness.StaleReads != 0 {
		t.Fatalf("overlapping read wrongly flagged: %+v %+v", rep.Linearizability, rep.Staleness)
	}
}

// A writes x; B reads it and writes y; C reads y then reads an older x.
func TestClassicCausalAnomaly(t *testing.T) {
	t.Run("absent", func(t *testing.T) {
		b := &hb{}
		b.w(1, "x", 11, 0, 10).r(2, "x", 11, 1, 20, 30).w(2, "y", 21, 40, 50).
			r(3, "y", 21, 2, 60, 70).r(3, "x", 0, 0, 80, 90)
		rep := check(b).Causal
		if rep.WriteCOInitRead != 1 || rep.Violations != 1 {
			t.Fatalf("expected WriteCOInitRead: %+v", rep)
		}
	})
	t.Run("older concurrent value", func(t *testing.T) {
		b := &hb{}
		// The loader wrote x=1 earlier (concurrent with A's write under CC).
		b.w(9, "x", 1, 0, 5).w(1, "x", 11, 6, 10).r(2, "x", 11, 2, 20, 30).w(2, "y", 21, 40, 50).
			r(3, "y", 21, 3, 60, 70).r(3, "x", 1, 1, 80, 90)
		rep := check(b).Causal
		if rep.CausalStale != 1 || rep.WriteCORead != 0 || rep.Violations != 1 {
			t.Fatalf("expected CausalStale but no CC bad pattern: %+v", rep)
		}
	})
}

func TestWriteCOReadAndMonotonicReads(t *testing.T) {
	b := &hb{}
	b.w(1, "x", 11, 0, 10).w(1, "x", 12, 20, 30).r(2, "x", 12, 2, 40, 50).r(2, "x", 11, 1, 60, 70)
	rep := check(b)
	if rep.Causal.WriteCORead != 1 {
		t.Fatalf("expected WriteCORead: %+v", rep.Causal)
	}
	if rep.Session.MRViolations != 1 {
		t.Fatalf("expected a monotonic-reads violation: %+v", rep.Session)
	}
}

func TestReadYourWrites(t *testing.T) {
	b := &hb{}
	b.w(9, "x", 1, 0, 5).w(1, "x", 11, 10, 20).r(1, "x", 1, 1, 30, 40)
	rep := check(b)
	if rep.Session.RYWViolations != 1 || rep.Causal.Violations != 1 {
		t.Fatalf("expected RYW and causal violation: %+v %+v", rep.Session, rep.Causal)
	}
}

func TestThinAirAndCycle(t *testing.T) {
	b := &hb{}
	b.r(1, "x", 999, 5, 0, 10)
	if rep := check(b).Causal; rep.ThinAirReads != 1 {
		t.Fatalf("expected thin-air read: %+v", rep)
	}
	c := &hb{}
	// Each session reads the value the other writes *later* in program order.
	c.r(1, "x", 22, 2, 0, 10).w(1, "y", 11, 20, 30).r(2, "y", 11, 1, 0, 10).w(2, "x", 22, 20, 30)
	if rep := check(c).Causal; rep.CyclicCOOps != 4 {
		t.Fatalf("expected a causal cycle over 4 ops: %+v", rep)
	}
}

func TestFailedWritesHandling(t *testing.T) {
	b := &hb{}
	b.w(1, "x", 11, 0, 10)
	b.ops = append(b.ops, history.Op{Client: 1, Kind: history.Write, Key: "x", Value: 12, Call: 20, Return: 25, Err: true})
	// A later read may see either value: the failed write may or may not have happened.
	b.r(2, "x", 12, 7, 30, 40)
	if rep := check(b); !rep.Linearizability.Linearizable || rep.Causal.ThinAirReads != 0 {
		t.Fatalf("observed failed write mishandled: %+v %+v", rep.Linearizability, rep.Causal)
	}
}
