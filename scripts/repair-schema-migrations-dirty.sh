#!/bin/sh
# Clear golang-migrate "dirty" state after a failed migration so the next app start can run Up again.
#
# Typical cause: one migration (e.g. 000008 seed) failed once; Postgres volume keeps dirty=true.
# From repo root with the postgres service up:
#   ./scripts/repair-schema-migrations-dirty.sh           # platform DB "ipd" (api)
#   ./scripts/repair-schema-migrations-dirty.sh ipd_auth # auth DB if auth logs the same error
#
# Disposable dev data (wipes all compose volumes): docker compose down -v
set -eu

DB="${1:-ipd}"

echo "schema_migrations before (database $DB):"
docker compose exec -T postgres psql -U ipd -d "$DB" -c "SELECT version, dirty FROM schema_migrations;"

docker compose exec -T postgres psql -v ON_ERROR_STOP=1 -U ipd -d "$DB" -c \
	"UPDATE schema_migrations SET version = GREATEST(version - 1, 0), dirty = false WHERE dirty = true;"

echo "schema_migrations after:"
docker compose exec -T postgres psql -U ipd -d "$DB" -c "SELECT version, dirty FROM schema_migrations;"

echo "Done. Restart services, e.g.: docker compose restart api"
