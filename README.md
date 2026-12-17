# Kinfra - Git to Docker Compose Deployments

A self-hosted tool written in Go for deploying Docker Compose apps from GitHub. I built Kinfra so I could merge a pull request and have the change go live on the Oracle Cloud VM I already use, without SSHing in to rebuild the app myself.

If you already run a few Compose apps on one server, [here's how to try it](#building--running).

# Features

- Automatically deploy changes from a configured GitHub branch
- Register a Compose app and deploy it with `kinfra add --deploy`
- Run each app as its own Compose project with its own environment file and data directory
- Generate Caddy routes by hostname or path, with HTTPS handled by Caddy
- Pause automatic deploys for one app or the whole host, or manually deploy a specific commit
- Edit environment files and the Caddyfile from the CLI, check deployment status, and follow container logs

# How it Works

Kinfra runs on the same machine as the apps. The included systemd timer starts `kinfra sync` about two minutes after the previous run finishes. A merge doesn't trigger anything directly. It changes the commit the next sync sees. There's no Kinfra daemon or webhook server.

![A merge updates the GitHub branch. The systemd timer runs sync, which checks each app in order before the timer schedules the next run.](public/sync.png)

## Deployments

Each repo has a `kinfra.yaml` that tells Kinfra which branch to watch and which Compose file to run. Sync uses `git ls-remote` to read the branch tip without pulling the repo. If the app is already marked as deployed at that SHA, there's nothing to fetch or build. Otherwise Kinfra shallow-fetches that exact SHA, so a push that lands during a deploy doesn't change what gets built.

Before touching the containers, Kinfra reads `kinfra.yaml` from that checkout, checks for conflicts with other registered apps, and asks Compose to validate the merged config, including the generated networking override. It then runs `docker compose up -d --build --remove-orphans --wait --wait-timeout 60` under the app's own Compose project name. Compose waits for services to be running, or healthy if they have health checks. Kinfra updates the Caddy routes after that check. If Caddy is stopped, Kinfra saves the routes for later; a successful deploy isn't proof the public URL works.

### Why the Lock Matters

The timer won't overlap its own runs, but I can still type `kinfra deploy` while sync is building. Without a lock, that second process could check out a different commit in the same directory Compose is building from. Kinfra takes an exclusive file lock before it reads the state it'll act on and holds it until the operation finishes. A competing deploy returns a busy error instead of waiting. Even two different apps share the same config and state files, so the lock isn't per app.

### What Happens When a Deploy Fails?

Getting a good commit onto the server is the straightforward part. I spent about a month and a half building Kinfra, and a lot of that work was figuring out what it should do when a deploy gets halfway through and something goes wrong.

- If validation rejects an update, Kinfra tries to restore the previous checkout without contacting GitHub or touching the containers. If an update changes the watched branch, Kinfra verifies that the new branch exists up front, but doesn't switch to it until Compose and the proxy update succeed.
- If a Caddy reload fails, Kinfra tries to restore the previous route file so the next reload won't pick up the rejected config. Once Compose has started changing containers, Kinfra doesn't automatically roll them back or revert any data.
- Kinfra records the target SHA separately from the last successful SHA in `state.json`. It writes state to a temporary file and renames it into place so `status` never has to read a half-written file. If a deploy fails, sync reports the error and moves on to the next app. It leaves the last successful SHA alone. When it records a failed attempt, it won't retry that SHA for 15 minutes, but it can try a new SHA on the next sync.

### Deployment Flow

[![Detailed sync flow from lock acquisition and commit selection through validation, Compose startup, Caddy, and failure recovery](public/deploy.png)](public/deploy.png)

## Networking

Kinfra generates a Compose override that adds only the services you want to proxy to the shared `kinfra-network`, without replacing their existing Compose networks. It gives each proxied service an app-specific alias and uses that alias in the generated Caddy config, so two apps can both have a service named `frontend`. This keeps the deployment networking out of the Compose file you use locally.

The [example config](kinfra.yaml) sends `/api` to Kygle's backend and everything else on the same hostname to its frontend. Caddy passes the path through as-is, and neither service needs a published host port for Caddy to reach it.

[![The networking that Kinfra automates and manages under the hood in a detailed diagram](public/network.png)](public/network.png)

As you can see from the above example, Kinfra will only expose applications to the public internet if the developer specifies proxies.

## Environment and Data

Kinfra keeps checkouts in `~/apps/<app>`, environment files in `~/.kinfra/env/`, and persistent data in `~/data/<app>`. In Compose, you can use `${KINFRA_ENV_FILE:-.env}` for an `env_file` and `${KINFRA_DATA_DIR:-./data}` for a bind mount. That lets you use the same Compose file locally and on the server. Kinfra creates the data directory, but your app has to mount it and you're still responsible for backups.

## Managing Apps

I wanted the timer to handle most deploys without taking away the option to do one myself. `kinfra pause my-app` leaves the app running and stops automatic deploys for it. Leave off the name to pause the whole host. `resume` makes apps eligible for the next sync rather than deploying immediately, and resuming globally doesn't clear individual app pauses. If I actually want to stop an app, `kinfra down my-app` pauses it first so sync won't start it again.

I can deploy a specific commit with `kinfra deploy my-app --commit <sha>`. Kinfra pauses automatic deploys for that app so the timer won't replace the pinned commit. Deploying without `--commit` goes back to the branch tip and clears the app's pause on success. A global pause still applies to sync, but it doesn't block manual deploys.

- `kinfra env my-app` opens a temporary copy in your editor and asks before saving. It can redeploy the last successful SHA without changing pause settings. It doesn't hold the deploy lock while you're editing. If the lock is busy or the deployment state changed while you were confirming, your edit stays saved and Kinfra skips the redeploy. Use `--no-deploy` to just save.
- `kinfra caddy edit` lets you edit the main Caddyfile and confirm before applying it. Use `--no-reload` to save it without reloading Caddy.
- `kinfra status my-app` shows the recorded deployment result, commit, and pause settings. `kinfra logs my-app backend --follow` streams the backend's container logs (leave off `backend` for the whole app). For logs from the deployment itself, use `sudo journalctl -u kinfra-sync.service`.

# Tech Stack

- CLI: Go + Cobra
- Deployments: Git + Docker Compose
- Reverse proxy and HTTPS: Caddy
- Scheduling: systemd

# Building / Running

The [included installer](scripts/install.sh) is for a Linux host (`amd64` or `arm64`) with systemd, Git 2.31+, and system Docker with Compose v2. Run the Kinfra commands as the same account the timer will use. That account needs Docker access without `sudo`, so only register repos you trust.

Build with the Go version in [`go.mod`](go.mod):

```sh
mkdir -p bin
go build -o ./bin/kinfra ./cmd/kinfra
sudo bash scripts/install.sh --binary ./bin/kinfra
kinfra init
```

Add a `kinfra.yaml` at the root of your app's default branch. Keep it on the branch you deploy from too:

```yaml
name: my-app
branch: main
compose: compose.yaml
```

If you want to expose the app publicly, add routes like the ones in the [example config](kinfra.yaml), point DNS at the host, and run `kinfra caddy up` once ports 80 and 443 are free and reachable. You can leave Caddy off if you don't need public routes.

For a public repo with no environment file, replace the example URL with your repo:

```sh
kinfra add https://github.com/your-user/my-app --no-env --deploy
kinfra status my-app
```

Use `--env-file /path/to/app.env` instead of `--no-env` if your app needs one. If you're moving existing data, leave off `--deploy` to register the app without starting it, then run `kinfra deploy my-app` when it's ready.

For private repos, set `KINFRA_GITHUB_PAT` before running `add`. Export it in your shell for manual commands and set it in `~/.kinfra/auth.env` (mode `0600`) for scheduled sync. Use a fine-grained token with read-only **Contents** access to the repo. Keep it out of the app's environment file; Kinfra doesn't pass the GitHub token to Compose.

Once you've verified the app is working, turn on automatic deployments:

```sh
sudo systemctl enable --now kinfra-sync.timer
```

## Agent Skill

I also wrote [`kinfra-convert`](skills/kinfra-convert/SKILL.md), an agent skill for bringing an existing app over to Kinfra. You can point your coding agent at the skill from the app's repo. It checks your Docker and Compose setup, asks about routes, environment variables, and existing data, and makes the changes needed for Kinfra without replacing how you develop locally. It prepares the repo and documents what you need to do on the host. It doesn't deploy the app for you.

# Why I Built This

Before Kinfra, I'd ZIP up my project, upload it over SFTP, SSH into the VM, and bring the Compose services down and rebuild them by hand. My local files, the GitHub repo, and what was running in production would get out of sync. There were times I'd put off making a small improvement to [Kygle](https://github.com/kylecarey2/kygle) because I didn't feel like going through the whole deployment process again.

Adding an app was even worse. I'd spend 30–45 minutes making sure I zipped up all the right files, setting up DNS and Nginx, getting a certificate with Certbot, and tacking the app onto some Compose file on the server. The apps had separate repos, but it didn't really feel that way when I had to deploy them.

That's been the biggest improvement for me. Once an app's repo is set up, I can add and deploy it in one command. If I want to update one of the apps I already host or change its routing config, I can make the change in that repo. I don't have to go find the right Compose file on the VM or remember which reverse proxy config I touched last time. I still use the same VM. I just spend a lot less time SSHing into it.

I called it Kinfra (**K**yle's **Infra**structure Tool) because it started out as infrastructure tooling for my own projects. If you already host a few Compose apps on one machine and you're doing the same deploy steps by hand, that's exactly what I built it for.

## Why Not Use an Existing Platform?

I looked at Coolify, Dokku, GitHub Actions, and a few smaller Git-to-Compose tools before building Kinfra. A full platform felt like more than I needed (and additional complexity) for a few low-traffic apps on one VM, and a deploy script in GitHub Actions would still leave me wiring up Docker networks and reverse proxies. I wanted one tool to handle an app from registration to removal without changing how I ran it locally. The most awesome part is putting routes in `kinfra.yaml` and letting Kinfra wire up Docker and Caddy instead of doing it by hand.

# License

[MIT License](LICENSE). Free to use, modify, and share.
