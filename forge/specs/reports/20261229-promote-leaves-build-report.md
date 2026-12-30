# N5, `words.py promote` leaves -- build report

task: t-11652ZSB, builder. Branch w/t-11652ZSB, commit f4ffa1203 (not pushed). Verdict: built; edge 9 result below.

## dispatch check: clean

1. Claims: no caller of the removed names outside `words.py` and its two test files: holds (`git grep -nw` over `*.py`; control: `by_id`, `judged_texts`, `replace_file` show their outside readers). The merge of a moved record stays: holds.
2. Fit: fit. One note, no decision needed: the branch adds almost no code, so the test budget leaves room for reworded rows and very few new lines (count below).
3. Outside owns: none.
4. Mechanism paths: `forge/tools/words.py (MECHANISM, MECH)` (`dispatch.py::mechanism_paths`), commit f4ffa1203. The tests are on none. The dispatch printed no `mechanism:` line.

## Per edge

1. `words.py promote W-1`: argparse `invalid choice: 'promote' (choose from check, show, resolve, add)`, exit 2, nothing written in the scratch root.
2. `--help`: 0 lines name `promote` (control: `resolve` is found).
3. One id, equal records: one door, `remove the copy in forge/owner-words.yaml`, at the home and outside it, exit 1 (BOTH_FILES rows, the rewritten one-record test).
4. One id, different records: text and door unchanged (BOTH_FILES row).
5. `show` and `resolve` over such an id with a broken `project.json`: the finding, exit 1 (added to the one-record test). An absent data file takes the same road: `lookup` no longer reads it.
6. `unseen_move`, the project's file: `use git merge in place of a rebase or cherry-pick; a broken forge/forge-words.yaml: restore it from git on that side`; no command (MERGE row holds the whole door).
7. `unseen_move`, the forge's file: `a revert of a move`, the rest as before.
8. Merge, rebase, cherry-pick, revert over a moved record: the rows stay, the move is made by writing both files (`move_w`); all green.
9. Old words.py (a clone at 629ef4d96) against new over one scratch root path holding the two real registries (1149 ids): `check`, `show` and `resolve` of every id and one missing, four `add` calls (word, decision, two refused), `add --help`, `check`, then both registry files: outputs byte-identical (23129 lines, 2484775 bytes each, `cmp` SAME). A first run differed only because the old tools were a flat copy that could not find `forge/refs.json`; it is discarded.
10. `move`, `write_move`, `move_problems`, `cited_ids`, `canonical_halves`, `closure`, `named_ids`, `promote`, the parser rows and `both_finding`'s `home` left; no import lost its last reader; `general_cites`, `barred`, `locked`, `REC_FIELDS`, `judged_texts` keep a reader.
11. `git grep -niI promote`, specs and archive aside, outside the owns: one line, `forge/worklist.yaml` card L-705ZSB (history text). Control: `remove the copy` is found by the same shape.

## Verification

- Red before the code (`test_words.py`, rows changed first): 3 failed, 174 passed -- the revert door, the one-record row, the BOTH_FILES home row.
- After: `test_words.py` 177 passed (exit 0); `test_worklist.py` 338 passed (exit 0), run as two processes at once.
- `python -B forge/tools/words.py check`: exit 0.
- `python -B forge/tools/ci.py --local --head HEAD` after the commit: exit 0; jobs marked `local: false` were not run here.
- Not run: the full test sets (Actions).

## Lines (nonblank, this commit)

| File | removed | added |
|---|---|---|
| forge/tools/words.py | 141 | 9 |
| forge/tests/test_words.py | 57 | 9 |
| forge/tests/test_worklist.py | 13 | 14 |

`git diff --numstat origin/main...HEAD`: words.py 9/157, test_words.py 9/66, test_worklist.py 14/13, the spec 8/0.
Test budget: by raw numstat the tests add 23 lines against 9 of code. By forge/TESTING.md item 5 a line reworded in place does not count; the new test lines are then about 3 (the broken-data-file write and its assert for edge 5, one net line of `move_w`) against 9 code lines, all of which are themselves replacements. If the critic counts rewords out on the code side too, code is 0 and these 3 lines are over: they are the ones the dispatch orders (edge 5, the move by writing both files), so none was taken out.

## Siblings

Every `words.py <verb>` text in `forge/tools` and `forge/hooks`: the verbs other than `promote` are `add`, `check`, `resolve`, `show`, all in the parser (control: the same grep lists 3 `words.py add`, 2 `words.py check`). Nothing else to change.

## Complexity (crap_ratchet.py --local --list; crap_limit 20)

`both_finding` 2, `unseen_move` 2, `joined` 2, `pair_findings` 4, `lookup` 7, `main` 7. None above the limit.

similar: `git grep -nE "words\.py[\"']? +[a-z]+" -- forge/tools forge/hooks` (doors that name a command) -> the `promote` doors in words.py and no other missing verb; each: changed too (words.py).
friction: n/a -- a command leaves; no role calls it in a dispatch (not measured otherwise).
carry: skipped -- a command leaves, no carried mechanism is built.
docs: none -- no page names the command.

## Deviations and findings

- The old row `test_a_cut_promote_...` is rewritten as `test_one_record_in_both_files_is_red_until_the_projects_copy_goes`: its checks on a record held by both files stay, made by writing both files; the cut-write replay left with the command. The `REFUSALS` table, the closure and successor rows and one `--dry-run --cited` line left.
- The `joined` docstring and the module docstring named the command too; both reworded.
- `forge/worklist.yaml`, card L-705ZSB, still says `promote --cited on main` in its history text: a record, not a door; left.
- Not written now, by the spec's ruling: the changelog line (next version).

Needed beyond the given files: `forge/project/ROLES.md` (builder), `forge/budgets.json` (crap_limit).

## Effect claimed, least refutation, unproven

Claimed: `words.py` has no `promote`, no door names it, and `add`, `check`, `show`, `resolve` over records in one file behave as before. Least refutation: `git grep -i promote -- forge/tools` printing a line, or a difference between the two edge 9 outputs. Unproven: a both-files state met by a real branch cut before the move; CI on Actions.
