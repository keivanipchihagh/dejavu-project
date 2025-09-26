#!/usr/bin/env bash
set -euo pipefail

service_name="$1"
service_path="./services/$service_name"
coverage_dir="./coverage"
coverage_file="$coverage_dir/${service_name}_coverage.out"

# Create coverage directory if it doesn't exist
mkdir -p "$coverage_dir"

echo "Running tests with coverage for service: $service_name"
(cd "$service_path" && go test -v -coverprofile="../../$coverage_file" -covermode=atomic ./...)

echo "Coverage report generated: $coverage_file"
echo "Tests completed."
