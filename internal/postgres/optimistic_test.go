package postgres

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/satyaorz/flashsale/internal/sale"
)

func TestStaleVersionCannotTakeAvailableStock(t *testing.T) {
	s := testStore(t)
	ctx := t.Context()
	item := testSale(t, s, sale.Optimistic, 2)
	tx, err := s.DB.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var stale int
	if err := tx.QueryRow(ctx, "SELECT version FROM flashsale.sales WHERE id=$1", item.ID).Scan(&stale); err != nil {
		t.Fatal(err)
	}

	r, _, err := s.Reserve(ctx, item.ID, "faster")
	if err != nil || r.Ticket != 1 {
		t.Fatal(r, err)
	}
	if _, err := compareAndSwap(ctx, tx, item.ID, stale); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("stale version matched with one unit still available: %v", err)
	}
	// A fresh read on the same transaction can acquire the remaining unit.
	next, _, err := optimistic(ctx, tx, item.ID)
	if err != nil || next.Version != 2 || next.Remaining != 0 {
		t.Fatal(next, err)
	}
}
