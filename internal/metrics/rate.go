package metrics

import "time"

// RateTracker derives per-instance msgs/sec by diffing successive message totals.
// It is not safe for concurrent use; call Compute from a single goroutine.
type RateTracker struct {
	prevTotals map[string]int64
	prevTime   time.Time
	hasPrev    bool
}

func NewRateTracker() *RateTracker {
	return &RateTracker{prevTotals: map[string]int64{}}
}

// Compute returns msgs/sec for each id given current cumulative message totals.
func (r *RateTracker) Compute(now time.Time, totals map[string]int64) map[string]float64 {
	out := make(map[string]float64, len(totals))
	dt := now.Sub(r.prevTime).Seconds()
	for id, total := range totals {
		if r.hasPrev && dt > 0 {
			if prev, ok := r.prevTotals[id]; ok {
				out[id] = float64(total-prev) / dt
			} else {
				out[id] = 0
			}
		} else {
			out[id] = 0
		}
	}
	r.prevTotals = totals
	r.prevTime = now
	r.hasPrev = true
	return out
}
