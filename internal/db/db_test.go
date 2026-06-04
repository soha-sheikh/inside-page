package db

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"ipd/internal/testutil"
)

func TestNewPool_invalidURL(t *testing.T) {
	t.Parallel()
	_, err := NewPool(context.Background(), "not-a-url")
	require.Error(t, err)
}

func TestNewPool_connectionRefused(t *testing.T) {
	t.Parallel()
	_, err := NewPool(context.Background(), "postgres://ipd:ipd@127.0.0.1:1/ipd?sslmode=disable")
	require.Error(t, err)
}

func TestPostgres_migrateAndPool(t *testing.T) {
	dsn := testutil.MustPostgresDSN(t)

	require.NoError(t, Migrate(dsn))
	require.NoError(t, Migrate(dsn))

	pool, err := NewPool(context.Background(), dsn)
	require.NoError(t, err)
	defer pool.Close()
}
