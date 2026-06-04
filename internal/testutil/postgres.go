package testutil

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func pingPostgresDSN(ctx context.Context, dsn string) error {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return err
	}
	defer pool.Close()
	return pool.Ping(ctx)
}

// MustPostgresDSN returns a DSN for integration tests.
// Order: IPD_TEST_DATABASE_URL (or default localhost:5432), else embedded Postgres (unless IPD_DISABLE_EMBEDDED_POSTGRES=1).
// Skips when -short is set.
func MustPostgresDSN(t *testing.T) string {
	t.Helper()
	if testing.Short() {
		t.Skip("integration: skipped with -short")
	}

	dsn := os.Getenv("IPD_TEST_DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://ipd:ipd@127.0.0.1:5432/ipd?sslmode=disable"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if err := pingPostgresDSN(ctx, dsn); err == nil {
		return dsn
	}

	if os.Getenv(disableEmbeddedEnv) == "1" {
		t.Skipf("integration: postgres not reachable; start docker compose or unset %s", disableEmbeddedEnv)
	}

	emb := startEmbeddedPostgres(t)

	ctx2, cancel2 := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel2()
	if err := pingPostgresDSN(ctx2, emb); err != nil {
		t.Fatalf("embedded postgres not healthy: %v", err)
	}
	return emb
}
