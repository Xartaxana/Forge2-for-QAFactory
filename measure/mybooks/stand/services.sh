#!/usr/bin/env bash
# card: C0-2
# Run from a clean operator terminal. Keep the private runtime outside the source trees.
set -euo pipefail
umask 077
case "${1-}" in
    up|status|stop) action=$1 ;;
    *) echo 'Usage: services.sh up|status|stop /absolute/path/to/runtime/services' >&2; exit 2 ;;
esac
[[ $# == 2 && $2 == /* && ! -L $2 ]] || { echo 'Expected an absolute runtime directory.' >&2; exit 2; }
here=$(cd -- "$(dirname -- "$0")" && pwd -P)
runtime=$2
if [[ $action == up ]]; then mkdir -p -- "$runtime"; fi
[[ -d $runtime && -O $runtime && $(stat -c %a "$runtime") == 700 ]] ||
    { echo 'Use a private runtime directory owned by the operator (mode 700).' >&2; exit 1; }
arm_services() {
    local arm=$1 DB_PORT=$2 DB_NAME=$3 SMTP_PORT=$4 MAIL_PORT=$5
    local key="$runtime/$arm.pgpass" config="$runtime/$arm.env" DB_PASSWORD url tmp
    local engine=(docker --host=unix:///var/run/docker.sock)
    if [[ $action == up && ! -e $key ]]; then
        if "${engine[@]}" volume inspect "mybooks-${arm}_pgdata" >/dev/null 2>&1; then
            echo "$arm already has data. Supply the original runtime directory." >&2
            exit 1
        fi
        (set -o noclobber; openssl rand -hex 24 > "$key")
    fi
    [[ -f $key && ! -L $key ]] || { echo "$arm database key missing" >&2; exit 1; }
    read -r DB_PASSWORD < "$key"
    [[ $DB_PASSWORD =~ ^[0-9a-f]{48}$ ]] || { echo 'Invalid database key.' >&2; exit 1; }
    export DB_PASSWORD DB_PORT DB_NAME SMTP_PORT MAIL_PORT
    local compose=("${engine[@]}" compose --env-file /dev/null
        -f "$here/compose.yaml" -p "mybooks-$arm")
    case $action in
        up)
            "${compose[@]}" up -d --no-recreate --wait --wait-timeout 60
            # A ready server may still have the password of an older volume.
            PGPASSWORD="$DB_PASSWORD" "${compose[@]}" exec -T -e PGPASSWORD db \
                psql -X -w -h 127.0.0.1 -U bookstore -d "$DB_NAME" -c 'SELECT 1' >/dev/null
            url="postgresql://bookstore:$DB_PASSWORD@127.0.0.1:$DB_PORT/$DB_NAME"
            tmp=$(mktemp "$config.XXXXXXXX")
            printf '%s\n' "POSTGRES_PRISMA_URL=$url?schema=public" "POSTGRES_URL_NON_POOLING=$url" \
                "SMTP_HOST=127.0.0.1" "SMTP_PORT=$SMTP_PORT" "MAILPIT_URL=http://127.0.0.1:$MAIL_PORT" > "$tmp"
            mv -T -- "$tmp" "$config"
            echo "$arm ready, local environment in $config"
            ;;
        status) "${compose[@]}" ps ;;
        stop) "${compose[@]}" stop ;;
    esac
}
unset DOCKER_HOST DOCKER_CONTEXT DOCKER_TLS DOCKER_TLS_VERIFY DOCKER_CERT_PATH
arm_services factory 5433 bookstore 1025 8025
arm_services free 5434 bookstore_free 1026 8026
