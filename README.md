# AutoDeploy
<img width="313" height="199" alt="image" src="https://github.com/user-attachments/assets/d4942da4-7e16-416c-aae1-c1b6ed50d739" />

Connect a GitHub branch to your VPS. AutoDeploy checks for new commits every 60 seconds by default, builds your app with Docker and updates the running containers.
Generated Next.js and Vite builds require `package-lock.json`. AutoDeploy restores missing Linux binaries pinned by optional dependencies inside the build image, runs `npm ci` and leaves dependency updates to your project. Custom Dockerfiles control their own installs.


[Install](#install-or-update) · [Deploy](#deploy-a-site) · [Menu](#menu-options) · [Uninstall](#uninstall)

## Install or update

SSH into your Linux VPS as **root** or **any regular user with sudo**. Run this in the VPS terminal.

```bash
curl -fsSL https://raw.githubusercontent.com/Bneoxy/AutoDeploy/main/install.sh | bash -s -- --menu
```

Use this same command for updates. It downloads the latest published GitHub release, verifies the archive checksum and opens the menu. To pin a release, insert its tag before `--menu`. If needed, it uses sudo to install a launcher in `/usr/local/bin`. On Ubuntu and Debian it also checks for missing Docker packages and other tools. You need Bash, curl and systemd. Enter your sudo password if prompted.

Use the same account for upgrades. Each user has separate projects. A root install runs deployments as `autodeploy-svc` with Docker access, which is root-equivalent. It does not import projects registered under a different user.

**Already installed?** Open the menu any time.

```bash
autodeploy
```

## Deploy a site

1. Choose **1 — Add project**.
2. Paste your GitHub repository URL.
3. Press **Enter** for the suggested branch, or type another branch.
4. Enter a VPS port or press **Enter** to accept the default.

```text
1/3  GitHub repository [] https://github.com/your-account/my-site
2/3  Branch [main]
3/3  VPS port [18081]
```

**Submitting the port starts deployment.** Only connect code you trust with Docker access. For a private repo, press Enter to generate a dedicated SSH key. Open the displayed GitHub link, paste the public key with write access disabled, save it and press Enter to verify. Keep the wizard open during setup. Automatic updates reuse this key over SSH on port 443. Remove unused keys on GitHub after cancelling or deleting a project. Choose T at the access prompt for [token authentication](docs/operations.md#private-repositories). Private Actions checks still need an Actions read token.

After the checks pass, AutoDeploy prints the address. For example:

```text
Your site passed its checks on the VPS.
Site: http://192.0.2.10:18081/
IP:   192.0.2.10
Port: 18081
```

Open the URL printed for **your** server. To see it again, run `autodeploy list`. The menu shows the last healthy release. A VPS-only address needs an SSH tunnel. A firewall may block external access. For HTTPS health checks, the hostname’s DNS addresses may belong to a proxy.

Push a change to the selected branch to update the site. If AutoDeploy detected `ci.yml` or `ci.yaml` at setup, it waits for that commit to pass GitHub Actions. Otherwise it deploys without a CI check.
A failed build keeps watching the branch. Push a fix and the next eligible commit deploys automatically. Choose **8** to retry the same commit. A manual pause, manual rollback or interrupted deployment still requires review. After a failed migration, monitoring continues but deployment waits for manual review and Retry.

## Multiple projects

Choose **1** again for each site. For example, use port 18081 for the storefront and 18082 for the dashboard. Generated sites suggest a free port. Repeated project names get a suffix such as `store-2`. Each project tracks its own branch and releases.

For existing Compose files, Enter keeps the original port mappings. A custom port replaces a single TCP mapping and preserves its bind address. Use the original mappings for multi-port stacks. A custom mapping requires Compose support for `!override`.

Choose **P** to see projects and ports. Select the project number. Enter **R** to remove or **C** to cancel. Pressing Enter alone cancels. Menu choices and yes/no confirmations ignore capitalization. You can also run `autodeploy delete NAME`. Removal stops monitoring, removes owned containers and frees their ports. Files stored only in containers are lost. Volumes, images and archived files including credentials remain. Revoke unused tokens. The older `remove` command only archives a paused project and leaves containers running.

## Menu options

| Key | Option | What it does |
|---|---|---|
| 1 | Add project | Enter the repository, branch and VPS port. |
| P | Projects and ports | View ports and remove a selected project. |
| 2 | Advanced setup | Choose files, CI, health checks, backups and rollback for a new project. |
| 3 | Check GitHub | Show the latest commit and whether it can deploy. |
| 4 | Deploy | Check for an eligible update now. |
| 5 | History | See successful and failed deployments. |
| 6 | Pause | Stop automatic updates. The site stays online. |
| 7 | Resume | Restart automatic checks after a pause. |
| 8 | Retry | Try again after fixing a failure. This can rerun migrations. |
| 9 | Rollback | Restore the previous app release and pause updates. Database changes stay in place. |
| T | Replace token | Update GitHub credentials. |
| U | Update AutoDeploy | Check for a newer published release and confirm installation. |
| X | Uninstall | Type yes to remove AutoDeploy. |
| 0 | Exit | Close the menu. Monitoring continues. |

## If a build fails

Read the failed step and error in the menu. Choose **5** for history, fix the cause, then choose **8** to retry. Check database state first if migrations ran.

The menu uses a compact ASCII portrait with a headset. Set `AUTODEPLOY_IMAGE=compact` for a one-line title or `AUTODEPLOY_NO_ART=1` to hide it. Project entries show the last recorded website addresses. Local checks do not confirm public reachability.

## Uninstall

Choose **U** in the menu or run `autodeploy uninstall`. Type `yes` to confirm. Press Enter to cancel.

For older versions use the command below. Wait for deployments to finish. Run this as the same VPS user who installed AutoDeploy.

```bash
curl -fsSL https://raw.githubusercontent.com/Bneoxy/AutoDeploy/main/scripts/uninstall.sh | bash
```

This removes the installed binary and timer. A root uninstall retains the shared launcher and service account. **Your sites keep running.** Docker, databases, release files, settings and tokens remain on the server. Revoke tokens you no longer need.

[Supported projects](docs/prepare-your-app.md) · [Advanced options](docs/operations.md) · [Troubleshooting](docs/troubleshooting.md) · [Developer guide](docs/development.md)
