# Plan review t-10999AQF: store revert check (L-642HJZ), spec at b0aace47

plan as a whole: fit_with_fixes -- the rule catches the recorded scenario and gives no false red on real history; F1-F4 are text fixes to make before the builder starts, and none reopens the design
Build N1 now: yes, once F1-F4 are in the spec. It is small: about 35 code lines by the spec, about 40 with F2 (estimates).

Rule: fit_with_fixes -- right on the scenario, the stale branch and a plain return; errs green on an early `kept:` line (F2) and on the twin (F1)
Place: fit_with_fixes -- landing.py is the right place and the CI row needs no change; dropping the "not judged here" note is wrong (F1)
Stores: fit_with_fixes -- owner-words now, worklist later is right; M2 is answered, so N2 can be fixed in scope (F5); carry.py has an unnamed gap (F6)
Edges: fit_with_fixes -- the twin is not in the table (F1); a store broken at the merge base has no way out (F3)
Test rows: fit_with_fixes -- row 10 as described does not give 2 (F4); no row for the twin or the early line
Owns and size: fit -- three owned files, one builder, no change to words.py or worklist.py
Forks: fit_with_fixes -- all three recommendations hold; the nodes they leave have no id or owner (F6)
Facts: fit_with_fixes -- every fact I checked holds; "likely source" is a confirmed mechanism, but no such revert was found in history (F7)

One road: fit -- forge stores only; no language, project or case branch
Factory node: n/a -- not a factory node; the spec's `variety: none` is right
VARIETY: fit_with_fixes -- one unknown state (store unreadable at the merge base) stops the repair branch with no door (F3)
otherwise: fit_with_fixes -- tried: a value from a side branch, main's side kept, an early declaration, a repair of a broken store, a reflowed store
DUPLICATION AND CONSISTENCY: fit_with_fixes -- the new door reuses landing's `kept:` prefix but drops its descent condition (F2); no other field-level history reader seen in landing.py, words.py, worklist.py merge and base code, or carry.py::base_findings
CODE QUALITY: none found -- plan only; keep the history reader and the comparison as two functions
class completeness: both stores, the three other base gates, both merge directions, and the roads merge, hand resolution, plain commit, squash, shallow clone. Not run: criss-cross, octopus, rebase

## Findings (fix in the spec before the builder starts, unless marked)

**F1. The twin passes green, and the spec removes the only line that reports it (spec:72, 47-51, 81-97, test row 1).**
Commits: main has W-1 = A. Branch t1 writes B. Main moves without touching W-1. t1 merges main and keeps main's copy of the store. Head = A, merge base = A, so there is no candidate: green. The branch's edit is lost.
The same happens when a track branch merges a builder's branch that wrote B with `-s ours`.
In both runs landing.py prints today `note, forge/owner-words.yaml kept one side at merge ..., not judged here`. That note is true there, so the spec's reason for removing it ("would now be false") is wrong.
Replacement for spec:72: "`kept` still prints its note for `words.REG`, with the end changed to: `only values the merge base holds are judged here: merge driver <name>`."
Add to "Errs green": "an edit that never reached the merge base and was dropped by a merge (the branch's own, or one from a merged builder branch). A merge that kept a whole side prints the note; a hand-mixed one prints nothing. Node N3."
Test row 1 then expects the reworded note, not its absence.
Leaving the red out of N1 is sound: N1 protects landed values, and no merge in history dropped an owner-words edit in either direction (0 of 337).

**F2. A `kept:` line written before the change it excuses still counts (spec:35, 50, 168).**
Commits: branch cut at A; empty commit `kept: W-1`; main writes B; the branch merges main with `-s ours`. Result: green, main's B lost. The existing path door avoids this by asking for a commit that descends from the merge.
The spec's reason (there may be no merge) is true, but another anchor exists.
Replacement for spec:35: "**Declared**: let R be the newest commit in the history of `mb` (`--topo-order`) whose added line gives the record the value the field has at `mb`. A commit of `mb..head` that descends from R has the whole line `kept: <record id>`. That field is not red."
This needs `--topo-order` and `--format=commit %H` in the one history call, and one `git log --ancestry-path R..head ^mb` per red field.
I read this text against the same question and ran it:

| history | result |
|---|---|
| early line (above) | red |
| line after the merge | green |
| the same, then a later merge of main that leaves W-1 alone | green |
| plain return, line in the same or a later commit | green |
| push after a squash, line in the message / absent | green / red |

It errs red when main rewrites the record's line after the declaration (also the last record, whose line gains a comma on the next append): declare again. It still errs green in one way: one line covers every field of the record whose R it follows.
Forgetting the line is safe: the result is red and the refusal names it. In the refusal, say "add a commit after the merge or the return".

**F3. A store that does not parse at the merge base blocks its own repair (spec:87).**
Commits: main holds a broken store; branch `fix` restores it. Result: exit 2 on the repair, and on any other branch that changes the store.
Exit 2 is the right direction. Add: "The text says so and names the way out: the repair lands by the Lead over this exit 2, named in the pull request."
Rare: of 482 versions of the registry in main's history, none is unparsable.

**F4. Test rows (spec:103-114).**
- Row 10 is wrong as described. If the commit only reflows the file, W-1's older one-line version still matches the value at `mb`, so the second guard does not fire; my run gave a verdict, not 2. Write: "the commit that reflows the store also changes W-1".
- Add after row 1: "the branch changes W-1, a merge keeps main's store: 0, and the note is printed" (F1).
- Add after row 6: "`kept: W-1` committed before M is merged with `-s ours`: 1" (F2).
- To stay in budget cut row 7 first, then row 5.

**F5. N2 can be settled now (spec:78, 129, 140; does not block N1).**
M2 finds no return in any N2 field, but it walks main's first parents only. My replay over all merges found four inside branches where `for` went architect -> lead, an older value, changed by one side only: legal, and N2 would red them if judged there. None reached a landing (0 red of 163).
Write: "`for` is left out; the other nine fields join."

**F6. Leftovers need an id and an owner (spec:79, 127, 139-141; does not block N1's code).**
Proposed nodes, for the Lead to open:
- N2, the worklist fields.
- N3, the twin: compare each merge by field with its two parents.
- F1's driver change.
- F3's look at the 30 gone ids.
- carry.py: `landing.py::kept` reds only a whole-side keep, so a hand-mixed ledger that loses one cell passes. "No node" is not justified.

**F7. Two sentences claim more than was shown (spec:18, 66).**
- "The likely source of the reverts": the mechanism is real (below), but no revert is in the history. Write "the likely way such a revert would happen".
- Refusal title "a value main had replaced": the history includes side branches, so the value may never have stood on main. Write "went back to a value it had earlier in the merge base's history".

## Where the rule errs, in one place

| direction | history | spec allows it? |
|---|---|---|
| green | early `kept:` line | stated in part; close by F2 |
| green | the twin, both forms | not stated; F1 |
| green | both sides changed one field, branch's value kept (run: green) | stated; acceptable |
| green | an old version not one record per line (1 of 482: e574ccca) | stated; acceptable |
| red | a legal return, e.g. `open` null -> text -> null | stated; door; 0 seen on main |
| red | a new value equal to a side branch's old draft | not stated; same door |

## Measurements

- M1, owner-words: `returns by field: {}`. No false red to expect.
- M2, worklist: `{'state': 5, 'milestones': 1}`; none is an N2 field.
- M3: 0.80 s, 3,579,649 bytes, and only when a record changed. Acceptable. The worklist history: 1.46 s, 23,456,744 bytes.
- Brief's facts reproduced: 156 changes in place, 146 ids, 30 gone; 870 record lines, 872 in all.
- Rule replayed with a prototype on owner-words: 163 landings, 0 red (1 had a candidate); 899 merges against each parent, 0 red (3 had candidates).

## The scenario of L-642HJZ, built once

Branch cut at A adds W-3; main changes W-1. `git merge main` with the real driver: exit 1, `W-1: changed on theirs outside words.py`, status `UU`, 0 conflict markers, the file equal to our side. After `git add` and commit, landing.py is green with no note. The spec's rule: red on `open` and `executed_in`.
With `-s ours`: landing.py is green with the note; the spec's rule is red. A stale branch that has not merged main: green.

## Trail

Read: the spec, dd.header.txt, landing.py, words.py; in part worklist.py (base check, driver, merge), carry.py::base_findings, ratchets.py::base_of, ci.yml (base and head lines; `fetch-depth: 0`; the PR's own head sha, not GitHub's merge commit), test_landing.py, the r2 review.
Control: `pytest forge/tests/test_landing.py` -> `24 passed in 3.75s`; `landing.py --base origin/main --head HEAD` -> green, 0.3 s.
Shallow clone (`--depth 2`): with a candidate "cannot judge", without one green, as the spec says.
Scripts: returns.py, proto.py, replay.py, x.py, st.py, door.py in `/tmp/claude-0/s/045743435767/scratchpad/t-10999AQF-c1`.
probe: none -- plan gate, no new code to mutate
