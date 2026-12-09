# Re-review t-10014JGZ: N5 fix round, branch w/t-10013JGZ, 8e7ac1e..6b25d80

Answers: review t-10011JGZ (forge/specs/reviews/20261209-t-10009JGZ-n5-code-review.md), findings 1-6 and 7a. Spec: forge/specs/drafts/20261209-one-tracker-p1-3-draft.md, N5 as amended (`group` on position, serve composes by worklist.moved_keys) and section 7 (s7). Only the fix diff is reviewed.

## Per finding

- finding 1 (known = milestones not dropped; show() keeps non-live keys): fixed. serve.py change() now uses `known = set(worklist.known_milestones({"records": work[0]}))`, and board.js show() appends `(t.milestones||[]).filter(k=>!order().includes(k))`. The row `milestones ["z"]` (z is done) passes. The fix brings one new edge, finding A.
- finding 2 (backlog nesting and the copied drop block): fixed. One `dropTarget(el,onDrop)` (board.js:123-130) holds the MIME test, preventDefault, the find and inArea. Both sites call it with a one-line guard (board.js:143, 153). The 12 copied lines are gone. Counting note: finding 2 counted the trailing guard `if` as a level, and by that count lines 143 and 153 are still 4. By brace depth they are 3. This is exactly the shape finding 2 prescribed, so its promise of "2 levels" was wrong arithmetic, not a gap in the fix.
- finding 3 (earliestKey copy; the third CLOSED literal): fixed. earliestKey is deleted. The payload carries `milestone=worklist.earliest(r, order)` (serve.py snapshot), which groups, matchesMilestone and placeAt read. serve.py:107 reads `registry.CLOSED`.
- finding 4 (store read twice): fixed for the store. read_work parses the same bytes it hashes (sealed_store over `raw`), and the revision is `version(stamp + word_bytes)`. The same race remains on the rows file, see finding B.
- finding 5 (tests): fixed. (a) test_answer_scope_unknown_without_feature asserts scope `unknown`; dropping `or "unknown"` at serve.py:146 gives None and the assert fails. (b) and (c) test_snapshot_carries_key_earliest_and_revision_covers_rows asserts `key == "A1"`, `milestone == "a"`, and that the revision moves when the rows bytes change.
- finding 6 (commit names no invariant): fixed. 6b25d80's message names I1, I2, I7 and I8, which matches what the diff touches. No Cyrillic.
- finding 7a (s7 composition untested in JS): fixed. The composition now lives in pure `worklist.moved_keys` (worklist.py, after `earliest`, which it reuses). It has 10 table rows plus a refusal row in test_worklist.py and three composed argv rows in test_serve.py. board.js sends only `group` (placeAt, the empty-group drop) and keeps no composition of its own (grep below).

## Verdict lines

- forge/tools/worklist.py: fit -- moved_keys matches s7 on the real order: `[phase-3, compare]` dropped into release gives `[release, phase-3]`, and s7's own example `[phase-3]` into phase-1 gives `[phase-1]`. A target outside the order raises (ruled legal by the Lead).
- forge/board/serve.py: fit_with_fixes -- findings A and B, neither blocking.
- forge/board/board.js: fit -- no composition. The six inArea sites are unchanged; the drop handler's inArea now covers both targets through dropTarget.
- tests (Q5): fit -- one table per file. Expected values come from s7 read by hand and from finding 1. No duplicate row. Killing power is judged by reading (Spot-checks). Finding A's edge has no row (part of fix A).
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- read_work opens forge/worklist.yaml beside worklist.py read_store, with a different OSError text. This is the shape finding 4 prescribed and is folded into fix B. moved_keys reuses earliest; serve reuses known_milestones and CLOSED. Grepped: `earliestKey|movedKeys` over forge (0 hits; the control is `placeAt`, 3 hits in board.js) and `("done", "dropped")` in serve.py (0; the control is `registry.CLOSED`, 1 hit).
- CODE QUALITY: fit -- milestones_arg runs 19 lines and change() 37, both 2 levels; dropTarget is 2 levels; backlog is discussed under finding 2. The group guard in milestones_arg is subsumed by moved_keys' raise (order is a subset of known), but it is the Lead's named edge ("refused with no subprocess when not a str or unknown") and is not dead.
- one road: fit -- no language, project or case branch. `group` is one payload key read alike by position and milestones. Exclusions that stay: none.
- factory node: fit -- not a factory node (spec section 1); `project differs:` and `free agent:` are not owed.
- VARIETY: fit_with_fixes -- an unknown group is refused loudly. A done key is a known value, yet the card editor is refused once a card's keys outnumber the live order (finding A). The refusal is loud and loses no data.
- architecture: fit -- I1 (writes are still only the owner-set argv; a row checks that the store bytes are unchanged), I2 (earliest and the composition come from worklist.py; board.js derives neither), I7 (payload keys kept, `milestone` added), I8 (key unchanged). All four are named in the commit, and no reader is starved.
- class completeness: walked the done-key class at every write door: the position+group, milestones+group and milestones-list paths and the show() save. That walk found finding A. Walked the double-read class over every file in the revision: store fixed, words read once, rows read twice (finding B). Walked the composition sites in board.js: placeAt (drag and typed rank, board.js:431) and the empty-group drop, both of which send `group` only.
- probe: none -- forge 2 has no mutation runner with `--root` ("tool: none yet"), the tree is not clean (`?? n5-fix-cross-group-drop.png`), and the dispatch says the worktree is read-only.
- overall: fit_with_fixes, 0 blocking findings.

## Findings

A. Not blocking, fix this round. serve.py:188, milestones_arg, the list path: `len(chosen) > len(order)`. Surface: the milestone key set at the board's write door, the same as finding 1.
   - After finding 1's fix, `known` includes done keys and show() re-sends them, but the cap still counts against the live order.
   - Witness (scratch world, the real serve and worklist code, subprocess stubbed): milestone a is done, b is live (order `[b]`), card L-3A holds `[a, b]`. Saving the card unchanged sends `["b","a"]`. Result: `('Неизвестная веха.', [])`, so the save is refused, no subprocess runs, and the message names a known key as unknown.
   - Effect: as milestones close, order shrinks, and any card holding done keys plus live keys beyond len(order) cannot save from the editor. The group path has no cap and is unaffected. Impact today: 0 records (all 20 milestones open, per review t-10011JGZ's measurement).
   - Cause: the spec line says "at most len(order) known str keys", written while known equalled live. So failure_class is spec, and the spec is the Lead's tier.
   - Fix: cap at `len(known)`. The 30-key row and `["a","b","a"]` stay refused: in the test world, known = {a, b, z} has 3 members and the duplicates row is 3 long, so swap that row for `["a","b","z","a"]`. Add one good row with done z, where order has 2 and the list `["a","b","z"]` should pass. Proposed spec amendment (the Lead's decision): N5 change() "at most len(known) known str keys".
   - Neighbours walked: a done group (refused, row exists), a non-str or list group (refused), `True` (refused, witness), group and milestones together (refused, witness), group null on position (composes `none` with --before, witness).
B. Not blocking, fix this round. serve.py:57-74, read_work.
   - (i) The rows file is read twice: `rows_raw` at :62 feeds the stamp, and load_rows at :71 parses its own second read. This is finding 4's race on the rows file.
   - (ii) A missing rows file now says "Список работ ещё не создан." (:64). Before the fix, load_rows' refusal named the rows file (`rows file ...: ...`, worklist.py load_rows), so the new text is wrong for that case.
   - (iii) The open of worklist.yaml duplicates read_store's.
   - Fix: give worklist.py a rows parser over bytes that load_rows calls. read_work then parses `rows_raw` and catches FileNotFoundError for LIST only.
C. Against the spec (the Lead's tier). Two spec lines no longer match the dispatch and code:
   - The amended N5 board.js line says `group` (key or `none`), but the payload and the Lead's dispatch use JSON null. A string `"none"` is refused as an unknown milestone (witness).
   - N5's owns line does not list forge/tools/worklist.py or forge/tests/test_worklist.py, which the amendment requires.
   - The edits are additive: moved_keys is appended after earliest and the rows are appended at the file end. N6 is already in the base (73b91ec), so there is no seam conflict.
   - Proposed: the Lead amends both lines in the draft.

## Seam and class notes

- worklist.py: one function added and nothing reordered. test_worklist.py: rows appended at the end. CRLF count is 0 in all five files.
- The empty-group drop still sends `{action: "milestones", group}` with no position (D1, accepted earlier).

## Spot-checks

- 207 passed: the DoD, reproduced.
- Real order from the store: `['precode', 'compare', 'release', 'phase-0', 'phase-1', 'phase-2'] 20`. Both s7 cases above were reproduced with worklist.moved_keys.
- Killing power by reading:
  - Drop `k != first`: `(["p3"],"p1")` gives `[p1,p3]`, killed.
  - Drop `k not in order or`: the done0 rows are killed.
  - `>=cut` to `>cut`: an equivalent mutant (k == target is re-added and deduped).
  - Drop `or "unknown"`: killed by the 5a row.
  - Drop finding 1's known_milestones: the `["z"]` and `group "b" -> b,z` rows are killed.
- Edges from the dispatch:
  - group that is not a str, or is unknown: refused with no subprocess (rows plus witness).
  - milestones and group together: refused (witness).
  - position carrying milestones: refused (row).
  - position with neither before nor after: refused (row).
- UI witness n5-fix-cross-group-drop.png shows "Сохранено в репозитории." over the backlog. It does not identify the dropped card, so it is weak evidence; the pytest rows carry the claim.
- CI: no run of the branch named; ratchets not read.

## Trail

- Read: review t-10011JGZ; the draft (N5, sections 1 and 7); `git diff 8e7ac1e 6b25d80` (whole) and the commit message; worklist.py sealed_store, read_store, load_rows, milestone_order, earliest, moved_keys, known_milestones; board.js backlog, placeAt, dropTarget, show(), and the typed-rank lines; the PNG.
- Ran `python -B -m pytest forge/tests/test_serve.py forge/tests/test_worklist.py -q` in /home/user/wt/t-10013JGZ: `207 passed in 13.40s`.
- Ran scratchpad t-10014JGZ-1/test_w.py (read-only imports of the worktree code, tmp worlds). Output:
  - `W2a ['release', 'phase-3']`, `W2b ['phase-1']`
  - `W1 ('Неизвестная веха.', [])`
  - group `"none"`, `True`, and group+milestones each gave `('Неизвестная веха.', [])`
  - group None gave `['owner-set','L-3A','--milestones','none','--by','pane']`, and with before it gave `[... '--milestones','none','--before','L-4A', ...]`
  - `W7 Список работ ещё не создан.`
- Greps: inArea in board.js at 6b25d80 and at 8e7ac1e (same sites, 128 now shared); `earliestKey|movedKeys` over forge (0 hits; control `placeAt` 3); CRLF count 0 in all five files.
