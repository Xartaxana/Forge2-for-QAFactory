#!/usr/bin/env bash
# card: L-685HXU (a one-off probe of the team-factory idea)
# Two testers claim one shared stand at the same moment through one shared git place:
# does exactly one claim land? No factory code and no model are involved.
# usage: bash measure/runs/20261226-team-merge-probe/race.sh <empty scratch folder>
SP="${1:?give an empty scratch folder}"
rm -rf "$SP/shared.git" "$SP/A" "$SP/B"; mkdir -p "$SP"
git init -q --bare -b main "$SP/shared.git"
for t in A B; do
  git clone -q "$SP/shared.git" "$SP/$t" 2>/dev/null
  git -C "$SP/$t" config user.email "$t@example.invalid"; git -C "$SP/$t" config user.name "tester $t"
done
echo seed > "$SP/A/seed.txt"
git -C "$SP/A" add seed.txt 2>/dev/null; git -C "$SP/A" commit -q -m seed -- seed.txt
git -C "$SP/A" push -q origin main 2>/dev/null; git -C "$SP/B" pull -q origin main 2>/dev/null
for t in A B; do # both write the claim before either has sent it
  mkdir -p "$SP/$t/claims"
  echo "{\"stand\":\"stage\",\"holder\":\"$t\",\"epoch\":1}" > "$SP/$t/claims/stage.json"
  git -C "$SP/$t" add claims/stage.json 2>/dev/null
  git -C "$SP/$t" commit -q -m "claim stage by $t" -- claims/stage.json
done
git -C "$SP/A" push -q origin main >/dev/null 2>&1; echo "A push exit: $?"
git -C "$SP/B" push -q origin main >/dev/null 2>&1; echo "B push exit: $?"
git -C "$SP/B" fetch -q origin 2>/dev/null
echo "holder on the shared place: $(git -C "$SP/B" show origin/main:claims/stage.json)"
