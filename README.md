# Kinfra

A Git to Docker Compose deployment tool.

## GitHub authentication

Kinfra supports public and private GitHub repositories over HTTPS. Repository owners can differ between applications; they do not need to match the account that owns the token.

- Public repositories work without a token.
- For private repositories, set `KINFRA_GITHUB_PAT` in the environment of the process running Kinfra, including any scheduled job or service.
- Prefer a fine-grained personal access token with access to the required repositories and **Contents: read-only** permission. Organization approval or SSO authorization may also be required. Fine-grained tokens target a single resource owner, so one token may not cover private repositories across multiple owners.

Kinfra uses the token whenever it is set. An expired or invalid token may cause public repository operations to fail as well; it does not silently retry without credentials. Git authentication is noninteractive.

Authentication requires Git 2.31 or newer (`--config-env`). The token is passed through the Git subprocess environment, not command arguments or saved remote URLs. It is not written to Kinfra configuration or forwarded to Docker Compose. Treat the process environment as sensitive, and do not put this token in an application's environment file.

## Build

```bash
go build -o ./bin/kinfra ./cmd/kinfra
```
