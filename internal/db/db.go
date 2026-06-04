package db

import (
	"context"
	"fmt"
	"io/fs"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5/pgxpool"

	"ipd/migrations"
)

func NewPool(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse database url: %w", err)
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("connect database: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return pool, nil
}

func Migrate(databaseURL string) error {
	return MigrateFS(databaseURL, migrations.FS, ".")
}

// MigrateAuth applies auth-service migrations to the auth database only (isolated DSN).
func MigrateAuth(databaseURL string) error {
	return MigrateFS(databaseURL, migrations.AuthFS, "auth")
}

// MigrateFS runs golang-migrate against an embedded filesystem root (e.g. "." or "auth").
func MigrateFS(databaseURL string, fsys fs.FS, root string) error {
	d, err := iofs.New(fsys, root)
	if err != nil {
		return fmt.Errorf("migrations fs: %w", err)
	}
	m, err := migrate.NewWithSourceInstance("iofs", d, migrateDSN(databaseURL))
	if err != nil {
		return fmt.Errorf("migrate init: %w", err)
	}
	return applyMigrations(m)
}
