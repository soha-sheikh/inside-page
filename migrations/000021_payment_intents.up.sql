-- Payment intents: gateway-agnostic checkout/settlement (Kafka + provider adapters).

CREATE TABLE IF NOT EXISTS payment_intents (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_slug         TEXT NOT NULL,
    hospital_id         UUID NOT NULL REFERENCES hospitals (id) ON DELETE CASCADE,
    bill_id             UUID REFERENCES patient_bills (id) ON DELETE SET NULL,
    idempotency_key     TEXT,
    channel             TEXT NOT NULL CHECK (channel IN ('cash', 'upi', 'card', 'netbanking', 'wallet', 'pos')),
    provider            TEXT,
    amount_cents        INT NOT NULL CHECK (amount_cents > 0),
    currency            TEXT NOT NULL DEFAULT 'INR',
    status              TEXT NOT NULL DEFAULT 'pending'
        CHECK (status IN (
            'pending', 'processing', 'requires_action', 'succeeded',
            'failed', 'cancelled', 'retry_scheduled', 'dlq'
        )),
    provider_payment_id TEXT,
    checkout_url        TEXT,
    client_secret       TEXT,
    payer_reference     TEXT,
    metadata            JSONB NOT NULL DEFAULT '{}',
    last_error          TEXT,
    attempt_count       INT NOT NULL DEFAULT 0,
    max_attempts        INT NOT NULL DEFAULT 5,
    next_retry_at       TIMESTAMPTZ,
    expires_at          TIMESTAMPTZ,
    succeeded_at        TIMESTAMPTZ,
    dlq_at              TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS payment_intents_idempotency_uq
    ON payment_intents (tenant_slug, hospital_id, idempotency_key)
    WHERE idempotency_key IS NOT NULL AND idempotency_key <> '';

CREATE INDEX IF NOT EXISTS payment_intents_worker_idx
    ON payment_intents (status, next_retry_at, created_at)
    WHERE status IN ('pending', 'retry_scheduled');

CREATE INDEX IF NOT EXISTS payment_intents_bill_idx
    ON payment_intents (bill_id) WHERE bill_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS payment_attempts (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    intent_id       UUID NOT NULL REFERENCES payment_intents (id) ON DELETE CASCADE,
    attempt_number  INT NOT NULL,
    provider        TEXT NOT NULL,
    status          TEXT NOT NULL CHECK (status IN ('success', 'failure')),
    provider_ref    TEXT,
    error_text      TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS payment_attempts_intent_idx
    ON payment_attempts (intent_id, created_at DESC);

-- Link gateway settlements to existing bill_payments ledger.
ALTER TABLE bill_payments
    ADD COLUMN IF NOT EXISTS payment_intent_id UUID REFERENCES payment_intents (id) ON DELETE SET NULL;

ALTER TABLE bill_payments DROP CONSTRAINT IF EXISTS bill_payments_method_check;
ALTER TABLE bill_payments
    ADD CONSTRAINT bill_payments_method_check
    CHECK (method IN ('cash', 'upi', 'card', 'netbanking', 'wallet', 'pos', 'gateway'));

CREATE UNIQUE INDEX IF NOT EXISTS bill_payments_intent_uq
    ON bill_payments (payment_intent_id)
    WHERE payment_intent_id IS NOT NULL;

COMMENT ON TABLE payment_intents IS 'Outbound payment orchestration; providers: razorpay, stripe, payu, manual, pos, log.';
COMMENT ON COLUMN payment_intents.status IS 'requires_action = awaiting UPI/card/POS completion or webhook.';
