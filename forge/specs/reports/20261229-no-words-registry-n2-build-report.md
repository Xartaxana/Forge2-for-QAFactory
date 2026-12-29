# Node N2: code, hooks and test data cite no record (t-11507ZSB)

Head `137059de6e383683941352889987075a7cbe3ab2`, branch `w/t-11507ZSB`, not pushed. 17 files, 40 lines in, 40 out.

## Dispatch check
1. Claim "test_raises[14-13-...] is red on a clean main": it is the only failure here; I did not run clean main.
2. Fit. Silent: the dated word in a comment of `test_budgets.py` is in no list; removed. The fixture text `owner 11.11.2026` (`test_rule_cuts.py:46`) is data, left.
3. Outside owns: none needed.
4. Mechanism: not printed. Touched, commit 137059de6: the six tools, `forge/hooks/{budget,foreign_write}.py`, `pre-push`, `forge/batteries.json`.

## Items
DONE, all of section 4 in the owned files.

Ids and dates taken out (for N1's lines):
- `archive.py`: W-272, W-265
- `memory.py`: W-713VHO, W-290, W-265, W-715VHO
- `refs.py`: W-390, D-6
- `rule_cuts.py`: D-15, D-5 (written D-5.1)
- `size_ratchet.py`: W-226; word of 02.12.2026
- `budget.py`: W-211, W-364
- `foreign_write.py`: W-253, D-31
- `pre-push`, `ci.py`: word of 01.12.2026
- `batteries.json`: W-85, W-86
- tests (no origin line): W-272, W-752EVD, W-376, D-5, D-15, W-226, W-285, W-282, W-253, D-31, W-390, word of 26.11; data W-188 -> W-401KQZ, W-10 -> W-1000

## Edges
1. No logic: read of `git diff -U0`; comments, docstrings, one printed line (`MAIN_WARN`), test data.
2. A comment that was the id alone went (`test_budgets.py`, "measured only" row): diff.
3. W-188 -> W-401KQZ in all 8 places; `test_rule_cuts.py` passes.
4. W-10 -> W-1000: `test_landing_store.py` passes.
5. `MAIN_WARN` lost its id; a search of tests found no assertion on it. `test_hooks.py` not run.
6. No held file edited (numstat). `test_hooks.py` and `dispatch.py` were read.

## Checks
Complexity (crap_ratchet `--local --list`, limit 20; exit 3, coverage absent): tell 7, parse 5, run_ci 6, run_all 10, all_terms 11, table_rows 10, kind_of 8, walk 8, open_row 2, owed 14.

DoD: pytest 359 passed, 1 failed (the known `test_raises[14-13-0-1-value 3 > ceiling 1-door:]`), 19:47; lint_ratchet rc 0; ci.py: see CI.

Unproven: `test_archive`, `test_ratchets`, `test_irreversible` not run (comments only).

## Siblings, axis 1
Same ids in other nodes' files: `COORDINATOR.md` W-211, `calibration.md` W-715VHO (N1); `mechanisms.json`, `serve.py`, `journal.py`, `worklist.py` (D-5), `test_hooks.py`, `test_serve.py`, `test_worklist.py` (N3); `words.py`, `test_words.py` (N4). `carry.py`, `test_carry.py`, `test_home.py` do not ship.

## Deviations
- `foreign_write.py`: the two ids became "only the plain form is judged".
- `ci.py`: the comment now reads "the whole set is not run on a person's machine".

similar: n/a -- no code
friction: n/a -- no tool a role calls

## CI
`ci.py --local --head HEAD` on 137059de6: rc 0, 15 `ok` rows; `crap` not judged here (no coverage); tlc and the release-tree jobs run on Actions only.

snag: the DoD pytest set took 19:47 here -> a third of the wall cap on a comments-only node -> name only the tests whose data changed, leave the rest to CI.
