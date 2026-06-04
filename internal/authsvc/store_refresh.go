package authsvc

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// CreateRefreshSession inserts a new refresh session and returns the one-time plaintext token.
func (s *Store) CreateRefreshSession(ctx context.Context, userID uuid.UUID) (plaintext string, expiresAt time.Time, err error) {
	var raw [32]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", time.Time{}, err
	}
	plaintext = base64.RawURLEncoding.EncodeToString(raw[:])
	hash := refreshTokenHash(plaintext)
	expiresAt = time.Now().UTC().Add(defaultRefreshTTL)
	_, err = s.pool.Exec(ctx,
		`INSERT INTO refresh_sessions (user_id, token_hash, expires_at) VALUES ($1, $2, $3)`,
		userID, hash, expiresAt,
	)
	if err != nil {
		return "", time.Time{}, err
	}
	return plaintext, expiresAt, nil
}

// RotateRefreshSession validates a refresh token, revokes that session, issues a new session (rotation), and returns the user id and role for a new access token.
func (s *Store) RotateRefreshSession(ctx context.Context, plaintext string) (userID uuid.UUID, role string, newPlaintext string, newExpiresAt time.Time, err error) {
	if plaintext == "" {
		return uuid.Nil, "", "", time.Time{}, ErrInvalidRefreshToken
	}
	hash := refreshTokenHash(plaintext)

	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return uuid.Nil, "", "", time.Time{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var sessionID uuid.UUID
	err = tx.QueryRow(ctx, `
		SELECT rs.id, rs.user_id, u.role
		FROM refresh_sessions rs
		JOIN users u ON u.id = rs.user_id AND u.deleted_at IS NULL
		WHERE rs.token_hash = $1 AND rs.revoked_at IS NULL AND rs.expires_at > now()
		FOR UPDATE OF rs
	`, hash).Scan(&sessionID, &userID, &role)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, "", "", time.Time{}, ErrInvalidRefreshToken
	}
	if err != nil {
		return uuid.Nil, "", "", time.Time{}, err
	}
	if _, err := tx.Exec(ctx, `UPDATE refresh_sessions SET revoked_at = now() WHERE id = $1`, sessionID); err != nil {
		return uuid.Nil, "", "", time.Time{}, err
	}

	var raw [32]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return uuid.Nil, "", "", time.Time{}, err
	}
	newPlaintext = base64.RawURLEncoding.EncodeToString(raw[:])
	newHash := refreshTokenHash(newPlaintext)
	newExpiresAt = time.Now().UTC().Add(defaultRefreshTTL)
	if _, err := tx.Exec(ctx,
		`INSERT INTO refresh_sessions (user_id, token_hash, expires_at) VALUES ($1, $2, $3)`,
		userID, newHash, newExpiresAt,
	); err != nil {
		return uuid.Nil, "", "", time.Time{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return uuid.Nil, "", "", time.Time{}, err
	}
	return userID, role, newPlaintext, newExpiresAt, nil
}

func revokeRefreshSessionsForUser(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) error {
	_, err := pool.Exec(ctx,
		`UPDATE refresh_sessions SET revoked_at = now() WHERE user_id = $1 AND revoked_at IS NULL`,
		userID,
	)
	return err
}

// RevokeAllRefreshSessions revokes every active refresh session for the user (global logout).
func (s *Store) RevokeAllRefreshSessions(ctx context.Context, userID uuid.UUID) error {
	return revokeRefreshSessionsForUser(ctx, s.pool, userID)
}

// RevokeRefreshSession revokes a single refresh session by plaintext token (no access JWT required).
func (s *Store) RevokeRefreshSession(ctx context.Context, plaintext string) error {
	if plaintext == "" {
		return ErrInvalidRefreshToken
	}
	tag, err := s.pool.Exec(ctx, `
		UPDATE refresh_sessions SET revoked_at = now()
		WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > now()
	`, refreshTokenHash(plaintext))
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrInvalidRefreshToken
	}
	return nil
}
