package notifyapp

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/segmentio/kafka-go"

	"ipd/internal/db"
	"ipd/internal/notify"
	n "ipd/pkg/notify"
)

// App runs the notification notifier (Kafka consumer, or Postgres poll fallback).
type App struct {
	close func()
	run   func(context.Context) error
}

// New migrates platform DB, builds registry + Kafka consumer or poll worker.
func New(ctx context.Context, cfg Config) (*App, error) {
	if err := db.Migrate(cfg.DatabaseURL); err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}
	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("db pool: %w", err)
	}
	workerCfg := n.LoadWorkerConfigFromEnv()
	reg, err := notify.BuildRegistryFromConfig(workerCfg)
	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("notify registry: %w", err)
	}
	store := notify.NewStore(pool)
	bus, err := n.NewKafkaBus(cfg.Kafka)
	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("kafka bus: %w", err)
	}
	processor := notify.NewProcessor(store, reg, workerCfg, bus, cfg.Kafka)

	var run func(context.Context) error
	var closers []func()

	if cfg.Kafka.Enabled() && bus != nil {
		consumer, err := n.NewKafkaConsumer(cfg.Kafka, func(ctx context.Context, ev n.QueueEvent, _ kafka.Message) error {
			return processor.HandleQueueEvent(ctx, ev)
		})
		if err != nil {
			if bus != nil {
				_ = bus.Close()
			}
			pool.Close()
			return nil, fmt.Errorf("kafka consumer: %w", err)
		}
		closers = append(closers, func() { _ = consumer.Close() })
		run = consumer.Run
		log.Printf("[notifier] mode=kafka group=%s dispatch=%s retry=%s dlq=%s",
			cfg.Kafka.ConsumerGroup, cfg.Kafka.TopicDispatch, cfg.Kafka.TopicRetry, cfg.Kafka.TopicDLQ)
	} else {
		worker := notify.NewWorker(store, reg, workerCfg, bus, cfg.Kafka)
		interval := workerCfg.PollInterval
		run = func(ctx context.Context) error {
			log.Printf("[notifier] mode=postgres_poll interval=%s (set KAFKA_BROKERS for queue mode)", interval)
			ticker := time.NewTicker(interval)
			defer ticker.Stop()
			for {
				if err := worker.RunOnce(ctx); err != nil {
					log.Printf("[notifier] poll: %v", err)
				}
				select {
				case <-ctx.Done():
					return nil
				case <-ticker.C:
				}
			}
		}
	}

	if bus != nil {
		closers = append(closers, func() { _ = bus.Close() })
	}
	closers = append(closers, func() { pool.Close() })

	return &App{
		run: run,
		close: func() {
			for i := len(closers) - 1; i >= 0; i-- {
				closers[i]()
			}
		},
	}, nil
}

func (a *App) Run(ctx context.Context) error {
	if a == nil || a.run == nil {
		return fmt.Errorf("app not initialized")
	}
	return a.run(ctx)
}

func (a *App) Close() {
	if a != nil && a.close != nil {
		a.close()
		a.close = nil
	}
}
