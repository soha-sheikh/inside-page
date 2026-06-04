package db

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_migrateDSN(t *testing.T) {
	t.Parallel()
	require.Equal(t, "pgx5://user:pass@host/db", migrateDSN("postgres://user:pass@host/db"))
	require.Equal(t, "pgx5://already", migrateDSN("pgx5://already"))
	require.Equal(t, "tcp://nope", migrateDSN("tcp://nope"))
}
