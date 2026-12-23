// Package postgres is the source of truth for inventory and receipts.
package postgres

import (
	"context"
	_ "embed"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/satyaorz/flashsale/internal/sale"
)

const LocalURL = "postgres://flashsale:flashsale@127.0.0.1:55432/flashsale?sslmode=disable"

//go:embed schema.sql
var schema string

type Store struct{ DB *pgxpool.Pool }

func Open(ctx context.Context, url string, size int) (*pgxpool.Pool, error) {
	if size < 1 || size > 1000 {
		return nil, fmt.Errorf("pool size must be in [1, 1000]")
	}
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("invalid DATABASE_URL: %w", err)
	}
	cfg.MaxConns = int32(size)
	cfg.ConnConfig.RuntimeParams["application_name"] = "flashsale"
	db, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("connect to PostgreSQL: %w", err)
	}
	return db, nil
}

func (s Store) Migrate(ctx context.Context) error {
	return pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		// Serialize two copies of the installer, including first schema creation.
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtext('flashsale.schema'))"); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, schema)
		return err
	})
}

func (s Store) Create(ctx context.Context, id string, strategy sale.Strategy, stock int) (sale.Sale, error) {
	item, err := sale.New(id, strategy, stock)
	if err != nil {
		return sale.Sale{}, err
	}
	tag, err := s.DB.Exec(ctx, `
        INSERT INTO flashsale.sales (id, strategy, stock, remaining)
        VALUES ($1, $2, $3, $3) ON CONFLICT (id) DO NOTHING`, id, strategy, stock)
	if err != nil {
		return sale.Sale{}, err
	}
	if tag.RowsAffected() == 0 {
		return sale.Sale{}, sale.ErrExists
	}
	return item, nil
}

func (s Store) Get(ctx context.Context, id string) (sale.Sale, error) {
	if !sale.ValidID(id) {
		return sale.Sale{}, sale.ErrInvalid
	}
	var item sale.Sale
	err := s.DB.QueryRow(ctx, `
        SELECT id, strategy, stock, remaining, version FROM flashsale.sales WHERE id = $1`, id).
		Scan(&item.ID, &item.Strategy, &item.Stock, &item.Remaining, &item.Version)
	if errors.Is(err, pgx.ErrNoRows) {
		return sale.Sale{}, sale.ErrMissing
	}
	return item, err
}

// Ledger uses one statement so the stock row and the receipts always share an
// MVCC snapshot, even if another reservation commits halfway through the read.
func (s Store) Ledger(ctx context.Context, id string) (sale.Ledger, error) {
	if !sale.ValidID(id) {
		return sale.Ledger{}, sale.ErrInvalid
	}
	rows, err := s.DB.Query(ctx, `
        SELECT s.id, s.strategy, s.stock, s.remaining, s.version, r.buyer, r.ticket
        FROM flashsale.sales s
        LEFT JOIN flashsale.receipts r ON r.sale_id = s.id
        WHERE s.id = $1 ORDER BY r.ticket`, id)
	if err != nil {
		return sale.Ledger{}, err
	}
	defer rows.Close()
	var l sale.Ledger
	for rows.Next() {
		var buyer *string
		var ticket *int
		if err := rows.Scan(&l.Sale.ID, &l.Sale.Strategy, &l.Sale.Stock, &l.Sale.Remaining, &l.Sale.Version, &buyer, &ticket); err != nil {
			return sale.Ledger{}, err
		}
		if buyer != nil {
			l.Receipts = append(l.Receipts, sale.Receipt{Buyer: *buyer, Ticket: *ticket})
		}
	}
	if err := rows.Err(); err != nil {
		return sale.Ledger{}, err
	}
	if l.Sale.ID == "" {
		return sale.Ledger{}, sale.ErrMissing
	}
	return l, nil
}

// Receipt is a read-only way to resolve a lost HTTP response. Absence means
// no ticket is visible at this statement's snapshot. A commit may be in flight.
func (s Store) Receipt(ctx context.Context, id, buyer string) (sale.Receipt, error) {
	if !sale.ValidID(id) || !sale.ValidID(buyer) {
		return sale.Receipt{}, sale.ErrInvalid
	}
	var r sale.Receipt
	err := s.DB.QueryRow(ctx, "SELECT buyer, ticket FROM flashsale.receipts WHERE sale_id=$1 AND buyer=$2", id, buyer).Scan(&r.Buyer, &r.Ticket)
	if errors.Is(err, pgx.ErrNoRows) {
		return sale.Receipt{}, sale.ErrNoReceipt
	}
	return r, err
}
