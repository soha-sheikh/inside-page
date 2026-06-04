package authapp

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoad_missingAuthDatabaseURL(t *testing.T) {
	t.Setenv("AUTH_DATABASE_URL", "")
	t.Setenv("JWT_SIGNING_KEY", strings32())

	_, err := Load()
	require.Error(t, err)
	require.Contains(t, err.Error(), "AUTH_DATABASE_URL")
}

func TestLoad_shortJWT(t *testing.T) {
	t.Setenv("AUTH_DATABASE_URL", "postgres://localhost/auth")
	t.Setenv("JWT_SIGNING_KEY", "short")

	_, err := Load()
	require.Error(t, err)
	require.Contains(t, err.Error(), "JWT_SIGNING_KEY")
}

func TestLoad_defaults(t *testing.T) {
	t.Setenv("AUTH_DATABASE_URL", "postgres://localhost/auth")
	t.Setenv("JWT_SIGNING_KEY", strings32())
	t.Setenv("HTTP_ADDR", "")
	t.Setenv("REDIS_ADDR", "")
	t.Setenv("KAFKA_BROKERS", "")
	t.Setenv("KAFKA_TOPIC_AUTH", "")

	cfg, err := Load()
	require.NoError(t, err)
	require.Equal(t, ":8081", cfg.HTTPAddr)
	require.Equal(t, "ipd.auth.events", cfg.AuthEventsTopic)
	require.Equal(t, 120, cfg.RateLimitPerIP)
}

func TestLoad_kafkaBrokers(t *testing.T) {
	t.Setenv("AUTH_DATABASE_URL", "postgres://localhost/auth")
	t.Setenv("JWT_SIGNING_KEY", strings32())
	t.Setenv("KAFKA_BROKERS", " kafka:9092 , ")

	cfg, err := Load()
	require.NoError(t, err)
	require.Equal(t, []string{"kafka:9092"}, cfg.Brokers)
}

func TestLoad_invalidRateLimit(t *testing.T) {
	t.Setenv("AUTH_DATABASE_URL", "postgres://localhost/auth")
	t.Setenv("JWT_SIGNING_KEY", strings32())
	t.Setenv("RATE_LIMIT_PER_IP_PER_MIN", "nope")

	_, err := Load()
	require.Error(t, err)
	require.Contains(t, err.Error(), "RATE_LIMIT_PER_IP_PER_MIN")
}

func strings32() string {
	return "0123456789abcdef0123456789abcdef"
}
