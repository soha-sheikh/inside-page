package notifyapp

import (
	"fmt"
	"os"
	"strings"

	n "ipd/pkg/notify"
)

// Config for the notification notifier service.
type Config struct {
	DatabaseURL string
	Kafka       n.KafkaConfig
}

func Load() (Config, error) {
	dbURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if dbURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}
	return Config{
		DatabaseURL: dbURL,
		Kafka:       n.LoadKafkaConfigFromEnv(),
	}, nil
}
