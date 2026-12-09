# Code review t-10011JGZ: N5 (one tracker, phase 2), branch w/t-10009JGZ, 73b91ec..8e7ac1e

Spec: forge/specs/drafts/20261209-one-tracker-p1-3-draft.md, node N5, sections 2, 4, 6, 7. Dispatch and hand-back: scratchpad tq1-1/hdr31.txt plus the Lead's summary.

## Verdict lines

- forge/board/serve.py: blocker -- change()'s `known` is milestone_order (non-closed) where the spec says "keys of milestone records not dropped" (worklist.known_milestones); finding 1.
- forge/board/board.js: blocker -- show()'s milestone editor deletes non-live keys (finding 1, same class); backlog() is nested 4 deep with a copied drop-target block (finding 2).
- forge/board/index.html: fit -- one `Веха` select replaces the two, as specified.
- README.md: fit -- the board lines name the store, the global rank, one filter, check_coverage on the store; the do-koda pointer is left alone (phase 4).
- tests (Q5): fit_with_fixes -- the three rows match the draft's N5 test lines and kill the change() edges by reading; gaps in finding 5 (not blocking).
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- board.js::earliestKey is a second copy of worklist.py::earliest; serve.py::snapshot keeps a third `("done", "dropped")` literal beside words.CLOSED (finding 3).
- CODE QUALITY: blocker -- finding 2 (board.js::backlog, lines 138-167). snapshot() runs 34 lines and change() 35, both 2 levels deep. Lines 76/106 read the store twice (finding 4).
- one road: fit -- no language, project or case branch. The pseudo-epic is a data row (`area` null) read alike at all six sites through one predicate (`inArea`). Exclusions that stay: none.
- factory node: fit -- not a factory node (spec section 1: no factory/ path reads the work list or board). `project differs:` / `free agent:` are not owed.
- VARIETY: fit_with_fixes -- an unknown milestone or id is refused loudly, not defaulted. A done milestone is a known value that the board wrongly treats as unknown (finding 1). `scope` for an area-null card goes to "unknown", which words.py lists for the owner and does not block (D5).
- architecture: fit_with_fixes -- touches I1 (the board writes only via the owner-set subprocess: producer serve.owner_set -> worklist cmd_owner_set, reader snapshot -> read_store; walked both ways, and the builder's UI drop is the positive control) and I2 (rank and column from queue_rank/column_of; earliest is re-derived in JS, finding 3). It also touches I7 (every pre-diff task key present: the plan.json task keys at 73b91ec are feature, id, milestones, note, ownerIds, question, refs, source, stage, state, title, all in the payload, plus key and rank) and I8 (the key is unchanged and the row asserts it). The commit message names none of them (finding 6). No reader starved.
- class completeness: the six `e.area===scope` sites (grep shows only inArea and the kept route link at board.js:69), change()'s four actions (priority, milestones, position via owner_set; answer via its road), the /source allowlist, and the other plan.json readers (answers.py BOARD_ANSWER is kept as the spec says; the words.py:259 literal is kept and `forge/worklist.yaml` is already exempt there as WORKLIST; check_coverage has no plan.json read). The known-milestones sibling covers serve.py::change and board.js::show, both in finding 1.
- probe: none -- forge 2 has no mutation runner with `--root` (forge/tools lists none; the rule says "tool: none yet"), the tree is not clean (`git status --porcelain` shows three untracked PNGs, the builder's witnesses), and the Lead's dispatch says not to edit the worktree. Killing power is judged by reading (Spot-checks).
- overall: blocker, failure_class: capability (the spec states the known set and the dispatch named known_milestones as the callee). 2 blocking findings.

## Findings

1. BLOCKING. serve.py::change, nested keys() (`known = {m["id"] for m in current["milestones"]}`), and board.js::show, the milestone editor save. Surface: the milestone key set at the board's write door.
   - The spec (N5 change()) says "known = keys of milestone records not dropped, s2", and s7 says "keys of milestones not in milestone_order stay".
   - current["milestones"] is milestone_order, which drops CLOSED = (done, dropped). worklist.field_value accepts known_milestones (state != dropped).
   - Witness (scratch world, real serve and worklist code, subprocess stubbed): milestones a (done), b, c; L-3A [a, b] dropped onto L-4A in group c. movedKeys gives [c, a], as s7 requires. Output: `worklist.known_milestones: ['a', 'b', 'c']`, `owner-set field_value accepts: ['c', 'a']`, `serve refused: Неизвестная веха. subprocess calls: 0`.
   - Effect: once a milestone is done, no card holding it can be dragged across groups.
   - Sibling: show() lists only data.milestones (live), so "Сохранить вехи" sends the checked live keys and silently deletes the done key from the card.
   - Impact today: 0 records (measured: 20 milestones, all open; 0 records hold a non-live key). The first milestone marked done triggers it.
   - Fix this round: in change(), use `known = set(worklist.known_milestones({"records": records}))` (one read with snapshot), keeping the len(order) cap as the spec says. In show(), send `[...checked, ...(t.milestones||[]).filter(k=>!order().includes(k))]`.
   - Neighbours walked: magnitude (30 keys and 3 > len are refused, rows exist), duplicate keys (deduped before the argv), empty (`[]` -> none), a non-str member (refused), a dropped key (refused by both, correctly).
2. BLOCKING (code quality). board.js::backlog, lines 138-167. The nesting is 4 levels: for g -> for t -> row.ondrop callback -> if, and also for g -> if(!rows.length) -> empty.ondrop -> if. The ondragover/ondrop block is copied at lines 144-149 and 159-164 (same MIME test, same tasks.find). Fix: one `dropTarget(el, x=>...)` helper that does the MIME check, preventDefault and the find. Both sites call it, which brings the function to 2 levels.
3. Not blocking, fix this round (duplication).
   - board.js::earliestKey (lines 53-56) re-implements worklist.py::earliest. The install() comment says "no second derivation here", and N6's card_of gains `milestone (earliest)` for the same reason.
   - Both use the same order today (the JS checked equal on 9 cases, trail). Reuse: add `milestone=worklist.earliest(r, order)` to the task dict and read `t.milestone` in groups, matchesMilestone and placeAt. movedKeys still needs order().
   - serve.py:99 `("done", "dropped")` should be registry.CLOSED.
4. Not blocking, fix this round. serve.py::snapshot reads the store at line 76 (read_store) and again at line 106 for the revision.
   - Scenario: an agent's `worklist.py set` lands between the two reads. The page shows stale ranks under the new revision, change()'s "План изменился" guard passes, and a drop is placed against a neighbour the screen no longer reflects.
   - Fix: read the bytes once, parse them with worklist.sealed_store(raw, worklist.LIST, False), and hash the same bytes.
5. Not blocking (tests).
   - (a) D5's `None or "unknown"` at the answer door has no row. Without it, the 7 feature-less records' answers reach words.py with scope None (SCOPES refuses). One case in an existing answer_question row would cover it.
   - (b) The draft row says "L and build records". The fixture has no keyed record, so `key` passthrough (I7: "the detail shows the key") is unchecked.
   - (c) The revision covering rows bytes is unchecked.
   - Deleted rows: test_snapshot_keeps_a_tagged_l_task (the id-grammar join is gone, a behaviour the spec removed), test_change_priority_of_a_tagged_l_task... (now test_change_goes_through_owner_set row 1), test_change_refused_after_import (the guard is deleted by N5; its answer-passes tail is pre-existing dispatch, not new behaviour).
   - Duplicate rows: none. Each file builds one world per test.
6. Not blocking. Commit 8e7ac1e's message names no invariant (I1, I2, I7, I8 touched). Name them in the fix commit.
7. Against the spec (the Lead's tier, not the builder's).
   - (a) The s7/W-477JGZ composition is computed only in board.js::movedKeys. The repo has no JS test layer (grep: board.js appears in forge/tests only in comments), so no automated row checks it. The UI witness covers a one-key card only, while 15 real records hold several keys.
   - (b) D5 is a value the spec left silent.
   - Proposed node N5-c1, owner the Lead: move the composition to a pure worklist.py reader (target group in, keys out) that serve calls for `{action: "position", ..., group}`, so pytest covers it and the payload contract changes in the spec. Also rule D5 (unknown vs both).

Builder deviations: D1 (spec asks only the empty-group drop), D2 (the payload's list form, [] -> none), D3 (global rank, W-478JGZ), D4 (the card lands at the typed rank) and D6 are safe and match the consumers. D5 goes the safe way (the owner is asked); see 7b.

## Edges

- Unknown milestone; before and after together; non-str id (id list, `before: 4`); more keys than len(order) (["a","b","a"] with 2 milestones, and 30): refused before any subprocess, row exists (count of argv unchanged).
- Drop into an empty group: `{action:"milestones"}` alone (board.js:148); the server half has a row.
- `Без вехи` -> `none`: rows for milestones and for position.
- Pseudo-epic: area None asserted. Both areas: inArea at all sites, by reading.
- The store is written only by the owner-set subprocess: grep finds no write in serve.py, and the row checks the bytes.
- /source outside the list returns 404 (row).
- s7: computed in board.js::movedKeys. Checked by me with node on 9 cases: `["p3"] -> p1 = ["p1"]`, `["p1","p3"] -> p5 = ["p5"]`, `["p3","p5"] -> p1 = ["p1","p5"]`, `["p1","done0"] -> null = ["done0"]`, all per s7. No automated row (7a).

## Spot-checks

- 7 passed: reproduced.
- 22 options = Все вехи + 20 + Без вехи, and 21 headers = 20 + Без вехи: consistent with 20 milestone records (python over forge/worklist.yaml).
- The after-drop screenshot shows L-323JGZ at 71 under Фаза 2 with the phase-2 filter, matching the claim.
- The owner_set argv uses `--root` and `--by pane`, accepted by worklist.py argparse (`--root`, and the owner-set flags with --before, --after, --by).
- CRLF: 0 before and 0 after in all five files.
- Negative greps and their controls: plan.json readers (hits in answers.py, words.py, worklist.py, so the grep works); `area===` (control: inArea's hit).
- CI: no run of the branch named; ratchets not read.

## Trail

- Read: the spec (sections 0-8), hdr31.txt, the full diff, serve.py Handler, worklist.py (read_store, load_rows, milestone_order..question_of, known_milestones, field_value, cmd_owner_set), words.py CLOSED/SCOPES/:250-262, test_serve.py test list, and the n5-after-drop-phase2.png witness.
- Ran `python -B -m pytest forge/tests/test_serve.py -q` in the worktree: `7 passed in 0.91s`.
- Ran node on movedKeys/placeAt extracted read-only into scratchpad/t-10011JGZ-1/m.js (output above, plus `{"before":"T","milestones":["p1"]}` and `{"after":"T"}` for placeAt).
- Ran f1.py in scratchpad/t-10011JGZ-1 (finding 1 output, verbatim above).
- Measured the store: `20 Counter({'open': 20})`, `records with non-live key 0`, `multi-key records 15`, `no feature 7`; rows: 29 features, all with source.
