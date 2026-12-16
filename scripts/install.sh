#!/usr/bin/env bash
# stop on unhandled failures unset variables and failures inside pipelines
# expected failures are handled explicitly with a useful error message
set -euo pipefail

# local binary installation for linux hosts using system docker and systemd
# keep this script and the adjacent systemd directory together when uploading
# run with sudo but run normal kinfra commands as the deployment account
# this never initializes kinfra or enables the timer and never edits user data

usage() {
    # quoting the delimiter keeps example paths and text literal
    cat <<'EOF'
Usage: sudo bash scripts/install.sh --binary /path/to/kinfra [--user ubuntu]

Install a trusted, prebuilt Linux amd64 or arm64 binary and systemd units.
The deployment account defaults to SUDO_USER; direct root use needs --user.
Requires existing system Docker, Compose v2, Git >= 2.31, and Docker access
without sudo for that account. No packages are installed or downloaded.

Upload this script together with scripts/systemd/ and the binary via SFTP.
Stop kinfra-sync.timer and let any running sync finish before an upgrade.
Reruns replace only /usr/local/bin/kinfra and the two systemd unit files.
Configuration, credentials, checkouts, data, and Caddy files are untouched.
Existing systemd drop-ins and the timer's enabled state are preserved.
EOF
}

# report failures on stderr and return a nonzero exit status to the caller
fail() {
    printf 'error: %s\n' "$*" >&2
    exit 1
}

# sudo records the original login account so installation does not select root
# the fallback handles direct root sessions where an explicit user is required
binary=
deploy_user=${SUDO_USER:-}
# consume each option and its value while rejecting missing or unknown arguments
# argument parsing comes first so help works without root or systemd
while (($#)); do
    case "$1" in
        --binary|--user)
            (($# >= 2)) && [[ -n "$2" && "$2" != --* ]] || fail "$1 requires a value"
            case "$1" in
                --binary) binary=$2 ;;
                --user) deploy_user=$2 ;;
            esac
            shift 2
            ;;
        -h|--help) usage; exit 0 ;;
        *) fail "unknown argument: $1 (use --help)" ;;
    esac
done

# only the installer needs root because it writes system owned files
# reject unsupported hosts before creating or replacing anything
[[ -n "$binary" ]] || fail 'provide --binary /path/to/kinfra'
[[ $(uname -s) == Linux ]] || fail 'only Linux is supported'
[[ $EUID == 0 ]] || fail 'run this installer with sudo'
[[ -d /run/systemd/system ]] || fail 'systemd must be running as the system manager'
[[ -n "$deploy_user" && "$deploy_user" != root ]] || fail 'provide --user with a non-root deployment account'
# constrain rendered values to avoid shell and systemd escaping ambiguities
[[ "$deploy_user" =~ ^[a-zA-Z_][a-zA-Z0-9_-]*\$?$ ]] || fail 'unsupported deployment account name'

# use existing host tools rather than installing packages or changing the host
for tool in getent runuser timeout git docker od tr install mktemp mv sed systemctl; do
    command -v "$tool" >/dev/null || fail "missing prerequisite: $tool"
done
# read the account database rather than assuming the home is under home
# passwd fields are colon separated and unused fields are discarded
account=$(getent passwd "$deploy_user") || fail "account does not exist: $deploy_user"
IFS=: read -r account_name _ account_uid _ _ deploy_home _ <<< "$account"
[[ "$account_uid" != 0 ]] || fail 'the deployment account must not have uid 0'
[[ "$deploy_home" =~ ^/[a-zA-Z0-9_./-]+$ && -d "$deploy_home" ]] || fail 'home must be an existing absolute path without spaces or special characters'

# locate templates relative to this script regardless of the current directory
# a masked or linked unit is intentional host configuration and must not be replaced
script_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
for unit in kinfra-sync.service kinfra-sync.timer; do
    [[ -f "$script_dir/systemd/$unit" ]] || fail "missing template: $script_dir/systemd/$unit"
    [[ ! -L "/etc/systemd/system/$unit" ]] || fail "refusing to replace symlink /etc/systemd/system/$unit (check for a mask or linked unit)"
done
[[ -f "$binary" && -r "$binary" ]] || fail "binary is not a readable regular file: $binary"

# verify the elf header without executing the uploaded binary as root
# od reads the first twenty bytes as decimal values and tr joins them for read
# the magic bytes identify elf and the next two select 64 bit little endian
# this is an architecture sanity check not a checksum or proof of authenticity
read -r -a header <<< "$(od -An -v -t u1 -N20 -- "$binary" | tr '\n' ' ')"
[[ ${header[0]:-} == 127 && ${header[1]:-} == 69 && ${header[2]:-} == 76 && ${header[3]:-} == 70 && ${header[4]:-} == 2 && ${header[5]:-} == 1 ]] || fail 'expected a 64-bit little-endian Linux ELF binary'
# the elf machine field at byte offsets eighteen and nineteen must match the host
# these numeric identifiers are defined by the elf format for amd64 and arm64
case "$(uname -m)" in
    x86_64) machine=62 ;;
    aarch64|arm64) machine=183 ;;
    *) fail 'only amd64 and arm64 hosts are supported' ;;
esac
[[ ${header[18]:-} == "$machine" && ${header[19]:-} == 0 ]] || fail 'binary architecture does not match this host'

# use the same home path and docker endpoint as the service
# runuser switches accounts and loads group membership for docker socket access
# env clears inherited sudo settings and does not source shell startup files
# these checks need no github token and each has a thirty second timeout
as_user() {
    timeout 30s runuser -u "$deploy_user" -- env -i \
        HOME="$deploy_home" USER="$deploy_user" LOGNAME="$deploy_user" \
        PATH=/usr/local/bin:/usr/bin:/bin NO_COLOR=1 \
        DOCKER_HOST=unix:///var/run/docker.sock DOCKER_CONTEXT=default "$@"
}
# check prerequisites as the account that will actually deploy rather than as root
# git needs config env support introduced in version two point thirty one
# bash rematch holds the version numbers captured by the preceding regex
as_user test -w "$deploy_home" || fail "home is not writable by $deploy_user"
git_version=$(as_user git --version) || fail 'Git is not available to the deployment account'
[[ "$git_version" =~ ^git\ version\ ([0-9]+)\.([0-9]+) ]] || fail "cannot parse Git version: $git_version"
(( BASH_REMATCH[1] > 2 || (BASH_REMATCH[1] == 2 && BASH_REMATCH[2] >= 31) )) || fail 'Git 2.31 or newer is required'
compose_version=$(as_user docker compose version --short) || fail 'install the Docker Compose v2 plugin first'
[[ "$compose_version" =~ ^v?([0-9]+)\. ]] || fail "cannot parse Compose version: $compose_version"
(( BASH_REMATCH[1] >= 2 )) || fail 'Docker Compose v2 or newer is required'
# a running daemon alone is not enough because the deployment account needs access
# do not automatically change group membership or docker socket permissions
systemctl is-active --quiet docker.service || fail 'start the system docker.service first'
as_user docker info >/dev/null || fail "Docker access failed for $deploy_user; check daemon access and group membership (Docker access is root-equivalent)"

# require scheduling to be stopped and the systemd sync to have finished
# do not stop a deployment or change the timer enabled state on the users behalf
# manual kinfra commands must also be allowed to finish before installation
if systemctl is-active --quiet kinfra-sync.timer; then
    fail 'stop scheduling first: sudo systemctl stop kinfra-sync.timer; then rerun the installer'
fi
case "$(systemctl show kinfra-sync.service --property=ActiveState --value 2>/dev/null || true)" in
    ''|inactive|failed) ;;
    *) fail 'kinfra-sync.service is busy; let it finish before rerunning the installer' ;;
esac

# render into a private temporary directory before touching the installed units
# the exit trap removes scratch files on success and on ordinary failures
work_dir=$(mktemp -d)
staged_binary=
cleanup() {
    rm -rf -- "$work_dir"
    [[ -z "$staged_binary" ]] || rm -f -- "$staged_binary"
}
trap cleanup EXIT
# substitute only the validated account and home values and leave sources unchanged
for unit in kinfra-sync.service kinfra-sync.timer; do
    sed -e "s|@USER@|$deploy_user|g" -e "s|@HOME@|$deploy_home|g" \
        "$script_dir/systemd/$unit" > "$work_dir/$unit"
done

# install sets explicit permissions instead of inheriting upload permissions
# executable and unit files are public but credentials stay in the private auth file
install -d -m 0755 /usr/local/bin
# rename on the same filesystem so upgrades do not truncate a running executable
staged_binary=$(mktemp /usr/local/bin/.kinfra.XXXXXX)
install -m 0755 -- "$binary" "$staged_binary"
# catch incomplete uploads and loader errors before replacing a working binary
# the upload must still be trusted because this executes it as the deployment user
as_user "$staged_binary" --help >/dev/null || fail 'uploaded binary could not run --help as the deployment account'
mv -fT -- "$staged_binary" /usr/local/bin/kinfra
staged_binary=
# replace only the managed unit files and preserve any systemd drop in overrides
install -m 0644 "$work_dir/kinfra-sync.service" /etc/systemd/system/kinfra-sync.service
install -m 0644 "$work_dir/kinfra-sync.timer" /etc/systemd/system/kinfra-sync.timer
# reload unit definitions without starting services or enabling the timer
systemctl daemon-reload

# this unquoted delimiter expands the resolved account and home in the instructions
# initialization credentials and timer activation remain explicit manual steps
cat <<EOF
Installed /usr/local/bin/kinfra and kinfra-sync.service/timer for $deploy_user
Home: $deploy_home
Scheduled sync uses the local system Docker daemon, not a custom Docker context
Use that same daemon for manual kinfra commands
No initialization or timer activation was performed

Next steps, logged in as $deploy_user (do not use sudo for kinfra):
  1. Run: kinfra init
     This prepares Caddy configuration without starting Caddy
  2. Before kinfra caddy up, free ports 80 and 443 from existing reverse proxies
     Use kinfra init --caddy-up only if you want Caddy started during initialization
  3. Add and deploy one application manually before scheduling sync
  4. When ready: sudo systemctl enable --now kinfra-sync.timer
     On an already-booted host the first sync may run immediately

For private repositories, optionally create:
  $deploy_home/.kinfra/auth.env
with mode 0600, containing KINFRA_GITHUB_PAT=your_token
Create the parent directory with mode 0700; the installer never creates secrets
Systemd reads this file on each run; no daemon-reload is needed for token edits
Manual commands also need the token exported in their shell environment

Inspect scheduling: systemctl list-timers kinfra-sync.timer
Inspect logs: sudo journalctl -u kinfra-sync.service -n 50 --no-pager
Run one scheduled-style sync: sudo systemctl start kinfra-sync.service

To remove scheduling without deleting any application state:
  sudo systemctl disable --now kinfra-sync.timer
  Let any active kinfra-sync.service finish before removing its files
  sudo rm /etc/systemd/system/kinfra-sync.service /etc/systemd/system/kinfra-sync.timer
  sudo systemctl daemon-reload
Optionally remove /usr/local/bin/kinfra after all kinfra commands have finished
EOF
