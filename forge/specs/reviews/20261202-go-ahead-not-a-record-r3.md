# Re-review t-9223: the fix of verdict r2 (commit d1a79cf on w/t-9221, amend of ccc1b73, parent origin/main f35ea7b)

d1a79cf: fit -- all six findings of r2 are fixed in the registry and the message; the registry diff against origin/main is exactly 30 out, W-331 in, W-180 changed; every check exits 0
1. F1: fit -- W-222 restored byte-equal at its old place (between W-221 and W-223)
2. F2: fit -- D-22, D-24 and W-197 restored byte-equal; the D-25 basis, the D-29 text/basis and the W-199 executed_in now resolve
3. F3: fit -- D-24 and D-26 restored byte-equal at their places among D-23, D-25 and D-27
4. F4: fit -- W-197, W-287, W-193, W-209, W-208 restored byte-equal; W-287 again backs forge_code 8266 and the go-ahead ids in d257f14/8ab2155
5. F5: fit -- the message lists the 30 removed ids (set equal to the removed set, 30 = 30) with a reason per group, and names the nine kept with reasons; the false claim "no rule file, tool or work-list record cites" is gone; the residual check node is L-119 (forge/worklist.yaml of the main checkout, owner architect), the Lead's routing
6. F6: fit -- W-326, W-109, W-6 removed; D-27 kept until its duty line lands
7. diff against origin/main: fit -- forge/owner-words.yaml: removed exactly the 30 named, added W-331, changed only W-180 (`supersedes` dropped); W-330's line differs only by its trailing comma; kept order unchanged; forge/COORDINATOR.md: the one clause line, unchanged since ccc1b73; the two verdict files are review artifacts
8. checks: fit -- words, refs, `size_ratchet --base origin/main`, `worklist check --base origin/main`, `rule_cuts --base origin/main` all exit 0; the message has 0 Cyrillic
one road: fit -- one criterion for every record, unchanged from r2
variety: fit -- unchanged from r2
duplication and consistency: none found: compared the message's id list with the computed removed set and the r2 list of 27 plus F6
code quality: n/a -- data and rule text only
tests: n/a -- no code and no test file
class completeness: the nine F1-F4 records, the three F6 records, D-27, the rest of the registry by structural compare; no F7 item is in the diff (the Lead's list for the owner)
probe: none -- a data and docs diff, no new behaviour to mutate

## Findings
None blocking, none to fix.

## Seam and class notes
1. W-180 now carries no `supersedes` key, not `"supersedes": null`; r2 judged this fit, and words check is green.
2. L-119 sits in the main checkout's uncommitted work list, not in this branch; that is the store's own road.

## Spot-checks
- Byte-equal: each of the nine lines in d1a79cf equals its origin/main line (python compare of raw lines): 9 of 9 True.
- Kept ids keep the base order (True); 0 duplicate ids; 364 -> 335 records; 366 -> 337 lines; LF only (0 CRLF), `git ls-files --eol` i/lf w/lf.
- Negative "W-6, W-109, W-326 cited nowhere": `git grep -nwI` over d1a79cf except logs and reviews: 0 hits each; positive control W-331: 2 hits.
- Cyrillic: 0 in the message; positive control, same regex on the base registry: 49474.

## Trail
- `git status --porcelain` (empty); `git log -3`; `git log -1 --format=%B d1a79cf`; `git diff --stat ccc1b73 d1a79cf` (owner-words.yaml and the r2 verdict only); `git diff ccc1b73 d1a79cf -- forge/owner-words.yaml`; `git diff --stat origin/main d1a79cf`.
- `git show origin/main:` and `d1a79cf:forge/owner-words.yaml` into scratchpad/t-9223-1; a python structural and raw-line compare: removed 30, added ['W-331'], changed ['W-180'], line-differ ['W-180', 'W-330'], message set equal True.
- Exit codes: words.py check 0; refs.py check 0; size_ratchet.py --base origin/main 0; worklist.py check --base origin/main 0; rule_cuts.py --base origin/main 0.
- Read: verdict r2; L-119 row in C:/QAFactory/forge2-repo/forge/worklist.yaml (read only).
