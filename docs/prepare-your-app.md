# Will my project work?

Choose **1 — Add project** for one of these layouts.

| Files AutoDeploy finds | How it runs the app |
|---|---|
| A Compose file | Uses the services, ports and volumes you defined. |
| A Dockerfile with a numeric EXPOSE port | Generates Compose for that port. |
| Vite with npm | Runs the build and serves dist with Nginx. Browser routes are supported. |
| Next.js with npm | Builds the app and runs next start. |
| A single index.html | Serves that one file with Nginx. |

Generated files stay on the VPS. AutoDeploy does not commit anything to your app repository.

## Vite or Next.js

Commit your application code, package.json and package-lock.json. Vite needs a build script that runs vite build. Next.js needs build and start scripts with next start.

Generated builds use Node 22 and npm ci. When a lockfile lacks a Linux x64 or arm64 binary declared with an exact optional version, AutoDeploy looks up its npm integrity and download URL in the build stage. It skips unpinned ranges. The repository and existing locked versions stay unchanged.

## Multiple apps in one repository

Choose **2 — Advanced setup**. Enter the Compose path, or enter `auto` and specify the folder containing the app, such as `frontend`. Use a separate project name for each stack.

## Where is my site?

- Generated web apps use the server's outbound IPv4 address and an available port starting at 18081. Check the URL shown in the menu. Your provider firewall must allow access. A server behind NAT may show a private address.
- Existing Compose files control their own ports. The [example](../example/) uses `127.0.0.1:18080` by default. To expose this demo, set `AUTODEPLOY_DEMO_IP` to an IPv4 address assigned to the VPS in the external environment file during Advanced setup.

Generated sites use plain HTTP. Set up HTTPS before sending credentials. Keep secrets outside Git and use named volumes or absolute host paths for data. AutoDeploy refuses to take over an already running Compose project.

Generated npm builds below 2 GiB RAM limit parallel work and allow Node old space up to 70% of RAM plus half the usable swap, capped at 1536 MiB. Higher-memory builds use 70% of RAM capped at 3072 MiB. These settings never lower the default heap. The build reads free swap and container limits at compile time. Unknown limits get no swap allowance. Swap can slow compilation. No host settings or runtime limits are changed.
