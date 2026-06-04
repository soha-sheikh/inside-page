package db

import (
	"errors"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	"github.com/stretchr/testify/require"
)

type fakeMigrateRunner struct {
	upErr  error
	closed bool
}

func (f *fakeMigrateRunner) Up() error {
	return f.upErr
}

func (f *fakeMigrateRunner) Close() (error, error) {
	f.closed = true
	return nil, nil
}

func TestApplyMigrations_success(t *testing.T) {
	t.Parallel()
	f := &fakeMigrateRunner{upErr: nil}
	require.NoError(t, applyMigrations(f))
	require.True(t, f.closed)
}

func TestApplyMigrations_errNoChange(t *testing.T) {
	t.Parallel()
	f := &fakeMigrateRunner{upErr: migrate.ErrNoChange}
	require.NoError(t, applyMigrations(f))
	require.True(t, f.closed)
}

func TestApplyMigrations_upError(t *testing.T) {
	t.Parallel()
	f := &fakeMigrateRunner{upErr: errors.New("migration failed")}
	err := applyMigrations(f)
	require.Error(t, err)
	require.Contains(t, err.Error(), "migrate up")
	require.True(t, f.closed)
}
