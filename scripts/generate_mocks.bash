#!/usr/bin/env bash
set -euo pipefail

SERVICES_DIR="./services"

echo "=== Generating Go Mocks ==="

# Generate mocks for each service
for svc_path in "$SERVICES_DIR"/*; do
    svc_name="$(basename "$svc_path")"

    # Skip if not a directory
    [ -d "$svc_path" ] || continue

    echo "- Generating mocks for \"$svc_name\" service..."
    go generate ./$svc_path/...
done
