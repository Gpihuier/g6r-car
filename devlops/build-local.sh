#!/bin/sh
# Build using the host Go toolchain and the existing Node Docker image.
set -eu
cd "$(dirname "$0")/.."
root=$(pwd)
arch=$(docker image inspect node:18.20.8 --format '{{.Architecture}}')
stage=$(mktemp -d "${TMPDIR:-/tmp}/g6r-image.XXXXXX")
trap 'rm -rf "$stage"' EXIT
docker run --rm -v "$root/web:/work" -w /work node:18.20.8 sh -c 'npm ci --no-audit --no-fund && npm run build'
CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -trimpath -o "$stage/car" ./cmd/server
mkdir -p "$stage/web"
cp -R web/dist "$stage/web/"
cp -R configs assets "$stage/"
docker build -f devlops/Dockerfile.local -t g6r-car-app:local "$stage"
docker compose -f devlops/docker-compose.yml up -d --no-build
