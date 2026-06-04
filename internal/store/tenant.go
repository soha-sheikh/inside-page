package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"ipd/internal/tenant"
)

var ErrTenantNotFound = errors.New("tenant not found")

type TenantStore struct {
	pool RowQuerier
}

func NewTenantStore(pool RowQuerier) *TenantStore {
	return &TenantStore{pool: pool}
}

func (s *TenantStore) ResolveBySlug(ctx context.Context, slug string) (tenant.Tenant, error) {
	const q = `SELECT id, slug, name FROM tenants WHERE slug = $1`
	var t tenant.Tenant
	err := s.pool.QueryRow(ctx, q, slug).Scan(&t.ID, &t.Slug, &t.Name)
	if errors.Is(err, pgx.ErrNoRows) {
		return tenant.Tenant{}, ErrTenantNotFound
	}
	if err != nil {
		return tenant.Tenant{}, fmt.Errorf("resolve tenant: %w", err)
	}
	return t, nil
}
