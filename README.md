# Kinfra

A Git to Docker Compose deployment tool.

## GitHub authentication

Kinfra supports public and private GitHub repositories over HTTPS. Repository owners can differ between applications; they do not need to match the account that owns the token.

- Public repositories work without a token.
- For private repositories, set `KINFRA_GITHUB_PAT` in the environment of the process running Kinfra, including any scheduled job or service.
- Prefer a fine-grained personal access token with access to the required repositories and **Contents: read-only** permission. Organization approval or SSO authorization may also be required. Fine-grained tokens target a single resource owner, so one token may not cover private repositories across multiple owners.

Kinfra uses the token whenever it is set. An expired or invalid token may cause public repository operations to fail as well; it does not silently retry without credentials. Git authentication is noninteractive.

Authentication requires Git 2.31 or newer (`--config-env`). The token is passed through the Git subprocess environment, not command arguments or saved remote URLs. It is not written to Kinfra configuration or forwarded to Docker Compose. Treat the process environment as sensitive, and do not put this token in an application's environment file.

## Output

Messages use `[!]` for information, `[S]` for success, `[W]` for warnings, and `[X]` for errors. Logs go to stderr; `status` results go to stdout. Errors are printed once, with indented details.

Use `--verbose` to see Git output and live Docker output. Git output is shown after each operation completes. Otherwise, tool output is hidden unless an operation fails. `sync` prints one summary and only reports individual skips when verbose. Under systemd, output goes to the journal with the normal service settings.

Colors use basic terminal escape codes; set `NO_COLOR=1` to disable them. No log files are created. Treat verbose output as sensitive: external tools may print application secrets.

## Build

```bash
go build -o ./bin/kinfra ./cmd/kinfra
```
