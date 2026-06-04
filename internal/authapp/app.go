package authapp

import (
	"context"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"

	"ipd/internal/authsvc"
	"ipd/internal/db"
	"ipd/internal/telemetry"
	"ipd/pkg/events"
	"ipd/pkg/idempotency"
	"ipd/pkg/ratelimit"
)

// App wires persistence, optional Redis rate limiting, optional Kafka, and HTTP for the auth service.
type App struct {
	engine *gin.Engine
	close  func()
}

// New runs auth migrations on the auth DSN, opens pools/clients, and builds the Gin engine.
func New(ctx context.Context, cfg Config) (*App, error) {
	if err := db.MigrateAuth(cfg.DatabaseURL); err != nil {
		return nil, fmt.Errorf("migrate auth: %w", err)
	}
	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("db pool: %w", err)
	}

	var rdb *redis.Client
	if cfg.RedisAddr != "" {
		rdb = redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})
		if err := rdb.Ping(ctx).Err(); err != nil {
			pool.Close()
			return nil, fmt.Errorf("redis ping: %w", err)
		}
	}

	rl := ratelimit.New(rdb, "auth:rl:ip", cfg.RateLimitPerIP, cfg.RateLimitWindow)
	pub := events.NewKafkaPublisher(cfg.Brokers, cfg.AuthEventsTopic)
	store := authsvc.NewStore(pool)
	idem := idempotency.NewStore(pool, "")
	nrApp, err := telemetry.NewRelicApplication(cfg.NewRelicAppName, cfg.NewRelicLicenseKey)
	if err != nil {
		if pub != nil {
			_ = pub.Close()
		}
		if rdb != nil {
			_ = rdb.Close()
		}
		pool.Close()
		return nil, fmt.Errorf("new relic: %w", err)
	}
	engine := authsvc.NewEngine(store, cfg.JWTSecret, rl, kafkaAsPublisher(pub), idem, nrApp)

	return &App{
		engine: engine,
		close: func() {
			telemetry.ShutdownNR(nrApp, 10*time.Second)
			if pub != nil {
				_ = pub.Close()
			}
			if rdb != nil {
				_ = rdb.Close()
			}
			pool.Close()
		},
	}, nil
}

func kafkaAsPublisher(p *events.KafkaPublisher) authsvc.EventPublisher {
	if p == nil {
		return nil
	}
	return p
}

// Close releases dependencies (idempotent).
func (a *App) Close() {
	if a == nil {
		return
	}
	if a.close != nil {
		a.close()
		a.close = nil
	}
}

// Engine returns the Gin engine (implements http.Handler).
func (a *App) Engine() *gin.Engine {
	if a == nil {
		return nil
	}
	return a.engine
}
