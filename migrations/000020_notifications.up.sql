-- Outbound notification queue with retry + DLQ (provider-agnostic).
CREATE TABLE IF NOT EXISTS notification_messages (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_slug         TEXT NOT NULL,
    idempotency_key     TEXT,
    channel             TEXT NOT NULL CHECK (channel IN ('email', 'sms', 'push')),
    provider            TEXT,
    recipient           TEXT NOT NULL,
    subject             TEXT,
    body                TEXT NOT NULL,
    payload             JSONB NOT NULL DEFAULT '{}',
    status              TEXT NOT NULL DEFAULT 'pending'
        CHECK (status IN (
            'pending', 'sending', 'sent', 'delivered',
            'retry_scheduled', 'dlq', 'cancelled'
        )),
    provider_message_id TEXT,
    last_error          TEXT,
    attempt_count       INT NOT NULL DEFAULT 0,
    max_attempts        INT NOT NULL DEFAULT 5,
    next_retry_at       TIMESTAMPTZ,
    ack_deadline_at     TIMESTAMPTZ,
    acknowledged_at     TIMESTAMPTZ,
    dlq_at              TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS notification_messages_idempotency_uq
    ON notification_messages (tenant_slug, idempotency_key)
    WHERE idempotency_key IS NOT NULL AND idempotency_key <> '';

CREATE INDEX IF NOT EXISTS notification_messages_worker_idx
    ON notification_messages (status, next_retry_at, created_at)
    WHERE status IN ('pending', 'retry_scheduled');

CREATE INDEX IF NOT EXISTS notification_messages_ack_idx
    ON notification_messages (status, ack_deadline_at)
    WHERE status = 'sent' AND acknowledged_at IS NULL;

CREATE TABLE IF NOT EXISTS notification_delivery_attempts (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    message_id      UUID NOT NULL REFERENCES notification_messages (id) ON DELETE CASCADE,
    attempt_number  INT NOT NULL,
    provider        TEXT NOT NULL,
    status          TEXT NOT NULL CHECK (status IN ('success', 'failure')),
    provider_msg_id TEXT,
    error_text      TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS notification_delivery_attempts_message_idx
    ON notification_delivery_attempts (message_id, created_at DESC);

COMMENT ON TABLE notification_messages IS 'Durable outbound notification queue; DLQ when max retries exceeded or ack timeout.';
COMMENT ON COLUMN notification_messages.provider IS 'Optional override; empty uses active provider for channel from worker config.';
COMMENT ON COLUMN notification_messages.status IS 'sent = dispatched, awaiting delivery acknowledgement from provider/webhook.';
