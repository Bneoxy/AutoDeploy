#!/usr/bin/env bash
# Bootstrap a tagged AutoDeploy release from GitHub.
set -euo pipefail
if (( EUID == 0 )); then sudo(){ "$@"; }; fi
umask 077
version=latest
case "${1:-}" in
  ""|--menu|--setup) ;;
  *) version=$1; shift ;;
esac
mode=${1:-}
[[ $# -le 1 && ( -z "$mode" || "$mode" == --menu || "$mode" == --setup ) ]] || { echo "Usage: install.sh [latest|vX.Y.Z] [--menu|--setup]" >&2; exit 2; }
if [[ "$version" == latest ]]; then
  # Resolve once so the archive and checksum always use the same release.
  url=$(curl --proto '=https' --proto-redir '=https' -fsSL --retry 3 -o /dev/null -w '%{url_effective}' https://github.com/Bneoxy/AutoDeploy/releases/latest)
  version=${url##*/}
fi
[[ "$version" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] || { echo "Expected vMAJOR.MINOR.PATCH" >&2; exit 2; }
[[ $(uname -s) == Linux ]] || { echo 'Linux required' >&2; exit 1; }
echo "Installing AutoDeploy $version"
case "$(uname -m)" in
  x86_64) arch=amd64 ;;
  arm64|aarch64) arch=arm64 ;;
  *) echo 'Only amd64 and arm64 are supported' >&2; exit 1 ;;
esac
base="https://github.com/Bneoxy/AutoDeploy/releases/download/$version"
asset="autodeploy-linux-$arch.tar.gz"

if ! command -v tar >/dev/null || ! command -v gzip >/dev/null; then sudo apt-get update; sudo apt-get install --no-remove -y tar gzip; fi
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
cd "$tmp"
for file in "$asset" "$asset.sha256"; do
  curl --proto '=https' --proto-redir '=https' -fsSL --retry 3 "$base/$file" -o "$file"
done
digest=$(awk 'NR==1 {print $1}' "$asset.sha256")
[[ $digest =~ ^[0-9a-f]{64}$ ]] || exit 1
printf '%s  %s\n' "$digest" "$asset" | sha256sum -c -
tar -xzf "$asset" --no-same-owner
bash scripts/install.sh
if [[ $mode == --setup ]]; then
  autodeploy add </dev/tty
elif [[ $mode == --menu ]]; then
  autodeploy menu </dev/tty
fi
