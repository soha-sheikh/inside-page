#!/usr/bin/env bash
# Run role journeys (k6) then optional 100k-request flood. Requires: k6 (brew install k6)
#
# Usage (from repo root):
#   ./scripts/run-stress-k6.sh
#   STRESS_BASE=http://127.0.0.1:8000 ./scripts/run-stress-k6.sh          # through Kong after raising limits
#   STRESS_JOURNEYS_ONLY=1 ./scripts/run-stress-k6.sh                      # smoke journeys only
#   STRESS_FLOOD_ONLY=1 STRESS_FLOOD_VUS=800 STRESS_FLOOD_ITERATIONS=200000 ./scripts/run-stress-k6.sh
#
# Env:
#   STRESS_BASE            platform API (default http://127.0.0.1:8080). Login uses STRESS_AUTH_BASE unless unset.
#   STRESS_AUTH_BASE       auth service for POST /v1/auth/login (default: same as STRESS_BASE on :8000, else :8081)
#   STRESS_PASSWORD        default DemoHospital123!
#   TENANT_SLUG            default demo
#   STRESS_SEED_FILE       optional path to JSON from ./scripts/gen-stress-k6-seed.sh
#   STRESS_GEN_SEED        set to 1 to run gen-stress-k6-seed.sh before flood (needs psql + STRESS_DATABASE_URL)
#   STRESS_FLOOD_VUS       concurrent workers for flood only (default 400). Avoid exporting K6_VUS — k6 applies it to every script.
#   STRESS_FLOOD_ITERATIONS total flood iterations (default 100000). Board: 10000000 via scripts/run-stress-k6-board.sh
#   STRESS_FLOOD_MAX_DURATION k6 scenario cap (default 24h inside stress-k6-flood.js)
#   STRESS_AUTH_CHURN_PCT  0–100: % of flood iterations that also POST /v1/auth/login (Redis on auth)
#   STRESS_JWT_REFRESH_MS  flood re-login interval per role/VU (default 14m; access JWT TTL is 15m)
#   STRESS_K6_SUMMARY      if set, k6 writes --summary-export JSON (good for board decks)
#   STRESS_JOURNEYS_ONLY   if 1, skip flood
#   STRESS_FLOOD_ONLY      if 1, skip journeys
#
# Note: STRESS_FLOOD_ITERATIONS=100000 is aggregate requests, shared across STRESS_FLOOD_VUS workers.
#       Literal 100k simultaneous connections needs distributed k6 / many machines.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

if ! command -v k6 >/dev/null 2>&1; then
  echo "ERROR: k6 not installed. Install: brew install k6" >&2
  exit 1
fi

export STRESS_BASE="${STRESS_BASE:-http://127.0.0.1:8080}"
export STRESS_PASSWORD="${STRESS_PASSWORD:-DemoHospital123!}"
export TENANT_SLUG="${TENANT_SLUG:-demo}"
# k6 reads K6_VUS / K6_ITERATIONS as global options and overrides every script (e.g. turns journeys into 100k×400).
_LEGACY_VUS="${K6_VUS:-}"
_LEGACY_ITER="${K6_ITERATIONS:-}"
unset K6_VUS K6_ITERATIONS 2>/dev/null || true
export STRESS_FLOOD_VUS="${STRESS_FLOOD_VUS:-${_LEGACY_VUS:-400}}"
export STRESS_FLOOD_ITERATIONS="${STRESS_FLOOD_ITERATIONS:-${_LEGACY_ITER:-100000}}"
unset _LEGACY_VUS _LEGACY_ITER

if [[ -z "${STRESS_AUTH_BASE:-}" ]]; then
  case "${STRESS_BASE}" in
    *:8000*) export STRESS_AUTH_BASE="$STRESS_BASE" ;;
    *:8080*) export STRESS_AUTH_BASE="${STRESS_BASE/%:8080/:8081}" ;;
    *) export STRESS_AUTH_BASE="$STRESS_BASE" ;;
  esac
fi

SEED_DEFAULT="$ROOT/scripts/stress-k6-seed.generated.json"
if [[ "${STRESS_GEN_SEED:-0}" == "1" ]]; then
  chmod +x "$ROOT/scripts/gen-stress-k6-seed.sh" 2>/dev/null || true
  "$ROOT/scripts/gen-stress-k6-seed.sh" "${STRESS_SEED_FILE:-$SEED_DEFAULT}"
fi
if [[ -n "${STRESS_SEED_FILE:-}" ]] && [[ -f "$STRESS_SEED_FILE" ]]; then
  export STRESS_SEED_FILE
elif [[ -f "$SEED_DEFAULT" ]]; then
  export STRESS_SEED_FILE="$SEED_DEFAULT"
else
  unset STRESS_SEED_FILE 2>/dev/null || true
fi

if [[ "${STRESS_FLOOD_ONLY:-0}" != "1" ]]; then
  echo "=== k6 journeys (all roles + ADT/lab/pharmacy/billing + negatives) ==="
  k6 run "$ROOT/scripts/stress-k6-journeys.js"
fi

if [[ "${STRESS_JOURNEYS_ONLY:-0}" != "1" ]]; then
  echo "=== k6 flood: ${STRESS_FLOOD_ITERATIONS} iterations, ${STRESS_FLOOD_VUS} VUs, platform=${STRESS_BASE} auth=${STRESS_AUTH_BASE} churn=${STRESS_AUTH_CHURN_PCT:-0}% ==="
  if [[ -n "${STRESS_K6_SUMMARY:-}" ]]; then
    mkdir -p "$(dirname "$STRESS_K6_SUMMARY")"
    echo "k6 summary export: $STRESS_K6_SUMMARY"
    k6 run --summary-export="$STRESS_K6_SUMMARY" "$ROOT/scripts/stress-k6-flood.js"
  else
    k6 run "$ROOT/scripts/stress-k6-flood.js"
  fi
fi

echo "Done."
