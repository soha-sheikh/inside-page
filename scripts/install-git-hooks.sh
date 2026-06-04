#!/usr/bin/env bash
# Install pre-commit + pre-push hooks (Go backend checks). Requires Python 3.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "${ROOT}"

run_pre_commit() {
  # Prefer module invocation — works when pip puts scripts in ~/Library/Python/X.Y/bin (not on PATH).
  if python3 -m pre_commit --version >/dev/null 2>&1; then
    python3 -m pre_commit "$@"
    return
  fi
  if command -v pre-commit >/dev/null 2>&1; then
    pre-commit "$@"
    return
  fi
  return 127
}

if ! run_pre_commit --version >/dev/null 2>&1; then
  echo "Installing pre-commit (pip --user)..."
  python3 -m pip install --user pre-commit
fi

if ! run_pre_commit --version >/dev/null 2>&1; then
  echo "ERROR: pre-commit not available."
  echo "Try: python3 -m pip install --user pre-commit"
  echo "Then: python3 -m pre_commit install"
  exit 1
fi

run_pre_commit install
run_pre_commit install --hook-type pre-push

echo "Git hooks installed ($(run_pre_commit --version))."
echo "  commit: go fmt, go vet, yaml/whitespace checks"
echo "  push:   go test ./... -short"
echo ""
echo "Bypass (emergency only): git push --no-verify"
echo "Remote enforcement: enable branch protection requiring CI status check on main."
