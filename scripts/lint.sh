#!/usr/bin/env bash
set -euo pipefail

echo "Running Go vet"
go vet ./...
echo "Linting completed."
