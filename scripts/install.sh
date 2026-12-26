#!/usr/bin/env bash
set -euo pipefail
umask 077
cd "$(dirname "$0")/.."
[[ $(id -u) != 0 ]] || { echo "Use a non-root account with Docker access"; exit 1; }
for tool in systemctl loginctl; do command -v "$tool" >/dev/null; done
bash scripts/dependencies.sh
docker compose up --help | grep -- '--wait-timeout' >/dev/null || { echo 'Update Docker Compose first'; exit 1; }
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
if [[ $(loginctl show-user "$(id -un)" -p Linger --value 2>/dev/null || true) != yes ]]; then
 echo "Enabling this user's services after logout and reboot"
 sudo loginctl enable-linger "$(id -un)"
fi
# su sessions may lack the user bus variables even when the manager exists.
export XDG_RUNTIME_DIR="/run/user/$(id -u)"
export DBUS_SESSION_BUS_ADDRESS="unix:path=$XDG_RUNTIME_DIR/bus"
if ! systemctl --user show-environment >/dev/null 2>&1; then
  echo "Starting your systemd user session"
  sudo systemctl start "user@$(id -u).service"
  for attempt in {1..20}; do
    if systemctl --user show-environment >/dev/null 2>&1; then break; fi
    sleep 0.25
  done
  systemctl --user show-environment >/dev/null || { echo "A working systemd user session is required. Try direct SSH."; exit 1; }
fi
units="$HOME/.config/systemd/user"
mkdir -p "$units" "$HOME/.local/bin"
install -m 700 "$bin" "$HOME/.local/bin/autodeploy-bin.new"
mv "$HOME/.local/bin/autodeploy-bin.new" "$HOME/.local/bin/autodeploy-bin"
cat > "$HOME/.local/bin/autodeploy.new" <<'WRAPPER'
#!/usr/bin/env bash
set -eu
if [[ -S /var/run/docker.sock && ! -w /var/run/docker.sock ]] && id -nG "$(id -un)" | grep -qw docker; then
  printf -v command '%q ' /usr/bin/setpriv --no-new-privs "$HOME/.local/bin/autodeploy-bin" "$@"
  exec sg docker -c "$command"
fi
exec "$HOME/.local/bin/autodeploy-bin" "$@"
WRAPPER
chmod 700 "$HOME/.local/bin/autodeploy.new"
mv "$HOME/.local/bin/autodeploy.new" "$HOME/.local/bin/autodeploy"
install -m 600 deploy/systemd/autodeploy.{service,timer} "$units/"
if [[ -S /var/run/docker.sock && ! -w /var/run/docker.sock ]]; then
  # The old session has not yet inherited docker group membership.
  sed -i '/^NoNewPrivileges=yes/d' "$units/autodeploy.service"
fi
systemctl --user daemon-reload
systemctl --user enable --now autodeploy.timer
systemctl --user is-active autodeploy.timer
echo 'AutoDeploy ready. Open the menu with ~/.local/bin/autodeploy'
