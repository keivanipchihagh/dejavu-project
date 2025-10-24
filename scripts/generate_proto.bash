#!/usr/bin/env bash
set -euo pipefail

DOCKER_IMG="rvolosatovs/protoc:v5.0.0"
SERVICES_DIR="./services"

echo "=== Generating Go Protobufs and Documentation ==="

for svc_path in "$SERVICES_DIR"/*; do
  svc_name="$(basename "$svc_path")"
  proto_dir="$svc_path/api/proto"
  out_dir="$svc_path/api/proto/src/go"
  docs_dir="$svc_path/api/proto/docs"

  # Skip if no proto directory
  [ -d "$proto_dir" ] || continue

  echo "- Generating protos and docs for \"$svc_name\": $proto_dir -> $out_dir"

  # Make sure output directories exist
  mkdir -p "$out_dir"
  mkdir -p "$docs_dir"

  # Run protoc in Docker to generate Go code, OpenAPI specs, and HTML docs
  docker run --rm \
    -u "$(id -u):$(id -g)" \
    -v "$proto_dir":/defs \
    -v "$out_dir":/out \
    -v "$docs_dir":/docs \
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
            --doc_out=/docs \
            --doc_opt=html,index.html \
    '
  echo "  ✓ Generated Go protobufs, OpenAPI specs, and HTML docs for $svc_name"
done

echo ""
echo "=== Documentation Generated ==="
echo "📁 HTML documentation available in each service's api/proto/docs/ directory"
echo "🌐 Open any service's docs/index.html in your browser to view the API documentation"