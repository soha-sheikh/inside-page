#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

# Prefer Docker Compose Postgres (fast) when the daemon is available; tests still fall back to embedded-postgres.
if command -v docker >/dev/null 2>&1 && docker info >/dev/null 2>&1; then
	docker compose up -d postgres
	for _ in $(seq 1 60); do
		if docker compose exec -T postgres pg_isready -U ipd -d ipd >/dev/null 2>&1; then
			break
		fi
		sleep 1
	done
fi

# Exclude cmd/api (main only) and internal/testutil (embedded Postgres bootstrap is integration-only
# and skews statement-weighted totals). All product logic remains under the other internal packages.
coverpkg="$(go list ./internal/... | grep -v '/internal/testutil$' | tr '\n' ',' | sed 's/,$//')"

go test ./internal/... ./migrations/... -count=1 -timeout=25m \
	-coverprofile=coverage.out -covermode=atomic -coverpkg="$coverpkg"

total_line="$(go tool cover -func=coverage.out | awk '/^total:/ {print $3}')"
pct="${total_line%\%}"

awk -v p="$pct" 'BEGIN {
  if (p+0 >= 90.0) exit 0
  print "coverage " p "% is below 90% (see coverage.out)" > "/dev/stderr"
  exit 1
}'

echo "coverage OK: ${pct}% (cmd/api and internal/testutil excluded from -coverpkg)"
