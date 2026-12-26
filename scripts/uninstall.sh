#!/usr/bin/env bash
set -euo pipefail
if [[ ${1:-} == --confirm ]]; then
  echo 'Remove AutoDeploy and stop monitoring? Sites, Docker, project files and tokens will stay.'
  read -r -p 'Type yes to uninstall [no] ' answer || answer=no
  [[ ${answer,,} == yes ]] || { echo 'Cancelled.'; exit 0; }
fi
uninstall_autodeploy() {
  if (( EUID == 0 )); then
    [[ -f /usr/local/lib/autodeploy/uid && -f /etc/systemd/system/autodeploy-system.timer ]] || { echo 'No root installation. Run as the installing user.'; return 1; }
    systemctl disable --now autodeploy-system.timer
    case "$(systemctl show autodeploy-system.service -p ActiveState --value)" in
      inactive|failed) ;;
      *) echo "Wait for the current deployment to finish and retry."; return 1 ;;
    esac
    rm -f /etc/systemd/system/autodeploy-system.{timer,service} /usr/local/lib/autodeploy/autodeploy /usr/local/lib/autodeploy/uninstall.sh
    systemctl daemon-reload
    echo 'Removed system timer and binary. Kept project data, service account, containers and shared launcher.'
    return
  fi
  export XDG_RUNTIME_DIR="/run/user/$(id -u)"
  export DBUS_SESSION_BUS_ADDRESS="unix:path=$XDG_RUNTIME_DIR/bus"
  local units="$HOME/.config/systemd/user" state
  if [[ -f "$units/autodeploy.timer" ]]; then
    systemctl --user disable --now autodeploy.timer
  fi
  if [[ -f "$units/autodeploy.service" ]]; then
    state=$(systemctl --user show autodeploy.service -p ActiveState --value)
    case "$state" in
      inactive|failed) ;;
      *) echo "Monitoring paused. Wait for the deployment to finish and rerun uninstall."; return 1 ;;
    esac
  fi
  rm -f "$units/autodeploy.service" "$units/autodeploy.timer" \
    "$HOME/.local/bin/autodeploy" "$HOME/.local/bin/autodeploy-bin" "$HOME/.local/bin/autodeploy-uninstall.sh"
  systemctl --user daemon-reload
  local launcher=/usr/local/bin/autodeploy
  if [[ ! -x /usr/local/lib/autodeploy/autodeploy && -f "$units/autodeploy.launcher.sha256" && -f "$launcher" && ! -L "$launcher" ]]; then
    if [[ $(sha256sum "$launcher" | cut -d ' ' -f1) == "$(cat "$units/autodeploy.launcher.sha256")" ]]; then
      sudo rm -f -- "$launcher"
      rm -f "$units/autodeploy.launcher.sha256"
    fi
  fi
  echo 'AutoDeploy removed. Containers, Docker, project data, tokens and user lingering were kept.'
}
uninstall_autodeploy
