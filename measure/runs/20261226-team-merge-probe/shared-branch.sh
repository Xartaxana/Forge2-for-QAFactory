#!/usr/bin/env bash
# card: L-685HXU (a one-off probe of the team-factory idea)
# Can the shared part of two testers live in the PROJECT'S OWN repository without
# entering the product's branches? The shared folder is a second working copy of the
# same remote, on a branch of its own, placed inside the factory folder and hidden
# from the product's git. No factory code and no model are involved.
# usage: bash measure/runs/20261226-team-merge-probe/shared-branch.sh <empty scratch folder>
SP="${1:?give an empty scratch folder}"
rm -rf "$SP/project.git" "$SP/A" "$SP/B"; mkdir -p "$SP"
git init -q --bare -b main "$SP/project.git"
g() { git -C "$1" "${@:2}"; }
ident() { g "$1" config user.email "$2@example.invalid"; g "$1" config user.name "tester $2"; }

# the product repository, with the factory folder hiding its shared part
git clone -q "$SP/project.git" "$SP/A" 2>/dev/null; ident "$SP/A" A
mkdir -p "$SP/A/.light-factory"; echo "app" > "$SP/A/app.txt"
printf '/shared/\n/mine/\n' > "$SP/A/.light-factory/.gitignore"
g "$SP/A" add app.txt .light-factory/.gitignore 2>/dev/null
g "$SP/A" commit -q -m "product" -- app.txt .light-factory/.gitignore
g "$SP/A" push -q origin main 2>/dev/null
git clone -q "$SP/project.git" "$SP/B" 2>/dev/null; ident "$SP/B" B

# tester A is the first: makes the shared branch with no history of the product
SA="$SP/A/.light-factory/shared"
git init -q -b factory-shared "$SA"; ident "$SA" A
g "$SA" remote add origin "$SP/project.git"
mkdir -p "$SA/knowledge"; echo '{"id":"KN-A-1","text":"stage needs VPN","by":"A"}' > "$SA/knowledge/A.jsonl"
g "$SA" add knowledge/A.jsonl 2>/dev/null; g "$SA" commit -q -m "shared: A" -- knowledge/A.jsonl
g "$SA" push -q origin factory-shared 2>/dev/null; echo "A first push of the shared branch, exit: $?"

# tester B joins: takes the shared branch into the hidden folder, adds an own file
SB="$SP/B/.light-factory/shared"
git clone -q --single-branch -b factory-shared "$SP/project.git" "$SB" 2>/dev/null; echo "B takes the shared branch, exit: $?"; ident "$SB" B
echo '{"id":"KN-B-1","text":"smoke runs by make smoke","by":"B"}' > "$SB/knowledge/B.jsonl"
g "$SB" add knowledge/B.jsonl 2>/dev/null; g "$SB" commit -q -m "shared: B" -- knowledge/B.jsonl

# A writes again at the same time, each into the own file; A sends first
echo '{"id":"KN-A-2","text":"bugs go to the tracker","by":"A"}' >> "$SA/knowledge/A.jsonl"
g "$SA" commit -q -m "shared: A again" -- knowledge/A.jsonl
g "$SA" push -q origin factory-shared 2>/dev/null; echo "A second push, exit: $?"
g "$SB" push -q origin factory-shared >/dev/null 2>&1; echo "B push before taking A's, exit: $?"
g "$SB" pull -q --no-rebase --no-edit origin factory-shared >/dev/null 2>&1; echo "B takes A's and merges, exit: $?"
echo "conflicted files at B: $(g "$SB" diff --name-only --diff-filter=U | wc -l)"
g "$SB" push -q origin factory-shared >/dev/null 2>&1; echo "B push after the merge, exit: $?"
g "$SA" pull -q --no-rebase --no-edit origin factory-shared >/dev/null 2>&1
echo "records A sees: $(cat "$SA"/knowledge/*.jsonl | wc -l) (expected 3)"

# the product repository must not see any of it
echo "product status lines at A: $(g "$SP/A" status --porcelain | wc -l) (expected 0)"
echo "product status lines at B: $(g "$SP/B" status --porcelain --ignored | grep -c 'shared')"
echo "files of the shared branch in the product's main: $(g "$SP/A" ls-tree -r --name-only origin/main | grep -c knowledge)"
echo "branches on the project's remote: $(git -C "$SP/project.git" branch --format='%(refname:short)' | tr '\n' ' ')"
