#!/usr/bin/env bash
set -euo pipefail

script_dir="$(cd "$(dirname "$0")" && pwd)"
root="$(cd "$script_dir/.." && pwd)"
coverage_dir="$root/.coverage"
coverage_file="$coverage_dir/coverage.out"

mkdir -p "$coverage_dir"

cd "$root/backend"
go test -v -coverprofile="$coverage_file" -covermode=atomic ./services/...
echo "Tests completed."
