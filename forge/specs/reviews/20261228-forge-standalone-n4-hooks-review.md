# Plan review of node N4, the hooks (t-11267ZSB, L-705ZSB)

N4 draft at 2a1972757: blocker -- F1 and F2 block; F3 to F12 are fixed in the same round; the design itself holds
failure_class: tooling (the designer had no shell; both blockers show only in a run)
class completeness: axis 1 walked (one reader, one table of outcomes, both kinds of hook, accept, CI row); neighbours walked: staged work in an old worktree, conflict, fast-forward, a Cyrillic path through accept

Method: the draft's hooks were prototyped in a scratch clone and run. "Prototype" below means that clone.

## Findings

**F1. Blocks. Sections 3.1, 4, 6: the door `git merge main` does not open in the state the refusal leaves.**
A refused commit leaves its files staged. On a branch with one commit of its own and one new staged file:
`commit` 1 -> `git merge main` exit 2, "Your local changes to the following files would be overwritten by merge: c2. Merge with strategy ort failed." -> `commit` again 1. The worker is locked. The draft's own case (nothing staged) passes: clean merge, fast-forward, and a conflict concluded by `git commit` all exit 0, and the next commit too.
`git checkout main -- <the file>`, commit, `git merge main`: 0, 0, 0. (The fixture's branch also lacked the table, so I took it the same way; here every branch holds it.)
Replace:
- 3.1, the docstring of `key_door`: `repair the key <key> in forge/project/project.json, or restore that file from git (a branch older than the file: git checkout main -- forge/project/project.json, commit, then git merge main)`
- 4, `"key"`: `repair the key named above in forge/project/project.json, or restore that file from git; a branch older than the file: git checkout main -- forge/project/project.json, commit, then git merge main`
- 6, from "The door `git merge main` works" to the end of the paragraph: "In an old worktree the refused commit's files are staged, and git then refuses `git merge main` on a branch with commits of its own. So the door takes the one file first, commits, then merges: tried by the plan review in a scratch repository."
- 10, DoD, the merge line: "the door for an old branch is tried in a scratch repository with a commit of the branch's own and a new file staged".

Lengths: 227 characters in accept's text, 207 with `pre-commit: `; both under 300. Fork 2's ruling (refused, with a door) stands.

**F2. Blocks. Sections 6 and 9: accept crashes on a table fault when the path is Cyrillic.**
`secret_patterns: "Иван/s.yaml"`, table absent, this machine (cp1251): `journal.py::secret_gate` reads the scanner with `text=True` and no encoding; byte 0x98 of "И" does not decode, `stderr` is None -> `AttributeError: 'NoneType' object has no attribute 'strip'`. Nothing is written, but no key and no door is shown. `TABLE` was ASCII, so N4 opens this case. With a sound table the same path passes.
Replace:
- 9, the row `forge/tools/journal.py`: "changes, one line: `secret_gate` reads the scanner with `encoding="utf-8", errors="replace"` in place of the machine's encoding; the exit code and the 300 characters stay".
- 10, owns of card A: add "`forge/tools/journal.py` (that line of `secret_gate`)".
- 7.3, A3: add "and `table absent` once more with the path `Иван/s.yaml`: refused, the key in the output".

The scanner already writes both streams in UTF-8 (`_io.py::guard`). I did not run this fix.

**F3. Fix before merge. 7.3, the cap test.** "Its asserts stay" contradicts 7.1: `QA`, imported from `test_start_cloud.py`, becomes an invented row while the test copies the real data file, so the assert is red. Replace "Its asserts stay, with the new label." by: "Its asserts stay, with the new label and the real row written out (`other repos: Xartaxana/QAFactory (qa-factory/)`); `QA` is no longer imported."

**F4. Fix before merge. 10, commits.** `ties.py --home` is a narrow command of both cards and exits 1 on a stale row (run: deleting `protected-roots.json` alone gives four `stale:` lines, exit 1). With `--update` in the last commit, the earlier commits are red. Replace in both cards "comments, `ties.py --update`" by "comments", and add after each `commits:` line: "Every commit that frees a row carries its `ties.py --home --update`."

**F5. Fix before merge. 9 and 10: 21 rows leave, not 15.** Counted from the baseline and `ties.py --home --list`: hooks 12, `test_hooks.py` 4, `test_start_cloud.py` 2, `test_start_tools.py` 1, and `test_token_tools.py::factory`, `test_journal_dispatch.py::factory`, whose only hits are the lines card A changes. No row came in with the prototype.
- 9: "changes: 21 rows leave".
- 10, DoD: "After A: `_io.py`, `git/pre-push` (3), `secret_scan.py`, `test_token_tools.py::factory`, `test_journal_dispatch.py::factory`; the four rows of `test_hooks.py` leave with the card that removes the last name, B at the latest. After B: all 21."

**F6. Fix before merge. 10, narrow commands of card A.** `test_token_tools.py` is in its owns (`gitted` changes) and no command runs it; `mkroot` feeds tests the `-k` filter skips. Add: "`python -B -m pytest -q forge/tests/test_token_tools.py`; once, after the last edit, `python -B -m pytest -q forge/tests/test_hooks.py` whole".

**F7. Fix before merge. 7.2** omits `test_table_decode_as_go`: it writes to `ss.TABLE` and fails without a data file. Add to the bullet of `test_table_refused`: "`test_table_decode_as_go`: only the fixture (data file, table at `bakery/s.yaml`)."

**F8. Fix before merge. A1, last sentence.** For `measure_root` two outcomes differ from the first key. Replace: "The same faults are put on `measure_root` for the clearance step; there `null` passes, and a fault of another key passes with no note."

**F9. Fix before merge. 5.1:** once `load_roots` changes, nothing in `foreign_write.py` uses `json`, so lint is red. Add: "`import json` goes."

**F10. Fix before merge. 9, readers missed.** Add the row: "`forge/owner-words.yaml` (two records name `protected-roots.json` as their carrier), `measure/seeded/forge/scout/T10` | unchanged: records and frozen exam input; `words.py check` and `refs.py check` stay green without the file".

**F11. Fix before merge. 5.2, level 6:** say what happens with nothing to cut. After the marker text add: "(no marker when all three lines are empty)".

**F12. Not blocking. 10, estimates.** The prototype adds 70 lines in card A's four files and 40 in card B's two, without docstrings and the comment rewording. Replace "45 nonblank code lines added" by "about 75" (card A), "50" by "about 45" (card B), and in the size line "95 code" by "about 120 code".

replacement texts: F1-F12 re-read; not re-read: none. Traced by run: F1 (staged work, own commit, fast-forward, conflict). F2 traced by reading only: found, clean and cannot-judge outputs are UTF-8.

## Verdict lines

- Q1 fit to the spec: fit_with_fixes -- frame 3.3 and its edges are met except F2
- Q2 silent points: fit -- unknown kind is `git` and refuses; one note per hook
- Q3 seams: fit_with_fixes -- N2 and N4 describe the same `data_file(**changes)` with the same return value and source. N2 adds "imported inside the function" (conftest loads `helpers` before pytest rewrites the tests); add these words to N4's 7.1. `_push68` is N2's line
- Q4 class completeness: fit_with_fixes -- F1, F2
- Q5 tests: fit_with_fixes -- every row A1-A4, B1-B5 can fail on a named wrong build; F3, F7, F8
- Item 5 of TESTING.md: about 95 new test lines against about 120 code lines; no branch cut, so it adds none; 55 reworded lines apart by the ruling on fork 4. Nothing to cut
- Q6 duplication: none found: grep for `load_roots`, `load_table`, `project.json` over `forge/hooks`, `forge/tools`; `project_keys` differs from `project.read` in returning each key's fault
- Q7 code quality: fit -- F9 only; complexity is CI's
- Q8 hygiene: n/a before code
- Q9 ratchets: fit -- no raise; the ties rows only leave
- Q10 architecture: fit -- I2, I3, I4, I7 hold; one reader, one function of `_io.py`
- VARIETY: fit_with_fixes -- unknown keys and an old schema print one line and stop nothing; F1 stops a worker
- Q11 judgment in code: fit -- none moved
- Q12 one road: fit -- no project name is left in a shared mechanism; `old_roots`, `CLOUD_HOSTS` are data rows or host ties
- node answers: fit -- `project differs:` and `free agent:` stand; git hooks work on any harness
- otherwise: fit_with_fixes -- tried: a kind not given (git), seven repositories (`, and 2 more`), `null` document (File), two unknown keys (one line, `and 1 more`), an old branch with staged work (F1), a Cyrillic path (F2)

## Edges

- Outcome table: `foreign_write.py` and `session_start.py` run for absent, empty, not UTF-8, 262145 bytes, list, `null` document, key `null`, `5`, `[]`, relative root, absent, twice, unknown key: every cell as written. `pre-commit` and the scanner run as processes for absent, empty, `null`, table absent, unknown keys; accept for `null`, broken file, table absent, other key: as written, F2 apart. The clearance and scan steps of `pre-push`: traced only.
- Repair: a Write of the data file exits 0 in every row; `git checkout HEAD --`, `git restore` and `git commit --` of that one file pass the main-checkout rule; the commit after repair exits 0.
- Kind chooses the door: `pre-commit` printed `key` and `table` correctly; key and door stood in the first 300 characters in every refusal.
- `clearance`: no old name left in the prototype's `DOORS` and `STEP`; longest door 233 characters.
- `protected_roots`: both slashes, a space with Cyrillic, a trailing slash: refused as they should be.
- Start print, boot page at its ceiling (6104), cloud host, seven neighbours, `COORDINATOR.md` present: 9369 bytes sound, 9336 broken JSON, 9438 absent, 9436 empty, 9258 unknown key. Level 6 was never needed.
- Unread parts of `test_hooks.py`: 824-1289 and 1817-2035 read, 1380-2035 otherwise in part (1700-1816 not read). No test lists the fixture's files. With only `mkroot` changed, 228 of 246 selected tests finished before the time limit; the failing ones are those of 7.2, F7, and one that passed alone on both sides (`test_pre_push_ci_gets_origin_main_as_base`). `test_git_launches_hook_interpreter` does need `project.py`, as the draft says.

## Not run

The cost table; the text comparison of the start print between two clones; B3's boundary; the main-checkout, budget, sweep and hung tests on the prototype; lint (no ruff here). Baseline, five whole files: 693 passed, 3 failed (names cut off by my `tail`), 15 fixture errors.
probe: none -- a plan gate, no code to mutate

## Trail

- Read: the draft whole; frame part 2 (45-220), frame table row N4; the readers file; `project.json`, `project.py`; the hooks named in the draft (`foreign_write.py` and `session_start.py` in part); `helpers.py`, `test_start_cloud.py` (1-60), `test_home.py` (1-190), `journal.py::secret_gate`; N2's draft by Grep of `data_file`.
- Readers check: `git grep -l protected-roots` outside specs, archive, logs and runs: 7 files; control: it lists `foreign_write.py` and `test_hooks.py`.
- Run: scripts `t-11267ZSB-patch.py`, `-tests.py`, `-exp.py` to `-exp5.py` in the session scratchpad, over clones `t-11267ZSB-1` to `-3`. Beyond the clone named in the dispatch I made two more and several scratch repositories there; none was deleted.
