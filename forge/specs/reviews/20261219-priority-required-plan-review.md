# Plan review: priority required on every live queue card (critic t-10354MQX)

Spec: forge/specs/20261219-priority-required.md (designer t-10353MQX, 36423 bytes, untracked in the main tree). Read as a plan (COORDINATOR, Delegation and roles). Owner's words: W-574MQX "Надо что бы агенты ставили приоритеты. Все карточки должны быть с приоритетами."; W-575MQX "Нет, приоритет это не срочность, а важность. ..."; W-576MQX "Да, подходят, запускай раздачу приоритетов"; W-577MQX "Да, закрываем устаревшие"; chat 19.12.2026 (not a record): "Я не говорила что у всех карточек один приоритет. Он разный. Но он должен быть у всех".

## Verdict lines

- spec 20261219-priority-required: fit_with_fixes -- the rule, its one judge and its edges are right; the fixes are spec edits before dispatch (L1 bytes, two test-fixture omissions, one untested state limit, two stale detector sentences).
- DoD 1, edges E1-E20: fit_with_fixes -- every edge is decided correctly against the code traced (I1-I6 hold); E16's "check names it" has no row (F3).
- DoD 2, forks Q1-Q8: fit -- every recommendation is sound; none is the owner's to decide; Q1 and Q6 change what her pane does and go to her as "decided myself" (F8).
- DoD 3, test rows B2: fit_with_fixes -- AT and BEYOND exist on kind, priority and creation limits; the live-state limit is tested only at `open` (F3); one duplicate and one weak row (F4); a helper the fixture default misses (F2).
- DoD 4, mechanism answers and axes: fit_with_fixes -- seven keys answered, axis 1 complete, words.py and journal.py n/a verified; the detector sentence of both rows becomes false once PR1 lands (F6).
- DoD 5, L1 byte budget: fit_with_fixes -- L1 as written adds 495 bytes (measured), the spec's fallback 391; headroom is 32. A 22-byte wording keeps the meaning; no raise is needed (F1).
- DoD 6, readers: fit -- README.md, register.tsx and the two skills change as claimed; nothing else live changes; three unchanged readers to add to the list (F10).
- tests (Q5): fit_with_fixes -- expected values come from the spec (B1.1 constants); a mutant narrowing the rule to `state == "open"` survives every row (F3); T16 duplicates test_worklist.py::test_discovery_is_not_a_blocker_or_a_release_mark after its update (F4).
- one road: fit -- every road (add, set, owner-set by --word and --by pane, repeat, check) calls `priority_gap`; the kind is read by the capability key `queue` (is_queued), no kind or state name in code; the pane reaches the store only through owner-set.
- factory node: n/a -- nothing writes `factory/`; `project differs:` / `free agent:` do not apply (RULES.md Universality covers factory nodes).
- VARIETY: fit -- an unknown kind is in the rule (strict), a non-bool `queue` is refused by rows_of_bytes, an unreadable rows file exits 2; no silent default, no hand-off: "cannot judge" gives the agent's best value and tells the Lead.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- the predicate `state not in CLOSED and is_queued` is a third copy of worklist.py::queue_rank's filter (also duplicate_numbers); the set door literal is written twice beside PRIORITY_FLAG (F9). Grepped: `is_queued\(` and `words.CLOSED` in worklist.py, serve.py, check_coverage.py.
- CODE QUALITY: fit -- priority_gap is 5 lines, nesting 1; the planned set_checks addition is 4 lines; no function crosses 60 lines or 3 levels.
- class completeness: siblings.md axis 1 walked (add, set, owner-set x2 roads, repeat, check, merge driver, reseal, both panes); store-writing siblings words.py and journal.py checked (no programmatic `worklist.py add` anywhere live: Grep below); skill siblings L2, L3 right; neighbours in the same artifacts: mechanisms row `ci:worklist` detector (F6), calibration.md's note under the table (F7), test helper rec_add (F2).
- probe: none -- plan gate, no new behaviour in a tree.

## Findings

F1. Spec section 4, L1 and L DoD -- blocks: no (node L cannot pass its own DoD as written; the fix is a spec edit). Measured: L1 replacing the bullet adds 495 bytes; the fallback "(W-576MQX)" pointer still adds 391; `rules_coordinator` = 56155 + 6022 = 62177, ceiling 62209, judge `value <= ceiling` (size_ratchet.py::judge_row). Shortest wording that keeps the meaning, +22 bytes (10 left), replacing only the second sentence of the bullet:
> Only what the owner alone knows goes to her as a decision: product and process risks, money, outward communications, business context and team agreements; agents set priorities (W-574MQX). (case: old rule 2074)

The rest of the spec's L1 already reaches agents elsewhere: importance and the P1-P3 scale in PRIORITY_RULE (every refusal and red line, B1.1), "hers wins" in agent_fields' existing refusal, "ask her only when the agent cannot judge" in PRIORITY_RULE's tail and in L2/L3. W-574MQX resolves to the words, W-575MQX refines it. Drop the fallback sentence; no raise and no owner question are needed. Expected rule_cuts line for L1, if it asks: `rule-reworded: "priorities, money" -- "agents set priorities"`.

F2. Spec section 3, B2 fixture -- blocks: no. `rec_add` (test_worklist.py, helper above test_merge_driver_host) calls `wl.main` through `put`, not through `cli`; the merge rows that use it (test_worklist.py rec_add callers: base row, both sides in the host row, the losses table, the stopped rows) all go to exit 2 after B1.3, which the spec reads as "a stop and a question". Name it: `rec_add` gains `"--priority", "P2"`. Also say the default detects an add as the title default does (`"add" in args[:3]`), so `box("--session", "s", "add", ...)` calls (the --doc row, the owner-ids table) get it too.

F3. Spec section 3, B2 table -- blocks: no. The live-state limit is tested only at `open`: T2, T4, T5, T7 are open cards; T19 is refused by hold_refused before set_checks runs (cmd_set order), T20 carries a priority. A mutant `rec["state"] != "open"` in priority_gap survives every row, and E16's first clause ("check names it") has no row. Add, before T11: `held-dead | check | 1 | red: {id}: R % ("task", "worklist.py set {id} --priority P1|P2|P3")`.

F4. Spec section 3, B2 table -- blocks: no. T16 duplicates the updated assertion of test_worklist.py::test_discovery_is_not_a_blocker_or_a_release_mark (`card["priority"]` the child's own value, never the origin's P1, E5): cut T16. T12 is weaker than T14 (a mutant naming the kind `milestone` passes T12, fails T14) and T3 already adds a milestone without priority: cut T12 first when over budget.

F5. Spec section 3, B2 fixture -- blocks: no. The P2 default also lands on the box's milestone adds (list headers, line, owner flags, queue order rows), so box milestones carry `priority` and `agent_source` that none of the 20 live milestones has. Skip the default for a kind whose box rows say `"queue": false` (read from the rows file, no kind name); T3 then needs no `noprio`.

F6. Spec section 3, B3 -- blocks: no. Both rows' detector keys keep "none -- no calibration row reads the work list"; PR1 reads the work list's history, so the sentence becomes false. Reword in both rows (`forge/tools/worklist.py`, `ci:worklist`): "none -- no calibration row reads the seal, schema or merge; ...; the priority rule: calibration row PR1". The leading `none` stays (size_ratchet.py::answered still counts the rest as a wish, no new gap). Origin text: "190 live queue cards given P1 44, P2 80, P3 66" overstates: 169 were given in 2e80440 (W-577MQX); write "169 given in commit 2e80440; 190 live queue cards carry P1 44, P2 80, P3 66".

F7. Spec section 4, L4 -- blocks: no. calibration.md's note under the table says "K15, K16 and K17 are new rows ... each names who catches non-compliance first": add PR1 to it, and PR1's last column names its first catcher (her moves in the pane, read by the Lead weekly). Optional: id K18, the form K15-K17 took; and a second reading for the failure PR1 cannot see when she does not look: the share of the window's agent priorities holding one value.

F8. Spec sections 1 and 7 -- blocks: no. "Все карточки" is read as live queue cards; write the premise with its carriers: W-577MQX (she accepted "the three closed cards get none") and serve.py::snapshot (skips `queue: false` kinds: milestones are not cards on her board). Q1 (her `none` refused on a live card) and Q6 (the `—` control gone) are technical under W-574MQX but change what her pane does: the Lead lists them as "decided myself". The chat line is no record (Grep 0 hits, control 1 hit, both re-run): the Lead records it with words.py if the spec is to cite it.

F9. Spec section 3, B1.7 and B1.8 -- blocks: no. Build both set doors from the constant (`"worklist.py set %s " % id + PRIORITY_FLAG`); one predicate helper shared with queue_rank and duplicate_numbers is the builder's to propose, not required.

F10. Spec section 6 -- blocks: no. Stale base: answered here: 2e80440 is an ancestor of origin/main 611c852e, and `git diff --stat 2e80440..611c852e` touches one journal file only, so `base is origin/main: yes` for every file the spec reads. Unchanged readers to add: forge/mods/.claude-plugin/marketplace.json ("the owner's priority and release controls" stays true without `—`), forge/mods/worklist/types/index.d.ts, forge/board/answers.py::print_view (prints the view's priority or `-`).

## Seam and class notes

- Edges traced on code: E6/E9 (set_checks runs before agent_fields; a reopen with `--priority P2` on a her-sourced closed card is refused by agent_fields, the right door); E7 (owner_checks gets `rows` from its one caller); E10/E11 (cmd_repeat writes `repeats` before any check today; B1.7 moves every check before the write, I2); E19 (record_problems has no priority line; test_worklist.py::test_record_problems_arms row `({}, [])` on GOOD, a live task with no priority, pins I5); E13 (I4: no gap without creation).
- E17: register.tsx reads `view --json [--release]`; visible_records keeps open, in_work, due held and, with --release, non-closed records: all live, so its `none` always refuses (B5 right). board.js's select serves serve.py::snapshot, which lists closed queue cards too: keeping its `none` option is right.
- Q7 re-measured 0; still needed: E7 lets her set `none` on a closed card, and a later reopen meets E11.

## Spot-checks

- Live store at HEAD: live queue 190 (P1 44, P2 80, P3 66, none 0); live milestones 20, none with priority; closed without priority 177; Q7 0; `owner_source.priority` on 3 records. Reproduced.
- Kinds: bug-factory, bug-forge, idea, task, question, build (no `queue` key: in the rule), milestone (`queue: false`).
- No tool adds a card: Grep `add --kind|add --topic|worklist\.py[^\n]{0,30} add\b` over live files: evidence SKILL, README.md, test strings in test_start_tools.py, worklist.py docstring (positive control: the README hit).
- Stem `priorit|приоритет` over .claude, forge/*.md, forge/board, forge/mods, hooks, AGENTS.md, CLAUDE.md, RULES.md: the two skills, BOOT.md `state:` line, COORDINATOR line 1 hit, board files, mods files (all answered).
- W-574MQX..W-577MQX scope forge (words.py check in L DoD holds).
- "78 tests" = 78 test functions (`grep -c '^def test_'`); 253 cases collected.

## Trail

- Read: the spec whole; worklist.py add, repeat, set, owner-set, view and check roads with their helpers (is_queued, queue_rank, change_field, field_value, agent_fields, add_checks, set_checks, owner_checks, hold_refused, record_problems, base_check, cmd_reseal); test_worklist.py fixture, rec_add/put, owner, list, discovery, arms and refusal rows; serve.py snapshot, change, owner_set; board.js select; register.tsx; owner-words W-574MQX..W-577MQX; mechanisms rows; siblings.md; calibration.md; budgets.json; size_ratchet.py answered, gaps, owed, judge_row; rule_cuts.py docstring; TESTING.md rules 4-5; README.md; both skill lines.
- `wc -c forge/COORDINATOR.md forge/BOOT.md` -> 56155, 6022. Byte deltas by python3 over the bullet's sentence: spec L1 495, fallback 391, F1 wording 22.
- `git log --oneline -3` -> 611c852e, e05cfe71, 2e80440d; `git merge-base --is-ancestor 2e80440 origin/main` -> ancestor; `git diff --stat 2e80440..611c852e` -> 1 file (a journal).
- `python -m pytest forge/tests/test_worklist.py -q` (control) -> `253 passed in 13.31s`.
- `git status --porcelain` at start: the shared journal file modified, the spec untracked (not mine; untouched).
