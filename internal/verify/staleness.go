package verify

import (
	"sort"

	"github.com/adhikareeprayush/kv-store/internal/history"
	"github.com/adhikareeprayush/kv-store/internal/hlc"
	"github.com/adhikareeprayush/kv-store/internal/metrics"
)

// StalenessReport measures recency in real time. A read r of key x is stale if
// some write to x with a newer version had completed (returned to its client)
// before r was invoked. For a stale read:
//
//	k-staleness  how many such newer writes it missed (versions behind)
//	t-staleness  how long the oldest of them had been complete when r started
//
// These follow Bailis et al.'s probabilistically bounded staleness (PBS,
// VLDB 2012) and Golab et al.'s Δ-atomicity. Neither mode promises recency, so
// stale reads are expected in both; they show what causal consistency does not buy.
type StalenessReport struct {
	EligibleReads int              `json:"eligible_reads"` // reads preceded by at least one completed write
	StaleReads    int              `json:"stale_reads"`
	StaleRate     float64          `json:"stale_rate"`
	K             metrics.Summary  `json:"k_staleness"`
	TNanos        metrics.Summary  `json:"t_staleness_ns"`
	THist         metrics.Snapshot `json:"t_staleness_hist"`
}

// maxScan bounds the backward scan used to compute k and t for one stale read.
const maxScan = 4096

func checkStaleness(h *prepared) StalenessReport {
	type w struct {
		ret int64
		ver hlc.Timestamp
	}
	writes := map[string][]w{}
	for _, op := range h.ops {
		if op.Kind == history.Write && !op.Err && !op.Version.IsZero() {
			writes[op.Key] = append(writes[op.Key], w{op.Return, op.Version})
		}
	}
	prefix := map[string][]hlc.Timestamp{}
	for k, ws := range writes {
		sort.Slice(ws, func(i, j int) bool { return ws[i].ret < ws[j].ret })
		pm := make([]hlc.Timestamp, len(ws))
		for i, x := range ws {
			pm[i] = x.ver
			if i > 0 {
				pm[i] = hlc.Max(pm[i], pm[i-1])
			}
		}
		prefix[k] = pm
	}

	var rep StalenessReport
	kh, th := metrics.NewHistogram(), metrics.NewHistogram()
	for _, op := range h.ops {
		if op.Kind != history.Read {
			continue
		}
		ws := writes[op.Key]
		n := sort.Search(len(ws), func(i int) bool { return ws[i].ret >= op.Call })
		if n == 0 {
			continue
		}
		rep.EligibleReads++
		if !prefix[op.Key][n-1].After(op.Version) {
			continue
		}
		rep.StaleReads++
		k, oldest := 0, op.Call
		for i := n - 1; i >= 0 && i >= n-maxScan; i-- {
			if ws[i].ver.After(op.Version) {
				k++
				oldest = ws[i].ret
			}
		}
		kh.Record(int64(k))
		th.Record(op.Call - oldest)
	}
	if rep.EligibleReads > 0 {
		rep.StaleRate = float64(rep.StaleReads) / float64(rep.EligibleReads)
	}
	rep.K = kh.Snapshot().Summary()
	rep.THist = th.Snapshot()
	rep.TNanos = rep.THist.Summary()
	return rep
}
