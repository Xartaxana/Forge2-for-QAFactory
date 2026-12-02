# t-9226 critic: set rows take `tasks`; sets main (47) and positive (15) split set all

Reviewed: fe01756 on w/t-9226 (`git diff origin/main...fe01756`, base 66a49b0 = origin/main at review time: yes).

## Verdict lines

- measure/tools/seeded.py (task_ids, check_set_tasks, check_set_rows): fit_with_fixes -- every edge decided as written; one dead condition (F4); the twin of the one-key-one-value rule (estimated) stays unguarded now that rows overlap (F3)
- measure/seeded/forge/sets.yaml: fit -- main and positive equal rows.json; the all row is byte-identical; disjoint; together they cover all, steps and estimated included
- measure/seeded/EXAMS.md: fit_with_fixes -- section 6 matches the DoD; section 7 "The table" still sends the regular exam's table to `--set all` (F2)
- forge/tests/test_seeded.py: fit_with_fixes -- the row for "steps key outside tasks" does not kill a dropped load-time check (F1); the count line pins a measured constant (F5)
- tests (Q5): fit_with_fixes -- one row per edge, no duplicate rows, one table, no new file; killing power traced (probe line below): 4 of 5 traced mutants killed, 1 survives (F1)
- one road: fit -- no language, project or case branch; a `tasks` row reaches set_folders -> task_ids -> check_steps -> all_steps like every other row
- factory node: n/a -- measure/forge tooling, not a factory node (no `project differs:` / `free agent:` owed)
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- task-part grammar `[A-Za-z0-9_-]+` (seeded.py:1427) differs from STEP_KEY's `[^/\s]+` (seeded.py:65) and from tasks_of (any folder holding task.md, seeded.py:265); the spec fixed it (F6, the Lead's call). The second `set_rows` read in task_ids repeats check_steps' pattern (seeded.py:312), not a new reader. Grepped: `set_rows(|set_folders(|task_ids(|tasks_of(|check_steps(|all_steps(` and `A-Za-z0-9_|re.compile|re.fullmatch` in measure/tools/seeded.py.
- CODE QUALITY: fit_with_fixes -- check_set_tasks is 12 lines, nesting 2; one dead condition at seeded.py:1427 (F4); no unread result, no copy-paste
- VARIETY: fit -- an unknown `tasks` shape is refused at load naming the set; an absent task folder is refused at task_ids naming it; no silent default, no hand-off
- Architecture: AR-n none named and none touched (AR-n live in the factory specs: grep `AR-[0-9]` hits forge/specs/20261125-forge2-light-factory-*; 0 hits in forge/specs/20261202-single-exam-one-set-spec.md). Producer sets.yaml `tasks` -> readers task_ids (run, judge), check_set_tasks (load_sets: every command, due included); walked both ways with real data (task_ids prints 47 15 62; check_steps passes for main/positive/all)
- ratchets: not read -- w/t-9226 is not pushed (`git ls-remote origin w/t-9226` empty, `gh run list --branch w/t-9226` empty); the builder's crap 16 / lint lines are unverified until CI runs
- probe: none -- forge 2 has no mutation runner with `--root` (forge/tools lists no mutate/probe tool: tool none yet); mutants traced by hand below, not run
- class completeness: axes walked -- set_folders, task_ids, check_steps, all_steps, judge (task membership), score per folder (report), table/by_origin/by_step, due, bare reuse (prior_rows); neighbours walked -- EXAMS.md sections 6 and 7, forge/calibration.md R1; open: F2 (same artifact), F3 (twin), F7 (forge/calibration.md, maybe outside owns)
- overall: fit_with_fixes, blocking findings 0; every fix is to be done in this round (W-227), none is a defect that stops a stage today

## Findings

F1 (test killing power; fix before merge, does not block). forge/tests/test_seeded.py:901, row `steps {"critic/T2/T2.D1": 1}` with `tasks ["critic/T1"]`, fragment `"critic/T2/T2.D1"`. Mutant: delete the steps loop of check_set_tasks (seeded.py:1429-1431). Trace: load passes; task_ids -> ["critic/T1"]; check_steps (seeded.py:312-315): "critic/T2" not in keys -> Refuse `sets.yaml set duo steps critic/T2/T2.D1: no such plant ...`; main prints `refused: ...`, returns 2; the fragment is in that text -> the row passes, the mutant survives. The load-time check is observable elsewhere: without it, `--set all` (or `due`) on such a sets.yaml goes on. Exact fix, line 901, the last element:
`2, "critic/T2/T2.D1: not a task listed in tasks"),`

F2 (doc neighbour, same artifact; fix before merge, does not block). measure/seeded/EXAMS.md section 7, bullet "The table (W-291)": `seeded.py score --set all --table` reads RUNS_REL/all, so after a `main` exam this command shows the 02.12 exam, not the new one; `by step (sets.all.steps ...)` is wrong too (by_step reads all_steps over every row, seeded.py:318-324); "compare it with the set (62 tasks, 88 plants)" is the all count only. Exact fix, three replacements in that bullet:
`seeded.py score --set <set> --table [--rule all|majority]` (the regular exam: `--set main`)
`by step (the steps of every set row: one key, one step; no step: `none`; ...`
`compare it with the set (main 47 tasks, 71 plants; positive 15, 17; all 62, 88)`

F3 (class twin of check_set_steps' rule; fix before merge, does not block). check_set_steps refuses one key with two steps (seeded.py:1444); `estimated` has no such guard, and all_steps unions it over every row (seeded.py:323). Input: row all `estimated: [K]`, row main holds K in steps but not in estimated -> load passes, `by step` of a main table counts K as estimated against main's own row. Today's data agrees (measured: estimated of all restricted to main's keys == main's 26, to positive's == positive's 13; union 39 == all's), so no wrong output now; the hazard went live with this diff (88 keys now sit in two rows each). Exact fix, measure/tools/seeded.py check_set_rows: line 1400 `owner, marked = {}, {}`; after line 1411 add
`        for k in steps:`
`            if marked.setdefault(k, k in est) != (k in est):`
`                raise Refuse("%s: estimated %s: another set row marks it differently" % (where, k))`
and a SET_ROWS row:
`({"duo": {"folders": ["critic"], "steps": {PLANT: 1}, "estimated": [PLANT]}, "b": {"folders": ["critic"], "steps": {PLANT: 1}}}, ["--set", "duo", "--role", "critic"], 2, "estimated " + PLANT),`
(the Lead may instead rule estimated a per-row property; then all_steps must stop unioning it, which is a larger change.)

F4 (dead condition; fix before merge, does not block). seeded.py:1427 `SET_RE.fullmatch(p[0])` is never false once `p[0] in row["folders"]` holds: check_set_folders (seeded.py:1406, 1414-1417) has already put every folder through SET_RE. Exact fix: delete ` and SET_RE.fullmatch(p[0])` from line 1427.

F5 (test pins a measured constant; finding against the dispatch, failure_class spec; does not block). forge/tests/test_seeded.py:922 `assert (len(...)) == (47, 15, 62)` pins the Lead's measured split; the next measurement that moves a task breaks it with no behaviour lost. The disjoint/cover and steps lines (923-925) carry the invariant. The dispatch asked for the counts; the Lead decides whether to keep line 922. Proposed: delete line 922.

F6 (consistency; finding against the spec edge; does not block; the Lead's call). The task part of a `tasks` id is `[A-Za-z0-9_-]+` (edge, seeded.py:1427), while a step key's task part is `[^/\s]+` (seeded.py:65) and tasks_of accepts any folder name. A task folder `T2.1` can sit in a set and carry steps, yet cannot be listed in `tasks`. No current task has such a name (every task folder is T<n>). Proposed: the edge takes STEP_KEY's grammar (`[^/\s]+`), or keep it and note it in the spec.

F7 (sibling outside the diff, named with its file). forge/calibration.md row R1 prescribes the due exam with `--set all` twice ("participants of set `all`: ... `seeded.py run --set all ...`"); EXAMS.md section 6 now runs `--set main`. Exact fix: `set `all`` -> `set `main``, both `--set all` -> `--set main` in that row. If forge/calibration.md is outside the builder's owns, the Lead widens the round or sends it to its owner.

## Answer: the same step keys in rows all and main/positive

No wrong behaviour today; one unguarded twin (F3). Code path:
- Load: load_sets -> check_set_rows (seeded.py:1396-1411) sorts rows (all, main, positive); check_set_steps' `owner` lets main's and positive's keys through because their values equal all's (union of main and positive steps == all's 88, measured).
- run / judge: task_ids(name) and check_steps(name) read only the named row (seeded.py:294-315); results go to RUNS_REL/<name>/ (seeded.py:1047), and bare reuse reads prior_rows of that same base (seeded.py:525, 562-567): a `main` exam does not reuse the bare runs of runs/all (correct: a new set is a new exam; it does cost a fresh bare round).
- score per folder: report(rows, ...) reads scores.jsonl only, no steps (seeded.py:1351-1366).
- table: latest_rows(RUNS_REL/<name>) (seeded.py:1304-1320); by_origin uses the task id; by_step calls all_steps (seeded.py:1337), which `update`s steps over every row (equal values, so row order cannot change a value) and unions estimated (seeded.py:323). step_key builds `<folder>/<task>/<item>` from the row's task id (seeded.py:1253-1258), the same key in every row -> the same step. Estimated is right only while rows agree, which nothing checks (F3).
- due: reads roles only (seeded.py:1538-1559); sets rows matter only through load_sets' checks.

## Spot-checks

- Edges, by code and row: tasks optional (fields, seeded.py:1405); non-empty / distinct / list of str / two parts / folder in folders / task grammar -> one refusal naming the set (seeded.py:1425-1428; rows test_seeded.py:898-899, 9 bad values, fragment `duo: tasks`); absent task folder -> refused at task_ids naming it (seeded.py:300-302; row 900); filter keeps folders order then tasks_of order (seeded.py:303; row 896 with folders critic, scout); steps key outside tasks -> refused naming set and key (seeded.py:1429-1431; row 901, weak: F1); rows without tasks / one-folder sets: `listed is None -> ids` (seeded.py:298-299; the existing SET_ROWS rows still pass); estimated a subset of steps: unchanged check, row 897.
- Traced mutants: drop the filter at seeded.py:303 -> row 896 runs critic/T1 too -> killed; drop the `gone` check -> row 900 exits 0 -> killed; drop `p[0] in row["folders"]` -> row `["scout/T1"]` refused at task_ids as `duo tasks scout/T1`, fragment `duo: tasks` absent -> killed; drop the distinct check -> duplicate row exits 0 -> killed; drop the steps loop -> survives (F1).
- Data: sets.yaml main and positive == rows.json (parsed); the all row byte-identical (3790 bytes) and the diff removes no line; other rows, roles, top keys unchanged; tasks disjoint, 47 + 15; steps 71 + 17 = 88, disjoint, union == all; estimated 26 + 13 = 39, union == all; plants/intact by load_key: main 71/47, positive 17/14, all 88/61 (matches the dispatch).
- The Lead's 15 (input, own check): over every finished folder of runs/all (3457 unique rows), the 15 positive tasks have every item row caught and no intact row caught; 18 tasks pass the single exam alone; the 3 kept in main fail the first exam (designer/T5 intact T5-I1 caught by bare in designer/20261201; scout/T12 T12-1 missed in scout/20261201-3; scout/T5 T5-3 missed twice there). Positive control: the same script finds 18, not 0.
- EXAMS.md section 6: protocol runs `--set main` (both commands); the positive paragraph has the cadence and "a miss there is an alarm, not a ranking". W-298's words ask to move "most" of the always-taken tasks; all 15 moved, the Lead's reading.
- Line ends: blobs are LF in base and new for all four files (git autocrlf gives CRLF in the work tree); kept.

## Trail

- `git -C <wt> status --porcelain` -> empty; HEAD fe01756, origin/main 66a49b0.
- `git diff --stat origin/main...fe01756` -> 4 files, 250+, 3-; read the full diff of seeded.py, test_seeded.py, EXAMS.md, sets.yaml head.
- Read seeded.py 255-325, 712-741, 940-959, 1022-1061, 1245-1460, 1538-1602; test_seeded.py 878, 892-925.
- `python -B -m pytest forge/tests/test_seeded.py -q -p no:cacheprovider -k "set"` -> `56 passed, 193 deselected in 14.58s` (56 + 193 = 249, the builder's count).
- task_ids print -> `47 15 62`; plants/intact `main 71 47`, `positive 17 14`, `all 88 61`; check_steps passed for all three.
- scratchpad/t-9226-1/check.py (data checks above) and always.py (the 15) -> outputs quoted in Spot-checks.
- grep `set all|--set all` over *.md outside runs/recon/logs -> forge/calibration.md, EXAMS.md (+ old specs/reviews, records, not prescriptive).
- forge/owner-words.yaml W-296, W-298 read in UTF-8.
- `git ls-remote origin w/t-9226`, `gh run list --branch w/t-9226` -> empty.
