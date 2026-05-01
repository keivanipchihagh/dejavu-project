#!/usr/bin/env bash
# Pre-commit hook: runs lint on the parts of the tree that have staged
# changes. Skips work when nothing relevant is staged so commits in
# unrelated areas (docs, scripts, .claude/) don't pay the lint tax.
#
# Install via `make hooks` from the repo root.
set -euo pipefail

repo_root="$(git rev-parse --show-toplevel)"
cd "$repo_root"

# --- collect staged files (added | copied | modified) ---
staged="$(git diff --cached --name-only --diff-filter=ACM)"

# Bail early if nothing is staged (e.g. `git commit --amend` with no changes).
[ -z "$staged" ] && exit 0

frontend_changed=0
backend_changed=0
while IFS= read -r f; do
  case "$f" in
    frontend/*) frontend_changed=1 ;;
    backend/*)  backend_changed=1 ;;
  esac
done <<< "$staged"

# --- frontend: ESLint ---
if [ "$frontend_changed" -eq 1 ]; then
  echo "→ pre-commit: lint frontend"
  if ! docker run --rm \
      -v "$repo_root/frontend:/app" \
      -w /app \
      node:24-alpine sh -c "npm ci --no-audit --no-fund > /dev/null 2>&1 && npm run lint"; then
    echo "✗ frontend lint failed — fix the errors above and re-stage"
    exit 1
  fi
fi

# --- backend: go vet ---
if [ "$backend_changed" -eq 1 ]; then
  echo "→ pre-commit: lint backend"
  if ! (cd backend && go vet ./...); then
    echo "✗ backend vet failed — fix the errors above and re-stage"
    exit 1
  fi
fi

exit 0
