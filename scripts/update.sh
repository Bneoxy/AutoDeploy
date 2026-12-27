#!/usr/bin/env bash
set -euo pipefail
if (( EUID == 0 )); then
  current=$(cat /usr/local/lib/autodeploy/VERSION)
  bootstrap=/usr/local/lib/autodeploy/install.sh
else
  current=$(cat "$HOME/.local/bin/autodeploy-version")
  bootstrap="$HOME/.local/bin/autodeploy-bootstrap.sh"
fi
url=$(curl --proto '=https' --proto-redir '=https' -fsSL --max-time 30 -o /dev/null -w '%{url_effective}' https://github.com/Bneoxy/AutoDeploy/releases/latest)
latest=${url##*/}
for v in "$current" "$latest"; do
  [[ $v =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] || exit 1
done
echo "Installed $current | Latest release $latest"
if [[ $latest != "$current" && $(printf '%s\n' "$current" "$latest" | sort -V | tail -1) == "$latest" ]]; then
  read -rp "Install $latest? [y/N] " reply
  if [[ ${reply,,} =~ ^y(es)?$ ]]; then
    bash "$bootstrap" "$latest"
  fi
else
  echo "No newer release available."
fi
exec autodeploy menu
