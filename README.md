# AutoDeploy

Deploy a trusted GitHub project on a Linux VPS. Enter **repository** and **branch**. AutoDeploy detects the project, builds it with Docker Compose and watches for new commits.

## Install and open the menu

SSH as a dedicated non-root deployment user with sudo. Review [the installer](install.sh) and [host setup](scripts/dependencies.sh) before running them.

```bash
curl -fsSL https://raw.githubusercontent.com/Bneoxy/AutoDeploy/v0.4.0/install.sh | bash -s -- v0.4.0 --menu
```

On Ubuntu or Debian with systemd the installer attempts to install missing Git, Docker Engine, Buildx, Compose and supporting packages. You need Bash, curl, a working package manager and sudo to bootstrap. It may add your account to the docker group, which grants root-equivalent access. It does not remove conflicting packages or open firewall rules. A fresh server can take several minutes.

Run `~/.local/bin/autodeploy` to reopen the menu. Omit --menu to install only, or use --setup to go directly to the two prompts.

## 1. Select Add project

```text
AutoDeploy  |  Projects
1 Add project    2 Advanced setup    3 Check GitHub   4 Deploy
5 History        6 Pause             7 Resume         8 Retry
9 Rollback       T Replace token     0 Exit
```

## 2. Enter the repository and branch

```text
1/2  GitHub repository [] your-account/my-site
2/2  Branch [master]
```

Paste a GitHub URL or owner/repository. Press Enter to accept the detected default branch. **Submitting the branch enables deployment** with Docker access. Private repos also require authentication. Only use code you trust. Choose Advanced setup instead to review paths, environment files, hooks, workflow requirements and rollback before enabling.

## 3. Open the reported address

For generated projects, the CLI prints a URL such as http://192.0.2.10:18081/. It uses the host's outbound IPv4 address and an available TCP port starting at 18081. The page becomes available after a successful build and health check. HTTP is unencrypted. Use a provider firewall to restrict access and configure HTTPS before using credentials. On NAT networks the address may be private. Existing Compose projects retain their own port mappings.

## What AutoDeploy detects

| Repository contents | Behavior |
|---|---|
| Standard root Compose file | Uses the existing services, ports and volumes. Can generate a missing Dockerfile for a supported build context. |
| Dockerfile without Compose | Uses its last numeric EXPOSE port and generates Compose. |
| npm Vite app | Builds dist with Node 22 and serves it with Nginx, including browser route fallback. |
| npm Next.js app | Builds with Node 22 and runs next start on port 3000 inside the container. |
| Single index.html | Serves that file with Nginx. Use a Dockerfile for additional static assets. |
| One nested app | Detects its directory. For ambiguous layouts use Advanced setup. |

Generated files stay in the VPS release directory. No source repository changes are needed. The generated Next.js build raises older Next 15 and 16 versions to at least 15.5.31 and 16.5.2 respectively inside the image. Test compatibility and keep source dependencies updated. For exact dependency control provide your own Dockerfile. Custom runtimes, workspaces, build-time secrets and non-npm package managers may require explicit project files.

AutoDeploy detects .github/workflows/ci.yml or ci.yaml at registration and waits for a successful push run on the exact commit. If neither exists, quick setup deploys without a CI gate. The default polling interval is 60 seconds. A failed deployment pauses updates. Check history before retrying. Application rollback cannot undo database changes.

## Guides

- [Prepare your own application](docs/prepare-your-app.md)
- [Private access, settings and recovery](docs/operations.md)
- [Troubleshooting](docs/troubleshooting.md)
- [Build and release](docs/development.md)
- [Example project](example/)
