#!/usr/bin/env bash
set -euo pipefail

DOCKER_IMG="rvolosatovs/protoc:v5.0.0"
SERVICES_DIR="./services"

echo "=== Generating Go Protobufs ==="

for svc_path in "$SERVICES_DIR"/*; do
  svc_name="$(basename "$svc_path")"
  proto_dir="$svc_path/api/proto"
  out_dir="$svc_path/api/proto/src/go"

  # Skip if no proto directory
  [ -d "$proto_dir" ] || continue

  echo "- Generating protos for \"$svc_name\": $proto_dir -> $out_dir"

  # Make sure output directory exists
  mkdir -p "$out_dir"

  # Run protoc in Docker
  docker run --rm \
    -u "$(id -u):$(id -g)" \
    -v "$proto_dir":/defs \
    -v "$out_dir":/out \
    -w /defs \
    --entrypoint sh \
    $DOCKER_IMG \
    -c '\
      find . -name "*.proto" -print0 \
        | xargs -0 protoc-wrapper -I. \
            --go_out=paths=source_relative:/out \
            --go-grpc_out=paths=source_relative:/out \
            --grpc-gateway_out=paths=source_relative:/out \
            --openapiv2_out=/out \
    '
done