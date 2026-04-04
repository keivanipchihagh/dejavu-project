#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/../backend"

# Ensure mockgen is on PATH (GOPATH/bin or GOBIN)
export PATH="$(go env GOPATH)/bin:$(go env GOBIN):$PATH"

# Install mockgen if not present
if ! command -v mockgen &>/dev/null; then
	echo "Installing mockgen..."
	go install github.com/golang/mock/mockgen@v1.6.0
fi

# Remove all existing mock files
find . -name "*_mock.go" -type f -delete

# Generate mock files
go generate ./...
echo "Mock files generated."
