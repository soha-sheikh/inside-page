package config

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoad_missingDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("HTTP_ADDR", "")

	_, err := Load()
	require.Error(t, err)
	require.Contains(t, err.Error(), "DATABASE_URL")
}

func TestLoad_defaultsHTTPAddr(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/db")
	t.Setenv("HTTP_ADDR", "")
	t.Setenv("JWT_SIGNING_KEY", strings.Repeat("k", 32))

	cfg, err := Load()
	require.NoError(t, err)
	require.Equal(t, ":8080", cfg.HTTPAddr)
	require.Equal(t, "postgres://localhost/db", cfg.DatabaseURL)
}

func TestLoad_customHTTPAddr(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/db")
	t.Setenv("HTTP_ADDR", ":9090")
	t.Setenv("JWT_SIGNING_KEY", strings.Repeat("k", 32))

	cfg, err := Load()
	require.NoError(t, err)
	require.Equal(t, ":9090", cfg.HTTPAddr)
}

func TestLoad_JWTSigningKey_tooShort(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/db")
	t.Setenv("HTTP_ADDR", "")
	t.Setenv("JWT_SIGNING_KEY", "short")

	_, err := Load()
	require.Error(t, err)
	require.Contains(t, err.Error(), "JWT_SIGNING_KEY")
}

func TestLoad_JWTSigningKey_ok(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/db")
	t.Setenv("HTTP_ADDR", "")
	t.Setenv("JWT_SIGNING_KEY", strings.Repeat("k", 32))

	cfg, err := Load()
	require.NoError(t, err)
	require.Len(t, cfg.JWTSigningKey, 32)
}
