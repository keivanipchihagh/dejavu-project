#!/usr/bin/env bash
set -euo pipefail

service_name="$1"
service_path="./services/$service_name"

echo "Running tests for service: $service_name"
(cd "$service_path" && go test -v ./...)
echo "Tests completed."
