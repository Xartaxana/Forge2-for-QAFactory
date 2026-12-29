# Node N3: held code, board, hooks and data cite no record (t-11513ZSB)

Head `25ba088bfa63a6d30c5cbe298b21a81c9d5c3da6`, branch `w/t-11513ZSB`, not pushed. Commits 5e7883a17 (the node) and 25ba088bf (one origin line).

## Dispatch check
1. Claims: the counted files hold ids, holds (`git grep`, before the edit). Dated words with no id: incomplete. `session_start.py` also held two short ones, `(owner 08.12)`, on t-9658 and t-9651; both removed.
2. Fit. Silent: dated words in owned test comments. Removed, as N2 did; test data (`test_hooks.py`, `26.11.2026`) stays. Dated events that are not the owner's words stay (fork F2).
3. Outside owns: none needed.
4. Mechanism: no `mechanism:` line was printed. Touched: `forge/CLOUD.md`, `forge/hooks/{dispatch_line,session_start}.py`, `forge/mechanisms.json`, `forge/rule-origins.md`, `forge/tools/{band,dispatch,journal,worklist}.py` (all 5e7883a17; rule-origins also 25ba088bf).

## Items
- DONE section 3 without the moved row: `forge/mechanisms.json`.
- DONE section 4: the owned code, board and tests.
- DONE `CLOUD.md`, both changes.
- DONE origin lines: end of `forge/rule-origins.md`, `## Tools`, and `W-811CWD` under CLOUD.md's heading.

## Edges
1. Printed texts that lost an id: `PRIORITY_RULE` and the two "holds no Russian" refusals; doors kept, tests compare by constant or substring, green.
2. A comment that was the id alone went (`board.js`, two in tests).
3. Heads lost the id, the words stay.
4. 98 origins read by script: none blank or `not found`.
5. One-digit citations removed by hand.
6. W-40KQZ -> W-400KQZ, expected W-401.
7. The extra ids found by search are in the origin lines.
8. `mechanisms.json` parses, row per line.
9, 10. Lines written, `D-` first.
11. Dated words replaced by a reason or dropped where the sentence already had one.
12. Done.

Test data besides: W-10 -> W-1000 (`test_worklist.py`).

## Checks
- DoD pytest (7 files): `1125 passed in 1237.25s`, rc 0, at 5e7883a17.
- `ci.py --local --head HEAD` at 5e7883a17: rc 0; `not run here` rows are Actions only.
- After 25ba088bf: `words.py check` 0, `size_ratchet --base origin/main` 0, `refs.py check` 0, `rule_cuts` 0 fragments.
- Spec search over the owned general files outside tests: 0 lines (control `L-`: 7 files).
- Over all general files outside tests the same search still lists `words.py` (N4), the five that do not ship, the registries, `rule-origins.md`, the worklist and `universality-names.json` (project file).
- `origin/main` moved to 11ce65a5c meanwhile: `merge-tree` is clean, and it adds no such id to a non-test general file.

Complexity (limit 20; crap exit 3, no coverage): serve answer_question 11, snapshot 17; dispatch_line body 13; session_start cut_open 2, driver_text 12, git_hooks_text 16, hooks_text 3, merged_text 7, set_hooks_path 12; band load_state 8, scan 8, stamp 1; dispatch judge_held 14, new 15, otherwise_problems 11; journal judge 18, scan 12, vet_launch 11, write 18; worklist base_problems 9, build_view 10, condition_of 4, contained 1, done_fields 18, feature_gap 3, held_fields 6, is_queued 2, locked 5, moved_keys 8, owner_ids_value 7, place 12, priority_gap 6, question_of 6, question_value 13, queue_fields 2, queue_key 2, queue_rank 4, set_number 6, take_over 3, unclosed_cards 19.

Unproven: `test_hooks.py` was not run (comments only there and in `session_start.py`).

## Where the new text says less than the record
- `journal.py` `escalated`: no longer says the owner returned the rule; it says why the event has a line.
- `worklist.py` L-54: "decisions" in place of `D-5..D-10`.
- `mechanisms.json` memory and archive rows: that the owner asked for both is gone (the spec's table).
- Plain tails lost only the pointer.
- Not every record behind a tail or a spec-table text was read with `words.py show` (not: W-265, W-272, W-277, W-290, W-713VHO, W-715VHO, W-849DJU group, W-551PKP group, D-10).

## Deviations
- `test_dispatch_paths.py`: "D-4" became "card B14".

similar: n/a -- no code
friction: n/a -- no tool a role calls
tests not written: none (the spec asks no new row; changed test lines are rewordings).
carry: skipped by the dispatch.

snag: the DoD pytest set took 20:37 -> a third of the wall cap on a text-only node -> name only the files whose data changed.
