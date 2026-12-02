# t-9226 critic, round 2: the fix round F1-F7 (fe01756..be8da6f)

Reviewed: `git diff fe01756 be8da6f` on w/t-9226 (2 commits: 8c39f8f F1-F7, be8da6f R2 sibling; 4 files, 11+ 7-). Tree clean apart from the round-1 verdict (untracked, not committed).

## Verdict lines

- measure/tools/seeded.py (check_set_rows, check_set_tasks): fit -- F3 check as prescribed, correct on today's data; F4 dead condition gone; F6 grammar `[^/\s]+`
- forge/tests/test_seeded.py: fit_with_fixes -- F1 and F5 as ruled; the F3 row kills a removed check but does not pin the "naming the set" half of the edge (F9, my own round-1 fragment); the F6 row does show load acceptance
- measure/seeded/EXAMS.md: fit_with_fixes -- F2's three replacements exact; the last bullet of the same section still records a one-set exam as `"set": "all"` (F8, a neighbour round 1 missed)
- forge/calibration.md: fit -- R1 (three replacements) and R2 (one) read `main`; no other `set all` in the file
- tests (Q5): fit_with_fixes -- two new rows, one per edge, no duplicate, same table, no new file; F3 row and F6 row kill their reverts (traced below); one survivor on the set-name half (F9)
- one road: fit -- the new check is data shape over every set row alike; no language, project or case branch
- factory node: n/a -- measure/forge tooling, not a factory node
- DUPLICATION AND CONSISTENCY: fit -- check_set_tasks' task grammar now equals STEP_KEY's group 2 (seeded.py STEP_KEY); it is a literal copy of that group, not a shared name: proposed, the Lead's call and not a finding, a named constant used by both if the grammar is expected to move. `marked` mirrors check_set_steps' `owner` (one key, one value), the same pattern, not a second reader. Grepped: `\["set"\]|get\("set"|"set":` in measure (*.py, *.yaml), `"set": "all"|set `all`|--set all|sets\.all` in *.md (-i).
- CODE QUALITY: fit -- check_set_rows 19 lines, deepest nesting 3 (for row -> for k -> if), not over; no dead branch, no unread result; F4 removed the one dead condition
- VARIETY: fit -- a conflicting `estimated` mark is refused at load naming set and key; a key in one row only passes; no silent default
- Architecture: none touched beyond round 1 (producer sets.yaml `estimated` -> reader all_steps; the new check makes the union in all_steps order-free, which is the twin round 1 asked for)
- ratchets: not read -- w/t-9226 not pushed (`git ls-remote` and `gh run list --branch` empty); the builder's complexity 11 / 15 unverified until CI
- probe: none -- forge 2 has no mutation runner with `--root` (tool: none yet); mutants traced by hand below, not run
- class completeness: axes walked -- `estimated` vs `steps` one-value rule (both guarded now), task grammar vs STEP_KEY vs tasks_of, every `set all` prescription in *.md (calibration R1, R2; EXAMS sections 6, 7); open: F8 (same artifact), F9 (same row)
- overall: fit_with_fixes, blocking findings 0

## Q1: each fix against its finding and ruling

- F1 fixed: test_seeded.py SET_ROWS row `steps {"critic/T2/T2.D1": 1}` now wants `"critic/T2/T2.D1: not a task listed in tasks"`, exactly the prescribed fragment; that text exists only in check_set_tasks' refusal (check_steps says "no such plant"), so the round-1 survivor is now killed.
- F2 fixed: EXAMS.md section 7 "The table (W-291)", all three replacements verbatim (`--set <set>` with `(the regular exam: --set main)`; `by step (the steps of every set row: one key, one step; ...`; `main 47 tasks, 71 plants; positive 15, 17; all 62, 88`). Counts re-measured: main 47/71, positive 15/17, all 62/88.
- F3 fixed: check_set_rows `owner, marked = {}, {}` and the three-line loop after the estimated check, verbatim; SET_ROWS row added verbatim.
- F4 fixed: ` and SET_RE.fullmatch(p[0])` deleted from check_set_tasks; nothing else on the line changed except F6.
- F5 fixed: the `(47, 15, 62)` assert deleted; the disjoint/cover and steps asserts kept. The docstring still says "main (47) and positive (15) ... (62)": prose, no assertion, not a finding.
- F6 fixed: task part `re.fullmatch(r"[^/\s]+", p[1])`, the grammar of STEP_KEY group 2; row `tasks ["critic/T1.1"]` added (Q3).
- F7 fixed: calibration.md R1 `set main`, both `--set main`; R2 sibling `set main` (be8da6f). Grep of calibration.md for `set all` / `--set all`: 0 hits now; positive control, the same grep on EXAMS.md hits section 7 (F8).

## Q2: the F3 check

Today's data: `load_sets(ROOT)` and `check_set_rows(set_rows(ROOT))` pass (output: `check_set_rows ok`); rows all/main/positive: tasks 62/47/15, steps 88/71/17, estimated 39/26/13. Sorted order all, main, positive: all fixes `marked` for all 88 keys; main's 71 and positive's 17 keys agree (round 1 measured estimated of all restricted to main's keys == main's 26, to positive's == positive's 13; consistent with the pass now).

Edges, traced on the code (seeded.py check_set_rows):
- Key in two rows, marked in one: the F3 row, sorted `b` then `duo`; `b`: `marked[PLANT] = False`; `duo`: `setdefault` returns False, `PLANT in est` True -> Refuse `sets.yaml set duo: estimated critic/T1/T1.D1: another set row marks it differently`; names the set and the key. Reversed order (marked row first) refuses at the second row the same way.
- Marked in both, or in neither: setdefault returns the same boolean -> pass (today's data is this case).
- Key in one row only: setdefault stores it, no compare -> free.
- A key in `estimated` but not in `steps` is refused by the earlier check, so `marked` only ever sees keys of steps.

Removal kill (traced): delete the loop -> load passes for the F3 row; the `duo` row is the shape of row 897 / 887 (exit 0 there), and `b` gives PLANT the same step 1 so check_set_steps' `owner` passes -> `run` exits 0, ran `["critic/T1"]`; the row wants 2 -> fails at `seeded.main(...) == code`. Killed.
Further traced mutants: `!=` -> `==`, or `setdefault(k, True)`: the F3 row still passes (refusal at `b`, fragment present) but row 887 (one row, PLANT:1, no estimated, exit 0) is refused -> killed. Drop `where` from the message: the F3 row passes (fragment holds only the key) -> survives (F9).

## Q3: the F6 row

Yes. task_ids calls set_folders -> set_rows -> load_sets before it reads `tasks` (seeded.py set_rows calls load_sets first). Under the old grammar `[A-Za-z0-9_-]+`, `T1.1` fails at load with `sets.yaml set duo: tasks must be a non-empty list ...`, which does not contain `tasks critic/T1.1` -> the row fails. Under the new grammar load passes and the refusal moves to task_ids: `sets.yaml set duo tasks critic/T1.1: not a folder holding task.md` (the fixture has no T1.1) -> fragment present, exit 2. The row is a load-acceptance witness by where the refusal comes from, as the ruling asked; it does not run a dotted task (no fixture folder), which the ruling did not ask.

## Q4: new logic beyond F3, regressions

None beyond F3. F6 widens the grammar: `critic/T 1`, `critic/`, `critic/T1/T2` are still refused (`\s`, `+`, two parts; rows still green); `critic/..` would pass load and be refused at task_ids as absent, the same as a step key. No line ends changed (`grep -c $'\r'` over the diff: 0). Witness: 58 passed, 193 deselected (round 1: 56 + 193; +2 rows).

## Findings

F8 (doc neighbour in the same section; fix before merge, does not block). measure/seeded/EXAMS.md section 7, last bullet: "A one-set exam is recorded under each participant's role with `"set": "all"`". With the regular exam now `main` (section 6), the Lead following this text records a 47-task main exam as `"set": "all"`, the label of the 62-task 02.12 exam (sets.yaml exam rows; no code reads `set`, so the harm is a wrong record for the reader comparing exams). Round 1 walked section 7 but only the table bullet. Exact fix: `with `"set": "all"`` -> `with `"set": "<set>"` (the regular exam: `"main"`)`.

F9 (test killing power on the edge; fix before merge, does not block). forge/tests/test_seeded.py SET_ROWS, the F3 row's fragment `"estimated " + PLANT` checks the key but not the set the edge says the refusal names; a refusal with `where` dropped survives. My round-1 prescription was short. Exact fix, that row's last element: `2, "duo: estimated " + PLANT),` (the refusal text holds `set duo: estimated critic/T1/T1.D1`).

## Spot-checks

- Every fix compared with round-1's exact text: verbatim (F1, F2 x3, F3 code and row, F4, F5 deletion, F7 x3 + R2).
- Narrow witness re-run, count matches the builder's (`-k set` 58/193).
- Data loads in the worktree by a read-only import; no file written.
- `"set"` in exam rows: written by summarise.py, five rows in sets.yaml, read by no code (grep `\["set"\]|get\("set"|"set":`; positive control: the same grep finds the five rows).

## Trail

- `git status --porcelain` -> `?? forge/specs/reviews/t-9226-positive-set.md`; `git log --oneline -3` -> be8da6f, 8c39f8f, fe01756.
- `git diff fe01756 be8da6f` read whole; `git show --stat` of both commits.
- Read: round-1 verdict; seeded.py check_set_rows..check_set_steps (1396-1448), set_rows, task_ids, check_steps, all_steps (274-324); test_seeded.py 870-927; EXAMS.md section 6 lines, section 7 bullets.
- Grep: `STEP_KEY|^SET_RE|def ...` in seeded.py; `load_sets\(|task_ids\(` in seeded.py; `"set": "all"|set `all`|--set all|sets\.all` over *.md (-i); `\["set"\]|get\("set"|"set":` in measure.
- `python -B -m pytest forge/tests/test_seeded.py -q -p no:cacheprovider -k "set"` -> `58 passed, 193 deselected in 15.39s`.
- `python -B -c "...load_sets('.'); set_rows; task_ids; check_set_rows..."` -> `['all', 'main', 'positive']`, `[('all', 62, 88, 39), ('main', 47, 71, 26), ('positive', 15, 17, 13)]`, `check_set_rows ok`.
- `git ls-remote origin w/t-9226`, `gh run list --branch w/t-9226` -> empty; `git diff ... | grep -c $'\r'` -> 0.
