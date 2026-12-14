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
    local path=$1 remote=$2 commit=$3 checkout status
    if [[ ! -e $path && $action == up ]]; then
        checkout=$(mktemp -d "$path.fetch.XXXXXXXX")
        git init -q "$checkout"
        git -C "$checkout" fetch -q --depth=1 "$remote" "$commit"
        git -C "$checkout" checkout -q --detach "$commit"
        mv -T -- "$checkout" "$path"
    fi
    [[ $(realpath -- "$path") == "$path" && $(git -C "$path" rev-parse HEAD) == "$commit" ]] ||
        { echo "Wrong source for $path" >&2; exit 1; }
    status=$(git --no-optional-locks -C "$path" status --porcelain --untracked-files=all --ignore-submodules=none)
    [[ -z $status ]] || { echo "Modified source: $path" >&2; exit 1; }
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
# Keep partial files private. A failed install must not overwrite an earlier copy.
save_partial() {
    local path=$1 archive
    [[ -e $path || -L $path ]] || return 0
    archive=$(mktemp -d "$work/partial.XXXXXXXX")
    mv -- "$path" "$archive/"
}
dependencies_ready() {
    [[ -f $work/npm.confirmed && ! -e $work/npm.pending && -d $work/$tests/node_modules ]]
}
for arm in "${arms[@]}"; do
    work=$root/runtime/$arm
    private_dir "$work"
    source_copy "$work/$tests" "$root/$tests" "$tests_sha"
    if [[ -e $work/seed.pending ]]; then
        echo "Unconfirmed $arm seed. Verify the private database before acknowledging seed.pending." >&2
        exit 1
    fi
    if [[ $action == check ]] && ! dependencies_ready; then
        echo "Incomplete $arm test dependencies. Retry up." >&2
        exit 1
    fi
    if [[ $action == up && ! -e $work/MyBooks && ! -e $work/setup.pending ]]; then
        [[ ! -e $root/runtime/services/$arm.pgpass && ! -e $work/source &&
           ! -e $work/seed.confirmed && ! -e $work/app.pid ]] ||
            { echo "Missing $arm application. Recover the private runtime before starting." >&2; exit 1; }
        (set -o noclobber; echo "$app_sha" > "$work/setup.pending")
    fi
    if [[ -e $work/setup.pending ]]; then
        [[ $action == up && $(cat "$work/setup.pending") == "$app_sha" &&
           ! -e $work/app.pid && ! -e $work/seed.confirmed ]] ||
            { echo "Incomplete $arm setup. Check the original runtime before retrying up." >&2; exit 1; }
    else
        [[ -d $work/MyBooks && $(cat "$work/source") == "$app_sha" ]] ||
            { echo "Incomplete or stale $arm build" >&2; exit 1; }
    fi
done
if [[ $action == up ]]; then
    services up
    for arm in "${arms[@]}"; do
        work=$root/runtime/$arm
        if [[ -e $work/setup.pending ]]; then
            for item in MyBooks build-cache source; do save_partial "$work/$item"; done
            application setup "$arm"
            # Move the marker before the first destructive call. Never retry a seed.
            mv -T -- "$work/setup.pending" "$work/seed.pending"
            application seed "$arm"
            mv -T -- "$work/seed.pending" "$work/seed.confirmed"
        fi
        if ! dependencies_ready; then
            touch "$work/npm.pending"
            save_partial "$work/$tests/node_modules"
            (cd "$work/$tests" && npm ci --no-fund --no-audit --ignore-scripts)
            mv -T -- "$work/npm.pending" "$work/npm.confirmed"
        fi
    done
fi
# Prepare both copies before starting either server, so both use one build.
for arm in "${arms[@]}"; do
    if [[ $action == up ]]; then application start "$arm"; else application status "$arm"; fi
done
node "$here/check.mjs" "$action" "$root"
