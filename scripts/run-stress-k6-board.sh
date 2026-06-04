#!/usr/bin/env bash
# Board / exec stress pack: 10M platform flood + optional auth churn (Redis) + JSON summary for slides.
#
# Prereq: stack up (api :8080, auth :8081, postgres). k6: brew install k6
#
# Usage:
#   ./scripts/run-stress-k6-board.sh
#
# Override examples:
#   STRESS_FLOOD_ITERATIONS=20000000 STRESS_FLOOD_VUS=600 ./scripts/run-stress-k6-board.sh
#   STRESS_BASE=http://127.0.0.1:8000 ./scripts/run-stress-k6-board.sh   # through Kong
#
# Output:
#   Writes k6 JSON summary to STRESS_K6_SUMMARY (default under ./tmp/ in repo).
#
# Wall time: ~10M reqs at ~3k/s ≈ 55 min on a warm local stack (varies). Plan 1–2h buffer.
#
# Tip: set HTTP_ACCESS_LOG=0 in .env and recreate api/auth so Gin does not print one line per request
# (Docker Desktop log UI often goes blank after ~1M lines).
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
mkdir -p "$ROOT/tmp"
export STRESS_FLOOD_ITERATIONS="${STRESS_FLOOD_ITERATIONS:-10000000}"
export STRESS_FLOOD_VUS="${STRESS_FLOOD_VUS:-400}"
export STRESS_AUTH_CHURN_PCT="${STRESS_AUTH_CHURN_PCT:-2}"
export STRESS_FLOOD_ONLY=1
export STRESS_FLOOD_MAX_DURATION="${STRESS_FLOOD_MAX_DURATION:-24h}"
export STRESS_K6_SUMMARY="${STRESS_K6_SUMMARY:-$ROOT/tmp/k6-board-summary-$(date +%Y%m%d-%H%M%S).json}"

echo "Board stress: ${STRESS_FLOOD_ITERATIONS} iterations, ${STRESS_FLOOD_VUS} VUs, auth_churn=${STRESS_AUTH_CHURN_PCT}%"
echo "Summary export: ${STRESS_K6_SUMMARY}"
exec "$ROOT/scripts/run-stress-k6.sh"
