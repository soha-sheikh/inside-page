package ratelimit

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// Limiter enforces a sliding-window count per key using Redis sorted sets.
type Limiter struct {
	rdb    *redis.Client
	prefix string
	limit  int
	window time.Duration
}

// New returns a limiter, or nil if rdb is nil (caller should treat as disabled).
func New(rdb *redis.Client, keyPrefix string, limit int, window time.Duration) *Limiter {
	if rdb == nil || limit <= 0 || window <= 0 {
		return nil
	}
	p := keyPrefix
	if p == "" {
		p = "rl"
	}
	return &Limiter{rdb: rdb, prefix: p, limit: limit, window: window}
}

// Allow returns true if the request is under the limit for key.
func (l *Limiter) Allow(ctx context.Context, key string) (bool, error) {
	if l == nil {
		return true, nil
	}
	now := time.Now().UnixMilli()
	member := uuid.NewString()
	k := fmt.Sprintf("%s:%s", l.prefix, key)

	n, err := allowScript.Run(ctx, l.rdb, []string{k},
		now,
		l.window.Milliseconds(),
		l.limit,
		member,
	).Int64()
	if err != nil {
		return false, err
	}
	return n <= int64(l.limit), nil
}

// GinMiddleware attaches sliding-window rate limiting per client IP (or X-Forwarded-For first hop).
func GinMiddleware(l *Limiter) gin.HandlerFunc {
	if l == nil {
		return func(c *gin.Context) { c.Next() }
	}
	return func(c *gin.Context) {
		key := ClientKey(c)
		ok, err := l.Allow(c.Request.Context(), key)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"error": "rate_limit_unavailable"})
			return
		}
		if !ok {
			c.Header("Retry-After", "1")
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "rate_limited"})
			return
		}
		c.Next()
	}
}

// ClientKey prefers the first X-Forwarded-For address when present, else RemoteAddr host.
func ClientKey(c *gin.Context) string {
	if xff := strings.TrimSpace(c.GetHeader("X-Forwarded-For")); xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[0])
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(c.Request.RemoteAddr))
	if err != nil {
		return c.Request.RemoteAddr
	}
	return host
}

var allowScript = redis.NewScript(`
local key = KEYS[1]
local now = tonumber(ARGV[1])
local window_ms = tonumber(ARGV[2])
local limit = tonumber(ARGV[3])
local member = ARGV[4]
redis.call("ZADD", key, now, member)
redis.call("ZREMRANGEBYSCORE", key, 0, now - window_ms)
local n = redis.call("ZCARD", key)
redis.call("EXPIRE", key, math.ceil(window_ms / 1000) + 2)
return n
`)
