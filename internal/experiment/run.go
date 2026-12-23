package experiment

import (
	"context"
	"crypto/rand"
	"fmt"
	"log/slog"
	"runtime"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/satyaorz/flashsale/internal/httpapi"
	"github.com/satyaorz/flashsale/internal/inventory"
)

// Execute returns partial evidence on failure so callers can retain diagnostics.
func Execute(ctx context.Context, p Plan, svc inventory.Service, log *slog.Logger) (*Run, error) {
	if err := p.Validate(); err != nil {
		return nil, err
	}
	if int(svc.Store.DB.Config().MaxConns) != p.Pool {
		return nil, fmt.Errorf("pool does not match plan")
	}
	r := &Run{Format: Format, Plan: p, ID: "bench-" + rand.Text(), Started: time.Now().UTC()}
	var err error
	r.Environment, err = prepare(ctx, svc, p.Pool)
	if err != nil {
		return nil, err
	}
	d, err := newDriver(p.Buyers)
	if err != nil {
		return nil, err
	}
	defer d.close()
	for i, slot := range p.Schedule() {
		t := Trial{Slot: slot}
		id := saleID(r.ID, i)
		err := runTrial(ctx, d, svc, log, id, p.Stock, &t)
		r.Trials = append(r.Trials, t)
		if err != nil {
			return r, fmt.Errorf("%s: %w", id, err)
		}
		log.Info("burst", "round", t.Round, "strategy", t.Strategy, "peak", t.Metrics.Peak,
			"reserved", t.Metrics.Reserved, "sold_out", t.Metrics.SoldOut, "conflicts", t.Metrics.Conflicts,
			"deadlocks", t.Metrics.Deadlocks, "failed", t.Metrics.Failed, "elapsed", time.Duration(t.ElapsedNS))
		if err := t.check(p); err != nil {
			return r, fmt.Errorf("%s: %w", id, err)
		}
	}
	return r, r.Check()
}

func prepare(ctx context.Context, svc inventory.Service, size int) (Environment, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	db := svc.Store.DB
	e := Environment{Go: runtime.Version(), Platform: runtime.GOOS + "/" + runtime.GOARCH, CPUs: runtime.NumCPU(), Procs: runtime.GOMAXPROCS(0)}
	err := db.QueryRow(ctx, `SELECT current_setting('server_version'),current_setting('max_connections')::int,
        current_setting('synchronous_commit'),current_setting('fsync')`).
		Scan(&e.PostgreSQL, &e.MaxConnections, &e.SyncCommit, &e.Fsync)
	if err != nil {
		return e, err
	}
	if size > e.MaxConnections {
		return e, fmt.Errorf("pool size %d exceeds PostgreSQL max_connections %d", size, e.MaxConnections)
	}
	e.Redis, err = svc.Cache.Version(ctx)
	if err != nil {
		return e, fmt.Errorf("comparable measurements require Redis: %w", err)
	}
	// Hold all leases simultaneously. A loop of acquire/release would just
	// establish one connection and leave connection setup in the measured path.
	for range size {
		conn, err := db.Acquire(ctx)
		if err != nil {
			return e, fmt.Errorf("warm %d PostgreSQL connections: %w", size, err)
		}
		defer conn.Release()
	}
	return e, nil
}

func deadlocks(ctx context.Context, pool *pgxpool.Pool) (int64, error) {
	var n int64
	err := pool.QueryRow(ctx, "SELECT deadlocks FROM pg_stat_database WHERE datname=current_database()").Scan(&n)
	return n, err
}

func runTrial(ctx context.Context, d *driver, svc inventory.Service, log *slog.Logger, id string, stock int, t *Trial) error {
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	db := svc.Store.DB
	failures := svc.Cache.Failures()
	if _, err := svc.Create(ctx, id, t.Strategy, stock); err != nil {
		return err
	}
	api := httpapi.New(svc, log)
	if err := d.warm(ctx, api); err != nil {
		return err
	}
	var err error
	t.Database.DeadlocksBefore, err = deadlocks(ctx, db)
	if err != nil {
		return err
	}
	before := db.Stat()
	err = d.burst(ctx, id, t)
	after := db.Stat()
	t.Database.Acquires = after.AcquireCount() - before.AcquireCount()
	t.Database.Waits = after.EmptyAcquireCount() - before.EmptyAcquireCount()
	t.Database.WaitNS = (after.EmptyAcquireWaitTime() - before.EmptyAcquireWaitTime()).Nanoseconds()
	t.Metrics = api.Metrics()
	t.Metrics.CacheFailures -= failures
	if err != nil {
		return err
	}
	t.Database.DeadlocksAfter, err = deadlocks(ctx, db)
	if err != nil {
		return err
	}
	t.Ledger, err = svc.Store.Ledger(ctx, id)
	return err
}
