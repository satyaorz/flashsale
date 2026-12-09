package postgres

import (
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/satyaorz/flashsale/internal/sale"
)

func TestInvalidReservation(t *testing.T) {
	s := testStore(t)
	if _, _, err := s.Reserve(t.Context(), "bad/id", "buyer"); !errors.Is(err, sale.ErrInvalid) {
		t.Fatal(err)
	}
	item := testSale(t, s, sale.ForUpdate, 1)
	if _, _, err := s.Reserve(t.Context(), item.ID+"-missing", "buyer"); !errors.Is(err, sale.ErrMissing) {
		t.Fatal(err)
	}
}

func TestContention(t *testing.T) {
	s := testStore(t)
	for _, strategy := range sale.Strategies() {
		t.Run(string(strategy), func(t *testing.T) {
			testContention(t, s, strategy, 5, 60, 60)
			testContention(t, s, strategy, 8, 60, 3)
			testContention(t, s, strategy, 1, 60, 1)
		})
	}
}

// All calls for a winning buyer must receive the same ticket, even at sellout.
func testContention(t *testing.T, s Store, strategy sale.Strategy, stock, requests, buyers int) {
	t.Helper()
	item := testSale(t, s, strategy, stock)
	results := make([]sale.Result, requests)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range requests {
		wg.Go(func() {
			<-start
			got, state, err := s.Reserve(t.Context(), item.ID, fmt.Sprintf("b%d", i%buyers))
			if err != nil {
				t.Errorf("request %d: %v", i, err)
				return
			}
			if (state != nil) != (got.Outcome == sale.Reserved) || (state != nil && (!state.Valid() || state.Version != got.Ticket)) {
				t.Errorf("inconsistent result: %+v / %+v", got, state)
			}
			results[i] = got
		})
	}
	close(start)
	wg.Wait()
	l, err := s.Ledger(t.Context(), item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if a := l.Audit(); !a.OK || a.Issued != min(stock, buyers) {
		t.Fatal(a)
	}
	issued := make(map[string]int)
	for _, r := range l.Receipts {
		issued[r.Buyer] = r.Ticket
	}
	reserved := 0
	for i, r := range results {
		ticket := issued[fmt.Sprintf("b%d", i%buyers)]
		if r.Ticket != ticket || (ticket == 0) != (r.Outcome == sale.SoldOut) {
			t.Errorf("request %d: got %+v, want ticket %d", i, r, ticket)
		}
		if r.Outcome == sale.Reserved {
			reserved++
		}
	}
	if reserved != len(issued) {
		t.Errorf("%d new reservations for %d tickets", reserved, len(issued))
	}
}

func TestReceiptFailureRollsBackStock(t *testing.T) {
	s := testStore(t)
	ctx := t.Context()
	for _, strategy := range sale.Strategies() {
		t.Run(string(strategy), func(t *testing.T) {
			item := testSale(t, s, strategy, 1)
			// Occupy ticket 1 in this test sale so the receipt INSERT fails
			// after the decrement. The buyer key is deliberately different.
			if _, err := s.DB.Exec(ctx,
				"INSERT INTO flashsale.receipts(sale_id,buyer,ticket) VALUES($1,'fixture',1)", item.ID); err != nil {
				t.Fatal(err)
			}
			r, state, err := s.Reserve(ctx, item.ID, "real")
			if _, cleanup := s.DB.Exec(ctx, "DELETE FROM flashsale.receipts WHERE sale_id=$1 AND buyer='fixture'", item.ID); cleanup != nil {
				t.Fatal(cleanup)
			}
			var pgErr *pgconn.PgError
			if !errors.As(err, &pgErr) || pgErr.Code != "23505" || state != nil || r.Outcome != "" {
				t.Fatalf("expected ticket collision, got %+v, %+v, %v", r, state, err)
			}
			if got, err := s.Get(ctx, item.ID); err != nil || got != item {
				t.Fatal(got, err)
			}
			for _, want := range []sale.Outcome{sale.Reserved, sale.Replayed} {
				got, _, err := s.Reserve(ctx, item.ID, "real")
				if err != nil || got.Outcome != want || got.Ticket != 1 {
					t.Fatal(got, err)
				}
			}
		})
	}
}
