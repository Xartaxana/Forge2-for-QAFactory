# Code review t-9206: spec item 5 (the participant table) and the split of check_set_rows, diff 945ba35..75e8e30 on w/t-9205

Spec: forge/specs/20261202-single-exam-one-set-spec.md (item 5, guards 1-5 of section 1, table A `--table` rows, table B = test line 2, DoD).

## Verdict lines

- item 5, the participant table (measure/tools/seeded.py::participant, latest_rows, origin, step_key, step_of, tally, spread, cells, judge_models, snapshot_line, table, by_origin, by_step, score): fit_with_fixes -- every number derived by hand matches, on test rows and on a copy of the running exam's four folders; F1-F4 are duplication/quality fixes that change no printed byte.
- the split of check_set_rows (check_set_folders, check_set_steps): fit -- refusal texts byte-equal, order kept (fields, folders, steps, estimated), `owner` still shared across rows.
- tests (test_table_edges, the table part of test_one_set_bare_first_then_reused): fit -- 3 of 3 mutants killed by an assertion; expected strings match spec test line 1 word for word and table B values are hand-derivable.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F1 (judge_models re-reads every runs.jsonl, prior_rows already does), F2 (arm order copied from ruler), F3 (a third listing of day folders).
- CODE QUALITY: fit_with_fixes -- F4 (list used as a membership set in tally). No function over 60 lines (table 20, by_step 16), nesting at most 3, no dead branch, no unread result.
- one road: fit -- one reader (`score --table`); no language, project or case branch; old rows go through the same participant/origin road with the set name as data.
- VARIETY: fit -- an unknown model reads `unmeasured` (visible), an unknown arm sorts last, no `kind` reads `item` (the ledgers convention), no `key` reads `unrecorded`, a broken sets.yaml replaces only the by-step block by `by step: not shown (...)`; nothing blocks a stage, nothing defaults silently.
- architecture: I9 (tally counts only seeded.py::outcomes `caught`; no rows -> `not run`) and I1 (the model is part of the participant key) held; one reader of scores.jsonl added, no second writer; score_rows (producer of `role`, `key`) is item 2/4's, already reviewed by t-9204.
- class completeness: siblings ruler and report walked (ruler's order lambda -> F2; report does not apply once() while the table does -- equal on real folders, see spot-check 2); neighbours latest/day_of/prior_rows walked (F1, F3).
- probe: none -- no runner with `--root` exists (tool: none yet); instead, as the dispatch asked, 3 in-memory mutants through a pytest plugin in the scratch folder, no file of the tree touched (Trail).
- failure_class: n/a (no blocker).

## Findings

**F1** (fix before merge, not blocking) measure/tools/seeded.py::judge_models, line `runs = {r["run"]: r for d in os.listdir(base) ...}`: a second reader of the runs map that seeded.py::prior_rows already builds (same folders, same file, later folder wins in both since prior_rows sorts by day_key; judge_models iterates unsorted listdir, so on a duplicated run id the winner differs). Change: `runs = prior_rows(base)[0]`.

**F2** (fix before merge, not blocking) measure/tools/seeded.py::table, `order = lambda p: ((REFERENCE, CANDIDATE, CONTROL).index(p[0]) if ... else 3,) + p`: a copy of seeded.py::ruler's `order` lambda. Change: add `def arm_rank(who): return (REFERENCE, CANDIDATE, CONTROL).index(who) if who in (REFERENCE, CANDIDATE, CONTROL) else 3`; ruler uses `key=lambda who: (arm_rank(who), who)`, table uses `key=lambda p: (arm_rank(p[0]),) + p`. Ruler's bytes unchanged (old-folder DoD check reruns).

**F3** (fix before merge, not blocking) measure/tools/seeded.py::latest_rows, `days = sorted(os.listdir(base), key=day_key) if os.path.isdir(base) else []`: the third copy of the day listing (seeded.py::latest, seeded.py::prior_rows). Change: `def days_of(base): return sorted(os.listdir(base), key=day_key) if os.path.isdir(base) else []`, used by all three.

**F4** (fix before merge, not blocking) measure/tools/seeded.py::tally, `items = [k for k, kind in keys.items() if kind == "item"]` is tested with `in` once per row: a list scan per row, called 1 + origins + steps times per participant. Change: `items = {k for k, kind in keys.items() if kind == "item"}` (all uses are sums and membership; no order read).

No finding produces a wrong printed number.

## Seam and class notes

- Mixed task ids in one set: tally keys use the raw task, so a one-folder set holding both pre-t-9198 folders (`T1`) and new ones (`critic/T1`) would count every plant twice in N (each participant then shows the other half as `not run`: visible, not silent). Unreachable in `--set all` (every row there carries `<folder>/`; checked on the four real folders: 7 task ids, all `architect/...`). After item 6, R1 runs roles only as participants of `all`, so no new per-role folder is written. Not a defect against the spec's edge 4 (it asks origin, role and key from old rows, which the code gives). No fix asked.
- `false alarms <fa> of <M>` and `passage runs marked` use the union M; a participant that ran fewer passages is not marked by `not run` (items only). In a FINISHED folder every task ran, so in the real exam every participant holds rows on every passage; only the mid-run scratch copies below show it (fable `1 of 7` with 11 passage runs on 4 passages). Spec-defined; no fix asked.
- The story assertions sit in the existing test_one_set_bare_first_then_reused (t-9204's story), not a new `test_one_set_two_participants`; the strings are spec line 1's. Not a finding: one world, no duplicate.
- once() in latest_rows has no killing row; equivalent on real data (seeded.py::reuse writes `once(...)`, so a folder never holds a run twice). Not a finding.

## Spot-checks

1. Numbers on a copy of the running exam (four bare folders 20261202..-4, one per model, finished.txt added to the copies): an independent counter (scratch hand.py, no seeded import) gives per folder, rule all / majority: sonnet solved 3/5, rc 13 of 28, fa 2, k 3 of 19; haiku 2/5 on 9 items, rc 12 of 27; fable 6/6 on 7 items, rc 17 of 19, fa 1, k 2 of 11; opus 5/6 on 7, rc 18 of 21. Union: 10 items, 7 intact. The table prints exactly these, `not run` 0/1/3/3 = 10 minus items held, majority solved 5/5/6/6. Matches.
2. Table vs `score --date` (seeded.py::outcomes via ruler) on the same four folders, both rules: solved 3, 2, 6, 5 (all) and 5, 5, 6, 6 (majority), false alarms and passage runs equal. The table never disagrees with the per-folder report on the same rows.
3. Real layout: copied sonnet's bare rows unchanged into a finished 20261202-5 (a rerun that launched nothing) and into 20261202-6 together with new critic rows: `bare worker claude-sonnet-5-5` row unchanged (3 of 10, 13 of 28, 2 of 7, 3 of 19), folder `20261202-6`; the new critic row is a separate participant; total stays 10 items. Reused copies keep their run id, so once() keeps them once; the bare participant is keyed by the row's `role` (`worker`, written by attempt via built_role), never by the launching role (mutant 2 confirms the test guards it).
4. Snapshot on real data: one tree, harness `2.1.328 (Claude Code)`, judges `claude-opus-5-5` (resolved from runs.jsonl), no differing bytes or keys.
5. Old folders: `score --set critic --table` on the committed folders runs: participants `old/new/bare critic claude-opus-5-5`, unfinished 20261126, 20261126-2 listed as skipped; `score --set critic --date 20261201` ruler lines as before (builder's SAME stands; ruler code untouched by this diff).
6. check_set_rows split: the four refusal strings compared line by line in the diff, identical; the call order and the `estimated` check after both helpers unchanged.
7. CRLF: blobs LF at 945ba35 and 75e8e30 for both files (0 CRLF), working copy by autocrlf; kept.
8. Builder's deviations (tally keys as {(task, item): kind}; step_key; the three-way table split): all used, none changes a value; the split also keeps table under the 50-line stop of the spec.

## Trail

- Read: spec sections 1, 2, 4 item 5, 5, 7, 8; seeded.py 274-316, 520-554, 750-899, 925-935, 1061-1350 (new code at 1210-1340, check_set_rows 1380-1415); the test diff.
- `git status --porcelain` in t-9205: empty before probes and after.
- Control: `PYTHONPATH=<scratch>/plug python -B -m pytest -p mutplug forge/tests/test_seeded.py -q -k "test_table_edges or test_one_set_bare_first_then_reused" -p no:cacheprovider` -> `19 passed, 216 deselected in 32.35s`.
- Mutant 1 `MUT=notrun0` (tally's not_run forced 0) -> `FAILED ...test_table_edges[days0-...]`, `1 failed, 18 passed`: killed.
- Mutant 2 `MUT=bare_by_launch` (bare rows keyed by the launching participant's role of the same folder) -> `FAILED ...test_one_set_bare_first_then_reused - Asse...`, `1 failed, 18 passed`: killed.
- Mutant 3 `MUT=um_missed` (a missed item counted unmeasured) -> 3 failed (story, table rows 2 and 13): killed.
- `seeded.py score --set all --table [--rule majority] --root <scratch>/t-9206-1/root` and `score --set all --date <d> [--rule majority]` for the four days: outputs as in spot-checks 1-3.
- Scratch: C:/Users/i_mas/AppData/Local/Temp/claude/57a17d91168f4ad2/4a36c8e4-7014-410b-9d48-a3b36ca0cd1a/scratchpad/t-9206-1 (copies of the exam folders, sets.yaml, hand.py, plug/mutplug.py). The running exam's tree was only read (cp).
- Not read: the branch CI run (clone and crap ratchets are CI's; the Lead's crap_ratchet `--list` taken as given).
