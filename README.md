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

Sign in directly over SSH as a dedicated non-root user with local Docker access. Install Git, curl, Bash, coreutils, tar, gzip, and Docker Compose with support for `up --wait`. The user must have a systemd user session. The installer uses sudo to enable user services after logout if necessary.

After [v0.2.0](https://github.com/Bneoxy/AutoDeploy/releases/tag/v0.2.0) is published, download and inspect the installer before running it.

```bash
curl -fsSL https://raw.githubusercontent.com/Bneoxy/AutoDeploy/v0.2.0/install.sh -o install-autodeploy.sh
less install-autodeploy.sh
bash install-autodeploy.sh v0.2.0
export PATH="$HOME/.local/bin:$PATH"
autodeploy list
```

The installer selects the CPU architecture and checks the archive against the checksum published with it. Both come from the same GitHub release. Only install releases you trust. To build from a checkout instead, see [Development](docs/development.md).

## First deployment

Run `autodeploy add demo`. Use a repository you control. For a test, fork this repo with Actions enabled, then push a change to main so a push run exists.

| Prompt | Test value |
|---|---|
| Repository | Your GitHub username followed by /AutoDeploy |
| Branch | main |
| Compose path | example/compose.yml |
| External environment file | Leave blank |
| Workflow | ci.yml |
| Health check | http://127.0.0.1:18080/ |
| Interval | 60 seconds |
| Backup and migration commands | Leave blank for this stateless example |
| Automatic rollback | yes |
| Token | Leave blank for a public repository |

Confirm only after checking the project and port. The first eligible commit deploys automatically. The sample listens on the VPS loopback interface.

```bash
autodeploy check demo
autodeploy status demo
autodeploy history demo
curl -fsS http://127.0.0.1:18080/
```

Change `example/index.html` and push again. Once the push workflow succeeds and the timer runs, the page should show the new text. To stop the sample, run `autodeploy pause demo` and then `docker compose -p demo -f example/compose.yml down` from your checkout.

## Guides

- [Configuration example](docs/config.example.yml) shows the generated settings.
- [Operations](docs/operations.md) covers private access, migrations, manual commands and rollback.
- [Troubleshooting](docs/troubleshooting.md) covers deployment failures and recovery.
- [Development](docs/development.md) explains the layout, local checks and publishing.

**Trust boundary.** Only automate branches whose writers you trust with Docker access on this host. Do not mix unrelated tenants under one deployment account. Tokens are local plaintext files with restricted permissions. Prune old releases manually after verifying the rollback target.
