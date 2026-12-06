package postgres

import (
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/satyaorz/flashsale/internal/sale"
)

func testStore(t *testing.T) Store {
	t.Helper()
	if os.Getenv("INTEGRATION") != "1" {
		t.Skip("set INTEGRATION=1 to run against PostgreSQL")
	}
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		url = LocalURL
	}
	db, err := Open(t.Context(), url, 16)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	s := Store{DB: db}
	if err := s.Migrate(t.Context()); err != nil {
		t.Fatal(err)
	}
	return s
}

func testSale(t *testing.T, s Store, strategy sale.Strategy, stock int) sale.Sale {
	t.Helper()
	id := fmt.Sprintf("test-%s-%d", strategy, time.Now().UnixNano())
	item, err := s.Create(t.Context(), id, strategy, stock)
	if err != nil {
		t.Fatal(err)
	}
	return item
}

func TestSaleLifecycle(t *testing.T) {
	s := testStore(t)
	ctx := t.Context()
	if err := s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	item := testSale(t, s, sale.Atomic, 2)
	if _, err := s.Create(ctx, item.ID, sale.Optimistic, 1); !errors.Is(err, sale.ErrExists) {
		t.Fatal(err)
	}
	if got, err := s.Get(ctx, item.ID); err != nil || got != item {
		t.Fatal(got, err)
	}
	if _, err := s.Ledger(ctx, item.ID+"-missing"); !errors.Is(err, sale.ErrMissing) {
		t.Fatal(err)
	}
	if l, err := s.Ledger(ctx, item.ID); err != nil || !l.Audit().OK || l.Sale != item {
		t.Fatal(l, err)
	}
	for _, stmt := range []string{
		"UPDATE flashsale.sales SET remaining=-1, version=3 WHERE id=$1",
		"UPDATE flashsale.sales SET remaining=1 WHERE id=$1",
		"UPDATE flashsale.sales SET strategy='none' WHERE id=$1",
	} {
		if _, err := s.DB.Exec(ctx, stmt, item.ID); err == nil {
			t.Errorf("database accepted: %s", stmt)
		}
	}
}
