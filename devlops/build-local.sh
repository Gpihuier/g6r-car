#!/bin/sh
# Build using the host Go toolchain and the existing Node Docker image.
set -eu
cd "$(dirname "$0")/.."
arch=$(docker image inspect node:18.20.8 --format '{{.Architecture}}')
stage=$(mktemp -d "${TMPDIR:-/tmp}/g6r-image.XXXXXX")
trap 'rm -rf "$stage"' EXIT
CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -trimpath -o "$stage/car" ./cmd/server
mkdir -p "$stage/configs"
cp configs/app.example.yaml "$stage/configs/"
docker build -f devlops/Dockerfile.local -t g6r-car-app:local "$stage"
docker compose -f devlops/docker-compose.yml up -d --no-build
