package paymentapp

import (
	"fmt"
	"os"
	"strings"

	p "ipd/pkg/payment"
)

type Config struct {
	DatabaseURL string
	Kafka       p.KafkaConfig
}

func Load() (Config, error) {
	dbURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if dbURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}
	return Config{
		DatabaseURL: dbURL,
		Kafka:       p.LoadKafkaConfigFromEnv(),
	}, nil
}
