package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/satyaorz/flashsale/internal/inventory"
	"github.com/satyaorz/flashsale/internal/postgres"
	"github.com/satyaorz/flashsale/internal/sale"
)

// Positive control for the detector. Run separately from benchmark trials so
// the deliberate deadlock cannot be attributed to a reservation strategy.
func TestDeadlockPositiveControl(t *testing.T) {
	if os.Getenv("DEADLOCK_TEST") != "1" {
		t.Skip("use make deadlock-test on an isolated database")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		url = postgres.LocalURL
	}
	db, err := postgres.Open(ctx, url, 3)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	store := postgres.Store{DB: db}
	if err := store.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	count := func() int64 {
		var n int64
		err := db.QueryRow(ctx, "SELECT deadlocks FROM pg_stat_database WHERE datname=current_database()").Scan(&n)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	before := count()
	var txs [2]pgx.Tx
	var ids [2]string
	const lock = "SELECT id FROM flashsale.sales WHERE id=$1 FOR UPDATE"
	for i := range 2 {
		ids[i] = fmt.Sprintf("control-%d-%d", time.Now().UnixNano(), i)
		if _, err := store.Create(ctx, ids[i], sale.ForUpdate, 1); err != nil {
			t.Fatal(err)
		}
		tx, err := db.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback(ctx) }()
		txs[i] = tx
		if _, err := tx.Exec(ctx, lock, ids[i]); err != nil {
			t.Fatal(err)
		}
	}

	// Two *different* rows locked in opposite order create a cycle. A normal
	// reservation only ever needs the one stock row for its sale.
	results := make(chan error, 2)
	for i := range 2 {
		go func() {
			_, err := txs[i].Exec(ctx, lock, ids[1-i])
			_ = txs[i].Rollback(ctx)
			results <- err
		}()
	}
	a := quietAPI(inventory.Service{})
	for range 2 {
		if err := <-results; err != nil {
			w := httptest.NewRecorder()
			a.reservationError(w, err)
			if w.Code != http.StatusServiceUnavailable || !isDeadlock(err) {
				t.Errorf("unexpected error: %v", err)
			}
		}
	}
	detected := a.counters.deadlocks.Load()
	if detected != 1 || a.counters.failed.Load() != 1 {
		t.Fatalf("expected one detected victim, got %d", detected)
	}
	for count() == before {
		select {
		case <-ctx.Done():
			t.Fatal("pg_stat_database never reported the deadlock")
		case <-time.After(100 * time.Millisecond):
		}
	}
	after := count()
	if after-before != 1 {
		t.Fatalf("database delta %d", after-before)
	}
	t.Logf("SQLSTATE 40P01 detected %d time, pg_stat_database.deadlocks changed from %d to %d", detected, before, after)
}
