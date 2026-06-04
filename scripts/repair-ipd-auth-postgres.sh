#!/bin/sh
# Fix ipd_auth role/password + database on an EXISTING Postgres volume (init scripts only run once).
# Usage from repo root with stack up: ./scripts/repair-ipd-auth-postgres.sh
set -eu

docker compose exec -T postgres psql -v ON_ERROR_STOP=1 --username ipd --dbname ipd <<'EOSQL'
DO $$
BEGIN
  IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'ipd_auth') THEN
    CREATE ROLE ipd_auth LOGIN PASSWORD 'ipd_auth';
  END IF;
END
$$;
ALTER ROLE ipd_auth WITH LOGIN PASSWORD 'ipd_auth';
EOSQL

if ! docker compose exec -T postgres psql -U ipd -d ipd -tAc "SELECT 1 FROM pg_database WHERE datname='ipd_auth'" | grep -qx 1; then
	docker compose exec -T postgres psql -v ON_ERROR_STOP=1 -U ipd -d ipd -c "CREATE DATABASE ipd_auth OWNER ipd_auth"
fi

docker compose exec -T postgres psql -v ON_ERROR_STOP=1 --username ipd --dbname ipd_auth <<'EOSQL'
ALTER SCHEMA public OWNER TO ipd_auth;
GRANT ALL ON SCHEMA public TO ipd_auth;
GRANT CONNECT ON DATABASE ipd_auth TO ipd;
EOSQL

echo "ipd_auth role and ipd_auth database are ready."
