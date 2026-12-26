#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
for arch in amd64 arm64; do
  GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -mod=vendor -trimpath -ldflags="-s -w" -o "autodeploy-linux-$arch" ./cmd/autodeploy
done
sha256sum autodeploy-linux-{amd64,arm64} > SHA256SUMS
