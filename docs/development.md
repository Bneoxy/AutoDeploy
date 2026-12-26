# Development and publishing

Windows can edit and publish the source with Git. Build and run the service on Linux. For local Windows development use a Linux environment such as WSL with systemd enabled for service tests.

| Path | Responsibility |
|---|---|
| cmd/autodeploy | CLI executable entry point |
| internal/app/cli.go | Command routing, project scheduling, pause and retry |
| internal/app/config.go | Project paths and settings validation |
| internal/app/github.go | Read-only Git access and exact-commit workflow checks |
| internal/app/wizard.go | Interactive setup and hidden token entry |
| internal/app/deploy.go | Checkouts, Compose image overrides, hooks, health and recovery |
| internal/app/storage.go | File writes, process execution, locking and history |
| deploy/systemd | Per-user timer and service |
| scripts | Source install, uninstall, build, packaging and first Windows publication |
| example | Small local HTTP service for smoke testing |
| vendor | Vendored Go YAML dependency and its upstream license |
| .github/workflows | Validation and tag-triggered release publishing |

## Build on Linux

Use Go 1.23 or newer. From a clean source checkout run:

```bash
go test -mod=vendor ./...
go vet -mod=vendor ./...
bash scripts/package.sh
bash scripts/install.sh
```

Packaging produces both Linux executables and the archives under dist. Source installation uses local executables when present with their checksum file. Rebuild after editing Go code. The top-level install.sh downloads a published release instead.

## Publish

Set VERSION to a new semantic version such as v0.2.1 and update install.sh and README.md to match. Push to main. After verification, the publish job creates the missing release and tag for that commit. Existing releases are skipped. The job needs permission to write release assets. Test the installer on an isolated Linux host.

## Test boundaries

The unit tests simulate Git and Docker failures. The CI example checks Compose independently. Neither proves full production recovery. Exercise a real branch update and a deliberate unhealthy release on an isolated stack before enabling automatic rollback.
