package db

import (
	"errors"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
)

// migrateRunner matches *migrate.Migrate for Up/Close (testable with fakes).
type migrateRunner interface {
	Up() error
	Close() (sourceError error, databaseError error)
}

func applyMigrations(m migrateRunner) error {
	defer func() { _, _ = m.Close() }()
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("migrate up: %w", err)
	}
	return nil
}
