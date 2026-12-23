#!/bin/sh
# tyd self-hosted one-shot deployment: Control Panel + dedicated relay.
#
# Runs on the machine that will host the services. Needs Docker with Compose v2,
# curl, and tar; installs nothing on the host and never uses sudo.
set -eu

REPO="fdaio/tyd"
DEFAULT_DEPLOY_DIR="${XDG_DATA_HOME:-$HOME/.local/share}/tyd-selfhost"
PROJECT="tyd-selfhost"

CLI_CP_URL=""
CLI_RELAY_URL=""
CLI_CP_PORT=""
CLI_RELAY_PORT=""
CLI_DEPLOY_DIR=""
CLI_SOURCE=""
CLI_REF=""

usage() {
	cat <<'MEOF'
Deploy tyd's Control Panel and relay with Docker Compose.

Usage:
  curl -fsSL https://raw.githubusercontent.com/fdaio/tyd/main/scripts/deploy.sh \
    | sh -s -- --cp-url https://cp.example.com --relay-url https://relay.example.com

Options:
  --cp-url URL       Public Control Panel URL (default http://127.0.0.1:8080)
  --relay-url URL    Public relay URL (default http://127.0.0.1:9090)
  --cp-port N        Host port for the Control Panel (default 8080)
  --relay-port N     Host port for the relay (default 9090)
  --dir PATH         Deployment directory (default ~/.local/share/tyd-selfhost)
  --source PATH      Stage from a local checkout instead of downloading GitHub
  --ref REF          GitHub branch, tag, or commit to fetch (default main)
  -h, --help         Show this help

Env: TYD_DEPLOY_DIR, TYD_DEPLOY_SOURCE, TYD_DEPLOY_REF, TYD_CP_BASE_URL,
     TYD_CP_PORT, TYD_RELAY_URL, TYD_RELAY_PORT, TYD_DEPLOY_HEALTH_TIMEOUT

The Control Panel and relay listen on the host ports without TLS; terminate TLS
at your reverse proxy or edge. Re-running upgrades the stack and keeps the
stored URLs and ports unless overridden by flags or env.

After deployment, pass the printed --platform and --relay values to tyd:
  tyd --platform https://cp.example.com register
  tyd up --platform https://cp.example.com --relay https://relay.example.com
MEOF
}

log() { printf 'tyd deploy: %s\n' "$*" >&2; }
die() { printf 'tyd deploy: %s\n' "$*" >&2; exit 1; }

while [ $# -gt 0 ]; do
	case "$1" in
	--cp-url)
		[ $# -ge 2 ] || die "--cp-url needs a URL"
		CLI_CP_URL="$2"
		shift
		;;
	--cp-url=*)
		CLI_CP_URL="${1#--cp-url=}"
		;;
	--relay-url)
		[ $# -ge 2 ] || die "--relay-url needs a URL"
		CLI_RELAY_URL="$2"
		shift
		;;
	--relay-url=*)
		CLI_RELAY_URL="${1#--relay-url=}"
		;;
	--cp-port)
		[ $# -ge 2 ] || die "--cp-port needs a port"
		CLI_CP_PORT="$2"
		shift
		;;
	--cp-port=*)
		CLI_CP_PORT="${1#--cp-port=}"
		;;
	--relay-port)
		[ $# -ge 2 ] || die "--relay-port needs a port"
		CLI_RELAY_PORT="$2"
		shift
		;;
	--relay-port=*)
		CLI_RELAY_PORT="${1#--relay-port=}"
		;;
	--dir)
		[ $# -ge 2 ] || die "--dir needs a path"
		CLI_DEPLOY_DIR="$2"
		shift
		;;
	--dir=*)
		CLI_DEPLOY_DIR="${1#--dir=}"
		;;
	--source)
		[ $# -ge 2 ] || die "--source needs a path"
		CLI_SOURCE="$2"
		shift
		;;
	--source=*)
		CLI_SOURCE="${1#--source=}"
		;;
	--ref)
		[ $# -ge 2 ] || die "--ref needs a ref"
		CLI_REF="$2"
		shift
		;;
	--ref=*)
		CLI_REF="${1#--ref=}"
		;;
	-h | --help)
		usage
		exit 0
		;;
	*)
		die "unknown option: $1 (try --help)"
		;;
	esac
	shift
done

# Read one KEY=VALUE from an existing .env without executing it.
env_file_value() {
	[ -f "$1" ] || return 0
	awk -v key="$2" '
		index($0, key "=") == 1 {
			v = substr($0, length(key) + 2)
			gsub(/\r$/, "", v)
			print v
			exit
		}
	' "$1"
}

DEPLOY_DIR="${CLI_DEPLOY_DIR:-${TYD_DEPLOY_DIR:-$DEFAULT_DEPLOY_DIR}}"
[ -n "$DEPLOY_DIR" ] || die "deployment directory must not be empty"
case "$DEPLOY_DIR" in
/*) ;;
*) die "deployment directory must be an absolute path: $DEPLOY_DIR" ;;
esac
case "$DEPLOY_DIR" in
/ | /bin | /usr | /etc | /var | /tmp)
	die "refusing to deploy into $DEPLOY_DIR"
	;;
esac
DEPLOY_DIR="${DEPLOY_DIR%/}"
[ -n "$DEPLOY_DIR" ] || die "deployment directory must not be empty"
case "$DEPLOY_DIR" in
*"
"*) die "deployment directory must not contain a newline" ;;
esac

SOURCE_DIR="${CLI_SOURCE:-${TYD_DEPLOY_SOURCE:-}}"
REF="${CLI_REF:-${TYD_DEPLOY_REF:-main}}"
ENV_FILE="$DEPLOY_DIR/.env"

old_env() {
	env_file_value "$ENV_FILE" "$1"
}

CP_URL="${CLI_CP_URL:-${TYD_CP_BASE_URL:-$(old_env TYD_CP_BASE_URL)}}"
RELAY_URL="${CLI_RELAY_URL:-${TYD_RELAY_URL:-${TYD_DEPLOY_RELAY_URL:-$(old_env TYD_DEPLOY_RELAY_URL)}}}"
CP_PORT="${CLI_CP_PORT:-${TYD_CP_PORT:-$(old_env TYD_CP_PORT)}}"
RELAY_PORT="${CLI_RELAY_PORT:-${TYD_RELAY_PORT:-$(old_env TYD_RELAY_PORT)}}"
HEALTH_TIMEOUT="${TYD_DEPLOY_HEALTH_TIMEOUT:-60}"

[ -n "$CP_URL" ] || CP_URL="http://127.0.0.1:${CP_PORT:-8080}"
[ -n "$CP_PORT" ] || CP_PORT="8080"
[ -n "$RELAY_PORT" ] || RELAY_PORT="9090"
[ -n "$RELAY_URL" ] || RELAY_URL="http://127.0.0.1:${RELAY_PORT}"

validate_port() {
	case "$2" in
	"" | 0* | *[!0-9]*) die "$1 must be a number from 1 to 65535: $2" ;;
	esac
	[ "${#2}" -le 5 ] || die "$1 must be a number from 1 to 65535: $2"
	[ "$2" -ge 1 ] && [ "$2" -le 65535 ] || die "$1 must be a number from 1 to 65535: $2"
}

validate_url() {
	case "$2" in
	http://?* | https://?*) ;;
	*) die "$1 must be an http:// or https:// URL: $2" ;;
	esac
	case "$2" in
	*[!A-Za-z0-9._~:/@%\[\]-]*) die "$1 contains unsupported characters: $2" ;;
	esac
}

validate_port "--cp-port" "$CP_PORT"
validate_port "--relay-port" "$RELAY_PORT"
validate_url "--cp-url" "$CP_URL"
CP_URL="${CP_URL%/}"
validate_url "--relay-url" "$RELAY_URL"
RELAY_URL="${RELAY_URL%/}"
case "$HEALTH_TIMEOUT" in
"" | *[!0-9]*) die "TYD_DEPLOY_HEALTH_TIMEOUT must be a positive number: $HEALTH_TIMEOUT" ;;
esac
[ "$HEALTH_TIMEOUT" -ge 1 ] || die "TYD_DEPLOY_HEALTH_TIMEOUT must be a positive number: $HEALTH_TIMEOUT"

[ -n "$REF" ] || die "--ref must not be empty"
case "$REF" in
-* | *..* | *[!A-Za-z0-9._/-]*) die "--ref contains unsupported characters: $REF" ;;
esac
command -v docker >/dev/null 2>&1 || die "docker is not installed or not on PATH"
command -v tar >/dev/null 2>&1 || die "tar is not installed or not on PATH"
if [ -z "$SOURCE_DIR" ]; then
	command -v curl >/dev/null 2>&1 || die "curl is not installed or not on PATH"
fi
docker compose version >/dev/null 2>&1 || die "Docker Compose v2 is required (docker compose)"

STAGE="$(mktemp -d "${TMPDIR:-/tmp}/tyd-deploy.XXXXXX")"
cleanup() {
	rm -rf "$STAGE"
	rm -rf "$DEPLOY_DIR/src.new"
}
trap cleanup EXIT INT HUP TERM

if [ -n "$SOURCE_DIR" ]; then
	[ -d "$SOURCE_DIR" ] || die "source directory not found: $SOURCE_DIR"
	SOURCE_DIR="${SOURCE_DIR%/}"
	log "staging source from $SOURCE_DIR"
	mkdir -p "$STAGE/src"
	(cd "$SOURCE_DIR" && tar --exclude=.git --exclude=.env --exclude=releases --exclude=dist --exclude=bin -cf - .) |
		(cd "$STAGE/src" && tar -xf -)
else
	command -v curl >/dev/null 2>&1 || die "curl is not installed or not on PATH"
	ARCHIVE="$STAGE/src.tar.gz"
	URL="https://github.com/$REPO/archive/$REF.tar.gz"
	log "downloading $URL"
	curl -fsSL --connect-timeout 15 --max-time 180 -o "$ARCHIVE" "$URL" ||
		die "could not download source: $URL"
	mkdir -p "$STAGE/unpack"
	tar -xzf "$ARCHIVE" -C "$STAGE/unpack" || die "could not extract source archive"
	SRC_ROOT=""
	for d in "$STAGE/unpack"/*; do
		[ -d "$d" ] || continue
		[ -z "$SRC_ROOT" ] || die "unexpected archive layout"
		SRC_ROOT="$d"
	done
	[ -n "$SRC_ROOT" ] || die "unexpected archive layout"
	mv "$SRC_ROOT" "$STAGE/src"
fi

for f in docker-compose.yml Dockerfile.controlpanel Dockerfile.relay go.mod go.sum \
	cmd/controlpanel/main.go cmd/relay/main.go scripts/install.sh; do
	[ -f "$STAGE/src/$f" ] || die "staged source is missing $f"
done

umask 077
mkdir -p "$DEPLOY_DIR/releases"
chmod 700 "$DEPLOY_DIR" "$DEPLOY_DIR/releases" 2>/dev/null || true

ENV_TMP="$STAGE/.env"
{
	printf '%s\n' "# Generated by scripts/deploy.sh."
	printf 'TYD_CP_BASE_URL=%s\n' "$CP_URL"
	printf 'TYD_CP_PORT=%s\n' "$CP_PORT"
	printf 'TYD_RELAY_PORT=%s\n' "$RELAY_PORT"
	printf 'TYD_DEPLOY_RELAY_URL=%s\n' "$RELAY_URL"
	printf 'TYD_CP_RELEASE_HOST_DIR=%s\n' "$DEPLOY_DIR/releases"
} >"$ENV_TMP"
chmod 600 "$ENV_TMP"
mv "$ENV_TMP" "$ENV_FILE"

rm -rf "$DEPLOY_DIR/src.new" "$DEPLOY_DIR/src.old"
mv "$STAGE/src" "$DEPLOY_DIR/src.new"
if [ -d "$DEPLOY_DIR/src" ]; then
	mv "$DEPLOY_DIR/src" "$DEPLOY_DIR/src.old"
fi
mv "$DEPLOY_DIR/src.new" "$DEPLOY_DIR/src"
rm -rf "$DEPLOY_DIR/src.old"

log "building and starting Control Panel and relay in $DEPLOY_DIR"
if ! (cd "$DEPLOY_DIR/src" && docker compose -p "$PROJECT" --env-file "$ENV_FILE" \
	-f "$DEPLOY_DIR/src/docker-compose.yml" --profile standalone-relay up -d --build); then
	die "docker compose up failed (is the Docker daemon running?)"
fi

health_ok() {
	url="$1"
	[ "$(curl -fsS --connect-timeout 2 --max-time 5 "$url" 2>/dev/null || true)" = "ok" ]
}

wait_health() {
	name="$1"
	url="$2"
	i=1
	while [ "$i" -le "$HEALTH_TIMEOUT" ]; do
		if health_ok "$url"; then
			return 0
		fi
		i=$((i + 1))
		[ "$i" -gt "$HEALTH_TIMEOUT" ] || sleep 1
	done
	log "$name did not become healthy at $url within ${HEALTH_TIMEOUT}s"
	(cd "$DEPLOY_DIR/src" && docker compose -p "$PROJECT" --env-file "$ENV_FILE" \
		-f "$DEPLOY_DIR/src/docker-compose.yml" --profile standalone-relay ps) >&2 || true
	(cd "$DEPLOY_DIR/src" && docker compose -p "$PROJECT" --env-file "$ENV_FILE" \
		-f "$DEPLOY_DIR/src/docker-compose.yml" --profile standalone-relay logs --tail 40) >&2 || true
	return 1
}

wait_health "Control Panel" "http://127.0.0.1:$CP_PORT/healthz" ||
	die "Control Panel did not become healthy on port $CP_PORT"
wait_health "relay" "http://127.0.0.1:$RELAY_PORT/healthz" ||
	die "relay did not become healthy on port $RELAY_PORT"

printf '\nControl Panel ready: %s\n' "$CP_URL"
printf 'Relay ready:         %s\n' "$RELAY_URL"
printf 'Deployment directory: %s\n' "$DEPLOY_DIR"
printf '\nPoint tyd at these services:\n'
printf '  tyd --platform %s register\n' "$CP_URL"
printf '  tyd up --platform %s --relay %s\n' "$CP_URL" "$RELAY_URL"
printf '  tyd --platform %s --relay %s accept TOKEN --as laptop\n' "$CP_URL" "$RELAY_URL"
printf '\nStop: (cd %s && docker compose -p %s --env-file %s -f src/docker-compose.yml --profile standalone-relay down)\n' \
	"$DEPLOY_DIR" "$PROJECT" "$ENV_FILE"
