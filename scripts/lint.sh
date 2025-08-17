#!/usr/bin/env bash
set -euo pipefail

service_name="$1"
service_path="./services/$service_name"

echo "Running Go vet for service: $service_name"
(cd "$service_path" && go vet ./...)
echo "Linting completed."
