# seeded.py: the exam names model families and runs on the exact id served (D-143CWD (b), t-11113JHC)

Decision D-143CWD part (b), on the owner's words W-838CWD ("always take the new models into the exam automatically") and W-839CWD ("the latest model everywhere"); L-676CWD. Base: worktree t-11113JHC, cut from origin/main (the brief). One builder card. Forge-only measure tool; no factory path.

## 0. Manifest

- designer: forge/specs/20261226-exam-model-family-spec.md (this file, t-11113JHC)
- owns (the builder): `measure/tools/seeded.py`; `forge/tests/test_seeded.py`; `measure/seeded/arms.yaml` (the three rows' `model`, `launch.judge_model`); `measure/seeded/forge/sets.yaml` (the six `roles.<role>.bound` values only); `measure/seeded/EXAMS.md` (the sentences of part 7).
- not owned: `measure/tools/arm.py` (unchanged: its model check stays as it is, the brief); the exam drivers copied per exam (run_exam.py, status.py, summarise.py): their duty is a sentence of EXAMS.md (part 7); Codex rows, `.codex/`, `.claude/settings.json` (D-143CWD (a), (d): other nodes).
- test: (strongest first; part 8 holds each row)
  - test: forge/tests/test_seeded.py::test_family_probe_refuses
  - test: forge/tests/test_seeded.py::test_resume_refuses_a_folder_of_another_version
  - test: forge/tests/test_seeded.py::test_data_rows_of_the_new_sets
  - test: forge/tests/test_seeded.py::test_family_resolves_once_for_the_whole_run
  - test: forge/tests/test_seeded.py::test_exact_and_endpoint_models_are_not_probed
  - test: forge/tests/test_seeded.py::test_run_model
  - test: forge/tests/test_seeded.py::test_judge_subcommand_resolves_the_judge_family
  - test: forge/tests/test_seeded.py::test_due_family_name
- DoD: `python -B -m pytest forge/tests/test_seeded.py -q -k "family or probe or run_model or resume or due or data_rows or judge"` green, its tail in the hand-back; every new row of part 8 red before the code change and green after (the red-before run named per test), the controls that pass both ways named as such (part 8); no test starts a harness: every probe is faked (part 8, the fake); `python -B forge/tools/refs.py check` green after the EXAMS.md edits; `git diff --stat origin/main...HEAD` touches only the owns; the commit text read for Cyrillic; a draft PR so CI runs the full sets.
- manifest-skip: factory invariants -- measure/tools is the forge's exam tool, not `factory/`; no line of factory/RULES.md is touched; `project differs:` / `free agent:` / `otherwise:` table not owed (not a factory node; the probe's cases stand as edges in parts 2 to 6).
- estimate (code lines the node brings, not verified): seeded.py about 70 (family_of 3, served_model and its reader of the answer 35, run() reorder 12, run_model 6, judge() 4, resume_why 6, docstrings 6); data 10 values (arms.yaml 4, sets.yaml 6); EXAMS.md about 9 sentences; tests about 110. Total about 190.

## 1. Scope, invariants, variety, owners, direction of error

Scope: edges E1 to E6 of the brief, as parts 2 to 6; the data move (part 7.1); the guide text (part 7.2). Non-goals (the brief): no exam run, no real harness call; old `exams` entries, task inputs and run records naming 5.5 ids stay (D-143CWD (e)); Codex rows and `.codex/` untouched.

Invariants this card holds:
- I-1 (one run, one version; D-143CWD (b)): a family is resolved ONCE per `run` step, before its first arm or judge launch; every launch spec, fingerprint, run row, score row, lot and table of that step carries the exact id; arm.py's comparison of the reported id (`arm.py::model_status`) stays as it is.
- I-2 (fail closed before money): a probe that errs, reports no id of the family, or several, refuses the step before any arm or judge launch; no result folder is claimed, no row is written to any `runs.jsonl`/`scores.jsonl`/`lot.json`, sets.yaml is not touched.
- I-3 (one road): the probe is a launch like any other: through `::call_arm` and arm.py (C2-6 K6, I7), with the launch row's own `judge_command`; the arm model and the judge model are resolved by the same function; `run` and `judge` both call it. What is probed is decided by data alone: a name in `launch.family_names` (case-insensitive) with no `launch.endpoints` row is probed; anything else passes as given (AR-1, a data row read by key).
- I-4 (records keep exact ids): `exams[].model` holds the exact id that ran; `bound`, the arms rows' `model` and `launch.judge_model` hold families.

Variety walk (frame spec section 1): `variety: none -- measure/tools serves no project, surface or stand; the one axis it holds, the harness, is held by data keys (family_names, endpoints, judge_command, models_key), never by a harness or model name in code`.

Owners and classes of the checks this card adds or alters:
- probe refusals (error, no id, several ids): owner data (code); class presence (exactly one id of the family in the harness's report).
- "the resolved id is itself a family name" refusal: data (code); shape.
- `::resume_why` version check (arm ids and, new, judge ids of the cut folder against the step's): data (code); xref.
- data test: bounds, arms models and judge_model are families; `exams[].model` never a family: data (code); shape.
- `::same_model` (due): unchanged meaning, data (code); xref.

Direction of error. `::run_model` changes from a gate that refuses a family to a road that spends money on a probe and then sets the model of every paid launch, so its errors are stated. A false refusal (a good family refused) costs one probe call and a rerun with an exact `--model` (E2). A false pass (a wrong id taken) makes every run `unmeasured: model` after it was paid for, or, worse, measures a version nobody chose. The design errs toward the refusal: any doubt (an error status, an unreadable answer, no models map, zero or two ids of the family, an id that is itself a family name) refuses. Adversarial inputs, each a row of part 8: the harness reports `opus` itself; two ids of the family (5-5 and 5-6, or 5-6 and a dated 5-6); only another family's id; another family's id beside the right one (ignored); exit 1; non-JSON output; `modelUsage` a list; arm.py absent or refusing; `--model Opus` (case); a family name that also has an endpoints row; judge family failing while the arm model is exact; a resume of a folder cut on 5-5 by a step resolving 5-6; a cut folder whose judges ran on another id.

## 2. The probe (E1, E3): what it calls and what it reads

Unknown of the brief (the exact argv of one short probe) is answered by reading, not by a call: arms.yaml `launch.judge_command`, `arm.py::fill`, `arm.py::run_cmd`, `arm.py::launch`, `arm.py::session`, `arm.py::from_json`. The node rests on no unmeasured property: the facts of the brief carry the served ids (D-143CWD's one-word calls; the canary run's `tokens` key `claude-opus-5-6`), and the probe itself measures haiku and fable at run time, failing closed.

New constant in seeded.py: `PROBE_TASK = "Reply with the one word: ok"`.

New function `seeded.py::served_model(ex, name, source)` -> the exact id, or raises `Refuse`:
1. `fam` = the `launch.family_names` entry equal to `name.strip()` case-insensitively (the list's own spelling), else None. `name` in `launch.endpoints` -> `fam = None`. `fam is None` -> return `name` unchanged (E2, E5).
2. `fam in ex.served` -> return `ex.served[fam]` (a dict on Exam, default `{}`): one probe per family per step, the arm and the judge sharing it when they name one family (E4).
3. The probe id `pid = "%s-model-%s" % (ex.stamp, fam)`; its cwd `os.path.join(ex.copies, pid)` holding `task.md` = PROBE_TASK (put_file); the cwd is appended to `ex.trees` (deleted by `::cleanup` after a complete step, as arm trees are); its out dir `::side(ex, "model", pid)` (the kind `model`, not `probe`, which `::arm_rows` uses for its dry-run fingerprints).
4. `row = call_arm(spec_for(ex, fam, pid, "model", {"tree": "none", "task": digest([("task.md", PROBE_TASK)]), "rules_bundle": "none"}, "judge_command"), cwd, out)`. The spec is the judge's: `spec_for` attaches no endpoint env to a `judge_command` spec.
5. The answer: `ok` only when `row["status"] == "measured"` or starts with `"unmeasured: model ("` (arm.py marks the family name against a full id so, by design) AND `arm.doc_of(text_at(out/raw.txt))` is a dict whose `launch.models_key` value is a non-empty dict. Else refuse: `model probe <fam> (<source>): the probe failed (<row status, cut at 200>); nothing launched, evidence in <out>`.
6. `ids` = the sorted keys of that dict; `mine` = those whose `::family_of(id).lower() == fam.lower()`; ids of other families are ignored (they are named in the refusal text only).
   - `len(mine) == 0` -> refuse `model probe <fam> (<source>): the harness reported no id of family <fam> (reported: <ids>)`.
   - `len(mine) > 1` -> refuse `model probe <fam> (<source>): several ids of family <fam> (<mine>); one run never mixes versions`.
   - `mine[0]` itself in family_names (case-insensitive) -> refuse `model probe <fam> (<source>): the reported id <id> is a family name`.
7. `ex.served[fam] = mine[0]`; return it.

The probe's command shape (DoD), from arms.yaml `launch.judge_command` filled by `arm.py::fill` with `{model}` = the family, `{effort}` = `launch.effort`, `{task}` = PROBE_TASK, for `opus` today:
`["claude", "-p", "--model", "opus", "--effort", "medium", "--tools", "", "--output-format", "json", "--no-session-persistence", "Reply with the one word: ok"]`, cwd = the probe folder, stdin empty, env = the parent's less EFFORT_ENV (`arm.py::run_cmd`, env None as for every judge call). arm.py runs `launch.version_command` first (the fingerprint's harness), then the session; it writes `raw.txt`, `out.txt`, `run.json` into the out dir; `::call_arm` then runs `arm.py collect` (the probe is priced in `collected.json` like any launch). The id is read from the harness's own report (`modelUsage` keys in raw.txt), never echoed from `{model}` (EXAMS 10.2 step 4's rule).

New helper `seeded.py::family_of(mid)`: `mid.split("-")[1] if "-" in mid else mid` (claude-opus-5-6 -> opus; opus -> opus; subq-savant-1.5 -> savant, no family). `::same_model` reads it (part 6), so the family of an id is parsed in one place.

What the probe writes: under copies_root only (`<copies_root>/forge-roles/<set>/<stamp>/out/model/<pid>/` and the cwd), the raw evidence every launch leaves; no row in any result folder (a probe row in `runs.jsonl` would be read as an arm run by `::cut_runs` and `::resume_why`, which take every non-judge row for one). Its cost: one short call, estimate not verified (a few thousand input tokens of the harness's own prompt, under 0.05 USD), priced in its `collected.json`, not in status.py's total (named in EXAMS.md, part 7.2).

## 3. `run` and `judge`: where the resolution sits (E1, E2, E4)

`seeded.py::run_model(root, role, given, rows, doc)` keeps choosing the NAME (`--model`, else sets.yaml `bound`, else the rows' `model`) and refusing an empty or non-string one; it no longer refuses a family and no longer prints. It returns `(name, source)`. Its docstring: "the name every picked row runs on; a family name is resolved later by `served_model`, after every free check".

`seeded.py::run(a)`, new order (only the lines named move; the rest stays):
1. `name, source = run_model(...)` (where today's call stands).
2. keys, `check_steps`, `preflight`, `check_packets`, `set_residual` as today (free checks first: a bad key never pays for a probe; none of them reads the model).
3. `ex = Exam(a.root, role, doc, keys, name)` moves here (before the probe: it gives the stamp and copies path).
4. `model = served_model(ex, name, source)`; print `model: <model> (<source>)` for an exact name, `model: <model> (<source> <family>)` for a resolved one (e.g. `model: claude-opus-5-6 (sets.yaml bound opus)`).
5. `jm = doc["launch"].get("judge_model")`; when set: `jm = served_model(ex, jm, "arms.yaml launch judge_model")`, `ex.doc = doc = dict(doc, launch=dict(doc["launch"], judge_model=jm))`; a resolved one prints `judge model: <jm> (arms.yaml launch judge_model <family>)` (no line for an exact one: today's output unchanged). Unset: the judge falls back to the run row's model, already exact (`::ask_judge`, `::reusable`, unchanged).
6. `rows = [dict(r, model=model) for r in rows]` (moved here from after run_model).
7. `resume_runs(a.root, name, a.resume, doc, role, model, ...)` with the exact id and the doc holding the exact judge id (part 5).
8. `ex.resume, ex.resumed`; `ex.limits = limit_exit(doc["launch"], model)`; `ex.endpoint = endpoint_check(doc, model)`; `claim_dir`, as today.

A refusal at steps 4, 5 or 7 leaves no result folder (claim_dir is step 8), as `test_run_model` already asserts for every refusal.

`seeded.py::judge(a)` (L-83): after `ex` is built, `jm = served_model(ex, doc["launch"].get("judge_model") or doc["arms"][0]["model"], "arms.yaml launch judge_model")` and `ex.doc = dict(doc, launch=dict(doc["launch"], judge_model=jm))`; the `given` row stays as it is (its fingerprint model is no longer read, the judge model being set).

Readers of the exact id after the change, unchanged in code: `::spec_for` (every arm and judge spec), `arm.py::fingerprint` (the fingerprint model), `::shape_role` (the role file's `model:` line in the arm tree), `::arm_rows` (the dry-run fingerprint for reuse), `::matches`/`::reusable`/`::judged_now` (reuse: a bare run on 5-5 or judged on 5-5 is never reused by a 5-6 step), `::participant` and `::judge_models` (the table names participants and judges by exact id; rows judged by different ids are named under the table in its `snapshot:` line, as now).

## 4. Exact and endpoint models (E2, E5)

An exact id (`--model claude-opus-5-6`, or a bound or judge_model holding one) is not in family_names -> `served_model` returns it unprobed, as today. An endpoint model (a key of `launch.endpoints`: `subq-savant-1.5`, `subq-savant-1.4`, `subq-savant-latest`) and a Codex adapter id (an exact id like `gpt-6.3-astra`, EXAMS 10.2) are not family names -> unprobed; an endpoints key that were also a family name is still unprobed (its env is the examinee's gateway; a probe through `judge_command` would ask the wrong provider). arm.py's model check decides those runs, as now.

## 5. Resume across versions (E6)

What today's refusal does: `::resume_why` refuses with "another step's folder (its model or role differs)" when any non-judge run row of the cut folder has a `fingerprint.model` not in the step's `(model,)`. Given the exact id (part 3 step 7), a folder cut on claude-opus-5-5 resumed by a step whose `opus` resolves to claude-opus-5-6 is refused before any arm launch: the new id is never mixed with the old. It suffices for the arm side, on one condition this card makes true: it is called with the exact id (called with the family, it would refuse every folder, the same version's too).

What it does not cover: the judge side. A cut folder whose judges ran on claude-opus-5-5, resumed by a step whose judge resolves to claude-opus-5-6, passes `::resume_why`; then `::reusable` takes none of its `new` runs (`::judged_now` fails) and every `new` run is launched again: no mix, but the money the resume was to save is spent with no word. Fail closed before money: `::resume_why(base, folder, models, roles, judge)` gains the step's judge id and refuses when a judge row of the folder ran on another id. `::resume_runs` passes `doc["launch"].get("judge_model") or model`.

Refusal texts (the prefix kept, so `test_resume_refuses_another_steps_folder` stays green):
- arm side: `another step's folder (its model or role differs; its runs: <sorted ids>, this step: <model>)`;
- judge side: `another step's folder (its judges ran on <sorted ids>, this step's judge: <jm>)`.
Both end in the existing `; without --resume every new run is launched`. The way back for the Lead: `--model <the folder's id>` (E2: an exact id passes unprobed) while that version is still served.

The cost: one probe is spent before the resume refusal (the probe precedes `::resume_runs`, which needs the exact id); accepted (part 9, closed choice C5).

## 6. `due` and the exam records (E6)

`::same_model(model, bound)` becomes `model == bound or (isinstance(bound, str) and family_of(bound) == model)`: the same results as today's `bound.split("-")[1:2] == [model]` for every input (a bound with no dash: `family_of(bound) == bound`, already covered by `==`). With a family on both sides (role file `opus`, bound `opus`) it is true by `==`: `due` prints no `model changed` after the data move. A role file naming an exact id against a family bound stays `model changed` (fail toward an exam; by D-143CWD (a) role files name families).

`exams[].model` keeps the exact id that ran: the Lead writes the row by hand (EXAMS Part B step 11) from the step's `model:` line or `fingerprint.model`; no code writes `exams`. Guard: the data test of part 8 row 3 refuses a family in any `exams[].model` of the committed sets.yaml.

What `due` does not see: a new version served under the same family (5-5 examined, 5-6 served). `due` has no free source of the served id; fork F2.

## 7. The data move and the guide

### 7.1 Which move turns the data rows into family names

This card's builder, in the same commit as the code (today's `::run_model` refuses a family: data first would refuse every run, fail closed, but leave main unable to run an exam). Values:
- measure/seeded/arms.yaml: rows `new`, `old`, `bare` `"model": "claude-opus-5-5"` -> `"opus"`; `launch.judge_model` `"claude-opus-5-5"` -> `"opus"`. `family_names` unchanged.
- measure/seeded/forge/sets.yaml `roles.<role>.bound`: critic `opus`, scout `haiku`, builder `sonnet`, lead `opus`, designer `opus`, architect `fable` (the families of today's bound ids claude-opus-5-5, claude-haiku-5-5, claude-sonnet-5-5, claude-opus-5-5, claude-opus-5-5, claude-fable-5-2, as the role files name them: architect fable, builder sonnet, critic opus, designer opus, scout haiku; the Lead has no agent file). No `exams` row is touched.
Haiku and fable resolutions are not measured (D-143CWD measured opus and sonnet only): the first step on them probes, and a refusal there is the measurement.

### 7.2 EXAMS.md sentences that follow (the builder rewrites each, plain English, no line numbers)

- Section 6, Command: "an exact id only (a family name listed in arms.yaml `launch.family_names` is refused ...)" -> the model may be a family listed in `launch.family_names` or an exact id; a family is resolved once per step, after every free check and before the first launch, by one short call of `launch.judge_command` (part 2's argv), to the one id of the family the harness reports; the output then starts `model: <exact id> (<source> <family>)`; a probe error, no id of the family or several refuse the step with no result folder; an exact id and an `endpoints` model pass unprobed; the probe's files stand under copies_root, its price in its `collected.json`, not in status.py's total. The `--resume` sentence gains: a folder whose runs or judges ran on another id than the step's is refused (part 5).
- Section 6, Judge's model: "The launch row names `judge_model` claude-opus-5-5" -> names the family `opus`, resolved per step the same way (one probe when the arms name the same family); the judge's run rows record the exact id; rows judged by different ids are named in the table's `snapshot:` line.
- Part B step 2 (Budget): add: a newly served version of the family voids the reuse of earlier bare runs (the fingerprint model differs): budget the bare step whole.
- Part B step 3: the output starts `model: <id> (<source>)` or, for a family, `model: <id> (<source> <family>)`.
- Part B step 7 (Harness check): add the model to the check: every folder of this exam holds one `fingerprint.model` per family (status.py prints it per folder); two exact ids of one family among the exam's folders: the version changed mid-exam, not comparable: stop the drivers and rerun from the bare step (fork F4).
- Part B step 11: `model` is the exact id that ran (the step's `model:` line, `fingerprint.model` of its runs), never the family.
- 10.1 step 1: "Take the model's exact id (section 6, Command: a family name is refused)" -> name the model by its family (resolved at run) or by an exact id; a rate row in measure/rates.yaml for the id served (rates hold claude-opus-5-6 and claude-sonnet-5-6 today).
- 10.1 step 3, 10.2 step 6 and 10.3's endpoints line: "claude-opus-5-5" as the judge -> "`launch.judge_model` (the family opus, resolved per step)".
The 5.5 ids in dated records of the guide (the 02.12.2026 measurements, the driver logs) stay: they are records (D-143CWD (e)).

## 8. Tests (all in forge/tests/test_seeded.py; no harness is started)

The fake: every probe is faked. A helper `probed(reported, status="measured", text=None)` returns a `call_arm` stand-in: for a spec with `arm == "model"` it writes `raw.txt` = `text` or `json.dumps({"result": "ok", "modelUsage": {i: {"inputTokens": 1} for i in reported}})` into the out dir, appends the spec to a list, and returns `{"run": spec["run"], "arm": "model", "status": status}`; any other spec goes to `arm_in_process` with `arm.run_cmd` = a fake command that answers with the spec's model as its `modelUsage` key (as `::fake_cmd` does, the model taken from the argv after `--model`, or `{model}` of the fixture argv). No row reaches `claude`: the world's commands are the fixture harness, and the probe never reaches `arm.py` at all.

1. `test_family_probe_refuses` (E3, I-2; alone guards the refusal). Parametrized; arms.yaml launch `family_names: ["opus", "sonnet"]`, sets.yaml bound `opus` (or `--model opus`). Rows (reported or fault -> text fragment):
   - `["claude-sonnet-5-6"]` -> `no id of family opus (reported: claude-sonnet-5-6)`;
   - `["claude-opus-5-5", "claude-opus-5-6"]` -> `several ids of family opus`;
   - `["opus"]` -> `is a family name`;
   - status `unmeasured: harness exit 1` -> `the probe failed (unmeasured: harness exit 1)`;
   - text `not json` -> `the probe failed`;
   - text `{"result": "ok", "modelUsage": []}` -> `the probe failed`;
   - status `unmeasured: arm.py refused (x)`, no raw.txt -> `the probe failed`;
   - arm model exact (`--model claude-opus-5-6`), `judge_model: "sonnet"`, reported `["claude-opus-5-6"]` -> `model probe sonnet (arms.yaml launch judge_model): the harness reported no id of family sonnet`.
   Each: exit 2; the fragment in stdout; `run_task` never called (monkeypatched to record); exactly one `model` spec seen and no other launch; no `measure/runs/forge-roles` folder. Red before: today the family is refused with `not an exact model id` (rows 1 to 7 fail on the text), row 8 passes no probe at all (red: the judge runs on `sonnet`).
2. `test_resume_refuses_a_folder_of_another_version` (E6; alone guards the resume mix). `cut_run` on MODEL (claude-opus-5-5) with `--arm new`; then (a) sets bound `opus`, family_names `["opus"]`, probe reports `["claude-opus-5-6"]`, `run ... --arm new --resume <cut>` -> exit 2, stdout holds `another step's folder` and both `claude-opus-5-5` and `claude-opus-5-6`; (b) the arm model exact MODEL, `judge_model: "opus"` resolving to claude-opus-5-6 while the folder's judges ran on MODEL -> exit 2, `its judges ran on claude-opus-5-5`; (c) control: probe reports `["claude-opus-5-5"]` -> the resume passes (exit 0, a second folder whose `resumed.txt` names the cut one). Each refusal: `folders(root) == [cut]`. Red before: (a) refused today by the family check with another text; (b) passes today and relaunches.
3. `test_data_rows_of_the_new_sets` (I-4; alone guards the data move), extended: the committed files: every `roles.<role>.bound` and every arms row's `model` and `launch.judge_model` is in `launch.family_names`; no `exams[].model` is (case-insensitive). Red before: the bounds are 5.5 ids.
4. `test_family_resolves_once_for_the_whole_run` (E1, E4, E3's ignored family). Parametrized (bound, judge_model, reported by family -> probes):
   - (`opus`, `opus`, opus -> `["claude-opus-5-6", "claude-haiku-5-6"]`) -> 1 probe;
   - (`opus`, `sonnet`, opus -> `["claude-opus-5-6"]`, sonnet -> `["claude-sonnet-5-6"]`) -> 2 probes;
   - (`--model Opus`, judge_model absent) -> 1 probe, its spec model `opus` (the list's spelling).
   Each: exit 0; every probe spec's `command` equals the doc's `judge_command` and its cwd's task.md equals `seeded.PROBE_TASK`; every non-probe arm spec's model is the arm's exact id and every judge spec's model the judge's; every row of the folder's `runs.jsonl` has that exact `fingerprint.model` and none has `arm == "model"`; `lot.json` exists; stdout holds `model: claude-opus-5-6 (sets.yaml bound opus)` (row 3: `(--model Opus)`); the probe folder is gone after the run (cleanup).
5. `test_exact_and_endpoint_models_are_not_probed` (E2, E5). `served_model` called on an Exam whose `call_arm` stand-in raises: an exact id `claude-opus-5-6` with family_names `["opus"]` -> itself; an endpoints key `subq-x` (GW row) -> itself; a family name that has an endpoints row (`endpoints: {"opus": GW}`) -> itself. No call made.
6. `test_run_model` (RUN_MODEL table): the two rows `["--model", "opus"]`/`["--model", "Opus"]` with `{"family_names": ["opus"]}` change from refusals to probed runs: `call_arm` faked by `probed(["claude-opus-5-6"])`, exit 0, `model: claude-opus-5-6 (--model opus)` / `(--model Opus)`, rows' model `claude-opus-5-6`. The other rows unchanged (controls: green before and after, `--model ''` still refused before any probe).
7. `test_judge_subcommand_resolves_the_judge_family` (E4 on `judge`, L-83): `judge_model: "opus"`, probe reports `["claude-opus-5-6"]`; `seeded.main(["judge", ...])` -> one probe, the judge spec's model `claude-opus-5-6`. Red before: the judge spec carries `opus`.
8. `test_due_family_name` rows added: (`opus`, `opus`) -> `not due: critic 0`; (`sonnet`, `opus`) -> `due: critic model changed`; (`claude-opus-5-6`, `opus`) -> `due: critic model changed`. Controls: green before and after (the `==` branch); they pin the meaning across the `family_of` rewrite with the existing six rows.

The table stays within the branch's code: 8 tests against about 70 code lines; rows 1 and 4 are parametrized, never one per function.

## 9. Small choices closed by the designer

- C1 The probe runs through `judge_command`, not `command`: `command` carries `--agent {role}` and `--tools Read,Glob,Grep`, needing a built arm tree with a role file; `judge_command` runs in a neutral folder with no tools, the cheapest call of the launch row, and passes `--model` the same way. A new data row (`probe_command`) would be a second road for one call (rejected).
- C2 One probe per family per step (`ex.served`), shared by the arm and the judge.
- C3 The probe's files stay under copies_root (raw evidence, as every launch's); "nothing written" of E3 is read as no result folder and no row in any results file (fork F3 if the Lead reads it stricter).
- C4 The probe row is not written to `runs.jsonl` (part 2: `::cut_runs` and `::resume_why` read every non-judge row as an arm run).
- C5 The probe precedes `::resume_runs` (it needs the exact id), so a resume refusal costs one probe; the free resume refusals are not split out ahead of it.
- C6 The family is passed to the harness in the spelling of the `family_names` entry; `--model Opus` probes `opus`.
- C7 `judge model:` is printed only for a resolved judge family; output for exact ids is unchanged.
- C8 The probe's out kind is `model` (`::side(ex, "model", pid)`), apart from `::arm_rows`'s `probe` kind.
- C9 `same_model` keeps its asymmetric meaning (role file family vs bound); only its parse moves to `family_of`.

## 10. Forks (each with options; the spec is written with the recommended one)

- F1 Probe shape: (a) `judge_command` (recommended, C1); (b) `command` in a built arm tree (dearer, a tree per probe); (c) a new `launch.probe_command` row (a second road). Closed as C1 unless the Lead objects.
- F2 `due` blind to a newly served version (5-5 examined, 5-6 served): (a) leave it, say so in EXAMS.md (recommended: `due` is a free weekly read and the exam itself now takes the latest); (b) `due` probes each family (a paid call in a free read command, every week); (c) `due` compares `exams[-1].model` with the newest `fingerprint.model` in the role's result folders (not the served truth: only what last ran). Covering (b) costs about 6 probe calls a week.
- F3 Probe evidence on a refusal: (a) kept under copies_root (recommended, C3: the raw answer is the only witness of why it refused); (b) a temporary folder deleted after the probe (the refusal text then carries the reported ids alone).
- F4 A version served mid-exam (the bare step on 5-6, a participant step on 5-7): each step probes anew; the reuse checks keep each step whole (bare relaunches, the table names each id), but one exam spans two versions. (a) EXAMS.md Part B step 7 makes it a stop condition read from status.py's per-folder model (recommended; text only, part 7.2); (b) code: the driver passes later steps the exact id printed by its first step (the driver copies are per exam, out of this card's owns); (c) an exam-wide pin file read by `run` (new machinery for a rare case).

## 11. Readers of the touched files

The Lead attached no readers list; the search below stands in for it. Grep over the worktree with READER_ROOTS of `forge/tools/dispatch.py::READER_ROOTS` (`forge/`, `factory/`, `.claude/`, `measure/tools/`, `.github/`, `CLAUDE.md`, `AGENTS.md`) less RECORDS (`forge/specs/`, `forge/owner-words.yaml`, `forge/worklist.yaml`, `logs/journal/`) and `forge/archive/`; measure/seeded added because the data files live there.

- `measure/tools/seeded.py` -- pattern `import seeded|seeded\.py|from seeded` (-i), 67 hits in 13 files outside records: forge/tests/test_seeded.py (changes in this card); forge/tests/fixtures/harness.py, refusing_arm.py (docstrings, unchanged); measure/tools/arm.py, price.py, forge/tools/journal.py (comments naming seeded.py as runs.jsonl's writer or arm.py's caller: unchanged, the row form is unchanged); forge/mechanisms.json, forge/calibration.md (`seeded.py due`/`live` and the header: unchanged, `due` keeps its output); forge/refs.json, forge/baselines/suppress.json (card id and noqa count: unchanged, no `# noqa` added); measure/seeded/EXAMS.md (changes in this card); measure/seeded/arms.yaml (note, unchanged).
- `measure/seeded/arms.yaml` -- pattern `arms\.yaml|ARMS_REL|ARMS_FILE` (-i), 14 files: measure/tools/arm.py reads `shapes`, `launch.effort` (`arm.py::launch_effort`) and `launch.family_names` (`arm.py::card_values_why`: a project card naming a family is refused) -- none of the changed values; unchanged. forge/tests/test_score.py and test_codex_arm.py read `shapes`: unchanged. test_arm_prepare.py writes its own arms file: unchanged. forge/mechanisms.json (prose on endpoint rows): unchanged. Task content under measure/seeded/forge (keys, card.md) names the file as text: content, unchanged (D-143CWD (e)). seeded.py and test_seeded.py: this card.
- `measure/seeded/forge/sets.yaml` -- pattern `sets\.yaml|SETS_FILE` (-i), 5 files: seeded.py (`::run_model`, `::load_sets`, `::due`: this card), test_seeded.py (this card), EXAMS.md (this card), worklist.yaml and owner-words.yaml (records).
- `measure/seeded/EXAMS.md` -- read by people and by `forge/tools/refs.py check` (keys, not line numbers); no code parses it (pattern `EXAMS\.md` -i: outside records, seeded.py's docstring cites section 10.3, unchanged).
- Names of the functions changed -- pattern `family_names|judge_model|run_model|same_model|resume_why`, 36 hits in 5 files outside records: arm.py (`family_names` in `card_values_why`, unchanged), arms.yaml (values, this card), EXAMS.md, seeded.py, test_seeded.py (this card).

Blind spots of the readers-search line (critic.md, Review form and plan gate):
- transitive readers: the per-exam driver copies (run_exam.py, status.py, summarise.py under measure/runs/forge-roles/<set>-<date>/) read `runs.jsonl` and pass `--model`; the row form is unchanged; a driver given a family probes per step (F4, EXAMS.md text).
- a built path or name: the probe id `<stamp>-model-<family>` and the out kind `model` are new names under copies_root; `::sessions` cleanup matches by the copies prefix, which covers them.
- a pinned VALUE the plan changes: `claude-(opus|sonnet|haiku|fable)-5-[0-9]` (-i), 221 hits in 82 files outside records, almost all task content, fixtures and measuring cards (measure/free-path, measure/mybooks: D-143CWD (c), cards keep exact ids), rates (measure/rates.yaml, factory/data/rates.yaml: price rows, unchanged); in tests, test_seeded.py's `MODEL` stays claude-opus-5-5 (a fixture, D-143CWD (e)); test_score.py's ids are fixtures. The only values this card changes are the 4 in arms.yaml and the 6 bounds in sets.yaml.
- a short stem: `bound` is a common word (hits in clone_ratchet.py, retro.py, worklist.py are unrelated); owes nothing.
- prose out of scope: forge/specs and reviews name 5.5 ids as records; untouched.
- stale base: `base <sha8> is origin/main: estimate, not verified` -- the designer has no shell; the Lead runs `git -C C:/QAFactory/forge2-wt/t-11113JHC rev-parse --short=8 HEAD origin/main`.

## 12. Analogs and contradictions noticed

- Analog, other node (Fix the class exit): `arm.py::card_values_why` still refuses a family in a project card (the prepared road). D-143CWD (c) keeps exact ids in measuring cards and has a new pass take the latest by editing the card, so it is consistent; not widened here.
- Analog, other node: `.claude/settings.json` the Lead's exact id (D-143CWD (a)) and Codex bindings (D-143CWD (d)) are their own nodes.
- Brief: "`due`: `same_model` with a family on both sides stays true" is already true today (`model == bound`); this card adds only test rows and the shared parse.
- Brief E3 "nothing written" against the probe's raw evidence under copies_root: read as part 9 C3 (fork F3).
- Brief "run_model ... resolves it ONCE before the first launch": the resolution sits after the free checks, not inside `::run_model` (part 3), so a bad key never pays for a probe.

## 13. Reading trail

Read whole or in the named parts (worktree t-11113JHC): CLAUDE.md; .claude/agents/designer.md; forge/owner-words.yaml rows W-838CWD, W-839CWD, D-143CWD (status: kind decision, scope forge, decided_by architect); measure/tools/seeded.py (`::run_model`, `::load_arms`, `::check_row`, `::shape_role`, `::lead_role`, `::overlay`, `::preflight`, `::Exam`, `::claim_dir`, `::resume_folder`, `::resume_why`, `::resume_runs`, `::limit_exit`, `::cut_runs`, `::spec_for`, `::endpoint_check`, `::call_arm`, `::collected`, `::ask_judge`, `::judge`, `::attempt`, `::run_once`, `::matches`, `::judged_now`, `::reusable`, `::arm_rows`, `::cleanup`, `::sessions`, `::run`, `::close`, `::participant`, `::latest_rows`, `::judge_models`, `::snapshot_line`, `::load_sets`, `::role_model`, `::same_model`, `::due`, `::main`); measure/tools/arm.py (header, `::fill`, `::run_cmd`, `::fingerprint`, `::compare`, `::model_status`, `::from_json`, `::outcome`, `::session`, `::launch`, `::card_values_why`); measure/seeded/arms.yaml (whole); measure/seeded/forge/sets.yaml (whole); measure/seeded/EXAMS.md (Part B, section 6; Grep of model/family/bound lines); forge/tests/test_seeded.py (fixtures `world`, `lay`, `fake_cmd`, `arm_in_process`, `stubbed`, `cut_run`, `folders`, `test_judge_model_is_the_judges_alone`, RUN_MODEL and `test_run_model`, `test_due_family_name`, `test_data_rows_of_the_new_sets`, the resume tests); forge/tests/fixtures/harness.py; .claude/agents/*.md `model:` lines (architect fable, builder sonnet, critic opus, designer opus, scout haiku); measure/rates.yaml (claude-opus-5-6 and claude-sonnet-5-6 present); forge/tools/dispatch.py::READER_ROOTS and RECORDS; .claude/agents/critic.md (readers lines); forge/specs/20261225-seeded-limit-resume-spec.md (form).
Facts added by the designer, each measured by Read or Grep in this worktree: the role files' `model:` lines (Grep `^model:` in .claude/agents, 5 hits); `arm.py::card_values_why` reads family_names (Read); rates rows for 5-6 ids (Grep, 3 hits); `::cut_runs` and `::resume_why` read every non-judge row as an arm run (Read). Estimates: the probe's price; the code-line count; the base sha.
