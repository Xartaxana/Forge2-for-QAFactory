# Review t-9200 (critic): spec t-9198, the single exam as one set (plan gate)

Spec: forge/specs/20261202-single-exam-one-set-spec.md at w/single-exam 2ec059e. base 2ec059e is origin/main: no (the branch w/single-exam, as the dispatch names).

## Verdict lines

- section 1 Frame (direction of error, guards): blocker -- guard 2 does not see key edits or harness changes (F2); guard 1 counts an unmeasured plant as unsolved (F3); guard 3 fails open (F5); guard 5 hides estimates (F7)
- section 2 Data model: fit -- task id `<folder>/<task>`, a single carrier for origin, steps outside the keys; every symbol cited exists
- section 3 N2: blocker -- N2.2 makes the run order part of the protocol, and the order changes the strict count (F1)
- section 4 N1: blocker -- F1 (folder race), F2, F3, F4, F5; items 1 to 3 implementable as written
- section 5 Edges, table A: fit_with_fixes -- F9 (a row with no test line)
- section 6 Readers: fit_with_fixes -- F10 (calibration R1 lands before its command exists; R2 sibling)
- section 7 Test lines: fit_with_fixes -- F9
- section 8 DoD: blocker -- F4 (two existing tests must change but the DoD forbids it)
- Forks decided: fit -- none of F1(a) to F6(a) breaks an invariant; F6(a) is the class fix
- one road: fit -- `seeded.py run` stays the only launch; a one-folder set is the special case, data rows `sets` and `reuse`/`as_role`, no exclusion
- VARIETY: fit -- an unknown set name, role or step refuses before `Exam`, naming the row; no silent default (old rows take the folder's set name, written down in section 2)
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F11 (tally re-derives seeded.py::ruler's passage count); grepped `def ruler|def outcomes|def latest|def day_key|def prior_rows`: each new reader names the existing one except tally
- CODE QUALITY: fit -- item 5 carries its own 50-line stop (`decomposable:`); nothing over 60 lines is planned
- tests: fit_with_fixes -- F4, F9; expected values of test line 1 re-derived by hand below (they hold)
- class completeness: the axes walked were reuse (old and bare, F6), the results folder (one base for every participant: race, unfinished folders), fingerprint fields vs snapshot (tree, task, harness, launch, rules_bundle, and the key that has no field), outcome kinds (caught, missed, unmeasured, void) vs table columns, and the rule-file siblings (calibration R1 and R2)
- probe: none -- plan gate, no code
- overall: blocker, failure_class: spec; blocking findings 5 (F1 to F5)

## Findings

**F1 (blocking; sections 3 N2.2 and 4 item 2). The strict count depends on participant order, and parallel runs share a folder.**
Trace with today's code: participant 1 (critic) runs `--arm new --arm bare`; on task X, bare is caught 2/2 and new is caught 2/2, so the outcomes are equal and seeded.py::adaptive runs nothing more. Participant 2 (lead) reuses bare's 2 runs; lead new misses, so adaptive tops bare up to a third run, which misses. Bare's outcome under `all` is now missed. Participant 3 (designer) reuses those 3 bare runs; designer new is caught 2/2, which disagrees with bare, so designer new gets a third run and has to be caught 3/3. Critic was credited for the same behaviour at 2/2. The solved column now depends on who ran first. Only opus has more than one participant (critic, lead, designer; sets.yaml bound), so the solved column of the opus participants, the model decision this table exists for, is the one affected.
Parallel runs: seeded.py::next_dir only tests `os.path.exists`. The folder first appears at `put_file(residual.txt)`, after Exam.__init__ has read prior_rows over every folder of `all/`. Two invocations started together get the same folder: unlocked appends (journal.append_bytes, "called with none" by seeded.py::append), and the first `finished.txt` marks a half-written folder finished. prior_rows also reads unfinished folders, so a same-model participant started while bare runs reuses part of bare and launches the rest.
Replacement, N2.2, the sentence beginning "The single exam: one run per participant": "The single exam, per model: first `--set all --role <a participant> --model <id> --arm bare --repeat 3` (bare built as `worker`, three runs on every task). Once that folder holds finished.txt, one run per participant, `--set all --role <role> --model <id> --arm new --arm bare`; it reuses the three bare runs and launches no bare. Participants, of one model or several, may then run in parallel. Never `--arm new` alone: without bare in the run, no task gets its third run on disagreement."
Replacement, N1 item 2, add: "New `claim_dir(base, day)`: as next_dir, but it creates the folder (`os.makedirs`; `FileExistsError` -> the next `-n`). run() sets `ex.out = claim_dir(...)` right after `Exam(...)` (judge() keeps next_dir: no result folder)." Table A gains: "a folder created between next_dir and the claim | the run writes `<day>-2`".
Cost: bare at 3 on all 62 tasks for 4 models is about +170 bare runs, about [private] USD (estimate, not verified: the plan's price rows times 0.7 extra runs). Scoping it to models with two or more participants (opus only) is about a quarter of that. That choice is the Lead's.

**F2 (blocking; section 1 guard 2, section 4 items 4 and 5). Guard 2 claims "a key or task fixed between participants", but its body checks only `fingerprint.task`.**
seeded.py::build: `"task": digest(pairs)` over copy_task (task.md and input/; "key.yaml never"). Input: critic is run, then a key's `catch` text is amended (as t-9199 just did for T4), then lead is run. Reused bare verdicts are against the old key and lead new against the new one, and the snapshot prints `tasks with differing bytes: none`. A sixth way in, of the same class: `fingerprint.harness` (arm.py::fingerprint). The CLI updates during a multi-hour, multi-day exam, and the snapshot names trees and judges but not harness.
Replacement, item 5: "score_rows gains `"key": key_digest(key)` with `key_digest(key) = hashlib.sha256(json.dumps(key, sort_keys=True).encode()).hexdigest()` (attempt passes ex.keys[task]; no new Exam field)". Item 4: "a prior run is reused only when its score rows carry `key == key_digest(ex.keys[task])`". The snapshot line becomes: "`snapshot: trees <...>; harness <distinct fingerprint.harness of measured arm rows, sorted, or none>; judges <...>; tasks with differing bytes: <...>; tasks with differing keys: <tasks whose rows carry more than one `key` value, a row without one counting as `unrecorded`, or none>`". Test line 1's expected snapshot: `snapshot: trees <export sha>; harness fixture 1; judges claude-opus-5-5; tasks with differing bytes: none; tasks with differing keys: none`. Table B gains a differing key and a differing harness, each listed.

**F3 (blocking; section 4 item 5 tally/table).** `not_run` counts item keys with no row. An item whose rows are all `unmeasured` or `void` (a refused arm.py, a failed judge, a rate limit after run_once's one retry) is neither solved nor shown, so a participant hit by an outage ranks lower for a reason that is not its ability.
Replacement: "tally gains `um` = item keys with rows whose seeded.py::outcomes value is neither caught nor missed". The participant header becomes `| participant | solved | not run | unmeasured | item runs caught | false alarms | passage runs marked | folder |`, with `| ... | <not_run> | <um> | ...`. Test line 1's rows gain `| 0 |` after not run, and table B gains "a participant whose only runs on one task are unmeasured -> `unmeasured 1`".

**F4 (blocking; section 8 DoD, section 4 item 4 test). A weaker builder stops here.**
(a) seeded.py::reusable after item 4 returns [] for a row without `reuse`. test_a_run_with_an_unmeasured_catch_is_not_reused passes `{"id": "old"}` and expects `["A-1", "B-2"]`, so it goes red. The DoD's "every other existing row unchanged" forbids touching it. (b) `jm = ex.doc["launch"]...` crashes on the type-built `ex` of that test, of test_only_the_old_arm_is_reused and of the new test_reuse_by_data, none of which has `doc`. `row["model"]` raises KeyError on `{"id": "bare", "reuse": True}`. (c) The prior score rows of the first test have no `judge` field.
Replacement, DoD list, add: "test_a_run_with_an_unmeasured_catch_is_not_reused: both old rows `{"id": "old", "reuse": True}`, its ex gains `"doc": {"launch": {"judge_model": MODEL}}`; test_only_the_old_arm_is_reused: its ex gains the same `doc`". Item 4 test: "ex as above with `doc={"launch": {"judge_model": MODEL}}`". judged_now reads `(s.get("judge") or "")`.

**F5 (blocking; section 4 item 4 judged_now).** "judge run ids ... that are keys of ex.prior[0]": an id missing from prior[0] is dropped, `all([])` is true, and a run whose judges cannot be found is reused as judged now. That is an unknown turned into a pass, against the guard's own purpose.
Replacement: "the judge parts of a score row are its comma-split `judge` field minus `-`, `run`, `unsure-twice` and parts starting `none:`; judged_now is true when every part is a key of ex.prior[0] whose `fingerprint.model == jm`; a part absent from prior[0] is false". test_reuse_by_data gains "score row judge `J9`, no row J9 -> []".

**F6 (non-blocking; section 1 guard 3).** "Small choices: earliest first by run id": sorted() on `stamp-task-arm-seq` puts `-10` before `-9`. Replacement: "the first RUNS by `(stamp, int(seq))`", or drop "earliest".

**F7 (non-blocking; section 1 guard 5, N2.1, item 5).** An estimated step is listed only in N2's hand-back, so the owner reading `by step` cannot tell an estimate from a carrier. Replacement, N2.1: "the row `all` gains `"estimated": [<step keys whose carrier is estimate>]`"; check_set_rows: "`estimated` a list of step keys of the row"; by-step rows: `| ... | <k> | <s> of <n_k> | <rc> of <rr> | <e> estimated |`.

**F8 (non-blocking; item 5 snapshot judges).** The judge models are read from the chosen folders' runs.jsonl, and seeded.py::reuse copies only the arm rows, never their judge rows. Replacement: "judges = fingerprint.model of the runs named in the chosen score rows' judge parts (F5's parsing), looked up in every runs.jsonl under the base".

**F9 (non-blocking; sections 4 item 1, 5, 7).** (a) test_set_rows rows are "(sets value, exit, fragment)" run through `--set duo --role critic`, but table A rows need other argv (`--set nothing`, `--role Scout`, `--set critic`). Replacement: "rows (sets value, argv tail after `run --root root`, exit, fragment)". (b) Table A row `--table --rule majority` has no test line. Add it to test line 2. (c) Test line 1: "(a count that differs: the builder derives it from the rows and says so)" lets the output become the expected value. Replacement: "a count that differs is a defect reported in the hand-back, never an edited expectation". I derived every count by hand below.

**F10 (non-blocking; section 6, F5).** N2 merges first and puts `--role` into calibration R1, which argparse refuses until N1 merges. Replacement: move `forge/calibration.md` from N2's owns to N1's, with the R1 command as in F1's two steps. Sibling R2 ("runs the builder and critic sets now (M1) or the designer and Lead sets (M2)") names the retired road too. Replacement: "runs the builder and critic (M1) or the designer and Lead (M2) as participants of set `all`".

**F11 (non-blocking; item 5).** tally's `k`/`q` and `fa` re-derive seeded.py::ruler's `marked`/`false`. Replacement: "one helper `passage_marks(rows, passages)` -> (marked rows, seen rows), used by ruler and tally; ruler's line bytes unchanged (DoD old-folder check)".

## The Lead's two questions

(a) Wall time and parallel runs. Participants of different models in separate invocations: the copies folder (`<copies_root>/forge-roles/all/<stamp>`, microseconds) and the session cleanup prefix are distinct. There is no journal lock (seeded.py::append takes none). prior_rows over the other model's folders is harmless (fingerprint.model differs, so nothing matches). The one hazard is the shared base `all/`: the same-day folder race of F1, closed by claim_dir. Same model: safe only after bare has finished, and only when bare already holds 3 runs per task (F1's bare-first step). Each participant then runs `--arm new --arm bare`: reuse only reads, launches no bare, and adaptive tops only new. Without --repeat 3, parallel participants top bare up independently and the table's bare row is the latest folder's. Rough wall at 46 to 65 s per arm run, serial: about 3.4 h for the bare step, then about 2.6 h for each participant (62 x ~2.3 new runs), so about 6 h with the opus participants in parallel against about 11 h one after another (estimate, not verified).

(b) `--arm new` alone, with bare taken at score time: not the same table. seeded.py::run_task: `reference(got)` is old when bare is absent, `ref not in got`, so adaptive is skipped and new never gets its third run on disagreement. Under `all`, a third run can only turn caught into missed, so such a participant is inflated against one run with both arms. With bare already reused (F1), `--arm new --arm bare` costs no bare launch, so nothing is gained by dropping it.

## Seam and class notes

- N2 and N1 owns are disjoint and complete for every change named, plus F1, F2, F3, F5, F7 (all in N1's files; F7's list in N2's sets.yaml) and F10's move.
- Old folders: score without `--table` is today's path (seeded.py::score unchanged, the `role`/`key` fields only on new rows, report ignores extra keys). Edge 5 holds.
- W-257: rules come only from `--role`. W-200: repeated() unchanged, reused runs count. P27: an unnamed plant's step is the builder's proposal accepted by the Lead (F2(a), the judgment row of section 1), and F7 makes that visible to the reader.
- Edge 1 apart from F4: items 1 to 3 and 5 name the function, the order and the refusal texts.

## Spot-checks

- Symbols, read at 2ec059e: seeded.py::check_set, load_key(root, role, task), tasks_of, fields, check_ids, ALWAYS holds `measure/seeded`, shape_role keeps the front matter (C1 holds: the bare row puts `.claude/agents/<role>.md`), lead_role/LEAD_HEAD write the role name, exam_sha reads `exams[-1].sha`, load_sets reads only `roles` and ignores other top-level keys, repetition splits the stamp at the first `-`, reference, matches, outcomes, residual_of, day_key, once, spec_for, check_packets(root, role, tasks), Exam(root, role, doc, keys). test_seeded.py: world, lay, TREE, REFUSALS, test_run_model monkeypatching run_task, test_only_the_old_arm_is_reused, test_three_exams_with_reuse, test_two_arms_without_old, test_data_rows_of_the_new_sets. All exist as cited.
- C2 holds: reusable's comment "bare too: an earlier bare run had another judge and more runs".
- Counts: key.yaml 62, task.md 62, items 88, intact 61 (python over the key files, below). The spec cites "60 passages" (the Lead's facts) and "87 before T10": T10 is already in the tree, so 88 now. The N2.1 test expectation `88 88 [] []` stands.
- Test line 1 counts derived: 2 items and 2 passages (critic/T1, scout/T1, each T1.D1 and I1). critic new vs bare disagree (fixture: bare misses), so both go to 3 runs per task: new 6 of 6, bare 0 of 6, the passages 0 of 6 (the fixture judge prints `I1: missed`). The bare row's folder is day2 (reuse records copies). Steps: step 1 for critic/T1/T1.D1, `none` for scout. Judges claude-opus-5-5 (no judge_model in the world doc, so the run's model).
- Negative claim "no hook, factory file or agent file reads these files": not re-run (the spec gives the control `ratchet` 197 hits). Reader answers checked against seeded.py lines read.

## Trail

- Read whole: the spec, the plan, measure/tools/seeded.py (1-1338), measure/seeded/arms.yaml. Read in part: arm.py 225-249 (fingerprint, compare), test_seeded.py 40-149, 181-202, 300-366, 705-864, journal.py (Grep `def append_bytes|lock`), EXAMS.md (Grep of section 6/7 lines), calibration.md (Grep `seeded`: R1, R2).
- `git log --oneline -3` -> `2ec059e Spec of the single exam as one set ...`; `git status --porcelain` -> empty.
- `ls measure/seeded/forge/*/*/key.yaml | wc -l` -> 62; task.md -> 62; python sum of items/intact -> `88 61`; `ls measure/seeded/forge/architect` -> T1..T10; `ls measure/runs/forge-roles/*/` -> critic 20261201 and architect 20261201 present (the DoD's old-folder commands have their folders).
- python over sets.yaml: top keys `['schema', 'roles']`; bound: critic, lead, designer opus; scout, builder sonnet; architect fable.
