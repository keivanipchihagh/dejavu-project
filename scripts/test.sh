#!/usr/bin/env bash
set -euo pipefail

coverage_dir="./.coverage"
coverage_file="$coverage_dir/coverage.out"

# Create coverage directory if it doesn't exist
mkdir -p "$coverage_dir"

go test -v -coverprofile="$coverage_file" -covermode=atomic ./backend/services/...

echo "Coverage report generated: $coverage_file"
echo "Tests completed."
