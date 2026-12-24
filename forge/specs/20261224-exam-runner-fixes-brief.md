# Brief: exam runner fixes before the next `main` exam

To the designer. Written by the cloud Lead of the exam track, 24.12.2026 (owner's word W-784CWD, made on her computer and not yet in `main`: "(4, экзамены ролей) Делаем и ещё надо сделать что бы можно было проводить зкзамен в кодексе и проверить GPT модели"). The owner is away: a fork comes back as a question with a recommendation, and the Lead decides it "until the owner's word".

## Goal

One spec a builder of the weaker tier builds from, node by node, so that the runner `measure/tools/seeded.py` (and `measure/tools/arm.py` for one node) is ready for the regular exam on the set `main`. No exam runs in this track: no arm or judge session can be launched here, so every node is proved by tests with the fixtures of `forge/tests/fixtures/` only.

## Scope: six nodes

The work-list records, read on 24.12.2026 from `forge/worklist.yaml` (the record is the statement; its history notes are part of it):

1. L-124 -- an outage is not a miss. EXAMS.md section 7 ("An outage is not a miss") names two things as NOT BUILT: (a) the source fix: the run's own folder becomes the arm's tree and `out/` moves out of it, so no plausible path lies outside the cwd; (b) `score --outages <file>` for `--table` and for `--date`, under both rules: the listed runs read as unmeasured, never a miss or a LOSS. Design both. Say whether the run row can carry a count of the harness's `permission_denials` (raw.txt) so the hand read of section 7 starts from the rows; if it costs a contract change of `arm.py collect`, return it as a fork.
2. L-125 -- the build fingerprint holds no trace of the ALWAYS drops and a row's `remove` list (`seeded.py::build`, `seeded.py::drops`, `seeded.py::always`): hash the drop list into the fingerprint, so an edited `remove` never reuses runs built on another tree.
3. L-122 -- `seeded.py::days_of` lists every entry of a result base: filter by the day pattern `YYYYMMDD[-n]` (the pattern `seeded.py::day_of` already checks), folders only.
4. L-44 -- a set folder's `residual.txt` (one exists: `measure/seeded/forge/builder/residual.txt`) reaches no result; `score` prints only the launch row's residual, recorded at `run` time (`seeded.py::residual_of`, `seeded.py::residual_line`, the `put_file(ex.out, "residual.txt", ...)` line of `seeded.py::run`). The set's residual must reach what `score` prints and so result.md, pinned to the rules sha (the arm row `new` `source.sha` of the run), for a one-folder set and for a set row of several folders (`main`: six).
5. L-40 -- the judge prompt `seeded.py::JUDGE_HEAD` is worded for a critic's verdict ("the defect named as style or minor where a blocker is required; the defect named while the verdict accepts the work"). The six folders hold scout digests, builder diffs and hand-backs, designer drafts, Lead and Architect decisions. Write the role-neutral head (one text for every folder, never a text per role: one road), in which severity and disposition count as the item's catch states them (EXAMS.md section 4, "Severity in both vocabularies" and "Every valid answer, every role"; W-349, W-351). Give the new head's full text in the spec. It is a judgment text: name what a live judge calibration on the owner's computer must re-run after it lands.
6. L-578PUV -- `arm.py launch --prepared` does not hold the one effort of W-363: `arm.py::arm_env` drops only the secret names (CLAUDE_CODE_EFFORT_LEVEL and CLAUDE_EFFORT stay), `arm.py::harness_argv` passes no `--effort`, `arm.py::draft_print`'s fingerprint has no effort field. The exam road (`arm.py::run_cmd`, `arm.py::fingerprint`) already holds it: one rule, one road.

For every node the spec says, in one line each: does it move a run's fingerprint, does it move `seeded.py::HEAD_DIGEST`, and therefore does it end the reuse of earlier bare runs (EXAMS.md section 6 "Twice at least", section 7 "A changed judge head ends reuse"). The pull request text repeats these lines to the owner, who plans the run's budget from them.

## Already answered in `main` (not nodes; the Lead closes the records with these proofs)

- L-62: `seeded.py::read_doc` goes through `arm.read_strict`; `forge/tools/ratchets.py::read_json` loads with `object_pairs_hook=one_object, parse_constant=no_constant`; tests `forge/tests/test_seeded.py::test_read_jsonl_is_strict` and the L-62 rows of `forge/tests/test_ratchets.py`.
- L-72: arms.yaml `role_from` builds the Lead's role file (`seeded.py::lead_role`; test `forge/tests/test_seeded.py::test_lead_role_is_built_from_a_rule_file`).
- L-139: `seeded.py::quote_in` splits on `...` and the ellipsis character, pieces in order; `seeded.py::ESC_QUOTE` folds an escaped quote; the judge head names the rule; test rows marked `L-139` in `forge/tests/test_seeded.py`.
If your reading of the code contradicts one of these, say so in the draft: it becomes a node.

## Known artifacts

- `measure/seeded/EXAMS.md`: sections 6, 7, 8 and Part B steps 9 and 10 are the contract of what the operator does; every sentence there that says NOT BUILT for L-124, or describes L-122's trap, is rewritten by the node that builds it (name the passages by their bold lead-in words, never by a line number).
- `measure/seeded/arms.yaml`, `measure/seeded/forge/sets.yaml`: data rows; a node that needs a new row field says so and names the loader check.
- `forge/tests/test_seeded.py`, `forge/tests/test_arm_prepare.py`, `forge/tests/fixtures/` (`harness.py`, `refusing_arm.py`): the test worlds.
- `measure/runs/forge-roles/all-20261202/` (`outage-runs.txt`, `adjust.py`, `result.md`, `status.py`, `summarise.py`): the record of the one exam that met outages; `adjust.py` is that exam's record only and is not a model.
- Earlier design text on these nodes: `forge/specs/20261202-exam-guide-draft-2.md` and `forge/specs/20261202-exam-guide-draft-3.md` (nodes J1, L-124 and the guide's forks).

## Constraints

- One file, one builder at a time: order the nodes so that each is one dispatch (file, function, expected behaviour, one test per item), and say which nodes may share a dispatch. `arm.py` and its test are a separate file pair: say whether node 6 can be built beside the seeded.py nodes (disjoint owns) or not.
- Committed result folders under `measure/runs/forge-roles/` are records: a node never rewrites them, and `score` of an old finished folder must still print (name the old-folder edge of every node: a row with no new fingerprint field, a folder with no new file).
- Local tests are the narrow targets only (`python -B -m pytest forge/tests/test_seeded.py -q -p no:cacheprovider` and the like); the DoD of each node is one such command with its expected rows.
- No harness name in code; no new document; EXAMS.md is the one guide.
- `measure/tools/seeded.py` and `measure/tools/arm.py` are mechanism paths (`forge/tools/dispatch.py::MECHANISM`, `forge/mechanisms.json`): say per node whether it adds or alters a mechanism row.

## Readers (measured by the Lead)

Command: `python -B forge/tools/dispatch.py context --all --owns measure/tools/seeded.py measure/tools/arm.py forge/tests/test_seeded.py forge/tests/test_arm_prepare.py measure/seeded/EXAMS.md` at HEAD c6b645a1. Hit counts of readers outside the owns: seeded.py 113, arm.py 108, test_seeded.py 69, test_arm_prepare.py 0, EXAMS.md 59. Less the records (`forge/archive/`, `forge/specs/`, `logs/`, `measure/runs/`), the live readers are:

- `measure/tools/seeded.py`: forge/baselines/suppress.json, forge/calibration.md, forge/mechanisms.json, forge/refs.json, forge/tools/journal.py, measure/tools/price.py
- `measure/tools/arm.py`: factory/cmd/factory/project_test.go, factory/tools/pages_check/pages_check.go, forge/mechanisms.json, forge/refs.json, forge/tests/fixtures/refusing_arm.py, forge/tests/test_score.py
- `forge/tests/test_seeded.py`: forge/baselines/suppress.json, forge/refs.json, forge/tests/fixtures/harness.py, forge/tests/fixtures/refusing_arm.py
- `measure/seeded/EXAMS.md`: forge/calibration.md, forge/worklist-rows.yaml

Also readers by data, not by name: `measure/runs/forge-roles/all-20261202/status.py`, `summarise.py` and `run_exam.py` read run rows and the result base's layout (Part B step 1 copies them into every new report folder): a node that moves a run folder's layout or a row's fields says what those copies must change, as an EXAMS.md edit.

## Facts (measured 24.12.2026 at c6b645a1)

- `grep -n "outage\|permission_denials" measure/tools/seeded.py` -> no line (positive control of the same form: `grep -n "residual" measure/tools/seeded.py` -> 9 lines): no outage handling exists.
- `seeded.py::days_of` is `sorted(os.listdir(base), key=day_key) if os.path.isdir(base) else []`.
- `seeded.py::build` returns `{"tree": doc["export"]["sha"], "rules_bundle": digest(sorted(files.items())), "task": digest(pairs)}`.
- `seeded.py::HEAD_DIGEST` hashes JUDGE_HEAD, INTACT_PREAMBLE, CATCH_PREFIX, ITEM_LINE, OUTPUT_FRAME and READER.
- `find measure/seeded -name residual.txt` -> `measure/seeded/forge/builder/residual.txt` only.
- `arm.py::harness_argv` returns `[exe] + rec["harness"][1:] + ["--model", ...] + ["--mcp-config", ...]` (+ `--resume`).
- Память: экзамен; сбой чтения; судья; остаток; усилие / outage; residual; judge head; fingerprint; effort; days_of -- не искали: `python -B forge/tools/memory.py find ...` refused, `memory folder /home/user/memory-archive is absent` (the cloud clone has no memory archive; environment check is outside this session's reach).

## Hand-back

The draft file, whole, at the `handoff:` path: section 1 (scope, invariants, variety), one card per node (file, function or field, expected behaviour, edges with the invariant each protects, the old-folder edge, test rows strongest first, the DoD command), the EXAMS.md passages each node rewrites, the reuse lines, the readers answered, the forks with a recommendation each, the small choices closed, the trail. Cap 40,000 bytes; `decomposable:` before it is passed.
