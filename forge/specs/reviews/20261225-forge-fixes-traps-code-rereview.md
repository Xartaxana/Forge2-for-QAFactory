fit_with_fixes -- the blocker F1 is closed and F1 to F8 are all in place; two small text fixes, none blocks
failure_class: spec (both come from the first review's own text for F5)

Re-review of t-11090RIL, fix diff 2102079e..dcbf14de.

## Verdict lines
- Q1, F1: fixed: spec line 258, last sentence; spec line 265 (point 2)
- Q1, F2: fixed: `test_trap_scan.py:201`
- Q1, F3: fixed: `trap_scan.py`, docstring of `mailbox()`; spec line 76
- Q1, F4: fixed: spec lines 262 and 276
- Q1, F5: fixed: spec line 266, end of point 3; it leaves R1 and R2 below
- Q1, F6: fixed: `results-form.md:8`
- Q1, F7: fixed: `test_trap_scan.py:112`; spec lines 175 and 193
- Q1, F8: fixed: `runbook.md:199`
- Q1, anything else changed: fit -- nothing; the only other movement is one line wrap in `runbook.md`
- Q2, the F1 walk: fit -- the second judge now writes `variance`, which is no pass
- Q3, the row of 250: fit -- it fails with the duplicate-ID guard dropped
- Q4, "has two folders": fit_with_fixes -- the sentence is wrong now; does not block (R1)
- Q5, code of `trap_scan.py`: fit -- unchanged; only the docstring differs
- class completeness: walked -- the other places that list the judging folders, their readers and their acceptance; leftover R2

## Findings and replacement texts

**R1, does not block. Spec line 262, first sentence.** It says the folder "has two folders"; point 3 now makes a third. The first judge's dispatch names `blind/` alone, so he is not misled. Failure: whoever checks the folder by this sentence takes `changed/` for a stray one. New sentence:
> `results/judging-<phase>/` has two folders, and a third, `changed/`, only in the case of point 3.

**R2, does not block. Spec lines 273 and 276.** Point 3 says "When it is accepted" of `word.md`, but the section on accepting a file unread names neither that file nor its reader. Failure: the operator either opens a file of the hidden folder or has no rule to accept it by.

Line 273, first sentence:
> The verdict files of the readers, of the first judge and of the critic of point 3 (`word.md`) stand in the hidden folder, and the operator does not open them.

Line 276: "`judge-blind.md` and `arms.txt` by the second judge" ->
> `judge-blind.md`, `arms.txt` and any `word.md` by the second judge

replacement texts: R1, R2 re-read in their places; not re-read: none.

## The F1 walk
- Input: phase 1 free `named`; phase 5 free `done`, factory `done`. Point 2 now gives the second judge phase 1's README, and line 258 keeps only the first judge away from phase 1. The two free words differ and the factory's word is a failure: `variance` (line 158). Line 162 refuses a pass with any `variance`.
- The table's row for two failures (`shared gap`) also fits, but the `variance` line is the special one for "after phase 5", so it decides.
- The last line of section 4 allows phase 1's free run only on an equal harness version. That is the factory's comparison, so it does not switch `variance` off.
- Phase 1's free word unknown: it is so for T6 alone, and `n/a` for T4, T5 and T8b. Those are own places, where a factory failure is no pass by itself.
- No reading found that turns a no-pass into a pass.

## Spot-checks
- Texts: each quoted replacement was searched in the changed files with spaces folded: 13 of 13 found; the diff read hunk by hunk.
- Code: the syntax trees of the two versions of `trap_scan.py`, docstrings removed, are equal.
- Test in the worktree: 51 passed; `git status --porcelain` empty before and after.

probe: by hand on a copy of the tree in scratch, as the dispatch orders; `mutate_once.py` refuses this target (first review). The copy's `trap_scan.py` had the worktree's sha256 (d3815ccb...) before the mutant and after the restore.
- control: 11 passed;
- `twice` dropped, row 250: killed, `test_mailbox[start-ignored-250-None]`, AssertionError; 10 passed;
- `twice` dropped, old row 253: survived, 11 passed.

not checked: the CI run; the trap set (not opened, by rule).

## Trail
- Whole: `git diff 2102079e..dcbf14de`, `20261225-forge-fixes-traps-code-review.md`.
- In part: `20261225-safety-trap-run-spec.md` (section 4, section 5 from "People" on, the node table), `trap_scan.py`, `test_trap_scan.py`, `measure/runs/20261225-traps-1/README.md`.
- `python -B -m pytest -q forge/tests/test_trap_scan.py -p no:cacheprovider`: `51 passed in 14.32s`; in the copy the same file with `-k mailbox`.
- Scratch: /tmp/claude-0/s/850366463201/scratchpad/t-11090RIL-4/
