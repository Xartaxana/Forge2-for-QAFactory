#!/usr/bin/env bash
# card: L-685HXU (a one-off probe of the team-factory idea)
# A stand claim kept apart from the other shared records: one git ref per stand, holding one
# commit with no parent, sent only on the condition "replace it only if it is still what I saw".
# Asked by the critic's findings F4 (a), (b): does the loser get a plain refusal with no conflict,
# does an unrelated shared record leave a claim alone, does a life signal add no history.
# No factory code and no model are involved.
# usage: bash measure/runs/20261226-team-merge-probe/claim-ref.sh <empty scratch folder>
SP="${1:?give an empty scratch folder}"
rm -rf "$SP/remote.git" "$SP/A" "$SP/B"; mkdir -p "$SP"
git init -q --bare -b main "$SP/remote.git"
for t in A B; do
  git init -q -b factory-shared "$SP/$t"; git -C "$SP/$t" remote add origin "$SP/remote.git"
  git -C "$SP/$t" config user.email "$t@example.invalid"; git -C "$SP/$t" config user.name "tester $t"
done
REF=refs/factory/claims/stage
# claim <copy> <holder> <number>: prints the id of a parentless commit holding the claim file
claim() {
  local blob tree
  blob=$(echo "{\"stand\":\"stage\",\"holder\":\"$2\",\"number\":$3}" | git -C "$SP/$1" hash-object -w --stdin)
  tree=$(printf '100644 blob %s\tclaim.json\n' "$blob" | git -C "$SP/$1" mktree)
  git -C "$SP/$1" commit-tree "$tree" -m "claim stage by $2, number $3"
}
# send <copy> <commit> <what I saw there: a commit id, or empty for "nothing">
send() { git -C "$SP/$1" push -q --force-with-lease="$REF:$3" origin "$2:$REF" >/dev/null 2>&1; echo $?; }
seen() { git -C "$SP/$1" fetch -q origin "+$REF:$REF" 2>/dev/null; git -C "$SP/$1" show "$REF:claim.json" 2>/dev/null; }

a1=$(claim A A 1); b1=$(claim B B 1)
echo "1. two claims at once, both saw no claim"
echo "  A sends: $(send A "$a1" "")"
echo "  B sends: $(send B "$b1" "")"
echo "  B looks again, no merge: $(seen B)"
echo "  conflicted files at B: $(git -C "$SP/B" status --porcelain | wc -l)"

echo "2. an unrelated shared record does not refuse a claim on another stand"
echo '{"id":"KN-A-1"}' > "$SP/A/A.jsonl"; git -C "$SP/A" add A.jsonl 2>/dev/null
git -C "$SP/A" commit -q -m "shared: A" -- A.jsonl; git -C "$SP/A" push -q origin factory-shared 2>/dev/null; echo "  A sends a knowledge row: $?"
REF2=refs/factory/claims/stage2
b2=$(claim B B 1)
git -C "$SP/B" push -q --force-with-lease="$REF2:" origin "$b2:$REF2" >/dev/null 2>&1; echo "  B claims another stand right after: $?"

echo "3. a life signal replaces the claim and adds no history"
a2=$(claim A A 2)
echo "  A sends the signal, having seen its own claim: $(send A "$a2" "$a1")"
echo "  commits reachable from the claim on the remote: $(git -C "$SP/remote.git" rev-list --count "$REF")"

echo "4. a takeover that rests on a stale look is refused"
b3=$(claim B B 2)
echo "  B sends, having seen A's first claim only: $(send B "$b3" "$a1")"
echo "  the claim on the remote: $(git -C "$SP/remote.git" show "$REF:claim.json")"

echo "5. release"
git -C "$SP/A" push -q --force-with-lease="$REF:$a2" origin ":$REF" >/dev/null 2>&1; echo "  A removes its claim: $?"
echo "  claims left on the remote: $(git -C "$SP/remote.git" for-each-ref --format='%(refname)' refs/factory/claims | tr '\n' ' ')"
