package app

import (
	"context"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"

	"ipd/internal/config"
	"ipd/internal/db"
	"ipd/internal/httpapi"
	"ipd/internal/notify"
	"ipd/internal/payment"
	"ipd/internal/store"
	"ipd/internal/telemetry"
	"ipd/pkg/cache"
	"ipd/pkg/idempotency"
	n "ipd/pkg/notify"
	paypkg "ipd/pkg/payment"
	"ipd/pkg/ratelimit"
)

// App wires persistence and HTTP handlers for the API server.
type App struct {
	engine *gin.Engine
	close  func()
}

// New runs migrations, opens the DB pool, and builds the Gin engine.
func New(ctx context.Context, cfg config.Config) (*App, error) {
	if err := db.Migrate(cfg.DatabaseURL); err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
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
	cacheCfg := cache.LoadConfigFromEnv()
	rc := cache.New(rdb, cacheCfg)
	authzCache := cache.NewAuthzCache(rc)

	ts := store.NewTenantStore(pool)
	var tenantLookup httpapi.TenantLookup = ts
	if rc != nil {
		tenantLookup = store.NewCachedTenantStore(ts, rc)
	}
	ps := store.NewPlatformStore(pool)
	ps.SetAuthzCache(authzCache)
	as := store.NewAuditStore(pool)
	idem := idempotency.NewStore(pool, "X-Tenant-Slug")
	nrApp, err := telemetry.NewRelicApplication(cfg.NewRelicAppName, cfg.NewRelicLicenseKey)
	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("new relic: %w", err)
	}
	ns := notify.NewStore(pool)
	kafkaCfg := n.LoadKafkaConfigFromEnv()
	notifyBus, err := n.NewKafkaBus(kafkaCfg)
	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("notify kafka bus: %w", err)
	}
	notifySvc := notify.NewService(ns, notifyBus, kafkaCfg)
	payKafkaCfg := paypkg.LoadKafkaConfigFromEnv()
	payStore := payment.NewStore(pool)
	payBus, err := paypkg.NewKafkaBus(payKafkaCfg)
	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("payment kafka bus: %w", err)
	}
	payWorkerCfg := paypkg.LoadWorkerConfigFromEnv()
	payReg, err := payment.BuildRegistryFromConfig(payWorkerCfg)
	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("payment registry: %w", err)
	}
	paySettler := payment.NewSettler(ps, ts)
	paySvc := payment.NewService(payStore, payBus, payKafkaCfg, payReg, paySettler, payWorkerCfg)
	rl := ratelimit.New(rdb, "api:rl:ip", cfg.RateLimitPerIP, time.Minute)
	engine := httpapi.NewEngine(tenantLookup, ps, as, notifySvc, paySvc, cfg.JWTSigningKey, idem, rl, nrApp)
	return &App{
		engine: engine,
		close: func() {
			telemetry.ShutdownNR(nrApp, 10*time.Second)
			if payBus != nil {
				_ = payBus.Close()
			}
			if notifyBus != nil {
				_ = notifyBus.Close()
			}
			if rdb != nil {
				_ = rdb.Close()
			}
			pool.Close()
		},
	}, nil
}

// Close releases the database pool (safe to call more than once).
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
