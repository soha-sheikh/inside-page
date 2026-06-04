package launch

import (
	"context"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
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

func TestRunHTTP_listenError(t *testing.T) {
	srv := &http.Server{
		Addr:    "not-a-valid-tcp-address",
		Handler: http.NotFoundHandler(),
	}
	err := RunHTTP(context.Background(), srv)
	require.Error(t, err)
}

func TestRun_configMissing(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("HTTP_ADDR", "")

	err := Run(context.Background())
	require.Error(t, err)
	require.Contains(t, err.Error(), "config")
}

func TestRun_appBootstrapFails(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://ipd:ipd@127.0.0.1:65533/nope?sslmode=disable")
	t.Setenv("HTTP_ADDR", "127.0.0.1:0")

	err := Run(context.Background())
	require.Error(t, err)
}

func TestRun_serveAndShutdown(t *testing.T) {
	dsn := testutil.MustPostgresDSN(t)
	t.Setenv("DATABASE_URL", dsn)
	t.Setenv("HTTP_ADDR", "127.0.0.1:0")

	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()

	err := Run(ctx)
	require.NoError(t, err)
}

func TestRun_invalidListenAddress(t *testing.T) {
	dsn := testutil.MustPostgresDSN(t)
	t.Setenv("DATABASE_URL", dsn)
	t.Setenv("HTTP_ADDR", "not-a-tcp-address")

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := Run(ctx)
	require.Error(t, err)
}

func TestSetGinRelease(t *testing.T) {
	SetGinRelease()
	require.Equal(t, gin.ReleaseMode, gin.Mode())
	gin.SetMode(gin.TestMode)
}
