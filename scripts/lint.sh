#!/usr/bin/env bash
set -euo pipefail

echo "Running Go Fix"
go fix ./...
echo "Fixing completed."

echo "Running Go vet"
go vet ./...
echo "Linting completed."
