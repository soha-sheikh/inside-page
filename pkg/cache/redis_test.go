package cache

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func TestCacheSetGetJSON(t *testing.T) {
	srv, err := miniredis.Run()
	require.NoError(t, err)
	defer srv.Close()
	rdb := redis.NewClient(&redis.Options{Addr: srv.Addr()})
	c := New(rdb, Config{KeyPrefix: "test", TenantAccessTTL: time.Minute, MaxValueBytes: 4096})

	ok, err := c.GetJSON(context.Background(), "missing", &struct{}{})
	require.NoError(t, err)
	require.False(t, ok)

	require.NoError(t, c.SetJSON(context.Background(), "k1", map[string]int{"a": 1}, time.Minute))
	var out map[string]int
	ok, err = c.GetJSON(context.Background(), "k1", &out)
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, 1, out["a"])
}

func TestAuthzCacheRoundTrip(t *testing.T) {
	srv, err := miniredis.Run()
	require.NoError(t, err)
	defer srv.Close()
	rdb := redis.NewClient(&redis.Options{Addr: srv.Addr()})
	c := New(rdb, Config{KeyPrefix: "test", TenantAccessTTL: time.Minute, RBACTTL: time.Minute})
	a := NewAuthzCache(c)
	tid := uuid.New()
	uid := uuid.New()
	hid := uuid.New()

	require.NoError(t, a.SetTenantAccess(context.Background(), tid, uid, true))
	allowed, ok, err := a.GetTenantAccess(context.Background(), tid, uid)
	require.NoError(t, err)
	require.True(t, ok)
	require.True(t, allowed)

	require.NoError(t, a.SetHospitalRBAC(context.Background(), tid, hid, uid, []string{"core.hospital_staff"}))
	keys, ok, err := a.GetHospitalRBAC(context.Background(), tid, hid, uid)
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, []string{"core.hospital_staff"}, keys)

	require.NoError(t, a.InvalidateUser(context.Background(), tid, hid, uid))
	_, ok, err = a.GetTenantAccess(context.Background(), tid, uid)
	require.NoError(t, err)
	require.False(t, ok)
}
