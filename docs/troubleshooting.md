# Troubleshooting

Start with read-only checks. Replace demo with your project name.

```bash
systemctl --user list-timers autodeploy.timer
journalctl --user -u autodeploy.service -n 100 --no-pager
autodeploy check demo
autodeploy status demo
autodeploy history demo
docker ps -a --filter label=com.docker.compose.project=demo
```

| Symptom | Next step |
|---|---|
| Installer returns 404 | Verify the tag and both assets for your CPU exist in GitHub Releases. |
| Cannot connect to the user bus | SSH directly as the deployment account. Check that systemd manages the user session. |
| Docker permission denied | Check docker info as that user. Avoid running the installer as root. |
| GitHub returns 403 or 404 | Check token expiry, selected repo, Contents read and Actions read. Rotate with autodeploy token demo. |
| Waiting for CI | Check for a successful push run on the exact branch and commit. Pull request results do not qualify. |
| Existing project | Stop setup and plan migration. Do not reuse live ports or data under a different stack name. |
| No space | Inspect docker system df and the releases directory. Retain the current and previous image sets. |

## Failed updates

1. Inspect history and journal output. A pending marker prevents another automatic deployment after interruption.
2. Check database state and backups before retrying hooks. If the schema is incompatible with the old app, plan database recovery first.
3. For a compatible previous release, run `autodeploy rollback demo`. If automatic restoration already succeeded, check the live SHA before attempting any further rollback.
4. Push a fix. Use `autodeploy resume demo` when paused without a pending marker. Use `autodeploy retry demo` only after deciding it is safe to rerun hooks. Verify the origin URL and history.

## Upgrade and removal

Wait for deployments to finish. Use the [install or uninstall commands](../README.md#uninstall) as the same VPS user who installed AutoDeploy.

## Installed as root?

Use `autodeploy` from the root account. For system-wide logs run `journalctl -u autodeploy-system.service -n 80 --no-pager`. The timer is `autodeploy-system.timer`. The service account stores its projects under `/var/lib/autodeploy/.local/share/autodeploy`. Installations under other users keep separate project lists.
