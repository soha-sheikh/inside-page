#!/usr/bin/env bash
# Run on EC2 after git pull (called from GitHub Actions deploy-ec2.yml).
set -euo pipefail

APP_DIR="${APP_DIR:-/opt/ipd}"
BRANCH="${DEPLOY_BRANCH:-main}"

cd "${APP_DIR}"

if [ ! -f docker-compose.yml ]; then
  echo "ERROR: ${APP_DIR}/docker-compose.yml not found"
  exit 1
fi

if [ ! -f .env ]; then
  echo "ERROR: ${APP_DIR}/.env missing — create from .env.example on the server (one-time)."
  exit 1
fi

echo "==> Fetch ${BRANCH}"
git fetch origin "${BRANCH}"
git reset --hard "origin/${BRANCH}"

echo "==> Docker Compose build & up"
docker compose up -d --build

echo "==> Prune unused images (optional cleanup)"
docker image prune -f || true

echo "==> Service status"
docker compose ps

echo "==> Health check (Kong on loopback)"
curl -fsS http://127.0.0.1:8000/healthz
echo ""
echo "Deploy OK at $(date -u +%Y-%m-%dT%H:%M:%SZ)"
