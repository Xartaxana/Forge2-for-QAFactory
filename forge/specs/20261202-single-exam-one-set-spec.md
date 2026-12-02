# The single exam as one set: every participant takes all tasks, one table (t-9198)

task: t-9198 · role: designer · status: draft for the Lead's acceptance · base: w/single-exam
designer: this draft (t-9198). manifest-skip: none.
Intent brief: forge/specs/20261202-single-exam-one-set-plan.md (W-297), section "What changes". Form: forge/specs/20261201-exam-runner-single.md.

Goal (W-291, W-294, W-257): the six folders are one set; a participant (one role's rules on one model) runs all of it; the arm without rules runs once per model; `score` prints one table, one total for all, with the strict count, the share of runs caught, false alarms, by role of origin and by step. Nodes: N2 (data, text) then N1 (code). No task or key is rewritten; nothing is cut; no run is started.

## 1. Frame

**variety: none of a new kind** -- one tool, one launch road (`seeded.py run`); the differences are data: (a) a set of one folder (today's `--set <role>`) or several (a `sets` row) -> one resolver, set_folders (N1 item 1); (b) a role with an agent file or built from a rule file -> the existing `role_from` road, bare too under a neutral name (`as_role`, item 3); (c) which arms reuse runs -> a row key `reuse`, never the arm id (item 4); (d) folders written before (no folder in the task id, no `role`) -> the folder's set name as default (item 5). No `narrows` line.

**factory/:** not touched (no `factory/` path in any owns), so no line of `factory/RULES.md` is in reach. The 13 axes of the plan's section "What is touched" stay untouched.

**Checks added or altered** (owner served, class):

| check | owner | class |
|---|---|---|
| a `sets` row: name, folders, step keys and values (N1 item 1) | data (code) | shape |
| `--set` names a set row or a folder, never both, never neither (item 1) | data (code) | xref |
| a step row names an item (kind item) of a key in the set (item 1) | data (code) | xref |
| `--role` required when the set holds more than one folder (item 2) | data (code) | presence |
| `as_role` names a `role_from` key of its row (item 3) | data (code) | xref |
| a reused run was judged on today's judge model; at most RUNS reused (item 4) | data (code) | xref |
| the table: solved, runs caught, false alarms per participant, origin, step (item 5) | intent (W-291: one total for all; the owner reads it) computed by code | presence |
| the step of an unnamed plant (N2) | judgment (N2's builder proposes, the Lead accepts at acceptance) | judgment (P27) |

**Direction of error.** `score` moves from a per-role report to the table the owner decides models and rules from (phase 4 of the plan: W-295, L-103) -- advice becomes a gate. The costly error is a participant ranked above or below another for a reason that is not its ability. Ways in and guards:
1. Different denominators. Guard: the total is the union of plants over every participant read; a participant without rows on a plant shows it in `not run`, never a smaller total.
2. A participant measured on other bytes (a key or task fixed between participants, a re-pinned export). Guard: the `snapshot:` line lists distinct trees and judge models and every task whose `fingerprint.task` differs across participants.
3. The shared bare arm reused with another judge, or with more runs than a rules arm. Guards: a reused run counts only when its judges ran on today's judge model; at most RUNS (3) runs reused per task and arm; the table shows item runs beside the strict count.
4. A stale participant (a run from before a set change) silently in the table. Guard: the `folder` column names the folder each participant's rows come from; unfinished folders are listed, never read.
5. Steps that are guesses read as measurements. Guard: steps are data read at score time; N2 lists each step's carrier or `estimate`; a plant with no step row is `none`, never dropped.
The other direction (a real difference hidden by the strict count): the share of runs caught stands beside it (plan, world practice row 4).

**Adversarial inputs:** a set row naming a folder twice or a folder with no task; a set name that is also a folder; a step `true`, `0`, `6`, `"2"`, `1.0`; a step key of two parts or naming an intact passage; `--role` empty or capitalised; `--table` with `--date`; a set with only unfinished folders; old rows with no `role` and unprefixed task ids; two judge models in one set; four bare runs on one task after two runs in parallel. Each has a row in section 4.

**Contradictions in the brief (reported):**
- C1. "Without rules the roles do not differ" (plan, Tool) is not true in bytes: seeded.py::shape_role keeps the role file's front matter in the bare arm (descriptions differ: `.claude/agents/scout.md` "Reads the repository and reports with a trail; writes nothing.", critic.md "Reviews work against its spec and writes one verdict file."); seeded.py::lead_role writes the role name. Fork F1.
- C2. "Bare once per model" and "a third run on disagreement" (both decided in the plan) together need the bare arm reused across participants; the runner spec forge/specs/20261201-exam-runner-single.md (item 2) decided bare is never reused, for a reason (another judge, more runs). N1 item 4 meets that reason with two guards (fork F6).
- C3. Edge 3 asks false alarms by step, but a step belongs to a plant (map: "the step of a plant"), and an intact passage is no plant. Fork F3.
- C4. The runner spec kept existing test rows byte-identical; the task id now gains its folder, so named expected strings change (N1 DoD).

## 2. The data model (where each thing is stored)

- **Task id.** `<folder>/<task>`, e.g. `scout/T1`, in every key map, run row (`task`), score row and output line. Collisions vanish: the folder is part of the id (fact: `T1` exists in five folders, the Lead's facts). Item ids stay as in each key (seeded.py::check_ids keeps them unique inside a key); the pair (task, item) is unique across the set.
- **Role of origin.** The `<folder>` part of the task id: stored nowhere else (one carrier, the path). An old row whose task holds no `/` takes the set name of its result folder.
- **Step.** `measure/seeded/forge/sets.yaml`, new top-level key `sets`, row `all`, field `steps`: `{"<folder>/<task>/<item id>": 1..5 | null}`. Keys are not touched (non-goal; seeded.py::fields refuses an unknown key field). The arm tree never holds it: `measure/seeded` is in seeded.py::ALWAYS.
- **The set.** The same row: `"sets": {"all": {"folders": ["scout", "builder", "critic", "designer", "lead", "architect"], "steps": {...}}}`. A folder under `measure/seeded/forge/` is itself a set of one folder (the special case, no row).
- **Participant.** (arm id, role as built, `fingerprint.model`); the role as built goes into each score row as `role` (N1 item 5); for bare it is `as_role` (`worker`), so bare rows of one model are one participant whoever launched them.
- **Results.** `measure/runs/forge-roles/<set>/<yyyymmdd>[-n]/` as today (`--set all`: base `measure/runs/forge-roles/all/`); copies `<copies_root>/forge-roles/<set>/<stamp>`.
- **Exam rows in sets.yaml.** `roles.<role>` rows stay (units, bound, exams); a one-set exam is recorded by the Lead by hand under each participant's role with `"set": "all"` (EXAMS.md section 7, N2). `due` reads `exams[-1].sha` only (seeded.py::exam_sha): unchanged, so a participant's role is reset by its exam row and the builder's (no participant) stays at 02.12.

## 3. Node N2 -- the set row and the text (builder, runs first)

- owns: `measure/seeded/forge/sets.yaml`, `measure/seeded/EXAMS.md`; and `forge/calibration.md` only if F5 (a) is taken.
- not owned and not touched: every key, task.md and input/ file; seeded.py; arms.yaml; every result folder.
- size: about 100 JSON lines of data, about 12 lines of text.

### Item N2.1 The `sets` row

File `measure/seeded/forge/sets.yaml`: add the top-level key `sets` after `roles` (JSON syntax, two-space indent as the file): `"sets": {"all": {"folders": ["scout", "builder", "critic", "designer", "lead", "architect"], "steps": {...}}}`. seeded.py::load_sets reads only `roles` today, so the row is inert until N1.

`steps`: one row per plant (every `items[].id` of every key.yaml under the six folders, never an `intact` id), key `<folder>/<task>/<item id>`, value by this order of carriers:
1. a row of forge/specs/20261201-single-exam-map.md naming the item in its "from" column (`есть, T3-2` under role scout -> `scout/T3/T3-2`; the step is the section heading's number);
2. else the step a set spec gives the item's task: forge/specs/20261201-exam-set-designer.md (ladder: T1 2, T2 3, T3 4, T4 3), forge/specs/20261201-exam-set-architect.md (T1 2, T2 3, T3 4, T5 5), forge/specs/20261202-exam-architect-t4-pair.md (T4 5, T10 5);
3. else per fork F2.

Test (a scratch script under `scratchpad/t-<task>-1`, json only): the set of `<folder>/<task>/<id>` over every `items` of the six folders' key.yaml files equals the set of `steps` keys, and every value is in 1..5 (null only under F2 (b)); print both counts and both differences -> `88 88 [] []` once t-9197 has built T10 (87 before: the Lead's facts).

Hand-back: a list `<key> <step> <carrier>` for every row, carrier `map <section>`, `set spec <file>::<task>` or `estimate: <map row type matched>`.

### Item N2.2 The lines of measure/seeded/EXAMS.md

Section 6, Running:
- the Command bullet's first sentence becomes the `run` usage of N1 item 2, plus: "A set is a `sets` row of sets.yaml (the single exam: `all`, the six folders) or one folder under `measure/seeded/forge/`; tasks: every task of the set; rules: the role's (W-257); `--role` defaults to the folder's name for a one-folder set, else it is required. A task id is `<folder>/<task>`." Its sentence "The single exam: `--arm new --arm bare`, once per model" becomes: "The single exam: one run per participant, `--set all --role <role> --model <id> --arm new --arm bare`; the bare arm (built as `worker`, no rules) is launched for a model's first participant and reused by the next, topped up to 3 where they disagree. Run participants of one model one after another, never in parallel."
- the "Twice at least" bullet's last sentence becomes: "An arm row with `reuse: true` (old and bare) reuses earlier measured runs of the same set whose fingerprint is equal and whose judges ran on today's judge model, at most 3 per task; new is launched at every exam."

Section 7, Judging and scoring, a new bullet after "Report per arm": "**The table (W-291).** `seeded.py score --set all --table [--rule all|majority]` reads the latest finished folder of each participant (arm, role, model): solved of one total (strict under `all`), item runs caught, false alarms, the folder; then by role of origin (the task's folder) and by step (`sets.all.steps`; no step: `none`; passages have none). The total is the plants any participant ran: compare it with the set (62 tasks, 88 plants). The `snapshot:` line must name one tree, one judge model and no task with differing bytes, or the table compares unlike runs."

Section 7, the "Record the exam row" bullet gains: "A one-set exam is recorded under each participant's role with `\"set\": \"all\"`; `due` then counts that role's edits from it."

Test: none (text); the Lead reads it against N1 at acceptance.

## 4. Node N1 -- the runner (builder, after N2 is merged)

- owns: `measure/tools/seeded.py`, `forge/tests/test_seeded.py`, `measure/seeded/arms.yaml`.
- not owned and not touched: arm.py, test_score.py, the fixtures harness.py and refusing_arm.py, every key and task folder, every result folder.
- size: about 110 code lines; if the table (item 5) passes 50 lines, stop and hand back `decomposable:` (items 1-4, item 5).

### Item 1. The set and its steps

File `measure/tools/seeded.py`.
- New constants: `STEPS = (1, 2, 3, 4, 5)`; `STEP_KEY = re.compile(r"([a-z0-9_-]+)/([^/\s]+)/([^/\s]+)")`.
- `load_sets(root)` keeps its checks and return value; after the roles loop it calls `check_set_rows(doc.get("sets", {}))`.
- New `check_set_rows(sets)`: refuse (`Refuse("%s: ..." % SETS_FILE)`, naming the set and field) when: `sets` is not a dict; a name fails SET_RE; a row fails `fields(row, ("folders", "steps"), ("folders",), where)`; `folders` is not a non-empty list of distinct strings each matching SET_RE; `steps` (default `{}`) is not a dict; a step key fails `STEP_KEY.fullmatch` or its first part is not in `folders`; a value is not None and not (`type(v) is int and v in STEPS`) (so `True`, `1.0`, `"2"`, `0`, `6` refuse); one key carries two different values in two rows.
- New `set_rows(root)`: `{}` when `os.path.isfile(os.path.join(root, SETS_FILE))` is false; else `load_sets(root)` (for its checks) and then the file's `sets` mapping (`read_doc` again or a shared reader: builder's choice).
- New `set_folders(root, name)`: `rows = set_rows(root)`; `is_dir = os.path.isdir(os.path.join(root, SETS_REL, name))`; both -> `Refuse("--set %s: a set row in %s and a folder %s/%s; rename one" % ...)`; a row -> `rows[name]["folders"]`; a folder -> `[name]`; neither -> `Refuse("--set %s: no set row in %s and no folder %s/%s")`.
- New `task_ids(root, name)`: `[f + "/" + t for f in set_folders(root, name) for t in tasks_of(root, f)]` (tasks_of refuses a folder with no task, naming it).
- New `task_dir(root, task)`: `os.path.join(root, SETS_REL, *task.split("/"))`.
- New `check_steps(root, name, keys)`: for every step key of `set_rows(root).get(name, {}).get("steps", {})`: `f/t/i` -> refuse `"%s set %s steps %s: no such plant (an item of a key in the set)"` unless `f + "/" + t in keys` and `i` is an `items[].id` of `keys[f/t]` (an intact id refuses too).
- New `all_steps(root)`: the union of `steps` over every set row (`{}` with no file).

Test (new `test_set_rows`, parametrized, rows (sets.yaml `sets` value, expected exit, fragment)), run through `seeded.main(["run", "--set", "duo", "--role", "critic", "--root", root])` with `run_task` monkeypatched as test_run_model does; the world gains folder `scout/T1` (a copy of critic/T1) via a `lay` keyword: see section 5, table A.

### Item 2. `run --role`, task ids, the Exam

File `measure/tools/seeded.py`.
- `main`: `sub.choices["run"].add_argument("--role")`. Module docstring: the `run` line becomes `seeded.py run --set <set> [--role <role>] [--model <id>] [--arm <id>]... [--repeat N] [--root D]` and gains "a set is a sets.yaml `sets` row or one folder; tasks from the set, rules of --role (default: the one folder's name)".
- `run(a)`, in this order (every refusal still before `Exam`, so no result folder): `name = check_set(a.set)`; `folders = set_folders(a.root, name)`; role: `a.role` given and not `SET_RE.fullmatch(a.role)` -> raise `Refuse("--role %r: a role name ([a-z0-9_-]+)" % a.role)`; given -> `a.role`; absent and `folders == [name]` -> `name`; absent otherwise -> raise `Refuse("--role: set %s holds %d folders; name the rules (--role <role>)" % (name, len(folders)))`; `doc`, `rows`, `model` as today (run_model reads the role's bound); `keys = {t: load_key(a.root, *t.split("/")) for t in task_ids(a.root, name)}`; `check_steps(a.root, name, keys)`; `preflight(doc, rows, role)`; `check_packets(a.root, keys)`; `ex = Exam(a.root, role, doc, keys, name)`.
- `check_packets(root, tasks)`: the folder is `task_dir(root, task)` (the `role` parameter goes).
- `Exam.__init__(self, root, role, doc, keys, name=None)`: `self.name = name or role`; `out`, `copies` and `prior_rows` use `self.name` where they use `role` today. `self.role` stays the rules' role.
- `fresh`: the task folder is `task_dir(ex.root, task)`; `build(ex.doc, row, built_role(row, ex.role), ...)`.
- `new_id`: `"%s-%s-%s-%d" % (ex.stamp, task.replace("/", "."), who, ex.seq)` (a run id names a copies folder; seeded.py::repetition splits only the stamp).
- `judge(a)`: `name = check_set(a.set)`; `ids = task_ids(a.root, name)`; `task = a.task if a.task in ids else "%s/%s" % (name, a.task)`; not in ids -> `Refuse("--task %s: not a task of set %s" % (a.task, name))`; `key = load_key(a.root, *task.split("/"))`; `Exam(a.root, name, doc, {task: key}, name)`; the rest unchanged.

### Item 3. The bare arm without a role (fork F1)

- `ROW` gains `"as_role"` and `"reuse"`; `ROW_TYPES` gains `"as_role": str, "reuse": bool`.
- `check_row`: when `as_role` is present, refuse unless `SET_RE.fullmatch(row["as_role"])` and `row["as_role"] in row.get("role_from", {})`: `"%s: as_role %s needs a role_from row of that name"`.
- New `built_role(row, role)`: `return row.get("as_role", role)`.
- `preflight`: `overlay(doc, row, built_role(row, role))`.
- `spec_for(ex, model, run_id, who, parts, command_key, role=None)`: `"role": role or ex.role`; `attempt` and `arm_rows` pass `built_role(row, ex.role)` (so `--agent worker`); the judge call is unchanged.
- No new builder: seeded.py::lead_role already writes `LEAD_HEAD % ("worker", ...)` + the row's `body` and ignores the source bytes when `body` is present.
- `measure/seeded/arms.yaml`, row `bare`: `"as_role": "worker"`, `"role_from": {"worker": "forge/COORDINATOR.md"}` (lead and architect keys go: never read with `as_role`), `"reuse": true`. Row `old`: `"reuse": true`. Row `new`: unchanged. The `note` gains: "bare is built as the role `worker` (as_role), shared by every participant of a model; reuse marks the arms whose earlier runs are reused."

Test: a TREE-like row: `build` of the bare row with `as_role` for role `critic` and for role `scout` -> `.claude/agents/worker.md` equal to `b"---\nname: worker\ndescription: Rules of the worker role; follow them for the task you are given.\ntools: Read, Glob, Grep\n---\nDo the task.\n"` in both, no `.claude/agents/critic.md`, and equal `rules_bundle`; REFUSALS rows: `as_role` with no `role_from` entry -> `as_role worker needs a role_from row`; `as_role` `"Worker"` -> the same refusal; `reuse` `"yes"` -> `field reuse must be a bool`.

### Item 4. Reuse by data, judged on today's judge (fork F6)

`reusable(ex, task, row, fp)`:
- `if not fp or not row.get("reuse"): return []` in place of the `row["id"] != REFERENCE` test; the docstring names `reuse`.
- judge model now: `jm = ex.doc["launch"].get("judge_model") or row["model"]`.
- New `judged_now(ex, rid, jm)`: the judge run ids of `rid` are the comma-split parts of the `judge` field of its score rows in `ex.prior[1]` that are keys of `ex.prior[0]`; true when every one has `fingerprint.model == jm` (a run with no judge row, all `run`-judged, is true).
- return `sorted(rid for rid, r in ex.prior[0].items() if rid not in failed and matches(r, task, row["id"], fp) and judged_now(ex, rid, jm))[:RUNS]`.
- `REFERENCE` stays as the score's reference (seeded.py::reference); only reuse moves to data.

Test (new `test_reuse_by_data`, parametrized; ex built as test_only_the_old_arm_is_reused builds it, with one judge row `J` and one score row `{"run": "A-1", "judge": "J", "catch": "caught"}`): (row, judge row model, prior runs, expected): `{"id": "bare"}` -> `[]`; `{"id": "bare", "reuse": True}`, J on MODEL -> `["A-1"]`; the same, J on `other` -> `[]`; `{"id": "old"}` (no key) -> `[]`; four matching runs `A-1..A-4` -> the first three. test_only_the_old_arm_is_reused: its old row becomes `{"id": "old", "reuse": True}`; the world fixture's old row gains `"reuse": True` (test_three_exams_with_reuse then reuses as today).

### Item 5. The participant table

- `score_rows(key, task, run_row, verdicts, role=None)`: each row gains `"role": role` when role is not None; `attempt` passes `built_role(row, ex.role)` through verdicts_for's caller (attempt calls score_rows itself). Runs.jsonl rows are unchanged.
- `main`: `sub.choices["score"].add_argument("--table", action="store_true")`. `score(a)`: when `a.table`: `a.date` given -> `Refuse("--table reads the latest folder of every participant; --date names one folder")`; else `print("\n".join(table(a.root, check_set(a.set), a.rule)))`, return 0. Without `--table`, score is unchanged (old folders score as before).
- New `participant(s, name)`: `(s["arm"], s.get("role") or name, s.get("fingerprint", {}).get("model") or "unmeasured")`.
- New `latest_rows(base, name)`: days under base sorted by day_key; a day without FINISHED goes to `skipped`; for each finished day in order, group its score rows by participant: a later day replaces an earlier one's rows of the same participant; returns `({who: (day, once(rows))}, skipped, judge models)` -- judge models = distinct `fingerprint.model` of `arm == "judge"` rows in runs.jsonl of the days chosen. No finished day -> `Refuse("%s/%s: no finished result folder (skipped: %s)")`.
- New `origin(task, name)`: `task.split("/")[0] if "/" in task else name`; `step_of(task, item, name, steps)`: `steps.get("%s/%s/%s" % (origin(task, name), task.split("/")[-1], item))`, None -> `"none"`.
- New `tally(rows, keys, rule)`: over the given (task, item) keys: `solved` = keys whose seeded.py::outcomes value is `caught`; `not_run` = item keys with no row; `rc`, `rr` = item rows with catch `caught`, with `caught` or `missed`; `fa` = intact keys with any row `caught`; `k`, `q` = intact rows `caught`, and `caught` or `missed`.
- New `table(root, name, rule)` returns lines, exactly:
  - `table <name> (rule <rule>): <N> items, <M> intact passages, <P> participants; skipped (run did not finish): <days or none>` (N, M from seeded.py::ledgers over all chosen rows by kind);
  - `snapshot: trees <distinct fingerprint.tree, sorted, ", ">; judges <judge models or none>; tasks with differing bytes: <tasks whose measured rows carry more than one fingerprint.task, or none>`;
  - `| participant | solved | not run | item runs caught | false alarms | passage runs marked | folder |`, then one row per participant: `| <arm> <role> <model> | <solved> of <N> | <not_run> | <rc> of <rr> | <fa> of <M> | <k> of <q> | <day> |`;
  - `by origin`, `| participant | origin | solved | item runs caught | false alarms |`, rows per participant and origin (origins sorted) with totals of that origin's items and passages: `| ... | <o> | <s> of <n_o> | <rc> of <rr> | <fa> of <m_o> |`;
  - `by step`, `| participant | step | solved | item runs caught |`, rows per participant and step (1..5 then `none`, only steps present among the N items): `| ... | <k> | <s> of <n_k> | <rc> of <rr> |`. steps = `all_steps(root)`; a Refuse from it replaces the block by one line `by step: not shown (<message>)` (an old exam scores with a broken sets.yaml, as seeded.py::residual_of reasons).
  - participants ordered by (arm in (old, new, bare) first, then id; role; model).

Test: section 6, lines 1 and 2.

## 5. Edges, each with its invariant

- One set, all tasks (W-294): `run` loads `task_ids` of the whole set; there is no task filter. Rules of the role only (W-257): `--role` picks the arm rows' role files; tasks never change the rules.
- No id collides (edge 2): the task id carries its folder; item ids stay unique per key (check_ids); a run id replaces `/` by `.` (new_id).
- No verdict reads `caught` without a measured outcome (I9): tally counts only seeded.py::outcomes `caught`; the table never fills a missing plant: it is `not run`.
- One measured id per participant (I1): run_model and one_model unchanged; bare reuse needs an equal fingerprint (matches) on the same model.
- Every arm at least twice (W-200): repeated() unchanged; reused runs count as today.
- Old result folders still score (edge 4): `score` without `--table` is byte-for-byte today's path; the table reads unprefixed tasks and rows with no `role` with the folder's set name.
- One road (edge 4): `seeded.py run` stays the one launch; `--set <role>` is the set of one folder (rules of that role by default), never a second path; `due` unchanged; sets.yaml `roles` rows unchanged, `sets` added.
- The T4 pair (edge 5): `architect/T4` and `architect/T10` are picked up by tasks_of (folders holding task.md); their steps are rows of N2.1 (5 each, the pair spec).
- Refusals before the first launch: set, role, steps and as_role checks sit before `Exam`.

**Table A -- awkward inputs of the new flags and data (expected exit and fragment).**

| input | result |
|---|---|
| `--set critic`, no `--role` | role critic; task ids `critic/T1` |
| `--set duo` (row, 2 folders), no `--role` | 2, `set duo holds 2 folders` |
| `--set duo --role ""` / `--role Scout` | 2, `--role '': a role name` / `--role 'Scout': ...` |
| `--set duo --role builder` | runs (a non-participant is the Lead's choice, not code's) |
| `--set nothing` | 2, `no set row ... and no folder` |
| `--set critic` with a row `critic` too | 2, `a set row ... and a folder` |
| row with `folders: []` / `["critic","critic"]` / `["x/y"]` | 2, names `folders` |
| row folder with no task.md under it | 2, `no task` (tasks_of) |
| step `1`, `5`, `null` | accepted |
| step `0`, `6`, `true`, `1.0`, `"2"` | 2, names the key |
| step key `critic/T1` (two parts) / folder not in the row | 2, names the key |
| same key, two rows, values 2 and 3 / 2 and 2 | 2 / accepted |
| step naming an absent item or an intact id | 2, `no such plant`, no result folder |
| unknown field in a set row | 2, `unknown field` |
| sets.yaml absent, `--set critic` | runs as today |
| `score --table --date 20261202` | 2, `--table reads the latest folder` |
| `score --table`, no folder / only unfinished | 2, `no finished result folder` (skipped listed) |
| one finished, one unfinished folder | table; `skipped (run did not finish): <day>` |
| `--table --rule majority` | solved by majority; the header names it |
| participant with rows on 1 of 2 tasks | `solved s of 2`, `not run 1` |
| two judge models in the chosen folders | `judges a, b` |
| sets.yaml broken at score | table; `by step: not shown (...)` |
| 4 matching bare runs on a task | 3 reused |

## 6. Readers of the files the nodes change

The Lead's list (facts: case-insensitive file counts; seeded.py 126, sets.yaml 21, EXAMS.md 46, arms.yaml 44; code and rule carriers named), each answered:
- forge/tools/journal.py: seeded.py::append calls journal.append_bytes; unchanged.
- forge/tests/fixtures/harness.py, forge/tests/fixtures/refusing_arm.py: launched through arm.py; unchanged (`--agent worker` is an argv value the fixture ignores; the builder confirms by the story test).
- forge/tests/test_seeded.py: changes in N1 (new tests; the named rows of the DoD).
- forge/mechanisms.json (the seeded.py entry: launches only through arm.py, every arm at least twice): still true; unchanged.
- forge/refs.json (seeded.py, test_seeded.py: token S11-1 allowed): unchanged; the docstring keeps `S11-1`.
- forge/calibration.md R1 (`seeded.py run --set <role>` for a due role): still runs (one-folder set) but is the road the plan retires; fork F5.
- measure/tools/arm.py: reads the spec's `role` for `{role}`; unchanged.
- measure/tools/price.py: reads runs.jsonl, whose rows are unchanged (the `role` field goes into scores.jsonl only); unchanged.
- arms.yaml readers: seeded.py::load_arms (ROW, ROW_TYPES: N1), forge/tests/test_score.py (reads `shapes` only; unchanged), test_seeded.py (SHAPE, data test).
- sets.yaml readers: seeded.py::load_sets (due, run_model: N1 adds check_set_rows; a broken `sets` row now refuses `due` too, the same file), the new set_rows/all_steps (N1); test_seeded.py writes its own sets files.
- EXAMS.md readers: workers building or running exams; named in forge/owner-words.yaml, forge/worklist.yaml, measure/seeded/forge/critic/T14/key.yaml (runner spec section 6); none parses it; changes in N2.
- measure/runs/forge-roles/*: read only by seeded.py (Grep `scores\.jsonl|forge-roles` over measure/tools: 1 file, seeded.py); unchanged.
- forge/specs/20261201-exam-runner-single.md: the record of item 2's bare-not-reused decision; superseded in that point by N1 item 4; unchanged (history).

Blind spots (`.claude/agents/critic.md`, Review form and plan gate): Grep -i `seeded|arms\.yaml|sets\.yaml|EXAMS\.md` over `forge/tools/**`, `forge/hooks/**`, `factory/**`, `.claude/**`: 3 hits in 1 file (forge/tools/journal.py, answered above); positive control, same tool and globs, `ratchet`: 197 hits in 14 files. No hook, factory file or agent file reads these files.

## 7. Test lines, strongest first (forge/tests/test_seeded.py)

1. `test_one_set_two_participants` (the story): `lay` gains a keyword `folders=("critic",)`, writing the same task and KEY under each folder; root with `folders=("critic", "scout")` and a sets.yaml `{"roles": {"critic": {"units": ["a.md"]}}, "sets": {"duo": {"folders": ["critic", "scout"], "steps": {"critic/T1/T1.D1": 1}}}}`; doc = world doc with new `role_from {"scout": "forge/COORDINATOR.md"}` and bare `as_role "worker"`, `role_from {"worker": "forge/COORDINATOR.md"}`, `reuse True`; `fake_build`, `arm_in_process`, `fake_cmd`. `run --set duo --role critic --arm new --arm bare` then `--role scout`, both exit 0. Asserts: folder 2's bare run ids equal folder 1's (3 per task: reused, none launched); new run ids disjoint; `score --set duo --table` prints exactly `table duo (rule all): 2 items, 2 intact passages, 3 participants; skipped (run did not finish): none`, `snapshot: trees <export sha>; judges claude-opus-5-5; tasks with differing bytes: none`, the header row, `| new critic claude-opus-5-5 | 2 of 2 | 0 | 6 of 6 | 0 of 2 | 0 of 6 | <day1> |`, the same for `new scout` with `<day2>`, `| bare worker claude-opus-5-5 | 0 of 2 | 0 | 0 of 6 | 0 of 2 | 0 of 6 | <day2> |`; by origin `| new critic claude-opus-5-5 | scout | 1 of 1 | 3 of 3 | 0 of 1 |`; by step `| new critic claude-opus-5-5 | 1 | 1 of 1 | 3 of 3 |` and `| ... | none | 1 of 1 | 3 of 3 |`. `score --set duo --date <day1>` holds `critic/T1 T1.D1 forge-roles.1.md#c8 GAIN | ...`. Expected from: section 4 items 2-5, W-291 (a count that differs: the builder derives it from the rows and says so).
2. `test_table_edges`, table B (score rows written straight into result folders): a participant without one task -> `not run 1`; a later folder replaces an earlier one; an unfinished folder listed; old rows (task `T1`, no `role`) -> participant `<arm> critic <model>`, origin `critic`; two judge models; differing `fingerprint.task` -> listed; broken sets.yaml -> `by step: not shown`; `--table --date` -> 2; no finished folder -> 2.
3. `test_set_rows`: the data rows of table A (sets.yaml, set and role inputs; a refusal leaves no result folder).
4. `test_reuse_by_data` (item 4) and the as_role build row and REFUSALS rows (item 3).
5. `test_data_rows_of_the_new_sets` gains: `seeded.check_steps(ROOT, "all", {t: seeded.load_key(ROOT, *t.split("/")) for t in seeded.task_ids(ROOT, "all")})` passes on the committed files.

## 8. DoD

**N2:** item N2.1 as specified, the test command's output in the hand-back with the step list and carriers; item N2.2's lines; the files stay English, no Cyrillic in sets.yaml (EXAMS.md quotes none); `python -B forge/tools/refs.py check` green.

**N1:**
- Items 1-5 as specified; the module docstring names `--role`, `--table`, `as_role`, `reuse`.
- Existing rows changed, and only these: the world fixture's old row gains `"reuse": True`; test_only_the_old_arm_is_reused's old row gains `"reuse": True`; the item-line strings of test_three_exams_with_reuse and test_two_arms_without_old read `critic/T1 T1.D1 ...`; every other existing row unchanged and green.
- One verification run after the last edit, narrow target: `python -B -m pytest forge/tests/test_seeded.py forge/tests/test_score.py -q`, its tail in the hand-back.
- `python -B measure/tools/seeded.py score --set critic --date 20261201` and `--set architect --date 20261201` run on the committed folders: output equal to before the change (old folders score as before), stated in the hand-back.
- The committed data loads: test line 5 green (every key of set `all` and its steps), named in the hand-back.
- `python -B forge/tools/refs.py check` green; changed files English, no Cyrillic.

## Forks

- **F1 (C1) the bare arm's role file.** (a) neutral: `as_role: worker`, one bare per model shared by every participant [recommended: the plan's premise made true in bytes; ~8 lines; bare's rules_bundle changes once, so no old bare run is reused]; (b) bare per participant, built from its role's front matter as today: no sharing, 6 bare runs instead of 4 in the first exam (about two extra opus bare runs over 62 tasks: estimate, not verified, from the plan's price rows); (c) once per model with the first participant's role: the bytes of other participants' bare differ from what they are compared with.
- **F2 the step of a plant no carrier names** (scout, builder, critic and lead tasks marked "new" in the map; designer T5-T8; architect T6-T9). (a) N2's builder proposes a step from the map row whose type the task matches, each listed `estimate` with the row; the Lead accepts or edits at acceptance [recommended: every plant has a step before the first run; one producer node]; (b) `null` until the first run measures them (map: "after the first run the tasks are re-sorted by the measured"): the first table shows them under `none`; (c) the owner assigns them.
- **F3 (C3) false alarms by step.** (a) passages carry no step; the step block shows items only, false alarms by origin [recommended]; (b) a passage takes its task's step (undefined when a task's plants differ in step: scout T4 holds steps 2 and 3).
- **F4 when steps are read.** (a) at score time from sets.yaml [recommended: a re-sort after the first run re-reads every table without a re-run]; (b) frozen into score rows at run: a table never moves, a re-sort needs a rewrite of the rows.
- **F5 forge/calibration.md R1.** (a) N2 changes its command to `seeded.py run --set all --role <role> --arm new --arm bare` [recommended: one road for a due role]; (b) unchanged: `--set <role>` still runs one folder, the road the plan retires stays the documented one. A rule file: the Lead's or the owner's word.
- **F6 (C2) the judge check on reuse, for every reused arm.** (a) old and bare alike [recommended: the class -- a reused run judged by another model -- holds for old too; cost: an old run judged by another model is launched again]; (b) bare only.

## Forks decided (02.12.2026, by the Lead, until the owner's word: W-299, she is away)

F1 (a), F2 (a), F3 (a), F4 (a), F5 (a), F6 (a): each the recommended option. F5 changes one command line of forge/calibration.md (a rule file): N2 owns it, and the merge commit carries the `axes:` and `tier:` lines. The six are on the owner's list as one work-list row.

## Small choices closed

- The set row lives in sets.yaml (one file, one loader) rather than a new file.
- The task id is always `<folder>/<task>`, a one-folder set too: one form; cost: the old arm's earlier runs (task `T1`) are not reused once by a later `--set critic` three-arm run.
- `worker` as the neutral name; its dummy `role_from` source (forge/COORDINATOR.md) is read and ignored by lead_role, as for the Lead's bare arm today.
- The table takes the latest finished folder per participant; the folder column shows which.
- The total is the union of plants run, not the set's current count (an old exam scores without today's keys); EXAMS.md tells the reader to compare.
- At most RUNS (3) runs reused per task and arm, earliest first by run id.
- Two nodes, data first: N1's committed-data test reads N2's row; arms.yaml goes with N1 because seeded.py::check_row refuses its new fields until N1.

## Reading trail

- Worktree: the plan whole; forge/specs/20261201-exam-runner-single.md whole; forge/specs/20261202-exam-architect-t4-pair.md whole; forge/specs/20261201-single-exam-map.md whole; forge/specs/recon/20261202-single-exam-world-practice.md whole; measure/tools/seeded.py (constants to run, score to due, main); measure/tools/arm.py (Grep `{role}`, fingerprint); measure/seeded/arms.yaml and sets.yaml whole; measure/seeded/EXAMS.md sections 4-7; forge/tests/test_seeded.py (world, lay, TREE, rows, CLASSES, the story tests, RUN_MODEL and later); .claude/agents front matter (Grep); forge/specs/20261201-exam-set-designer.md and -architect.md (Grep `step`); forge/refs.json (seeded entries); forge/mechanisms.json and forge/calibration.md (Grep `seeded`).
- Measured here (Grep, no shell): key.yaml files: 61 (Glob `measure/seeded/forge/*/*/key.yaml`, agreeing with the Lead's count); `You are the (Lead|Architect)`, -i, over measure/seeded/forge: 19 task.md (the plan's 19); readers blind spots and control (section 6); `scores\.jsonl|forge-roles` over measure/tools: 1 file; W-257, W-291, W-294, W-296, W-297 present in forge/owner-words.yaml (5).
- Cited from the Lead's facts, not re-measured: 87 plants and 60 passages; `T1` in five folders; the 02.12 command lines; reader counts.
