package postgres

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/satyaorz/flashsale/internal/sale"
)

func TestCanceledWaitLeavesNoTicket(t *testing.T) {
	s := testStore(t)
	ctx := t.Context()
	for _, strategy := range sale.Strategies() {
		t.Run(string(strategy), func(t *testing.T) {
			item := testSale(t, s, strategy, 1)
			blocker, err := s.DB.Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = blocker.Rollback(ctx) }()
			if _, err := blocker.Exec(ctx, "SELECT id FROM flashsale.sales WHERE id=$1 FOR UPDATE", item.ID); err != nil {
				t.Fatal(err)
			}
			wait, cancel := context.WithTimeout(ctx, 150*time.Millisecond)
			defer cancel()
			_, state, err := s.Reserve(wait, item.ID, "waiting")
			if state != nil || !errors.Is(err, context.DeadlineExceeded) {
				t.Fatalf("expected canceled lock wait, got %v, %v", state, err)
			}
			if err := blocker.Rollback(ctx); err != nil {
				t.Fatal(err)
			}
			if l, err := s.Ledger(ctx, item.ID); err != nil || !l.Audit().OK || len(l.Receipts) > 0 || l.Sale != item {
				t.Fatal(l, err)
			}
			if got, _, err := s.Reserve(ctx, item.ID, "waiting"); err != nil || got.Outcome != sale.Reserved || got.Ticket != 1 {
				t.Fatal(got, err)
			}
		})
	}
}
