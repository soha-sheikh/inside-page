package notify

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// WorkerConfig tunes the notification worker loop.
type WorkerConfig struct {
	MaxAttempts    int
	AckTimeout     time.Duration
	RetryBase      time.Duration
	RetryMax       time.Duration
	PollInterval   time.Duration
	BatchSize      int
	EmailProvider  string
	SMSProvider    string
	PushProvider   string
	FallbackEmail  string
	FallbackSMS    string
	FallbackPush   string
	WebhookURL     string
	WebhookSecret  string
}

// DischargeNotificationsEnabled when NOTIFY_ON_DISCHARGE is true|1|yes (default off).
func DischargeNotificationsEnabled() bool {
	v := strings.TrimSpace(strings.ToLower(os.Getenv("NOTIFY_ON_DISCHARGE")))
	return v == "1" || v == "true" || v == "yes"
}

func LoadWorkerConfigFromEnv() WorkerConfig {
	cfg := WorkerConfig{
		MaxAttempts:   envInt("NOTIFY_MAX_ATTEMPTS", 5),
		AckTimeout:    envDuration("NOTIFY_ACK_TIMEOUT", 24*time.Hour),
		RetryBase:     envDuration("NOTIFY_RETRY_BASE", 30*time.Second),
		RetryMax:      envDuration("NOTIFY_RETRY_MAX", 30*time.Minute),
		PollInterval:  envDuration("NOTIFY_POLL_INTERVAL", 5*time.Second),
		BatchSize:     envInt("NOTIFY_WORKER_BATCH", 20),
		EmailProvider: envStr("NOTIFY_EMAIL_PROVIDER", "log"),
		SMSProvider:   envStr("NOTIFY_SMS_PROVIDER", "log"),
		PushProvider:  envStr("NOTIFY_PUSH_PROVIDER", "log"),
		FallbackEmail: strings.TrimSpace(os.Getenv("NOTIFY_EMAIL_FALLBACK_PROVIDER")),
		FallbackSMS:   strings.TrimSpace(os.Getenv("NOTIFY_SMS_FALLBACK_PROVIDER")),
		FallbackPush:  strings.TrimSpace(os.Getenv("NOTIFY_PUSH_FALLBACK_PROVIDER")),
		WebhookURL:    strings.TrimSpace(os.Getenv("NOTIFY_WEBHOOK_URL")),
		WebhookSecret: strings.TrimSpace(os.Getenv("NOTIFY_WEBHOOK_SECRET")),
	}
	return cfg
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
