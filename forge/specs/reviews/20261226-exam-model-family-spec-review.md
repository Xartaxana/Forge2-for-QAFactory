# Plan review: seeded.py takes model families (D-143CWD (b)), spec t-11113JHC at eaf574d1

task t-11114JHC, critic. Read as a plan (the spec changes the meaning of `bound`, the arms rows' `model`, `launch.judge_model`). Lead rulings F1-F4 (a) taken as decided.

## Verdict

- spec 20261226-exam-model-family-spec.md: blocker -- three findings block the dispatch (F1 the set's `name` rebound to the model name, F2 a false price claim that goes into EXAMS.md, F3 a test table the branch cannot carry); the rest are fixes of this round. The design (probe through `judge_command` and arm.py, fail closed, exact id downstream) holds.
- failure_class: spec
- edges both worlds (E1-E6): fit_with_fixes -- each decided rightly; E3 misses the limit-exit case (F6), E6's judge side is silent on judge rows with no fingerprint (F5).
- field meanings restated: fit -- I-4 and 7.1 restate the three fields as families, `exams[].model` as the exact id; no reader of the old meaning is left (Spot-checks 4).
- premises reproduced: fit_with_fixes -- the canary premise and the `unmeasured: model (` prefix reproduce; "the probe is priced in collected.json" does not (F2).
- readers answered: fit_with_fixes -- part 11 answers each line; its stale-base line was not measured: `base 9111f9a4 is origin/main: no` (origin/main 5f90202e; the drift touches none of the owns, Trail 6).
- forks consistent with evidence: fit -- F1 (a) to F4 (a) match the code read; F4's EXAMS sentence over-claims status.py (F8).
- Q4 class completeness: fit_with_fixes -- EXAMS neighbours missing (F8).
- Q5 tests: blocker -- F3; row 3 tests config (F12); row 5 has no red-before (F12); label contradiction (F4).
- Q6 duplication: fit_with_fixes -- F10.
- Q10 architecture / VARIETY: fit_with_fixes -- the variety line claims more than the code holds (F7); the refusals are D-143CWD (b)'s decided fail-closed with a road (`--model <exact id>`), not a VARIETY breach.
- Q12 one road: fit_with_fixes -- F7 (id grammar in code).
- otherwise: fit_with_fixes -- cases tried: a probe that hits a limit (F6); a cut folder with a fingerprint-less judge row (F5); an id of another grammar (`gpt-6.3-astra`, F7); `--model Opus` (F4); `judge` with no `judge_model` (F11); a same-family side call (refused, right); a family name with an endpoints row (unprobed, right).
- class completeness: axes walked: sibling axis 1 (one road: the family test in run_model, served_model and arm.py::card_values_why; the harness-answer reader arm.py::from_json); the readers of the exact id (spec_for, arm.fingerprint, shape_role, arm_rows, matches/reusable/judged_now, participant, judge_models); resume_why both sides; due; every EXAMS sentence naming a model id.
- probe: none -- plan gate, no code.
- replacement texts: F1, F2, F4, F5, F8, F9 re-read; not re-read: none.

## Findings

F1 (blocks dispatch) spec part 3 step 1 (line 74) vs steps 2, 3, 7, 8 (lines 75-81). `name, source = run_model(...)` rebinds `name`, which in `::run` is the set (`name = check_set(a.set)`), read after it by `task_ids(a.root, name)`, `check_steps`, `Exam(a.root, role, doc, keys, name)`, `resume_runs(a.root, name, ...)` and `claim_dir(.../RUNS_REL/name)`. Input `run --set critic` with bound `opus` -> keys of set `opus` -> `Refuse` (no such set), or folders under `forge-roles/opus`. Fix: "1. `given, source = run_model(...)`; step 4 `model = served_model(ex, given, source)`; the set's `name` keeps its meaning in steps 2, 3, 7 and 8."

F2 (blocks dispatch: a false sentence for EXAMS.md) part 2 (lines 63, 67) and 7.2 (line 125). The probe's status is always `unmeasured: model (row <family>, reported <id>)` (its spec model is the family); `arm.py::run_why` returns `unmeasured: run unmeasured` for any non-measured run before pricing, so `collected.json` holds `tokens` and `harness_cost` but `price` is never a figure (witness, Trail 4). Replacement, part 2: "`::call_arm` then runs `arm.py collect`: the probe's `collected.json` holds its `tokens` and the harness's own `harness_cost`; its `price` is `unmeasured: run unmeasured` (its status is `unmeasured: model` by design), so the probe has no list price." 7.2: "...the probe's files stand under copies_root, its tokens and `harness_cost` in its `collected.json`; it has no `price` and is not in status.py's total."

F3 (blocks dispatch) part 0 line 21 vs part 8 line 161. Branch over main: 0 code, 0 test lines (only the spec). Plan: code about 70, tests about 110 (the spec's own estimate) -> over forge/TESTING.md item 5 by about 40; line 161 ("stays within the branch's code") contradicts line 21. Rows to cut, weakest first: (1) row 3's extension (F12); (2) row 8 (three controls on unchanged results, equivalence witnessed, Trail 4); (3) row 5 (an internal function, no red-before; keep one row `--model claude-opus-5-6` + `family_names` -> no probe spec, in row 6's table); (4) row 4's third case (`--model Opus`, the same class as row 6's `Opus` row); (5) row 1's duplicate classes: `arm.py refused (x)` (status not ok, as `harness exit 1`) and `modelUsage []` (unreadable answer, as `not json`); (6) row 2 (c). Remaining about 75, estimate, not verified; the builder reports the rest `tests not written: ... -- over budget`.

F4 (fix, non-blocking) part 3 step 4 (line 77) vs part 8 rows 4 and 6 (lines 155, 157). `<family>` is "the list's own spelling" (part 2 step 1, C6), so `--model Opus` prints `(--model opus)`, while rows 4 and 6 expect `(--model Opus)`. Fix: rows 4 and 6 expect `model: claude-opus-5-6 (--model opus)` for `Opus` too.

F5 (fix, non-blocking) part 5 (lines 97, 101). A judge row written by `::keep_judge` from `call_arm`'s `unmeasured: arm.py absent|refused` has no `fingerprint`; "refuses when a judge row ran on another id" then refuses a same-version folder (None != jm), and `sorted({None, "claude-opus-5-5"})` in the refusal text raises TypeError (a traceback, not exit 2). Those runs are never reused anyway (their catch is `unmeasured`, `::reusable`'s `failed`). Replacement: "the judge ids are the `fingerprint.model` of the folder's judge rows that carry one; a judge row with none is not counted (its run is never reused); refuse when a counted id differs from the step's judge id; both texts list ids with a missing one shown as `none`."

F6 (fix, non-blocking; otherwise) part 2 step 5 (line 55). A probe that ends on a limit exit is refused with exit 2 and no folder; today a step started at a limit cuts (exit 3) and drivers that wait on exit 3 (main-codex-sol-20261226/run_exam.py) wait for the reset; on exit 2 they stop. Fix: when the status is in `::limit_statuses(::limit_exit(launch, fam))` the refusal reads `model probe <fam> (<source>): the probe hit a limit (<status>); no folder was claimed: run this step again after the reset, without --resume`, and 7.2 adds that sentence to Part B step 6 (drivers).

F7 (fix of this round, non-blocking; Q12/Q10) part 1 line 33, part 2 line 65. The variety line says the harness is held by data keys, "never by a harness or model name in code"; `::family_of` hard-codes Claude Code's id grammar `<vendor>-<family>-<version>` (`gpt-6.3-astra` -> `6.3`, Trail 4), and the arm family is asked of the judge's harness (`judge_command`), right only while `command` and `judge_command` are one harness and provider. No false pass (another grammar refuses: no id of the family). Fix: correct the variety line to name both limits and their outcome (refusal; road: the exact id, D-143CWD (d)); the Lead chooses (a) a data key for the id grammar or (b) keeping it as a named exclusion whose carrier the Architect asks of the owner (D-143CWD is a decision, not the owner's word) as a proposed node, owner: Lead.

F8 (fix, non-blocking; Q4) part 7.2. Missing or wrong neighbours: (a) F2 (a) as ruled owes a sentence and 7.2 has none; add to Part B step 11: "`due` compares family names only and does not see a newly served version of a family (5-5 examined, 5-6 served); the exam takes the served version at its next run." (b) Part B step 6's launch example passes `'claude-opus-5-5'` and reads `run_exam.py <model id>`: an instruction, not a record; it drives exams on the old exact id against W-838CWD: make it `'opus'`, `<model: a family or an exact id>`. (c) Step 7's added sentence: status.py prints the first arm row's model only, not the judges'; replacement: "every folder of this exam holds one arm `fingerprint.model` (status.py prints it per folder) and the table's `snapshot:` line names one judge id; two exact ids of one family among the folders, or two judge ids: the version changed mid-exam...". (d) 10.1 step 4 "a reported id other than `--model`" -> "other than the step's `model:` id".

F9 (fix, non-blocking) part 3 line 71. Today's refusal text "not an exact model id (empty, or a family name; ...)" would claim a check the body no longer makes, and the spec gives no new text while RUN_MODEL's `--model ''` row pins a fragment. Fix: `%s %r: no model name (empty or not text)`; the RUN_MODEL row's fragment becomes `--model '': no model name` (a rewritten row, named).

F10 (fix, non-blocking; Q6) part 2 steps 5-6. The probe walks `raw.txt`'s `models_key` itself; arm.py::from_json is the reader of a harness answer: take the ids from `arm.from_json(spec, raw)[2]`. The case-insensitive family test appears at steps 1 and 6 and at arm.py::card_values_why: one seeded helper for both steps.

F11 (fix, non-blocking) part 3 line 85. In `judge` with no `judge_model` the name comes from the arms rows but the source reads `arms.yaml launch judge_model`; use `arms.yaml rows` then.

F12 (fix, non-blocking; Q5) row 3 asserts committed config values (TESTING.md item 1: config is judged by its card's keys); no code reads `exams[].model` (grep: `exams` is read for `sha` only); move both checks to a DoD key. Row 5 names no red-before.

## Seam and class notes

- arm.py untouched; the probe goes through `::call_arm` (one road). arm.py::card_values_why keeps refusing families in measuring cards (D-143CWD (c), another node, consistent).
- Driver copies (transitive readers) pass `--model` and read `written:`/`cut by a limit:` lines; none parses `model:` (Trail 5).

## Spot-checks (the dispatch's three questions and premises)

1. `unmeasured: model (` is correct against arm.py::model_status: it is emitted whenever the reported keys differ from `[spec model]`, which is every good probe (witness: `unmeasured: model (row opus, reported claude-opus-5-6)`); collect keeps the launch status (RUN_KEYS) and `::collected` keeps the row on a collect refusal; every other `unmeasured:` status refuses; `measured` arises only when the harness reports the family string, refused at step 6. Cost: F2.
2. `family_of` and side calls: another family's id is never counted (its second dash token differs); a same-family id of another version beside the served one gives "several ids" -> refusal, which matches arm.py (model_status demands one key, so those arm runs would be unmeasured anyway). The canary rows on origin/main report one key (`claude-opus-5-6`). The limit is the grammar (F7).
3. Moving `Exam(...)` before the probe breaks no reader: `limits` (read by `::run_once`, `::close`) and `endpoint` (read by `::spec_for` only for `command`, never by the probe's `judge_command` spec) are set at step 8, before `run_tasks`; `out`, `resume`, `repeat` are read only after `claim_dir`; `prior`, `copies`, `stamp` come from init, as the probe needs. Only the day of `claim_dir` comes from a stamp taken a probe earlier (a probe across UTC midnight names the earlier day), cosmetic.
4. Reproduced: `::same_model` old vs `family_of` form agree on 120 input pairs (0 mismatches); the readers of the exact id read `fingerprint.model` (seeded.py lines read: participant, judge_models, judged_now); `bound` read by code only in `::run_model` and `::due` (positive control: the grep hit both).

## Trail

1. Read: CLAUDE.md; .claude/agents/critic.md; the spec whole; `words.py show D-143CWD` (decision, architect); forge/TESTING.md; forge/siblings.md.
2. seeded.py: run_model, load_arms, preflight, shape_role, Exam, claim_dir, resume_why, resume_runs, limit_exit, spec_for, call_arm, collected, ask_judge, keep_judge, judge, attempt, judged_now, reusable, arm_rows, cleanup, sessions, run, close, same_model, due.
3. arm.py: fill, run_cmd, fingerprint, model_status, from_json, outcome, session, launch, read_spec, child_env, RUN_KEYS, price_fields, run_why, collect_row, card_values_why. arms.yaml whole; sets.yaml role rows and EXAMS.md model/judge/due lines (grep); test_seeded.py fixtures, RUN_MODEL, due, data-rows and resume tests.
4. `python -B -c` (measure/tools on path): `status: unmeasured: model (row opus, reported claude-opus-5-6)`; `run_why: unmeasured: run unmeasured`; `same_model mismatches: []`; `gpt-6.3-astra -> 6.3`, `subq-savant-1.5 -> savant`, `claude-3-5-sonnet-20241022 -> 3`.
5. `git show origin/main:.../main-claude-bare-20261226/results/canary-20261226/runs.jsonl`: `bare measured claude-opus-5-6 ['claude-opus-5-6']` (x2), judges on claude-opus-5-5. Driver copies grep (`--model`, `returncode`, `== 3`): all-20261202, main-20261225, main-codex-sol-20261226, main-claude-bare-20261226.
6. `git rev-parse --short=8 origin/main` -> 5f90202e; merge-base 9111f9a4; `git diff --name-only 9111f9a4 origin/main` outside measure/runs: owner-words.yaml, two specs, two journals, measure/mybooks/seeded/runbook.md; `git diff --stat origin/main...HEAD`: the spec only, 211 lines.
