# AutoDeploy

AutoDeploy watches a GitHub branch and runs a Docker Compose application on your Linux server. It checks the commit against a GitHub Actions workflow, builds the release, runs your optional backup and migration commands, and verifies the updated containers. The server initiates the connection. No inbound deployment webhook is needed.

**Preview v0.3.0** • Linux amd64 and arm64 • GitHub.com • Docker Compose • systemd

Start with a new test stack. AutoDeploy refuses to take over an existing Compose project. Application rollback cannot undo a database migration.

## Install and connect a repository

SSH into your Linux VPS as a non-root user with Docker access. Run this one Bash command to install or upgrade and open the wizard.

```bash
curl -fsSL https://raw.githubusercontent.com/Bneoxy/AutoDeploy/v0.3.0/install.sh | bash -s -- v0.3.0 --setup
```

Already installed v0.3.0? Run `~/.local/bin/autodeploy add`. To install without registering a project, omit `--setup`. The setup target is under one minute on a prepared server. CI, image downloads and the first build run separately.

### 1. Install

The [installer](install.sh) checks the package checksum, enables the user timer and tries to start a missing systemd user session. Enter your sudo password if prompted. Only run code from a release you trust. To review it first, download the URL above with curl -o install-autodeploy.sh, inspect it and run `bash install-autodeploy.sh v0.3.0 --setup`.

![Installer verifying checksums and starting a missing user session on a simulated server](docs/images/install.svg)

Requirements include systemd, Docker Compose with support for up --wait, Bash, Git, curl, coreutils, tar and gzip. The terminal illustrations use a simulated VPS with local packages.

### 2. Answer four questions

| Field | What to enter |
|---|---|
| GitHub repository | Paste an HTTPS URL or owner/repository. Private repos also need a [read-only token](docs/operations.md#github-access). |
| Branch | Press Enter for the detected default branch. |
| Compose path | Press Enter for a single detected file, select a number or enter a path. |
| Environment file | Enter an existing VPS path or press Enter to skip. |

![Four prompts and a choice to enable, customize or cancel](docs/images/wizard.svg)

Check the summary. Type **y** to enable, **a** for Advanced or **n** to cancel. Only enable branches you trust with Docker access. The project name comes from the repository name. Use `~/.local/bin/autodeploy add myshop` to choose another name.

**Advanced options** include the workflow filename, HTTP check, polling interval, backup and migration commands, rollback and token replacement. The default poll interval is 60 seconds. AutoDeploy detects ci.yml or ci.yaml in .github/workflows at setup. **If neither exists, CI is off.** Select Advanced to specify another workflow. HTTP probes, hooks and automatic rollback are off by default. Compose health checks still run.

### 3. Check your first release

```bash
~/.local/bin/autodeploy list
```

![Registered site waiting for its first release](docs/images/status.svg)

An empty live field means no healthy release has been recorded yet. Wait for the poll and build, then look for the Git commit in the live field. Check [Troubleshooting](docs/troubleshooting.md) if it stays empty.

**Try a demo** using this repository. Enter `Bneoxy/AutoDeploy`, accept main and example/compose.yml, skip the environment file and confirm with y. Use a host with port 18080 free. Once healthy, run `curl -fsS http://127.0.0.1:18080/`. The demo follows our main branch. Pause it with `~/.local/bin/autodeploy pause autodeploy` when done. Pausing stops updates but leaves containers running.

## What your repository needs

**[Prepare your application for AutoDeploy](docs/prepare-your-app.md)** covers a single website, a frontend with an API and PostgreSQL, and prebuilt images. Keep your current folders. Point the wizard at your Compose file.

```text
your-app/
├── compose.yml          # Required, filename and location are configurable
├── Dockerfile           # For a service built from source
├── src/                 # Your application code
└── .github/workflows/
    └── ci.yml           # Optional push checks
```

Keep production credentials on the VPS. Use named volumes or persistent absolute paths for uploads and databases. Try the [three-file example](example/) before connecting your own app.

## Guides

- [Configuration example](docs/config.example.yml) shows the generated settings.
- [Operations](docs/operations.md) covers private access, migrations, manual commands and rollback.
- [Troubleshooting](docs/troubleshooting.md) covers deployment failures and recovery.
- [Development](docs/development.md) explains the layout, local checks and publishing.

**Trust boundary.** Only automate branches whose writers you trust with Docker access on this host. Do not mix unrelated tenants under one deployment account. Tokens are local plaintext files with restricted permissions. Prune old releases manually after verifying the rollback target.
