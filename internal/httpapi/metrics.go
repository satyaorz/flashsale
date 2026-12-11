package httpapi

import "sync/atomic"

type counters struct {
	requests, active, peak              atomic.Int64
	reserved, replayed, soldOut, failed atomic.Int64
	conflicts, deadlocks                atomic.Int64
}

func (c *counters) enter() {
	c.requests.Add(1)
	n := c.active.Add(1)
	for peak := c.peak.Load(); peak < n; peak = c.peak.Load() {
		if c.peak.CompareAndSwap(peak, n) {
			break
		}
	}
}

// Metrics are process-local counters for reservation requests. CacheFailures
// counts failed snapshot operations across all endpoints using this cache.
type Metrics struct {
	Requests      int64  `json:"requests"`
	Peak          int64  `json:"peak_handlers"`
	Reserved      int64  `json:"reserved"`
	Replayed      int64  `json:"replayed"`
	SoldOut       int64  `json:"sold_out"`
	Failed        int64  `json:"failed"`
	Conflicts     int64  `json:"version_conflicts"`
	Deadlocks     int64  `json:"deadlocks"`
	CacheFailures uint64 `json:"cache_failures"`
}

func (a *API) Metrics() Metrics {
	c := &a.counters
	return Metrics{
		Requests: c.requests.Load(), Peak: c.peak.Load(), Reserved: c.reserved.Load(),
		Replayed: c.replayed.Load(), SoldOut: c.soldOut.Load(), Failed: c.failed.Load(),
		Conflicts: c.conflicts.Load(), Deadlocks: c.deadlocks.Load(), CacheFailures: a.svc.Cache.Failures(),
	}
}
