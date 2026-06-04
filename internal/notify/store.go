package notify

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	n "ipd/pkg/notify"
)

type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) Enqueue(ctx context.Context, req n.EnqueueRequest) (n.Message, error) {
	if req.TenantSlug == "" || req.Recipient == "" || req.Body == "" {
		return n.Message{}, fmt.Errorf("tenant, recipient, and body are required")
	}
	if !req.Channel.Valid() {
		return n.Message{}, fmt.Errorf("invalid channel %q", req.Channel)
	}
	maxAttempts := req.MaxAttempts
	if maxAttempts <= 0 {
		maxAttempts = 5
	}
	payload := req.Payload
	if payload == nil {
		payload = map[string]any{}
	}
	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return n.Message{}, err
	}

	var id uuid.UUID
	err = s.pool.QueryRow(ctx, `
		INSERT INTO notification_messages (
			tenant_slug, idempotency_key, channel, provider, recipient, subject, body, payload, max_attempts
		) VALUES ($1, NULLIF($2, ''), $3, NULLIF($4, ''), $5, NULLIF($6, ''), $7, $8::jsonb, $9)
		ON CONFLICT (tenant_slug, idempotency_key) WHERE idempotency_key IS NOT NULL AND idempotency_key <> ''
		DO UPDATE SET updated_at = notification_messages.updated_at
		RETURNING id`,
		req.TenantSlug, req.IdempotencyKey, string(req.Channel), req.Provider, req.Recipient,
		req.Subject, req.Body, payloadJSON, maxAttempts,
	).Scan(&id)
	if err != nil {
		return n.Message{}, err
	}
	return s.GetByID(ctx, id.String())
}

func (s *Store) GetByID(ctx context.Context, id string) (n.Message, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return n.Message{}, fmt.Errorf("invalid id: %w", err)
	}
	row := s.pool.QueryRow(ctx, `
		SELECT id, tenant_slug, COALESCE(idempotency_key, ''), channel, COALESCE(provider, ''),
			recipient, COALESCE(subject, ''), body, payload, status, COALESCE(provider_message_id, ''),
			COALESCE(last_error, ''), attempt_count, max_attempts, next_retry_at, ack_deadline_at,
			acknowledged_at, dlq_at, created_at, updated_at
		FROM notification_messages WHERE id = $1`, uid)
	return scanMessage(row)
}

func scanMessage(row pgx.Row) (n.Message, error) {
	var m n.Message
	var id uuid.UUID
	var channel, status string
	var payload []byte
	err := row.Scan(
		&id, &m.TenantSlug, &m.IdempotencyKey, &channel, &m.Provider,
		&m.Recipient, &m.Subject, &m.Body, &payload, &status, &m.ProviderMessageID,
		&m.LastError, &m.AttemptCount, &m.MaxAttempts, &m.NextRetryAt, &m.AckDeadlineAt,
		&m.AcknowledgedAt, &m.DLQAt, &m.CreatedAt, &m.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return n.Message{}, fmt.Errorf("notification not found")
		}
		return n.Message{}, err
	}
	m.ID = id.String()
	m.Channel = n.Channel(channel)
	m.Status = n.Status(status)
	m.Payload = payload
	return m, nil
}

// TryMarkSending moves pending/retry_scheduled -> sending (Kafka path, idempotent).
func (s *Store) TryMarkSending(ctx context.Context, messageID string) (bool, error) {
	uid, err := uuid.Parse(messageID)
	if err != nil {
		return false, err
	}
	tag, err := s.pool.Exec(ctx, `
		UPDATE notification_messages
		SET status = 'sending', updated_at = now()
		WHERE id = $1 AND status IN ('pending', 'retry_scheduled')`, uid)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func (s *Store) MarkCancelled(ctx context.Context, messageID, reason string) error {
	uid, err := uuid.Parse(messageID)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `
		UPDATE notification_messages
		SET status = 'cancelled', last_error = $2, updated_at = now()
		WHERE id = $1 AND status NOT IN ('delivered', 'dlq')`, uid, reason)
	return err
}

// ClaimSendable locks messages ready to send or retry (Postgres poll fallback).
func (s *Store) ClaimSendable(ctx context.Context, limit int) ([]n.Message, error) {
	if limit <= 0 {
		limit = 20
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	rows, err := tx.Query(ctx, `
		SELECT id FROM notification_messages
		WHERE (
			status IN ('pending', 'retry_scheduled')
			AND (next_retry_at IS NULL OR next_retry_at <= now())
		)
		ORDER BY created_at
		FOR UPDATE SKIP LOCKED
		LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		ids = append(ids, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		_ = tx.Commit(ctx)
		return nil, nil
	}
	_, err = tx.Exec(ctx, `
		UPDATE notification_messages
		SET status = 'sending', updated_at = now()
		WHERE id = ANY($1)`, ids)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	out := make([]n.Message, 0, len(ids))
	for _, id := range ids {
		m, err := s.GetByID(ctx, id.String())
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, nil
}

// ClaimAckExpired requeues sent messages that never received acknowledgement.
func (s *Store) ClaimAckExpired(ctx context.Context, limit int) ([]n.Message, error) {
	if limit <= 0 {
		limit = 20
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	rows, err := tx.Query(ctx, `
		SELECT id FROM notification_messages
		WHERE status = 'sent'
		  AND acknowledged_at IS NULL
		  AND ack_deadline_at IS NOT NULL
		  AND ack_deadline_at <= now()
		ORDER BY ack_deadline_at
		FOR UPDATE SKIP LOCKED
		LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		ids = append(ids, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		_ = tx.Commit(ctx)
		return nil, nil
	}
	_, err = tx.Exec(ctx, `
		UPDATE notification_messages
		SET status = 'sending', updated_at = now()
		WHERE id = ANY($1)`, ids)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	out := make([]n.Message, 0, len(ids))
	for _, id := range ids {
		m, err := s.GetByID(ctx, id.String())
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, nil
}

func (s *Store) LogAttempt(ctx context.Context, messageID string, attempt int, provider string, ok bool, providerMsgID, errText string) error {
	uid, err := uuid.Parse(messageID)
	if err != nil {
		return err
	}
	status := "failure"
	if ok {
		status = "success"
	}
	_, err = s.pool.Exec(ctx, `
		INSERT INTO notification_delivery_attempts (message_id, attempt_number, provider, status, provider_msg_id, error_text)
		VALUES ($1, $2, $3, $4, NULLIF($5, ''), NULLIF($6, ''))`,
		uid, attempt, provider, status, providerMsgID, errText)
	return err
}

func (s *Store) MarkDelivered(ctx context.Context, messageID, providerMsgID string) error {
	uid, err := uuid.Parse(messageID)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `
		UPDATE notification_messages
		SET status = 'delivered',
		    provider_message_id = COALESCE(NULLIF($2, ''), provider_message_id),
		    acknowledged_at = COALESCE(acknowledged_at, now()),
		    last_error = NULL,
		    updated_at = now()
		WHERE id = $1`, uid, providerMsgID)
	return err
}

func (s *Store) MarkSentAwaitingAck(ctx context.Context, messageID, providerMsgID string, ackDeadline time.Time) error {
	uid, err := uuid.Parse(messageID)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `
		UPDATE notification_messages
		SET status = 'sent',
		    provider_message_id = $2,
		    ack_deadline_at = $3,
		    last_error = NULL,
		    updated_at = now()
		WHERE id = $1`, uid, providerMsgID, ackDeadline)
	return err
}

func (s *Store) ScheduleRetry(ctx context.Context, messageID string, attempt int, errText string, nextRetry time.Time) error {
	uid, err := uuid.Parse(messageID)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `
		UPDATE notification_messages
		SET status = 'retry_scheduled',
		    attempt_count = $2,
		    last_error = $3,
		    next_retry_at = $4,
		    updated_at = now()
		WHERE id = $1`, uid, attempt, errText, nextRetry)
	return err
}

func (s *Store) MoveToDLQ(ctx context.Context, messageID, errText string) error {
	uid, err := uuid.Parse(messageID)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `
		UPDATE notification_messages
		SET status = 'dlq',
		    last_error = $2,
		    dlq_at = now(),
		    updated_at = now()
		WHERE id = $1`, uid, errText)
	return err
}

func (s *Store) AcknowledgeByProviderMessageID(ctx context.Context, providerMsgID string) (int64, error) {
	providerMsgID = strings.TrimSpace(providerMsgID)
	if providerMsgID == "" {
		return 0, fmt.Errorf("provider_message_id required")
	}
	tag, err := s.pool.Exec(ctx, `
		UPDATE notification_messages
		SET status = 'delivered',
		    acknowledged_at = now(),
		    last_error = NULL,
		    updated_at = now()
		WHERE provider_message_id = $1 AND status IN ('sent', 'delivered')`, providerMsgID)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

func (s *Store) Acknowledge(ctx context.Context, messageID, providerMsgID string) error {
	uid, err := uuid.Parse(messageID)
	if err != nil {
		return err
	}
	tag, err := s.pool.Exec(ctx, `
		UPDATE notification_messages
		SET status = 'delivered',
		    acknowledged_at = now(),
		    provider_message_id = COALESCE(NULLIF($2, ''), provider_message_id),
		    last_error = NULL,
		    updated_at = now()
		WHERE id = $1 AND status IN ('sent', 'delivered')`, uid, providerMsgID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("notification not found or not awaiting acknowledgement")
	}
	return nil
}

func (s *Store) IncrementAttempt(ctx context.Context, messageID string) (int, error) {
	uid, err := uuid.Parse(messageID)
	if err != nil {
		return 0, err
	}
	var attempt int
	err = s.pool.QueryRow(ctx, `
		UPDATE notification_messages
		SET attempt_count = attempt_count + 1, updated_at = now()
		WHERE id = $1
		RETURNING attempt_count`, uid).Scan(&attempt)
	return attempt, err
}
