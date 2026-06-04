-- HTTP Idempotency-Key replay cache for the platform API (mutating requests only).
CREATE TABLE idempotency_requests (
    key_hash TEXT NOT NULL,
    fingerprint TEXT NOT NULL,
    processing BOOLEAN NOT NULL DEFAULT TRUE,
    status_code INT,
    response_headers JSONB,
    response_body BYTEA,
    started_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at TIMESTAMPTZ,
    PRIMARY KEY (key_hash, fingerprint)
);

CREATE INDEX idempotency_requests_completed_cleanup_idx
    ON idempotency_requests (completed_at)
    WHERE completed_at IS NOT NULL;

COMMENT ON TABLE idempotency_requests IS 'Caches replay responses for Idempotency-Key + request fingerprint (see pkg/idempotency).';
