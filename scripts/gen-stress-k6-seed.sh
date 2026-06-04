#!/usr/bin/env bash
# Emit JSON {"rows":[{"slug","hospital_id","patient_id"},...]} for k6 flood (multi-chain / multi-hospital).
#
# Usage:
#   ./scripts/gen-stress-k6-seed.sh [output.json]
# Env:
#   STRESS_DATABASE_URL  default postgres://ipd:ipd@127.0.0.1:5432/ipd?sslmode=disable
#   STRESS_SEED_LIMIT    default 500
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
OUT="${1:-$ROOT/scripts/stress-k6-seed.generated.json}"
URL="${STRESS_DATABASE_URL:-postgres://ipd:ipd@127.0.0.1:5432/ipd?sslmode=disable}"
LIM="${STRESS_SEED_LIMIT:-500}"

if ! command -v psql >/dev/null 2>&1; then
  echo '{"rows":[]}' >"$OUT"
  echo "WARN: psql not found; wrote empty rows to $OUT" >&2
  exit 0
fi

psql "$URL" -v ON_ERROR_STOP=1 -At -F'|' -c "
SELECT t.slug, h.id::text, p.id::text
FROM patients p
INNER JOIN hospitals h ON h.id = p.hospital_id
INNER JOIN tenants t ON t.id = h.tenant_id
WHERE t.slug = 'demo' OR t.slug LIKE 'stress-%'
ORDER BY random()
LIMIT ${LIM};
" | python3 -c "
import sys, json
rows = []
for line in sys.stdin:
    line = line.strip()
    if not line:
        continue
    parts = line.split('|')
    if len(parts) < 3:
        continue
    rows.append({'slug': parts[0], 'hospital_id': parts[1], 'patient_id': parts[2]})
json.dump({'rows': rows}, sys.stdout)
" >"$OUT"

ROWS="$(python3 -c "import json; print(len(json.load(open('$OUT'))['rows']))")"
echo "Wrote $OUT ($ROWS rows)" >&2
