package ratelimit

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func TestNew_nilClient(t *testing.T) {
	require.Nil(t, New(nil, "p", 10, time.Minute))
}

func TestLimiter_Allow_nil(t *testing.T) {
	var l *Limiter
	ok, err := l.Allow(context.Background(), "k")
	require.NoError(t, err)
	require.True(t, ok)
}

func TestGinMiddleware_nilLimiter(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(GinMiddleware(nil))
	r.GET("/", func(c *gin.Context) { c.Status(204) })
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	require.Equal(t, 204, w.Code)
}

func TestLimiter_slidingWindow_miniredis(t *testing.T) {
	srv, err := miniredis.Run()
	require.NoError(t, err)
	t.Cleanup(srv.Close)

	rdb := redis.NewClient(&redis.Options{Addr: srv.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	l := New(rdb, "t", 3, 500*time.Millisecond)
	require.NotNil(t, l)
	ctx := context.Background()

	for i := 0; i < 3; i++ {
		ok, err := l.Allow(ctx, "u1")
		require.NoError(t, err)
		require.True(t, ok)
	}
	ok, err := l.Allow(ctx, "u1")
	require.NoError(t, err)
	require.False(t, ok)

	// Limiter uses wall-clock time; miniredis time travel does not advance time.Now().
	time.Sleep(550 * time.Millisecond)

	ok, err = l.Allow(ctx, "u1")
	require.NoError(t, err)
	require.True(t, ok)
}

func TestGinMiddleware_blocksAfterLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	srv, err := miniredis.Run()
	require.NoError(t, err)
	t.Cleanup(srv.Close)
	rdb := redis.NewClient(&redis.Options{Addr: srv.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	l := New(rdb, "gw", 2, time.Minute)
	r := gin.New()
	r.Use(GinMiddleware(l))
	r.GET("/", func(c *gin.Context) { c.Status(204) })

	req := httptest.NewRequest("GET", "/", nil)
	req.RemoteAddr = "192.0.2.1:1234"
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req)
	require.Equal(t, 204, w1.Code)
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req.Clone(req.Context()))
	require.Equal(t, 204, w2.Code)
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, req.Clone(req.Context()))
	require.Equal(t, 429, w3.Code)
}

func TestClientKey_xForwardedFor(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/", nil)
	c.Request.Header.Set("X-Forwarded-For", " 203.0.113.5 , 10.0.0.1 ")
	require.Equal(t, "203.0.113.5", ClientKey(c))
}
