// Package inventory serves stock displays from Redis. All mutations and
// reconciliation reads go directly to PostgreSQL.
package inventory

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync/atomic"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/satyaorz/flashsale/internal/sale"
)

const LocalRedis = "redis://127.0.0.1:56379/0"
const cacheBudget = 250 * time.Millisecond
const ttlSeconds = 15

type Cache struct {
	client   *redis.Client
	failures atomic.Uint64
}

func OpenCache(url string) (*Cache, error) {
	opts, err := redis.ParseURL(url)
	if err != nil {
		return nil, errors.New("invalid REDIS_URL")
	}
	opts.DialTimeout, opts.ReadTimeout, opts.WriteTimeout = cacheBudget, cacheBudget, cacheBudget
	opts.PoolTimeout, opts.ContextTimeoutEnabled, opts.MaxRetries = cacheBudget, true, -1
	return &Cache{client: redis.NewClient(opts)}, nil
}

func (c *Cache) Close() error     { return c.client.Close() }
func (c *Cache) Failures() uint64 { return c.failures.Load() }

func (c *Cache) Ping(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, cacheBudget)
	defer cancel()
	return c.client.Ping(ctx).Err()
}

func (c *Cache) Version(ctx context.Context) (string, error) {
	info, err := c.client.Info(ctx, "server").Result()
	if err != nil {
		return "", err
	}
	for line := range strings.SplitSeq(info, "\n") {
		if v, ok := strings.CutPrefix(line, "redis_version:"); ok {
			return strings.TrimSpace(v), nil
		}
	}
	return "", errors.New("Redis did not report its version")
}

func key(id string) string { return "flashsale:v1:sale:" + id }

// After commit, requests may reach Redis in any order. Compare and replace
// atomically so a delayed publisher cannot overwrite a newer cached version.
var publish = redis.NewScript(`
local version = tonumber(redis.call('HGET', KEYS[1], 'version'))
if version and version > tonumber(ARGV[1]) then return 0 end
redis.call('HSET', KEYS[1], 'version', ARGV[1], 'sale', ARGV[2])
redis.call('EXPIRE', KEYS[1], ARGV[3])
return 1
`)

func (c *Cache) put(ctx context.Context, item sale.Sale) {
	ctx, cancel := context.WithTimeout(ctx, cacheBudget)
	defer cancel()
	data, err := json.Marshal(item)
	if err != nil || publish.Run(ctx, c.client, []string{key(item.ID)}, item.Version, data, ttlSeconds).Err() != nil {
		c.failures.Add(1)
	}
}

func (c *Cache) get(ctx context.Context, id string) (sale.Sale, bool) {
	ctx, cancel := context.WithTimeout(ctx, cacheBudget)
	defer cancel()
	data, err := c.client.HGet(ctx, key(id), "sale").Bytes()
	if errors.Is(err, redis.Nil) {
		return sale.Sale{}, false
	}
	var item sale.Sale
	if err != nil || json.Unmarshal(data, &item) != nil || !item.Valid() || item.ID != id {
		c.failures.Add(1)
		return sale.Sale{}, false
	}
	return item, true
}
