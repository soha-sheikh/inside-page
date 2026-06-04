package store

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AuditEntry struct {
	ID           uuid.UUID  `json:"id"`
	TenantID     *uuid.UUID `json:"tenant_id,omitempty"`
	ActorID      *uuid.UUID `json:"actor_id,omitempty"`
	ActorRole    *string    `json:"actor_role,omitempty"`
	Action       string     `json:"action"`
	ResourceType string     `json:"resource_type"`
	ResourceID   *uuid.UUID `json:"resource_id,omitempty"`
	HTTPMethod   *string    `json:"http_method,omitempty"`
	HTTPPath     *string    `json:"http_path,omitempty"`
	Summary      *string    `json:"summary,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
}

type AuditStore struct {
	pool *pgxpool.Pool
}

func NewAuditStore(pool *pgxpool.Pool) *AuditStore {
	return &AuditStore{pool: pool}
}

func (s *AuditStore) Log(ctx context.Context, e AuditEntry) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO audit_log (tenant_id, actor_id, actor_role, action, resource_type, resource_id, http_method, http_path, summary)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		e.TenantID, e.ActorID, e.ActorRole, e.Action, e.ResourceType, e.ResourceID, e.HTTPMethod, e.HTTPPath, e.Summary)
	return err
}

func (s *AuditStore) List(ctx context.Context, tenantID uuid.UUID, resourceType string, limit, offset int) ([]AuditEntry, error) {
	if limit <= 0 || limit > 500 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	q := `SELECT id, tenant_id, actor_id, actor_role, action, resource_type, resource_id, http_method, http_path, summary, created_at
	      FROM audit_log WHERE tenant_id = $1`
	args := []any{tenantID}
	n := 2
	if resourceType != "" {
		q += " AND resource_type = $2"
		args = append(args, resourceType)
		n = 3
	}
	q += " ORDER BY created_at DESC"
	if n == 2 {
		q += " LIMIT $2 OFFSET $3"
	} else {
		q += " LIMIT $3 OFFSET $4"
	}
	args = append(args, limit, offset)

	rows, err := s.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AuditEntry
	for rows.Next() {
		var e AuditEntry
		if err := rows.Scan(&e.ID, &e.TenantID, &e.ActorID, &e.ActorRole, &e.Action, &e.ResourceType, &e.ResourceID, &e.HTTPMethod, &e.HTTPPath, &e.Summary, &e.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
