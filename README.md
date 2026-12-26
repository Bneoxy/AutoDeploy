# AutoDeploy

AutoDeploy watches a GitHub branch and runs a Docker Compose application on your Linux server. It checks the commit against a GitHub Actions workflow, builds the release, runs your optional backup and migration commands, and verifies the updated containers. The server initiates the connection. No inbound deployment webhook is needed.

**Preview v0.2.0** • Linux amd64 and arm64 • GitHub.com • Docker Compose • systemd

Start with a new test stack. AutoDeploy refuses to take over an existing Compose project. Application rollback cannot undo a database migration.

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

## Install on a server

The images show terminal output captured using a **simulated VPS** with local [v0.2.0](https://github.com/Bneoxy/AutoDeploy/releases/tag/v0.2.0) packages and stand-ins for GitHub, Docker and systemd.

### 1. Check your Linux server

SSH directly as a dedicated non-root user. Install Git, curl, Bash, coreutils, tar, gzip and Docker Compose. Check that you have Docker access, Compose wait support and a systemd user session.

```bash
uname -m
docker info >/dev/null && echo "Docker accessible"
docker compose up --help | grep -- --wait-timeout
systemctl --user list-timers --no-pager
```

Look for x86_64, aarch64 or arm64. Resolve any errors before continuing.

### 2. Install with Bash

Copy this command on the VPS. To inspect the installer first, run only the part before `&&`, read the file with `less install-autodeploy.sh`, then run the Bash command after `&&`.

```bash
curl -fsSL https://raw.githubusercontent.com/Bneoxy/AutoDeploy/v0.2.0/install.sh -o install-autodeploy.sh && bash install-autodeploy.sh v0.2.0
```

![Linux package and binary checksum verification and active timer](docs/images/install.svg)

Both checksums should say **OK**. Stop if either fails. The packages and checksums come from the same GitHub release. The installer may request sudo to keep services running after logout.

### 3. Check the timer

```bash
export PATH="$HOME/.local/bin:$PATH"
systemctl --user is-active autodeploy.timer
autodeploy list
```

Expect **active**. An empty list is normal before registration. In a new SSH session, repeat the export or use `~/.local/bin/autodeploy`.

### 4. Connect your first repository

Copy the [three example files](example/) into the root of a fresh public GitHub repository you control. Push them to main and leave port 18080 free on the VPS. For an existing codebase, use the [application layout guide](docs/prepare-your-app.md).

```bash
autodeploy add demo
```

Replace `your-account/my-site` with your repository. Gold text shows the typed answers. Press Enter to accept a default or leave an optional field empty.

![Setup wizard showing a root compose.yml, a loopback health URL and the final confirmation](docs/images/wizard.svg)

- **Workflow** — `none` skips CI for this isolated example. For a real app, enter a workflow filename such as `ci.yml` that runs on pushes.
- **Health URL** — use `http://127.0.0.1:18080/` for this example.
- **Token** — leave blank for public access. For private repositories, use [read-only permissions](docs/operations.md#github-access) and enter the token only at the hidden prompt.
- **Confirmation** — type `yes` only if you trust the branch with Docker access. The next eligible poll can deploy it.

### 5. Confirm the deployment

```bash
autodeploy list
```

![Newly registered demo with an empty live field before the first deployment](docs/images/status.svg)

An empty `live=` means no healthy release has been recorded yet. Allow time for the first poll and build, then run the following commands.

```bash
autodeploy status demo
autodeploy history demo
curl -fsS http://127.0.0.1:18080/
```

Look for a commit SHA after `live=`, a healthy entry in history and the text **AutoDeploy test release 1**. Change index.html and push again to test automatic updates. If the SHA stays empty, follow [Troubleshooting](docs/troubleshooting.md).

To stop the example, run `autodeploy pause demo`, then run `docker compose -p demo -f compose.yml down` from a checkout of the demo repository on the VPS. Pausing alone leaves containers running.

## Guides

- [Configuration example](docs/config.example.yml) shows the generated settings.
- [Operations](docs/operations.md) covers private access, migrations, manual commands and rollback.
- [Troubleshooting](docs/troubleshooting.md) covers deployment failures and recovery.
- [Development](docs/development.md) explains the layout, local checks and publishing.

**Trust boundary.** Only automate branches whose writers you trust with Docker access on this host. Do not mix unrelated tenants under one deployment account. Tokens are local plaintext files with restricted permissions. Prune old releases manually after verifying the rollback target.
