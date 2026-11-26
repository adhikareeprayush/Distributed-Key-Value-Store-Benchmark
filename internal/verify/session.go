package verify

import (
	"github.com/adhikareeprayush/kv-store/internal/history"
	"github.com/adhikareeprayush/kv-store/internal/hlc"
)

// SessionReport counts violations of two session guarantees (Terry et al.,
// PDIS 1994), judged on versions (the store's last-writer-wins order):
//
//	read-your-writes  a read of x returns a version older than the session's own
//	                  earlier write to x
//	monotonic reads   a read of x returns a version older than an earlier read of
//	                  x in the same session
//
// Eligible counts are reads to which the guarantee applies.
type SessionReport struct {
	RYWEligible   int     `json:"ryw_eligible"`
	RYWViolations int     `json:"ryw_violations"`
	RYWRate       float64 `json:"ryw_rate"`
	MREligible    int     `json:"mr_eligible"`
	MRViolations  int     `json:"mr_violations"`
	MRRate        float64 `json:"mr_rate"`
}

func checkSessions(h *prepared) SessionReport {
	var rep SessionReport
	for _, idxs := range h.sessions {
		lastWrite := map[string]hlc.Timestamp{}
		lastRead := map[string]hlc.Timestamp{}
		for _, i := range idxs {
			op := h.ops[i]
			if op.Kind == history.Write {
				if !op.Version.IsZero() {
					lastWrite[op.Key] = hlc.Max(lastWrite[op.Key], op.Version)
				}
				continue
			}
			if w, ok := lastWrite[op.Key]; ok {
				rep.RYWEligible++
				if op.Version.Before(w) {
					rep.RYWViolations++
				}
			}
			if r, ok := lastRead[op.Key]; ok {
				rep.MREligible++
				if op.Version.Before(r) {
					rep.MRViolations++
				}
			}
			lastRead[op.Key] = hlc.Max(lastRead[op.Key], op.Version)
		}
	}
	if rep.RYWEligible > 0 {
		rep.RYWRate = float64(rep.RYWViolations) / float64(rep.RYWEligible)
	}
	if rep.MREligible > 0 {
		rep.MRRate = float64(rep.MRViolations) / float64(rep.MREligible)
	}
	return rep
}
