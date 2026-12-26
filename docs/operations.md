# Advanced options

Choose **2 — Advanced setup** to register a new project with custom settings. Enter the repository, branch, Compose path and optional environment file. At the summary, type **a** to change options, **y** to enable or **n** to cancel.

| Setting | What to enter |
|---|---|
| Compose path | A file relative to the repo root, such as `ops/compose.yml`. Enter `auto` to select an app directory instead. |
| Environment file | An existing VPS path such as `~/config/shop.env`. Leave blank to skip. |
| Workflow | A GitHub Actions filename such as `tests.yml`, or `none` to skip CI. The workflow must run on pushes. |
| HTTP check | An address that returns a 2xx response when the app is ready. Avoid redirects. |
| Poll interval | Seconds between checks. Minimum 60. |
| Backup | An optional shell command that saves your data before migration. |
| Migration | An optional shell command that updates your database before the new app starts. |
| Automatic rollback | Restore the previous containers if startup or the HTTP check fails. Enable only if the previous app works with the updated database. |

## Private repositories

Create a [fine-grained GitHub token](https://github.com/settings/personal-access-tokens/new) for just the target repo. Grant **Contents → Read** and **Actions → Read** if using CI. Paste it at the hidden token prompt. Use **T** to replace it.

The token is stored as plaintext in a user-only file. Keep the deployment account private.

## Existing projects

Choose **6** to pause updates. Edit `~/.local/share/autodeploy/NAME/config.yml` and choose **7** to resume. Replace NAME with the project name shown in the menu. A settings change alone does not trigger a new build.

To see recent service logs, run:

```bash
journalctl --user -u autodeploy.service -n 50 --no-pager
```

## What happens during an update?

1. AutoDeploy checks the branch and any configured workflow.
2. It builds or pulls the images and checks the branch again.
3. It runs your backup command, then your migration command, from the checkout root.
4. It starts the containers and checks their health. A failed build is skipped until a new eligible commit arrives. Use Retry to run the same revision again.

Failed migrations keep monitoring but require review and Retry before deploying. Test backup and migration scripts before enabling them. A retry can run them again. An app rollback cannot restore a database. Keep backups and persistent data outside the checkout.
