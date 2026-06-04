package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/pashagolub/pgxmock/v4"
	"github.com/stretchr/testify/require"

	"ipd/internal/config"
	"ipd/internal/httpapi"
	"ipd/internal/store"
	"ipd/internal/testutil"
)

func TestNew_migrateOrPoolFails(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://ipd:ipd@127.0.0.1:65533/nope?sslmode=disable")
	t.Setenv("HTTP_ADDR", "")
	t.Setenv("IPD_INSECURE_NO_AUTH", "true")

	cfg, err := config.Load()
	require.NoError(t, err)

	_, err = New(context.Background(), cfg)
	require.Error(t, err)
}

func TestNew_migrateConnectionRefused(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://ipd:ipd@127.0.0.1:1/ipd?sslmode=disable")
	t.Setenv("HTTP_ADDR", "")
	t.Setenv("IPD_INSECURE_NO_AUTH", "true")

	cfg, err := config.Load()
	require.NoError(t, err)

	_, err = New(context.Background(), cfg)
	require.Error(t, err)
	require.ErrorContains(t, err, "migrate")
}

func TestNew_servesRoutes(t *testing.T) {
	dsn := testutil.MustPostgresDSN(t)
	t.Setenv("DATABASE_URL", dsn)
	t.Setenv("HTTP_ADDR", "")

	cfg, err := config.Load()
	require.NoError(t, err)

	a, err := New(context.Background(), cfg)
	require.NoError(t, err)
	t.Cleanup(func() { a.Close() })

	t.Run("healthz", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
		a.Engine().ServeHTTP(w, req)
		require.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("tenant", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/v1/tenant", nil)
		req.Header.Set("X-Tenant-Slug", "demo")
		a.Engine().ServeHTTP(w, req)
		require.Equal(t, http.StatusOK, w.Code)
		require.Contains(t, w.Body.String(), `"tenant_slug":"demo"`)
	})
}

func TestApp_tenantRouteWithMockPool(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)

	id := uuid.MustParse("44444444-4444-4444-4444-444444444444")
	rows := pgxmock.NewRows([]string{"id", "slug", "name"}).AddRow(id, "demo", "UnifiedCare Hospitals — Demo Workspace")
	mock.ExpectQuery(`SELECT id, slug, name FROM tenants WHERE slug = \$1`).
		WithArgs("demo").
		WillReturnRows(rows)

	a := &App{
		engine: httpapi.NewEngine(store.NewTenantStore(mock), nil, nil, nil, nil, nil, nil, nil, nil),
		close: func() {
			mock.Close()
		},
	}
	defer a.Close()

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/tenant", nil)
	req.Header.Set("X-Tenant-Slug", "demo")
	a.Engine().ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestClose_nilReceiver(t *testing.T) {
	var a *App
	require.NotPanics(t, func() { a.Close() })
}

func TestEngine_nilReceiver(t *testing.T) {
	var a *App
	require.Nil(t, a.Engine())
}

func TestClose_idempotent(t *testing.T) {
	n := 0
	a := &App{
		engine: nil,
		close: func() {
			n++
		},
	}
	a.Close()
	a.Close()
	require.Equal(t, 1, n)
}
