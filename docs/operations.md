# Operating AutoDeploy

## GitHub access

Create a fine-grained token at https://github.com/settings/personal-access-tokens/new scoped to just the selected private repository. Grant Contents read and, for the CI gate, Actions read. Public repos can use an empty token subject to GitHub rate limits. Paste at the hidden prompt only. Tokens are local plaintext mode 0600 under ~/.local/share/autodeploy/NAME/token. Never commit them. Use autodeploy token NAME to rotate. A missing workflow or HTTP error blocks deployment. The gate requires a successful push run on the chosen branch for that exact SHA. A PR-only workflow won't qualify. Use a workflow that actually runs the tests you need.

## Project settings and recovery

State lives under ~/.local/share/autodeploy/NAME/. Pause before editing config.yml. The fields are repo, branch, compose, env, workflow, health, interval, backup, migrate and rollback. Empty workflow disables the CI gate. The timer checks due projects sequentially every 30 seconds after the last run, with a minimum per-project interval of 60 seconds. Slow builds delay later projects. Total service timeout is two hours.

    autodeploy list
    autodeploy check NAME
    autodeploy deploy NAME
    autodeploy pause NAME
    autodeploy resume NAME
    autodeploy rollback NAME
    autodeploy retry NAME
    autodeploy remove NAME

Deploy checks for a new eligible commit immediately. Pause prevents future updates. Rollback uses the previous local set of tagged images and release files and leaves updates paused. After an interrupted deployment, rollback attempts the last known healthy release. A failed update pauses the project. Read the journal and inspect the database before retry. Retry clears the failure marker and enables deployment of the latest eligible commit, which can run hooks again. Make hooks idempotent. A first failed update has no rollback target and may leave containers to inspect. Remove archives paused project files including tokens, leaving Docker untouched. Revoke old tokens. bash scripts/uninstall.sh disables the timer and removes the executable and units while preserving project files.

## Deployment contract

Use one self-contained Compose file with a unique project name. This preview targets new stacks. It refuses to adopt existing containers with the same project label. Never register the same app under a new name against live ports or production data. Plan the migration first. Use named volumes or absolute external paths for persistent data. Relative bind mounts change with each release. Avoid fixed container names, shared writable paths, floating database versions, submodules, LFS, profiles, Swarm, and services that need a separate registry login unless already configured. Never put secrets in your Git tree. The env file is for Compose interpolation via --env-file. Pass values into services explicitly. It is not copied into the checkout. Use a private file outside the repository. A relative env_file declaration inside Compose is a separate setting.

Each commit gets a fresh shallow clone with .git removed. The tool builds local services and pulls image-only services, applying a generated override with local per-release tags. It rechecks CI and branch before executing optional Bash commands in the release root, first backup then migration. Those commands inherit IMAGE_TAG, DEPLOY_SHA, COMPOSE_PROJECT_NAME, DEPLOY_COMPOSE_FILE, DEPLOY_OVERRIDE and DEPLOY_ENV_FILE. Example migration hook for an app with an api migration command and an existing database, assuming a configured env file:

    docker compose -p "$COMPOSE_PROJECT_NAME" -f "$DEPLOY_COMPOSE_FILE" -f "$DEPLOY_OVERRIDE" --env-file "$DEPLOY_ENV_FILE" run --rm --no-deps api migrate

Configure and test your own backup command that exits nonzero on failure. There is no built-in database recovery. Use backwards-compatible migrations and verify backups independently. Do not put secrets in commands or log output.

Compose up uses --wait and --remove-orphans for the selected project. Add container health checks and a direct origin HTTP endpoint returning 2xx. Containers without checks only have to start. No zero-downtime guarantee. Optional application rollback on failed startup or HTTP checks cannot undo migrations, volume writes, environment changes or external effects. It requires retained local images. Disk cleanup is manual in this version. Monitor docker system df and the releases directory. Do not prune rollback images.
