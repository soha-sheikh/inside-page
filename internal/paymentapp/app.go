package paymentapp

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/segmentio/kafka-go"

	"ipd/internal/db"
	"ipd/internal/payment"
	"ipd/internal/store"
	pkg "ipd/pkg/payment"
)

type App struct {
	close func()
	run   func(context.Context) error
}

func New(ctx context.Context, cfg Config) (*App, error) {
	if err := db.Migrate(cfg.DatabaseURL); err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}
	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("db pool: %w", err)
	}
	workerCfg := pkg.LoadWorkerConfigFromEnv()
	reg, err := payment.BuildRegistryFromConfig(workerCfg)
	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("payment registry: %w", err)
	}
	payStore := payment.NewStore(pool)
	bus, err := pkg.NewKafkaBus(cfg.Kafka)
	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("kafka bus: %w", err)
	}
	platform := store.NewPlatformStore(pool)
	settler := payment.NewSettler(platform, store.NewTenantStore(pool))
	processor := payment.NewProcessor(payStore, reg, workerCfg, bus, cfg.Kafka, settler)

	var run func(context.Context) error
	var closers []func()

	if cfg.Kafka.Enabled() && bus != nil {
		consumer, err := pkg.NewKafkaConsumer(cfg.Kafka, func(ctx context.Context, ev pkg.QueueEvent, _ kafka.Message) error {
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
		log.Printf("[paymentd] mode=kafka group=%s dispatch=%s retry=%s",
			cfg.Kafka.ConsumerGroup, cfg.Kafka.TopicDispatch, cfg.Kafka.TopicRetry)
	} else {
		worker := payment.NewWorker(payStore, reg, workerCfg, bus, cfg.Kafka, settler)
		interval := workerCfg.PollInterval
		run = func(ctx context.Context) error {
			log.Printf("[paymentd] mode=postgres_poll interval=%s", interval)
			ticker := time.NewTicker(interval)
			defer ticker.Stop()
			for {
				if err := worker.RunOnce(ctx); err != nil {
					log.Printf("[paymentd] poll: %v", err)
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
