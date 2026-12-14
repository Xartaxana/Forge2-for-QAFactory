#!/usr/bin/env bash
# card: C0-2, C0-4
# expected from: C0-2 dirty source edge and stand restart contract. Disposable Git sources only.
set -euo pipefail
umask 077
here=$(cd -- "$(dirname -- "$0")" && pwd -P)
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
cd "$tmp"
export PATH="$tmp:$PATH" GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
root=$tmp/pair
mkdir "$root"
for name in MyBooks test-automation-framework; do
    git init -q "$root/$name"
    echo "$name" > "$root/$name/item"
    echo node_modules > "$root/$name/.gitignore"
    git -C "$root/$name" add .
    git -C "$root/$name" -c user.email=fixture@example.org -c user.name=fixture commit -qm source
done
export revision=$(git -C "$root/MyBooks" rev-parse HEAD)
tests=$(git -C "$root/test-automation-framework" rev-parse HEAD)
sed "s/^app_sha=.*/app_sha=$revision/;s/^tests_sha=.*/tests_sha=$tests/" "$here/stand.sh" > stand.sh
# No network, Docker, real application or package install.
cat > services.sh <<'SERVICE'
set -eu
mkdir -p "$2"
touch "$2/factory.pgpass" "$2/free.pgpass"
SERVICE
cat > node <<'NODE'
#!/usr/bin/env bash
set -eu
[[ $1 == */app.mjs ]] || exit 0
w=$3/runtime/$4
case $2 in
    setup) mkdir "$w/MyBooks"; touch "$w/MyBooks/started"
           [[ ${fail-} != "setup-$4" ]] || exit 42
           echo "$revision" > "$w/source" ;;
    seed) echo "$4" >> "$3/attempts"; [[ ${fail-} != "seed-$4" ]] || exit 43 ;;
esac
NODE
cat > npm <<'NPM'
#!/usr/bin/env bash
set -eu
mkdir node_modules
[[ ${fail-} != npm ]] || exit 44
touch node_modules/ready
NPM
chmod +x node npm
refused() { if bash stand.sh up "$root"; then echo 'expected refusal' >&2; exit 1; fi; }
touch "$root/MyBooks/untracked"
refused
[[ ! -e $root/runtime/services ]]
mv "$root/MyBooks/untracked" ./saved
fail=setup-factory refused
[[ ! -e $root/attempts ]]
fail=seed-free refused
[[ $(cat "$root/attempts") == $'factory\nfree' ]]
[[ $(find "$root/runtime/factory" -name started | wc -l) == 2 ]]
refused
mv "$root/runtime/free/seed.pending" "$root/runtime/free/seed.confirmed"
fail=npm refused
[[ -e $root/runtime/free/npm.pending ]]
if bash stand.sh check "$root"; then echo 'partial dependencies reported ready' >&2; exit 1; fi
bash stand.sh up "$root"
[[ -f $root/runtime/free/test-automation-framework/node_modules/ready && ! -e $root/runtime/free/npm.pending ]]
bash stand.sh check "$root"
mv "$root/runtime/free/npm.confirmed" ./legacy
if bash stand.sh check "$root"; then echo 'unconfirmed dependencies reported ready' >&2; exit 1; fi
bash stand.sh up "$root"
[[ -f $root/runtime/free/npm.confirmed && $(find "$root/runtime/free" -name ready | wc -l) == 2 ]]
fail=npm bash stand.sh up "$root"
touch "$root/runtime/free/test-automation-framework/untracked"
refused
mv "$root/runtime/free/test-automation-framework/untracked" ./saved-runtime
mv "$root/runtime/free/MyBooks" ./previous
refused
[[ $(cat "$root/attempts") == $'factory\nfree' ]]
echo 'OK: dirty inputs, interrupted setup and npm, single seed attempt, warm restart, missing app'
