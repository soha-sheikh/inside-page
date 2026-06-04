CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- Auth service owns identity only; no tenant/org coupling here (atomic service boundary).
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX users_email_idx ON users (email);
