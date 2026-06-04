package authlaunch

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"

	"ipd/internal/testutil"
)

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	os.Exit(m.Run())
}

func TestRunHTTP_gracefulShutdown(t *testing.T) {
	srv := &http.Server{
		Addr:    "127.0.0.1:0",
		Handler: http.NotFoundHandler(),
	}
	ctx, cancel := context.WithTimeout(context.Background(), 800*time.Millisecond)
	defer cancel()

	require.NoError(t, RunHTTP(ctx, srv))
}

func TestRun_configMissing(t *testing.T) {
	t.Setenv("AUTH_DATABASE_URL", "")
	t.Setenv("JWT_SIGNING_KEY", "")

	err := Run(context.Background())
	require.Error(t, err)
	require.Contains(t, err.Error(), "config")
}

func TestRun_appBootstrapFails(t *testing.T) {
	t.Setenv("AUTH_DATABASE_URL", "postgres://ipd_auth:ipd_auth@127.0.0.1:65533/ipd_auth?sslmode=disable")
	t.Setenv("JWT_SIGNING_KEY", "0123456789abcdef0123456789abcdef")
	t.Setenv("HTTP_ADDR", "127.0.0.1:0")
	t.Setenv("REDIS_ADDR", "")

	err := Run(context.Background())
	require.Error(t, err)
}

func TestRun_authServeAndShutdown(t *testing.T) {
	dsn := testutil.MustPostgresDSN(t)
	authDSN := ensureAuthDatabase(t, dsn)

	t.Setenv("AUTH_DATABASE_URL", authDSN)
	t.Setenv("JWT_SIGNING_KEY", "0123456789abcdef0123456789abcdef")
	t.Setenv("HTTP_ADDR", "127.0.0.1:0")
	t.Setenv("REDIS_ADDR", "")
	t.Setenv("KAFKA_BROKERS", "")

	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()

	require.NoError(t, Run(ctx))
}

func ensureAuthDatabase(t *testing.T, platformDSN string) string {
	t.Helper()

	u, err := url.Parse(platformDSN)
	require.NoError(t, err)
	u.Path = "/postgres"
	adminDSN := u.String()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	admin, err := pgxpool.New(ctx, adminDSN)
	require.NoError(t, err)
	defer admin.Close()

	owner := u.User.Username()
	if owner == "" {
		owner = "ipd"
	}
	_, err = admin.Exec(ctx, fmt.Sprintf("CREATE DATABASE ipd_auth OWNER %s", pq.QuoteIdentifier(owner)))
	if err != nil {
		var pgErr *pgconn.PgError
		if !(errors.As(err, &pgErr) && pgErr.Code == "42P04") {
			require.NoError(t, err)
		}
	}

	u2, err := url.Parse(platformDSN)
	require.NoError(t, err)
	u2.Path = "/ipd_auth"
	return u2.String()
}

func TestSetGinRelease(t *testing.T) {
	SetGinRelease()
	require.Equal(t, gin.ReleaseMode, gin.Mode())
	gin.SetMode(gin.TestMode)
}
