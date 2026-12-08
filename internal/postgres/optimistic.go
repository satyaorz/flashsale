package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/satyaorz/flashsale/internal/sale"
)

// Each lost comparison means someone else advanced the version. Versions only
// increase, so at most stock successful commits can invalidate our reads. Each
// SELECT gets a fresh snapshot under READ COMMITTED. SQL errors are never retried.
func optimistic(ctx context.Context, tx pgx.Tx, id string) (*sale.Sale, int, error) {
	for conflicts := 0; ; conflicts++ {
		var remaining, version int
		err := tx.QueryRow(ctx, "SELECT remaining, version FROM flashsale.sales WHERE id=$1", id).
			Scan(&remaining, &version)
		if err != nil || remaining == 0 {
			return nil, conflicts, err
		}
		next, err := compareAndSwap(ctx, tx, id, version)
		if !errors.Is(err, pgx.ErrNoRows) {
			return next, conflicts, err
		}
	}
}

func compareAndSwap(ctx context.Context, tx pgx.Tx, id string, version int) (*sale.Sale, error) {
	return updated(tx.QueryRow(ctx, decrement+" AND version=$2 AND remaining>0"+returning, id, version))
}
