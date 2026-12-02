# The single exam as one set: every participant takes all tasks, one table (t-9198)

task: t-9198 · role: designer · status: fix round r1 (verdict t-9200) · base: w/single-exam
designer: resubmission t-9198. manifest-skip: none.
Intent brief: forge/specs/20261202-single-exam-one-set-plan.md (W-297), "What changes". Form: forge/specs/20261201-exam-runner-single.md. r1 fix lines: the last section.

Goal (W-291, W-294, W-257): the six folders are one set; a participant (one role's rules on one model) runs all of it; the arm without rules runs once per model, first; `score` prints one table, one total, with the strict count, runs caught, false alarms, by role of origin and by step. Nodes: N2 (data, text) then N1 (code, calibration rows). No task or key rewritten; nothing cut; no run started.

## 1. Frame

**variety: none of a new kind** -- one launch road (`seeded.py run`); the differences are data: (a) a set of one folder or several (a `sets` row) -> one resolver, set_folders (item 1); (b) a role from an agent file or a rule file -> the existing `role_from` road, bare under a neutral name (`as_role`, item 3); (c) which arms reuse -> a row key `reuse`, never the arm id (item 4); (d) old folders (no folder in the task id, no `role`, no `key`) -> the folder's set name, `unrecorded` for the key (item 5). No `narrows` line.

**factory/:** not touched (no `factory/` path in any owns), so no line of `factory/RULES.md` is in reach. The 13 axes of the plan's section "What is touched" stay untouched.

**Checks added or altered** (owner served, class; `data` = data, served by code):

| check | owner | class |
|---|---|---|
| a `sets` row: name, folders, steps, estimated (item 1) | data | shape |
| `--set` is a set row or a folder, never both or neither (item 1) | data | xref |
| a step names an item of a key in the set; `estimated` holds step keys (item 1) | data | xref |
| `--role` required for a set of several folders (item 2) | data | presence |
| a result folder is claimed by creating it (item 2) | data | safety (P13) |
| `as_role` names a `role_from` key of its row (item 3) | data | xref |
| reuse: equal key digest; every judge part a run on today's judge model, unfound fails; at most RUNS (item 4) | data | xref |
| the table: solved, not run, unmeasured, runs caught, false alarms; origin, step, estimated (item 5) | intent (W-291, the owner reads it), computed by code | presence |
| the snapshot: trees, harness, judges, differing task bytes or keys (item 5) | data | xref |
| the step of an unnamed plant (N2), marked `estimated` | judgment (N2's builder proposes, the Lead accepts) | judgment (P27) |

**Direction of error.** `score` becomes the table the owner picks models and rules from (plan phase 4: W-295, L-103): advice becomes a gate. The costly error: a participant ranked for a reason that is not its ability. Ways in and guards:
1. Different denominators, or an outage read as a miss. Guard: the total is the union of plants over every participant read; no rows on a plant -> `not run`; an item whose rows are all unmeasured or void -> the `unmeasured` column, never a silent unsolved.
2. Other bytes (a task or key fixed between participants, a re-pinned export, a harness update mid-exam). Guard: every score row carries `key` (key_digest); reuse needs an equal digest; the `snapshot:` line lists trees, harness versions, judge models, tasks with differing `fingerprint.task` and tasks with differing `key`.
3. Bare reused with another judge, more runs, or topped up by one participant's disagreement. Guards: bare first, per model, at 3 runs on every task (N2.2), so order changes nothing; reuse only when every judge part is a run on today's judge model, an unfound part failing closed; at most RUNS (3); folders claimed atomically (claim_dir).
4. A stale participant silently in the table. Guard: the `folder` column; unfinished folders listed, never read.
5. Guessed steps read as measured. Guard: steps are data read at score time; the `estimated` list marks steps with no carrier and each by-step row prints `<e> estimated`; no step row -> `none`, never dropped.
The other direction (a real difference hidden by the strict count): the share of runs caught stands beside it (plan, world practice row 4).

**Adversarial inputs:** a folder twice in a row or with no task; a set name that is also a folder; a step `true`, `0`, `6`, `"2"`, `1.0`; a step key of two parts or naming a passage; an `estimated` entry not a step key; `--role` empty or capitalised; `--table` with `--date`; only unfinished folders; old rows (no `role`, no `key`, unprefixed task); two judge models; a judge part with no run row; a key or harness changed between participants; four bare runs on a task; two runs started together. Each has a row in table A or B.

**Contradictions in the brief (reported):**
- C1. "Without rules the roles do not differ": false in bytes (seeded.py::shape_role keeps the front matter, seeded.py::lead_role writes the role name). F1.
- C2. "Bare once per model" plus "a third run on disagreement" need bare reused; the runner spec (item 2) forbade it (another judge, more runs). Item 4 and the bare-first step meet that reason (F6).
- C3. Edge 3 asks false alarms by step; a step belongs to a plant, a passage is none. F3.
- C4. The runner spec kept test rows byte-identical; the folder in the task id and reuse by data change named rows (N1 DoD).

## 2. The data model (where each thing is stored)

- **Task id.** `<folder>/<task>`, e.g. `scout/T1`, in every key map, run row (`task`), score row and output line: no collision (`T1` is in five folders, the Lead's facts). Item ids as in each key (seeded.py::check_ids: unique per key); (task, item) is unique across the set.
- **Role of origin.** The `<folder>` part of the task id, stored nowhere else. An old row whose task holds no `/` takes its result folder's set name.
- **Step.** `measure/seeded/forge/sets.yaml`, new top-level key `sets`, row `all`, field `steps`: `{"<folder>/<task>/<item id>": 1..5 | null}`; field `estimated`: step keys with no carrier (N2's estimate). Keys untouched (seeded.py::fields refuses an unknown key field). Never in the arm tree: `measure/seeded` is in seeded.py::ALWAYS.
- **The set.** The same row, field `folders` (N2.1). A folder under `measure/seeded/forge/` is itself a set of one folder (the special case, no row).
- **Participant.** (arm id, role as built, `fingerprint.model`); the role as built goes into each score row as `role` (item 5); for bare it is `as_role` (`worker`): bare rows of one model are one participant.
- **Key digest.** Each new score row carries `key`, key_digest of the key judged against (item 5). Runs.jsonl rows unchanged.
- **Results.** `measure/runs/forge-roles/<set>/<yyyymmdd>[-n]/` as today (base `.../all/`), claimed by claim_dir; copies `<copies_root>/forge-roles/<set>/<stamp>`.
- **Exam rows in sets.yaml.** `roles.<role>` rows stay; a one-set exam is recorded by hand under each participant's role with `"set": "all"` (N2.2). `due` reads `exams[-1].sha` only (seeded.py::exam_sha): unchanged; the builder's role (no participant) stays at 02.12.

## 3. Node N2 -- the set row and the text (builder, runs first)

- owns: `measure/seeded/forge/sets.yaml`, `measure/seeded/EXAMS.md`.
- not touched: every key, task.md and input/ file; seeded.py; arms.yaml; forge/calibration.md (N1); every result folder.
- size: about 100 JSON lines, about 14 lines of text.

### Item N2.1 The `sets` row

File `measure/seeded/forge/sets.yaml`: add the top-level key `sets` after `roles` (JSON syntax, two-space indent as the file): `"sets": {"all": {"folders": ["scout", "builder", "critic", "designer", "lead", "architect"], "steps": {...}, "estimated": [...]}}`. seeded.py::load_sets reads only `roles` today: inert until N1.

`steps`: one row per plant (every `items[].id` of every key.yaml under the six folders, never an `intact` id), key `<folder>/<task>/<item id>`, value by this order of carriers:
1. a row of forge/specs/20261201-single-exam-map.md naming the item in its "from" column (a cell naming `T3-2` under role scout -> `scout/T3/T3-2`; the step is the section heading's number);
2. else the step a set spec gives the item's task: forge/specs/20261201-exam-set-designer.md (ladder: T1 2, T2 3, T3 4, T4 3), forge/specs/20261201-exam-set-architect.md (T1 2, T2 3, T3 4, T5 5), forge/specs/20261202-exam-architect-t4-pair.md (T4 5, T10 5);
3. else per fork F2 (a): the builder's proposal from the map row whose type the task matches, and the key goes into `estimated`.

`estimated`: exactly the step keys whose carrier is 3 (sorted).

Test (a scratch script under `scratchpad/t-<task>-1`, json only): the set of `<folder>/<task>/<id>` over every `items` of the six folders' key.yaml files equals the set of `steps` keys, every value is in 1..5, and `estimated` is a subset of the `steps` keys; print both counts, both differences and the estimated count -> `88 88 [] [] <e>` (the tree holds 62 key files, 88 plants, 61 intact passages: verdict t-9200 spot-check).

Hand-back: a list `<key> <step> <carrier>` for every row, carrier `map <section>`, `set spec <file>::<task>` or `estimate: <map row type matched>`.

### Item N2.2 The lines of measure/seeded/EXAMS.md

Section 6, Running:
- the Command bullet's first sentence becomes the `run` usage of N1 item 2, plus: "A set is a `sets` row of sets.yaml (the single exam: `all`, the six folders) or one folder under `measure/seeded/forge/`; tasks: every task of the set; rules: the role's (W-257); `--role` defaults to the folder's name for a one-folder set, else it is required. A task id is `<folder>/<task>`." Its sentence "The single exam: `--arm new --arm bare`, once per model" becomes: "The single exam, for every model alike (one protocol, comparable rows): first `--set all --role <a participant> --model <id> --arm bare --repeat 3` (bare built as `worker`, three runs on every task). Once that folder holds finished.txt, one run per participant, `--set all --role <role> --model <id> --arm new --arm bare`; it reuses the three bare runs and launches no bare. Participants, of one model or several, may then run in parallel. Never `--arm new` alone: without bare in the run, no task gets its third run on disagreement."
- the "Twice at least" bullet's last sentence becomes: "An arm row with `reuse: true` (old and bare) reuses earlier measured runs of the same set whose fingerprint is equal, whose key is unchanged and whose judges ran on today's judge model, at most 3 per task; new is launched at every exam."

Section 7, Judging and scoring, a new bullet after "Report per arm": "**The table (W-291).** `seeded.py score --set all --table [--rule all|majority]` reads the latest finished folder of each participant (arm, role, model): solved of one total (strict under `all`), not run, unmeasured (an outage, never a miss), item runs caught, false alarms, the folder; then by role of origin (the task's folder) and by step (`sets.all.steps`; no step: `none`; passages have none; `<e> estimated`: steps with no carrier). The total is the plants any participant ran: compare it with the set (62 tasks, 88 plants). The `snapshot:` line must name one tree, harness and judge model and no task with differing bytes or keys, or the table compares unlike runs."

Section 7, the "Record the exam row" bullet gains: "A one-set exam is recorded under each participant's role with `\"set\": \"all\"`; `due` then counts that role's edits from it."

Test: none (text); the Lead reads it against N1 at acceptance.

## 4. Node N1 -- the runner (builder, after N2 is merged)

- owns: `measure/tools/seeded.py`, `forge/tests/test_seeded.py`, `measure/seeded/arms.yaml`, `forge/calibration.md` (rows R1 and R2 only, item 6).
- not touched: arm.py, test_score.py, fixtures harness.py and refusing_arm.py, every key, task and result folder.
- size: about 130 code lines; if the table (item 5) passes 50 lines, stop and hand back `decomposable:` (items 1-4 and 6, item 5).

### Item 1. The set and its steps

File `measure/tools/seeded.py`.
- New constants: `STEPS = (1, 2, 3, 4, 5)`; `STEP_KEY = re.compile(r"([a-z0-9_-]+)/([^/\s]+)/([^/\s]+)")`.
- `load_sets(root)` keeps its checks and return value; after the roles loop it calls `check_set_rows(doc.get("sets", {}))`.
- New `check_set_rows(sets)`: refuse (`Refuse("%s: ..." % SETS_FILE)`, naming the set and field) when: `sets` is not a dict; a name fails SET_RE; a row fails `fields(row, ("folders", "steps", "estimated"), ("folders",), where)`; `folders` is not a non-empty list of distinct strings each matching SET_RE; `steps` (default `{}`) is not a dict; a step key fails `STEP_KEY.fullmatch` or its first part is not in `folders`; a value is not None and not (`type(v) is int and v in STEPS`) (so `True`, `1.0`, `"2"`, `0`, `6` refuse); one key carries two different values in two rows; `estimated` (default `[]`) is not a list of distinct strings each a key of the row's `steps`.
- New `set_rows(root)`: `{}` when `os.path.isfile(os.path.join(root, SETS_FILE))` is false; else `load_sets(root)` (its checks), then the file's `sets` mapping (`read_doc` again or a shared reader).
- New `set_folders(root, name)`: `rows = set_rows(root)`; `is_dir = os.path.isdir(os.path.join(root, SETS_REL, name))`; both -> `Refuse("--set %s: a set row in %s and a folder %s/%s; rename one" % ...)`; a row -> `rows[name]["folders"]`; a folder -> `[name]`; neither -> `Refuse("--set %s: no set row in %s and no folder %s/%s")`.
- New `task_ids(root, name)`: `[f + "/" + t for f in set_folders(root, name) for t in tasks_of(root, f)]` (tasks_of refuses a folder with no task, naming it).
- New `task_dir(root, task)`: `os.path.join(root, SETS_REL, *task.split("/"))`.
- New `check_steps(root, name, keys)`: for every step key of `set_rows(root).get(name, {}).get("steps", {})`: `f/t/i` -> refuse `"%s set %s steps %s: no such plant (an item of a key in the set)"` unless `f + "/" + t in keys` and `i` is an `items[].id` of `keys[f/t]` (an intact id refuses too).
- New `all_steps(root)`: `(steps, estimated)`: the union of `steps` and of `estimated` (a set) over every set row (`({}, set())` with no file).

Test (new `test_set_rows`, parametrized, rows (sets.yaml `sets` value, argv tail after `run --root root`, expected exit, fragment)), run through `seeded.main(["run", "--root", root] + tail)` with `run_task` monkeypatched as test_run_model does; the world gains folder `scout/T1` (a copy of critic/T1) via a `lay` keyword: see section 5, table A.

### Item 2. `run --role`, task ids, the Exam, the folder claim

File `measure/tools/seeded.py`.
- `main`: `sub.choices["run"].add_argument("--role")`. Module docstring: the `run` line becomes `seeded.py run --set <set> [--role <role>] [--model <id>] [--arm <id>]... [--repeat N] [--root D]` and gains "a set is a sets.yaml `sets` row or one folder; tasks from the set, rules of --role (default: the one folder's name)".
- `run(a)`, in this order (every refusal still before `Exam`, so no result folder): `name = check_set(a.set)`; `folders = set_folders(a.root, name)`; role: `a.role` given and not `SET_RE.fullmatch(a.role)` -> raise `Refuse("--role %r: a role name ([a-z0-9_-]+)" % a.role)`; given -> `a.role`; absent and `folders == [name]` -> `name`; absent otherwise -> raise `Refuse("--role: set %s holds %d folders; name the rules (--role <role>)" % (name, len(folders)))`; `doc`, `rows`, `model` as today (run_model reads the role's bound); `keys = {t: load_key(a.root, *t.split("/")) for t in task_ids(a.root, name)}`; `check_steps(a.root, name, keys)`; `preflight(doc, rows, role)`; `check_packets(a.root, keys)`; `ex = Exam(a.root, role, doc, keys, name)`; then `ex.out = claim_dir(base, day)` with the same base and day Exam passes to next_dir today.
- New `claim_dir(base, day)`: as next_dir, but it creates the folder (parents with `exist_ok`; `os.mkdir(path)`, `FileExistsError` -> the next `-n`); returns the path. judge() keeps next_dir (no result folder). Two runs started together get `<day>` and `<day>-2`.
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
- No new builder: seeded.py::lead_role writes `LEAD_HEAD % ("worker", ...)` + the row's `body`, ignoring the source bytes.
- `measure/seeded/arms.yaml`, row `bare`: `"as_role": "worker"`, `"role_from": {"worker": "forge/COORDINATOR.md"}` (lead and architect keys go), `"reuse": true`. Row `old`: `"reuse": true`. Row `new`: unchanged. The `note` gains: "bare is built as the role `worker` (as_role), shared by every participant of a model and run first at --repeat 3; reuse marks the arms whose earlier runs are reused."

Test: a TREE-like row: `build` of the bare row with `as_role` for role `critic` and for role `scout` -> `.claude/agents/worker.md` equal to `b"---\nname: worker\ndescription: Rules of the worker role; follow them for the task you are given.\ntools: Read, Glob, Grep\n---\nDo the task.\n"` in both, no `.claude/agents/critic.md`, and equal `rules_bundle`; REFUSALS rows: `as_role` with no `role_from` entry -> `as_role worker needs a role_from row`; `as_role` `"Worker"` -> the same refusal; `reuse` `"yes"` -> `field reuse must be a bool`.

### Item 4. Reuse by data, same key, judged on today's judge (fork F6)

`reusable(ex, task, row, fp)`:
- `if not fp or not row.get("reuse"): return []` in place of the `row["id"] != REFERENCE` test; the docstring names `reuse`, the key and the judge check.
- judge model now: `jm = ex.doc["launch"].get("judge_model") or row["model"]`.
- New `judge_parts(s)`: the comma-split parts of `(s.get("judge") or "")`, stripped, minus empty, `-`, `run`, `unsure-twice` and parts starting `none:`.
- New `judged_now(ex, rid, jm)`: true when, over the score rows of `rid` in `ex.prior[1]`, every judge part is a key of `ex.prior[0]` whose `fingerprint.model == jm`; a part absent from `ex.prior[0]` makes it false (fail closed); rows with no part (all `run`-judged) are true.
- New `keyed(ex, rid, task)`: the score rows of `rid` in `ex.prior[1]` are not empty and every one carries `key == key_digest(ex.keys[task])` (a row with no `key`, written before this change, fails: closed).
- return `sorted((rid for rid, r in ex.prior[0].items() if rid not in failed and matches(r, task, row["id"], fp) and keyed(ex, rid, task) and judged_now(ex, rid, jm)), key=lambda rid: (rid.split("-", 1)[0], int(rid.rsplit("-", 1)[1])))[:RUNS]` (earliest first by (stamp, seq): `-10` after `-9`).
- `REFERENCE` stays the score's reference (seeded.py::reference).

Test (new `test_reuse_by_data`, parametrized; ex type-built as in test_only_the_old_arm_is_reused, with `doc={"launch": {"judge_model": MODEL}}`, `keys={"T1": KEY}`, one judge row `J` and one score row `{"run": "A-1", "judge": "J", "catch": "caught", "key": seeded.key_digest(KEY)}`): (row, judge row model, prior runs, expected): `{"id": "bare"}` -> `[]`; `{"id": "bare", "reuse": True}`, J on MODEL -> `["A-1"]`; the same, J on `other` -> `[]`; score row judge `J9`, no row J9 -> `[]`; score row with `key` `"x"` -> `[]`; score row with no `key` -> `[]`; `{"id": "old"}` (no key `reuse`) -> `[]`; matching runs `A-1`, `A-2`, `A-9`, `A-10` -> `["A-1", "A-2", "A-9"]`.

### Item 5. The participant table

- New `key_digest(key)`: `hashlib.sha256(json.dumps(key, sort_keys=True).encode()).hexdigest()` (import hashlib and json if absent).
- `score_rows(key, task, run_row, verdicts, role=None)`: each row gains `"key": key_digest(key)` (attempt already passes ex.keys[task]; no new Exam field) and `"role": role` when role is not None; `attempt` passes `built_role(row, ex.role)`. Runs.jsonl rows are unchanged.
- New `passage_marks(rows, passages)` -> `(marked, seen)`: seen = rows on a (task, item) in passages with catch `caught` or `missed`; marked = those `caught`. seeded.py::ruler uses it for its `marked`, its false-alarm count and its passage-run count; ruler's line bytes unchanged (DoD old-folder check).
- `main`: `sub.choices["score"].add_argument("--table", action="store_true")`. `score(a)`: when `a.table`: `a.date` given -> `Refuse("--table reads the latest folder of every participant; --date names one folder")`; else `print("\n".join(table(a.root, check_set(a.set), a.rule)))`, return 0. Without `--table`: unchanged.
- New `participant(s, name)`: `(s["arm"], s.get("role") or name, s.get("fingerprint", {}).get("model") or "unmeasured")`.
- New `latest_rows(base, name)`: days under base sorted by day_key; a day without FINISHED goes to `skipped`; each finished day in order groups its score rows by participant, a later day replacing an earlier one's rows of that participant; returns `({who: (day, once(rows))}, skipped)`. No finished day -> `Refuse("%s/%s: no finished result folder (skipped: %s)")`.
- judges: distinct `fingerprint.model` of the runs named by judge_parts of the chosen score rows, looked up in runs.jsonl of every folder under base (seeded.py::reuse copies no judge row); an unfound part prints `unfound <id>`.
- New `origin(task, name)`: `task.split("/")[0] if "/" in task else name`; `step_of(task, item, name, steps)`: `steps.get("%s/%s/%s" % (origin(task, name), task.split("/")[-1], item))`, None -> `"none"`.
- New `tally(rows, keys, rule)`: over the given (task, item) keys: `solved` = item keys whose seeded.py::outcomes value is `caught`; `not_run` = item keys with no row; `um` = item keys with rows whose outcomes value is neither caught nor missed; `rc`, `rr` = item rows with catch `caught`, with `caught` or `missed`; `fa`, `k`, `q` from passage_marks over the intact keys: distinct keys of marked, len(marked), len(seen).
- New `table(root, name, rule)` returns lines, exactly:
  - `table <name> (rule <rule>): <N> items, <M> intact passages, <P> participants; skipped (run did not finish): <days or none>` (N, M from seeded.py::ledgers over all chosen rows by kind);
  - `snapshot: trees <distinct fingerprint.tree, sorted, ", ">; harness <distinct fingerprint.harness of measured arm rows, sorted, or none>; judges <judge models or none>; tasks with differing bytes: <tasks whose measured rows carry more than one fingerprint.task, or none>; tasks with differing keys: <tasks whose rows carry more than one key value, a row without one counting as unrecorded, or none>`;
  - `| participant | solved | not run | unmeasured | item runs caught | false alarms | passage runs marked | folder |`, then one row per participant: `| <arm> <role> <model> | <solved> of <N> | <not_run> | <um> | <rc> of <rr> | <fa> of <M> | <k> of <q> | <day> |`;
  - `by origin`, `| participant | origin | solved | item runs caught | false alarms |`, rows per participant and origin (origins sorted) with totals of that origin's items and passages: `| ... | <o> | <s> of <n_o> | <rc> of <rr> | <fa> of <m_o> |`;
  - `by step`, `| participant | step | solved | item runs caught | estimated |`, rows per participant and step (1..5 then `none`, only steps present among the N items): `| ... | <k> | <s> of <n_k> | <rc> of <rr> | <e> estimated |`, e = the step's items whose step key is in the estimated set. `(steps, estimated) = all_steps(root)`; a Refuse from it replaces the block by one line `by step: not shown (<message>)` (an old exam scores with a broken sets.yaml, as seeded.py::residual_of reasons).
  - participants ordered by (arm in (old, new, bare) first, then id; role; model).

Test: section 7, test_one_set_two_participants and test_table_edges.

### Item 6. forge/calibration.md R1 and R2 (fork F5, moved from N2 by F10)

- R1, its run clause "the sets of the roles it prints as `due:` are run (`seeded.py run --set <role>`)" becomes: "the roles it prints as `due:` are run as participants of set `all`: per model first `seeded.py run --set all --role <a participant> --model <id> --arm bare --repeat 3`, then, once it has finished, `seeded.py run --set all --role <role> --model <id> --arm new --arm bare` (EXAMS.md section 6)".
- R2, "runs the builder and critic sets now (M1) or the designer and Lead sets (M2)" becomes "runs the builder and critic (M1) or the designer and Lead (M2) as participants of set `all`".
- Nothing else changes. Test: none (text); the merge commit carries `axes:` and `tier:` (a rule file).

## 5. Edges, each with its invariant

- One set, all tasks (W-294): `run` loads `task_ids` of the whole set, no task filter. Rules of the role only (W-257): `--role` picks the role files; tasks never change the rules.
- No id collides (edge 2): the task id carries its folder; item ids unique per key (check_ids); a run id has `.` for `/` (new_id); folders claimed atomically (claim_dir).
- No `caught` without a measured outcome (I9): tally counts only seeded.py::outcomes `caught`; a missing plant is `not run` or `unmeasured`, never filled.
- One measured id per participant (I1): run_model, one_model unchanged; reuse needs an equal fingerprint (matches) and key digest.
- Every arm at least twice (W-200): repeated() unchanged; reused runs count; bare runs 3 first.
- Old folders still score (edge 4): `score` without `--table` is today's path byte for byte (ruler through passage_marks); the table reads unprefixed tasks and no `role` as the folder's set name, no `key` as `unrecorded`.
- One road (edge 4): `seeded.py run` stays the one launch; `--set <role>` is a one-folder set, never a second path; `due` unchanged; `roles` rows unchanged, `sets` added; calibration R1, R2 name the one-set road.
- The T4 pair (edge 5): `architect/T4` and `architect/T10` are found by tasks_of; their steps are N2.1 rows (5 each, the pair spec).
- Refusals before the first launch: set, role, steps, estimated and as_role checks sit before `Exam`.

**Table A -- awkward inputs of the new flags and data (expected exit and fragment).**

| input | result |
|---|---|
| `--set critic`, no `--role` | role critic; task ids `critic/T1` |
| `--set duo` (row, 2 folders), no `--role` | 2, `set duo holds 2 folders` |
| `--set duo --role ""` / `--role Scout` | 2, `--role '': a role name` / `--role 'Scout': ...` |
| `--set duo --role builder` | runs (the Lead's choice, not code's) |
| `--set nothing` | 2, `no set row ... and no folder` |
| `--set critic` with a row `critic` too | 2, `a set row ... and a folder` |
| row with `folders: []` / `["critic","critic"]` / `["x/y"]` | 2, names `folders` |
| row folder with no task.md under it | 2, `no task` (tasks_of) |
| step `1`, `5`, `null` | accepted |
| step `0`, `6`, `true`, `1.0`, `"2"` | 2, names the key |
| step key `critic/T1` (two parts) / folder not in the row | 2, names the key |
| same key, two rows, values 2 and 3 / 2 and 2 | 2 / accepted |
| step naming an absent item or an intact id | 2, `no such plant`, no result folder |
| `estimated` naming a key not in `steps` / not a list | 2, names `estimated` |
| unknown field in a set row | 2, `unknown field` |
| sets.yaml absent, `--set critic` | runs as today |
| a folder created between next_dir and the claim | the run writes `<day>-2` |
| `score --table --date 20261202` | 2, `--table reads the latest folder` |
| `score --table`, no folder / only unfinished | 2, `no finished result folder` (skipped listed) |
| one finished, one unfinished folder | table; `skipped (run did not finish): <day>` |
| `--table --rule majority` | solved by majority; the header names it |
| participant with rows on 1 of 2 tasks | `solved s of 2`, `not run 1` |
| participant whose only runs on one task are unmeasured | `unmeasured 1` |
| two judge models in the chosen folders | `judges a, b` |
| differing key / differing harness between participants | listed in `tasks with differing keys` / `harness a, b` |
| sets.yaml broken at score | table; `by step: not shown (...)` |
| 4 matching bare runs on a task | 3 reused |

## 6. Readers of the files the nodes change

The Lead's list (facts: case-insensitive file counts; seeded.py 126, sets.yaml 21, EXAMS.md 46, arms.yaml 44; code and rule carriers named), each answered:
- forge/tools/journal.py: seeded.py::append calls journal.append_bytes; unchanged.
- forge/tests/fixtures/harness.py, refusing_arm.py: launched through arm.py; unchanged (`--agent worker` is an argv value they ignore; the story test confirms).
- forge/tests/test_seeded.py: changes in N1 (new tests; the DoD's named rows).
- forge/mechanisms.json (seeded.py: launches only through arm.py, every arm twice): still true; unchanged.
- forge/refs.json (seeded.py, test_seeded.py: token S11-1): unchanged; the docstring keeps `S11-1`.
- forge/calibration.md R1, R2 (name `--set <role>` and per-role sets): changes in N1 item 6 (F5 (a), moved by F10: `--role` exists only after N1).
- measure/tools/arm.py: reads the spec's `role` for `{role}`; unchanged.
- measure/tools/price.py: reads runs.jsonl, rows unchanged (`role`, `key` go to scores.jsonl only); unchanged.
- arms.yaml readers: seeded.py::load_arms (ROW, ROW_TYPES: N1), forge/tests/test_score.py (`shapes` only; unchanged), test_seeded.py (SHAPE, data test).
- sets.yaml readers: seeded.py::load_sets (due, run_model: N1 adds check_set_rows; a broken `sets` row now refuses `due` too), set_rows/all_steps (N1); test_seeded.py writes its own.
- EXAMS.md readers: workers; named in forge/owner-words.yaml, forge/worklist.yaml, measure/seeded/forge/critic/T14/key.yaml; none parses it; changes in N2.
- measure/runs/forge-roles/*: read only by seeded.py (Grep `scores\.jsonl|forge-roles` over measure/tools: 1 file); unchanged.
- forge/specs/20261201-exam-runner-single.md: its bare-not-reused decision is superseded by N1 item 4; unchanged (history).

Blind spots (`.claude/agents/critic.md`, Review form and plan gate): Grep -i `seeded|arms\.yaml|sets\.yaml|EXAMS\.md` over `forge/tools/**`, `forge/hooks/**`, `factory/**`, `.claude/**`: 3 hits in 1 file (forge/tools/journal.py, answered above); positive control, same tool and globs, `ratchet`: 197 hits in 14 files. No hook, factory file or agent file reads these files.

## 7. Test lines, strongest first (forge/tests/test_seeded.py)

1. `test_one_set_two_participants` (the story): `lay` gains a keyword `folders=("critic",)`, writing the same task and KEY under each folder; root with `folders=("critic", "scout")` and a sets.yaml `{"roles": {"critic": {"units": ["a.md"]}}, "sets": {"duo": {"folders": ["critic", "scout"], "steps": {"critic/T1/T1.D1": 1}}}}`; doc = world doc with new `role_from {"scout": "forge/COORDINATOR.md"}` and bare `as_role "worker"`, `role_from {"worker": "forge/COORDINATOR.md"}`, `reuse True`; `fake_build`, `arm_in_process`, `fake_cmd`. `run --set duo --role critic --arm bare --repeat 3`, then `run --set duo --role critic --arm new --arm bare`, then `--role scout`, all exit 0. Asserts: folders 2 and 3 hold folder 1's bare run ids (3 per task, none launched); new run ids disjoint; `score --set duo --table` prints exactly `table duo (rule all): 2 items, 2 intact passages, 3 participants; skipped (run did not finish): none`, `snapshot: trees <export sha>; harness fixture 1; judges claude-opus-5-5; tasks with differing bytes: none; tasks with differing keys: none`, the header row `| participant | solved | not run | unmeasured | item runs caught | false alarms | passage runs marked | folder |`, `| new critic claude-opus-5-5 | 2 of 2 | 0 | 0 | 6 of 6 | 0 of 2 | 0 of 6 | <day2> |`, the same for `new scout` with `<day3>`, `| bare worker claude-opus-5-5 | 0 of 2 | 0 | 0 | 0 of 6 | 0 of 2 | 0 of 6 | <day3> |`; by origin `| new critic claude-opus-5-5 | scout | 1 of 1 | 3 of 3 | 0 of 1 |`; by step `| new critic claude-opus-5-5 | 1 | 1 of 1 | 3 of 3 | 0 estimated |` and `| ... | none | 1 of 1 | 3 of 3 | 0 estimated |`. `score --set duo --date <day2>` holds `critic/T1 T1.D1 forge-roles.1.md#c8 GAIN | ...`. Expected from: section 4 items 2-5, W-291, the counts derived by hand in verdict t-9200 (spot-checks); a count that differs is a defect reported in the hand-back, never an edited expectation.
2. `test_table_edges`, table B (score rows written straight into result folders): no rows on one task -> `not run 1`; only unmeasured runs on one task -> `unmeasured 1`; a later folder replaces an earlier one; an unfinished folder listed; old rows (task `T1`, no `role`, no `key`) -> participant `<arm> critic <model>`, origin `critic`; two judge models; a judge part with no run row -> `unfound <id>`; differing `fingerprint.task` -> listed; differing `key` -> listed in `tasks with differing keys`; differing `fingerprint.harness` -> both in `harness`; an `estimated` step -> `1 estimated`; `--table --rule majority` -> a 2-of-3 item solved and the header `(rule majority)`; broken sets.yaml -> `by step: not shown`; `--table --date` -> 2; no finished folder -> 2.
3. `test_set_rows`: the data rows of table A (sets.yaml, argv tail, exit, fragment; a refusal leaves no result folder); and claim_dir: with `<day>` already present, `seeded.claim_dir(base, day)` returns and creates `<day>-2`.
4. `test_reuse_by_data` (item 4) and the as_role build row and REFUSALS rows (item 3).
5. `test_data_rows_of_the_new_sets` gains: `seeded.check_steps(ROOT, "all", {t: seeded.load_key(ROOT, *t.split("/")) for t in seeded.task_ids(ROOT, "all")})` passes on the committed files.

## 8. DoD

**N2:** item N2.1 as specified, the test command's output in the hand-back with the step list and carriers; item N2.2's lines; the files stay English, no Cyrillic in sets.yaml (EXAMS.md quotes none); `python -B forge/tools/refs.py check` green.

**N1:**
- Items 1-6 as specified; the module docstring names `--role`, `--table`, `as_role`, `reuse`, the key digest and claim_dir.
- Existing rows changed, and only these: the world fixture's old row gains `"reuse": True`; test_only_the_old_arm_is_reused: its old row becomes `{"id": "old", "reuse": True}`, its ex gains `doc={"launch": {"judge_model": MODEL}}` and `keys={"T1": KEY}` and its prior score rows gain one row `{"run": "A-1", "task": "T1", "item": "T1.D1", "catch": "caught", "key": seeded.key_digest(KEY)}` (keyed fails closed on a run with no score row); test_a_run_with_an_unmeasured_catch_is_not_reused: both old rows `{"id": "old", "reuse": True}`, its ex gains the same `doc` and `keys`, its `mark` rows gain `"key": seeded.key_digest(KEY)`; the item-line strings of test_three_exams_with_reuse and test_two_arms_without_old read `critic/T1 T1.D1 ...`; every other existing row unchanged and green.
- One verification run after the last edit, narrow target: `python -B -m pytest forge/tests/test_seeded.py forge/tests/test_score.py -q`, its tail in the hand-back.
- `python -B measure/tools/seeded.py score --set critic --date 20261201` and `--set architect --date 20261201` run on the committed folders: output equal to before the change (old folders score as before, ruler through passage_marks included), stated in the hand-back.
- The committed data loads: test line 5 green (every key of set `all` and its steps), named in the hand-back.
- forge/calibration.md: only R1 and R2 changed, as item 6; the merge commit carries `axes:` and `tier:`.
- `python -B forge/tools/refs.py check` green; changed files English, no Cyrillic.

## Forks (decided 02.12.2026 by the Lead until the owner's word, W-299; one work-list row)

- F1 (C1) bare's role file: (a) `as_role: worker`, one bare per model, run first at `--repeat 3` for every model.
- F2 step of an unnamed plant: (a) N2's builder proposes, listed in `estimated`; the Lead accepts.
- F3 (C3) false alarms by step: (a) passages carry no step; by origin.
- F4 when steps are read: (a) at score time.
- F5 calibration R1: (a) the one-set command (R2 too, F10), N1 item 6.
- F6 (C2) judge check on reuse: (a) old and bare alike.

## Small choices closed

- The set row lives in sets.yaml (one file, one loader).
- The task id is always `<folder>/<task>`, a one-folder set too; cost: old runs (task `T1`, no `key`) are not reused once.
- `worker` as the neutral name; its dummy `role_from` source (forge/COORDINATOR.md) is ignored by lead_role, as for the Lead's bare arm today.
- The table takes the latest finished folder per participant; the folder column shows which.
- The total is the union of plants run, not the set's count (an old exam scores without today's keys); EXAMS.md says compare.
- At most RUNS (3) reused per task and arm, earliest first by (stamp, int(seq)).
- The key digest is over the parsed key, not the file bytes: a reformatting keeps reuse.
- Data first: N1's data test reads N2's row; arms.yaml goes with N1 (check_row refuses its new fields until N1), calibration.md too (its command needs `--role`).

## Reading trail

- Read whole: the plan; forge/specs/20261201-exam-runner-single.md, 20261202-exam-architect-t4-pair.md, 20261201-single-exam-map.md, recon/20261202-single-exam-world-practice.md; arms.yaml, sets.yaml. In part: seeded.py (constants to run, score to due, main); arm.py (Grep `{role}`, fingerprint); EXAMS.md sections 4-7; test_seeded.py (world, lay, TREE, rows, CLASSES, story tests, RUN_MODEL on); .claude/agents front matter (Grep); exam-set-designer.md, -architect.md (Grep `step`); forge/refs.json (seeded); forge/mechanisms.json, forge/calibration.md (Grep `seeded`).
- r1 (fresh context): verdict t-9200 whole; seeded.py::score_rows, attempt, reusable, reuse, next_dir, ruler; test_seeded.py::test_a_run_with_an_unmeasured_catch_is_not_reused, test_only_the_old_arm_is_reused, test_score_rows_copy_price_fields_and_invent_none; Grep `"harness"|fixture 1` over forge/tests (version_command prints `fixture 1`); calibration.md R1, R2.
- Measured (Grep/Glob, no shell): key.yaml 62 (Glob `measure/seeded/forge/*/*/key.yaml`, = the verdict); `You are the (Lead|Architect)` -i over measure/seeded/forge: 19 task.md; readers blind spots and control (section 6); `scores\.jsonl|forge-roles` over measure/tools: 1 file; W-257, W-291, W-294, W-296, W-297 in forge/owner-words.yaml (5).
- Cited, not re-measured: 88 plants, 61 passages (verdict t-9200, python over the keys); `T1` in five folders, the 02.12 command lines, reader counts (the Lead's facts).

## r1 (fix round by verdict t-9200)

- F1: N2.2; item 2 (claim_dir); guard 3; table A; test lines 1, 3.
- F2: items 4 (keyed), 5 (key_digest, snapshot); guard 2; test line 1; table B.
- F3: item 5 (`um` column); guard 1; test lines 1, 2; table A.
- F4: section 8 DoD; item 4 test.
- F5: item 4 (judge_parts, judged_now); guard 3; item 4 test.
- F6: item 4 sort; Small choices; item 4 test.
- F7: section 2; N2.1; items 1, 5; guard 5; test lines 1, 2.
- F8: item 5 (judges).
- F9: item 1 test; test lines 1, 2.
- F10: N2 and N1 owns; item 6; section 6; DoD.
- F11: item 5 (passage_marks); DoD.
