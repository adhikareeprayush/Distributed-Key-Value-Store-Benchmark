package verify

import (
	"fmt"
	"sort"

	"github.com/adhikareeprayush/kv-store/internal/history"
	"github.com/adhikareeprayush/kv-store/internal/hlc"
)

// CausalReport counts reads that violate causal consistency.
//
// The causal order co is the transitive closure of session order (so) and
// read-from (wr). For a read r of key x that returned write w1:
//
//	ThinAirRead      r returned a value no write produced
//	WriteCOInitRead  r returned "absent" although some write to x is co-before r
//	WriteCORead      some write w2 to x satisfies w1 co w2 co r
//	CyclicCO         so ∪ wr has a cycle (counted in ops)
//
// These four patterns characterise causal consistency (CC) for differentiated
// histories (Bouajjani et al., POPL 2017). CausalStale additionally flags r if
// a write to x co-before r has a newer version than the one returned — the
// read is not the last-writer-wins result of its causal past, which causal+
// (causal convergence) forbids. Under blind writes CausalStale is the check
// that exposes the classic "saw the reply but not the post" anomaly.
type CausalReport struct {
	CheckedReads    int      `json:"checked_reads"`
	CyclicCOOps     int      `json:"cyclic_co_ops"`
	ThinAirReads    int      `json:"thin_air_reads"`
	WriteCOInitRead int      `json:"write_co_init_read"`
	WriteCORead     int      `json:"write_co_read"`
	CausalStale     int      `json:"causal_stale"`
	Violations      int      `json:"violations"` // reads with at least one violation
	ViolationRate   float64  `json:"violation_rate"`
	Examples        []string `json:"examples,omitempty"`
}

type keyWrites struct {
	pos       []int32         // positions in the session, ascending
	ops       []int           // op indexes
	prefixMax []hlc.Timestamp // newest version among ops[0..i]
}

func checkCausal(h *prepared) CausalReport {
	var rep CausalReport
	n, S := len(h.ops), h.nSess

	// Read-from edges.
	wrSrc := make([]int, n)
	readersOf := make(map[int][]int)
	for i, op := range h.ops {
		wrSrc[i] = -1
		if op.Kind != history.Read || op.Value == 0 {
			continue
		}
		if w, ok := h.writeOf[op.Value]; ok && h.ops[w].Key == op.Key {
			wrSrc[i] = w
			readersOf[w] = append(readersOf[w], i)
		}
	}

	// Topological order of so ∪ wr (Kahn).
	indeg := make([]int, n)
	for i := range h.ops {
		if h.posInS[i] > 0 {
			indeg[i]++
		}
		if wrSrc[i] >= 0 {
			indeg[i]++
		}
	}
	queue := make([]int, 0, n)
	for i := range indeg {
		if indeg[i] == 0 {
			queue = append(queue, i)
		}
	}
	order := make([]int, 0, n)
	for len(queue) > 0 {
		i := queue[len(queue)-1]
		queue = queue[:len(queue)-1]
		order = append(order, i)
		sess := h.sessions[h.ops[i].Client]
		if p := int(h.posInS[i]) + 1; p < len(sess) {
			if indeg[sess[p]]--; indeg[sess[p]] == 0 {
				queue = append(queue, sess[p])
			}
		}
		for _, r := range readersOf[i] {
			if indeg[r]--; indeg[r] == 0 {
				queue = append(queue, r)
			}
		}
	}
	rep.CyclicCOOps = n - len(order)

	// Vector clocks over sessions: vc[i*S+s] = number of session-s ops co-before
	// or equal to op i. w co r  <=>  vc[r][sess(w)] > pos(w).
	vc := make([]int32, n*S)
	done := make([]bool, n)
	for _, i := range order {
		row := vc[i*S : (i+1)*S]
		if h.posInS[i] > 0 {
			prev := h.sessions[h.ops[i].Client][h.posInS[i]-1]
			copy(row, vc[prev*S:(prev+1)*S])
		}
		if w := wrSrc[i]; w >= 0 {
			for s, v := range vc[w*S : (w+1)*S] {
				row[s] = max(row[s], v)
			}
		}
		row[h.sessIdx[i]] = h.posInS[i] + 1
		done[i] = true
	}

	// Writes per (key, session) in program order with prefix-max versions.
	byKey := map[string]map[int32]*keyWrites{}
	for s := range h.sessions {
		for _, i := range h.sessions[s] {
			op := h.ops[i]
			if op.Kind != history.Write {
				continue
			}
			m := byKey[op.Key]
			if m == nil {
				m = map[int32]*keyWrites{}
				byKey[op.Key] = m
			}
			d := h.sessIdx[i]
			kw := m[d]
			if kw == nil {
				kw = &keyWrites{}
				m[d] = kw
			}
			pm := op.Version
			if k := len(kw.prefixMax); k > 0 {
				pm = hlc.Max(pm, kw.prefixMax[k-1])
			}
			kw.pos = append(kw.pos, h.posInS[i])
			kw.ops = append(kw.ops, i)
			kw.prefixMax = append(kw.prefixMax, pm)
		}
	}

	example := func(format string, args ...any) {
		if len(rep.Examples) < 5 {
			rep.Examples = append(rep.Examples, fmt.Sprintf(format, args...))
		}
	}

	for i, op := range h.ops {
		if op.Kind != history.Read || !done[i] {
			continue
		}
		rep.CheckedReads++
		bad := false
		if op.Value != 0 && wrSrc[i] < 0 {
			rep.ThinAirReads++
			example("thin-air read: client %d read %s=%d (never written)", op.Client, op.Key, op.Value)
			bad = true
		}
		observed := op.Version
		if w := wrSrc[i]; w >= 0 && !h.ops[w].Version.IsZero() {
			observed = h.ops[w].Version
		}
		row := vc[i*S : (i+1)*S]
		for d, kw := range byKey[op.Key] {
			// Last write by session d to this key that is co-before the read.
			k := sort.Search(len(kw.pos), func(j int) bool { return kw.pos[j] >= row[d] }) - 1
			if k < 0 {
				continue
			}
			if op.Value == 0 {
				rep.WriteCOInitRead++
				example("init read: client %d read %s=absent after write %d in its causal past", op.Client, op.Key, h.ops[kw.ops[k]].Value)
				bad = true
				break
			}
			if kw.prefixMax[k].After(observed) {
				rep.CausalStale++
				example("causal-stale read: client %d read %s version %v, causal past holds %v", op.Client, op.Key, observed, kw.prefixMax[k])
				bad = true
			}
			if w1 := wrSrc[i]; w1 >= 0 && kw.ops[k] != w1 {
				w2 := kw.ops[k]
				if done[w2] && vc[w2*S+int(h.sessIdx[w1])] > h.posInS[w1] {
					rep.WriteCORead++
					example("write-co-read: client %d read %s=%d, overwritten in its causal past by %d", op.Client, op.Key, op.Value, h.ops[w2].Value)
					bad = true
				}
			}
		}
		if bad {
			rep.Violations++
		}
	}
	if rep.CheckedReads > 0 {
		rep.ViolationRate = float64(rep.Violations) / float64(rep.CheckedReads)
	}
	return rep
}
