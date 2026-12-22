package main

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/satyaorz/flashsale/internal/experiment"
	"github.com/satyaorz/flashsale/internal/postgres"
)

// checkLive is deliberately read-only. A missing database, schema, sale or
// receipt must fail verification, so it never runs migrations.
func checkLive(ctx context.Context, runs []*experiment.Run) error {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	db, err := postgres.Open(ctx, env("DATABASE_URL", postgres.LocalURL), 1)
	if err != nil {
		return err
	}
	defer db.Close()
	store := postgres.Store{DB: db}
	for _, run := range runs {
		for _, t := range run.Trials {
			id := t.Ledger.Sale.ID
			live, err := store.Ledger(ctx, id)
			if err != nil {
				return fmt.Errorf("read persisted sale %s: %w", id, err)
			}
			if live.Sale != t.Ledger.Sale || !slices.Equal(live.Receipts, t.Ledger.Receipts) {
				return fmt.Errorf("persisted inventory or receipts changed for sale %s", id)
			}
		}
		fmt.Printf("PostgreSQL matched all %d ledgers for %s\n", len(run.Trials), run.ID)
	}
	return nil
}
