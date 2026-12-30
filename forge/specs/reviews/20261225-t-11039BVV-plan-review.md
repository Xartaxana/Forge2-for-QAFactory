# Plan review: a git hook's refusal goes to the session's own journal (L-650BVV)

critic: t-11039BVV, on forge/specs/20261225-git-hooks-journal-draft.md (section 10 rulings included).

plan: fit_with_fixes -- the direction and every prescribed edit hold when built; six text fixes, F1 and F2 before the builder starts.

Blocking count: 0. No name in the plan is missing from the code, apart from `journal` in test_hooks.py (F4).

How it was checked: steps 1 to 4 were applied word for word in a throwaway clone, T1 to T8 were written from the plan, and both were run
against the old tree and against nine variants with one edit left out or broken. The checkout was not touched.

## Findings

1. **F1, draft section 6, N1 step 1 against section 10 "Placement". Fix before the dispatch.** Step 1 says "beside `CLOSING`"; the
   ruling, about 170 lines later, says directly above `def states(`. A weaker builder who follows the step breaks the seam with
   t-11041BVV. Fix: in step 1 replace "beside `CLOSING`, add" with "directly above `def states(`, add"; under **Tests** add "T4, T5 and
   T6 go at the end of the retro tests, never near `test_journal_return_next_line`".
2. **F2, draft section 1 "Direction of error", E5 and the last `otherwise:` row. Fix before the dispatch.** "Any journal fault leaves
   exit 1 and the door line last" is false for a journal.py that hangs. `_io.journal` waits 30 s; the pre-push steps `remote` and
   `release` also have 30 s (`pre-push::STEP`), so the step is killed first. Measured: exit 1 stays, but the refusal's text is lost and the
   door becomes "the hook itself failed, not your change -- stop and tell the owner". The old tree does the same, so N1 does not cause
   it, but the plan promises the opposite. E5's own case, a held lock of 10 s, is right. Fix: in N1 step 5 (pre-push is already in
   owns) raise the timeouts of `remote` and `release` in `STEP` from 30 to 60. Journal's worst case is 45 s: three git calls of 5 s,
   then 30 s. E5 then ends: "The lock wait is 10 s and the whole journal call at most 45 s, under the shortest step timeout of 60 s".
   No test pins the two numbers.
3. **F3, draft section 6, DoD 6. Fix before merge.** `crap_ratchet.py --list` runs the whole `tests` row under coverage (its docstring,
   lines 8 to 11); here it passed 120 s and was stopped. CLAUDE.md keeps full sets on CI. Fix: drop it from DoD 6 and write "crap: read
   from the pull request's CI run". Complexity is no risk, see Spot-checks.
4. **F4, draft section 6, T8. Fix before merge.** `test_hooks.py` has no name `journal`; `journal.GIT_HOOKS` as written gives a
   NameError. Fix: "read both names through `hio.io.tool_module("journal")`".
5. **F5, draft section 7. Fix before merge.** The `forge/tools/journal.py` cost is re-measured, but the `forge/tools/retro.py` row, which
   the plan also edits, says 311 nonblank lines while the file has 662; `forge/hooks/_io.py` says 365 and has 379. Fix: add to the
   table "`forge/tools/retro.py` and `forge/hooks/_io.py`, cost: the nonblank line count, measured after the edit".
6. **F6, draft section 10, F2 ruling. Fix before merge.** It gives `journal not written: no session id` for an invalid id too. The real
   line is `journal not written: the session id must match [A-Za-z0-9_-]{1,128}`; E2 and T2 are right. Fix: "no line; stderr says
   `journal not written:` and the cause (`no session id`, or journal.py's own text for an invalid id)".

replacement texts: F1, F2, F3, F4, F5, F6 re-read; not re-read: none

## Edges

| edge | verdict | basis |
|---|---|---|
| E1 | right | T2 row; an empty string gives the same line |
| E2 | right | T2 row; no file, door last (text of the ruling: F6) |
| E3 | right | T2 row 1: the file is created |
| E4 | right | T3, and a real `git commit` through `core.hooksPath` in a linked worktree: main's `s1.jsonl` changed, no journal in the worktree |
| E5 | right for a held lock and an unwritable file, wrong for a hang | T2 rows 4 and 5; F2 |
| E6 | right | `check` on all 19 retro files, `missing` and `sum`: identical before and after |
| E7 | right | T4 |
| E8 | right | T6 rows 1 and 2 |
| E9 | right | T6 row 3 |
| E10 | right | both hooks call only `refuse_git` |
| E11 | right | T4, byte form unchanged |
| E12 | right | T4, the `s0` line is not counted |
| E13 | right | T7; red on the old tree |
| E14 | right | T7 |
| E15 | right | T8, once F4 is applied |

## Questions of the dispatch

goal: fit -- a refusal leaves only the session's own file dirty. T1 is red on the old tree and green on the new one.
F5 residual: fit, not larger than stated -- the state is ordinary (28 of 34 journal files have more than one commit on main), but the
block is narrower than the draft says. Measured: with the own file dirty and main holding the version HEAD already has, the merge passes;
it aborts only when main has a newer version of that file. Every other line of that session does the same.
counts: fit -- no double count, no lost count, no old check turned red. Seven retro files are already red on the base, for the same
reason after the change, so DoD 4 must compare before and after, as it does, and not ask for green.
session_start: fit -- an ended session stays ended. A file with one refusal and one torn line makes neighbours `unknown`; the same file
without the refusal does that today, so nothing is lost.
verdict and door: fit_with_fixes -- F2.
linked worktree: fit -- E4.
code as written: fit_with_fixes -- F4 only.

## Verdict lines

tests: fit_with_fixes -- each of the five breakages has a red row (table below). T5 is a guard: green on the old tree, red when the window's end
is ignored, where T4 is red too, so it is the first to cut if the budget is short.
one road: fit -- one function, both hooks, no harness name read.
factory node: fit -- not a factory node, nothing under `factory/` changes.
otherwise: fit_with_fixes -- tried: id absent, empty, invalid, naming a folder; journal busy; journal hanging (F2); a third hook (stays under `refuse:`, T8 red).
VARIETY: fit -- an unknown session blocks nothing and is said on stderr; no person is handed work.
readers: fit -- own search for `git-hooks`, `refuse (git hooks)`, `"refuse"` and `session_end` found no reader the table lacks.
forks: fit -- F1 to F5 agree with the evidence; retro 5666bce8 says its 8 are "together with the neighbours".
DUPLICATION AND CONSISTENCY: fit -- one predicate, `git_refusal`, for both readers. None found: grep of comparisons on `by` and of the quoted hook names over the .py files of forge/hooks, forge/tools, forge/board and measure/tools; positive control: worklist.py and calibration.py read `by` for other ends.
CODE QUALITY: fit -- no function over 60 lines; highest complexity after the change 17 (`render`), limit 20; `neighbours` stays at 19.
ratchets: fit -- size, lint and clone exit 0 on the built plan; no row raised. The suppress ratchet went red on a `noqa` in my own T7, so the builder writes T7 with none.
class completeness: walked -- both hooks, main and linked tree, legacy present, absent and unreadable, session absent, invalid and new; neighbours `missing`, `sum`, `check`, `nb_parts`, `calibration.py`.
probe: none -- plan gate, no code of the task exists; the variants below are separate copies of the throwaway clone, not mutants of a builder's tree.

## Spot-checks

| edit left out or broken | red rows |
|---|---|
| none | 0 of 14 |
| `place` branch | T4, T6 rows 1, 2 |
| `render` condition as today | T6 rows 1, 2 |
| `render` without the `unknown` part | T6 row 3 |
| `cmd_sum` line kept | T6 row 3 |
| `git_from_file` without the delete | T6 rows 1, 2 |
| `judged_here` without `absent` | T6 row 2 |
| `missing_list` condition | T7 |
| `nb_parts` filter | T7 |
| window end ignored | T4, T5 |

- Old tree: 11 of the 14 rows red. Green there: T2 row 5, T5, T6 row 3. T8 is red there for lack of the tuple.
- Premise "all 67 git refusals are in one file": 62 pre-push and 5 pre-commit in `git-hooks.jsonl`; the positive control, 249 other refuse lines in session files, all by `foreign_write` or `budget`.
- Premise "only two existing tests change": five test files, 751 passed, 2 failed: `test_pre_push_range`, `test_pre_commit_judges_git_index_file`.
- Stale base: origin/main is 1a9a0474, the draft's base 10403a39; the files between them touch nothing in N1's owns. t-11041BVV edits journal.py and is not on main yet.
- Not checked: Windows, the PowerShell tool, CI.

## Trail

Read: the draft whole; `_io.py`, `retro.py` whole; `journal.py` load, lock, `session_id`, `write`; `session_start.py` `neighbours`, `nb_parts`,
`write_session_env`; `calibration.py::Window`; both git hooks in part; the fixtures of the three test files; four rows of `mechanisms.json`; L-650BVV.

Commands, in the scratch folder t-11039BVV-2 (clones `c` = plan applied, `old` = HEAD 37662680):

- `retro.py check` over `logs/retro/*.md`, `missing`, `sum --since 2026-11-20`, `diff` of old and new: `SAME`
- `pytest test_hooks test_token_tools test_start_tools test_irreversible test_calibration`: `2 failed, 751 passed in 95.83s`
- the 14 new rows: new `14 passed, 721 deselected`; old `11 failed, 3 passed`
- hung journal.py, a push refused by `remote`, both trees: exit 1 after 30.1 s, `remote did not run: ... timed out after 30 seconds`, `door: the hook itself failed, ...`
- merge with a dirty own file: main not newer, merged; main newer, `Please commit your changes or stash them before you merge. Aborting`
