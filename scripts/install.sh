#!/usr/bin/env bash
set -euo pipefail
umask 077
cd "$(dirname "$0")/.."

launcher=/usr/local/bin/autodeploy
found=$(command -v autodeploy || true)
if [[ -n "$found" && "$found" != "$HOME/.local/bin/autodeploy" && "$found" != "$launcher" ]]; then
  echo "An unrelated command already exists at $found. No changes made." >&2
  exit 1
fi
if [[ -e "$launcher" || -L "$launcher" ]]; then
  if [[ -L "$launcher" ]] || { ! cmp -s scripts/launcher "$launcher" && [[ ! $(sha256sum "$launcher" | cut -d " " -f1) =~ ^(be60156cccebcfacaba38c4e6c311d873d1e2034ad56dbb8e665d30aa3f47a73|be5e611067b7af1777649d47a8a6cea3b3effd30d47d9b627c7261a0f66a56ff|30c67cafae3cc7815041f0a2bdba169cd2c6f20b234bdb6fd709f89884f58f68)$ ]]; }; then
    echo "Refusing to overwrite $launcher" >&2
    exit 1
  fi
fi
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
if (( EUID == 0 )); then exec bash scripts/system-install.sh "$bin"; fi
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
install -m 600 scripts/uninstall.sh "$HOME/.local/bin/autodeploy-uninstall.sh"
install -m 600 scripts/update.sh "$HOME/.local/bin/autodeploy-update.sh"
install -m 600 VERSION "$HOME/.local/bin/autodeploy-version"
install -m 600 install.sh "$HOME/.local/bin/autodeploy-bootstrap.sh"
cat > "$HOME/.local/bin/autodeploy.new" <<'WRAPPER'
#!/usr/bin/env bash
set -eu
if [[ -S /var/run/docker.sock && ! -w /var/run/docker.sock ]] && id -nG "$(id -un)" | grep -qw docker; then
  printf -v command '%q ' /usr/bin/setpriv --no-new-privs "$HOME/.local/bin/autodeploy-bin" "$@"
  sg docker -c "$command" || status=$?
else
  "$HOME/.local/bin/autodeploy-bin" "$@" || status=$?
fi
if [[ ${status:-0} == 77 ]]; then
  exec bash "$HOME/.local/bin/autodeploy-uninstall.sh" --confirm
fi
if [[ ${status:-0} == 78 ]]; then
  exec bash "$HOME/.local/bin/autodeploy-update.sh"
fi
exit "${status:-0}"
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
if ! command -v autodeploy >/dev/null; then
  if [[ ! -e "$launcher" ]]; then
    echo 'Installing the autodeploy command in /usr/local/bin'
    sudo install -o root -g root -m 0755 scripts/launcher "$launcher"
    sha256sum scripts/launcher | cut -d ' ' -f1 > "$units/autodeploy.launcher.sha256"
  fi
  if ! command -v autodeploy >/dev/null; then
    echo 'Your shell has a custom PATH. Run: export PATH="/usr/local/bin:$HOME/.local/bin:$PATH"'
    exit 1
  fi
fi
echo 'AutoDeploy ready. Type autodeploy to open the menu.'
