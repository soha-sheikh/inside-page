package cache

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// Config controls Redis cache behaviour and memory safety.
type Config struct {
	KeyPrefix      string
	TenantTTL      time.Duration
	TenantAccessTTL time.Duration
	RBACTTL        time.Duration
	MaxValueBytes  int
	ScanDeleteLimit int
}

func LoadConfigFromEnv() Config {
	return Config{
		KeyPrefix:       envStr("REDIS_CACHE_PREFIX", "ipd:v1"),
		TenantTTL:       envDuration("REDIS_CACHE_TENANT_TTL", 10*time.Minute),
		TenantAccessTTL: envDuration("REDIS_CACHE_TENANT_ACCESS_TTL", 2*time.Minute),
		RBACTTL:         envDuration("REDIS_CACHE_RBAC_TTL", 2*time.Minute),
		MaxValueBytes:   envInt("REDIS_CACHE_MAX_VALUE_BYTES", 65536),
		ScanDeleteLimit: envInt("REDIS_CACHE_SCAN_DELETE_LIMIT", 500),
	}
}

func envStr(key, def string) string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	return v
}

func envInt(key string, def int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return def
	}
	return n
}

func envDuration(key string, def time.Duration) time.Duration {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	d, err := time.ParseDuration(v)
	if err != nil || d <= 0 {
		return def
	}
	return d
}
