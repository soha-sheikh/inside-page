-- Opaque refresh tokens (hashed at rest); rotation on each successful refresh.
CREATE TABLE refresh_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token_hash TEXT NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX refresh_sessions_user_active_idx ON refresh_sessions (user_id)
    WHERE revoked_at IS NULL;

CREATE INDEX refresh_sessions_expires_active_idx ON refresh_sessions (expires_at)
    WHERE revoked_at IS NULL;

COMMENT ON TABLE refresh_sessions IS 'Long-lived refresh credentials; only SHA-256 hashes of opaque tokens are stored.';
