package experiment

import (
	"testing"
	"time"

	"github.com/satyaorz/flashsale/internal/httpapi"
	"github.com/satyaorz/flashsale/internal/sale"
)

func fixture() Run {
	p := Plan{Buyers: 2, Stock: 1, Pool: 1, Rounds: 2, Warmups: 1}
	r := Run{
		Format: Format, ID: "fixture", Started: time.Unix(100, 0).UTC(), Plan: p,
		Environment: Environment{Go: "go1.26", Platform: "test", CPUs: 1, Procs: 1, PostgreSQL: "17", MaxConnections: 10, SyncCommit: "on", Fsync: "on", Redis: "7"},
	}
	for i, slot := range p.Schedule() {
		item := sale.Sale{ID: saleID(r.ID, i), Strategy: slot.Strategy, Stock: 1, Version: 1}
		r.Trials = append(r.Trials, Trial{
			Slot: slot, Started: r.Started.Add(time.Duration(i) * time.Second), ElapsedNS: 1000,
			Samples: []Sample{
				{Buyer: buyerID(0), LatencyNS: 10, Status: 201, Result: sale.Result{Outcome: sale.Reserved, Ticket: 1}},
				{Buyer: buyerID(1), LatencyNS: 20, Status: 409, Result: sale.Result{Outcome: sale.SoldOut}},
			},
			Metrics:  httpapi.Metrics{Requests: 2, Peak: 2, Reserved: 1, SoldOut: 1},
			Database: Database{Acquires: 2, Waits: 1, WaitNS: 10},
			Ledger:   sale.Ledger{Sale: item, Receipts: []sale.Receipt{{Buyer: buyerID(0), Ticket: 1}}},
		})
	}
	return r
}

func TestCheckAgainstIndependentEvidence(t *testing.T) {
	r := fixture()
	if err := r.Check(); err != nil {
		t.Fatal(err)
	}
	tests := map[string]func(*Run){
		"version":              func(r *Run) { r.Format = "invalid" },
		"missing trial":        func(r *Run) { r.Trials = r.Trials[:3] },
		"warmup":               func(r *Run) { r.Trials[0].Round = 1 },
		"strategy":             func(r *Run) { r.Trials[3].Strategy = sale.Atomic },
		"wrong sale":           func(r *Run) { r.Trials[3].Ledger.Sale.ID = "x" },
		"duplicate buyer":      func(r *Run) { r.Trials[3].Samples[1].Buyer = buyerID(0) },
		"missing response":     func(r *Run) { r.Trials[3].Samples = r.Trials[3].Samples[:1] },
		"lost commit":          func(r *Run) { r.Trials[3].Samples[0].Status = 500 },
		"wrong ticket":         func(r *Run) { r.Trials[3].Samples[0].Ticket = 2 },
		"ghost receipt":        func(r *Run) { r.Trials[3].Ledger.Receipts[0].Buyer = "z" },
		"sold out with ticket": func(r *Run) { r.Trials[3].Samples[1].Ticket = 1 },
		"oversold": func(r *Run) {
			l := &r.Trials[3].Ledger
			l.Receipts = append(l.Receipts, sale.Receipt{Buyer: buyerID(1), Ticket: 2})
		},
		"timeout":             func(r *Run) { r.Trials[3].Samples[1].Error = "timeout" },
		"invalid latency":     func(r *Run) { r.Trials[3].Samples[1].LatencyNS = 2000 },
		"counter":             func(r *Run) { r.Trials[3].Metrics.Reserved = 2 },
		"cache failure":       func(r *Run) { r.Trials[3].Metrics.CacheFailures = 1 },
		"deadlock":            func(r *Run) { r.Trials[3].Metrics.Deadlocks++ },
		"database drift":      func(r *Run) { r.Trials[3].Database.DeadlocksAfter++ },
		"between bursts":      func(r *Run) { r.Trials[3].Database.DeadlocksBefore++; r.Trials[3].Database.DeadlocksAfter++ },
		"unexpected CAS":      func(r *Run) { r.Trials[3].Samples[0].Conflicts++ },
		"conflicts disagree":  func(r *Run) { r.Trials[4].Metrics.Conflicts++ },
		"missing acquisition": func(r *Run) { r.Trials[3].Database.Acquires-- },
	}
	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			bad := fixture()
			mutate(&bad)
			if bad.Check() == nil {
				t.Fatal("accepted altered evidence")
			}
		})
	}
}

func TestSchedule(t *testing.T) {
	p := Plan{Rounds: 6, Warmups: 1}
	seen := map[[3]sale.Strategy]bool{}
	current := p.Schedule()[3:]
	for i := 0; i < len(current); i += 3 {
		var order [3]sale.Strategy
		for j := range 3 {
			order[j] = current[i+j].Strategy
		}
		seen[order] = true
	}
	if len(seen) != 6 {
		t.Fatal(seen)
	}
	p = fixture().Plan
	for field := range 5 {
		bad := p
		switch field {
		case 0:
			bad.Buyers = 0
		case 1:
			bad.Stock = -1
		case 2:
			bad.Pool = 1001
		case 3:
			bad.Rounds = 0
		case 4:
			bad.Warmups = -1
		}
		if bad.Validate() == nil {
			t.Errorf("accepted %+v", bad)
		}
	}
}

func TestNearestRank(t *testing.T) {
	var v []int64
	for i := int64(500); i >= 1; i-- {
		v = append(v, i)
	}
	if got := latency(v); got != (Latency{500, 250, 475, 495, 500}) {
		t.Fatal(got)
	}
	if got := latency([]int64{9, 1, 2}); got != (Latency{3, 2, 9, 9, 9}) {
		t.Fatal(got)
	}
	if got := latency(nil); got != (Latency{}) {
		t.Fatal(got)
	}
	r := fixture()
	for _, trial := range r.Trials[:3] {
		trial.Samples[0].LatencyNS = 600
	}
	for _, s := range sale.Strategies() {
		got := Summarize(r.Trials, s)
		if got.Trials != 2 || got.All.N != 4 || got.All.P99 != 20 || got.Winners.P95 != 10 || got.Losers.N != 2 {
			t.Fatal(got)
		}
	}
}
