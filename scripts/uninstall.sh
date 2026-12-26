#!/usr/bin/env bash
set -euo pipefail
uninstall_autodeploy() {
  [[ $(id -u) != 0 ]] || { echo "Run as the user who installed AutoDeploy."; return 1; }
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
    "$HOME/.local/bin/autodeploy" "$HOME/.local/bin/autodeploy-bin"
  systemctl --user daemon-reload
  local launcher=/usr/local/bin/autodeploy
  if [[ -f "$units/autodeploy.launcher.sha256" && -f "$launcher" && ! -L "$launcher" ]]; then
    if [[ $(sha256sum "$launcher" | cut -d ' ' -f1) == "$(cat "$units/autodeploy.launcher.sha256")" ]]; then
      sudo rm -f -- "$launcher"
      rm -f "$units/autodeploy.launcher.sha256"
    fi
  fi
  echo 'AutoDeploy removed. Containers, Docker, project data, tokens and user lingering were kept.'
}
uninstall_autodeploy
