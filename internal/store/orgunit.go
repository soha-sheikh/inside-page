package store

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var ErrOrgUnitNotFound = errors.New("org unit not found")

// OrgUnit is a tenant-scoped organizational node (materialized path).
type OrgUnit struct {
	ID        uuid.UUID `json:"id"`
	TenantID  uuid.UUID `json:"tenant_id"`
	Name      string    `json:"name"`
	Path      string    `json:"path"`
	CreatedAt time.Time `json:"created_at"`
}

func normOrgPath(p string) string {
	return strings.TrimSpace(strings.ToLower(p))
}

// ListOrgUnits returns active org units for the tenant ordered by path.
func (s *PlatformStore) ListOrgUnits(ctx context.Context, tenantID uuid.UUID) ([]OrgUnit, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, tenant_id, name, path, created_at
		FROM org_units
		WHERE tenant_id = $1 AND deleted_at IS NULL
		ORDER BY path`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []OrgUnit
	for rows.Next() {
		var u OrgUnit
		if err := rows.Scan(&u.ID, &u.TenantID, &u.Name, &u.Path, &u.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// CreateOrgUnit inserts an active org unit (path unique per tenant among non-deleted rows).
func (s *PlatformStore) CreateOrgUnit(ctx context.Context, tenantID uuid.UUID, name, path string) (OrgUnit, error) {
	name = strings.TrimSpace(name)
	path = normOrgPath(path)
	if name == "" || path == "" {
		return OrgUnit{}, fmt.Errorf("name and path are required")
	}
	var u OrgUnit
	err := s.pool.QueryRow(ctx, `
		INSERT INTO org_units (tenant_id, name, path)
		VALUES ($1, $2, $3)
		RETURNING id, tenant_id, name, path, created_at`,
		tenantID, name, path,
	).Scan(&u.ID, &u.TenantID, &u.Name, &u.Path, &u.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return OrgUnit{}, fmt.Errorf("org unit path already exists for tenant: %w", err)
		}
		return OrgUnit{}, err
	}
	return u, nil
}

// GetOrgUnit returns one active org unit by id.
func (s *PlatformStore) GetOrgUnit(ctx context.Context, tenantID, orgUnitID uuid.UUID) (OrgUnit, error) {
	var u OrgUnit
	err := s.pool.QueryRow(ctx, `
		SELECT id, tenant_id, name, path, created_at
		FROM org_units
		WHERE id = $1 AND tenant_id = $2 AND deleted_at IS NULL`,
		orgUnitID, tenantID,
	).Scan(&u.ID, &u.TenantID, &u.Name, &u.Path, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return OrgUnit{}, ErrOrgUnitNotFound
	}
	return u, err
}

// SoftDeleteOrgUnit sets deleted_at (path can be reused after this).
func (s *PlatformStore) SoftDeleteOrgUnit(ctx context.Context, tenantID, orgUnitID uuid.UUID) error {
	ct, err := s.pool.Exec(ctx, `
		UPDATE org_units SET deleted_at = now()
		WHERE id = $1 AND tenant_id = $2 AND deleted_at IS NULL`,
		orgUnitID, tenantID)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrOrgUnitNotFound
	}
	return nil
}
