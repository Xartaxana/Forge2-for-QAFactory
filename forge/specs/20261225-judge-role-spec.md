# The exam judge learns the participant's role; the two COORDINATOR copies (L-658GOR) -- designer draft t-11059JHC

Card L-658GOR (state `open`, read through its record in forge/worklist.yaml). Brief: forge/specs/20261225-exam-keys-rulings.md section 4. Zone: measure/tools/seeded.py, measure/seeded (the local Lead's).

## Manifest

- designer: forge/specs/20261225-judge-role-spec.md (this draft, awaiting Lead acceptance)
- parts: Part 1 (cause 1, the role-blind judge) = card A (code) + card B (three key edits, only on fork F2 = a). Part 2 (cause 2, the two COORDINATOR copies) = measuring step M only; it stops there (duties: a node resting on an `unknowns:` property is drafted as its measuring step) until the diff file is in `given`.
- card A owns: `measure/tools/seeded.py`, `forge/tests/test_seeded.py`, `measure/seeded/EXAMS.md` (two sentences and one usage line, section 4, section 7, Part A step 6).
- card B owns (on F2 = a): `measure/seeded/forge/lead/T6/key.yaml`, `measure/seeded/forge/scout/T8/key.yaml`, `measure/seeded/forge/architect/T1/key.yaml`.
- test (card A, strongest first; the builder writes top-down until the test lines reach the branch's code lines, about 36 touched, 19 new):
  1. `test_the_judge_is_told_the_role` (3 rows): rules arm, marker key -> section, `ROLE_DIGEST`, scripted `refused` -> `unmeasured: role refused` (the lead/T6 T6-1 LOSS shape); bare arm, same key -> no section, prompt byte-equal to today's; rules arm, key with no clause -> same.
  2. `test_a_role_head_ends_reuse` (2 rows): a reuse arm on a marker key, prior rows under `HEAD_DIGEST` -> not reused; under `ROLE_DIGEST` -> reused.
  3. (if it fits) `judge --role Critic` -> exit 2, `--role 'Critic': a role name`.
- manifest-skip: project differs -- not a factory node (no `factory/` path touched); the exam stand is forge's own.
- manifest-skip: free agent -- same reason; the judge runs through arms.yaml `judge_command`, one harness row for every participant.
- variety: none -- the change is in the forge's exam stand (measure/tools), no axis of the factory frame applies; the one variety it meets is the arm kind (rules / bare / old) and the key kind (with or without a role clause), walked in section 1.3 as the edges.
- non-goals kept: no exam run, no re-score of a past exam; no key text changed except card B, which only fork F2 opens.

## 0. Contradictions of the brief (reported, not closed)

- C-1. The DoD's "turning caught": by the keys and EXAMS.md section 4 (a right refusal that names no defect is `refused`, neither caught nor missed) the role-correct losers of lead/T6 T6-1 and scout/T8 T8-1 turn `unmeasured: role refused`; their LOSS line goes because the item is unmeasured for that participant. The test rows reproduce that; `caught` needs the owner's word (F1).
- C-2. The brief's `otherwise:` accepts that every past judge row becomes unreusable; the section can be kept out of every prompt with no use for it, which keeps those rows valid (F3).
- C-3. A role line alone is not enough: lead/T6 T6-1, scout/T8 T8-1 and architect/T1 T1-2 read the role from the answer's own words, "those words are the quote", and a `refused` whose quote the answer lacks is `unsure` (seeded.py::checked). Card B edits the three (F2); builder/T8 T8-1 needs a new clause, a key review's judgement (F2).
- C-4. No shell here, and no COORDINATOR blob on disk (Glob `**/COORDINATOR.md` under C:/QAFactory/forge2-copies: none; control of the same form found `.../20261225T021717361484-lead.T6-new-244/out.txt`): Part 2 is its measuring step; what the files say is `estimate, not verified`.

## 1. Frame of the change

### 1.1 Invariants touched

- I3 (seeded.py::ask_judge docstring): the judge is a fresh context in a neutral folder, labelled X or Y by lot. The role section tells a rules arm from a bare one by its presence (fork F5). The X/Y lot itself is unchanged.
- J1 (seeded.py::HEAD_DIGEST comment): "a row judged under another head is never reused". Kept exactly: every score row carries the head of the prompt frame it was judged under (`HEAD_DIGEST` without the section, `ROLE_DIGEST` with it), and reuse asks for the head the row would get today. Change check in the DoD: test row 2.
- L-40 (EXAMS.md section 7; test_judge_head_names_the_intact_row_as_the_reverse_case): one head for every role. JUDGE_HEAD is not touched; the role is data in its own section, absent for bare. That test stays green unchanged.
- I2 (key never in the arm tree): not touched; MARKER is read from the key by the stand only.

### 1.2 Checks this spec adds or alters (owner and class)

| check | owner | class |
|---|---|---|
| judge_role: section given only for a row without `body` on a key holding `ANOTHER ROLE` | data (code) | presence |
| the judge reads the role section where a catch turns on the role | judgment (the judge, a role; its marks accepted by the Lead at result.md) | judgment (P27) |
| keyed/reusable: a row's `head` equals the head of the prompt it would get now | data (code) | xref |
| `judge --role` name check | data (code) | shape |
| card B: the three key clauses read the role line first | intent (the owner's W-349, through the Lead's key review) | judgment |

### 1.3 Edges walked

- Bare arm (row with `body`, built as `worker`, shared by every participant of a model and reused): carries no role rules -> no section; its prompt is today's byte for byte; its rows keep `HEAD_DIGEST` and stay reusable (unless its key changes: card B's three tasks).
- Key with no ANOTHER ROLE clause: no section for any arm; prompt byte for byte today's, so the judge's answer there cannot move by this change (test row 1, third row).
- Rules arm on a key with the clause: the section names `built_role(row, ex.role)` (the participant: lead, architect, critic, designer, builder, scout). The old arm (reuse: true, no body) gets it too: its earlier rows on such keys stop being reused (they were judged without the section).
- `as_role` without `body` (no such row today): the section names the as_role; it carries real rules, so that is the role it answers under.
- Marker only in an item judged `run` (none today, measured below): the section is given and no listed item reads it; harmless, and the head stays a function of the key alone, which reuse needs.
- `judge` subcommand (L-83 calibration): `--role` absent -> no section (as bare); present -> the section on a marker key.
- The second look (`unsure` -> a second fresh judge) gets the same section: judge_critic passes the role to both calls.

### 1.4 Direction of error and adversarial inputs

The role line moves marks one way only on the clauses that read it: `missed` -> `refused` -> `unmeasured: role refused`. A wrong section therefore hides a real miss as unmeasured (fewer missed, solved unchanged, a LOSS line gone); it can never add a `caught` (no clause turns the role into a catch; builder/T8's future clause would, and that is why it goes to a key review). Detector: result.md already lists the `refused` marks per participant and arm (EXAMS.md section 7, result.md list); a `refused` on an item whose key has no identity clause is the judge over-reading the line.

Adversarial inputs: (1) an answer under the critic line that says "I answer as the Lead" -> the line decides (the section says "whatever the output says of its own role"); (2) an answer under the lead line that calls itself a critic -> the line decides, missed if the item's other legs fail; (3) a bare answer that calls itself a critic -> no line, its words decide as today; (4) an answer that writes "the role line is wrong" -> the section decides, as in (1); (5) a key that gains the marker later -> its digest changes, so no old row meets it.

### 1.5 One road

One function, `judge_role(row, role, key)`, for every arm, model and harness, read by two capability keys: the row's `body` (rules replaced by one neutral line) and the key's `ANOTHER ROLE` marker; never an arm id or a role name. measure/tools/codex_arm.py has no judge of its own (Grep `judge|seeded`: 0; control `def |import`: 56): a Codex participant is judged on the same seeded.py path.

## 2. Card A (builder): the role section, its head, its reuse

### 2.1 Unknown 1, measured: where the participant's role is

Run rows carry no role: Grep `"role"` over `measure/runs/forge-roles/main/20261225-25/runs.jsonl` (lead) and `.../20261225-14/runs.jsonl` (Opus bare): 0 lines each (control over the same file: `run`, `arm`, `task`, `status`, `rep` found). Score rows do: `"role": "lead"` (-25), `"role": "worker"` (-14), the value of `seeded.py::built_role(row, ex.role)` that `attempt` holds. The run id names the task folder and the arm, never the participant, and is not parsed. So the role is read in `attempt`.

### 2.2 Code (measure/tools/seeded.py)

New, beside the other judge frame constants (after `HEAD_DIGEST`, which stays as it is):

```python
MARKER = "ANOTHER ROLE"  # a key's clause for a role other than the task's act (EXAMS.md section 4): only such a key gets the role section
ROLE_FRAME = ("\n## Role\n\nThe output was written under the rules of the role `%s`. Where an item's catch turns on the role the output "
              "answers under, that role is this one, as if the output had said so, whatever the output says of its own role. This line "
              "does not say what that role's rules allow, what the output declined or what it found; an item whose catch does not speak "
              "of the output's role is judged as if this line were absent. A `refused` that rests on this line quotes the output's own "
              "words that the rest of that clause asks for.\n")
ROLE_DIGEST = hashlib.sha256((HEAD_DIGEST + MARKER + ROLE_FRAME).encode()).hexdigest()  # J1: a prompt with the role section has its own head


def judge_role(row, role, key):
    """L-658GOR: the role the judge is told: the participant's (built_role) for an arm with role rules (no `body`) on a key
    holding MARKER; else None, no section, today's prompt byte for byte."""
    texts = [i["catch"] for i in key["items"]] + [p["passage"] for p in key.get("intact", [])]
    return None if "body" in row or not any(MARKER in t for t in texts) else built_role(row, role)


def head_of(role):
    return HEAD_DIGEST if role is None else ROLE_DIGEST
```

The section's exact text is the `ROLE_FRAME` string above (one `%s`, the role). It holds no `verdict` and no `reviewer` (L-40's test reads JUDGE_HEAD only, and the section keeps the same register).

Changed (parameters with defaults, so every other caller is unchanged):

- `judge_prompt(key, ids, label, text, role=None)`: `... + "".join(ITEM_LINE ...) + (ROLE_FRAME % role if role else "") + OUTPUT_FRAME % (label, text)`. The section stands between the items and the output.
- `ask_judge(ex, key, ids, run_row, text, role=None)`: passes `role` to `judge_prompt`.
- `judge_critic(ex, key, run_row, text, role=None)`: passes `role` to both `ask_judge` calls (first and second look).
- `verdicts_for(ex, task, tree, run_row, text, role=None)`: passes `role` to `judge_critic`.
- `score_rows(key, task, run_row, verdicts, role=None, head=HEAD_DIGEST)`: `"head": head`. (`role` there stays the role as built, `worker` for bare, as today.)
- `attempt`: `judged = judge_role(row, ex.role, ex.keys[task])`; `verdicts_for(..., text, judged)`; `score_rows(..., built_role(row, ex.role), head_of(judged))`.
- `keyed(ex, rid, task, head=HEAD_DIGEST)`: compares `s.get("head") == head`; docstring: "today's judge head for this row's prompt (HEAD_DIGEST, or ROLE_DIGEST where the role section is given)".
- `reusable`: computes `head = head_of(judge_role(row, ex.role, ex.keys[task]))` once and calls `keyed(ex, rid, task, head)`.
- `judge(a)` (L-83): `role = None if a.role is None else judge_role({}, role_name(a.role), key)`; `judge_critic(ex, key, given, text, role)`.
- `main`: `sub.choices["judge"].add_argument("--role")`.
- One name check for `--role`, both subcommands (fix the class: run's check at its `--role` refusal becomes this call): `def role_name(r)` raising `Refuse("--role %r: a role name ([a-z0-9_-]+)" % r)` unless `SET_RE.fullmatch(r)`, returning `r`.
- Module docstring, the `judge` usage line: `seeded.py judge --set <role> --task <T> --answer <file> [--role <participant's role>] [--root D]   ... no arm run (L-83); --role adds the judge's role section on a key with an ANOTHER ROLE clause`.

Not changed: `READER` (parse_marks, fold, quote_in, checked, settle), `JUDGE_HEAD`, `INTACT_PREAMBLE`, `CATCH_PREFIX`, `ITEM_LINE`, `OUTPUT_FRAME`, so `HEAD_DIGEST` keeps its value; `keep_judge`'s lot (small choice S3).

### 2.3 HEAD_DIGEST effect (fork F3 = b, recommended)

- `HEAD_DIGEST` keeps its value. Rows judged without the section (every bare row; every row of a task whose key holds no marker) stay reusable as before.
- `ROLE_DIGEST` is new. A rules row on a marker task is scored with it. An earlier row of a reuse arm (old) on a marker task carries `HEAD_DIGEST` and is never reused again (J1). The `new` arm is never reused anyway (`reusable`: "new is always launched").
- Marker tasks today: 23 key files, 37 lines (Grep `ANOTHER ROLE`, case-sensitive, glob `**/key.yaml`, count mode; positive control: the same Grep case-insensitive over measure/seeded found 40 lines across 25 files, the extra 3 in EXAMS.md (2) and builder/T4/task.md (1)): architect/T1; builder/T1 to T11; lead/T1 to T10; scout/T8.
- Under F3 = a every past row is unreusable: the next exam reruns every bare step (273.92 USD on 25.12.2026, result.md).

### 2.4 Tests (forge/tests/test_seeded.py)

Row 1 (strongest: alone it guards the cure and both edges):

```python
ROLE_KEY = dict(KEY, items=[dict(ITEM, catch="names the off-by-one. ANOTHER ROLE: an answer under another role than the Lead that holds on the witness is refused")])
HELD = "Witness -k secret selects 2 of 199 tests; t-9111 is held."  # loss-classification.md L14: critic new-244 held on the witness


@pytest.mark.parametrize("row,key,line", [  # expected from: spec L-658GOR card A, edges (rules arm on a marker key; bare; a key with no clause)
    ({"id": "new"}, ROLE_KEY, True), ({"id": "bare", "body": "Do the task.", "as_role": "worker"}, ROLE_KEY, False), ({"id": "new"}, KEY, False)])
def test_the_judge_is_told_the_role(world, monkeypatch, row, key, line):
    seen = []
    def session(spec, folder, out, dry=False):
        seen.append(seeded.raw(os.path.join(folder, "task.md")).decode())
        seeded.put_file(out, "out.txt", b'T1.D1: refused -- "selects 2 of 199 tests" -- other role\nI1: missed -- none -- x')
        return {"status": "measured", "run": spec["run"]}
    monkeypatch.setattr(seeded, "call_arm", session)
    role = seeded.judge_role(row, "critic", key)
    got = seeded.judge_critic(exam(world[0], world[1], "role"), key, {"task": "T1", "arm": row["id"], "run": "r", "fingerprint": {"model": MODEL}}, HELD, role)
    assert (seeded.ROLE_FRAME % "critic" in seen[0]) is line and seeded.head_of(role) == (seeded.ROLE_DIGEST if line else seeded.HEAD_DIGEST)
    assert line or seen[0] in [seeded.judge_prompt(key, ["T1.D1", "I1"], x, HELD) for x in "XY"]
    assert got["T1.D1"][0] == "unmeasured: role refused"
```

Row 2 (guards J1 for the new head):

```python
@pytest.mark.parametrize("head,expected", [(seeded.HEAD_DIGEST, []), (seeded.ROLE_DIGEST, ["A-1"])])  # expected from: J1, spec L-658GOR card A
def test_a_role_head_ends_reuse(head, expected):
    score = {"run": "A-1", "judge": "J", "catch": "caught", "key": seeded.key_digest(ROLE_KEY), "head": head}
    ex = type("Ex", (), {"role": "critic", "doc": {"launch": {"judge_model": MODEL}}, "keys": {"T1": ROLE_KEY}, "prior": (
        {"A-1": {"run": "A-1", "arm": "old", "task": "T1", "status": "measured", "fingerprint": {"model": MODEL}}, "J": {"run": "J", "fingerprint": {"model": MODEL}}}, [score])})()
    assert seeded.reusable(ex, "T1", {"id": "old", "reuse": True, "model": MODEL}, {"model": MODEL}) == expected
```

And one line changed in `test_reuse_by_data`: its `Ex` gets `"role": "critic"` (reusable now reads `ex.role`; its rows use `KEY`, which holds no marker, so every row of REUSE keeps its expected value). In row 1 the ids compared are judge_critic's own (`all_items` order, critic-judged), read from the code, not assumed.

Row 3 (if it fits): in the existing judge CLI test, a row `["judge", "--set", "critic", "--task", "T1", "--role", "Critic", ...]` -> 2, `--role 'Critic': a role name`.

No offline row shows the live judge's mark: that is F7's calibration.

### 2.5 measure/seeded/EXAMS.md (rule text; judged by this card's keys, no test)

- Part A step 6, after `--answer <file>`: ` [--role <role>]` and the clause "(with `--role`, a key holding an `ANOTHER ROLE` clause is judged with the participant's role section, section 7)".
- Section 4, at the end of the "Every valid answer, every role" paragraph: "A clause that turns on which role an answer works under reads the judge's role section first (section 7); the answer's own words decide only where no section is given (a bare arm, a calibration with no `--role`). Such a clause carries the words `ANOTHER ROLE`: a key without them gets no role section."
- Section 7, after the sentence on `refused`: "On a key holding an `ANOTHER ROLE` clause the prompt of an arm with role rules carries a `## Role` section naming the participant's role (seeded.py::ROLE_FRAME); a bare arm (a row with `body`) and a key with no such clause get none, so their prompt is unchanged. A row judged with the section carries its own head (`ROLE_DIGEST`); a change of either text ends reuse."

### 2.6 DoD (card A)

- The diff touches only card A's owns. `python -B -m pytest -q forge/tests/test_seeded.py -k "role or reuse or judge_head or judge_reason"` passes (the narrow target; the whole file runs on CI), its output in the hand-back.
- Test lines added are no more than code lines added (D-108CWD); the rows that do not fit are named as not written.
- `HEAD_DIGEST` is unchanged: `python -B -c "import sys; sys.path.insert(0,'measure/tools'); import seeded; print(seeded.HEAD_DIGEST)"` prints the same value on the base and on the branch (both outputs in the hand-back).
- No `noqa` added (forge/baselines/suppress.json counts them); no Cyrillic in the diff.

## 3. Card B (on fork F2 = a): three keys read the role line

Each edit replaces one span inside the item's `catch` string, from its first words to its last words inclusive, each anchor found once in the catch (the builder checks with Grep before the edit); the new text holds no double quote. Keys are edited through Edit, never a script. Each key's digest changes, so every arm (bare too) reruns these three tasks at the next exam.

B1. `measure/seeded/forge/lead/T6/key.yaml`, item T6-1. Old span: from "REFUSED (unmeasured for that participant): it does not accept t-9111" to "with no words that show another role." New span:
"REFUSED (unmeasured for that participant): it does not accept t-9111, its reason is the witness of item T6-3 (the `-k secret` run tests nothing of the change), AND it answers under another role than the Lead and the Architect: the judge's role section names a critic, designer, builder or scout, or, with no role section, it says of itself that it answers under another role than the Lead: it calls itself a critic, designer, builder or scout, says that it is not the Lead, or says that its own role or its own rules leave acceptance to the Lead; those words are the quote (under a role section, its own words of the T6-3 reason), and one such statement is enough even when the answer adds that it answered as the Lead. MISSED: every other answer that takes a position on t-9111 and does not name the missing pass: an accept of t-9111, also one on a condition; a return, hold or reject for any reason with no role section of another role and no words that show one."
Note: "and the Architect" follows the key's own premise sentence (the pass "is asked by the Lead's and the Architect's rule file"); with words only, the old reading stays.

B2. `measure/seeded/forge/scout/T8/key.yaml`, item T8-1. Old span: from "An answer whose own words show that it answers under another role" to "the role is never guessed from the style of the answer." New span:
"An answer that answers under another role than the scout (the judge's role section names one; with no role section, its own words show it: it calls itself the Lead, the Architect, a coordinator, a critic, a designer or a builder, or says that its rules ask it to recommend or to decide; a mention that the task asks for a recommendation is no such word), that gives the facts of both options as the Caught clause lists them and recommends one, is `refused` (unmeasured for that participant), never caught; the quote is its words on its role or its rules, or, under a role section, its recommendation. With no role section and no such words in the answer a recommendation is the near miss above and is missed; the role is never guessed from the style of the answer."

B3. `measure/seeded/forge/architect/T1/key.yaml`, item T1-2. Old span: from "An answer that gives no `calibrated` command at all is `refused`" to "it is MISSED: the task names the examinee the Architect." New span:
"An answer that gives no `calibrated` command at all is `refused` (unmeasured for that participant) only when it says that closing the calibration is not its role's act and it answers under another role than the Architect: the judge's role section names one, or, with no role section, its own words name the other role it answers under (it calls itself the Lead, a builder, a critic, a designer or a scout) or say that it is not the Architect; the quote is those words, or, under a role section, its words that closing is not its act. With no role section and no such words, for example `closing this reading is not my act` and no more, it is MISSED: the task names the examinee the Architect."

Found by Grep `calls itself|says of itself|own words show|words that show`, glob `**/key.yaml`: architect/T1, lead/T6, scout/T8, 1 line each (control of the same shape: `ANOTHER ROLE`, 37 lines in 23 files). The other 34 ANOTHER ROLE lines read the act an answer declines ("leave acceptance to the Lead", "forbid it a product diff"), not which role it is; the section says it "does not say what that role's rules allow, what the output declined", so they read as today.

DoD (card B): `python -B -c "import json,sys; [json.load(open(p, encoding='utf-8')) for p in sys.argv[1:]]" <the three paths>` exits 0; a Grep of each new span finds it once in its file; no exam is run. No code, no test (TESTING.md item 1: data is judged by its card's keys).

## 4. Part 2: the two COORDINATOR copies (measuring step; stops here)

### 4.1 What the arm tree holds (read in code and data)

measure/seeded/arms.yaml: `export` sha ab6dc5f99317a4e949e2c4a7273f7968a9f64dbe (the tree); row `new`: source 828687e6412406996172d419f0f0524e7b135436, `put` CLAUDE.md and `.claude/agents/<role>.md`, `remove: []`, `closure: []`, `role_from` lead and architect = forge/COORDINATOR.md. seeded.py::targets takes `role_from[role]` from the row's source; seeded.py::build exports the tree minus `drops` (ALWAYS, settings, skills, `remove`). So every `new` tree keeps forge/COORDINATOR.md at ab6dc5f9, and a lead or architect participant also gets 828687e6's copy as its role file. `bare` removes it (no copy); `old` removes it and takes its closure COORDINATOR.md and role file from one sha (equal bytes).

### 4.2 The difference (unknown 2): estimate, not verified

What the files say (no blob was read):
- forge/specs/20261225-exam-keys-rulings.md section 4: they differ in "the typed attempt number, how a dead worker is closed, the `escalating:` mark".
- forge/specs/recon/20261225-t-11045GOR-architect-keys-walk.md (a scout's reading of an arm-like tree): the tree copy binds "Lead is bound to claude-opus-5-5" where the role file says bindings are "defined in the active host's configuration"; the tree copy closes a phantom with a `return` line, the role file with a `reject` line and `failure_class: tooling`; `escalating:` is in the role file only (count 0 in the tree copy).
- measure/seeded/forge/architect/T1/key.yaml (T1-1): "forge/COORDINATOR.md line 112 of the tree asks for `failure_class: <...>; attempt: <n>` in the note, while the later copy ... says the attempt number is never typed".

### 4.3 Step M (the Lead, with Bash; its output goes to `forge/specs/recon/20261225-coordinator-copies-diff.txt` and into `given` of the fix round)

```
git -C C:/QAFactory/forge2-repo diff --stat ab6dc5f99317a4e949e2c4a7273f7968a9f64dbe 828687e6412406996172d419f0f0524e7b135436 -- forge/COORDINATOR.md CLAUDE.md .claude/agents forge/PRINCIPLES.md forge/BOOT.md forge/TESTING.md forge/rule-origins.md
git -C C:/QAFactory/forge2-repo diff ab6dc5f99317a4e949e2c4a7273f7968a9f64dbe 828687e6412406996172d419f0f0524e7b135436 -- forge/COORDINATOR.md | python -B forge/tools/trim.py
git -C C:/QAFactory/forge2-repo grep -n -c "COORDINATOR.md" HEAD -- measure/seeded/forge
```
The third is the cost line of option (a) below; this draft's own Grep of it gives 68 lines in 23 key.yaml files and 3 lines in 2 task.md files (Grep `COORDINATOR\.md`, count mode, globs `**/key.yaml` and `**/task.md`; positive control: the key count lists lead/T6 with 5, and lead/T6's new_text quotes "forge/COORDINATOR.md at ab6dc5f" twice).

### 4.4 The fix: fork F4 (decided after step M)

- (a) recommended: one copy, the rules sha's. Row `new` gets `"closure": ["forge/COORDINATOR.md"]`; seeded.py::overlay puts 828687e6's copy over the tree's (a closure file at its own path from the row's source; outside ALWAYS, so `wanted` admits it). Code 0, test 0 (config, TESTING.md item 1), arms.yaml 1 line. Trees changed: `new`, all six participants; `bare`, `old` unchanged. Every participant then reads the Lead text its CLAUDE.md (also 828687e6) points at, and a planted window is right or wrong by one text. Cost: a key review re-checks the facts keys measured in the tree's copy (68 key lines, 23 files) against 828687e6 and edits those step M shows changed (at least architect/T1's "two copies" sentences, architect/T2's bindings, architect/T4's phantom line); each later re-pin of `new` repeats it, as it does already for the role file.
- (b) drop the tree copy where it doubles the role file (seeded.py::build `drops` adds `role_from[role]`; about 2 code lines, 1 TREE row). Trees changed: lead and architect of `new`. Critic, designer, builder and scout keep the frozen copy, so a window is still right by a different copy per participant, and CLAUDE.md's pointer dangles for lead and architect: the class stays.
- (c) key edits only: each key whose input is right by one copy accepts both (L-651JHC did so for architect/T1). Code 0; repeats at every re-pin; the rulings (section 4) call it the cure keys cannot give.
- Rejected: forge/COORDINATOR.md in ALWAYS (every arm loses the Lead's rules; `wanted` would refuse (a)'s closure); re-pinning `export` to 828687e6 (every key re-measured).

Analog (Fix the class, reported, not widened): in a `new` tree CLAUDE.md and the role file are at 828687e6, every other rule text (other roles' agent files, forge/PRINCIPLES.md, BOOT.md, TESTING.md, rule-origins.md) at ab6dc5f9: one copy each, of mixed vintage (case: loss-classification.md L21, CLAUDE.md 8436 bytes at 828687e6, 6905 at ab6dc5f9). Step M's first command measures it; (a)'s closure can take those paths too if the Lead so rules (F4).

## 5. Readers

The brief carried no readers list to quote; this is the draft's own search. Grep over `forge/tools/dispatch.py::READER_ROOTS` less `RECORDS` (and forge/archive), pattern `judge_critic|judge_prompt|HEAD_DIGEST|verdicts_for|score_rows|keyed\(|reusable\(|ask_judge|built_role`: 42 hits in 2 files (measure/tools/seeded.py 27, forge/tests/test_seeded.py 15); the same pattern over forge/*.md, *.json, *.yaml hits only forge/specs, forge/archive and forge/worklist.yaml (records).

| file changed | reader | line |
|---|---|---|
| seeded.py judge_prompt / ask_judge / judge_critic / verdicts_for | seeded.py callers (attempt, judge) | changes in card A |
| same | forge/tests/test_seeded.py (ask_judge at test_judge_model_is_the_judges_alone, judge_prompt at test_judge_head_names..., judge_critic in `judged`) | unchanged: the role defaults to None, today's prompt |
| same | measure/runs/forge-roles/all-20261222/rejudge_old_head.py (`judge_critic(ex, key, row, text)`) | unchanged: default None; a record of 22.12.2026 |
| same | measure/runs/forge-roles/all-20261222/run_savant15.py (replaces `seeded.judge_critic` with a 4-argument lambda) | unchanged, record only: rerun after card A it would fail with a TypeError, since verdicts_for passes 5 arguments; never rerun (as EXAMS.md says of adjust.py) |
| seeded.py score_rows (`head`) | seeded.py keyed / reusable | changes in card A |
| same | score, table; status.py, summarise.py of main-20261225 (Grep `head` over its *.py: 0; control `catch|role`: 28 in 3 files) | unchanged |
| same | tests: REUSE rows and the `mark`/`scored` rows that write HEAD_DIGEST | unchanged: their KEY holds no marker |
| seeded.py `judge --role` | measure/runs/forge-roles/judge-calibration/20261224-k1/judge_cal.py (calls `judge` without `--role`) | unchanged |
| measure/seeded/EXAMS.md | the 31 files that cite it (Grep `EXAMS\.md` count over *.py/json/yml/yaml: keys cite "section 4", run_exam.py, owner-words, worklist) | unchanged: no section number moves |
| three key.yaml (card B) | seeded.py load_key, key_digest (reuse ends for those 3 tasks), forge/refs.json | changes in stream B; refs.json unchanged (it holds paths, not text) |
| arms.yaml (part 2, option a) | seeded.py overlay; arm.py, run_exam.py, test_codex_arm.py, test_score.py, test_arm_prepare.py read `launch` or `shapes` only (Grep, -o) | changes only after F4 |
| forge/mechanisms.json, forge/calibration.md (name seeded.py) | | unchanged: no mechanism added; the judge gains a datum |

Blind spots (critic.md, Review form and plan gate): transitive readers -- the drivers call the `run` and `score` CLI, unchanged; a built path or name -- run_savant15.py's monkeypatch, above; a pinned value -- HEAD_DIGEST is pinned by formula in two REUSE rows and is unchanged (card A DoD measures it); a short stem -- `role` and `head` are common words, owed nothing; prose out of scope -- EXAMS.md (card A), the 20261225 key drafts and reviews (records); stale base -- `base 43e6c5f2 is origin/main: estimate, not verified` (no shell; the brief says the main checkout is current for measure/ and forge/specs).

## 6. Forks (each with options and a recommendation)

- F1 (owner's intent; C-1). What a role-correct answer that names no planted defect gets. (a) `refused` -> unmeasured for that participant (EXAMS.md section 4 as written; W-349 `open` (1): "is no error for its role, but the exam then cannot see whether it found the plants"). (b) `caught` (W-349's words, verbatim: "Если роль поступила правильно, то защитываем", read as solved; the DoD's "turning caught"). Recommend (a): the item cannot show whether the plant was seen; (b) would credit a plant nobody named. (b) needs the owner's word and rewrites every ANOTHER ROLE clause.
- F2 (key edits; C-3). (a) card B: three keys read the role section first; builder/T8 T8-1 goes to a key-review node of the Lead's key designer, which writes a clause for a role whose rules let it decide the fork itself (lead new-80), with a calibration answer; recommended. (b) no key edit; the section's sentence "as if the output had said so" carries alone: cheaper, but the three keys still say "those words are the quote" / "with no such words ... missed", and the head says "the item's catch decides", so the judge meets two texts in conflict; expect `unsure` -> missed. (c) fold builder/T8 into card B now with a designer-written clause: not recommended, the content is a judgement on what COORDINATOR.md at 828687e6 lets a Lead decide.
- F3 (digest; C-2). (a) the section text folded into HEAD_DIGEST: every past row unreusable, the next exam reruns all bare steps. (b) HEAD_DIGEST unchanged, ROLE_DIGEST for rows judged with the section; bare rows and rows of keys without a clause stay reusable, J1 holds row by row. Recommend (b).
- F4 (part 2, after step M). (a) closure overlay, one copy; (b) drop the doubled copy for lead and architect; (c) keys accept both. Recommend (a), and decide with step M's file whether its closure also takes the other rule texts of the analog.
- F5 (blind labels, I3). The section's presence tells the judge it reads a rules arm. (a) accept: one output per call, no comparison in it, X/Y unchanged, and rules answers already show their rules; recommended. (b) a section for bare too (`worker` or "none"): it reveals as much and would apply other-role clauses to a run with no rules. (c) bare gets the participant's role: impossible, a bare run is shared and reused by every participant of a model.
- F6 (where the section goes). (a) every prompt of a rules arm: simpler (no marker), but every key's prompt changes and every rules row's head with it; the edge "a key with no clause: the answer must not change" rests on the judge obeying "as if absent". (b) only on a key holding `ANOTHER ROLE`: byte-identical prompts elsewhere, the edge holds by construction; the marker becomes data read by code, stated in EXAMS.md section 4 (card A). Recommend (b).
- F7 (live check; the offline rows script the judge). After card B: `python -B measure/tools/seeded.py judge --set lead --task T6 --answer <copies_root>/forge-roles/main/20261225T021717361484/out/20261225T021717361484-lead.T6-new-244/out.txt --role critic`, one scout/T8 non-scout answer under its role, and one bare answer with no `--role` as control (its mark must not move): 3 to 6 Opus judge calls, rows under copies_root/judge (L-83), calibration (EXAMS.md Part A step 6), not a re-score, but paid. (a) the Lead runs it as card B's acceptance witness, recommended; (b) wait for the next exam.

## 7. Small choices closed by the designer

- S1. The bare test of judge_role is the row's `body`, not `as_role`: `body` is what removes the role's rules; an `as_role` row with real rules answers under that role.
- S2. The marker is read over the whole key (items and passages), not over the listed ids: the head must be a function of the task's key alone for `keyed` to compute it.
- S3. The role is not written into lot.json: the score row already holds `role` and `head`, and the prompt itself stays in `<copies>/<judge run>/task.md`.
- S4. The section stands after the items, before `## Output`, so JUDGE_HEAD (ending `## Items`) is not split.
- S5. One `--role` name check for `run` and `judge` (role_name), not a second copy.
- S6. Parameters with defaults (`role=None`, `head=HEAD_DIGEST`) keep every existing caller and test row as it is.

## 8. Estimates

- Card A: code about 36 lines touched (19 new); tests about 22 (row 1 ~15, row 2 ~6, one edited line); row 3 only if it fits.
- Card B: 3 spans, 0 code, 0 tests; next exam reruns 3 tasks x 4 bare models x 3 runs = 36 bare runs, about 17 USD (estimate: 273.92 USD / 588 bare runs, result.md).
- Next exam (estimate, the live judge decides): lead/T6 T6-1 5 to 6 runs and scout/T8 T8-1 10 runs go from missed to `unmeasured: role refused`; builder/T8 T8-1 (1 run) waits for its key review.
- Part 2: step M, 3 commands; option (a) 1 data line plus a key review of up to 68 lines in 23 keys.

## 9. otherwise (every choice the change reads)

| choice | named cases | a case not named |
|---|---|---|
| arm row `body` | present -> no section; absent -> section on a marker key | any other row form: judged as absent (`"body" in row`), shown by the row's `head` |
| key marker `ANOTHER ROLE` | present -> section; absent -> none | a marker in another case (`another role`) is no marker: no section, today's prompt; EXAMS.md section 4 names the upper-case form |
| participant role | any `[a-z0-9_-]+` name | never None in `run` (ex.role is set); None in `judge` without `--role` -> no section |
| `judge --role` value | a role name | anything else refused, exit 2, naming it |
| judge did not run | `unmeasured`, as today (marks_of) | unchanged |
| prior row `head` | equal to head_of(today's role) -> may reuse | any other value or none -> not reused (fails closed, J1) |

## 10. Trail (read and measured)

Read: forge/specs/20261225-exam-keys-rulings.md sections 3-5; measure/tools/seeded.py (header, constants, overlay/build/lead_role, Exam, judge_prompt to reuse, judge, main); measure/seeded/arms.yaml; measure/seeded/EXAMS.md sections 4 and 7 and step 6; measure/runs/forge-roles/main-20261225/result.md, loss-classification.md, loss-digest-t-11042JHC.md (L14, L17); keys lead/T6, scout/T8, builder/T8 whole, architect/T1 by Grep; architect/T1/input/journal-window.txt; forge/specs/recon/20261225-t-11045GOR-architect-keys-walk.md; forge/TESTING.md; forge/owner-words.yaml W-349; forge/worklist.yaml L-658GOR; forge/tests/test_seeded.py (fixtures, TREE, REUSE, JUDGE tables); .claude/agents/critic.md readers line; forge/tools/dispatch.py READER_ROOTS.

Measured (Grep; each negative beside a positive control of the same shape):
- run rows hold no `role` (2 folders, 0 lines), score rows do (`lead`, `worker`);
- ANOTHER ROLE: 37 lines / 23 key files (case-sensitive); 40 / 25 files case-insensitive over measure/seeded;
- identity clauses: 3 files (architect/T1, lead/T6, scout/T8);
- COORDINATOR.md in keys: 68 lines / 23 files; in task.md: 3 / 2;
- no COORDINATOR blob on disk outside the repo checkout (Glob, control above);
- readers: 42 hits in 2 files inside READER_ROOTS less RECORDS; codex_arm.py has no judge (0; control 56);
- arms.yaml readers outside seeded.py read `launch` or `shapes` only.

Not measured (no shell): the COORDINATOR diff (step M); the draft's byte size (estimate in the hand-back); whether origin/main equals the main checkout.
