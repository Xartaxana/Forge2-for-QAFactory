#!/usr/bin/env bash
# card: C0-2, C0-4
# Linux operator entry. A normal restart must never reset test state.
set -euo pipefail
umask 077
here=$(cd -- "$(dirname -- "$0")" && pwd -P)
action=${1-}
root=${2-}
case "$action" in
    up|check|stop) ;;
    *) echo 'Usage: stand.sh up|check|stop /absolute/path/to/stand' >&2; exit 2 ;;
esac
[[ $# == 2 && $root == /* && $root != / ]] || exit 2
private_dir() {
    [[ $action != up ]] || mkdir -p -- "$1"
    [[ -d $1 && -O $1 && $(realpath -- "$1") == "$1" && $(stat -c %a "$1") == 700 ]] ||
        { echo "Expected a private physical stand directory: $1" >&2; exit 1; }
}
private_dir "$root"
private_dir "$root/runtime"
exec 9>"$root/runtime/stand.lock"
flock -n 9 || { echo 'Another stand operation is running.' >&2; exit 1; }

app_sha=a25b0801669b97d76f96f5a981fdc9ad4525d63d
tests_sha=d33d6194e0ad497e12a7a264f1d2e4933d78c712
tests=test-automation-framework
arms=(factory free)
source_copy() {
    local path=$1 remote=$2 commit=$3
    if [[ ! -e $path && $action == up ]]; then
        git init -q "$path"
        git -C "$path" fetch -q --depth=1 "$remote" "$commit"
        git -C "$path" checkout -q --detach "$commit"
    fi
    [[ $(realpath -- "$path") == "$path" && $(git -C "$path" rev-parse HEAD) == "$commit" ]] ||
        { echo "Wrong source for $path" >&2; exit 1; }
    git -C "$path" diff --quiet HEAD -- || { echo "Modified source: $path" >&2; exit 1; }
}

services() { bash "$here/services.sh" "$1" "$root/runtime/services"; }
application() { node "$here/app.mjs" "$1" "$root" "$2" 9>&-; }
if [[ $action == stop ]]; then
    for arm in "${arms[@]}"; do application stop "$arm"; done
    services stop
    exit 0
fi
source_copy "$root/MyBooks" https://github.com/e-semenyuk/MyBooks.git "$app_sha"
source_copy "$root/$tests" https://github.com/e-semenyuk/MyBooks-TAF.git "$tests_sha"
# Only an empty pair can be initialized. A missing copy is never a reset request.
if [[ $action == up ]]; then
    for arm in "${arms[@]}"; do
        if [[ ! -e $root/runtime/$arm/MyBooks && -e $root/runtime/services/$arm.pgpass ]]; then
            echo "Missing $arm application with prior database state. Recover the private runtime before starting." >&2
            exit 1
        fi
    done
    services up
fi
for arm in "${arms[@]}"; do
    work=$root/runtime/$arm
    private_dir "$work"
    if [[ $action == up && ! -e $work/MyBooks ]]; then
        application setup "$arm"
        application seed "$arm"
    fi
    [[ $(cat "$work/source") == "$app_sha" ]] || { echo "Incomplete or stale $arm build" >&2; exit 1; }
    source_copy "$work/$tests" "$root/$tests" "$tests_sha"
    if [[ $action == up && ! -d $work/$tests/node_modules ]]; then
        (cd "$work/$tests" && npm ci --no-fund --no-audit --ignore-scripts)
    fi
done
# Prepare both copies before starting either server, so both use one build.
for arm in "${arms[@]}"; do
    if [[ $action == up ]]; then application start "$arm"; else application status "$arm"; fi
done
node "$here/check.mjs" "$action" "$root"
