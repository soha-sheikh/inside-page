package idempotency

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestShouldSkipPath(t *testing.T) {
	require.True(t, shouldSkipPath("/healthz"))
	require.True(t, shouldSkipPath("/swagger/index.html"))
	require.True(t, shouldSkipPath("/swagger/doc.json"))
	require.False(t, shouldSkipPath("/v1/tenant"))
}

func TestIsMutatingMethod(t *testing.T) {
	require.True(t, isMutatingMethod(http.MethodPost))
	require.True(t, isMutatingMethod(http.MethodPatch))
	require.False(t, isMutatingMethod(http.MethodGet))
}

func TestResolveIdempotencyToken_precedence(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/x", nil)
	require.Equal(t, "", resolveIdempotencyToken(c))

	c.Request.Header.Set("X-Correlation-Id", "corr-1")
	require.Equal(t, "corr-1", resolveIdempotencyToken(c))

	c.Request.Header.Set("X-Request-Id", "req-1")
	require.Equal(t, "req-1", resolveIdempotencyToken(c))

	c.Request.Header.Set("Idempotency-Key", "idem-1")
	require.Equal(t, "idem-1", resolveIdempotencyToken(c))
}

func TestShaHex_stable(t *testing.T) {
	a := shaHex([]byte("POST"), []byte("\n"), []byte("/v1/x"), []byte("\n"), []byte("demo"), []byte("\n"), []byte{1, 2, 3})
	b := shaHex([]byte("POST"), []byte("\n"), []byte("/v1/x"), []byte("\n"), []byte("demo"), []byte("\n"), []byte{1, 2, 3})
	require.Equal(t, a, b)
	require.Len(t, a, 64)
}
