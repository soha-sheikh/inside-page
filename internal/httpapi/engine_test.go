package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"ipd/internal/store"
	"ipd/internal/tenant"
)

type stubLookup struct {
	t   tenant.Tenant
	err error
}

func (s stubLookup) ResolveBySlug(ctx context.Context, _ string) (tenant.Tenant, error) {
	_ = ctx
	if s.err != nil {
		return tenant.Tenant{}, s.err
	}
	return s.t, nil
}

func TestHealthz(t *testing.T) {
	e := NewEngine(stubLookup{}, nil, nil, nil, nil, nil, nil, nil, nil)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	e.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), `"status":"ok"`)
	require.NotEmpty(t, w.Header().Get("X-Response-Time"))
	require.Contains(t, w.Header().Get("X-Response-Time"), "ms")
	require.NotEmpty(t, w.Header().Get("Server-Timing"))
}

func TestSwagger_index(t *testing.T) {
	e := NewEngine(stubLookup{}, nil, nil, nil, nil, nil, nil, nil, nil)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/swagger/index.html", nil)
	e.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Header().Get("Content-Type"), "text/html")
}

func TestTenantMiddleware_missingHeader(t *testing.T) {
	e := NewEngine(stubLookup{t: tenant.Tenant{ID: uuid.New(), Slug: "demo", Name: "D"}}, nil, nil, nil, nil, nil, nil, nil, nil)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/tenant", nil)
	e.ServeHTTP(w, req)
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.Contains(t, w.Body.String(), "X-Tenant-Slug")
}

func TestTenantMiddleware_unknownTenant(t *testing.T) {
	e := NewEngine(stubLookup{err: store.ErrTenantNotFound}, nil, nil, nil, nil, nil, nil, nil, nil)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/tenant", nil)
	req.Header.Set("X-Tenant-Slug", "nope")
	e.ServeHTTP(w, req)
	require.Equal(t, http.StatusNotFound, w.Code)
}

func TestTenantMiddleware_lookupError(t *testing.T) {
	e := NewEngine(stubLookup{err: errors.New("boom")}, nil, nil, nil, nil, nil, nil, nil, nil)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/tenant", nil)
	req.Header.Set("X-Tenant-Slug", "demo")
	e.ServeHTTP(w, req)
	require.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestTenantContext_ok(t *testing.T) {
	id := uuid.MustParse("33333333-3333-3333-3333-333333333333")
	e := NewEngine(stubLookup{t: tenant.Tenant{ID: id, Slug: "demo", Name: "Demo"}}, nil, nil, nil, nil, nil, nil, nil, nil)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/tenant", nil)
	req.Header.Set("X-Tenant-Slug", "demo")
	e.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), id.String())
}

func TestTenantContext_missingInContext(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/v1/tenant", nil)

	tenantContext(c)
	require.Equal(t, http.StatusInternalServerError, w.Code)
}
