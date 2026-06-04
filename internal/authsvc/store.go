package authsvc

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// IdentityStore is the persistence boundary for the auth service (swap implementations in tests).
type IdentityStore interface {
	CreateUser(ctx context.Context, email, passwordHash string) (uuid.UUID, error)
	// CreateUserWithRole provisions an operator account (admin API only).
	CreateUserWithRole(ctx context.Context, email, passwordHash, role string) (uuid.UUID, error)
	UserByEmail(ctx context.Context, email string) (id uuid.UUID, passwordHash string, role string, err error)
	// ListUsers returns up to `limit` active users older than `after` in keyset order (created_at DESC, id DESC).
	// Pass after=nil for the first page. hasMore is true when another page exists after this one.
	// emailSearch filters by case-insensitive substring on email (empty = no filter).
	ListUsers(ctx context.Context, limit int, after *UserListCursor, emailSearch string) (items []AuthUserPublic, hasMore bool, err error)
	UserByID(ctx context.Context, id uuid.UUID) (AuthUserPublic, error)
	UpdateUser(ctx context.Context, id uuid.UUID, email *string, passwordHash *string) error
	UpdateUserRole(ctx context.Context, id uuid.UUID, role string) error
	SoftDeleteUser(ctx context.Context, id uuid.UUID) error
	// HardDeleteUser permanently removes the row (irreversible; admin-only at HTTP layer).
	HardDeleteUser(ctx context.Context, id uuid.UUID) error
	// AnonymizeForGDPR strips PII and soft-deletes (self-service erasure).
	AnonymizeForGDPR(ctx context.Context, id uuid.UUID, newPasswordHash string) error

	CreateRefreshSession(ctx context.Context, userID uuid.UUID) (plaintext string, expiresAt time.Time, err error)
	RotateRefreshSession(ctx context.Context, plaintextRefresh string) (userID uuid.UUID, role string, newPlaintext string, newExpiresAt time.Time, err error)
	RevokeAllRefreshSessions(ctx context.Context, userID uuid.UUID) error
	RevokeRefreshSession(ctx context.Context, plaintextRefresh string) error
}

// Store is a Postgres-backed IdentityStore using only the auth database.
type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) CreateUser(ctx context.Context, email, passwordHash string) (uuid.UUID, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	var id uuid.UUID
	err := s.pool.QueryRow(ctx,
		`INSERT INTO users (email, password_hash, role) VALUES ($1, $2, 'user') RETURNING id`,
		email, passwordHash,
	).Scan(&id)
	if err == nil {
		return id, nil
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return uuid.Nil, ErrDuplicateEmail
	}
	return uuid.Nil, err
}

func (s *Store) CreateUserWithRole(ctx context.Context, email, passwordHash, role string) (uuid.UUID, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	r, err := normalizePlatformRole(role)
	if err != nil {
		return uuid.Nil, err
	}
	var id uuid.UUID
	err = s.pool.QueryRow(ctx,
		`INSERT INTO users (email, password_hash, role) VALUES ($1, $2, $3) RETURNING id`,
		email, passwordHash, r,
	).Scan(&id)
	if err == nil {
		return id, nil
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return uuid.Nil, ErrDuplicateEmail
	}
	return uuid.Nil, err
}

func (s *Store) UserByEmail(ctx context.Context, email string) (uuid.UUID, string, string, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	var id uuid.UUID
	var hash, role string
	err := s.pool.QueryRow(ctx,
		`SELECT id, password_hash, role FROM users WHERE email = $1 AND deleted_at IS NULL`,
		email,
	).Scan(&id, &hash, &role)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, "", "", ErrInvalidCredentials
	}
	if err != nil {
		return uuid.Nil, "", "", err
	}
	return id, hash, role, nil
}

func (s *Store) ListUsers(ctx context.Context, limit int, after *UserListCursor, emailSearch string) ([]AuthUserPublic, bool, error) {
	fetch := limit + 1
	emailSearch = strings.TrimSpace(strings.ToLower(emailSearch))
	var afterID *uuid.UUID
	var afterCreated *time.Time
	if after != nil {
		id := after.ID
		t := after.CreatedAt
		afterID = &id
		afterCreated = &t
	}
	rows, err := s.pool.Query(ctx, `
			SELECT id, email, role, created_at, updated_at
			FROM users
			WHERE deleted_at IS NULL
			  AND ($2::text = '' OR strpos(lower(email), $2) > 0)
			  AND ($3::uuid IS NULL OR (created_at, id) < ($4::timestamptz, $3::uuid))
			ORDER BY created_at DESC, id DESC
			LIMIT $1
		`, fetch, emailSearch, afterID, afterCreated,
	)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()

	var out []AuthUserPublic
	for rows.Next() {
		var u AuthUserPublic
		if err := rows.Scan(&u.ID, &u.Email, &u.Role, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, false, err
		}
		out = append(out, u)
	}
	if err := rows.Err(); err != nil {
		return nil, false, err
	}
	hasMore := len(out) > limit
	if hasMore {
		out = out[:limit]
	}
	return out, hasMore, nil
}

func (s *Store) UserByID(ctx context.Context, id uuid.UUID) (AuthUserPublic, error) {
	var u AuthUserPublic
	err := s.pool.QueryRow(ctx, `
		SELECT id, email, role, created_at, updated_at
		FROM users
		WHERE id = $1 AND deleted_at IS NULL
	`, id).Scan(&u.ID, &u.Email, &u.Role, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return AuthUserPublic{}, ErrUserNotFound
	}
	if err != nil {
		return AuthUserPublic{}, err
	}
	return u, nil
}

func (s *Store) UpdateUser(ctx context.Context, id uuid.UUID, email *string, passwordHash *string) error {
	if email == nil && passwordHash == nil {
		return fmt.Errorf("nothing to update")
	}
	if email != nil {
		*email = strings.TrimSpace(strings.ToLower(*email))
		if _, err := normalizeEmail(*email); err != nil {
			return err
		}
		var taken bool
		if err := s.pool.QueryRow(ctx,
			`SELECT EXISTS(SELECT 1 FROM users WHERE lower(email) = lower($1) AND id <> $2 AND deleted_at IS NULL)`,
			*email, id,
		).Scan(&taken); err != nil {
			return err
		}
		if taken {
			return ErrDuplicateEmail
		}
	}
	tag, err := s.pool.Exec(ctx, `
		UPDATE users SET
			email = COALESCE($2, email),
			password_hash = COALESCE($3, password_hash),
			updated_at = now()
		WHERE id = $1 AND deleted_at IS NULL
	`, id, email, passwordHash)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrDuplicateEmail
		}
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrUserNotFound
	}
	if passwordHash != nil {
		_ = revokeRefreshSessionsForUser(ctx, s.pool, id)
	}
	return nil
}

func (s *Store) UpdateUserRole(ctx context.Context, id uuid.UUID, role string) error {
	r, err := normalizePlatformRole(role)
	if err != nil {
		return err
	}
	tag, err := s.pool.Exec(ctx, `
		UPDATE users SET role = $2, updated_at = now()
		WHERE id = $1 AND deleted_at IS NULL
	`, id, r)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrUserNotFound
	}
	_ = revokeRefreshSessionsForUser(ctx, s.pool, id)
	return nil
}

func normalizePlatformRole(role string) (string, error) {
	switch strings.TrimSpace(strings.ToLower(role)) {
	case "user", "admin", "staff", "billing", "lab", "doctor", "nurse", "pharmacy", "board":
		return strings.TrimSpace(strings.ToLower(role)), nil
	default:
		return "", ErrInvalidPlatformRole
	}
}

func (s *Store) SoftDeleteUser(ctx context.Context, id uuid.UUID) error {
	tag, err := s.pool.Exec(ctx, `
		UPDATE users SET deleted_at = now(), updated_at = now()
		WHERE id = $1 AND deleted_at IS NULL
	`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrUserNotFound
	}
	_ = revokeRefreshSessionsForUser(ctx, s.pool, id)
	return nil
}

func (s *Store) HardDeleteUser(ctx context.Context, id uuid.UUID) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrUserNotFound
	}
	return nil
}

func (s *Store) AnonymizeForGDPR(ctx context.Context, id uuid.UUID, newPasswordHash string) error {
	email := fmt.Sprintf("erased-%s@erased.invalid", id.String())
	tag, err := s.pool.Exec(ctx, `
		UPDATE users SET
			email = $2,
			password_hash = $3,
			deleted_at = now(),
			updated_at = now()
		WHERE id = $1 AND deleted_at IS NULL
	`, id, email, newPasswordHash)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrDuplicateEmail
		}
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrUserNotFound
	}
	_ = revokeRefreshSessionsForUser(ctx, s.pool, id)
	return nil
}
