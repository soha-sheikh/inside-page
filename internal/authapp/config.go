package authapp

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config is loaded only by the auth service binary (isolated from platform config).
type Config struct {
	DatabaseURL string
	HTTPAddr    string
	RedisAddr   string
	// Brokers is empty when Kafka publishing should be disabled (no-op publisher).
	Brokers           []string
	AuthEventsTopic   string
	JWTSecret         []byte
	RateLimitPerIP    int
	RateLimitWindow   time.Duration
	NewRelicLicenseKey string
	NewRelicAppName    string
}

func Load() (Config, error) {
	dbURL := os.Getenv("AUTH_DATABASE_URL")
	if dbURL == "" {
		return Config{}, fmt.Errorf("AUTH_DATABASE_URL is required")
	}
	secret := os.Getenv("JWT_SIGNING_KEY")
	if len(secret) < 32 {
		return Config{}, fmt.Errorf("JWT_SIGNING_KEY must be at least 32 bytes")
	}
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8081"
	}
	redisAddr := strings.TrimSpace(os.Getenv("REDIS_ADDR"))

	brokers := splitCSV(os.Getenv("KAFKA_BROKERS"))
	topic := strings.TrimSpace(os.Getenv("KAFKA_TOPIC_AUTH"))
	if topic == "" {
		topic = "ipd.auth.events"
	}

	lim := 120
	if v := strings.TrimSpace(os.Getenv("RATE_LIMIT_PER_IP_PER_MIN")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return Config{}, fmt.Errorf("RATE_LIMIT_PER_IP_PER_MIN: %w", err)
		}
		if n <= 0 {
			return Config{}, fmt.Errorf("RATE_LIMIT_PER_IP_PER_MIN must be > 0")
		}
		lim = n
	}

	nrKey := strings.TrimSpace(os.Getenv("NEW_RELIC_LICENSE_KEY"))
	nrName := strings.TrimSpace(os.Getenv("NEW_RELIC_APP_NAME"))
	if nrName == "" {
		nrName = "IPD-auth"
	}

	return Config{
		DatabaseURL:        dbURL,
		HTTPAddr:           addr,
		RedisAddr:          redisAddr,
		Brokers:            brokers,
		AuthEventsTopic:    topic,
		JWTSecret:          []byte(secret),
		RateLimitPerIP:     lim,
		RateLimitWindow:    time.Minute,
		NewRelicLicenseKey: nrKey,
		NewRelicAppName:    nrName,
	}, nil
}

func splitCSV(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
