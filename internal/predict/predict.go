// Package predict computes, from a recorded history and the one-way delay
// matrix alone, which update deliveries can overtake a causal dependency.
//
// Consider a write w issued at replica j by a client whose causal context
// holds version v from a third replica i (the client read v, or something that
// depends on it, before writing). w is created at t_w and reaches replica m
// at t_w + d(j,m); v was created at t_v and reaches m directly at
// t_v + d(i,m). The delivery of w at m overtakes v, so a causal store must
// hold w in its buffer, exactly when
//
//	t_v + d(i,m) > t_w + d(j,m)    for some i ∉ {j, m}.
//
// Since t_w ≥ t_v + d(i,j) (v had to reach j first), this is impossible unless
// d(i,m) > d(i,j) + d(j,m): only delay matrices that violate the triangle
// inequality make dependency waiting (and, in an eventually consistent store,
// the classic causal anomaly) possible. How often it happens then depends on
// how fresh the client's dependencies are, which the history records.
//
// Replay counts deliveries that satisfy this condition. A causal buffer
// holds more than that: it delivers each origin's updates in order, so an
// update queued behind a held one waits too (head-of-line blocking), and a
// dependency can itself be held. Held replays the buffer's rules — per-origin
// FIFO, release once every dependency has been released — with the emulated
// link delays, and is the prediction to compare with the measured share of
// buffered updates.
//
// Both use HLC wall times as creation times, which is valid on a single-host
// testbed where every replica reads the same physical clock, and neither has a
// fitted parameter. Batching and processing delays are ignored; they are equal
// on both paths to first order.
package predict

import (
	"sort"
	"time"

	"github.com/adhikareeprayush/kv-store/internal/history"
	"github.com/adhikareeprayush/kv-store/internal/hlc"
)

// Delay returns the one-way delay between replicas a and b (1-based ids).
type Delay func(a, b uint32) time.Duration

// Report counts update deliveries (one per write and destination replica).
type Report struct {
	Deliveries int     `json:"deliveries"`
	Overtaking int     `json:"overtaking"` // deliveries that arrive before one of their dependencies
	Fraction   float64 `json:"fraction"`   // Overtaking / Deliveries
	Held       int     `json:"held"`       // deliveries a causal buffer would hold (FIFO + transitive)
	HeldFrac   float64 `json:"held_fraction"`
	// Possible counts deliveries on (origin, destination) pairs that violate the
	// triangle inequality through some third replica: the most that can ever
	// overtake, given this run's mix of writes per origin (the ceiling).
	Possible     int     `json:"possible"`
	PossibleFrac float64 `json:"possible_fraction"`
	// SessionWaits and SessionWaitNs predict how often, and for how long in
	// total, a replica must hold a client request until it has applied the
	// client's causal context (clients that arrive from another replica).
	SessionWaits  int   `json:"session_waits"`
	SessionWaitNs int64 `json:"session_wait_ns"`
}

// TIVPairFraction is the share of ordered (origin j, destination m) pairs for
// which some third replica i violates the triangle inequality,
// d(i,m) > d(i,j) + d(j,m). It bounds the overtaking fraction from above when
// every replica issues the same number of writes.
func TIVPairFraction(n int, d Delay) float64 {
	pairs, bad := 0, 0
	for j := uint32(1); j <= uint32(n); j++ {
		for m := uint32(1); m <= uint32(n); m++ {
			if m == j {
				continue
			}
			pairs++
			for i := uint32(1); i <= uint32(n); i++ {
				if i != j && i != m && d(i, m) > d(i, j)+d(j, m) {
					bad++
					break
				}
			}
		}
	}
	if pairs == 0 {
		return 0
	}
	return float64(bad) / float64(pairs)
}

type update struct {
	ts     hlc.Timestamp
	deps   []hlc.Timestamp // the writer's causal context: newest version seen per origin
	counts bool            // issued by a measured (non-loader) session
}

// Replay predicts, for every successful non-loader write in ops, whether its
// delivery at each other replica overtakes a dependency and whether a causal
// buffer would hold it, and for every request how long the serving replica
// must wait for the client's causal context. t0 is the wall-clock time (Unix
// ns) that the history's Call times are relative to. Loader sessions (client
// id ≥ loaderBase) contribute context and FIFO order but are not counted,
// matching replica metrics that are reset after the load phase.
func Replay(ops []history.Op, n int, d Delay, loaderBase int32, t0 int64) Report {
	byClient := map[int32][]history.Op{}
	for _, op := range ops {
		if op.Err {
			continue
		}
		byClient[op.Client] = append(byClient[op.Client], op)
	}
	var ups []update
	for c, sess := range byClient {
		sort.Slice(sess, func(a, b int) bool { return sess[a].Call < sess[b].Call })
		ctx := make(map[uint32]hlc.Timestamp, n)
		for _, op := range sess {
			if op.Kind == history.Write && !op.Version.IsZero() {
				u := update{ts: op.Version, counts: c < loaderBase}
				for _, v := range ctx {
					u.deps = append(u.deps, v)
				}
				ups = append(ups, u)
			}
			if v := op.Version; !v.IsZero() && v.After(ctx[v.Node]) {
				ctx[v.Node] = v
			}
		}
	}
	// Dependencies are older than the writes that carry them, so one pass in
	// version order sees every dependency's release time before it is needed.
	sort.Slice(ups, func(a, b int) bool { return ups[b].ts.After(ups[a].ts) })

	release := make(map[hlc.Timestamp][]int64, len(ups)) // per destination (index m-1)
	last := make([][]int64, n+1)                         // last[j][m-1]: release of j's previous update at m
	for j := range last {
		last[j] = make([]int64, n)
	}
	possible := make([][]bool, n+1) // possible[j][m]: pair j→m violates the triangle inequality
	for j := 1; j <= n; j++ {
		possible[j] = make([]bool, n+1)
		for m := 1; m <= n; m++ {
			for i := 1; i <= n; i++ {
				if i != j && i != m && j != m && d(uint32(i), uint32(m)) > d(uint32(i), uint32(j))+d(uint32(j), uint32(m)) {
					possible[j][m] = true
				}
			}
		}
	}
	var rep Report
	for _, u := range ups {
		j := u.ts.Node
		if j < 1 || int(j) > n {
			continue
		}
		rel := make([]int64, n)
		for m := uint32(1); m <= uint32(n); m++ {
			if m == j {
				continue
			}
			arrive := u.ts.WallTime + int64(d(j, m))
			direct, ready := int64(0), max(arrive, last[j][m-1])
			for _, v := range u.deps {
				i := v.Node
				if i == j || i == m {
					continue // own origin: FIFO; destination: already local
				}
				at := v.WallTime + int64(d(i, m))
				direct = max(direct, at)
				if r, ok := release[v]; ok {
					at = max(at, r[m-1])
				}
				ready = max(ready, at)
			}
			rel[m-1] = ready
			last[j][m-1] = ready
			if u.counts {
				rep.Deliveries++
				if possible[j][m] {
					rep.Possible++
				}
				if direct > arrive {
					rep.Overtaking++
				}
				if ready > arrive {
					rep.Held++
				}
			}
		}
		release[u.ts] = rel
	}
	// Session waits: a request served at b waits until b has released every
	// entry of the client's context from another origin.
	releaseAt := func(v hlc.Timestamp, b uint32) int64 {
		if r, ok := release[v]; ok {
			return r[b-1]
		}
		return v.WallTime + int64(d(v.Node, b)) // not replayed (e.g. loader write): direct arrival
	}
	for c, sess := range byClient {
		if c >= loaderBase {
			continue
		}
		ctx := make(map[uint32]hlc.Timestamp, n)
		for _, op := range sess {
			if b := op.Node; b >= 1 && int(b) <= n {
				ready := int64(0)
				for i, v := range ctx {
					if i != b {
						ready = max(ready, releaseAt(v, b))
					}
				}
				if w := ready - (t0 + op.Call); w > 0 {
					rep.SessionWaits++
					rep.SessionWaitNs += w
				}
			}
			if v := op.Version; !v.IsZero() && v.After(ctx[v.Node]) {
				ctx[v.Node] = v
			}
		}
	}
	if rep.Deliveries > 0 {
		rep.Fraction = float64(rep.Overtaking) / float64(rep.Deliveries)
		rep.HeldFrac = float64(rep.Held) / float64(rep.Deliveries)
		rep.PossibleFrac = float64(rep.Possible) / float64(rep.Deliveries)
	}
	return rep
}
