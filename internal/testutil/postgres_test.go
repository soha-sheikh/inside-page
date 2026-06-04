package testutil

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestPingPostgresDSN_invalidURL(t *testing.T) {
	t.Parallel()
	err := pingPostgresDSN(context.Background(), "not-a-url")
	require.Error(t, err)
}

func TestPingPostgresDSN_connectionRefused(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	err := pingPostgresDSN(ctx, "postgres://ipd:ipd@127.0.0.1:1/ipd?sslmode=disable")
	require.Error(t, err)
}

func TestMustPostgresDSN_unreachableSkips(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	t.Setenv("IPD_DISABLE_EMBEDDED_POSTGRES", "1")
	t.Setenv("IPD_TEST_DATABASE_URL", "postgres://ipd:ipd@127.0.0.1:1/ipd?sslmode=disable")
	MustPostgresDSN(t)
}

func TestMustPostgresDSN_shortSkips(t *testing.T) {
	if !testing.Short() {
		t.Skip()
	}
	MustPostgresDSN(t)
}
