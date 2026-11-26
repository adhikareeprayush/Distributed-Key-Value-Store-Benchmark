// Package metrics provides the measurement primitives shared by nodes and the
// benchmark driver: a lock-free log-linear histogram and JSON snapshots.
package metrics

import (
	"math"
	"math/bits"
	"sort"
	"sync/atomic"
)

// subBits sets the precision: each power-of-two range is split into 2^subBits
// linear buckets, so any recorded value is reported within 1/128 (0.78%).
const (
	subBits    = 7
	subCount   = 1 << subBits
	maxExp     = 63
	numBuckets = subCount + (maxExp-subBits)*subCount
)

// Histogram records non-negative int64 samples (typically nanoseconds). It is
// safe for concurrent use; Record is wait-free apart from min/max CAS loops.
type Histogram struct {
	counts [numBuckets]atomic.Uint64
	n      atomic.Uint64
	sum    atomic.Int64
	min    atomic.Int64
	max    atomic.Int64
}

func NewHistogram() *Histogram {
	h := &Histogram{}
	h.min.Store(math.MaxInt64)
	return h
}

func bucketOf(v int64) int {
	if v < subCount {
		return int(v)
	}
	e := bits.Len64(uint64(v)) - 1 // v in [2^e, 2^(e+1))
	sub := int(v>>(e-subBits)) - subCount
	return subCount + (e-subBits)*subCount + sub
}

// bucketValue returns the midpoint of bucket i.
func bucketValue(i int) int64 {
	if i < subCount {
		return int64(i)
	}
	e := (i-subCount)/subCount + subBits
	sub := (i - subCount) % subCount
	low := int64(subCount+sub) << (e - subBits)
	width := int64(1) << (e - subBits)
	return low + width/2
}

func (h *Histogram) Record(v int64) {
	if v < 0 {
		v = 0
	}
	h.counts[bucketOf(v)].Add(1)
	h.n.Add(1)
	h.sum.Add(v)
	for {
		cur := h.min.Load()
		if v >= cur || h.min.CompareAndSwap(cur, v) {
			break
		}
	}
	for {
		cur := h.max.Load()
		if v <= cur || h.max.CompareAndSwap(cur, v) {
			break
		}
	}
}

// Reset clears all samples. Concurrent Records may be partially kept.
func (h *Histogram) Reset() {
	for i := range h.counts {
		h.counts[i].Store(0)
	}
	h.n.Store(0)
	h.sum.Store(0)
	h.min.Store(math.MaxInt64)
	h.max.Store(0)
}

// Snapshot is an immutable, mergeable, JSON-serialisable copy of a histogram.
type Snapshot struct {
	Count   uint64     `json:"count"`
	Sum     int64      `json:"sum"`
	Min     int64      `json:"min"`
	Max     int64      `json:"max"`
	Buckets [][2]int64 `json:"buckets"` // sparse [bucket midpoint value, count], ascending
}

func (h *Histogram) Snapshot() Snapshot {
	s := Snapshot{Count: h.n.Load(), Sum: h.sum.Load(), Max: h.max.Load()}
	if s.Count > 0 {
		s.Min = h.min.Load()
	}
	for i := range h.counts {
		if c := h.counts[i].Load(); c > 0 {
			s.Buckets = append(s.Buckets, [2]int64{bucketValue(i), int64(c)})
		}
	}
	return s
}

// Merge returns the combination of two snapshots.
func Merge(a, b Snapshot) Snapshot {
	out := Snapshot{Count: a.Count + b.Count, Sum: a.Sum + b.Sum, Max: max(a.Max, b.Max)}
	switch {
	case a.Count == 0:
		out.Min = b.Min
	case b.Count == 0:
		out.Min = a.Min
	default:
		out.Min = min(a.Min, b.Min)
	}
	m := make(map[int64]int64, len(a.Buckets)+len(b.Buckets))
	for _, bk := range a.Buckets {
		m[bk[0]] += bk[1]
	}
	for _, bk := range b.Buckets {
		m[bk[0]] += bk[1]
	}
	for v, c := range m {
		out.Buckets = append(out.Buckets, [2]int64{v, c})
	}
	sort.Slice(out.Buckets, func(i, j int) bool { return out.Buckets[i][0] < out.Buckets[j][0] })
	return out
}

func (s Snapshot) Mean() float64 {
	if s.Count == 0 {
		return 0
	}
	return float64(s.Sum) / float64(s.Count)
}

// Quantile returns the q-quantile (0..1) using the nearest-rank method on
// bucket midpoints, clamped to the exact recorded min and max.
func (s Snapshot) Quantile(q float64) int64 {
	if s.Count == 0 {
		return 0
	}
	rank := uint64(math.Ceil(q * float64(s.Count)))
	if rank < 1 {
		rank = 1
	}
	var seen uint64
	for _, bk := range s.Buckets {
		seen += uint64(bk[1])
		if seen >= rank {
			return min(max(bk[0], s.Min), s.Max)
		}
	}
	return s.Max
}

// Summary is the compact form written into result files.
type Summary struct {
	Count uint64  `json:"count"`
	Mean  float64 `json:"mean"`
	Min   int64   `json:"min"`
	P50   int64   `json:"p50"`
	P90   int64   `json:"p90"`
	P95   int64   `json:"p95"`
	P99   int64   `json:"p99"`
	P999  int64   `json:"p999"`
	Max   int64   `json:"max"`
}

func (s Snapshot) Summary() Summary {
	return Summary{
		Count: s.Count, Mean: s.Mean(), Min: s.Min,
		P50: s.Quantile(0.50), P90: s.Quantile(0.90), P95: s.Quantile(0.95),
		P99: s.Quantile(0.99), P999: s.Quantile(0.999), Max: s.Max,
	}
}
