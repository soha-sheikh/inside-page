package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// Cache is a TTL-bound JSON cache (cache-aside). Nil receiver = disabled (pass-through).
type Cache struct {
	rdb *redis.Client
	cfg Config
}

func New(rdb *redis.Client, cfg Config) *Cache {
	if rdb == nil {
		return nil
	}
	return &Cache{rdb: rdb, cfg: cfg}
}

func (c *Cache) Enabled() bool { return c != nil && c.rdb != nil }

func (c *Cache) GetJSON(ctx context.Context, key string, dest any) (bool, error) {
	if !c.Enabled() {
		return false, nil
	}
	raw, err := c.rdb.Get(ctx, key).Bytes()
	if errors.Is(err, redis.Nil) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if c.cfg.MaxValueBytes > 0 && len(raw) > c.cfg.MaxValueBytes {
		_ = c.rdb.Del(ctx, key).Err()
		return false, nil
	}
	if err := json.Unmarshal(raw, dest); err != nil {
		_ = c.rdb.Del(ctx, key).Err()
		return false, nil
	}
	return true, nil
}

func (c *Cache) SetJSON(ctx context.Context, key string, value any, ttl time.Duration) error {
	if !c.Enabled() || ttl <= 0 {
		return nil
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	if c.cfg.MaxValueBytes > 0 && len(raw) > c.cfg.MaxValueBytes {
		return fmt.Errorf("cache: value too large (%d bytes)", len(raw))
	}
	return c.rdb.Set(ctx, key, raw, ttl).Err()
}

func (c *Cache) Delete(ctx context.Context, keys ...string) error {
	if !c.Enabled() || len(keys) == 0 {
		return nil
	}
	return c.rdb.Del(ctx, keys...).Err()
}

// DeleteByPrefix removes up to ScanDeleteLimit keys matching prefix* (eviction / invalidation).
func (c *Cache) DeleteByPrefix(ctx context.Context, prefix string) error {
	if !c.Enabled() || prefix == "" {
		return nil
	}
	limit := c.cfg.ScanDeleteLimit
	if limit <= 0 {
		limit = 500
	}
	var cursor uint64
	deleted := 0
	for {
		keys, next, err := c.rdb.Scan(ctx, cursor, prefix+"*", int64(min(100, limit-deleted))).Result()
		if err != nil {
			return err
		}
		if len(keys) > 0 {
			if err := c.rdb.Del(ctx, keys...).Err(); err != nil {
				return err
			}
			deleted += len(keys)
		}
		cursor = next
		if cursor == 0 || deleted >= limit {
			break
		}
	}
	return nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
