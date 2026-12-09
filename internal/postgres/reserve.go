package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/satyaorz/flashsale/internal/sale"
)

// Reserve returns the new inventory snapshot only for a newly committed ticket.
// A client can safely retry the same (sale, buyer) after a lost commit response.
func (s Store) Reserve(ctx context.Context, id, buyer string) (result sale.Result, committed *sale.Sale, err error) {
	if !sale.ValidID(id) || !sale.ValidID(buyer) {
		return result, nil, sale.ErrInvalid
	}
	tx, err := s.DB.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return result, nil, err
	}
	defer func() {
		// A canceled client must not prevent the pool from cleaning up. In
		// particular, roll back the speculative decrement of a losing replay.
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		defer cancel()
		if e := tx.Rollback(cleanup); e != nil && !errors.Is(e, pgx.ErrTxClosed) {
			err = errors.Join(err, e)
		}
	}()

	// Choose the immutable strategy and handle already committed replays. No
	// stock check, mutex or Redis gate can bypass the selected strategy.
	var strategy sale.Strategy
	var previous int
	err = tx.QueryRow(ctx, `
        SELECT s.strategy, COALESCE(r.ticket, 0)
        FROM flashsale.sales s
        LEFT JOIN flashsale.receipts r ON r.sale_id=s.id AND r.buyer=$2
        WHERE s.id=$1`, id, buyer).Scan(&strategy, &previous)
	if errors.Is(err, pgx.ErrNoRows) {
		return result, nil, sale.ErrMissing
	}
	if err != nil {
		return result, nil, err
	}
	if previous > 0 {
		return sale.Result{Outcome: sale.Replayed, Ticket: previous}, nil, nil
	}

	next, conflicts, err := take(ctx, tx, id, strategy)
	result.Conflicts = conflicts
	if err != nil {
		return result, nil, err
	}
	if next != nil {
		tag, err := tx.Exec(ctx, `
            INSERT INTO flashsale.receipts (sale_id, buyer, ticket) VALUES ($1,$2,$3)
            ON CONFLICT (sale_id, buyer) DO NOTHING`, id, buyer, next.Version)
		if err != nil {
			return result, nil, err
		}
		if tag.RowsAffected() == 1 {
			if err := tx.Commit(ctx); err != nil {
				return result, nil, err
			}
			result.Outcome, result.Ticket = sale.Reserved, next.Version
			return result, next, nil
		}
	}

	// Another request from this buyer may have committed while we waited,
	// including one that took the last unit. READ COMMITTED sees it here.
	err = tx.QueryRow(ctx, "SELECT ticket FROM flashsale.receipts WHERE sale_id=$1 AND buyer=$2", id, buyer).
		Scan(&result.Ticket)
	if next == nil && errors.Is(err, pgx.ErrNoRows) {
		result.Outcome = sale.SoldOut
		return result, nil, nil
	}
	if err != nil {
		return result, nil, err
	}
	result.Outcome = sale.Replayed
	return result, nil, nil
}

func take(ctx context.Context, tx pgx.Tx, id string, strategy sale.Strategy) (*sale.Sale, int, error) {
	switch strategy {
	case sale.ForUpdate:
		return forUpdate(ctx, tx, id)
	case sale.Optimistic:
		return optimistic(ctx, tx, id)
	case sale.Atomic:
		return conditional(ctx, tx, id)
	default:
		return nil, 0, fmt.Errorf("unsupported strategy %q", strategy)
	}
}

const decrement = `
    UPDATE flashsale.sales SET remaining=remaining-1, version=version+1
    WHERE id=$1`
const returning = " RETURNING id, strategy, stock, remaining, version"

func updated(row pgx.Row) (*sale.Sale, error) {
	var item sale.Sale
	if err := row.Scan(&item.ID, &item.Strategy, &item.Stock, &item.Remaining, &item.Version); err != nil {
		return nil, err
	}
	return &item, nil
}

func forUpdate(ctx context.Context, tx pgx.Tx, id string) (*sale.Sale, int, error) {
	var remaining int
	err := tx.QueryRow(ctx, "SELECT remaining FROM flashsale.sales WHERE id=$1 FOR UPDATE", id).Scan(&remaining)
	if err != nil || remaining == 0 {
		return nil, 0, err
	}
	next, err := updated(tx.QueryRow(ctx, decrement+returning, id))
	return next, 0, err
}

// conditional lets PostgreSQL recheck the predicate on the current row after
// waiting for a concurrent updater. It needs no application-level stock read.
func conditional(ctx context.Context, tx pgx.Tx, id string) (*sale.Sale, int, error) {
	next, err := updated(tx.QueryRow(ctx, decrement+" AND remaining>0"+returning, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, 0, nil
	}
	return next, 0, err
}
