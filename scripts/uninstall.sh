#!/usr/bin/env bash
set -eu
systemctl --user disable --now autodeploy.timer
if systemctl --user is-active --quiet autodeploy.service; then
 echo 'Wait for deployment to finish and rerun uninstall.'
 exit 1
fi
rm -f "$HOME/.config/systemd/user/autodeploy.service" "$HOME/.config/systemd/user/autodeploy.timer" "$HOME/.local/bin/autodeploy" "$HOME/.local/bin/autodeploy-bin"
systemctl --user daemon-reload
echo 'Kept containers, user lingering, credentials and releases. Revoke unused GitHub tokens.'
