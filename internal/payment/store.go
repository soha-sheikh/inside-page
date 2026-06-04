package payment

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	p "ipd/pkg/payment"
)

type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

func (s *Store) Create(ctx context.Context, req p.CreateIntentRequest) (p.Intent, error) {
	if req.TenantSlug == "" || req.HospitalID == uuid.Nil {
		return p.Intent{}, fmt.Errorf("tenant and hospital are required")
	}
	if !req.Channel.Valid() {
		return p.Intent{}, fmt.Errorf("invalid channel %q", req.Channel)
	}
	if req.AmountCents <= 0 {
		return p.Intent{}, fmt.Errorf("amount_cents must be positive")
	}
	currency := req.Currency
	if currency == "" {
		currency = "INR"
	}
	maxAttempts := req.MaxAttempts
	if maxAttempts <= 0 {
		maxAttempts = 5
	}
	meta := req.Metadata
	if meta == nil {
		meta = map[string]any{}
	}
	metaJSON, err := json.Marshal(meta)
	if err != nil {
		return p.Intent{}, err
	}
	var billID *uuid.UUID
	if req.BillID != nil && *req.BillID != uuid.Nil {
		billID = req.BillID
	}

	var id uuid.UUID
	err = s.pool.QueryRow(ctx, `
		INSERT INTO payment_intents (
			tenant_slug, hospital_id, bill_id, idempotency_key, channel, provider,
			amount_cents, currency, payer_reference, metadata, max_attempts
		) VALUES ($1, $2, $3, NULLIF($4, ''), $5, NULLIF($6, ''), $7, $8, NULLIF($9, ''), $10::jsonb, $11)
		ON CONFLICT (tenant_slug, hospital_id, idempotency_key)
			WHERE idempotency_key IS NOT NULL AND idempotency_key <> ''
		DO UPDATE SET updated_at = payment_intents.updated_at
		RETURNING id`,
		req.TenantSlug, req.HospitalID, billID, req.IdempotencyKey, string(req.Channel), req.Provider,
		req.AmountCents, currency, req.PayerReference, metaJSON, maxAttempts,
	).Scan(&id)
	if err != nil {
		return p.Intent{}, err
	}
	return s.GetByID(ctx, id.String())
}

func (s *Store) GetByID(ctx context.Context, id string) (p.Intent, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return p.Intent{}, fmt.Errorf("invalid id: %w", err)
	}
	row := s.pool.QueryRow(ctx, `
		SELECT id, tenant_slug, hospital_id, bill_id, COALESCE(idempotency_key, ''),
			channel, COALESCE(provider, ''), amount_cents, currency, status,
			COALESCE(provider_payment_id, ''), COALESCE(checkout_url, ''), COALESCE(client_secret, ''),
			COALESCE(payer_reference, ''), metadata, COALESCE(last_error, ''),
			attempt_count, max_attempts, next_retry_at, expires_at, succeeded_at, dlq_at,
			created_at, updated_at
		FROM payment_intents WHERE id = $1`, uid)
	return scanIntent(row)
}

func (s *Store) GetByProviderPaymentID(ctx context.Context, provider, providerPaymentID string) (p.Intent, error) {
	row := s.pool.QueryRow(ctx, `
		SELECT id, tenant_slug, hospital_id, bill_id, COALESCE(idempotency_key, ''),
			channel, COALESCE(provider, ''), amount_cents, currency, status,
			COALESCE(provider_payment_id, ''), COALESCE(checkout_url, ''), COALESCE(client_secret, ''),
			COALESCE(payer_reference, ''), metadata, COALESCE(last_error, ''),
			attempt_count, max_attempts, next_retry_at, expires_at, succeeded_at, dlq_at,
			created_at, updated_at
		FROM payment_intents
		WHERE provider = $1 AND provider_payment_id = $2
		ORDER BY created_at DESC LIMIT 1`, provider, providerPaymentID)
	return scanIntent(row)
}

func scanIntent(row pgx.Row) (p.Intent, error) {
	var in p.Intent
	var id, hospitalID uuid.UUID
	var billID *uuid.UUID
	var channel, status string
	var meta []byte
	err := row.Scan(
		&id, &in.TenantSlug, &hospitalID, &billID, &in.IdempotencyKey,
		&channel, &in.Provider, &in.AmountCents, &in.Currency, &status,
		&in.ProviderPaymentID, &in.CheckoutURL, &in.ClientSecret,
		&in.PayerReference, &meta, &in.LastError,
		&in.AttemptCount, &in.MaxAttempts, &in.NextRetryAt, &in.ExpiresAt, &in.SucceededAt, &in.DLQAt,
		&in.CreatedAt, &in.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return p.Intent{}, fmt.Errorf("payment intent not found")
		}
		return p.Intent{}, err
	}
	in.ID = id.String()
	in.HospitalID = hospitalID.String()
	if billID != nil {
		in.BillID = billID.String()
	}
	in.Channel = p.Channel(channel)
	in.Status = p.Status(status)
	in.Metadata = meta
	return in, nil
}

func (s *Store) TryMarkProcessing(ctx context.Context, intentID string) (bool, error) {
	uid, err := uuid.Parse(intentID)
	if err != nil {
		return false, err
	}
	tag, err := s.pool.Exec(ctx, `
		UPDATE payment_intents
		SET status = 'processing', updated_at = now()
		WHERE id = $1 AND status IN ('pending', 'retry_scheduled')`, uid)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func (s *Store) IncrementAttempt(ctx context.Context, intentID string) (int, error) {
	uid, err := uuid.Parse(intentID)
	if err != nil {
		return 0, err
	}
	var n int
	err = s.pool.QueryRow(ctx, `
		UPDATE payment_intents
		SET attempt_count = attempt_count + 1, updated_at = now()
		WHERE id = $1 RETURNING attempt_count`, uid).Scan(&n)
	return n, err
}

func (s *Store) LogAttempt(ctx context.Context, intentID string, attempt int, provider string, ok bool, providerRef, errText string) error {
	uid, err := uuid.Parse(intentID)
	if err != nil {
		return err
	}
	st := "failure"
	if ok {
		st = "success"
	}
	_, err = s.pool.Exec(ctx, `
		INSERT INTO payment_attempts (intent_id, attempt_number, provider, status, provider_ref, error_text)
		VALUES ($1, $2, $3, $4, NULLIF($5, ''), NULLIF($6, ''))`,
		uid, attempt, provider, st, providerRef, errText)
	return err
}

func (s *Store) MarkRequiresAction(ctx context.Context, intentID, provider, providerPaymentID, checkoutURL, clientSecret string) error {
	uid, err := uuid.Parse(intentID)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `
		UPDATE payment_intents
		SET status = 'requires_action', provider = $2, provider_payment_id = $3,
			checkout_url = NULLIF($4, ''), client_secret = NULLIF($5, ''),
			updated_at = now()
		WHERE id = $1`, uid, provider, providerPaymentID, checkoutURL, clientSecret)
	return err
}

func (s *Store) MarkSucceeded(ctx context.Context, intentID, providerPaymentID string) error {
	uid, err := uuid.Parse(intentID)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `
		UPDATE payment_intents
		SET status = 'succeeded', provider_payment_id = COALESCE(NULLIF($2, ''), provider_payment_id),
			succeeded_at = now(), last_error = NULL, updated_at = now()
		WHERE id = $1 AND status NOT IN ('succeeded', 'cancelled')`, uid, providerPaymentID)
	return err
}

func (s *Store) ScheduleRetry(ctx context.Context, intentID string, attempt int, errText string, next time.Time) error {
	uid, err := uuid.Parse(intentID)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `
		UPDATE payment_intents
		SET status = 'retry_scheduled', last_error = $2, next_retry_at = $3, updated_at = now()
		WHERE id = $1`, uid, errText, next)
	return err
}

func (s *Store) MoveToDLQ(ctx context.Context, intentID, reason string) error {
	uid, err := uuid.Parse(intentID)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `
		UPDATE payment_intents
		SET status = 'dlq', last_error = $2, dlq_at = now(), updated_at = now()
		WHERE id = $1`, uid, reason)
	return err
}

func (s *Store) MarkCancelled(ctx context.Context, intentID, reason string) error {
	uid, err := uuid.Parse(intentID)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `
		UPDATE payment_intents
		SET status = 'cancelled', last_error = $2, updated_at = now()
		WHERE id = $1 AND status NOT IN ('succeeded', 'dlq')`, uid, reason)
	return err
}

func (s *Store) SetProvider(ctx context.Context, intentID, provider string) error {
	uid, err := uuid.Parse(intentID)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `
		UPDATE payment_intents SET provider = $2, updated_at = now() WHERE id = $1`, uid, provider)
	return err
}

func (s *Store) ClaimProcessable(ctx context.Context, limit int) ([]p.Intent, error) {
	if limit <= 0 {
		limit = 20
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	rows, err := tx.Query(ctx, `
		SELECT id FROM payment_intents
		WHERE status IN ('pending', 'retry_scheduled')
		  AND (next_retry_at IS NULL OR next_retry_at <= now())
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
	if len(ids) == 0 {
		return nil, tx.Commit(ctx)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	out := make([]p.Intent, 0, len(ids))
	for _, id := range ids {
		in, err := s.GetByID(ctx, id.String())
		if err != nil {
			return nil, err
		}
		out = append(out, in)
	}
	return out, nil
}
