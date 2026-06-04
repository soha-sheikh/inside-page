package db

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMigrate_emptyDatabaseURL(t *testing.T) {
	err := Migrate("")
	require.Error(t, err)
}

func TestMigrate_connectionRefused(t *testing.T) {
	err := Migrate("postgres://ipd:ipd@127.0.0.1:1/ipd?sslmode=disable")
	require.Error(t, err)
}

func TestMigrateAuth_connectionRefused(t *testing.T) {
	err := MigrateAuth("postgres://ipd_auth:ipd_auth@127.0.0.1:1/ipd_auth?sslmode=disable")
	require.Error(t, err)
}
