# AutoDeploy

Connect a GitHub branch to your VPS. AutoDeploy checks for new commits every 60 seconds by default, builds your app with Docker and updates the running containers.
Generated Next.js and Vite builds require `package-lock.json`. AutoDeploy restores missing Linux binaries pinned by optional dependencies inside the build image, runs `npm ci` and leaves dependency updates to your project. Custom Dockerfiles control their own installs.


[Install](#install-or-update) · [Deploy](#deploy-a-site) · [Menu](#menu-options) · [Uninstall](#uninstall)

## Install or update

SSH into your Linux VPS as **root** or **any regular user with sudo**. Run this in the VPS terminal.

```bash
curl -fsSL https://raw.githubusercontent.com/Bneoxy/AutoDeploy/v0.4.11/install.sh | bash -s -- v0.4.11 --menu
```

The installer opens the menu. If needed, it uses sudo to install a launcher in `/usr/local/bin`. On Ubuntu and Debian it also checks for missing Docker packages and other tools. You need Bash, curl and systemd. Enter your sudo password if prompted.

Use the same account for upgrades. Each user has separate projects. A root install runs deployments as `autodeploy-svc` with Docker access, which is root-equivalent. It does not import projects registered under a different user.

**Already installed?** Open the menu any time.

```bash
autodeploy
```

## Deploy a site

1. Choose **1 — Add project**.
2. Paste your GitHub repository URL.
3. Press **Enter** for the suggested branch, or type another branch.

```text
1/2  GitHub repository [] https://github.com/your-account/my-site
2/2  Branch [main]
```

**Submitting the branch starts deployment.** Only connect code you trust with Docker access. A private repo also needs a [read-only token](docs/operations.md#private-repositories).

After the checks pass, AutoDeploy prints the address. For example:

```text
Your site passed its checks on the VPS.
Site: http://192.0.2.10:18081/
IP:   192.0.2.10
Port: 18081
```

Open the URL printed for **your** server. To see it again, run `autodeploy list`. The menu shows the last healthy release. A VPS-only address needs an SSH tunnel. A firewall may block external access. For HTTPS health checks, the hostname’s DNS addresses may belong to a proxy.

Push a change to the selected branch to update the site. If AutoDeploy detected `ci.yml` or `ci.yaml` at setup, it waits for that commit to pass GitHub Actions. Otherwise it deploys without a CI check.

## Menu options

| Key | Option | What it does |
|---|---|---|
| 1 | Add project | Deploy using the repository and branch. |
| 2 | Advanced setup | Choose files, CI, health checks, backups and rollback for a new project. |
| 3 | Check GitHub | Show the latest commit and whether it can deploy. |
| 4 | Deploy | Check for an eligible update now. |
| 5 | History | See successful and failed deployments. |
| 6 | Pause | Stop automatic updates. The site stays online. |
| 7 | Resume | Restart automatic checks after a pause. |
| 8 | Retry | Try again after fixing a failure. This can rerun migrations. |
| 9 | Rollback | Restore the previous app release and pause updates. Database changes stay in place. |
| T | Replace token | Update GitHub credentials. |
| U | Uninstall | Type yes to remove AutoDeploy. |
| 0 | Exit | Close the menu. Monitoring continues. |

## If a build fails

Read the failed step and error in the menu. Choose **5** for history, fix the cause, then choose **8** to retry. Check database state first if migrations ran.

The portrait works over SSH with no extra packages. Ordinary UTF-8 color terminals use a low-resolution color preview. For a full image choose a supported protocol with AUTODEPLOY_IMAGE=kitty, iterm or sixel. Force the preview with `AUTODEPLOY_IMAGE=blocks autodeploy`, select ASCII with `AUTODEPLOY_IMAGE=ascii autodeploy`, or hide it with `AUTODEPLOY_NO_ART=1 autodeploy`.

## Uninstall

Choose **U** in the menu or run `autodeploy uninstall`. Type `yes` to confirm. Press Enter to cancel.

For older versions use the command below. Wait for deployments to finish. Run this as the same VPS user who installed AutoDeploy.

```bash
curl -fsSL https://raw.githubusercontent.com/Bneoxy/AutoDeploy/main/scripts/uninstall.sh | bash
```

This removes the installed binary and timer. A root uninstall retains the shared launcher and service account. **Your sites keep running.** Docker, databases, release files, settings and tokens remain on the server. Revoke tokens you no longer need.

[Supported projects](docs/prepare-your-app.md) · [Advanced options](docs/operations.md) · [Troubleshooting](docs/troubleshooting.md) · [Developer guide](docs/development.md)
