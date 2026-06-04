package store

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// RowQuerier is the subset of *pgxpool.Pool needed by TenantStore (mockable in tests).
type RowQuerier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

var _ RowQuerier = (*pgxpool.Pool)(nil)
