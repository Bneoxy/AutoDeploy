#!/usr/bin/env bash
# Called only by scripts/install.sh, after binary verification.
set -euo pipefail
[[ $EUID == 0 ]]
account=autodeploy-svc
state=/var/lib/autodeploy
lib=/usr/local/lib/autodeploy
units=/etc/systemd/system
command -v runuser >/dev/null
if ! id "$account" >/dev/null 2>&1; then
  [[ ! -e "$state" && ! -L "$state" ]] || { echo "Existing $state needs review"; exit 1; }
  useradd --system --create-home --home-dir "$state" --shell /usr/sbin/nologin "$account"
  install -d -m 0755 "$lib"
  id -u "$account" > "$lib/uid"
fi
[[ -f "$lib/uid" && $(cat "$lib/uid") == "$(id -u "$account")" && $(id -u "$account") != 0 ]] || { echo "Unmanaged service user. Stopping."; exit 1; }
[[ ! -L "$state" && $(stat -c %u "$state") == "$(id -u "$account")" ]] || exit 1
getent group docker >/dev/null
echo 'Enabling Docker access for autodeploy-svc. Only deploy trusted repositories.'
usermod -aG docker "$account"
runuser -u "$account" -- docker info >/dev/null
install -m 0644 VERSION install.sh scripts/update.sh "$lib/"
install -m 0644 scripts/uninstall.sh "$lib/uninstall.sh"
install -m 0755 "$1" "$lib/autodeploy.new"
mv "$lib/autodeploy.new" "$lib/autodeploy"
install -d -m 0755 /usr/local/bin
install -m 0755 scripts/launcher /usr/local/bin/autodeploy
cat > "$units/autodeploy-system.service" <<'UNIT'
[Unit]
Description=AutoDeploy project check
After=docker.service network-online.target
[Service]
Type=oneshot
User=autodeploy-svc
Environment=HOME=/var/lib/autodeploy
WorkingDirectory=/var/lib/autodeploy
ExecStart=/usr/local/lib/autodeploy/autodeploy tick
TimeoutStartSec=2h
UMask=0077
NoNewPrivileges=yes
UNIT
install -m 0644 deploy/systemd/autodeploy.timer "$units/autodeploy-system.timer"
systemctl daemon-reload
systemctl enable --now autodeploy-system.timer
systemctl is-active autodeploy-system.timer
echo "AutoDeploy ready. Type autodeploy to open the menu."
