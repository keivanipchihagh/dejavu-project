#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/../backend"

go fix ./...
go vet ./...
echo "Linting and vetting completed."
