#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
bash scripts/build.sh
mkdir -p dist
for arch in amd64 arm64; do
  asset="autodeploy-linux-$arch.tar.gz"
  tar -czf "dist/$asset" "autodeploy-linux-$arch" SHA256SUMS VERSION install.sh scripts/update.sh deploy/systemd scripts/install.sh scripts/dependencies.sh scripts/launcher scripts/system-install.sh scripts/uninstall.sh vendor/gopkg.in/yaml.v3/{LICENSE,NOTICE} README.md docs
  (cd dist && sha256sum "$asset" > "$asset.sha256")
done
