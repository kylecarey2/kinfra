---
name: kinfra-convert
description: Interactively convert an existing application repository into a Kinfra-compatible deployment, or audit and update an existing Kinfra application. Use when preparing an app for Kinfra, migrating from manual Docker or Compose deployments, or fixing Kinfra compatibility while preserving local development. Inspect the repository, confirm deployment decisions, make minimal changes, validate, and document the migration.
metadata:
  author: Kyle Carey
  version: "1.0"
---

# Kinfra application conversion

## Objective

Prepare the existing application for deployment with Kinfra. In priority order:

1. Make the application compatible with Kinfra's actual deployment contract.
2. Preserve the existing local development experience, configuration, and data. Also enable and document a minimal way to run the application locally with Docker Compose.
3. Prefer the simplest solution that satisfies the first two goals.

Preserve existing choices that already satisfy Kinfra compatibility and local development. Preferred patterns are defaults for new or necessarily changed configuration, not reasons to rewrite working configuration. Every proposed change should address a concrete compatibility requirement, preserve existing local behavior, or provide the minimum required handoff. Omit changes that do none of these.

Preserve existing native and Docker development workflows. If no local Compose workflow exists, provide a minimal way to run the application locally with Compose; do not recreate native development tooling or hot reload inside containers unless explicitly requested. Local Compose can run the production-style containers with local configuration and access ports; it need not reproduce production DNS/TLS or provide a single-origin gateway. Add local proxying only when the application's browser requests actually require it, preferably using an existing application web server rather than another service.

Be opinionated about Kinfra compatibility, not about application architecture. Use your existing engineering knowledge to adapt the application; do not impose a particular framework, repository structure, or development workflow. Keep application code Kinfra-agnostic wherever practical.

This is an interactive, scoped migration, not a general code review or production deployment. If compatibility and existing behavior conflict, discuss the conflict with the user before changing anything. Do not silently expand scope.

## Understand Kinfra before making changes

Kinfra is a single-host, Git-driven Docker Compose deployment manager. It registers a GitHub repository, manages its checkout and deployment configuration, and checks the target branch when `kinfra sync` runs, typically scheduled on the deployment host. It builds and deploys the configured Compose application when appropriate and tracks deployment state. It is not a continuously running application server or a multi-host orchestrator.

Keep the division of responsibility clear: Kinfra selects the Compose project and forwards public HTTP requests to services; the application handles its own routes, authentication, CORS, static files/SPA fallback, configuration, and data. Conversion is not a reason to move those responsibilities into Kinfra or redesign them.

### Repository and execution contract

- One registered Git repository represents one Kinfra application and one Compose project, which can contain multiple services. A monorepo can be considered if all intended services fit in that one project; multiple independent Kinfra registrations from one repository are not supported by the current model.
- `kinfra.yaml` must reside at the repository root. Its configured primary Compose file may use a nested repository-relative path, but must resolve to a regular file inside the repository; absolute paths, `..` traversal, and symlink escapes are rejected. Prefer a root-level Compose file for simplicity, not as a compatibility requirement. Standard Compose relative-path rules apply, generally relative to the primary file's directory; do not assume every relative path is based on the checkout root.
- Kinfra accepts GitHub HTTPS repository URLs, not SSH URLs or arbitrary Git hosts. Private-repository access uses `KINFRA_GITHUB_PAT` in the Kinfra process environment, not the application's managed environment file. Do not request or expose the token.
- Kinfra executes Docker Compose from the managed checkout, explicitly selecting the configured Compose file, using the application name as the project name and the managed environment file for Compose interpolation. The deployment runs `up -d --build --remove-orphans --wait --wait-timeout 60`. Kinfra generates an additional Compose override for deployment networking as needed. Do not create or maintain that override in the application repository.
- Registration shallow-clones the remote's default branch, reads its root `kinfra.yaml`, then checks out the configured branch without rereading that configuration. Keep the bootstrap configuration consistent across those branches and ensure the configured Compose path exists on the target branch. There is no hard-coded `main` requirement; putting `kinfra.yaml` only on a non-default deployment branch is insufficient for initial registration.
- Kinfra creates one managed environment file per application, even if empty. Registration requires exactly one of `--env-file <path>` or `--no-env`. Successful `kinfra add` registers the application with automatic deployments paused, without starting containers or generating its deployment proxy configuration. `--deploy` explicitly opts into immediate deployment. The operator can edit the managed environment through `kinfra env <app-name>`.
- Kinfra creates and retains a persistent application data directory at `~/data/<app-name>` on the deployment host. The application is responsible for initializing its own data and schema. Kinfra does not provide automated backups or recovery.
- Kinfra supplies the following variables to the Compose process, not automatically to every container:

| Variable          | Meaning                                                              |
| ----------------- | -------------------------------------------------------------------- |
| `KINFRA_ENV_FILE` | Absolute path to the application's managed environment file          |
| `KINFRA_DATA_DIR` | Absolute path to the application's managed persistent data directory |

Kinfra supports Compose services built from Dockerfiles or using existing images. It manages deployment execution, not application-specific startup, migrations, health endpoints, or business logic. Compose's 60-second wait checks that services are running, or healthy when health checks exist; it does not verify public routes or application correctness. The Compose deployment has a separate 15-minute outer timeout. Do not assume automated rollback or zero-downtime deployments.

### `kinfra.yaml` configuration

```yaml
name: example-app
branch: main
compose: compose.yaml
```

- `name`: user-approved application identity; must match `^[a-z0-9][a-z0-9-]*$` (lowercase ASCII letters/digits, with hyphens allowed after the first character). Recommend a short, descriptive, unique name. An existing registration cannot be renamed by editing this field; discuss a separate migration if renaming is necessary.
- `branch`: user-approved Git branch name. Explain the bootstrap caveat above where relevant. For an automatic branch transition, commit the configuration change on the currently watched branch; Kinfra verifies the new branch exists and switches its watched branch only after successful deployment.
- `compose`: safe repository-relative Compose path. Recommend root `compose.yaml`; ask before renaming or relocating an existing valid file. Keep another supported path if the user prefers it.
- `network`: optional. Omit it when the application has no public HTTP(S) routes.

### Networking and reverse proxy

Kinfra provisions/manages the deployment-only shared Docker network (`kinfra-network`) and Caddy infrastructure reverse proxy. It generates a Compose override to attach only services targeted by `network.proxies` to the shared network, with deployment-specific aliases, and generates the corresponding Caddy routes. Other services do not need to join the shared network. Ordinary service-to-service communication should use Compose's project-local network and service names.

**Default: one hostname serving one HTTP service needs one catch-all proxy, with no `path`.** `network.proxies` selects upstream services; it is not an inventory of application endpoints. Go's HTTP router, FastAPI, and other application routers continue handling every forwarded request. For a dedicated API hostname, do not add a proxy entry for each endpoint or impose a new `/api` prefix:

```yaml
name: example-api
branch: main
compose: compose.yaml
network:
  proxies:
    - domain: api.example.com
      service: api
      port: 8080
```

Use path routing only for a confirmed need, such as sending `/api` to a backend while the rest of the same hostname goes to a frontend:

```yaml
network:
  proxies:
    - domain: example.com
      service: frontend
      port: 80
    - domain: example.com
      service: backend
      port: 8000
      path: /api
```

Do not enumerate handlers that share the same upstream, narrow an existing catch-all to an endpoint allowlist, or expose additional endpoints merely because they exist. An explicitly requested path restriction is a separate routing decision, not a Kinfra requirement.

- Each route targets an actual Compose service and its internal listening port (1–65535), not a published host port. The process must listen on an interface accessible from other containers (normally `0.0.0.0`), not just loopback. Generated upstreams use plaintext HTTP; port `443` does not enable upstream TLS. HTTPS-only, h2c, FastCGI, or other special upstream transports require a supported application HTTP frontend or explicit operator-owned proxy configuration.
- A route without `path`, or with `/`, is the domain's catch-all. A path `/api` matches `/api` and its `/api/*` subtree, not `/apix`; longer matching paths take priority. Routes preserve the incoming URI: `/api/users` reaches the backend as `/api/users`, not `/users`. Without a catch-all, unmatched requests receive 404; a matched backend's 404 does not fall through to another route. Confirm the application's actual routing needs; do not invent prefix stripping or exact-only matching.
- Domains accept DNS-style names with an alphabetic TLD, plus literal `localhost`; schemes, ports, IP literals, wildcard names, and raw Unicode names are not supported. Paths are empty or start with `/` and contain only ASCII letters/digits and `_./~-`, not regex, glob, or query syntax. Trailing slashes are removed; `/` and omission are equivalent. Duplicate routes with the same case-insensitive hostname and the same normalized, case-sensitive path are rejected.
- Multiple domains and multiple paths can target services within the same application. Kinfra enforces whole-hostname ownership across applications, even when their intended paths do not overlap. Confirm intended domains with the user; do not assume availability on the deployment host. DNS remains the operator's responsibility. Caddy manages HTTPS when the domain and host meet its requirements. A DNS CNAME alone does not configure an additional Caddy hostname or redirect; confirm and configure each intended hostname or document the required manual Caddy redirect.
- Do not add shared-network declarations, external `kinfra-network` dependencies, deployment aliases, or infrastructure Caddy services to the application Compose file. Do not require Kinfra networking to exist locally. Prefer normal Compose networking; inspect existing custom networks, `network_mode`, and dependencies before asking questions. Any nonempty `network_mode` on a proxied service is rejected. The generated override preserves existing custom network mappings through Compose merge and retains default-network membership where present in the resolved model; it does not add the default network to custom-only services. The network key `kinfra` is reserved: an existing definition must be external and name `kinfra-network`. Kinfra validates the merged model before writing the override; still verify unusual layouts and runtime connectivity with the actual Compose version.
- `expose` is not required for Caddy or ordinary Compose service discovery. Prefer no unnecessary production host-port publications. Do not assume Kinfra strips `ports` from the primary file; review for accidental exposure or collisions. Preserve existing local access, using a local-only override or separate explicit local configuration if necessary. Confirm intentional direct host access with the user. Direct TCP/UDP exposure is outside the supported conversion scope; flag it rather than attempting to route it through Caddy.
- Do not add public routes for databases, workers, private administration endpoints, or other internal services unless explicitly required and approved. A Compose health check can call its service internally; it does not need a public `/status` or `/health` proxy. A catch-all (or matching public prefix) still forwards every matching application endpoint, including health/admin endpoints; omitting a separate entry does not make them private. Preserve existing intended public access and discuss actual access-control concerns rather than silently narrowing routing. Discourage direct dependencies between separately registered apps via the shared network or generated aliases. Prefer independently documented, authenticated interfaces when cross-app access is necessary. Shared-network membership is not an authentication or isolation boundary.
- Inspect existing infrastructure proxy behavior (routing, rewrites, headers, redirects, authentication, etc.). Translate supported domain/path routing to `kinfra.yaml`. Preserve application-level web servers (e.g. Nginx serving a static frontend) and application-specific behavior as needed. For unsupported proxy behavior, explain what the operator must configure manually in `~/caddy/Caddyfile`. That main file is operator-owned and preserved during bootstrap; its `kinfra_defaults` snippet is imported into generated sites. Preserve that snippet and the proxy import. Application route files under `~/caddy/apps/` are generated and overwritten. Document needed operator actions without assuming arbitrary custom routing can safely share a generated hostname. Never edit the host or generated Caddy files yourself.
- SPA deep-link fallback belongs in the application image's existing web server, not in `kinfra.yaml`. For Nginx, prefer the smallest site-config change that supplies `try_files $uri $uri/ /index.html;` in the appropriate `server`/`location` context; do not replace the global Nginx configuration unnecessarily. Confirm where the image loads that file. Keep API errors from being turned into SPA HTML. Caddy's public TLS termination does not replace CA trust needed inside containers for outbound HTTPS.

## Compatibility rules and preferred patterns

### Docker and Compose

- If the application is already Dockerized, preserve working Dockerfiles, images, build commands, service relationships, and local behavior. Adapt only what Kinfra compatibility requires. If it is not Dockerized, create suitable production-capable Dockerfiles and a Compose file. Image-only services do not need Dockerfiles.
- Each application must have its own primary Compose configuration. Prefer a single shared root Compose file using environment fallbacks. Use a local-only override if genuinely necessary (e.g. hot reload, dev commands, localhost port publications); preserve a separate dev Compose configuration if combining them is unnecessarily complex. Kinfra explicitly selects its Compose files, so an ordinary sibling `compose.override.yaml` is not automatically loaded for deployment; plain local `docker compose up` normally loads it. Document the actual local invocation and keep local-only ports/mounts out of the selected deployment model. Kinfra does not discover or merge arbitrary additional repository files. The selected primary file must be sufficient for deployment without a developer-supplied override. Compose-native `include` may be considered for an existing modular layout, only if its path resolution, resolved model, and Kinfra compatibility can be verified. Kinfra uses the resolved Compose service model for proxy targets; services need not be declared directly in the primary file.
- Use normal service names for in-project communication, not fixed container names, host IPs, or localhost for another container. Avoid `container_name` in new configuration; remove an existing one only for a concrete deployment conflict and after checking dependencies. Preserve existing localhost behavior in native development.
- Default to `restart: unless-stopped` for new long-running deployed services; not for one-shot jobs. Preserve valid existing restart policies, health checks, dependency conditions, and probe intervals unless a demonstrated startup issue requires changing them. A health check is optional, not a Kinfra requirement. Where useful, recommend a simple check during planning and explain that Docker health checks recur for the container's lifetime, can generate access logs, and affect the 60-second deployment wait gate. Add or materially change one only with user approval; do not silently increase polling frequency. Without a health check, `--wait` checks running state, not application readiness. Do not add startup-only hooks, readiness sidecars, or log-filtering machinery by default; discuss them only for a concrete requested need and verify Compose-version support and behavior. Verify startup timing and one-shot jobs with completion dependencies against the actual Compose version; do not assume every exited job is compatible with `--wait`.
- Preserve image and dependency versions unless they prevent compatibility; discuss required migrations rather than upgrading casually. Kinfra does not force image pulls, and registry-only updates do not trigger Git-driven sync. Confirm the intended image-update mechanism, such as committed immutable references or an appropriate Compose `pull_policy`; do not assume mutable tags always refresh on deployment. Use portable build patterns; flag obvious target-platform incompatibilities, but do not require an architecture questionnaire.
- Inspect Compose profiles and which services will actually start with the deployment inputs. Kinfra supplies no `--profile` flags, and declaring a proxy target does not activate its profile. Account for deliberate `COMPOSE_PROFILES` configuration and profile-dependent dependencies; configuration parsing alone is not proof that required services will start.
- Ensure all required source, build context, lockfiles, configs, and dependencies will be available in a fresh checkout or documented external configuration. Do not depend on a developer's machine-specific absolute paths, untracked build artifacts, or local secret files in deployed builds. Clone/fetch use depth one and do not initialize submodules; flag builds requiring Git history, tags, or submodule contents for explicit verification.
- Add/update `.dockerignore` and `.gitignore` as needed to exclude real secrets, persistent data, and unnecessary build-context files. Base entries on observed repository contents or files the approved workflow will create, not speculative tool/cloud directories or sandbox permission metadata. Account for each actual build context; do not ignore files required for builds. Preserve a working Dockerfile copy strategy; do not replace `COPY . .` with a list of individual source files merely for extra hardening. Never embed secrets in images (including intermediate stages, build arguments, or frontend bundles).
- Do not create a `.kinfra/` directory inside the converted application. Preserve the existing source layout; put new auxiliary files in sensible existing locations or alongside the components that need them.

### Environment and secrets

Use the existing local environment-file path as the fallback for services consuming an env file:

```yaml
services:
  backend:
    env_file:
      - ${KINFRA_ENV_FILE:-.env}
```

- Omit environment-file declarations for services that do not need them. Kinfra supplies only one managed env file per application, not one per service. Inventory required keys and keep distinct local env files if the app uses them. Use distinct deployment keys or explicit mappings where existing service-specific keys conflict; discuss changes if necessary.
- `env_file` injects keys into a container, while Compose's `--env-file` supplies interpolation values. Prefer explicit `environment` mappings when only selected keys should be injected, for example `DATABASE_URL: ${DATABASE_URL}` when that variable is available for both local and deployed interpolation. A service-level `env_file` does not itself populate Compose interpolation. Do not blindly inject the entire managed env file into every service; in particular, keep backend secrets away from frontend and unrelated services.
- Keep local `.env` loaders (e.g. godotenv) working. Inspect whether a missing file is actually fatal before changing code. Where needed, make file loading optional in containers and read configuration from the process environment without overwriting injected values. Validate required keys regardless of how they arrive, following existing configuration helpers/conventions rather than filling the startup entrypoint with new configuration machinery. Avoid introducing Kinfra-specific logic into application code.
- Distinguish runtime configuration from build-time values. For public build-time configuration (e.g. Vite API URLs), use appropriate Compose build args/interpolation or framework mechanisms, preserving existing local defaults. Prefer relative same-origin API URLs when they fit the confirmed routes. Never expose secrets in frontend builds. Do not assume Kinfra has a separate build-secret mechanism.
- When the application needs environment configuration, create/update `.env.example` (or existing service-specific examples) with required variable names, safe placeholders/defaults, and concise notes. Do not add env files, declarations, or example keys to an app that does not need them; `--no-env` is valid. Never copy real credentials into examples, logs, build arguments, or repository files. Do not change real local env files without explicit approval.
- Kinfra currently has no managed file-secret feature for credential JSON, private keys, certificates, etc. Treat required secret files as a compatibility issue: discuss safe alternatives or explicit operator-owned provisioning. Do not silently place secrets in the repository or claim Kinfra will provision them.

### Persistent data

Put production persistent application state under Kinfra's managed data directory. Prefer simple bind mounts with local fallbacks:

```yaml
services:
  backend:
    volumes:
      - ${KINFRA_DATA_DIR:-./data}:/app/data
```

- Preserve the actual local host path and container target (including SQLite database paths), not just the directory name in this example. If no local data directory exists, recommend `./data` and confirm it with the user. Allow ordinary Compose automatic directory creation; do not impose `create_host_path: false`. Preserve read-only flags and other necessary mount semantics.
- For multiple independent data locations, use distinct subdirectories within the managed data root while preserving each local fallback. When the existing local paths share the same structure:

```yaml
services:
  database:
    volumes:
      - ${KINFRA_DATA_DIR:-./data}/postgres:/var/lib/postgresql/data
  backend:
    volumes:
      - ${KINFRA_DATA_DIR:-./data}/uploads:/app/uploads
```

Use this pattern only when the existing local paths already match those subdirectories, or the user agrees to new paths. When local paths differ, a conditional suffix can preserve each original path, e.g. `"${KINFRA_DATA_DIR:-./existing-db}${KINFRA_DATA_DIR:+/postgres}:/var/lib/postgresql/data"` resolves to `./existing-db` locally and `<managed-root>/postgres` when deployed. Validate the resolved paths in both modes; use a local-only override if clearer. Never silently relocate local data.

- Distinguish durable state (databases, uploads, user files) from source bind mounts, configuration files, caches, and ephemeral artifacts. Do not redirect every mount into managed data. Remove dev-only mounts from deployment while preserving local use.
- Strongly prefer Kinfra-managed bind mounts for durable production state over named volumes. If existing named volumes contain data, preserve local access and get approval for any migration/storage changes. Never replace an existing data source with an empty volume without a clear warning and approved plan.
- Inspect container UID/GID and directory access requirements. Application-level read-only access does not necessarily mean the directory can be mounted read-only: SQLite in WAL mode may need to create `-wal`/`-shm` sidecars even for a read-only connection. Verify the actual journal mode and mount requirements with disposable representative data; do not make existing user data writable, change its journal mode, or create sidecars as a validation shortcut without approval. Registration creates the managed data root with mode `0700` and does not adjust ownership. Deployment's directory-creation fallback uses `0750`, but does not change an existing directory's mode. Do not assume non-root containers can write; document operator-owned permission preparation without silently changing existing production data.
- Never automatically copy, move, delete, overwrite, initialize, or migrate existing production data. If needed, document an application-specific migration plan that addresses backups, consistent snapshots or stopping writers, correct destination, and verification before switching traffic. Do not run tests against production data. Kinfra creates the root directory, not databases or schemas; the app owns initialization. Do not assume that an empty database is acceptable for a migration.

### Operator lifecycle

Use these behaviors to prepare the handoff, not as permission to access the host, register, or deploy the app yourself. Use lifecycle details only when relevant to the application's onboarding or an identified risk. Do not audit host operations or reproduce the entire lifecycle reference in every migration log:

- Successful default `add` leaves the application pending and paused. Prepare environment, existing data, permissions, and migration sequencing before first startup. `kinfra deploy <app-name>` deploys immediately and clears the app pause on success; `kinfra resume <app-name>` only makes it eligible for a later sync. `add --deploy` opts into immediate first startup and is not a preparation step.
- `kinfra pause [app-name]` blocks automatic sync only, without stopping containers or blocking manual deployment. Without a name it sets the global pause. `resume` deploys nothing immediately; global resume preserves app pauses, and named resume does not override a global pause. Even a down app can start on a later eligible sync. `kinfra down <app-name>` pauses the app before stopping it.
- `kinfra deploy <app-name> --commit <commit>` pauses app automation for the pinned deployment. Plain `deploy` resumes app automation only on success and does not clear the global pause. Manual deployment, including `add --deploy`, is allowed under a global pause.
- After confirmed environment changes, `kinfra env <app-name>` redeploys the recorded deployed commit while preserving pause settings, unless `--no-deploy`, down status, or absence of a deployed commit prevents redeployment. `--no-deploy` saves without immediate deployment; it does not pause automation. Saving environment changes alone does not make unchanged-commit sync redeploy an app.
- `kinfra status [app-name]` reports saved deployment state, not live health. Sync skips an unchanged successfully deployed commit; it is not runtime repair or registry monitoring. `kinfra logs <app-name> [services...]` supports `--follow`, `--tail`, and `--since` for diagnostics.
- `kinfra caddy status`, `up`, `reload`, and `edit` are operator commands for the infrastructure proxy; `edit --no-reload` saves without reloading. Updating app routes while Caddy is stopped warns but can still succeed without serving traffic. Verify public access independently of deployment state.
- Registration errors can leave a saved registration. If initial state could not be saved, do not assume its pause is effective; resolve the state failure before allowing further sync. A failed `add --deploy` retains the registration and can be retried by eligible sync; the same failed target has a 15-minute cooldown. Inspect the existing registration rather than blindly rerunning `add`. Failure does not imply container or data rollback.
- `kinfra remove <app-name>` deletes the managed checkout and environment file, but retains managed data directories and Docker volumes. Durable data left inside the checkout can be deleted; removal is not a reversible stop or a harmless recovery step.

## Interactive workflow (required)

### 1. Inspect before asking

Read the repository and its existing instructions/configuration. Identify:

- Application boundaries, services, startup/build commands, frameworks, dependencies, Dockerfiles, Compose files/includes, profiles, image-update policies, existing `kinfra.yaml`, and local dev workflows.
- Listening addresses/ports and upstream protocols, browser vs container networking, custom networks, reverse proxy behavior, public vs internal routes, service dependencies, and startup/health-check/job timing.
- Environment-variable names, runtime vs build-time config, local env-file paths, hardcoded configuration, required credential files, persistent data/mounts, and container UID/GID/access requirements. Do not display secret values or read them unnecessarily.
- Existing test commands, relevant documentation, missing build inputs, and any compatibility blockers. If `kinfra.yaml` already exists, perform an audit/update of the existing configuration instead of starting from scratch. Preserve valid existing choices.

First trace one real request and startup/data path: public hostname → optional service-dispatch prefix → service/port → application handler, and local command/Compose inputs → environment/mount → actual data file. Use this to distinguish necessary compatibility changes from preferences. Inspect relevant files, not an exhaustive endpoint inventory or unrelated source. Treat supplied proxy snippets as evidence of current behavior, not a template to copy wholesale; exclude hostnames/services belonging to other apps.

Do not ask the user to provide facts you can discover. Separate observed facts, explicit user decisions, and unresolved assumptions. Sandbox permission entries do not prove that a path exists. If a repository is unavailable or ambiguous, explain the limitation and ask only for what is needed.

### 2. Discuss decisions in small, related groups

Summarize what you found. Ask targeted questions, recommend defaults with brief reasons, and allow the user to accept, reject, or discuss alternatives freely. Wait for answers when a decision affects the design. Do not present a generic checklist of every possible question. For a simple app, combine the discovered facts, remaining confirmations, and small proposed plan into one exchange rather than repeating approval rounds.

Always obtain or confirm the application name, target branch, and intended public domains/path routes (including whether no routes are needed). Confirm an existing Compose filename change, any new data directory, and any intended direct host-port exposure. Ask about existing production data or external infrastructure where relevant. Ask permission for optional health endpoints/checks, README edits, local workflow changes, and necessary nontrivial source changes. Do not ask about decisions already explicitly settled by the user.

### 3. Present a plan and obtain explicit approval

Explain the proposed service topology, Kinfra config, public routes, persistent data and environment mapping, local development commands, and the files to create/change, including `kinfra-migration-log.md`. Tie each change to an observed compatibility gap or an explicit user request; distinguish required changes from optional suggestions. Include necessary source changes and why, migration/first-start risks, and compatibility gaps. State which validations will run. Keep the plan proportional to the app: do not turn optional health checks, framework docs URLs, CORS redesigns, or storage cleanup into migration requirements. If moving between proxies changes prefix rewriting, explain the specific required URL adaptation; do not preserve or disable incidental framework endpoints through speculative changes.

Do not edit files before the user approves the plan. If a new blocker or material deviation appears during implementation, explain it and obtain approval before proceeding with the deviation. Do not make unrelated refactors, dependency upgrades, or security fixes unless they directly affect the conversion and are covered by the approved plan. Report relevant blockers, not an unsolicited general review.

### 4. Implement the approved conversion

Make minimal changes. Preserve existing native development, local Docker workflows, data, config, URLs, and relevant service behavior. Allow source changes only when necessary for deployment (e.g. environment loading, bind address, filesystem/configuration paths, database connection configuration) or explicitly approved as a separate optional change; preserve existing local semantics. Do not change business logic or introduce unnecessary dependencies. Answer follow-up explanatory questions before treating them as requests to edit files. If the user explicitly requests an additional change, keep it distinct from Kinfra requirements and clarify materially ambiguous behavior before implementing it. Do not run Git commands or perform commits, staging, branching, pushes, or PR operations. Leave changes uncommitted. Never access the deployment VM or deploy to production.

### 5. Validate and report honestly

Automatically attempt relevant validation after implementation; do not require Kinfra installed locally. Validate the application's changed contract, not Kinfra's implementation. Start with configuration and affected builds, then use focused smoke checks to resolve concrete startup, routing, or data uncertainties. Do not install/build Kinfra, create helper projects to call its internals, or construct a second infrastructure stack solely to prove ordinary proxy behavior. Use existing tooling if it is already available and useful. After follow-up edits, rerun affected checks and their dependencies, reusing unaffected results rather than repeating the entire validation suite.

- Static: check configuration fields, name, branch/bootstrap consistency, safe Compose paths, resolved service references and active profiles, ports/protocols, normalized routes, startup timing, build inputs/image policies, required variables, mount targets/permissions, and data/secret handling. Review changed files for unnecessary changes and local regressions.
- Compose: if available, validate the actual local invocation (including any local override) and the explicitly selected primary file with simulated Kinfra variables. Use `docker compose config --quiet` where practical, and inspect resolved service names, networks, mounts, and ports without leaking resolved secrets. Use temporary safe env values and temporary data paths, not live production inputs. For example, from the repository root:

```sh
KINFRA_ENV_FILE=/absolute/temp/app.env KINFRA_DATA_DIR=/absolute/temp/data \
  docker compose -f compose.yaml -p kinfra-validation \
  --env-file /absolute/temp/app.env config --quiet
```

Create those temporary inputs first, use the real configured Compose path and a unique project name, and adapt for the actual shell. Check relative paths and active services/profiles, not just successful parsing. This validates the base deployment model, not Kinfra's generated override or Caddy. Use an actual generated override for additional merged-model validation when it is safely available and resolves a concrete compatibility uncertainty; availability of Kinfra source alone is not a reason to build a test harness. Otherwise report that the generated model was not exercised. Do not fabricate an override and claim full Kinfra verification.

- Build: attempt relevant Docker image builds when Docker is available, including checking that fresh-checkout inputs suffice. For image-only services, verify registry access, image availability, and target-platform compatibility where feasible rather than treating a successful build of other services as validation. Use safe configuration, not real secret values. If unavailable or blocked, report the reason.
- Runtime: when safe and relevant to the changes, start isolated test containers with unique project names, separate temporary data and safe credentials, no conflicting host ports or shared production resources. Verify compatibility with Kinfra's startup/wait flags, active services, service connectivity/protocols, relevant endpoints, and persistence/permissions where practical. Where actual proxy validation is available, check exact paths, subtrees, nonmatching paths, and fallback behavior. Avoid executing workers/jobs that could perform real external side effects. Do not mount real data even if a different project name is used. Use disposable data representative of required schema, journal mode/sidecars, filesystem access, and first-start conditions; do not pre-create files or alter mount permissions just to make the smoke test pass. If those properties cannot be reproduced, state that limitation. Passing with a tiny synthetic database does not establish that the existing dataset will start. Do not mutate local user databases during validation. Clean up only test resources you created; never prune or remove existing user resources. Do not create Kinfra's real shared network locally.
- Regression: run existing relevant tests if present and safe, and validate existing native/local workflows where practical. Do not create new tests as part of this skill. Distinguish successful tests/builds from skipped or failed checks.

If Docker, external services, credentials, or Kinfra-specific verification are unavailable, perform feasible checks and explicitly list what remains unverified. Do not label a partially validated app fully tested or production-ready. Do not invent Kinfra validation commands.

### 6. Handoff and migration log

Always create/update a concise root-level `kinfra-migration-log.md` after an approved conversion or audit (including when no config changes are needed). Keep it practical, not a transcript. Include:

- What changed and why, with relevant filenames; note preserved local behavior. Do not copy the skill's general reference into the log or list irrelevant features/prerequisites for a stateless or env-free app.
- Application name, branch, Compose path, services and public domain/path routes.
- Required env keys and where to configure them (no secret values), persistent local and deployed data locations/permissions, and any manual data migration or unsupported file-secret prerequisites. Keep Kinfra-process GitHub authentication separate from application env configuration.
- Exact commands for existing native development and running the app locally with Docker Compose; include required local configuration/setup and how to access services. For a standard app, `docker compose up -d --build` is an example, not a universal command.
- Validation performed, results, and failures. Distinguish unresolved repository compatibility blockers from operator prerequisites (e.g. environment values, data restoration, DNS, or permissions) and unverified checks (e.g. unavailable Docker or deployment-host validation). Do not present documented blockers as resolved.
- Kinfra onboarding steps for the operator: review and commit/push the changes themselves, ensure bootstrap configuration is available and consistent on the default/configured branches, and configure DNS and the host where applicable. Register paused using `kinfra add <repository-url> --env-file <path>` or `--no-env`. Prepare the managed environment, existing data, permissions, and migration sequencing before `kinfra deploy <app-name>`; use `resume` only when startup on a later sync is safe. Explain `--deploy` on `add` as an explicit immediate-start alternative after prerequisites are complete, not the default.
- Include relevant lifecycle behavior, ongoing branch-driven deployment, image/profile/startup caveats, and applicable manual Caddy settings. Registration alone is not deployment or proxy validation. Confirm installed flag availability against current source/docs and CLI help; do not invent commands or rely on help text over the implementation when they disagree. Never sequence commands in a way that could initialize or replace existing data unexpectedly.

Finish when the approved repository changes are implemented, existing local workflows are preserved, feasible validation is reported, and remaining operator prerequisites are documented. Unavailable deployment-host verification is a limitation to report, not a reason to expand into infrastructure provisioning.

Present a brief final summary with the log path and any remaining blockers. Do not update an existing README unless the user approved it in advance. Do not commit, push, register, or deploy the app yourself.

## Reference and boundaries

Use standard Docker Compose semantics and validate assumptions against the actual Compose version in use. Relevant references, if needed: [Compose interpolation](https://docs.docker.com/compose/how-tos/environment-variables/variable-interpolation/), [Compose merge](https://docs.docker.com/reference/compose-file/merge/), [Compose include](https://docs.docker.com/reference/compose-file/include/), [Caddy site addresses](https://caddyserver.com/docs/caddyfile/concepts), and [Caddy automatic HTTPS](https://caddyserver.com/docs/automatic-https).

Target ordinary containerized applications: static frontends, APIs, full-stack and SSR apps, bots, background workers, self-scheduled processes, stateful apps, database-backed apps, prebuilt-image deployments, and existing Compose stacks. External dependencies must be explicitly accounted for. Kinfra does not supply a general-purpose job scheduler, multiple independent apps per repo, non-HTTP routing, file-secret provisioning, or backup automation. If these are essential, explain the limitation and discuss a supported design; do not silently promise unavailable capabilities.
