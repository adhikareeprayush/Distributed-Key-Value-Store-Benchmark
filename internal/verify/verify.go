// Package verify checks a recorded history against the guarantees each mode
// claims, so that every benchmark run carries evidence about its consistency:
//
//   - Linearizability per key (Porcupine; Herlihy & Wing). Strong mode must pass.
//   - Causal consistency. Two checks over the causal order co = (so ∪ wr)+:
//     the bad patterns of Bouajjani et al. (POPL 2017) for CC, which hold for
//     any arbitration, and "CausalStale": a read returning a version older
//     than a same-key write in its causal past. The second is causal+
//     (causal convergence) with the store's actual last-writer-wins order.
//     Causal and strong modes must pass both.
//   - Session guarantees (Terry et al. 1994): read-your-writes, monotonic reads.
//   - Staleness (Bailis et al.'s PBS; Golab et al.): a read is stale if a newer
//     version had completed before the read started; reports k- and t-staleness.
//
// Histories must be differentiated (every write stores a unique value id) and
// sessions sequential; bench produces such histories.
package verify

import (
	"sort"

	"github.com/adhikareeprayush/kv-store/internal/history"
)

// Report bundles every check for one history.
type Report struct {
	Ops             int             `json:"ops"`
	Truncated       bool            `json:"truncated"`
	Reads           int             `json:"reads"`
	Writes          int             `json:"writes"`
	Sessions        int             `json:"sessions"`
	Linearizability *LinReport      `json:"linearizability,omitempty"`
	Causal          CausalReport    `json:"causal"`
	Session         SessionReport   `json:"session"`
	Staleness       StalenessReport `json:"staleness"`
}

type Options struct {
	// Linearizability enables the (potentially expensive) Porcupine check.
	Linearizability bool
	LinOptions      LinOptions
	// Truncated marks a history whose recording stopped early. Reads that
	// observed an unrecorded write are then skipped instead of being reported as
	// thin-air reads. Dropping operations only removes constraints, so every
	// violation reported on a truncated history is also a real violation.
	Truncated bool
}

func Check(ops []history.Op, opt Options) Report {
	if opt.Truncated {
		ops = dropUnknownReads(ops)
	}
	h := prepare(ops)
	r := Report{Ops: len(h.ops), Sessions: len(h.sessions), Truncated: opt.Truncated}
	for _, op := range h.ops {
		if op.Kind == history.Read {
			r.Reads++
		} else {
			r.Writes++
		}
	}
	r.Causal = checkCausal(h)
	r.Session = checkSessions(h)
	r.Staleness = checkStaleness(h)
	if opt.Linearizability {
		lr := CheckLinearizability(ops, opt.LinOptions)
		r.Linearizability = &lr
	}
	return r
}

func dropUnknownReads(ops []history.Op) []history.Op {
	written := map[int64]bool{}
	for _, op := range ops {
		if op.Kind == history.Write {
			written[op.Value] = true
		}
	}
	out := make([]history.Op, 0, len(ops))
	for _, op := range ops {
		if op.Kind == history.Read && op.Value != 0 && !written[op.Value] {
			continue
		}
		out = append(out, op)
	}
	return out
}

// prepared is a history normalised for the causal and session checks:
// failed reads are dropped (they observed nothing) and failed writes are kept
// only if some read observed their value (then they took effect).
type prepared struct {
	ops      []history.Op
	sessions map[int32][]int // session -> op indexes in program order
	sessIdx  []int32         // op -> dense session number
	posInS   []int32         // op -> position within its session
	nSess    int
	writeOf  map[int64]int // value id -> op index of the write
}

func prepare(raw []history.Op) *prepared {
	observed := map[int64]bool{}
	for _, op := range raw {
		if op.Kind == history.Read && !op.Err && op.Value != 0 {
			observed[op.Value] = true
		}
	}
	h := &prepared{sessions: map[int32][]int{}, writeOf: map[int64]int{}}
	for _, op := range raw {
		if op.Err && (op.Kind == history.Read || !observed[op.Value]) {
			continue
		}
		h.ops = append(h.ops, op)
	}
	// Program order within a session is invocation order (sessions are sequential).
	sort.SliceStable(h.ops, func(i, j int) bool {
		if h.ops[i].Client != h.ops[j].Client {
			return h.ops[i].Client < h.ops[j].Client
		}
		return h.ops[i].Call < h.ops[j].Call
	})
	h.sessIdx = make([]int32, len(h.ops))
	h.posInS = make([]int32, len(h.ops))
	dense := map[int32]int32{}
	for i, op := range h.ops {
		d, ok := dense[op.Client]
		if !ok {
			d = int32(len(dense))
			dense[op.Client] = d
		}
		h.sessIdx[i] = d
		h.posInS[i] = int32(len(h.sessions[op.Client]))
		h.sessions[op.Client] = append(h.sessions[op.Client], i)
		if op.Kind == history.Write {
			h.writeOf[op.Value] = i
		}
	}
	h.nSess = len(dense)
	return h
}
