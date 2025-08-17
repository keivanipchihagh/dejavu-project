#!/usr/bin/env bash
set -euo pipefail

# Usage: ./test.sh <service_name>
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

echo "Running tests for service: $service_name"
echo "Service path: $service_path"

# Change to service directory and run tests
cd "$service_path"
echo "Running Go tests..."
go test -v ./...
cd - > /dev/null

echo "Tests completed successfully for $service_name"
