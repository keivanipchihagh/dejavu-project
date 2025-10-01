#!/usr/bin/env bash
set -euo pipefail

# Remove all existing mock files
find . -name "*_mock.go" -type f -delete

# Generate new mock files
go generate ./...