#!/usr/bin/env bash
set -euo pipefail

# Usage: ./lint.sh <service_name>
if [ $# -eq 0 ]; then
    echo "Error: Service name is required" >&2
    echo "Usage: $0 <service_name>" >&2
    exit 1
fi

service_name="$1"
service_path="./services/$service_name"

# Check if service directory exists
if [ ! -d "$service_path" ]; then
    echo "Error: Service directory '$service_path' does not exist" >&2
    exit 1
fi

echo "Running linting for service: $service_name"
echo "Service path: $service_path"

# Run golangci-lint from the root directory
echo "Running golangci-lint..."
golangci-lint run

# Run Go vet for the specific service
echo "Running Go vet for $service_name..."
cd "$service_path"
go vet ./...
cd - > /dev/null

echo "Linting completed successfully for $service_name"
