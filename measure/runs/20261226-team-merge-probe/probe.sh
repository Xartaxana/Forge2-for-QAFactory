#!/usr/bin/env bash
# card: L-685HXU (a one-off probe of the team-factory idea)
# Probe of the team-factory plan (forge/specs/20261226-team-factory-plan.md), phase 0:
# two testers write the factory's stores in two clones of one project, then git merges them.
# No model is called: only the factory's own commands write the stores.
#
# usage: bash measure/runs/20261226-team-merge-probe/probe.sh <empty scratch folder>
# before it: python -B forge/tools/factory_build.py package <scratch folder>/pkg
SP="${1:?give an empty scratch folder that holds pkg/, the built package}"
case "$(uname -s)" in MINGW*|MSYS*|CYGWIN*) PK="$SP/pkg/bin/windows-amd64/factory.exe"; FB=".light-factory/factory/bin/windows-amd64/factory.exe";;
  Darwin) PK="$SP/pkg/bin/darwin-arm64/factory"; FB=".light-factory/factory/bin/darwin-arm64/factory";;
  *) PK="$SP/pkg/bin/linux-amd64/factory"; FB=".light-factory/factory/bin/linux-amd64/factory";; esac
D=$("$PK" install --digest 2>&1 | tail -1)
commit_all() { # $1 repo, $2 message: commits every untracked or changed file by its name
  local g="git -C $1"
  $g ls-files -o -m --exclude-standard -z | xargs -0 -r $g add -- 2>/dev/null
  local files; files=$($g diff --cached --name-only)
  $g commit -q -m "$2" -- $files 2>/dev/null
  echo "$(basename "$1"): committed $(echo "$files" | grep -c .) files, $($g show --shortstat --format= HEAD | tr -s ' ')"
}
rm -rf "$SP/base" "$SP/A" "$SP/B"; mkdir -p "$SP/base"
git -C "$SP/base" init -q -b main
git -C "$SP/base" config user.email base@example.invalid; git -C "$SP/base" config user.name base
echo "# product" > "$SP/base/README.md"
git -C "$SP/base" add README.md 2>/dev/null; git -C "$SP/base" commit -q -m base -- README.md 2>/dev/null
# the first tester installs the factory and the project tracks the factory folder
"$PK" install --project "$SP/base" --trust-sha256 "$D" >/dev/null 2>&1
git -C "$SP/base" add .light-factory/.gitignore 2>/dev/null
git -C "$SP/base" commit -q -m "factory folder tracked" -- .light-factory/.gitignore 2>/dev/null
for t in A B; do
  git clone -q "$SP/base" "$SP/$t" 2>/dev/null
  git -C "$SP/$t" config user.email "$t@example.invalid"; git -C "$SP/$t" config user.name "tester $t"
  "$PK" install --project "$SP/$t" --trust-sha256 "$D" >/dev/null 2>&1
done
act() { # $1 tester: one request, two facts, one key value, one factory finding, one ceiling
  local t=$1; cd "$SP/$t" || return
  echo "== tester $t"
  echo "request of tester $t: check the login form" > "$SP/req-$t.md"
  echo "the stage falls every night at 02:00 ($t saw it)" > "$SP/find-$t.md"
  "$FB" free start --onboard --request-file "$SP/req-$t.md" 2>&1 | head -1 | cut -c1-120
  "$FB" knowledge add --text "Stage is restarted every night at 02:00, seen by $t" --source "found:README.md" 2>&1 | tail -1 | cut -c1-120
  "$FB" knowledge add --text "Bug reports go to the tracker with label qa-$t" --source "found:README.md" 2>&1 | tail -1 | cut -c1-120
  "$FB" knowledge set commands --value "npm test -- --runner=$t" --source "found:README.md" 2>&1 | tail -1 | cut -c1-120
  "$FB" collect finding --kind tool --file "$SP/find-$t.md" >/dev/null 2>&1
  "$FB" free ceiling --set stages=$([ "$t" = A ] && echo 90 || echo 70) 2>&1 | tail -1 | cut -c1-120
  cd "$SP" || return
}
act A; act B
commit_all "$SP/A" "work of A"; commit_all "$SP/B" "work of B"
echo "== files of one request folder: $(git -C "$SP/A" ls-tree -r --name-only HEAD .light-factory/free | grep -c .), of them craft page copies: $(git -C "$SP/A" ls-tree -r --name-only HEAD .light-factory/free | grep -c '/pages/')"
echo "== merge of B into A"
git -C "$SP/A" fetch -q "$SP/B" main 2>/dev/null
git -C "$SP/A" merge --no-edit FETCH_HEAD 2>&1 | grep -c "^CONFLICT" | sed 's/^/conflicts: /'
git -C "$SP/A" diff --name-only --diff-filter=U | sed 's/^/conflicted: /'
echo "== numbers on each side"
for t in A B; do
  echo "$t knowledge: $(git -C "$SP/$t" show HEAD:.light-factory/knowledge.yaml | grep -o '"id": *"KN-[0-9]*"' | grep -o 'KN-[0-9]*' | tr '\n' ' ')"
  echo "$t tickets and requests: $(git -C "$SP/$t" show HEAD:.light-factory/requests/journal.jsonl | grep -o 'LOCAL-[0-9]*\|r-[0-9a-f]\{8\}' | sort -u | tr '\n' ' ')"
  echo "$t collect: $(git -C "$SP/$t" ls-tree -r --name-only HEAD .light-factory/collect | sed 's/.*\///' | tr '\n' ' ')"
done
