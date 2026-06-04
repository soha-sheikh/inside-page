package payment

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// WorkerConfig tunes the payment worker.
type WorkerConfig struct {
	MaxAttempts   int
	IntentTTL     time.Duration
	RetryBase     time.Duration
	RetryMax      time.Duration
	PollInterval  time.Duration
	BatchSize     int
	// Per-channel default providers (can run multiple vendors simultaneously).
	ProviderCash       string
	ProviderUPI        string
	ProviderCard       string
	ProviderNetBanking string
	ProviderWallet     string
	ProviderPOS        string
	FallbackUPI        string
	FallbackCard       string
	WebhookSecret      string
}

func LoadWorkerConfigFromEnv() WorkerConfig {
	return WorkerConfig{
		MaxAttempts:        envInt("PAYMENT_MAX_ATTEMPTS", 5),
		IntentTTL:          envDuration("PAYMENT_INTENT_TTL", 24*time.Hour),
		RetryBase:          envDuration("PAYMENT_RETRY_BASE", 30*time.Second),
		RetryMax:           envDuration("PAYMENT_RETRY_MAX", 30*time.Minute),
		PollInterval:       envDuration("PAYMENT_POLL_INTERVAL", 5*time.Second),
		BatchSize:          envInt("PAYMENT_WORKER_BATCH", 20),
		ProviderCash:       envStr("PAYMENT_CASH_PROVIDER", "manual"),
		ProviderUPI:        envStr("PAYMENT_UPI_PROVIDER", "log"),
		ProviderCard:       envStr("PAYMENT_CARD_PROVIDER", "log"),
		ProviderNetBanking: envStr("PAYMENT_NETBANKING_PROVIDER", "log"),
		ProviderWallet:     envStr("PAYMENT_WALLET_PROVIDER", "log"),
		ProviderPOS:        envStr("PAYMENT_POS_PROVIDER", "manual"),
		FallbackUPI:        strings.TrimSpace(os.Getenv("PAYMENT_UPI_FALLBACK_PROVIDER")),
		FallbackCard:       strings.TrimSpace(os.Getenv("PAYMENT_CARD_FALLBACK_PROVIDER")),
		WebhookSecret:      strings.TrimSpace(os.Getenv("PAYMENT_WEBHOOK_SECRET")),
	}
}

// KafkaConfig for payment queue topics.
type KafkaConfig struct {
	Brokers       []string
	TopicDispatch string
	TopicRetry    string
	TopicDLQ      string
	ConsumerGroup string
	MessageTTL    time.Duration
	StartOffset   string
}

func LoadKafkaConfigFromEnv() KafkaConfig {
	return KafkaConfig{
		Brokers:       splitCSV(os.Getenv("KAFKA_BROKERS")),
		TopicDispatch: envStr("KAFKA_TOPIC_PAYMENT_DISPATCH", "ipd.payments.dispatch"),
		TopicRetry:    envStr("KAFKA_TOPIC_PAYMENT_RETRY", "ipd.payments.retry"),
		TopicDLQ:      envStr("KAFKA_TOPIC_PAYMENT_DLQ", "ipd.payments.dlq"),
		ConsumerGroup: envStr("KAFKA_PAYMENT_CONSUMER_GROUP", "ipd-paymentd"),
		MessageTTL:    envDuration("PAYMENT_MESSAGE_TTL", 72*time.Hour),
		StartOffset:   strings.ToLower(envStr("PAYMENT_KAFKA_START_OFFSET", "latest")),
	}
}

func (c KafkaConfig) Enabled() bool { return len(c.Brokers) > 0 }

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
