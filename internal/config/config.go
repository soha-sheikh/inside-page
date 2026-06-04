package config

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	DatabaseURL        string
	HTTPAddr           string
	RedisAddr          string
	RateLimitPerIP     int
	JWTSigningKey      []byte
	NewRelicLicenseKey string
	NewRelicAppName    string
}

func Load() (Config, error) {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	key := os.Getenv("JWT_SIGNING_KEY")
	var jwtKey []byte
	if key != "" {
		if len(key) < 32 {
			return Config{}, fmt.Errorf("JWT_SIGNING_KEY must be at least 32 bytes when set")
		}
		jwtKey = []byte(key)
	}
	if len(jwtKey) == 0 {
		if os.Getenv("IPD_INSECURE_NO_AUTH") != "true" {
			return Config{}, fmt.Errorf("JWT_SIGNING_KEY is required (set IPD_INSECURE_NO_AUTH=true to bypass for local development)")
		}
		log.Println("WARNING: JWT_SIGNING_KEY not set — all endpoints are unauthenticated (IPD_INSECURE_NO_AUTH=true)")
	}
	redisAddr := strings.TrimSpace(os.Getenv("REDIS_ADDR"))
	lim := 0
	if v := strings.TrimSpace(os.Getenv("RATE_LIMIT_PER_IP_PER_MIN")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			return Config{}, fmt.Errorf("RATE_LIMIT_PER_IP_PER_MIN: invalid value")
		}
		lim = n
	}

	nrKey := strings.TrimSpace(os.Getenv("NEW_RELIC_LICENSE_KEY"))
	nrName := strings.TrimSpace(os.Getenv("NEW_RELIC_APP_NAME"))
	if nrName == "" {
		nrName = "IPD"
	}
	return Config{
		DatabaseURL:        dbURL,
		HTTPAddr:           addr,
		RedisAddr:          redisAddr,
		RateLimitPerIP:     lim,
		JWTSigningKey:      jwtKey,
		NewRelicLicenseKey: nrKey,
		NewRelicAppName:    nrName,
	}, nil
}
