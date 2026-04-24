#!/usr/bin/env bash
set -euo pipefail

export DOCKER_BUILDKIT=1
export COMPOSE_DOCKER_CLI_BUILD=1
export COMPOSE_BAKE=1
export APP_VERSION=$(git rev-parse --short HEAD)
docker compose up -d --build

echo "Docker build completed."
