task: t-9743 (critic) -- code review of branch w/t-9741 (worktree /home/user/wt-t-9741), diff bd4c2ae0...935510cd, against node N5 of forge/specs/20261208-parallel-sessions-ids-draft.md and its section 1 invariants.

## Verdict lines

- N5 item 1 (TID tagged, ids_in largest number, collisions whole ids): fit -- `journal.TID` gains `(?:[A-Z]{3})?`; `ids_in` reads group 1 (digits) through `findall`, so a tagged id gives its number; `collisions` keys on `o["task"]` whole (unchanged, already whole-id). Rows: test_issue_tagged_ids_in_and_clone_ids, test_issue_tagged_collision_is_two_issued_lines_of_one_whole_id.
- N5 item 2 (clone_ids review-name parse; seed grep `t-[0-9]+` stays): fit_with_fixes -- the parse takes the tag; the seed grep is unchanged. Fix F3 (the tag text is copied a third time).
- N5 item 3 (issue(root, seed_from, loaded, session) -> t-<n><tag>; prepared passes the session): fit_with_fixes -- both returns of `issue` append `tag_of(session_id(session))`. `prepared` passes `a.session` and `issue` calls `session_id` itself. The spec's letter was `journal.session_id(a.session)` at the caller. The result is the same: `session_id` is idempotent on a valid id and falls back to FORGE_SESSION the same way. The door also refuses by itself, which is the safer of the two. The seed-path return is untested for its tag: F1.
- N5 item 4 (dispatch_line TASK a byte copy, pin kept): fit -- the two texts are identical in the diff, and test_task_is_the_issuers_id_pattern passed in my run (28 passed). `plan` returns `t.group(0)`, so the hook writes the whole tagged id (test_a_tagged_id_launches).
- N5 edges: fit -- plain ids stay valid (`ids_in("... t-5 ... t-3")`, the collisions row with `t-9`). `w/t-9XYZ-x` and review names `t-700KQZ-*` are read. A tagged clash goes through the unchanged `show_open -> collisions` (unit row only; the builder says so: `journal.py open` was not run end to end on a tagged clash).
- issue callers (session argument, refuses without one): fit -- the one product caller is `dispatch.py::prepared` (it passes `a.session`). The four test calls in test_token_tools.py pass `"s1"`, `sess` or `None` (expected to be refused). Search below, with its control.
- tests: fit_with_fixes -- F1 and F2 (rewrites that drop a check) and F4 (a copy of a helper). The spec's named rows are all present and green.
- rewrites of pinned plain ids follow N5 and drop no other check: blocker -- two rewrites drop a check (F1, F2). The flow, demotes, worktree and clone-source rewrites keep every check (regex `t-9[A-Z]{3}`, `want + J.tag_of("s1")`).
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F3 (tag text three times in journal.py), F4 (test_dispatch_line.py::launch copied). `issue` formats `"t-%d%s"` beside `next_id`'s `"%s-%d%s"`. Reusing `next_id` is not possible: it takes the max over an id list filtered by `id_form` (t at `[1-9]`), while `issue` takes it from raw-text scans and the seed. The spec says "n as now", so this is not a finding.
- CODE QUALITY: fit -- no function over 60 lines or 3 nesting levels was added; no dead branch; no unread result.
- one road: fit -- every t- issue goes through `tag_of(session_id(session))`, the same road as N1's `next_id` for W/D/L. There is no branch on a host, project or language. No exclusion stays, so no allow row is named.
- factory node: n/a -- a forge node; nothing under `factory/` is touched.
- architecture: fit_with_fixes -- the diff touches I1 (plain ids stay readable: TID, the review-name parse), I3 (one greppable form) and I5 (a clash between issued ids is printed by open). The commit names I3 and I5 but not I1: F5, not blocking. Producer to reader, both ways: `issue` writes `task` plus `issued: true`; `collisions` and `open_tasks` read `task` whole; the hook's `TASK.group(0)` feeds `journal.py --event dispatch`, which refuses an unprepared id. Positive control: the collision row of one tagged id in two files gives one line; with other tags it gives none.
- VARIETY: fit -- with no session, the door refuses (the spec's "an issuer that errs refuses"). `dispatch.py::prepared` already refused that case through `journal.session_id(a.session)` in its checks, so no stage newly stops. There is no silent default.
- seams: fit -- the dispatch.py change is one argument. The journal.py edits stay inside TID, `clone_ids` and `issue`. N1's `id_form`, `tag_of`, `idnum` and `next_id` are not touched.
- ratchets: no row added or raised (6 files, none a ratchet table). Branch CI not read: w/t-9741 has no remote branch (`git branch -r | grep -c t-9741` -> 0).
- hygiene: LF before and LF after in all 6 files (CR count 0 at bd4c2ae and 935510c); no Cyrillic in the commit message.
- class completeness: walked the siblings line. TID/TASK byte copies: done and pinned. clone_ids: done. collisions: whole already. N1's id_form: stays. Readers of the t- form (Grep below): 6 hits in journal.py and dispatch_line.py only. Every `w/`+task and `refs/heads/w/`+task builder (dispatch.py, journal.py) uses the whole task. Residual F6 is against the spec.
- overall: blocker -- 4 blocking findings (F1, F2, F3, F4), all small fixes inside N5's owns; failure_class: capability.

## Findings

F1 (blocks; test_token_tools.py::test_journal_first_issue, its parametrize rows and the `again` assert). The rewrite turned `'"task": "t-71"'` into `'"task": "t-71'` and dropped the closing quote, and the same for t-91 and t-82. Input: on journal.py::issue's seed-path return (`return "t-%d%s" % (m + 1, tag), {... "seed": ...}`), drop `tag`. Wrong output: `dispatch.py new --seed-from <d>` issues plain `t-71` on a first issue. That untagged id is exactly what I5 and the edge "never issues untagged" forbid, and every row stays green. No other row reaches the seed path: test_dispatch_paths.py::fresh asserts no task text, and the issue_tagged rows all carry an `issued` line. The mutant survives by trace (no probe runner, see probe line). Fix: expect `'"task": "t-71%s"' % tag_of("s1")` (BASE's session), closing quote kept; the same for the `again` assert.

F2 (blocks; test_token_tools.py::test_journal_odd_files, the `.lock` and no-event rows). `["t-9@k"]` became `["@k"]`. The row no longer checks which id the issue after a stale lock or an eventless line produced. Input: an issue that skipped the seed's t-8 and wrote `t-1KQZ@k`, or wrote plain `t-9@k`. Wrong output: both pass `"@k" in out`. Fix: `"t-9" + J.tag_of("k") + "@k"`, built in the body or as a module constant.

F3 (blocks: a code-quality finding is fixed before merge; journal.py TID and `clone_ids`). The tag text `[A-Z]{3}` is written three times in journal.py: `TAG_RE`, `TID` and the inline `re.match(r"t-(\d+)(?:[A-Z]{3})?-", n)`. N1 does (the ONE grammar, "none keeps its own id regex") and N5 ("TID ... on N1's grammar") make `TAG_RE` the one copy. Failure scenario: changing the tag width in `TAG_RE` leaves issue and the review parse on 3 letters, and no row notices (the pin compares TID with TASK, not with TAG_RE). Fix: build TID and the review-name regex from `TAG_RE.pattern`, with TID defined after TAG_RE. The pattern string stays byte-equal to `dispatch_line.TASK`, so the pin still holds.

F4 (blocks: copy-paste; test_dispatch_line.py::test_a_tagged_id_launches). The body repeats test_dispatch_line.py::launch line for line (makedirs, copy journal.py, the prep line, the subprocess) and changes only the task. Fix: give `launch` the prepared task as a parameter (default `"t-2109"`) and call it from the new row. That is one world helper, not two.

F5 (does not block; the commit message). It names "AR I3, I5" but the diff also touches I1 (TID and the review-name parse must keep reading plain ids). Name I1 in the fix-round commit.

F6 (does not block; against the spec, owner: the Lead). N5 fixes TID as `t-(\d+)(?:[A-Z]{3})?` with no right-hand guard, and the builder followed the letter. A malformed tag is read as another id. Input: the hook description `builder: t-9KQ x` gives `t-9`; `t-9KQZW` gives `t-9KQZ`. Wrong output: a launch line for plain t-9 if t-9 is a prepared legacy id. Otherwise `journal.py` refuses with "never prepared", which hides the typo. Proposed: `(?![A-Za-z0-9])` after the optional tag in both copies (`t-9KQZ-plan` still matches), as a node of the designer tier with an id. The decision is the Lead's.

## Seam and class notes

- `issue` computes the tag before the unreadable-journal refusal. Either refusal writes nothing, so the order is harmless.
- `TID`'s tag group is equivalent for `ids_in` (`findall` returns group 1 either way). Only the pin row makes it load-bearing, which is correct for the hook.
- Analogs outside the owns: none found.

## Spot-checks

- Callers of `issue`: Grep `\.issue(` over the repo (*.py) -> dispatch.py (1) and test_token_tools.py (4). Control: the same pattern hits the def's known callers, so the tool fires.
- Readers of the t- form: Grep `t-(\\d|t-\\d|w/t-|TID\b|t-\[0-9|startswith(.t-.)` over forge/tools, forge/hooks, forge/board, measure/tools, .github, .claude -> 6 hits (journal.py 4, dispatch_line.py 2). That is the spec's count, and the patterns' own lines are the control.
- Other test files pinning an issued plain id: Grep `task: t-[0-9]|"task": "t-N"|C:/wt/t-|by t-N (open)|t-N@s` outside test_token_tools.py -> only fixture ids (held by t-2/t-3, prepared t-2109), no issued output. Control: the same pattern gives 13 hits in test_token_tools.py. test_dispatch_paths.py ran in full: 97 passed.
- Builder claim "ids_in returns the largest numeric part; collisions compares whole ids": true, read in `ids_in` and `collisions`. collisions was already whole before the diff.

probe: none -- forge 2 has no mutation runner that takes `--root` (forge/tools lists band, carry, ci, clone_ratchet, crap_ratchet, dispatch, journal, lint_ratchet, ratchets, refs, retro, rule_cuts, size_ratchet, snapshot, trim, universality, words, worklist; Grep `mutat` over forge/tools -> 0). My rules forbid a copy, edit or restore by hand, so no scratch copy was mutated. The F1 mutant is stated by trace.

## Trail

- Read: draft section 1 and N5. Read the diff of journal.py, dispatch.py, dispatch_line.py, test_dispatch_line.py, test_dispatch_paths.py and test_token_tools.py. Read journal.py `ids_in`, `session_id`, `id_form`, `tag_of`, `idnum`, `next_id`, `issue`, `collisions` and `show_open`; dispatch_line.py `plan` and `main`; test_token_tools.py `seeded`, `BASE` and test_journal_first_issue; test_dispatch_line.py `launch`; test_dispatch_paths.py `fresh`.
- Worktree `git status --porcelain`: empty. Head 935510c.
- DoD of N5, run in /home/user/wt-t-9741 with FORGE_SESSION=t9743-critic and -p no:cacheprovider: `3 passed, 248 deselected` (token_tools -k issue_tagged); `1 passed, 96 deselected` (dispatch_paths -k tagged); `28 passed` (dispatch_line); `refs: green`, exit 0.
- Control on the rewritten rows: `pytest forge/tests/test_token_tools.py -k "odd_files or prepare_then or demotes or worktree_builder or first_issue or clone_sources or unreadable_source"` -> `25 passed, 226 deselected`. test_dispatch_paths.py in full -> `97 passed`.
