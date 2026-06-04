package notify

import (
	"os"
	"strings"
	"time"
)

// KafkaConfig for notification topics and consumer behaviour.
type KafkaConfig struct {
	Brokers       []string
	TopicDispatch string
	TopicRetry    string
	TopicDLQ      string
	ConsumerGroup string
	// MessageTTL drops events older than this (stale protection).
	MessageTTL time.Duration
	// StartOffset latest|earliest — latest avoids backlog bombard on new consumer groups.
	StartOffset string
}

func LoadKafkaConfigFromEnv() KafkaConfig {
	brokers := splitEnvCSV(os.Getenv("KAFKA_BROKERS"))
	dispatch := envStr("KAFKA_TOPIC_NOTIFY_DISPATCH", "ipd.notifications.dispatch")
	retry := envStr("KAFKA_TOPIC_NOTIFY_RETRY", "ipd.notifications.retry")
	dlq := envStr("KAFKA_TOPIC_NOTIFY_DLQ", "ipd.notifications.dlq")
	group := envStr("KAFKA_NOTIFY_CONSUMER_GROUP", "ipd-notifier")
	ttl := envDuration("NOTIFY_MESSAGE_TTL", 72*time.Hour)
	start := strings.ToLower(envStr("NOTIFY_KAFKA_START_OFFSET", "latest"))
	return KafkaConfig{
		Brokers:       brokers,
		TopicDispatch: dispatch,
		TopicRetry:    retry,
		TopicDLQ:      dlq,
		ConsumerGroup: group,
		MessageTTL:    ttl,
		StartOffset:   start,
	}
}

func (c KafkaConfig) Enabled() bool {
	return len(c.Brokers) > 0
}

func splitEnvCSV(s string) []string {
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
