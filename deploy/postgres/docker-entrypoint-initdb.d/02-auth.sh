#!/bin/sh
# POSIX sh (postgres:alpine has no bash). Runs only on first DB init (empty data dir).
set -eu

psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<'EOSQL'
DO $$
BEGIN
  IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'ipd_auth') THEN
    CREATE ROLE ipd_auth LOGIN PASSWORD 'ipd_auth';
  END IF;
END
$$;
ALTER ROLE ipd_auth WITH LOGIN PASSWORD 'ipd_auth';
EOSQL

if ! psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" -tAc "SELECT 1 FROM pg_database WHERE datname='ipd_auth'" | grep -qx 1; then
	psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" -c "CREATE DATABASE ipd_auth OWNER ipd_auth"
fi

psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname ipd_auth <<'EOSQL'
ALTER SCHEMA public OWNER TO ipd_auth;
GRANT ALL ON SCHEMA public TO ipd_auth;
GRANT CONNECT ON DATABASE ipd_auth TO ipd;
EOSQL
