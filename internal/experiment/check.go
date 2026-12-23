package experiment

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/satyaorz/flashsale/internal/sale"
)

// Check replays all accounting from the raw records, warm-ups included. It
// rejects incomplete or failed runs instead of computing flattering partials.
func (r *Run) Check() error {
	if r.Format != Format || !sale.ValidID(r.ID) || r.Started.IsZero() {
		return errors.New("invalid run header or format")
	}
	p, e := r.Plan, r.Environment
	if err := p.Validate(); err != nil {
		return err
	}
	if e.Go == "" || e.Platform == "" || e.CPUs <= 0 || e.Procs <= 0 || e.PostgreSQL == "" || e.MaxConnections < p.Pool ||
		e.SyncCommit == "" || e.Fsync == "" || e.Redis == "" {
		return errors.New("incomplete environment")
	}
	schedule := p.Schedule()
	if len(r.Trials) > len(schedule) {
		return fmt.Errorf("got %d trials, expected %d", len(r.Trials), len(schedule))
	}
	previous := r.Started
	for i, t := range r.Trials {
		if t.Slot != schedule[i] || t.Ledger.Sale.ID != saleID(r.ID, i) || t.Started.Before(previous) {
			return fmt.Errorf("trial %d: unexpected strategy, round, sale ID or start time", i+1)
		}
		if i > 0 && t.Database.DeadlocksBefore != r.Trials[i-1].Database.DeadlocksAfter {
			return fmt.Errorf("trial %d: database deadlock counter changed between bursts", i+1)
		}
		previous = t.Started
		if err := t.check(p); err != nil {
			return fmt.Errorf("trial %d (%s, round %d): %w", i+1, t.Strategy, t.Round, err)
		}
	}
	if len(r.Trials) < len(schedule) {
		return fmt.Errorf("incomplete run: got %d trials, expected %d", len(r.Trials), len(schedule))
	}
	return nil
}

func (t Trial) check(p Plan) error {
	if t.Ledger.Sale.Strategy != t.Strategy || t.Ledger.Sale.Stock != p.Stock {
		return errors.New("sale differs from plan")
	}
	a := t.Ledger.Audit()
	if !a.OK {
		return fmt.Errorf("ledger failed (%d oversold): %v", a.Oversold, a.Violations)
	}
	expected := min(p.Stock, p.Buyers)
	m, db := t.Metrics, t.Database
	if m.Deadlocks != 0 || db.DeadlocksBefore < 0 || db.DeadlocksAfter != db.DeadlocksBefore {
		return fmt.Errorf("deadlocks: %d SQLSTATE 40P01, database counter %d to %d", m.Deadlocks, db.DeadlocksBefore, db.DeadlocksAfter)
	}
	if m.Failed != 0 || a.Issued != expected || len(t.Samples) != p.Buyers {
		return fmt.Errorf("%d failed requests, snapshot has %d/%d expected receipts and %d/%d samples", m.Failed, a.Issued, expected, len(t.Samples), p.Buyers)
	}
	if m.Requests != int64(p.Buyers) || m.CacheFailures != 0 || m.Replayed != 0 ||
		m.Peak < 1 || m.Peak > m.Requests || m.Reserved != int64(expected) || m.SoldOut != int64(p.Buyers-expected) {
		return fmt.Errorf("unexpected server counters: %+v", m)
	}
	if db.Acquires != m.Requests || db.Waits < 0 || db.Waits > db.Acquires || db.WaitNS < 0 {
		return fmt.Errorf("unexpected pool counters: %+v", db)
	}

	tickets := make(map[string]int, expected)
	for _, r := range t.Ledger.Receipts {
		tickets[r.Buyer] = r.Ticket
	}
	var conflicts int64
	for i, s := range t.Samples {
		if s.Buyer != buyerID(i) || s.Error != "" || s.DispatchNS < 0 || s.LatencyNS <= s.DispatchNS || s.LatencyNS > t.ElapsedNS {
			return fmt.Errorf("invalid sample %d: %+v", i+1, s)
		}
		if s.Conflicts < 0 || s.Conflicts > expected || (t.Strategy != sale.Optimistic && s.Conflicts != 0) {
			return fmt.Errorf("invalid conflict count for %s", s.Buyer)
		}
		conflicts += int64(s.Conflicts)
		ticket, won := tickets[s.Buyer]
		if won {
			if s.Status != http.StatusCreated || s.Outcome != sale.Reserved || s.Ticket != ticket {
				return fmt.Errorf("receipt mismatch for %s, ledger ticket %d, response %+v", s.Buyer, ticket, s)
			}
			delete(tickets, s.Buyer)
		} else if s.Status != http.StatusConflict || s.Outcome != sale.SoldOut || s.Ticket != 0 {
			return fmt.Errorf("expected sold-out response for %s, got %+v", s.Buyer, s)
		}
	}
	if len(tickets) > 0 {
		return fmt.Errorf("%d receipts have no matching request", len(tickets))
	}
	if conflicts != m.Conflicts {
		return fmt.Errorf("client counted %d conflicts, server counted %d", conflicts, m.Conflicts)
	}
	return nil
}
