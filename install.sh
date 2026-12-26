#!/usr/bin/env bash
# Bootstrap a tagged AutoDeploy release from GitHub.
set -euo pipefail
umask 077
version=${1:-v0.3.0}
[[ "$version" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] || { echo "Expected vMAJOR.MINOR.PATCH" >&2; exit 2; }
[[ $(uname -s) == Linux ]] || { echo 'Linux required' >&2; exit 1; }
case "$(uname -m)" in
  x86_64) arch=amd64 ;;
  arm64|aarch64) arch=arm64 ;;
  *) echo 'Only amd64 and arm64 are supported' >&2; exit 1 ;;
esac
base="https://github.com/Bneoxy/AutoDeploy/releases/download/$version"
asset="autodeploy-linux-$arch.tar.gz"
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
if [[ ${2:-} == --setup ]]; then
  "$HOME/.local/bin/autodeploy" add </dev/tty
fi
