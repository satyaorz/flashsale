package inventory

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/satyaorz/flashsale/internal/postgres"
	"github.com/satyaorz/flashsale/internal/sale"
)

func TestCacheIsAnAdvisorySnapshot(t *testing.T) {
	if os.Getenv("INTEGRATION") != "1" {
		t.Skip("set INTEGRATION=1 for PostgreSQL and Redis")
	}
	ctx := t.Context()
	dbURL, redisURL := os.Getenv("DATABASE_URL"), os.Getenv("REDIS_URL")
	if dbURL == "" {
		dbURL = postgres.LocalURL
	}
	if redisURL == "" {
		redisURL = LocalRedis
	}
	db, err := postgres.Open(ctx, dbURL, 4)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	c, err := OpenCache(redisURL)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	s := Service{postgres.Store{DB: db}, c}
	if err := s.Store.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if v, err := c.Version(ctx); err != nil || v == "" {
		t.Fatal(v, err)
	}

	id := fmt.Sprintf("cache-%d", time.Now().UnixNano())
	initial, err := s.Create(ctx, id, sale.Atomic, 3)
	if err != nil {
		t.Fatal(err)
	}
	r, err := s.Reserve(ctx, id, "one")
	if err != nil || r.Ticket != 1 {
		t.Fatal(r, err)
	}
	c.put(ctx, initial) // simulate delivery out of order
	if got, hit, err := s.Get(ctx, id); err != nil || !hit || got.Version != 1 {
		t.Fatal(got, hit, err)
	}
	if ttl, err := c.client.TTL(ctx, key(id)).Result(); err != nil || ttl <= 0 || ttl > ttlSeconds*time.Second {
		t.Fatal(ttl, err)
	}

	// A display that falsely says sold out must not block the next buyer.
	wrong := initial
	wrong.Version, wrong.Remaining = 3, 0
	c.put(ctx, wrong)
	if a, err := s.Audit(ctx, id); err != nil || a.Issued != 1 || !a.OK {
		t.Fatal(a, err)
	}
	if r, err := s.Reserve(ctx, id, "two"); err != nil || r.Ticket != 2 {
		t.Fatal(r, err)
	}
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}

	if r, err := s.Reserve(ctx, id, "three"); err != nil || r.Ticket != 3 {
		t.Fatal(r, err)
	}
	if got, hit, err := s.Get(ctx, id); err != nil || hit || got.Version != 3 || c.Failures() == 0 {
		t.Fatal(got, hit, err)
	}
	if r, err := s.Reserve(ctx, id, "four"); err != nil || r.Outcome != sale.SoldOut {
		t.Fatal(r, err)
	}
}
