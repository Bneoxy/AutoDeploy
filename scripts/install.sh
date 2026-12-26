#!/usr/bin/env bash
set -euo pipefail
umask 077
cd "$(dirname "$0")/.."
[[ $(id -u) != 0 ]] || { echo "Use a non-root account with Docker access"; exit 1; }
for tool in systemctl loginctl docker git stty; do command -v "$tool" >/dev/null; done
systemctl --user show-environment >/dev/null || { echo "Log in directly by SSH as the deployment user"; exit 1; }
docker info >/dev/null
docker compose version
docker compose up --help | grep -q -- '--wait-timeout' || { echo 'Update Docker Compose first'; exit 1; }
case "$(uname -m)" in
x86_64) arch=amd64 ;;
aarch64|arm64) arch=arm64 ;;
*) echo "Requires 64-bit x86 or ARM Linux"; exit 1 ;;
esac
bin="autodeploy-linux-$arch"
if [[ -f $bin && -f SHA256SUMS ]]; then
 sha256sum --check --ignore-missing SHA256SUMS
else
 CGO_ENABLED=0 go build -mod=vendor -trimpath -o "$bin" ./cmd/autodeploy
fi
units="$HOME/.config/systemd/user"
mkdir -p "$units" "$HOME/.local/bin"
install -m 700 "$bin" "$HOME/.local/bin/autodeploy.new"
mv "$HOME/.local/bin/autodeploy.new" "$HOME/.local/bin/autodeploy"
install -m 600 deploy/systemd/autodeploy.{service,timer} "$units/"
if [[ $(loginctl show-user "$(id -un)" -p Linger --value) != yes ]]; then
 echo "Enabling this user's services after logout and reboot"
 sudo loginctl enable-linger "$(id -un)"
fi
systemctl --user daemon-reload
systemctl --user enable --now autodeploy.timer
systemctl --user is-active autodeploy.timer
echo 'Ready. Run ~/.local/bin/autodeploy add myproject'
