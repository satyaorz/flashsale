package experiment

import (
	"slices"

	"github.com/satyaorz/flashsale/internal/sale"
)

type Latency struct {
	N   int   `json:"n"`
	P50 int64 `json:"p50_ns"`
	P95 int64 `json:"p95_ns"`
	P99 int64 `json:"p99_ns"`
	Max int64 `json:"max_ns"`
}

// Nearest rank, ceil(p*n/100), with 1-based ranks. Inputs are private scratch slices.
func latency(values []int64) Latency {
	n := len(values)
	if n == 0 {
		return Latency{}
	}
	slices.Sort(values)
	at := func(p int) int64 { return values[(p*n+99)/100-1] }
	return Latency{n, at(50), at(95), at(99), values[n-1]}
}

type Stats struct {
	Strategy  sale.Strategy `json:"strategy"`
	Trials    int           `json:"trials"`
	All       Latency       `json:"all"`
	Winners   Latency       `json:"reserved"`
	Losers    Latency       `json:"sold_out"`
	Oversold  int           `json:"oversold_units"`
	Conflicts int64         `json:"version_conflicts"`
	Deadlocks int64         `json:"deadlocks"`
	Waits     int64         `json:"pool_waits"`
	WaitNS    int64         `json:"pool_wait_ns"`
	Peak      int64         `json:"peak_handlers"`
}

// Summarize pools individual observations, never the percentiles of percentiles.
// Call Check first. The same routine works on one trial or a complete run.
func Summarize(trials []Trial, strategy sale.Strategy) Stats {
	st := Stats{Strategy: strategy}
	var all, winners, losers []int64
	for _, t := range trials {
		if t.Round <= 0 || t.Strategy != strategy {
			continue
		}
		st.Trials++
		st.Oversold += t.Ledger.Audit().Oversold
		st.Conflicts += t.Metrics.Conflicts
		st.Deadlocks += t.Metrics.Deadlocks
		st.Waits += t.Database.Waits
		st.WaitNS += t.Database.WaitNS
		st.Peak = max(st.Peak, t.Metrics.Peak)
		for _, s := range t.Samples {
			all = append(all, s.LatencyNS)
			if s.Outcome == sale.Reserved {
				winners = append(winners, s.LatencyNS)
			} else {
				losers = append(losers, s.LatencyNS)
			}
		}
	}
	st.All, st.Winners, st.Losers = latency(all), latency(winners), latency(losers)
	return st
}
