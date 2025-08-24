#!/usr/bin/env bash
set -euo pipefail

# Usage: ./get_service_name.sh "<commit message>"
commit_msg="$1"

# Match "feat(service): msg" or "fix(service): msg"
if [[ "$commit_msg" =~ ^([a-zA-Z]+)\(([a-zA-Z0-9_-]+)\):\s? ]]; then
  # BASH_REMATCH[2] is the service_name
  echo "${BASH_REMATCH[2]}"
else
  echo "Error: Invalid commit message format: `$commit_msg`" >&2
  exit 1
fi