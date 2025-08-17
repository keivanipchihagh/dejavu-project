#!/usr/bin/env bash
set -euo pipefail

if [ $# -eq 0 ]; then
    echo "Error: Service name is required" >&2
    echo "Usage: $0 <service_name>" >&2
    exit 1
fi

service_name="$1"
service_path="./services/$service_name"

if [ ! -d "$service_path" ]; then
    echo "Error: Service directory '$service_path' does not exist" >&2
    exit 1
fi

echo "Running Go vet for service: $service_name"
cd "$service_path"
go vet ./...
cd - > /dev/null

echo "Linting completed successfully for $service_name"
