#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"

# --- backend: go vet + go fix ---
(
  cd "$repo_root/backend"
  go fix ./...
  go vet ./...
)
echo "Backend lint/vet completed."

# --- frontend: ESLint via dockerized node so we don't depend on a
# host node install (matches Dockerfile + CI). ---
docker run --rm \
  -v "$repo_root/frontend:/app" \
  -w /app \
  node:24-alpine sh -c "npm ci --no-audit --no-fund > /dev/null 2>&1 && npm run lint"
echo "Frontend lint completed."
