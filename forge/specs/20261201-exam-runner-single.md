# The exam runner for the single exam: the smallest change to measure/tools/seeded.py (t-9163)

task: t-9163 · role: designer · status: revision r1 by the Lead after the plan review forge/specs/reviews/t-9163-exam-runner-single-plan.md (blocker, 14 findings, all taken) · base: w/t-9163 cut from main d9df7cb
designer: the draft at 5e163be; r1 edits it in place (its reading trail, small choices and the confirmed contradictions were cut for room)
manifest-skip: none

Goal (W-255, W-267, W-268, W-269; W-252: as little code as possible): six roles, each on its own model, in two arms `new` and `bare`, at least two repeats, the judge on claude-opus-5-5. ONE builder node, N1, eight items. No change to the key form or a task; an examinee reads the same files with the committed line endings (item 8, L-84); the old arm stays and a three-arm run scores as today but for an intact passage raised in only some runs (item 2).

## 1. Frame

variety: none of a new kind -- one tool, one harness row; the differences met are data: (a) the arms a run picks (1, 2 or 3 of old/new/bare, or another id) -> one `reference` function for run and score (item 2); (b) roles with an agent file and without (lead) -> the existing `role_from` road (items 4, 5); (c) a model as an exact id or a family name -> data, the launch key `family_names` (items 1, 5); (d) result folders written before (5 three-arm, 2 new-only) -> classes and rank kept (item 2). No `narrows` line.

factory/: not touched (no `factory/` path in the owns), so no line of `factory/RULES.md` is in reach.

Checks this node adds or alters, with the owner each serves and its class:

| check | owner | class |
|---|---|---|
| `run --model ""` / a blank or family-name model refused (item 1) | data (code) | shape |
| sets.yaml `bound` used as the run's model; a non-string or blank bound refused (item 1) | data (code) | shape |
| reference arm chosen from the arms present (item 2) | intent (the owner's question W-268: what our rules add) computed by code | xref |
| fingerprint mismatch checked between the reference and new (item 2, I1) | data (code) | xref |
| ruler: solved, false alarms, net per arm (item 3) | intent (EXAMS.md section 1, Astra's remark 4) computed by code | presence |
| `due` family name matches a bound id of that family (item 4) | data (code) | xref |
| `judge --answer` empty refused (item 6) | data (code) | presence |
| a second `unsure` listed for a hand read (item 6) | judgment (the Lead reads it, L-83) | judgment (P27) |

Direction of error of item 1 (sets.yaml `bound` moves from advice in `due` to the gate of what a run measures): the dangerous error is a run silently measuring a model the Lead did not mean. Guards: `run` prints `model: <id> (<source>)` before the first launch; `runs.jsonl` keeps `fingerprint.model`, the requested id (arm.py::model_status marks a run whose reported id differs `unmeasured: model`); only the frozen old arm is reused, on an equal fingerprint (item 2). Adversarial inputs: `--model ""` / `"  "` (refused); `opus` as `--model` or bound (refused: every run would be `unmeasured: model` after being paid for); a bound that is a number or `""` (refused naming sets.yaml); bound null or absent, role absent, sets.yaml absent (the rows' model, as today); sets.yaml broken (refused by seeded.py::load_sets, never a silent fallback); an id no row or set knows (the run's business).

## 2. Node N1 (one builder)

- owns: `measure/tools/seeded.py`, `forge/tests/test_seeded.py`, `measure/seeded/arms.yaml`, `measure/seeded/forge/sets.yaml`, `measure/seeded/EXAMS.md`
- not owned and not touched: `measure/tools/arm.py`, `forge/tests/test_score.py`, the fixtures, every key and task folder, every result folder under `measure/runs/forge-roles`.
- siblings: t-9159 (Architect set) and t-9160 (designer set) write only their task folders; this node is the one writer of the arms.yaml and sets.yaml rows they need. No shared path. Two differences from t-9159 section 3, decided here: without old both arms are topped up (F2, not skipped), and `role_from` wins over the existing `.claude/agents/architect.md`.
- size: about 90 code lines in seeded.py; if the judge subcommand (item 6) passes 25 lines, stop and hand back with `decomposable:`.

### Item 1. The model of a run

File `measure/tools/seeded.py`.

A family name is data, not an id shape (a harness whose exact ids hold no dash must still run): arms.yaml `launch` gains the optional key `family_names`, a list (item 5; seeded.py LAUNCH and LAUNCH_TYPES accept it). No predicate on the id's form.

New function `run_model(root, role, given, rows, doc)`:
- `given` not None (the `--model` value, NOT stripped): model = given, source `--model`.
- else, when `os.path.isfile(os.path.join(root, SETS_FILE))`: `bound = load_sets(root).get(role, {}).get("bound")`; bound not None -> model = bound, source `sets.yaml bound`. load_sets refuses a broken file as it does for `due`.
- else model = `rows[0]["model"]` (one_model already proved the rows agree), source `arms.yaml rows`.
- refuse when `not isinstance(model, str) or not model.strip() or model in doc["launch"].get("family_names", [])` (no key: no name is refused, arm.py is the backstop): `Refuse("%s %r: not an exact model id (empty, or a family name; arm.py compares the id the harness reports)" % (source, model))`.
- print `model: <id> (<source>)` and return the id.

Change in `run(a)`, right after `rows = pick(...)` and before `keys`/`preflight` (so every refusal still leaves no result folder): `model = run_model(a.root, role, a.model, rows, doc)`, then `rows = [dict(r, model=model) for r in rows]` (one call, one printed line). Every later `row["model"]` (seeded.py::shape_role, seeded.py::attempt, seeded.py::arm_rows, the `fingerprint` default) then reads the run's model. `one_model` stays: the rows must still agree.

`main`: `sub.choices["run"].add_argument("--model")`. Module docstring: the `run` usage line gains `[--model <id>]` and one clause "the model: --model, else sets.yaml roles.<role>.bound, else the arms rows' model".

The judge keeps `launch.judge_model` (seeded.py::ask_judge unchanged); see item 5 for the data row the goal needs.

Test (new `test_run_model`, parametrized; run_task monkeypatched to record its rows; rows (argv tail, sets.yaml or None, expected)): (1) `--model m-x`, critic bound `b-1` -> every row `m-x`, stdout `model: m-x (--model)`; (2) no flag, bound `b-1` -> `b-1 (sets.yaml bound)`; (3) no sets.yaml -> MODEL `(arms.yaml rows)`; (4) sets with only `scout` -> MODEL; (5) `--model ""` -> exit 2, `--model '': not an exact model id`, no `measure/runs/forge-roles`; (6) `--model opus`, the test's doc holding `"family_names": ["opus"]` in `launch` -> exit 2; (6b) the same with no `family_names` key -> every row `opus`, exit 0; (7) bound `""` -> exit 2, `sets.yaml bound '':`; (8) sets bytes `{oops` -> exit 2, `sets.yaml: broken`. One REFUSALS row added: `({"arm_field": {"model": "other"}}, "rows differ in model", "I1: differing rows still refused")` -- no row pins one_model today.

### Item 2. The score without the old arm

File `measure/tools/seeded.py`. Read first: seeded.py::classify is NOT the cause. It returns `unmeasured` because seeded.py::item_line feeds it `old = got(out, REFERENCE, k)`, and an arm with no rows reads `unmeasured` (seeded.py::got). classify's body stays byte-identical; only which arm feeds its `old` slot changes.

New function, the one place that names the reference (used by score and by the adaptive repeat):

```python
def reference(arms):
    """The arm a verdict is read against: old when the run has it; else bare (W-268: a GAIN is what the rules add, a LOSS
    what they cost); a run with neither keeps old, so its items stay unmeasured exactly as before."""
    return CONTROL if REFERENCE not in arms and CONTROL in arms else REFERENCE
```

Score side:
- `report(rows, residual, rule)`: `ref = reference(by_arm)`; pass `ref` to `mismatches`, `item_line` and `rank_line`.
- `item_line(k, info, out, by_arm, bad, ref)`: `old, new, bare = [got(out, who, k) for who in (ref, CANDIDATE, CONTROL)]`; the rest unchanged. With ref = bare, `classify(bare, new, bare, intact)` gives: item (missed, caught) GAIN, (caught, missed) LOSS, both missed NOISE, both caught does-not-rank; intact: new alone raising a blocker LOSS, bare alone GAIN, equal `same`; an unmeasured side `unmeasured` (I9).
- `measured_pair(s, task, ref)`: `s["arm"] in (ref, CANDIDATE)`; `mismatch(rows, task, ref)`, `mismatches(rows, info, ref)` pass it on. Without old, I1 is checked between bare and new (every fingerprint field but rules_bundle).
- `rank_line(items, ref)`: when `ref == CONTROL` return `"rank: none (no old arm, reference bare; LOSS %d, GAIN %d)"`; else today's body unchanged. Reason: F6's rank counts items the OLD arm caught and bare missed; with no old arm the count is always 0 and `does not rank` would be a false word (fork F1).
- classify's docstring gains one sentence: "the reference is old when the run has it, else bare (seeded.py::reference)".
- `shown` unchanged (a two-arm line still prints `old 0/0 caught`).
- seeded.py::outcomes, rule `all`: a key whose score rows are of kind `intact` reads `caught` when ANY repetition holds `caught`, else seeded.py::every as now (about 3 lines; read `s.get("kind")`: test rows may lack the field). A false alarm raised once is a false alarm, so the class column and the ruler give one answer (fork F5); `every`'s reading is the lenient one for a passage and hid new's mark in scout/20261201 (section 3). `majority` unchanged.

Run side (the adaptive repeat):
- `run_task(ex, task, rows)`: `ref = reference(got)`; `if ref not in got or CANDIDATE not in got: return got`; `return adaptive(ex, task, rows, got, ref)`.
- `adaptive(ex, task, rows, got, ref)`: compare `outcomes(got[ref])` with `outcomes(got[CANDIDATE])`; on a difference top up `(ref, CANDIDATE)` to RUNS = 3. Three arms: `ref = old`, today's behaviour; new+bare: both topped up on a disagreement (fork F2); new only: nothing, as today.
- seeded.py::reusable: `row["id"] != REFERENCE` in place of `row["id"] == CANDIDATE`, and its docstring says so: only the frozen old arm reuses earlier runs; bare is launched fresh (an earlier bare run was judged by another model and can hold more repetitions than new, which under `all` makes `missed` likelier: a GAIN by count).

Direction of error, awkward inputs and the data premise: section 3.

Test: new table `TWO_ARM` and `test_classes_without_old` (rows built by the existing helper `rows(...)` with no `old=` argument), the story test of section 7, line 1, and one row beside test_a_run_with_an_unmeasured_catch_is_not_reused: `reusable(ex, "T1", {"id": "bare"}, fp) == []`.

### Item 3. The ruler table

Today `score` prints one line per item and passage, then `rank:` and `residual:` (seeded.py::report). Missing per arm: the totals, the false alarms beside the catches, a net. Nothing else is added.

New function `ruler(by_arm, info, out)` in seeded.py, one line per arm present, order old, new, bare, then any other arm id sorted:

`ruler <arm>: model <ids>; solved <s> of <n> items; false alarms <f> of <p> intact passages (<k> of <r> passage runs marked); net <s - f>`

- `n` = `info` keys of kind `item`; `s` = those with `got(out, arm, k) == "caught"` (by `--rule`; no measured majority is never solved, I9).
- `p` = keys of kind `intact`; `f` = passages with at least one row of this arm whose catch is `caught` (any run, both rules; fork F5); `k`, `r` = this arm's intact rows with catch `caught`, and with `caught` or `missed`.
- `model` = sorted distinct `fingerprint.model` of the arm's rows with catch `caught` or `missed`, joined by `, `; none -> `unmeasured`.
- `report` returns `[i[0] for i in items] + ruler(by_arm, info, out) + [unsure_line(rows), rank_line(items, ref), residual_line(rows, residual)]`: the last two lines stay last (test_three_exams_with_reuse, test_rank_lines), the first stays the first item (test_classes).

Test: the story test (section 7, line 1) asserts both ruler lines exactly; the rows of test_unsure_twice_listed gain an intact row of new marked `caught missed`, and it asserts `false alarms 1 of 1 intact passages (1 of 2 passage runs marked)`.

### Item 4. `due` after W-268

File `measure/tools/seeded.py`, function `due`. New function:

```python
def same_model(model, bound):
    """W-268: the role file's family name matches a bound id of that family (opus ~ claude-opus-5-5)."""
    return model == bound or (isinstance(bound, str) and bound.split("-")[1:2] == [model])
```

The branch `elif model is not None and model != row.get("bound")` becomes `elif model is not None and not same_model(model, row.get("bound"))`. Nothing else in `due` changes.

`due` after the change (plan review on a scratch copy): critic, scout, builder: no `model changed`, then their edit counts; designer (`opus` ~ claude-opus-5-5) and architect (`fable` ~ claude-fable-5-2, its agent file exists) -> `never examined`; lead: no agent file -> seeded.py::role_model gives None -> the model check is skipped as today -> `due: lead never examined`.

Direction of error: a family name hides a version change inside the family (`opus` resolving to a later id is not seen by `due`). Accepted: the run records the measured id (`fingerprint.model`) and item 1 refuses a family name as a run's model, so an exam row always names an exact id.

Test (new `test_due_family_name`, parametrized; the helper `due_run` gains a keyword `bound="opus"` used in its sets dict, every existing DUE row unchanged): (critic role file model, bound, expected critic line):
1. `opus`, `claude-opus-5-5` -> `not due: critic 0`.
2. `sonnet`, `claude-opus-5-5` -> `due: critic model changed`.
3. `claude-opus-5-5`, `claude-opus-5-5` -> `not due: critic 0` (exact ids, as today).
4. `opus-5`, `claude-opus-5-5` -> `due: critic model changed` (not the second part of the id).
5. `op`, `claude-opus-5-5` -> `due: critic model changed` (no prefix match).
6. `""` (a `model:` line with no value), `claude-opus-5-5` -> `due: critic model changed` (as today).

### Item 5. The data rows of the two new sets (this node is the one writer)

`measure/seeded/arms.yaml`:
- row `new`: `role_from` becomes `{"lead": "forge/COORDINATOR.md", "architect": "forge/COORDINATOR.md"}`: the Architect's file is built by seeded.py::lead_role (front matter with no `model:`, then the bytes); `role_from` wins over `.claude/agents/architect.md` (a pointer file; EXAMS.md section 6 states the precedence).
- row `bare`: the same key `"architect": "forge/COORDINATOR.md"`. Needed: without it bare builds from `.claude/agents/architect.md` through seeded.py::shape_role, whose front matter differs from lead_role's head in the new arm, so the arms would differ by more than the rules (EXAMS.md section 5, Identical bytes).
- row `old`: unchanged (fork F4). The old forge has no Architect agent file (plan review: `git ls-tree` of `.claude/agents/` at its sha b01363a lists builder, critic, designer, judge, scout); a three-arm Architect run is refused at preflight by name, never run short of a rule file (I9).
- the designer needs no `role_from` row: it has an agent file (old builds from the old forge's designer.md if present at its sha, else the same preflight refusal).
- `launch` gains `"judge_model": "claude-opus-5-5"`: the goal names the judge on opus, the row has none today (read), so seeded.py::ask_judge falls back to the arm's model (the haiku control run was judged by haiku: scout/20261201-2/result.md); with item 1 each role would be judged on its examinee's model.
- `launch` gains `"family_names": ["opus", "sonnet", "haiku", "fable"]` (item 1).
- every `source.sha` and the arms' `model` stay (the Lead re-pins `new` at each exam).

`measure/seeded/forge/sets.yaml`, `roles` gains:
- `"designer": {"units": [".claude/agents/designer.md", "CLAUDE.md#Worker duties"], "bound": "claude-opus-5-5", "exams": []}`
- `"architect": {"units": ["forge/COORDINATOR.md"], "bound": "claude-fable-5-2", "exams": []}`

Test (new `test_data_rows_of_the_new_sets`, 2 lines): `seeded.load_arms(ROOT)` and `seeded.load_sets(ROOT)` pass on the committed files. No assert on a value: the values are data, and a test that repeats them is a receipt.

### Item 6. The judge's calibration (L-83; Astra's Step 3)

No road today judges a given answer without an arm: seeded.py::ask_judge and judge_critic need an `Exam` and a run row, and an `Exam` writes a result folder whose missing `finished.txt` makes `score` refuse the latest exam; a direct `claude -p` would bypass arm.py and its model check (fork F6).

Smallest form, a subcommand in seeded.py (about 16 lines with the parser):

`seeded.py judge --set <role> --task <T> --answer <file> [--root D]`

```python
def judge(a):
    """L-83: one given answer judged against one task's key by the exam's own judge (judge_prompt, the second look), no arm
    run; its rows go under copies_root (`<copies>/judge`), never into a result folder `score` reads."""
    role, doc = check_set(a.set), load_arms(a.root)
    check_copies(doc)
    key, text = load_key(a.root, role, a.task), text_at(a.answer)
    if not text.strip():
        raise Refuse("--answer %s: absent or empty" % a.answer)
    ex = Exam(a.root, role, doc, {a.task: key})
    ex.out = os.path.join(ex.copies, "judge")
    given = {"task": a.task, "arm": "given", "run": "given", "fingerprint": {"model": doc["arms"][0]["model"]}}
    for item, (catch, by) in sorted(judge_critic(ex, key, given, text).items()):
        print("%s: %s (%s)" % (item, catch, by))
    return 0
```

(`Exam.__init__` only computes its `out` path and reads earlier rows; the override comes before any write.) New helper `check_copies(doc)`: the copies_root check that opens seeded.py::preflight (absolute, outside every repo), moved out unchanged; preflight calls it first and `judge` after load_arms, so a judge row never lands where `score` or git sees it. `main`: add `judge` to the subcommand loop (it takes `--root` and `--set`), `--task` and `--answer` required, and `"judge": judge` in the dispatch. Items judged by `run` are not judged here (judge_critic judges critic items only); the Lead calibrates critic-judged items.

The second `unsure`: seeded.py::second_look appends `,unsure-twice` to the judge field of an item it turns from `unsure` into `missed`: `found[i] = ("missed" if catch == "unsure" else catch, found[i][1] + "," + judge + (",unsure-twice" if catch == "unsure" else ""))`. The catch stays `missed` (I9, F170 unchanged). New function `unsure_line(rows)`: `unsure twice, read by hand (L-83): <task> <item> <arm> <run>; ...` for score rows whose `judge` ends with `,unsure-twice`, or `... (L-83): none`. `report` prints it after the ruler lines; older rows lack the marker (`none`); the `judge` subcommand prints it in its `(by)` field.

Test (new `test_judge_given_answer`): the world doc, its fixture judge mode `judge` (prints `T1.D1: caught` and `I1: unsure`), `lay(...)`, an answer file `blocker: off by one`; `seeded.main(["judge", "--set", "critic", "--task", "T1", "--answer", <file>, "--root", root]) == 0`; stdout holds a line starting `T1.D1: caught (` and a line starting `I1: missed (` ending `,unsure-twice)`; a `task.md` under the world's copies_root holds `blocker: off by one` (the answer reached the judge: the fixture prints fixed marks); no `measure/runs/forge-roles` under root. An empty answer file -> exit 2, `absent or empty`. Plus `test_unsure_twice_listed` (3 lines): `report` on `rows(...)` with one row's `judge` set to `j1,j2,unsure-twice` prints `unsure twice, read by hand (L-83): T1 I1 new new0`; without it, `...: none`.

### Item 7. The lines of measure/seeded/EXAMS.md

Section 6, Running:
- the Command bullet becomes: "Command: `python -B measure/tools/seeded.py run --set <role> [--model <id>] [--arm <id>]...` from a forge 2 tree. The model is `--model`, else the role's `bound` in `measure/seeded/forge/sets.yaml`, else the arms rows' model, printed as `model: <id> (<source>)`; an exact id only (a family name is refused: a differing reported id makes the run `unmeasured: model`). The single exam: `--arm new --arm bare`, once per model; each run is its own result folder."
- the Judge's model bullet gains: "The launch row names `judge_model` claude-opus-5-5: a role run on Haiku or Fable is judged by claude-opus-5-5 all the same."
- a new bullet after it: "**Judge calibration (L-83).** `python -B measure/tools/seeded.py judge --set <role> --task <T> --answer <file>` judges one given answer with the exam's own judge and second look, through arm.py, no arm run; rows stay under copies_root. Three answers per top-of-ruler key (other words, right disposition with a wrong derivation, a valid qualification of the intact passage) before the first run; a key whose judge cannot tell them apart is reworked."
- the Cost bullet gains: "A two-arm run tops both arms up to 3 runs on a task where they disagree."
- the "Twice at least" bullet gains: "Only the old arm reuses earlier runs; new and bare are launched at every exam."
- a new bullet: "**Committed bytes.** The tree is exported with `core.autocrlf=false` and the packet (task.md, input/) is read from `HEAD`: an examinee gets the bytes the keys were measured on, whatever the checkout's line endings. A packet file that differs from its commit refuses the run."

Section 7, Judging and scoring:
- the first bullet gains: "An item still `unsure` after the second judge is listed in `score`'s line `unsure twice, read by hand (L-83)`; on a top-of-ruler item it is read by hand before it counts as a miss."
- the `score` bullet gains: "With no old arm the reference is bare: GAIN = bare missed, new caught (what the rules add); LOSS = bare caught, new missed; the rank line reads `rank: none (no old arm, reference bare; ...)`. Under `all` an intact passage counts as raised when any run raised it."
- the "Report per arm" bullet becomes: "`score` prints a `ruler <arm>:` line per arm: model, solved N of M items (by the rule), false alarms on intact passages (marked in any run), net (solved minus false alarms). The owner reads that line."

Section 1 (the sibling sentence, same file): after "A LOSS (old caught, new missed) means the new wording of that ledger row is wrong." add "Without the old arm a LOSS (bare caught, new missed) means the rules made the examinee worse than none."

### Item 8. The committed bytes (L-84)

Wrong today (plan review; `core.autocrlf` true, no .gitattributes): seeded.py::export's `git archive` gives CLAUDE.md as 8122 bytes against an 8086-byte blob, and seeded.py::copy_task copies working files, of which 43 of 44 task.md are CRLF; the keys of every set were measured on LF bytes (forge/specs/recon/exam-byte-statements-t9166.md in the main checkout).

File `measure/tools/seeded.py`:
- `export`: `git(src["repo"], "-c", "core.autocrlf=false", "archive", "--format=tar", src["sha"])`.
- new helper `packet(task_dir, name)`, the one byte source of a packet file, in this order: `git -C task_dir show HEAD:./<name>` fails (not tracked, or outside a repo: the test worlds) -> the file's own bytes (seeded.py::raw); else `git -C task_dir diff --quiet HEAD -- <name>` exits non-zero -> `Refuse("%s/%s: differs from its commit; commit the task before a run" % (task_dir, name))`; else the stdout of the `show`. (`git diff` alone cannot tell the cases: it exits 0 for an untracked file and 1 outside a repo.)
- `copy_task` writes `packet(task_dir, n)` for each `n` of `task_files(task_dir)` (key.yaml never, I2); seeded.py::build's `task` digest reads the same `packet()`: one byte source for the tree and the fingerprint.
- `run` calls `packet()` once on every file of every task of the set before `Exam` is made, so a differing file refuses before the first launch and leaves no result folder.
- seeded.py::overlay already reads blobs: unchanged.

Consequence: the `task` digest of a task whose working copy was CRLF changes once, so the old arm's earlier runs on it are launched again at the next three-arm exam; `score` of committed folders is untouched.

Test (new `test_examinee_gets_committed_bytes`): a temp repo with `core.autocrlf true`, a committed LF `CLAUDE.md` and a task folder (`task.md`, `input/a.txt`), the three files then rewritten CRLF on disk, plus an untracked CRLF `input/b.txt`; `export` and `copy_task` into a fresh folder: each of the three equals its blob and holds no `\r`, and `input/b.txt` keeps its CRLF bytes. Then a changed word in the working task.md -> Refuse naming `task.md`. Then a task folder outside any repo with a CRLF file -> the same CRLF bytes.

## 3. Item 2: direction of error, awkward inputs, the data premise

Meaning change: in a three-arm run a verdict answers "does the reworded rule keep the old behaviour"; in a new+bare run it answers "do our rules add over none". The reference is chosen per result folder from the arms that have rows in it, never per item.

Direction of error. The costly error is a GAIN the rules did not earn (the owner's question is whether they help). Ways in and guards:
1. A failed bare run read as `missed`. Guard: an unmeasured bare outcome -> classify `unmeasured` (I9); seeded.py::verdicts_for gives a failed run `unmeasured`; the I1 check marks a bare/new pair differing in model, harness, tree or task `unmeasured: <field>`.
2. The strict `all`: bare 1 of 2 or 2 of 3 is `missed`, new 2 of 2 caught -> GAIN, a reliability gain, not capability. Guard: the item line keeps `k/n`; `--rule majority` gives the other reading (2 of 3 caught, 1 of 2 a tie -> unmeasured); the adaptive repeat runs both to 3.
3. A LOSS read with the old meaning. Guard: the rank line names the reference; EXAMS.md sections 1 and 7 state the two-arm meaning.
4. A reused bare run: judged by an earlier judge model, and with more repetitions than new. Guard: only old is reused (seeded.py::reusable, item 2).
5. A judge failing on one item in one bare repetition leaves one measured miss, `missed` under `all`. Guard: the line's `k/n` and the adaptive repeat (bare runs a third time); `--rule majority` reads it `missed` too.
6. A false alarm new raised in one run of two read as not raised. Guard: the any-run reading of a passage (seeded.py::outcomes, item 2).
The other direction (a real gain missed, bare lucky in a small sample) under-claims: the safer side.

Awkward inputs and what each gives:
- An arm with no measured majority (bare all `void`, or a 1-1 tie under `majority`): `unmeasured`, never GAIN or LOSS (TWO_ARM rows 6, 7).
- An intact passage, raised meaning in any run under `all`: bare alone -> GAIN; new alone -> LOSS; both or neither -> `same` (TWO_ARM rows 3, 4, 5, 10). The ruler counts the same marks (item 3).
- All three arms: reference old; CLASSES, test_rank_lines, test_three_exams_with_reuse unchanged and green.
- Old has rows, all unmeasured: old is present, the item stays `unmeasured`, never re-read against bare (CLASSES row `unmeasured void`).
- A new-only folder (scout/20261201-2, builder/20261201-2): reference old -> `unmeasured`, rank `unmeasured (n)`, as today (TWO_ARM row 9).
- An arm id other than old/new/bare: never a reference; a ruler line only.
- bare and new differ in a fingerprint field but rules_bundle: `unmeasured: <field>` (TWO_ARM row 8).
- The adaptive repeat without old: item 2, run side (fork F2). An old result re-scored: below.

An old result scores the same but for two passage lines. Committed folders (Grep counts of `"arm": "old"` over `measure/runs/forge-roles/*/*/scores.jsonl`, confirmed by the plan critic; builder/20261201-2 and scout/20261201-2 hold new rows only). Five hold old -> reference old; two hold neither -> reference old: classes and rank line unchanged in all seven but for the two lines the any-run reading moves (plan review, its trail T5): scout/20261201 T6-I1 `same` -> LOSS (new 1/2, old 0/2) and builder/20261201 T3-I1 `same` -> GAIN, each with its count in the rank line. Both move to the costlier verdict; the committed result.md files stay as written and the Lead tells the owner. The output also gains the `ruler` lines and `unsure twice ... none`. Check (the builder runs it): `python -B measure/tools/seeded.py score --set <role> --date <folder>` for critic 20261201, builder 20261201, scout 20261201, scout 20261201-2, builder 20261201-2: item lines and rank equal to each result.md but for those two lines.

The data premise (plan review on a scratch copy, its trail T2 and T5: `seeded.report` over the rows of a committed scores.jsonl whose arm is not old). Today the same filtered rows give every item `unmeasured` (the brief's facts line). With bare as the reference, by `all`:
- critic/20261201: T8-1 (new 2/2, bare 1/2) GAIN; the other 11 items does-not-rank; 6 passages `same`. LOSS 0, GAIN 1. Ruler: new solved 12 of 12, bare 11 of 12, no false alarm.
- scout/20261201 (plan review): T5-3 (new 3/3, bare 1/2) GAIN; passages T2-I1 GAIN, T6-I1 LOSS, T3-I1 `same` (bare 2/2, new 1/2: both raised it); the other items does-not-rank. LOSS 1, GAIN 2. Ruler: new solved 12, false alarms 2 of 6 (T3-I1, T6-I1), net 10; bare solved 11, false alarms 2 of 6 (T2-I1, T3-I1), net 9. Under seeded.py::every T3-I1 read as a GAIN for new, which had marked it once: the reason for the any-run reading (fork F5).
- builder/20261201: T2-1 and T6-1 (new 0/2, bare 1/2) NOISE by `all`, `unmeasured` by `majority`; nothing GAIN or LOSS.

## 4. Behaviour kept, with the rows that pin it

| behaviour | pinned by (forge/tests/test_seeded.py unless named) |
|---|---|
| three-arm classes, intact LOSS, unmeasured, fingerprint mismatch | test_classes (CLASSES) |
| the rank (3 discriminating; fewer; open candidate) | test_rank_lines |
| Q5 on old/new, old reused, each run once, new always launched | test_three_exams_with_reuse |
| old exam scores with arms.yaml broken; residual not recorded; no finished.txt refused | test_three_exams_with_reuse (last asserts) |
| role file `model:` forced to the run's id; tree per arm | test_tree_per_arm |
| Lead role from `role_from`, no `model:` | test_lead_role_is_built_from_a_rule_file |
| judge on `judge_model`, arm on its own | test_judge_model_is_the_judges_alone |
| launch outcomes through arm.py; unsure twice -> missed | test_launch_through_arm (LAUNCH) |
| a refusal leaves no result folder | test_refusals (REFUSALS, one row added) |
| repetitions, both rules, cleanup | test_repeat_below_two_refused, test_two_repetitions_then_cleanup, test_item_score_by_repetition, test_item_score_over_repetitions_both_ways, test_exception_keeps_the_trees, test_deletion_failure_is_printed |
| unmeasured catch not reused | test_a_run_with_an_unmeasured_catch_is_not_reused |
| `due` counts and lines, bad sets.yaml | test_due (DUE), test_due_unit_not_a_blob, test_due_refuses_sets |
| usage shape from arms.yaml | forge/tests/test_score.py SHAPE (item 5 leaves `shapes` untouched), test_seeded SHAPE |

Every one of these rows stays byte-identical and green.

## 5. Edges, each with the invariant it protects

- No verdict ever reads `caught` for an arm without a measured majority (I9): classify unchanged; `reference` never substitutes bare for an old arm that has rows; ruler `solved` counts only `caught` outcomes.
- One measured id per run (I1): one_model still refuses differing rows; `run_model` applies one id to every picked row; the bare/new fingerprint check in a two-arm run.
- An empty `--model` is refused; a family name too (item 1); an unknown id is the run's business (arm.py marks a mismatch `unmeasured: model`).
- The judge's model stays `launch.judge_model` (ask_judge unchanged; item 5 sets the row).
- A role with no agent file (lead) has no model line: `due` skips the model check and prints `never examined` (item 4).
- Item 6 is no second runner: one subcommand calling ask_judge/judge_critic through arm.py, about 16 lines; rows outside every result folder.
- What an examinee reads changes in line endings only (item 8): the exported tree and the packet are the committed bytes; overlay, shape_role and lead_role are unchanged; the role file's `model:` line carries the run's id. A packet file that differs from its commit refuses the run before a launch; a task folder outside a repo gives its own bytes.
- Refusals before the first launch: `run_model` sits before preflight and before `Exam` (no folder on refusal).
- No existing task, key or result folder is written.

## 6. Readers of the files N1 changes

The Lead's list (case-insensitive search of `seeded` over forge, factory, .claude, .github and measure/tools; specs and logs left out), each answered:

- forge/COORDINATOR.md: its hit is `seeded` in the journal sense (`--seed-from`); unchanged.
- forge/calibration.md: R1 runs `due` and `run --set <role>`, R2 names the designer and Lead sets; text unchanged; `due` stops printing a false `model changed` (item 4) and the designer set exists after item 5.
- forge/owner-words.yaml, forge/refs.json, forge/tests/fixtures/refusing_arm.py, forge/tests/test_dispatch_paths.py and forge/tests/test_token_tools.py (a journal helper of the same name): unchanged.
- forge/tests/fixtures/harness.py: its `judge` mode is reused by the new judge test; unchanged.
- forge/tests/test_score.py: reads arms.yaml `shapes` only; item 5 adds keys to `role_from` and `launch.judge_model`, not to `shapes`; unchanged, stays green.
- forge/tests/test_seeded.py: changes in N1 (new rows, one REFUSALS row, a keyword on `due_run`); existing rows unchanged.
- forge/tools/journal.py: seeded.py::append calls `journal.append_bytes`; unchanged.
- forge/worklist.yaml: holds L-83 in the main checkout (not yet in this worktree); unchanged by N1; the Lead closes the row.
- measure/tools/arm.py: receives the spec with the run's model; unchanged; its model_status is the backstop of item 1.
- measure/tools/price.py: reads `runs.jsonl`; the row form is unchanged and the judge subcommand writes under copies_root, not into a result folder; unchanged.
- measure/tools/seeded.py: changes in N1.
- arms.yaml readers: seeded.py::load_arms (`role_from` keys and `judge_model` pass as they are; `family_names` joins LAUNCH and LAUNCH_TYPES, item 1), arm.py (only through the spec seeded.py writes), test_seeded.py and test_score.py (SHAPE): unchanged.
- sets.yaml readers: seeded.py::load_sets for `due`, and now for `run` (changes in N1, item 1); test_seeded.py writes its own sets files: unchanged.
- measure/seeded/EXAMS.md (changed by item 7): read by workers building or running exams; also named in forge/owner-words.yaml (2 hits), forge/worklist.yaml (6) and measure/seeded/forge/critic/T14/key.yaml (1) (Grep `EXAMS\.md`, count, specs, runs and logs left out); none parses it; unchanged.

Blind spots of the readers search (`.claude/agents/critic.md`, Review form and plan gate): Grep, case-insensitive, pattern `seeded|arms\.yaml|sets\.yaml` over `forge/tools/**`, `forge/hooks/**`, `factory/**`, `.claude/**`: 3 hits, all in forge/tools/journal.py; positive control, same tool and globs, pattern `ratchet`: 194 hits in 14 files. No hook, factory file or agent file reads these files.

## 7. Test lines, strongest first (forge/tests/test_seeded.py)

1. `test_two_arms_without_old` (the story): a fresh root (`lay(tmp, doc, name="two")`, no sets.yaml), `fake_build`, `arm_in_process`, `fake_cmd` as test_three_exams_with_reuse uses them; `seeded.main(["run", "--set", "critic", "--arm", "new", "--arm", "bare", "--root", root]) == 0`; runs.jsonl holds 3 measured `new` and 3 measured `bare` arm runs (new caught, bare missed: Q5 with bare as reference); `score` prints `T1 T1.D1 forge-roles.1.md#c8 GAIN | old 0/0 caught; new 3/3 caught; bare 0/3 caught`, `ruler new: model claude-opus-5-5; solved 1 of 1 items; false alarms 0 of 1 intact passages (0 of 3 passage runs marked); net 1`, the same for bare with `solved 0` and `net 0`, `unsure twice, read by hand (L-83): none`, then `rank: none (no old arm, reference bare; LOSS 0, GAIN 1)` and the residual line. Expected from: items 2 and 3, W-268 (if a count differs, the builder derives it from runs.jsonl and says so).
2. `test_classes_without_old`, table TWO_ARM (new, bare, kind, new fingerprint change, rule, expected class): (1) caught / missed / item -> GAIN; (2) missed / caught / item -> LOSS; (3) missed / caught / intact -> GAIN; (4) caught / missed / intact -> LOSS; (5) missed / missed / intact -> same; (6) caught / `unmeasured void` / item -> unmeasured; (7) `caught caught` / `caught missed` / item / majority -> unmeasured; (8) caught / missed / item / `{"harness": "h 2"}` -> `unmeasured: harness`; (9) new only, caught -> unmeasured and the rank line `rank: unmeasured (1)` as today; (10) `caught missed` / `missed missed` / intact -> LOSS (raised in one run of two). Also both missed -> NOISE and both caught -> does-not-rank, if the code lines allow.
3. `test_examinee_gets_committed_bytes` (item 8) and the `reusable` row for bare (item 2).
3b. `test_run_model` (item 1, 9 rows) and the REFUSALS row for one_model.
4. `test_judge_given_answer` and `test_unsure_twice_listed` (item 6).
5. `test_due_family_name` (item 4, 6 rows).
6. `test_data_rows_of_the_new_sets` (item 5).

## 8. DoD of N1

- The items 1 to 8 as specified; `measure/tools/seeded.py` docstring names `--model` and `judge`.
- One verification run after the last edit, the narrow target only: `python -B -m pytest forge/tests/test_seeded.py forge/tests/test_score.py -q`, its tail in the hand-back; every existing row green and unchanged.
- The re-score check of section 3 run on the five scorable committed folders, its output compared with each result.md and stated in the hand-back: the two passage lines of section 3 differ, nothing else.
- `python -B measure/tools/seeded.py due` run once, its output in the hand-back.
- `python -B forge/tools/refs.py check` green.
- The changed files stay English with no Cyrillic, as they are.

## Forks

Decided by the Lead, until the owner's word: option (a) of each of F1 to F6, as specified above. The node runs on them.

- F1 (item 2) the rank line without the old arm. (a) `rank: none (no old arm, reference bare; LOSS n, GAIN n)` -- recommended, specified: F6's rank counts items the old arm caught; (b) a two-arm rank rule: a new rule, the owner's or the Lead's to write; (c) today's computation: a false `does not rank` for every two-arm run.
- F2 (item 2) the adaptive repeat without the old arm. (a) Q5 with bare as the reference: a disagreeing task runs both arms to 3 -- recommended, specified; cost about 2 arm sessions and their judges per disagreeing task (critic/20261201 would have had 1 such task of 6, scout/20261201 2: plan review); (b) skip as today: a GAIN rests on 2 runs per arm.
- F3 (item 1) a family name as the run's model. (a) refused when the data row `launch.family_names` lists it -- recommended, specified: arm.py::model_status would mark every run `unmeasured: model` after paying for the sessions; (b) passed through, as the brief's edge reads literally ("an id no row or set knows is the run's own business").
- F4 (item 5) the old row for the Architect. (a) unchanged; a three-arm Architect run is refused at preflight by name -- recommended; (b) `"architect": "COORDINATOR.md"` in the old row: a guess at the old forge's Architect rules.
- F5 (item 3) what counts as a false alarm in the ruler. (a) a passage marked in any run -- recommended, specified: never under-counted (scout/20261201 T3-I1 shows the class alone hiding a mark); (b) by the chosen rule, consistent with the class column but under `all` a passage marked once in two runs is no false alarm. Since r1 the class column reads a passage the same way under `all` (item 2), so the two never disagree.
- F6 (item 6) the calibration road. (a) the `judge` subcommand through arm.py, about 16 lines -- recommended, specified; (b) by hand, `claude -p` on `judge_prompt`'s text: no code, but no model check and no row.
