# seeded.py: the exam names model families and runs on the exact id served (D-143CWD (b), t-11113JHC)

Decision D-143CWD part (b), on the owner's words W-838CWD ("always take the new models into the exam automatically") and W-839CWD ("the latest model everywhere"); L-676CWD. Base: worktree t-11113JHC. One builder card. Forge-only measure tool; no factory path.

## Revision r1

Fix round of review forge/specs/reviews/20261226-exam-model-family-spec-review.md (t-11114JHC, F1-F12) under the Lead's rulings (forks F1-F4 (a); F2 unpriced, no machinery; F6 exit 3; F7 one helper, a true variety line). Section 1 changed: rewritten whole.
- F1 -> `run` keeps the set's `name`; model name `given`, exact id `model` -> part 3 steps 1, 4.
- F2 -> probe: `tokens`, `harness_cost` in `collected.json`, no `price` figure, not in status.py's total; no machinery -> part 2 (Cost), 7.2 (Command).
- F3 -> rows 3, 5, 8, 2 (c), row 4's third case, row 1's two duplicates cut; row 5's exact-id case into `test_run_model`; tests about 72 vs code about 80 -> part 0, part 8 (Volume).
- F4 -> `--model Opus` expects `(--model opus)` -> part 8 row 4.
- F5 -> fingerprint-less judge rows not counted; a missing id shown `none` -> part 5.
- F6 -> probe on a limit exit raises `Limit`: exit 3, no folder, rerun the same command after the reset; drivers' handling stated -> part 2 step 5, part 3 (`main`), 7.2 (Part B step 6), part 8 row 1.
- F7 -> `family_name` (the one case-insensitive test) and `family_of` (Claude Code's grammar, named); variety line names both limits and outcome; fork F5 -> parts 1, 2, 10.
- F8 -> EXAMS.md (a) `due` at Part B step 11; (b) step 6 example `'opus'`; (c) step 7 text as given; (d) 10.1 step 4 -> 7.2.
- F9 -> refusal `%s %r: no model name (empty or not text)`; RUN_MODEL row rewritten -> part 3, part 8 row 4.
- F10 -> ids by `arm.from_json(spec, raw)[2]` -> part 2 step 5.
- F11 -> `judge` with no `judge_model`: source `arms.yaml rows` -> part 3 (`judge`).
- F12 -> committed values checked by a DoD command, not a test -> part 0 (DoD).
- D1 (designer) -> r0's `<stamp>/out/model/<pid>` was false (`side(ex, "model", pid)` is `<stamp>/model/<pid>`); now `side(ex, "out", pid)` -> part 2 step 3, C8.
- D2 (designer) -> review F6's "without --resume": a probe limit claims no folder, writes no `resumed.txt`, the cut folder stays resumable: "run the same command again" -> part 2 step 5.

## 0. Manifest

- designer: resubmission t-11113JHC (this file)
- owns (the builder): `measure/tools/seeded.py`; `forge/tests/test_seeded.py`; `measure/seeded/arms.yaml` (the three rows' `model`, `launch.judge_model`); `measure/seeded/forge/sets.yaml` (the six `roles.<role>.bound` values only); `measure/seeded/EXAMS.md` (the sentences of part 7.2).
- not owned: `measure/tools/arm.py` (unchanged, the brief); the per-exam driver copies (their duty: a sentence of EXAMS.md, 7.2); Codex rows, `.codex/`, `.claude/settings.json` (D-143CWD (a), (d)).
- test: (strongest first; part 8 holds each)
  - test: forge/tests/test_seeded.py::test_family_probe_refuses
  - test: forge/tests/test_seeded.py::test_resume_refuses_a_folder_of_another_version
  - test: forge/tests/test_seeded.py::test_family_resolves_once_for_the_whole_run
  - test: forge/tests/test_seeded.py::test_run_model
  - test: forge/tests/test_seeded.py::test_judge_subcommand_resolves_the_judge_family
- DoD: `python -B -m pytest forge/tests/test_seeded.py -q -k "family or run_model or resume or judge or due or data_rows"` green, its tail in the hand-back; each red-before of part 8 shown red before the change (one run named per test), green after; controls named as such; no test starts a harness; after the data move this data check prints `[]`, exit 0: `python -B -c "import sys; sys.path.insert(0, 'measure/tools'); import seeded; d = seeded.load_arms('.'); s = seeded.load_sets('.'); f = [x.lower() for x in d['launch']['family_names']]; v = [r.get('bound', '') for r in s.values()] + [r['model'] for r in d['arms']] + [d['launch']['judge_model']]; bad = [x for x in v if x.lower() not in f] + [e.get('model', '') for r in s.values() for e in r.get('exams', []) if e.get('model', '').lower() in f]; print(bad); sys.exit(1 if bad else 0)"` (worktree root); `python -B forge/tools/refs.py check` green after the EXAMS.md edits; `git diff --stat origin/main...HEAD` only the owns; commit text read for Cyrillic; a draft PR so CI runs the full sets.
- manifest-skip: factory invariants, `project differs:`, `free agent:`, `otherwise:` -- measure/tools is the forge's exam tool, not `factory/`; no factory/RULES.md line touched; the cases stand as edges E1-E6.
- estimate (not verified; what the node brings): seeded.py about 80 (PROBE_TASK 1, `Limit` 3, `family_name` 4, `family_of` 4, `served_model` 30, `Exam.served` 1, `run_model` 5, `run()` 12, `judge()` 4, `resume_why` 10, `resume_runs` 2, `same_model` 1, `main` 3); data 10 values; EXAMS.md about 11 sentences; tests about 72: within forge/TESTING.md item 5.

## 1. Scope, edges, invariants, variety, owners, direction of error

Scope: edges E1-E6 (parts 2-6); the data move (7.1); the guide (7.2). Non-goals (the brief): no exam run, no real harness call; old `exams` entries, task inputs and run records naming 5.5 ids stay (D-143CWD (e)); Codex rows and `.codex/` untouched.

Edges, each with its invariant and its test (part 8):
- E1 a family name (bound, `--model`, arms rows) is resolved once per step to the served exact id before the first launch -> I-1, I-3 -> test 3 (`test_family_resolves_once_for_the_whole_run`), test 4 rows `opus`/`Opus`.
- E2 an exact id passes unprobed; it is the road back from every refusal -> I-3 -> test 4 row `--model claude-opus-5-6` with `family_names` (0 probes).
- E3 a probe that errs, reports no id or several ids of the family, or hits a limit, stops the step before any launch with no result folder -> I-2 -> test 1 (`test_family_probe_refuses`).
- E4 the judge's family resolves the same way, one probe shared with the arms when one family -> I-1, I-3 -> test 3 (1 probe for one family, 2 for two), test 1 row 7, test 5 (`judge`).
- E5 an endpoints model is not probed, even when its name is a family name -> I-3 -> test 4 row `opus` with an `endpoints` row (0 probes, the endpoint check speaks).
- E6 versions never mix: a resume across versions refuses; `exams[].model` keeps the exact id; `due` keeps its meaning -> I-1, I-4 -> test 2 (`test_resume_refuses_a_folder_of_another_version`); the DoD data check; `test_due_family_name` (unchanged rows, control of the `family_of` rewrite).

Invariants:
- I-1 (one run, one version; D-143CWD (b)): a family is resolved ONCE per `run` or `judge` step, before its first arm or judge launch; every launch spec, fingerprint, run row, score row, lot and table of that step carries the exact id; arm.py's comparison of the reported id (`arm.py::model_status`) stays.
- I-2 (fail closed before money): a probe that errs, reports no id of the family or several, or reports a family name, refuses the step (exit 2) before any arm or judge launch; a probe on a limit exit cuts it (exit 3) at the same point; either way no result folder is claimed, no row is written to any `runs.jsonl`/`scores.jsonl`/`lot.json`, sets.yaml is not touched.
- I-3 (one road): the probe is a launch like any other, through `::call_arm` and arm.py (C2-6 K6, I7) with the row's `judge_command`, its answer read by `arm.from_json`; arm and judge models are resolved by one function, called by `run` and `judge`. Data alone decides what is probed: a name in `launch.family_names` (case-insensitive, helper `family_name`) with no `launch.endpoints` row (AR-1).
- I-4 (records keep exact ids): `exams[].model` holds the exact id that ran; `bound`, the arms rows' `model` and `launch.judge_model` hold families.

Variety walk (frame spec section 1): `variety: none -- measure/tools serves no project, surface or stand`. Its one axis, the harness, is held by data keys (family_names, endpoints, judge_command, models_key, text_key, limit_exit) with two limits in code, named with their outcome:
- the id grammar: `family_of` reads Claude Code's `<vendor>-<family>-<version>` (claude-opus-5-6 -> opus) only. An id of another grammar (`gpt-6.3-astra` -> `6.3`) yields a token that is not the family asked: it is simply not of that family, the probe refuses "no id of family" (fail closed), never a false match (a match needs the second dash token to equal the family, which is that family by the grammar). Road: the exact id (unprobed, E2; D-143CWD (d) for Codex).
- one harness: the arm family is asked of `judge_command`'s harness; right while `command` and `judge_command` run one harness (both start `claude` in arms.yaml, read). Where they differ the judge's harness resolves it; road: the exact id. Ruling on both: fork F5.

Owners and classes of the checks added or altered, all owned by data (code): probe refusals (error, no id, several ids) presence; probe on a limit exit (exit 3) presence; "the reported id is a family name" shape; `::run_model` "no model name" shape; `::resume_why` arm and (new) judge ids against the step's xref; the DoD data check (families in bounds, rows, judge_model; none in `exams[].model`) shape; `::same_model` unchanged meaning, xref.

Direction of error. `::run_model` turns from a gate refusing a family into a road that spends a probe and sets the model of every paid launch. A false refusal costs one probe and a rerun with an exact `--model` (E2); a false pass makes every run `unmeasured: model` after it was paid for, or measures a version nobody chose. The design errs toward refusal (error status, unreadable answer, zero or two ids of the family, an id that is a family name). Adversarial inputs (part 8 rows): `opus` reported itself; two ids of the family; only another family's id; another family's id beside the right one (ignored); exit 1; non-JSON; a limit exit; `--model Opus`; a family name with an endpoints row; judge family failing beside an exact arm model; a resume across 5-5/5-6 on the arm and the judge side; a fingerprint-less judge row (part 5).

## 2. The probe (E1, E3): what it calls and what it reads

The brief's unknown (the probe's argv) is answered by reading arms.yaml `launch.judge_command`, `arm.py::fill`, `::run_cmd`, `::launch`, `::from_json`, `::model_status`; the served ids are the brief's facts (D-143CWD; the canary's `claude-opus-5-6`); haiku and fable are measured by the probe at run time, failing closed.

New in seeded.py:
- `PROBE_TASK = "Reply with the one word: ok"`; `class Limit(Refuse)` (a step cut before any launch; part 3, `main`).
- `family_name(launch, text)`: the `launch.family_names` entry equal to `str(text).strip()` case-insensitively, in the list's spelling, else None: the one case-insensitive family test (steps 1, 6).
- `family_of(mid)`: `mid.split("-")[1] if "-" in mid else mid`; its docstring names the grammar and the no-false-match outcome (part 1); `::same_model` reads it.
- `Exam.__init__`: `self.served = {}` (family -> exact id). The test helper `exam()` (built by `__new__`) never calls `served_model`.

`served_model(ex, name, source)` -> the exact id, or raises:
1. `launch = ex.doc["launch"]`; `fam = None if name in launch.get("endpoints", {}) else family_name(launch, name)`; `fam is None` -> return `name` unchanged (E2, E5).
2. `fam in ex.served` -> return `ex.served[fam]`: one probe per family per step, the arm and the judge sharing it (E4).
3. `pid = "%s-model-%s" % (ex.stamp, fam)`; cwd `os.path.join(ex.copies, pid)` with `task.md` = PROBE_TASK (`put_file`), appended to `ex.trees` (`::cleanup` deletes it after a complete step); out `side(ex, "out", pid)` = `<copies>/out/<pid>` (D1).
4. `spec = spec_for(ex, fam, pid, "model", {"tree": "none", "task": digest([("task.md", PROBE_TASK.encode("utf-8"))]), "rules_bundle": "none"}, "judge_command")`; `row = call_arm(spec, cwd, out)`. `spec_for` attaches no endpoint env to a `judge_command` spec.
5. `where = "model probe %s (%s)" % (fam, source)`; `status = row["status"]`. Then, in order:
   - `status in limit_statuses(limit_exit(launch, fam))` -> raise `Limit("%s: the probe hit a limit (%s); no folder was claimed: run the same command again after the reset" % (where, status))` (F6, D2). `fam` has no endpoints row, so the codes are the launch row's `limit_exit`; the Claude row names none today (trail), so a Claude probe at a limit refuses as every Claude step at a limit does today.
   - the answer: `models = arm.from_json(spec, text_at(os.path.join(out, "raw.txt")))[2]` when `status == "measured"` or starts with `"unmeasured: model ("` (a family against a full id, by design: `::model_status`), else `{}` (F10; non-JSON, no `text_key` text or a non-dict `models_key` give `{}`).
   - `not models` -> `Refuse("%s: the probe failed (%s); nothing launched, evidence in %s" % (where, status[:200], out))`.
6. `ids = sorted(models)`; `mine = [i for i in ids if family_name(launch, family_of(i)) == fam]`; ids of other families are ignored (named in the refusal text only).
   - `len(mine) == 0` -> refuse `<where>: the harness reported no id of family <fam> (reported: <ids joined by ", ">)`;
   - `len(mine) > 1` -> refuse `<where>: several ids of family <fam> (<mine>); one run never mixes versions`;
   - `family_name(launch, mine[0])` -> refuse `<where>: the reported id <id> is a family name`.
7. `ex.served[fam] = mine[0]`; return it.

The probe's command, `judge_command` filled by `arm.py::fill`, for `opus` today: `["claude", "-p", "--model", "opus", "--effort", "medium", "--tools", "", "--output-format", "json", "--no-session-persistence", "Reply with the one word: ok"]`, cwd the probe folder, env the parent's less EFFORT_ENV (as every judge call). arm.py runs `version_command`, then the session, writing `raw.txt`, `out.txt`, `run.json`; `::call_arm` then runs `arm.py collect`. The id is read from the harness's own report, never echoed from `{model}`.

The probe writes under copies_root only; no row in any result folder (`::cut_runs`, `::resume_why` would read it as an arm run).

Cost (F2). One short call. Its `collected.json` holds `tokens` and the harness's `harness_cost`; its `price` is `unmeasured: run unmeasured` (`arm.py::run_why`, any status not `measured`; the probe's is `unmeasured: model (...)` by design): no list price; not in status.py's total (it sums `runs.jsonl` rows). No one-line road to price it: the spec model would need the exact id before the probe learns it, and `run_why` reads the status first. Size: estimate, not verified (a few thousand input tokens); the Lead reads `harness_cost` after the first family step.

## 3. `run`, `judge`, `main`: where the resolution sits (E1, E2, E4)

`run_model(root, role, given, rows, doc)` keeps choosing the NAME (`--model`, else `bound`, else the rows' `model`) and refusing an empty or non-string one: `"%s %r: no model name (empty or not text)" % (source, model)` (F9); no family refusal, no print; returns `(name, source)`; docstring: "a family name is resolved later by `served_model`, after every free check".

`run(a)`, new order (only the lines named move or change; `name` stays the set throughout, F1):
1. `given, source = run_model(a.root, role, a.model, rows, doc)` where `model = run_model(...)` stands; the `rows = [dict(r, model=model) ...]` line moves to step 6.
2. `keys`, `check_steps`, `preflight`, `check_packets`, `set_residual` as today, on `name` (free checks first; none reads the model; `preflight` checks copies_root before the probe writes there).
3. `ex = Exam(a.root, role, doc, keys, name)` moves here (stamp, copies path).
4. `model = served_model(ex, given, source)`; print `model: <model> (<source>)` (today's line) or, resolved, `model: <model> (<source> <family>)`, the family in the list's spelling (`--model Opus` -> `(--model opus)`).
5. `jm = doc["launch"].get("judge_model")`; when set: `jm = served_model(ex, jm, "arms.yaml launch judge_model")`, `ex.doc = doc = dict(doc, launch=dict(doc["launch"], judge_model=jm))`, and a resolved one prints `judge model: <jm> (arms.yaml launch judge_model <family>)`. Unset: the judge takes the run row's model, already exact (`::ask_judge`, `::reusable`).
6. `rows = [dict(r, model=model) for r in rows]`.
7. `resume_runs(a.root, name, a.resume, doc, role, model, ...)`: the set, the exact id, the doc with the exact judge id (part 5).
8. `ex.resume`, `ex.resumed`, `ex.limits = limit_exit(doc["launch"], model)`, `ex.endpoint = endpoint_check(doc, model)`, `claim_dir(... RUNS_REL, name ...)`, as today.

A refusal or cut at steps 4, 5 or 7 leaves no result folder (`claim_dir` is step 8). Moving `Exam(...)` up breaks no reader (review spot-check 3); the day comes from a stamp a probe earlier (cosmetic).

`judge(a)` (L-83): after `ex` is built, `jm, src = (jm, "arms.yaml launch judge_model") if jm else (doc["arms"][0]["model"], "arms.yaml rows")` for `jm = doc["launch"].get("judge_model")` (F11); `ex.doc = dict(doc, launch=dict(doc["launch"], judge_model=served_model(ex, jm, src)))`; the `given` row stays.

`main`: `except Limit as exc: print("cut by a limit before any launch: %s" % exc); return 3` before `except Refuse`; the line does not match the drivers' `cut by a limit: (\S+) holds` (no folder to resume).

Readers of the exact id, unchanged in code: `::spec_for`, `arm.py::fingerprint`, `::shape_role`, `::arm_rows`, `::matches`/`::reusable`/`::judged_now` (a run made or judged on 5-5 is never reused by a 5-6 step), `::participant`, `::judge_models` (the table and its `snapshot:` line name exact ids).

## 4. Exact and endpoint models (E2, E5)

An exact id (`--model`, bound or judge_model) is no family name -> returned unprobed. Endpoint models (`launch.endpoints` keys: `subq-savant-1.5`, `-1.4`, `-latest`) and Codex adapter ids (`gpt-6.3-astra`) are unprobed; an endpoints key that is also a family name is unprobed too (its env is the examinee's gateway: `judge_command` would ask the wrong provider) and `::endpoint_check` checks it as today. arm.py's model check decides those runs.

## 5. Resume across versions (E6)

Today `::resume_why` refuses "another step's folder (its model or role differs)" when a non-judge row of the cut folder has a `fingerprint.model` not in `(model,)`. Called with the exact id (part 3 step 7), a folder cut on 5-5 resumed by a step resolving 5-6 is refused before any launch (called with the family it would refuse every folder).

The judge side was uncovered: a folder judged on 5-5, resumed by a step whose judge resolves to 5-6, passes, and `::reusable` then reuses none of its `new` runs (`::judged_now` fails): all relaunched with no word. Fail closed before money: `::resume_why(base, folder, models, roles, judge)` gains the step's judge id (`::resume_runs` passes `doc["launch"].get("judge_model") or model`). The judge ids are the `fingerprint.model` of the folder's judge rows that carry one; a row with none (`::keep_judge` of `call_arm`'s `unmeasured: arm.py absent|refused`) is not counted: its run is never reused anyway (F5). Refuse when a counted id differs from the step's.

Refusal texts (prefix kept, so `test_resume_refuses_another_steps_folder` stays green); ids sorted, joined by ", ", a missing one shown as `none`:
- arm side: `another step's folder (its model or role differs; its runs: <ids>, this step: <model>)`;
- judge side: `another step's folder (its judges ran on <ids>, this step's judge: <jm>)`.
Both end in the existing `; without --resume every new run is launched`. The way back: `--model <the folder's id>` (E2) while that version is served.

Cost: one probe is spent before the resume refusal (the probe precedes `::resume_runs`, which needs the exact id; C5).

## 6. `due` and the exam records (E6)

`::same_model(model, bound)` becomes `model == bound or (isinstance(bound, str) and family_of(bound) == model)`: today's results for every input (review: 120 pairs, 0 mismatches). A family on both sides is true by `==`: no `model changed` after the data move; an exact id in a role file against a family bound stays `model changed` (fail toward an exam).

`exams[].model` keeps the exact id that ran: the Lead writes it by hand (Part B step 11); no code writes `exams` (read for `sha` only). Guard: the DoD data check (F12). `due` does not see a new version under the same family: fork F2 ruled (a), said in EXAMS.md (7.2).

## 7. The data move and the guide

### 7.1 The data move

By this card's builder, in the code's commit (data first would leave main unable to run an exam):
- arms.yaml: rows `new`, `old`, `bare` `"model"` and `launch.judge_model`: `"claude-opus-5-5"` -> `"opus"`; `family_names` unchanged.
- sets.yaml `roles.<role>.bound`: critic `opus`, scout `haiku`, builder `sonnet`, lead `opus`, designer `opus`, architect `fable` (today's ids' families, as the role files name them); no `exams` row touched.
Haiku and fable resolutions are unmeasured (D-143CWD measured opus and sonnet): the first step probes; a refusal there is the measurement.

### 7.2 EXAMS.md sentences (the builder rewrites each, plain English, no line numbers)

- Section 6, Command: "an exact id only (a family name ... is refused ...)" -> a family of `launch.family_names` or an exact id; a family is resolved once per step, after the free checks, before the first launch, by one short `judge_command` call, to the one id of it the harness reports (grammar `<vendor>-<family>-<version>`; another grammar refuses); output `model: <exact id> (<source> <family>)`; a probe error, no id or several refuse, no result folder; a probe on a `limit_exit` exit prints `cut by a limit before any launch:`, exit 3; exact ids and `endpoints` models pass unprobed; the probe's files under copies_root, its tokens and `harness_cost` in its `collected.json`, no `price`, not in status.py's total (F2). `--resume` gains: a folder whose runs or judges ran on another id than the step's is refused.
- Section 6, Judge's model: "names `judge_model` claude-opus-5-5 ..." -> names the family `opus`, resolved per step the same way (one probe shared with arms of that family); judge rows record the exact id; differing judge ids are named in the `snapshot:` line.
- Part B step 2: add: a newly served version voids the reuse of earlier bare runs (fingerprint model differs): budget the bare step whole.
- Part B step 3: output `model: <id> (<source>)` or, for a family, `model: <id> (<source> <family>)`.
- Part B step 6 (F8 b, F6): the example passes `'opus'`; `run_exam.py <model id>` -> `run_exam.py <model: a family or an exact id>`; add: a step cut at its model probe exits 3 with no folder and no `cut by a limit: <folder> holds` line: a driver waits for the reset and runs the same command again (same `--resume`, if any); a driver resuming only from a printed folder stops there (main-codex-sol-20261226 participant loop: STOP 2; it passes exact ids, so never probes).
- Part B step 7 (F8 c, F4 (a)): "every folder of this exam holds one arm `fingerprint.model` (status.py prints it per folder) and the table's `snapshot:` line names one judge id; two exact ids of one family among the folders, or two judge ids: the version changed mid-exam, not comparable: stop the drivers and rerun from the bare step".
- Part B step 11: `model` is the exact id that ran (the `model:` line, `fingerprint.model`), never the family; add (F8 a): "`due` compares family names only and does not see a newly served version of a family (5-5 examined, 5-6 served); the exam takes the served version at its next run."
- 10.1 step 1: "Take the model's exact id (... a family name is refused)" -> name the model by its family (resolved at run) or exact id; a rates.yaml row for the id served (claude-opus-5-6, claude-sonnet-5-6 present).
- 10.1 step 4 (F8 d): "a reported id other than `--model`" -> "a reported id other than the step's `model:` id".
- 10.1 step 3, 10.2 step 6 and 10.3's endpoints line: "claude-opus-5-5" as the judge -> "`launch.judge_model` (the family opus, resolved per step)".
The 5.5 ids in dated records of the guide (the 02.12.2026 measurements, driver logs, the price-field example) stay: records (D-143CWD (e)).

## 8. Tests (all in forge/tests/test_seeded.py; no harness is started)

The fake (about 11 lines): `probed(reported, status="unmeasured: model (row x, reported y)", text=None, inner=arm_in_process)` returns a `call_arm` stand-in listing every spec in `.seen`. An `arm == "model"` spec gets `raw.txt` = `text` or `json.dumps({"result": "ok", "modelUsage": {i: {"inputTokens": 1} for i in reported.get(spec["model"], [])}})` and the row `{"run": spec["run"], "arm": "model", "status": status}` (default: a good probe's status); any other goes to `inner` (in-process arm.py with `fake_cmd`, which reports MODEL: a family resolved to MODEL runs measured). No row reaches `claude`.

1. `test_family_probe_refuses` (E3, E4, I-2; alone guards the refusals and the cut). Parametrized (argv tail, launch extra, reported, status, text -> exit, fragment); default argv `--model opus`, launch `family_names: ["opus", "sonnet"]`:
   - `{"opus": ["claude-sonnet-5-6"]}` -> 2, `no id of family opus (reported: claude-sonnet-5-6)`;
   - `{"opus": ["claude-opus-5-5", "claude-opus-5-6"]}` -> 2, `several ids of family opus`;
   - `{"opus": ["opus"]}`, status `measured` -> 2, `is a family name`;
   - status `unmeasured: harness exit 1` -> 2, `the probe failed (unmeasured: harness exit 1)`;
   - text `not json` -> 2, `the probe failed`;
   - launch `limit_exit: 23`, status `unmeasured: harness exit 23` -> 3, `cut by a limit before any launch: model probe opus (--model): the probe hit a limit (unmeasured: harness exit 23)`;
   - argv `--model claude-opus-5-5` (exact), launch `judge_model: "sonnet"`, `{"sonnet": ["claude-opus-5-6"]}` -> 2, `model probe sonnet (arms.yaml launch judge_model): the harness reported no id of family sonnet`.
   Each: the exit and fragment; `run_task` never called (recorded); `.seen` holds one spec, of arm `model`; no `measure/runs/forge-roles` folder. Red before: rows 1-6 refused today by `not an exact model id` (row 6's exit differs too); row 7 runs today, judge on `sonnet`.
2. `test_resume_refuses_a_folder_of_another_version` (E6; alone guards the resume mix). `cut_run` on MODEL `--arm new`; the doc re-laid with the row's launch extra; `call_arm` = `probed({"opus": ["claude-opus-5-6"]})`; `run ... --arm new --resume <cut>`:
   - (a) `--model opus`, `family_names: ["opus"]` -> 2, `its runs: claude-opus-5-5, this step: claude-opus-5-6`;
   - (b) no `--model` (rows MODEL), `family_names: ["opus"]`, `judge_model: "opus"` -> 2, `its judges ran on claude-opus-5-5, this step's judge: claude-opus-5-6`.
   Each: `another step's folder` in stdout; one probe; `folders(root) == [cut]`. Red before: (a) refused today by the family check, other text; (b) passes today and relaunches.
3. `test_family_resolves_once_for_the_whole_run` (E1, E4, E3's ignored family). Parametrized, `--model opus`, `family_names: ["opus", "sonnet"]`:
   - judge_model `opus`, `{"opus": [MODEL, "claude-haiku-5-6"]}` -> 1 probe;
   - judge_model `sonnet`, `{"opus": [MODEL], "sonnet": ["claude-sonnet-5-6"]}` -> 2 probes.
   Each: exit 0; every probe spec's `command` is the doc's `judge_command`, its task.md `seeded.PROBE_TASK`; arm specs carry MODEL, judge specs the judge's exact id; every `runs.jsonl` row carries that `fingerprint.model`, none `arm == "model"`; `lot.json` exists; stdout holds `model: claude-opus-5-5 (--model opus)`; the probe folders are gone (cleanup). Red before: exit 2.
4. `test_run_model` (RUN_MODEL; E2, E5, F4, F9): `call_arm` = `probed({"opus": ["claude-opus-5-6"]})` in the body; one added assert: probe count 1 for a row whose fragment names `claude-opus-5-6 (--model opus)`, else 0. Rewritten: `["--model", ""]` -> 2, `--model '': no model name`; `["--model", "opus"]` and `["--model", "Opus"]` with `{"family_names": ["opus"]}` -> 0, `model: claude-opus-5-6 (--model opus)`, rows' model `claude-opus-5-6`. Added: `["--model", "claude-opus-5-6"]` with `{"family_names": ["opus"]}` -> 0, `model: claude-opus-5-6 (--model)`, 0 probes (control, green both ways); `["--model", "opus"]` with `{"family_names": ["opus"], "endpoints": {"opus": GW}}` -> 2, `endpoint opus:`, 0 probes (red before: refused as a family). Other rows unchanged (controls).
5. `test_judge_subcommand_resolves_the_judge_family` (E4, L-83): `judge_model: "opus"`, `family_names: ["opus"]`, `probed({"opus": [MODEL]})`; `main(["judge", ...])` -> 0, one probe, judge spec model MODEL. Red before: it carries `opus`.

Controls in the DoD filter, unchanged: `test_due_family_name` (pins `same_model` across the `family_of` rewrite), `test_data_rows_of_the_new_sets`, `test_resume_refuses_another_steps_folder` (the kept prefix).

Volume (F3): about 72 test lines (fake 11, rows 17, 14, 15, 7, 8) against about 80 code lines of seeded.py: within forge/TESTING.md item 5. The builder writes top-down; a row past the code count is reported `tests not written: <row> -- over budget`.

## 9. Small choices closed by the designer

- C1 The probe runs through `judge_command` (neutral folder, no tools, the cheapest call), not `command` (needs a built arm tree) nor a new `probe_command` row (a second road); fork F1 ruled (a).
- C2 One probe per family per step (`ex.served`), arm and judge sharing it.
- C3 The probe's files stay under copies_root; E3's "nothing written" read as no result folder and no results row (F3 ruled (a)).
- C4 No probe row in `runs.jsonl` (part 2).
- C5 The probe precedes `::resume_runs` (needs the exact id): a resume refusal costs one probe.
- C6 The family is passed and printed in the `family_names` spelling.
- C7 `judge model:` printed only for a resolved judge family.
- C8 Probe out dir `side(ex, "out", pid)` (D1); id `<stamp>-model-<family>`, no run id of any results file.
- C9 `same_model` keeps its asymmetric meaning; only its parse moves to `family_of`.
- C10 `class Limit(Refuse)`, caught first in `::main`: one except clause more.

## 10. Forks (each with options; the spec is written with the ruled or recommended one)

- F1 Probe shape: (a) `judge_command`; (b) `command` in a built arm tree; (c) a new `launch.probe_command` row. Ruled (a) (the Lead).
- F2 `due` blind to a newly served version: (a) leave it, say so in EXAMS.md; (b) `due` probes each family (about 6 paid calls a week in a free read); (c) `due` compares `exams[-1].model` with the newest `fingerprint.model` in the role's result folders. Ruled (a); the sentence is part 7.2, Part B step 11.
- F3 Probe evidence on a refusal: (a) kept under copies_root; (b) a temporary folder deleted after the probe. Ruled (a).
- F4 A version served mid-exam: (a) EXAMS.md Part B step 7 makes it a stop condition (text, 7.2); (b) the driver passes later steps the exact id of its first step (driver copies, out of owns); (c) an exam-wide pin file read by `run`. Ruled (a).
- F5 (review F7) The two code limits of part 1 (Claude Code's id grammar in `family_of`; the arm family asked of `judge_command`'s harness): (a) one helper each, the limits named with their outcome (refusal, never a false match; road: the exact id) -- ruled by the Lead, the spec is written with it; (b) a data key for the id grammar (e.g. `launch.family_pattern`, a regex with one group, default the Claude grammar; about 6 more code lines and a load check) and a check that `command` and `judge_command` name one executable; (c) keep (a) and have the Architect carry the exclusion to the owner as a proposed node (owner: Lead; D-143CWD is a decision, not the owner's word). Covering (b) costs about 10 code lines and 2 test rows. Open only if the Lead takes (c) beside (a).

## 11. Readers of the touched files

The Lead attached no readers list; the search below stands in for it. Grep over the worktree with `forge/tools/dispatch.py::READER_ROOTS` (`forge/`, `factory/`, `.claude/`, `measure/tools/`, `.github/`, `CLAUDE.md`, `AGENTS.md`) less RECORDS (`forge/specs/`, `forge/owner-words.yaml`, `forge/worklist.yaml`, `logs/journal/`) and `forge/archive/`; measure/seeded added because the data files live there (counts of r0, same worktree).

- `measure/tools/seeded.py` -- pattern `import seeded|seeded\.py|from seeded` (-i), 67 hits in 13 files outside records: forge/tests/test_seeded.py (changes in this card); forge/tests/fixtures/harness.py, refusing_arm.py (docstrings, unchanged); measure/tools/arm.py, price.py, forge/tools/journal.py (comments naming seeded.py as runs.jsonl's writer or arm.py's caller: unchanged, the row form is unchanged); forge/mechanisms.json, forge/calibration.md (`seeded.py due`/`live`: unchanged, `due` keeps its output); forge/refs.json, forge/baselines/suppress.json (card id and noqa count: unchanged, no `# noqa` added); measure/seeded/EXAMS.md (changes in this card); measure/seeded/arms.yaml (note, unchanged).
- `measure/seeded/arms.yaml` -- pattern `arms\.yaml|ARMS_REL|ARMS_FILE` (-i), 14 files: measure/tools/arm.py reads `shapes`, `launch.effort` and `launch.family_names` (`arm.py::card_values_why`) -- none of the changed values; unchanged. forge/tests/test_score.py and test_codex_arm.py read `shapes`: unchanged. test_arm_prepare.py writes its own arms file: unchanged. test_seeded.py `test_committed_data_rows` reads `endpoints`: unchanged. forge/mechanisms.json (prose on endpoint rows): unchanged. Task content under measure/seeded/forge names the file as text: unchanged (D-143CWD (e)). seeded.py and test_seeded.py: this card.
- `measure/seeded/forge/sets.yaml` -- pattern `sets\.yaml|SETS_FILE` (-i), 5 files: seeded.py (`::run_model`, `::load_sets`, `::due`: this card), test_seeded.py (this card), EXAMS.md (this card), worklist.yaml and owner-words.yaml (records).
- `measure/seeded/EXAMS.md` -- read by people and by `forge/tools/refs.py check` (keys, not line numbers); no code parses it.
- Names of the functions changed -- pattern `family_names|judge_model|run_model|same_model|resume_why`, 36 hits in 5 files outside records: arm.py (`family_names` in `card_values_why`, unchanged), arms.yaml (values, this card), EXAMS.md, seeded.py, test_seeded.py (this card).

Blind spots of the readers-search line (critic.md, Review form and plan gate):
- transitive readers: the per-exam driver copies under measure/runs/forge-roles/<set>-<date>/ read `runs.jsonl` and step logs (`written:`, `cut by a limit: (\S+) holds`) and pass `--model`; none parses `model:` (review Trail 5). main-codex-sol-20261226/run_exam.py waits on exit 3 (bare loop) and resumes only from a printed folder (participant loop: STOP 2 on exit 3 with no folder); its `last_limits` and tok_sum.py glob `<copies>/*/out/*/raw.txt`: a probe's raw.txt there carries no Codex `harness.limits`/`usage` and no run id of `runs.jsonl`, so neither counts it; older drivers (all-20261202, main-20261225) stop on any non-zero exit. All pass exact ids today: none probes. Unchanged; part 7.2 Part B step 6 carries the rule for a new copy.
- a built path or name: the probe id `<stamp>-model-<family>` and its folders `<copies>/<pid>`, `<copies>/out/<pid>` are new names under copies_root; `::sessions` cleanup matches by the copies prefix, which covers them.
- a pinned VALUE the plan changes: `claude-(opus|sonnet|haiku|fable)-5-[0-9]` (-i), 221 hits in 82 files outside records, almost all task content, fixtures and measuring cards (D-143CWD (c), cards keep exact ids), rates (price rows, unchanged); test_seeded.py's `MODEL` stays claude-opus-5-5 (a fixture, D-143CWD (e)). The only values this card changes are the 4 in arms.yaml and the 6 bounds in sets.yaml.
- a short stem: `bound` is a common word (hits in clone_ratchet.py, retro.py, worklist.py are unrelated).
- prose out of scope: forge/specs and reviews name 5.5 ids as records; untouched.
- stale base: measured by the review (Trail 6): `base 9111f9a4 is origin/main: no` (origin/main 5f90202e); the drift touches none of the owns. The builder rebases on origin/main before the PR.

## 12. Analogs and contradictions noticed

- Analogs, other nodes: `arm.py::card_values_why` refuses a family in a project card (D-143CWD (c): consistent); `.claude/settings.json` (D-143CWD (a)); Codex bindings (D-143CWD (d)).
- Brief: `same_model` with a family on both sides is already true today; only the parse moves. Brief E3 "nothing written": C3. Brief "run_model resolves ONCE": the resolution sits after the free checks, outside `::run_model` (part 3).
- Lead's F6 "so the drivers wait for the reset": true of main-codex-sol's bare loop only (part 11); no driver passes a family today; rule in Part B step 6. Review F6's "without --resume": D2.

## 13. Reading trail

r0 (whole or in parts, worktree t-11113JHC): CLAUDE.md; .claude/agents/designer.md; forge/owner-words.yaml rows W-838CWD, W-839CWD, D-143CWD (kind decision, scope forge, decided_by architect); measure/tools/seeded.py (run_model, load_arms, check_row, shape_role, lead_role, overlay, preflight, Exam, claim_dir, resume_folder, resume_why, resume_runs, limit_exit, cut_runs, spec_for, endpoint_check, call_arm, collected, ask_judge, judge, attempt, run_once, matches, judged_now, reusable, arm_rows, cleanup, sessions, run, close, participant, latest_rows, judge_models, snapshot_line, load_sets, role_model, same_model, due, main); measure/tools/arm.py (fill, run_cmd, fingerprint, compare, model_status, from_json, outcome, session, launch, card_values_why); arms.yaml and sets.yaml whole; EXAMS.md Part B and section 6; test_seeded.py fixtures and the model, due, data-row and resume tests; .claude/agents/*.md `model:` lines; measure/rates.yaml; dispatch.py READER_ROOTS and RECORDS; critic.md readers lines.
r1 (this round): the review whole; seeded.py `::run_model`, `::Exam`, `::resume_why`, `::resume_runs`, `::limit_exit`, `::limit_statuses`, `::spec_for`, `::endpoint_check`, `::row_of`, `::collected`, `::call_arm`, `::ask_judge`, `::keep_judge`, `::judge`, `::side`, `::cleanup`, `::run`, `::close`, `::main`, `::preflight`, the def list (Grep `^def `); arm.py `::doc_of`, `::model_status`, `::from_json`, `::outcome`, `::drop_money`, `::run_why`, `::price_fields`, `::measured_fields`, `::collect_row`; forge/TESTING.md whole; EXAMS.md Part B steps 1-12 and section 6 (Read), model lines (Grep); test_seeded.py `fake_cmd`, `arm_in_process`, `stubbed`, `gw`, `GW`, `URL`, `test_judge_model_is_the_judges_alone`, `test_committed_data_rows`, RUN_MODEL, `test_judge_given_answer`, `test_due_family_name`, `test_data_rows_of_the_new_sets`, `cut_run`, `as_cut`, `folders`, `limited`, the resume tests; driver copies: main-codex-sol-20261226/run_exam.py (`run`, `wait_reset`, `main`), its tok_sum.py whole, main-20261225/run_exam.py and status.py (Grep).
Facts added by the designer, each measured by Read or Grep in this worktree: arms.yaml names no `limit_exit` (Grep, 0 hits; control `family_names`, 1 hit); `command`, `judge_command`, `version_command` all start `claude` (Grep); `side(ex, kind, rid)` = `<copies>/<kind>/<rid>` (Read, D1); `arm.py::run_why` returns `unmeasured: run unmeasured` for a non-measured run (Read); status.py sums `price` of `runs.jsonl` rows (Grep, main-20261225); main-codex-sol's participant loop needs a folder on exit 3 (Read); tok_sum.py keys raw.txt by run ids of `runs.jsonl` (Read); `main` maps `Refuse` to exit 2 (Read). Estimates: the probe's token size; the code and test line counts.
