# Re-review t-9158, fix round 1: the arm tree without the stand (L-74)

Reviewed: `git diff 3e7de02..c788177` (3 files, +5 -3) against forge/specs/reviews/t-9158-arm-tree-without-stand.md, findings 1 to 3. Worktree at c788177, status clean.

verdict: fit (0 blocking findings)

## Findings of the first verdict

1. closed -- forge/tests/test_seeded.py: the f2 dict of the `world` fixture gains exactly `"measure/tools/t.py": b"s", "forge/tests/test_seeded.py": b"s", "forge/tests/fixtures/h.py": b"s"` (one line re-wrapped to close the dict); nothing else in the file moved. Probe on my copy (scratchpad/t-9158-2/copy, the c788177 test file byte-equal by cmp, never the worktree): control with the branch tuple `-k tree` -> `6 passed, 133 deselected in 4.60s`; ALWAYS reverted to the three old paths -> `assert ['measure/too...sts/fixtures'] == []` x3, `3 failed, 3 passed, 133 deselected in 4.74s`. The three failures are test_tree_per_arm's rows, and the other three `tree` rows pass both ways. In the worktree: `6 passed, 133 deselected in 4.69s`.
2. closed -- measure/seeded/forge/scout/T5/key.yaml: only ` or 23 + 9` left the T5-2 catch (diff of one line, every other byte equal); `seeded.load_key('.', 'scout', 'T5')` -> `T5 loads, items ['T5-1', 'T5-2', 'T5-3']`.
3. closed (the Lead's decision: a stated residual) -- measure/seeded/EXAMS.md: the sentence sits in the "No pointer to the key" bullet, right after the list of dropped paths, and names W-186, W-188, W-195, COORDINATOR.md (the exam-runner line) and calibration.md, which are the carriers the first review found. It holds no `file:line` reference (regex over the added line: `[]`) and no Cyrillic (`cyrillic 0`, control `latin True` over the whole commit). It claims "no item, key, canary or judge", which is what the edge-6 grep of the first review showed. A wording note that does not block: W-188 and W-195 carry the word "exam", not "old text against new". The sentence's parenthesis lists them as carriers of the whole clause, which stays true of the set taken together.

## New findings

none

## Other edges

- Nothing outside the three files moved: `git diff 3e7de02..c788177 --stat` -> 3 files. `git diff --quiet 7dfa101 c788177 -- measure/tools/seeded.py` -> equal.
- probe: 1 mutant run on a copy beside an unmutated control (finding 1).

## Trail

- `git diff 3e7de02..c788177` read whole; scratchpad/t-9158-2/revert_tuple.py used for the mutant; scratchpad/t-9158-2/fix.diff (git show c788177) scanned for Cyrillic and line references.
- The whole test_seeded.py is the Lead's at acceptance (dispatch); only `-k tree` ran here.
