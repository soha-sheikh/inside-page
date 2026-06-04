package store

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/pashagolub/pgxmock/v4"
	"github.com/stretchr/testify/require"
)

func TestTenantStore_ResolveBySlug_notFound(t *testing.T) {
	t.Parallel()
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	t.Cleanup(func() { mock.Close() })

	mock.ExpectQuery(`SELECT id, slug, name FROM tenants WHERE slug = \$1`).
		WithArgs("missing").
		WillReturnError(pgx.ErrNoRows)

	s := NewTenantStore(mock)
	_, err = s.ResolveBySlug(context.Background(), "missing")
	require.ErrorIs(t, err, ErrTenantNotFound)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestTenantStore_ResolveBySlug_ok(t *testing.T) {
	t.Parallel()
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	t.Cleanup(func() { mock.Close() })

	id := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	rows := pgxmock.NewRows([]string{"id", "slug", "name"}).AddRow(id, "demo", "UnifiedCare Hospitals — Demo Workspace")

	mock.ExpectQuery(`SELECT id, slug, name FROM tenants WHERE slug = \$1`).
		WithArgs("demo").
		WillReturnRows(rows)

	s := NewTenantStore(mock)
	got, err := s.ResolveBySlug(context.Background(), "demo")
	require.NoError(t, err)
	require.Equal(t, "demo", got.Slug)
	require.Equal(t, "UnifiedCare Hospitals — Demo Workspace", got.Name)
	require.Equal(t, id, got.ID)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestTenantStore_ResolveBySlug_queryError(t *testing.T) {
	t.Parallel()
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	t.Cleanup(func() { mock.Close() })

	mock.ExpectQuery(`SELECT id, slug, name FROM tenants WHERE slug = \$1`).
		WithArgs("x").
		WillReturnError(errors.New("db unavailable"))

	s := NewTenantStore(mock)
	_, err = s.ResolveBySlug(context.Background(), "x")
	require.Error(t, err)
	require.Contains(t, err.Error(), "resolve tenant")
	require.NoError(t, mock.ExpectationsWereMet())
}
