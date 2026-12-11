package predict

import (
	"testing"
	"time"

	"github.com/adhikareeprayush/kv-store/internal/history"
	"github.com/adhikareeprayush/kv-store/internal/hlc"
)

const ms = int64(time.Millisecond)

// slow13 is the E2 topology: links 1–2 and 2–3 take 10 ms, link 1–3 k×10 ms.
func slow13(k float64) Delay {
	return func(a, b uint32) time.Duration {
		if (a == 1 && b == 3) || (a == 3 && b == 1) {
			return time.Duration(k * float64(10*time.Millisecond))
		}
		return 10 * time.Millisecond
	}
}

func TestTIVPairFraction(t *testing.T) {
	for _, tc := range []struct {
		k    float64
		want float64
	}{{1, 0}, {2, 0}, {2.25, 1.0 / 3}, {6, 1.0 / 3}} {
		if got := TIVPairFraction(3, slow13(tc.k)); got != tc.want {
			t.Errorf("k=%g: got %g, want %g", tc.k, got, tc.want)
		}
	}
}

// A client at replica 2 reads v (written at replica 3 at t=0, visible at
// replica 2 from t=10 ms) and writes w at t=age. w overtakes v at replica 1
// iff age < d13 - d12 = (k-1)·10 ms.
func TestOvertakingMatchesTriangleCondition(t *testing.T) {
	hist := func(age int64) []history.Op {
		v := hlc.Timestamp{WallTime: 1000 * ms, Node: 3}
		w := hlc.Timestamp{WallTime: 1000*ms + age, Node: 2}
		return []history.Op{
			{Client: 9, Kind: history.Write, Key: "x", Value: 1, Version: v, Call: 0, Return: 1},
			{Client: 1, Kind: history.Read, Key: "x", Value: 1, Version: v, Node: 2, Call: 10, Return: 11},
			{Client: 1, Kind: history.Write, Key: "y", Value: 2, Version: w, Node: 2, Call: 12, Return: 13},
		}
	}
	for _, tc := range []struct {
		k    float64
		age  int64
		want int
	}{
		{2, 10 * ms, 0},    // triangle holds: never
		{3, 15 * ms, 1},    // 15 < 20: w reaches 1 before v
		{3, 25 * ms, 0},    // 25 > 20: v is already there
		{2.25, 11 * ms, 1}, // just above the threshold, with a fresh dependency
		{2.25, 13 * ms, 0}, // ... but not with a 13 ms-old one
	} {
		// Client 9 acts as the loader (excluded from the count).
		rep := Replay(hist(tc.age), 3, slow13(tc.k), 9, 0)
		// For k > 2 both deliveries of w are on violating pairs (2→1 via 3, 2→3 via 1).
		wantPossible := 0
		if tc.k > 2 {
			wantPossible = 2
		}
		if rep.Deliveries != 2 || rep.Overtaking != tc.want || rep.Held != tc.want || rep.Possible != wantPossible {
			t.Errorf("k=%g age=%dms: %+v, want %d overtaking/held of 2", tc.k, tc.age/ms, rep, tc.want)
		}
	}
}

// An update that does not overtake anything is still held when an earlier
// update from the same origin is held (per-origin FIFO).
func TestHeadOfLineBlocking(t *testing.T) {
	v := hlc.Timestamp{WallTime: 1000 * ms, Node: 3}
	w1 := hlc.Timestamp{WallTime: 1011 * ms, Node: 2} // depends on v: held at replica 1 until 1060
	w2 := hlc.Timestamp{WallTime: 1012 * ms, Node: 2} // no dependency, but behind w1
	ops := []history.Op{
		{Client: 9, Kind: history.Write, Key: "x", Value: 1, Version: v, Call: 0, Return: 1},
		{Client: 1, Kind: history.Read, Key: "x", Value: 1, Version: v, Node: 2, Call: 10, Return: 11},
		{Client: 1, Kind: history.Write, Key: "y", Value: 2, Version: w1, Node: 2, Call: 12, Return: 13},
		{Client: 2, Kind: history.Write, Key: "z", Value: 3, Version: w2, Node: 2, Call: 14, Return: 15},
	}
	rep := Replay(ops, 3, slow13(6), 9, 0)
	if rep.Deliveries != 4 || rep.Overtaking != 1 || rep.Held != 2 {
		t.Fatalf("%+v: want 4 deliveries, 1 overtaking, 2 held", rep)
	}
}

// A client writes at replica 1 and moves to replica 2: its next request waits
// until the write has arrived (10 ms after it was created), and only once.
func TestSessionWaitAfterMove(t *testing.T) {
	w := hlc.Timestamp{WallTime: 1000 * ms, Node: 1}
	ops := []history.Op{
		{Client: 1, Kind: history.Write, Key: "x", Value: 1, Version: w, Node: 1, Call: 999 * ms, Return: 1000 * ms},
		{Client: 1, Kind: history.Read, Key: "x", Value: 1, Version: w, Node: 2, Call: 1002 * ms, Return: 1010 * ms},
		{Client: 1, Kind: history.Read, Key: "x", Value: 1, Version: w, Node: 2, Call: 1011 * ms, Return: 1012 * ms},
	}
	rep := Replay(ops, 3, slow13(1), 9, 0)
	if rep.SessionWaits != 1 || rep.SessionWaitNs != 8*ms {
		t.Fatalf("%+v: want one wait of 8 ms", rep)
	}
}
