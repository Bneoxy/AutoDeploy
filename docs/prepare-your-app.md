# Prepare your application for AutoDeploy

For quick setup, use the menu's **Add project**. Enter the GitHub repository and branch. No Docker files are required for standard npm Vite or Next.js applications. Commit package.json, package-lock.json and application sources. Vite needs a build script producing dist. Next.js needs build and next start scripts. AutoDeploy generates the Dockerfile and Compose configuration on the VPS.

The following guide covers explicit Compose setups. Choose **Advanced setup** when you need custom configuration or persistent data.

## 1. Choose a layout

**Single service built from source.** Copy the three files from [example](../example/) into the root of your own test repository. You can replace the web page and Dockerfile with your own app later.

```text
my-site/
├── compose.yml
├── Dockerfile
└── index.html
```

[compose.yml](../example/compose.yml) uses `build: .`, so Docker reads the [Dockerfile](../example/Dockerfile) beside it. The example only copies [index.html](../example/index.html) into Nginx. Use the wizard path `compose.yml` if you copied the files to the root, or `example/compose.yml` if you kept the folder.

**Existing frontend, backend and database.** The following paths are examples. If you already have a production Compose file, enter its path and keep your folder names.

```text
my-shop/
├── .github/workflows/ci.yml     # Only when using the CI gate
├── .gitignore
├── .env.example                # Placeholder values only
├── ops/
│   └── compose.production.yml
├── frontend/
│   ├── Dockerfile
│   ├── .dockerignore
│   └── src/
├── backend/
│   ├── Dockerfile
│   ├── .dockerignore
│   └── src/
└── scripts/                    # Optional hook scripts
    ├── backup.sh
    └── migrate.sh
```

Use `ops/compose.production.yml` in the wizard. Build paths resolve relative to the Compose file. The following example assumes the frontend listens on port 3000, the API reads the listed variables and serves port 8080, and the frontend server proxies requests to the API. Adapt these settings to your application.

```yaml
services:
  web:
    build: ../frontend
    restart: unless-stopped
    ports:
      - "127.0.0.1:18080:3000"
    environment:
      API_URL: http://api:8080
    depends_on:
      - api
  api:
    build: ../backend
    restart: unless-stopped
    environment:
      DB_HOST: db
      DB_NAME: shop
      DB_USER: shop
      DB_PASSWORD: ${DB_PASSWORD:?Set DB_PASSWORD}
    depends_on:
      db:
        condition: service_healthy
    volumes:
      - uploads:/app/uploads
  db:
    image: postgres:17-alpine
    restart: unless-stopped
    environment:
      POSTGRES_DB: shop
      POSTGRES_USER: shop
      POSTGRES_PASSWORD: ${DB_PASSWORD:?Set DB_PASSWORD}
    volumes:
      - postgres_data:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U shop -d shop"]
      interval: 5s
      timeout: 3s
      retries: 20
volumes:
  uploads:
  postgres_data:
```

The hostname api works inside the Compose network. Browser JavaScript needs a publicly reachable URL or a same-origin route. Configure your existing reverse proxy to reach the loopback port. AutoDeploy does not manage DNS, TLS or proxy routing. Add service health checks for the API and frontend using commands installed in those images.

**Prebuilt images.** An image-only service needs an accessible registry image instead of a Dockerfile. Ensure the deployment user can pull private images. Change the image tag or digest in Git to trigger an update. Replacing an image at the same tag alone does not change the Git commit.

## 2. Separate server data from source

On the VPS, create the environment file outside the checkout. Use a new path for each app. For the shop example:

```bash
install -d -m 700 "$HOME/.config/my-shop"
umask 077
touch "$HOME/.config/my-shop/production.env"
chmod 600 "$HOME/.config/my-shop/production.env"
nano "$HOME/.config/my-shop/production.env"
realpath "$HOME/.config/my-shop/production.env"
```

Set DB_PASSWORD to a unique strong value. Paste the absolute path printed by realpath into the wizard. The file supplies Compose interpolation. Declare the variables each container needs under environment. A relative env_file entry still points inside the fresh checkout.

Keep real .env files, private keys, backups and local data out of Git and Docker build contexts. Use .gitignore and .dockerignore. Each deployment uses a separate directory. Keep database and upload data in named volumes or persistent absolute host paths. Keep the project name stable because Compose uses it to name volumes.

## 3. Test before enabling automatic deployment

For the three-file example, run these commands from the repository root on a test host with port 18080 free:

```bash
docker compose -p sitecheck -f compose.yml config -q
docker compose -p sitecheck -f compose.yml up -d --build --wait
curl -fsS http://127.0.0.1:18080/
docker compose -p sitecheck -f compose.yml down
```

For the shop example validate with `docker compose -f ops/compose.production.yml --env-file "$HOME/.config/my-shop/production.env" config -q`. Test with isolated data. Never run the sample against existing production volumes.

## 4. Register your repository

Run `~/.local/bin/autodeploy advanced` on the VPS. The registration name becomes the Compose project name. Use a unique name for a new stack.

In Advanced setup enter the Compose and environment paths. Type **a** at the confirmation to customize other options.

| Wizard field | Single site | Shop |
|---|---|---|
| Repository | your-account/my-site | your-account/my-shop |
| Branch | main | main |
| Compose path | compose.yml | ops/compose.production.yml |
| Env file | blank | Absolute path from realpath |
| Workflow | none for a disposable demo | ci.yml |
| HTTP check | http://127.0.0.1:18080/ | A 2xx endpoint that checks your app and its dependencies |
| Poll interval | 60 | 60 |
| Backup and migration | blank | Only tested commands, such as bash scripts/backup.sh |
| Automatic rollback | yes | Enable only for compatible schemas |

For private repos use a repository-scoped token with Contents read and, if enabled, Actions read. With the CI gate enabled, your workflow must run on pushes to the selected branch. Enter the filename, not the display name. A pull request run alone cannot release a commit. Hooks run from the checkout root before Compose starts the new stack. On a fresh database, provide a bootstrap plan before enabling migrations.

## 5. Verify an update

Push a visible change, wait for CI and the next poll, then run `autodeploy status myshop` and `autodeploy history myshop`. Compare the live SHA with your GitHub commit. Check the health endpoint and confirm persistent data survived.

**Already live?** This preview will refuse an existing Compose project. Do not change the name to bypass that check. Test a separate stack on different ports with isolated data, verify backups and recovery, then plan the proxy and data cutover. See [operations](operations.md) for limitations, including unsupported submodules and profiles.
