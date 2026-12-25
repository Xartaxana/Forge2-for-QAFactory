#!/usr/bin/env bash
# card: L-462WAS
# usage: bash forge/tools/cloud_start.sh [--anyway]
# Readies a cloud clone: full history (pre-push refuses a shallow one) and Python 3.12 with forge/ci-requirements.txt for the
# local gates; three cloud Leads of 24.12.2026 found both by trial (retros 0d704ee3, bbaf1360, 8de61ba2). It edits no profile,
# git config or repository file, pushes and merges nothing. --anyway runs it off a cloud host.
# env: FORGE_CLOUD_VENV ($HOME/.forge-venv312), FORGE_CLOUD_PYTHON (python3.12), FORGE_CLOUD_REQUIREMENTS (forge/ci-requirements.txt)

case "$#:${1-}" in
  0:|1:--anyway) ;;
  *) echo "usage: bash forge/tools/cloud_start.sh [--anyway]"; exit 2 ;;
esac
remote=$(printf %s "${CLAUDE_CODE_REMOTE-}" | tr -d '[:space:]' | tr '[:upper:]' '[:lower:]')
if [ "$remote" != true ] && [ "${1-}" != --anyway ]; then
  echo "not a cloud host (CLAUDE_CODE_REMOTE is not true): nothing done; --anyway runs it"
  exit 0
fi

root=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)
venv=${FORGE_CLOUD_VENV:-$HOME/.forge-venv312}
case $venv in /*) ;; *) venv=$PWD/$venv ;; esac
py=${FORGE_CLOUD_PYTHON:-python3.12}
req=${FORGE_CLOUD_REQUIREMENTS:-$root/forge/ci-requirements.txt}
status=0
usable=""

first_error() { printf '%s\n' "$1" | grep -m1 -E '^(fatal|error):' || printf '%s\n' "$1" | head -n 1; }
last_line() { printf '%s\n' "$1" | tail -n 1; }
# runs a step under the 600 s cap into the caller's `out`; a step timeout stopped prints nothing, so its reason is written here
bounded() {
  local code=0
  out=$(timeout 600 "$@" 2>&1) || code=$?
  [ "$code" != 124 ] || out="no answer within 600 s"
  return "$code"
}

clone_step() {
  local shallow before out
  if ! shallow=$(git -C "$root" rev-parse --is-shallow-repository 2>&1); then
    echo "clone: unknown -- $(first_error "$shallow")"; status=1
  elif [ "$shallow" != true ]; then
    echo "clone: complete, nothing fetched"
  else
    before=$(git -C "$root" rev-list --count HEAD)
    if bounded git -C "$root" fetch --unshallow origin; then
      echo "clone: was shallow, fetched the history: $before commits before, $(git -C "$root" rev-list --count HEAD) after"
    else
      echo "clone: fetch failed: $(first_error "$out")"; status=1
    fi
  fi
}

main_step() {
  local counts behind ahead note=""
  if [ "$(git -C "$root" rev-parse --is-shallow-repository 2>/dev/null)" != false ]; then
    echo "main: behind/ahead of origin/main unknown -- the clone is shallow or not readable"; status=1
  elif ! counts=$(git -C "$root" rev-list --left-right --count origin/main...HEAD 2>/dev/null); then
    echo "main: behind/ahead unknown -- origin/main does not resolve; git fetch origin +refs/heads/main:refs/remotes/origin/main, then run again"; status=1
  else
    read -r behind ahead <<<"$counts"
    [ "$behind" = 0 ] || note="; git merge origin/main before a push"
    echo "main: this branch is $behind behind, $ahead ahead of origin/main (as of the last fetch)$note"
  fi
}

# true when the venv's python is 3.12 (any version under FORGE_CLOUD_PYTHON) and holds every requirement at its pin, importable
ready() {
  [ -x "$venv/bin/python" ] && "$venv/bin/python" -B - "$req" "${FORGE_CLOUD_PYTHON:+any}" >/dev/null 2>&1 <<'PY'
import importlib, re, sys
from importlib import metadata

norm = lambda name: re.sub(r"[-_.]+", "-", name).lower()
if not sys.argv[2] and sys.version_info[:2] != (3, 12):
    sys.exit(1)  # never assert: PYTHONOPTIMIZE drops it
modules = metadata.packages_distributions()
for line in open(sys.argv[1], encoding="utf-8"):
    found = re.match(r"\s*([A-Za-z0-9][A-Za-z0-9._-]*)\s*(?:==\s*([^\s;#]+))?", line)
    if found:
        name, pin = found.groups()
        version = metadata.version(name)
        if pin is not None and version != pin:
            sys.exit(1)
        for module, owners in modules.items():
            if not module.startswith("_") and norm(name) in map(norm, owners):
                importlib.import_module(module)
PY
}

environment_step() {
  local out found
  if [ ! -f "$req" ]; then
    echo "environment: unknown -- no requirements file $req"; status=1
  elif ready; then
    usable=1; echo "environment: ready, $venv holds every requirement; nothing installed"
  elif ! command -v "$py" >/dev/null 2>&1; then
    found=$(python --version 2>&1 || python3 --version 2>&1)
    echo "environment: no $py (python found: $(last_line "$found")), nothing installed; lint fails where pyflakes is absent, and suppress, universality and crap print not judged here"
    status=1
  elif ! bounded "$py" -B -m venv "$venv"; then
    echo "environment: venv not made: $(last_line "$out")"; status=1
  elif ! bounded "$venv/bin/python" -B -m pip install -q --disable-pip-version-check -r "$req"; then
    echo "environment: pip install failed: $(last_line "$out")"; status=1
  elif ready; then
    usable=1; echo "environment: installed into $venv: $(grep -Ev '^[[:space:]]*(#|$)' "$req" | tr '\n' ' ')"
  else
    echo "environment: installed, but $venv still fails the check; remove that folder and run again"; status=1
  fi
}

clone_step
main_step
environment_step
# a shell call keeps no state (an export in ~/.bashrc did not reach the next call, measured 25.12.2026), so the prefix is printed
note=""
[ -n "$usable" ] || note=" (NOT ready, see above)"
printf 'before every python, git commit and git push command, a worker'\''s too%s: PATH=%q:$PATH\n' "$note" "$venv/bin"
exit "$status"
