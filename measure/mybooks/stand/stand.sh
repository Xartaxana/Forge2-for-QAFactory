#!/usr/bin/env bash
# card: L-467LOQ
# The MyBooks stand on Linux, a bash twin of stand.ps1: one PostgreSQL 16 server and, per arm of the comparison
# run, its own database, mail catcher, application copy and test repository copy. Nothing is shared between the
# arms but the PostgreSQL server process.
#
#   bash stand.sh services            # clones when absent, PostgreSQL on 5433, a Mailpit per arm
#   bash stand.sh clone               # only the two pristine clones (commit printed)
#   bash stand.sh setup  factory      # copies, env files, npm ci, migrations, prod build, seed
#   bash stand.sh start  factory      # the app, detached; waits for /api/health
#   bash stand.sh seed   factory      # wipe the arm's data back to the fixed set
#   bash stand.sh status              # every port and health in one table
#   bash stand.sh stop   factory      # stop the arm's app (never the database)
#
# Rules it keeps (as stand.ps1): the shell's working folder is never changed (every cd is inside a subshell or a
# -C/--prefix flag); nothing is deleted - an existing arm folder or env file is reused as it is; no secret is
# printed; the pristine clones are only read (npm ci runs in the arm copies, never in them).
# STAND_ROOT overrides the root (default /home/user/mybooks-stand).
set -euo pipefail

ACTION="${1:-}"; ARM="${2:-}"
ROOT="${STAND_ROOT:-/home/user/mybooks-stand}"
APP_URL=https://github.com/e-semenyuk/MyBooks
TESTS_URL=https://github.com/e-semenyuk/test-automation-framework
PG_PORT=5433
PG_BIN=/usr/lib/postgresql/16/bin
PG_DATA="$ROOT/pgdata"
PG_RUN="$ROOT/pgrun"
LOGS="$ROOT/logs"
LIVE_APP="$ROOT/MyBooks"
LIVE_TESTS="$ROOT/test-automation-framework"
# The role and its password are the public values of the project's own docker-compose.yml, not a secret.
PG_USER=bookstore; PG_PASS=bookstore
# PostgreSQL refuses to run as root; in this container the server runs as this unprivileged user.
PG_OS_USER=pgstand
# Pinned Mailpit release: the sha256 is of the release tarball, checked before use.
MP_VER=v1.21.8
MP_SHA=0a75353c9e784d41189be7148d8b0e021f68e1bd7f29b521131b7cf50b396d97

arm_set() { # sets A_PORT A_DB A_SMTP A_UI for the arm name
  case "$1" in
    factory) A_PORT=3000; A_DB=bookstore;      A_SMTP=1025; A_UI=8025 ;;
    free)    A_PORT=3001; A_DB=bookstore_free; A_SMTP=1026; A_UI=8026 ;;
    *) echo "arm must be factory|free" >&2; exit 2 ;;
  esac
}
ARMS="factory free"

test_port() { (exec 3<>"/dev/tcp/127.0.0.1/$1") 2>/dev/null; }
wait_port() { local i; for ((i = 0; i < ${2:-60}; i++)); do test_port "$1" && return 0; sleep 1; done; return 1; }
secret() { LC_ALL=C tr -dc 'abcdefghijkmnpqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789' </dev/urandom | head -c "${1:-32}" || true; }

# Exports the KEY=VALUE lines of a file; no `source`, so a value with a space or < is not interpreted.
use_env() {
  local k v
  while IFS='=' read -r k v || [ -n "$k" ]; do
    if [[ "$k" =~ ^[A-Za-z_][A-Za-z0-9_]*$ ]]; then export "$k=$v"; fi
  done <"$1"
}
env_get() { sed -n "s/^$2=//p" "$1" | head -n 1; }

PRIV=(); [ "$(id -u)" = 0 ] && PRIV=(setpriv --reuid="$PG_OS_USER" --regid="$PG_OS_USER" --clear-groups)
pg_run() { "${PRIV[@]}" "$@"; }

get_mailpit() { # prints the path of a mailpit binary
  if command -v mailpit >/dev/null 2>&1; then command -v mailpit; return; fi
  local d="$ROOT/tools/mailpit-$MP_VER" t
  if [ ! -x "$d/mailpit" ]; then
    mkdir -p "$d"
    t="$d/mailpit-linux-amd64.tar.gz"
    curl -fsSL -o "$t" "https://github.com/axllent/mailpit/releases/download/$MP_VER/mailpit-linux-amd64.tar.gz" ||
      { echo "mailpit download refused: github.com (release $MP_VER)" >&2; exit 1; }
    [ "$(sha256sum "$t" | cut -d' ' -f1)" = "$MP_SHA" ] || { echo "mailpit tarball sha256 differs from the pinned one" >&2; exit 1; }
    tar -xzf "$t" -C "$d" mailpit
  fi
  echo "$d/mailpit"
}

do_clone() {
  mkdir -p "$ROOT"
  [ -d "$LIVE_APP/.git" ] || git clone -q "$APP_URL" "$LIVE_APP"
  [ -d "$LIVE_TESTS/.git" ] || git clone -q "$TESTS_URL" "$LIVE_TESTS"
  echo "pristine MyBooks commit:                   $(git -C "$LIVE_APP" rev-parse HEAD)"
  echo "pristine test-automation-framework commit: $(git -C "$LIVE_TESTS" rev-parse HEAD)"
}

start_services() {
  mkdir -p "$LOGS" "$ROOT/tools"
  do_clone
  if [ "$(id -u)" = 0 ] && ! id "$PG_OS_USER" >/dev/null 2>&1; then
    useradd -r -M -s /usr/sbin/nologin "$PG_OS_USER"
    echo "created the OS user $PG_OS_USER to run PostgreSQL (it refuses root)"
  fi
  local own=""; [ "$(id -u)" = 0 ] && own="-o $PG_OS_USER"
  # shellcheck disable=SC2086
  install -d $own "$PG_RUN"
  install -d -m 700 $own "$PG_DATA"   # initdb keeps the mode of an existing folder and postgres refuses 755
  if [ ! -f "$PG_DATA/PG_VERSION" ]; then
    local pw="$ROOT/tools/pg-pwfile.txt"
    printf '%s' "$PG_PASS" >"$pw"; chmod 644 "$pw"
    pg_run "$PG_BIN/initdb" -D "$PG_DATA" -U "$PG_USER" --pwfile="$pw" -A scram-sha-256 -E UTF8 --locale=C | tail -n 2
  fi
  if ! test_port "$PG_PORT"; then
    : >>"$LOGS/postgres.log"; [ -z "$own" ] || chown "$PG_OS_USER" "$LOGS/postgres.log"
    setsid "${PRIV[@]}" "$PG_BIN/pg_ctl" start -D "$PG_DATA" -l "$LOGS/postgres.log" \
      -o "-p $PG_PORT -c listen_addresses=localhost -c unix_socket_directories=$PG_RUN" >/dev/null 2>&1 </dev/null
    wait_port "$PG_PORT" 60 || { echo "PostgreSQL did not open port $PG_PORT; see $LOGS/postgres.log" >&2; exit 1; }
  fi
  export PGPASSWORD="$PG_PASS"
  local name has
  for name in $ARMS; do
    arm_set "$name"
    has="$("$PG_BIN/psql" -h localhost -p "$PG_PORT" -U "$PG_USER" -d postgres -tAc "select 1 from pg_database where datname='$A_DB'")"
    [ "$has" = 1 ] || "$PG_BIN/createdb" -h localhost -p "$PG_PORT" -U "$PG_USER" "$A_DB"
  done
  local mailpit; mailpit="$(get_mailpit)"
  echo "mailpit: $("$mailpit" version | head -n 1) sha256 of the release tarball: $MP_SHA"
  for name in $ARMS; do
    arm_set "$name"
    if ! test_port "$A_SMTP"; then
      setsid nohup "$mailpit" --smtp "127.0.0.1:$A_SMTP" --listen "127.0.0.1:$A_UI" >"$LOGS/mailpit-$name.log" 2>"$LOGS/mailpit-$name.err" </dev/null &
      wait_port "$A_SMTP" 30 || { echo "Mailpit of arm $name did not open port $A_SMTP" >&2; exit 1; }
    fi
  done
  show_status
}

copy_tree() { # from to [excluded dir names...]; an existing target is reused as it is
  local from="$1" to="$2" x; shift 2
  if [ -e "$to" ]; then echo "reused as it is: $to"; return; fi
  local ex=(); for x in "$@"; do ex+=("--exclude=$x"); done
  mkdir -p "$to"
  tar -C "$from" "${ex[@]}" -cf - . | tar -C "$to" -xf -
  echo "copied: $to"
}

write_arm_env() {
  local name="$1"; arm_set "$name"
  local app="$ROOT/arm-$name/MyBooks" tests="$ROOT/arm-$name/test-automation-framework"
  local env_local="$app/.env.local" base="http://localhost:$A_PORT"
  if [ -e "$env_local" ]; then echo "reused as it is: $env_local"
  else
    # The admin's password is the one the test repository's own fixture expects; it is read, never printed.
    local admin_pass
    admin_pass="$(sed -n "s/.*password:[[:space:]]*['\"]\([^'\"]\{1,\}\)['\"].*/\1/p" "$LIVE_TESTS/core/fixtures/admin.fixture.ts" | head -n 1)"
    [ -n "$admin_pass" ] || { echo "admin password not found in core/fixtures/admin.fixture.ts" >&2; exit 1; }
    (umask 077; cat >"$env_local" <<EOF
POSTGRES_PRISMA_URL=postgresql://$PG_USER:$PG_PASS@localhost:$PG_PORT/$A_DB?schema=public
NEXTAUTH_URL=$base
NEXTAUTH_SECRET=$(secret 44)
SMTP_HOST=localhost
SMTP_PORT=$A_SMTP
SMTP_USER=
SMTP_PASS=
SMTP_FROM=Bookstore <no-reply@bookstore.local>
ADMIN_EMAIL=admin@bookstore.com
ADMIN_PASSWORD=$admin_pass
USER_EMAIL=user@bookstore.com
USER_PASSWORD=$(secret 16)
ENABLE_TEST_ENDPOINTS=true
TEST_SECRET=$(secret 32)
REQUIRE_EMAIL_VERIFICATION=
RATE_LIMIT_DISABLED=true
TAX_RATE=0.08
LOW_STOCK_THRESHOLD=5
EOF
    )
    cp "$env_local" "$app/.env"          # prisma and the seed read .env
    echo "written: $env_local and .env (values not shown)"
  fi
  local test_env="$tests/.env"
  if [ -e "$test_env" ]; then echo "reused as it is: $test_env"
  else
    # NODE_ENV=prod: the only profile of the test repository that talks to the app and not to the HAR mock server.
    (umask 077; cat >"$test_env" <<EOF
NODE_ENV=prod
BASE_URL=$base
API_URL=$base/api
EMAIL_USER=$(env_get "$env_local" ADMIN_EMAIL)
EMAIL_PASS=$(env_get "$env_local" ADMIN_PASSWORD)
USER_EMAIL=$(env_get "$env_local" USER_EMAIL)
USER_PASSWORD=$(env_get "$env_local" USER_PASSWORD)
TEST_SECRET=$(env_get "$env_local" TEST_SECRET)
MAILPIT_URL=http://localhost:$A_UI
EOF
    )
    mkdir -p "$tests/storage-state"
    echo "written: $test_env (values not shown)"
  fi
}

# The pristine clones carry no node_modules (the Windows copies did); install in the arm copy, once.
npm_install() {
  [ -d "$1/node_modules" ] && { echo "reused as it is: $1/node_modules"; return; }
  PLAYWRIGHT_SKIP_BROWSER_DOWNLOAD=1 npm --prefix "$1" ci --no-audit --no-fund 2>&1 | tail -n 3
}

do_seed() {
  local name="$1" app="$ROOT/arm-$1/MyBooks"
  ( use_env "$app/.env.local"; export NODE_ENV=development
    npm --prefix "$app" run db:seed 2>&1 | tail -n 6 )
  echo "seeded: arm $name at $(date +%Y-%m-%dT%H:%M:%S)"
}

init_arm() {
  local name="$1"
  test_port "$PG_PORT" || { echo "PostgreSQL is not running: services first" >&2; exit 1; }
  [ -d "$LIVE_APP/.git" ] && [ -d "$LIVE_TESTS/.git" ] || do_clone
  local root="$ROOT/arm-$name" app="$ROOT/arm-$name/MyBooks"
  mkdir -p "$root"
  copy_tree "$LIVE_APP" "$app" .next
  copy_tree "$LIVE_TESTS" "$root/test-automation-framework" test-results playwright-report
  write_arm_env "$name"
  npm_install "$app"
  npm_install "$root/test-automation-framework"
  ( use_env "$app/.env.local"
    node "$app/node_modules/prisma/build/index.js" migrate deploy --schema "$app/prisma/schema.prisma" 2>&1 | tail -n 3
    export NODE_ENV=production
    npm --prefix "$app" run build 2>&1 | tail -n 4 )
  do_seed "$name"
  echo "app commit:   $(git -C "$app" rev-parse HEAD)"
  echo "tests commit: $(git -C "$root/test-automation-framework" rev-parse HEAD)"
}

start_arm() {
  local name="$1"; arm_set "$name"
  local app="$ROOT/arm-$name/MyBooks"
  mkdir -p "$LOGS"
  if ! test_port "$A_PORT"; then
    ( use_env "$app/.env.local"; export NODE_ENV=production
      cd "$app" # subshell: the caller's folder is untouched
      setsid nohup node node_modules/next/dist/bin/next start -p "$A_PORT" >"$LOGS/app-$name.log" 2>"$LOGS/app-$name.err" </dev/null & )
    wait_port "$A_PORT" 90 || { echo "the app of arm $name did not open port $A_PORT; see $LOGS/app-$name.err" >&2; exit 1; }
  fi
  curl -s -m 30 "http://localhost:$A_PORT/api/health"; echo
}

stop_arm() {
  local name="$1"; arm_set "$name"
  local pid; pid="$(lsof -tiTCP:"$A_PORT" -sTCP:LISTEN 2>/dev/null | head -n 1 || true)"
  if [ -z "$pid" ]; then echo "arm $name: the app is not running"; return; fi
  kill -9 "$pid"
  echo "arm $name: stopped pid $pid"
}

show_status() {
  local name health l
  echo "PostgreSQL :$PG_PORT  listening=$(test_port "$PG_PORT" && echo True || echo False)"
  for name in $ARMS; do   # factory, free: already sorted
    arm_set "$name"; health=down
    if test_port "$A_PORT"; then health="$(curl -s -m 10 "http://localhost:$A_PORT/api/health" || echo "error: curl failed")"; fi
    l=False; test_port "$A_SMTP" && l=True
    echo "arm $name  app :$A_PORT $health | db $A_DB | mailpit smtp :$A_SMTP ui :$A_UI listening=$l"
  done
}

case "$ACTION" in
  setup|start|seed|stop) [ -n "$ARM" ] || { echo "action $ACTION needs an arm: factory|free" >&2; exit 2; }; arm_set "$ARM" ;;
esac
case "$ACTION" in
  services) start_services ;;
  clone)    do_clone ;;
  setup)    init_arm "$ARM" ;;
  start)    start_arm "$ARM" ;;
  seed)     do_seed "$ARM" ;;
  stop)     stop_arm "$ARM" ;;
  status)   show_status ;;
  *) echo "usage: stand.sh services|clone|setup|start|seed|stop|status [factory|free]" >&2; exit 2 ;;
esac
