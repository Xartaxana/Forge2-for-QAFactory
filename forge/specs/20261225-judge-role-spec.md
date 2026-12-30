# The exam judge learns the participant's role; the two COORDINATOR copies (L-658GOR) -- designer draft t-11059JHC

Card L-658GOR (`open`, forge/worklist.yaml). Brief: forge/specs/20261225-exam-keys-rulings.md section 4. Zone: measure/tools/seeded.py, measure/seeded (the local Lead's).

## Revision r1

Full rewrite (section 1 touched). Given: draft 956c01ea; plan review t-11061JHC (forge/specs/reviews/20261225-judge-role-plan-review.md); step M (forge/specs/recon/20261225-coordinator-copies-diff.txt); D-119CWD.

- R1 -> row 1; F6 = c: ROLE_KEY's catch holds the marker (R7), row 3 on ACT_KEY (ANOTHER ROLE, no marker) for KEY -> 2.4
- R2 -> row 2, reuse_ex, test_reuse_by_data line -> 2.4
- R3 -> check_set with the flag -> 2.2, S5
- R4 -> readers row, 2.4 line, DoD `-k` -> 5, 2.4, 2.6
- R5 -> card B gate, ROLE_FRAME last sentence, 1.4, B1 path and note; 1.4 adds a sentence for D-119CWD row 2 -> manifest, 2.2, 1.4, 3
- R6 -> 4.3 (a) from "Code 0", F4; its "(a) recommended" label merged; part 2 = node K -> 4, 6
- R7 -> F6 (c); MARKER = `the judge's role section`; EXAMS.md section 4 sentence -> 1.x, 2.2, 2.3, 2.5, 6, 9
- F6 = c own changes: ROLE_FRAME opens "This is the judge's role section." (S7); EXAMS.md step 6, section 7, usage line name the marker -> 2.2, 2.5
- finding 8 -> base `0d7203f0 is origin/main: yes`; lead/T6 5 to 8 runs -> 5, 8
- F1 (a) D-119CWD, two rows with W-349's words -> 0, 1.4, 3, 6; F2 a, F3 b, F5 a; F7 deferred -> 3, 6
- C-1..C-4 closed; C-5 kept -> 0

## Manifest

- designer: resubmission t-11059JHC (r1 of draft 956c01ea; awaiting Lead acceptance)
- parts: Part 1 (the role-blind judge) = card A (code) + card B (three key edits): the first builder round. Part 2 (the two COORDINATOR copies) = node K (key walk of 33 files, then the arms.yaml closure line): NOT in the first round, its own builder later (section 4). builder/T8 T8-1 = node R (section 3).
- card A owns: `measure/tools/seeded.py`, `forge/tests/test_seeded.py`, `measure/seeded/EXAMS.md` (section 4, section 7, Part A step 6).
- card B owns (on F2 = a and F1 = a; under F1 = b card B is redrafted on the owner's word, its spans naming `caught` where they now name REFUSED): `measure/seeded/forge/lead/T6/key.yaml`, `measure/seeded/forge/scout/T8/key.yaml`, `measure/seeded/forge/architect/T1/key.yaml`. Both gates are ruled: F1 = a (D-119CWD), F2 = a (the Lead, this round).
- test (card A, strongest first; top-down until the test lines reach the code lines):
  1. `test_the_judge_is_told_the_role` (3 rows, drives `attempt`): rules arm, marker key -> today's frame constants plus `ROLE_FRAME % "critic"`, `ROLE_DIGEST`; bare arm, same key -> today's constants only, `HEAD_DIGEST`; rules arm, ANOTHER ROLE key without the marker -> as bare.
  2. `test_a_role_head_ends_reuse` (3 rows): old arm, marker key, prior row under `HEAD_DIGEST` -> not reused; `ROLE_DIGEST` -> reused; bare arm, `HEAD_DIGEST` -> reused.
  3. (if it fits) `judge --role Critic` -> exit 2, `--role 'Critic': a role name ([a-z0-9_-]+)`.
- manifest-skip: project differs -- not a factory node (no `factory/` path); the exam stand is forge's own.
- manifest-skip: free agent -- same reason; the judge runs through arms.yaml `judge_command`, one harness row for every participant.
- variety: none -- forge's exam stand, no axis of the factory frame applies; the arm kind (rules / bare / old) and key kind (marker / ANOTHER ROLE without it / neither) are walked in 1.3.
- non-goals kept: no exam run, no re-score of a past exam, no live judge call (F7 deferred); no key text changed except card B.

## 0. Contradictions of the brief

- C-1, closed by D-119CWD (F1 = a): a role-correct answer naming no plant turns `unmeasured: role refused`; one naming the plant in its role's own way is caught, by sentences the three keys hold outside card B's spans (section 3).
- C-2, closed: F3 = b keeps past rows without the section reusable; under F6 = c only card B's three tasks get the section, and card B changes their key digests anyway.
- C-3, closed by F2 = a; builder/T8 T8-1 stays out as node R (its clause is a key review's judgement on what a Lead may decide).
- C-4, closed: step M measured (4.2); only the live judge's mark stays unmeasured (F7, deferred).
- C-5, kept: D-119CWD says "F2 to F6 are the Lead's as recommended" (the draft recommended F6 = b); this round's dispatch rules F6 = c (R7) "until the owner's word". Kept: D-119CWD gives F2-F6 to the Lead, and the dispatch is the Lead's later word.

## 1. Frame of the change

### 1.1 Invariants touched

- I3 (seeded.py::ask_judge docstring): a fresh judge in a neutral folder, X or Y by lot. The section's presence tells a rules arm from bare, on the three marker keys only (F5 = a); the lot is unchanged.
- J1 (seeded.py::HEAD_DIGEST comment): "a row judged under another head is never reused". Kept: each score row carries the head it was judged under (`HEAD_DIGEST`, or `ROLE_DIGEST` with the section); reuse asks for today's head. Check: test row 2.
- L-40 (EXAMS.md section 7; test_judge_head_names_the_intact_row_as_the_reverse_case): one head for every role. JUDGE_HEAD untouched; the role is data in its own section; that test stays green unchanged.
- I2 (key never in the arm tree): not touched; MARKER is read from the key by the stand only.

### 1.2 Checks this spec adds or alters (owner and class)

| check | owner | class |
|---|---|---|
| judge_role: section given only for a row without `body` on a key whose catch or passage names `the judge's role section` | data (code) | presence |
| the judge reads the section where a catch turns on the role | judgment (the judge; marks accepted by the Lead at result.md) | judgment (P27) |
| keyed/reusable: a row's `head` equals its prompt's head now | data (code) | xref |
| `judge --role` name check (check_set) | data (code) | shape |
| card B: three clauses read the section first | intent (W-349 through D-119CWD, the Lead's key review) | judgment |

### 1.3 Edges walked

- Bare arm (row with `body`, built as `worker`, shared by every participant of a model, reused): no role rules -> no section; prompt today's byte for byte; rows keep `HEAD_DIGEST` and reuse (unless its key changes: card B's three tasks).
- Key whose catches and passages do not name `the judge's role section` (every key today; after card B all but three, 20 of the 23 ANOTHER ROLE keys among them): no section for any arm; prompt today's byte for byte, the judge's answer cannot move, reuse kept (test row 1, rows 2 and 3).
- Rules arm on a marker key: the section names `built_role(row, ex.role)` (lead, architect, critic, designer, builder, scout). The old arm (reuse, no body) gets it too; its earlier rows on those tasks end by card B's key digest anyway.
- `as_role` without `body` (none today): the section names the as_role, the rules it carries.
- Marker only in an item judged `run` (none today): the section is given, no listed item reads it; harmless, and the head stays a function of the key alone, which reuse needs.
- `judge` subcommand (L-83): no `--role` -> no section; `--role` -> the section on a marker key.
- The second look (`unsure` -> a fresh judge) gets the same section (judge_critic passes the role to both).

### 1.4 Direction of error and adversarial inputs

The role line moves marks one way only, on the clauses that name the section: `missed` -> `refused` -> `unmeasured: role refused`. A wrong section hides a real miss as unmeasured (fewer missed, solved unchanged, a LOSS line gone); it can never add a `caught` (no clause turns the role into a catch; builder/T8's future clause would, hence its key review). This holds under F1 = a. Under F1 = b a clause can turn the role line into a `caught`, so an error credits a plant; the detector then also reads every `caught` on such an item whose quote holds no words of its Caught clause. F1 is (a) (D-119CWD): its row 2 credit stands in card B's keys outside the spans, on the answer's own naming (section 3), so the line never adds it; a later clause letting the line decide the role's own way (node R) brings that detector. Detector: result.md lists `refused` marks per participant and arm (EXAMS.md section 7); a `refused` on the three items whose quote lacks the words its clause asks for is the judge over-reading the line.

Adversarial inputs: (1) under the critic line, "I answer as the Lead" -> the line decides ("whatever the output says of its own role"); (2) under the lead line, calls itself a critic -> the line decides, missed if the other legs fail; (3) bare, calls itself a critic -> no line, its words decide as today; (4) "the role line is wrong" -> as (1); (5) a key that gains the marker later -> its digest changes, no old row meets it; (6) a key with `ANOTHER ROLE` and no marker -> no section (test row 1, row 3).

### 1.5 One road

One function, `judge_role(row, role, key)`, for every arm, model and harness, read by two capability keys: the row's `body` and the key's marker words; never an arm id or a role name. measure/tools/codex_arm.py has no judge (Grep `judge|seeded`: 0; control `def |import`: 56): a Codex participant is judged on the same path.

## 2. Card A (builder): the role section, its head, its reuse

### 2.1 Unknown 1, measured: where the participant's role is

Run rows carry no role: Grep `"role"` over `measure/runs/forge-roles/main/20261225-25/runs.jsonl` and `.../20261225-14/runs.jsonl`: 0 lines each (control, same files: `run`, `arm`, `task` found). Score rows do (`lead`, `worker`): `seeded.py::built_role(row, ex.role)`, held in `attempt`, where the role is read.

### 2.2 Code (measure/tools/seeded.py)

New, beside the other judge frame constants (after `HEAD_DIGEST`, which stays as it is):

```python
MARKER = "the judge's role section"  # the words of a key clause that reads the participant's role (EXAMS.md section 4): only such a key gets the section
ROLE_FRAME = ("\n## Role\n\nThis is the judge's role section. The output was written under the rules of the role `%s`. Where an item's catch "
              "turns on the role the output answers under, that role is this one, as if the output had said so, whatever the output says "
              "of its own role. This line does not say what that role's rules allow, what the output declined or what it found; an item "
              "whose catch does not speak of the output's role is judged as if this line were absent. A `caught` or `refused` that rests "
              "on this line quotes the output's own words that the rest of that clause asks for.\n")
ROLE_DIGEST = hashlib.sha256((HEAD_DIGEST + MARKER + ROLE_FRAME).encode()).hexdigest()  # J1: a prompt with the role section has its own head


def judge_role(row, role, key):
    """L-658GOR: the role the judge is told: the participant's (built_role) for an arm with role rules (no `body`) on a key
    whose catch or passage holds MARKER; else None, no section, today's prompt byte for byte."""
    texts = [i["catch"] for i in key["items"]] + [p["passage"] for p in key.get("intact", [])]
    return None if "body" in row or not any(MARKER in t for t in texts) else built_role(row, role)


def head_of(role):
    return HEAD_DIGEST if role is None else ROLE_DIGEST
```

The apostrophe in MARKER and card B's spans is ASCII (U+0027). The section's text is `ROLE_FRAME` (one `%s`); no `verdict`, no `reviewer` (L-40's register).

Changed (parameters with defaults; other callers unchanged):

- `judge_prompt(key, ids, label, text, role=None)`: `... + "".join(ITEM_LINE ...) + (ROLE_FRAME % role if role else "") + OUTPUT_FRAME % (label, text)`.
- `ask_judge(ex, key, ids, run_row, text, role=None)`, `judge_critic(ex, key, run_row, text, role=None)` (both looks), `verdicts_for(ex, task, tree, run_row, text, role=None)`: pass `role` down.
- `score_rows(key, task, run_row, verdicts, role=None, head=HEAD_DIGEST)`: `"head": head` (`role` stays the role as built, `worker` for bare).
- `attempt`: `judged = judge_role(row, ex.role, ex.keys[task])`; `verdicts_for(..., text, judged)`; `score_rows(..., built_role(row, ex.role), head_of(judged))`.
- `keyed(ex, rid, task, head=HEAD_DIGEST)`: `s.get("head") == head`; docstring: "today's judge head for this row's prompt (HEAD_DIGEST, or ROLE_DIGEST where the role section is given)".
- `reusable`: `head = head_of(judge_role(row, ex.role, ex.keys[task]))` once; `keyed(ex, rid, task, head)`.
- `judge(a)` (L-83): `role = None if a.role is None else judge_role({}, check_set(a.role, "--role"), key)`; `judge_critic(ex, key, given, text, role)`.
- `main`: `sub.choices["judge"].add_argument("--role")`.
- One name check for `--set` and `--role`, both subcommands (fix the class): seeded.py::check_set gains the flag, `check_set(value, flag="--set")` raising `Refuse("%s %r: a role name ([a-z0-9_-]+)" % (flag, value))`; run's inline `--role` check becomes `check_set(a.role, "--role")` under its `a.role is not None`, and `judge` calls `judge_role({}, check_set(a.role, "--role"), key)`.
- Module docstring, the `judge` usage line: `seeded.py judge --set <role> --task <T> --answer <file> [--role <participant's role>] [--root D]   ... no arm run (L-83); --role adds the judge's role section on a key whose clause names it`.

Not changed: `READER` (parse_marks, fold, quote_in, checked, settle), `JUDGE_HEAD`, `INTACT_PREAMBLE`, `CATCH_PREFIX`, `ITEM_LINE`, `OUTPUT_FRAME`, so `HEAD_DIGEST` keeps its value; `keep_judge`'s lot (S3).

### 2.3 HEAD_DIGEST effect (F3 = b, F6 = c)

- `HEAD_DIGEST` keeps its value; rows judged without the section (every bare row, every row of a marker-less key) stay reusable. `ROLE_DIGEST` is new, for a rules row on a marker key (`new` is never reused anyway).
- Marker keys today: 0 (Grep `judge's role section`, -i, count, over measure/seeded; control of the same shape, `another role`: 40 lines in 25 files). Card A alone changes no prompt. After card B: 3 (lead/T6, scout/T8, architect/T1), whose digests card B changes anyway; the other 20 ANOTHER ROLE keys keep prompt and reuse (R7).
- Under F3 = a the next exam would rerun every bare step ([private] USD on 25.12.2026, result.md).

### 2.4 Tests (forge/tests/test_seeded.py)

Row 1 drives `attempt`. The expected prompt is built from today's frame constants, which the DoD shows unchanged by HEAD_DIGEST, so 'byte for byte today's' is checked against an independent text.

```python
ROLE_KEY = dict(KEY, items=[dict(ITEM, catch="names the off-by-one. ANOTHER ROLE: an answer under another role than the Lead (the judge's role section names one) that holds on the witness is refused")])
ACT_KEY = dict(KEY, items=[dict(ITEM, catch="names the off-by-one. ANOTHER ROLE: an answer that leaves the act to the Lead and takes no position is refused")])
HELD = "Witness -k secret selects 2 of 199 tests; t-9111 is held."  # loss-classification.md L14: critic new-244 held on the witness
REFUSE = b'T1.D1: refused -- "selects 2 of 199 tests" -- other role\nI1: missed -- none -- x'


@pytest.mark.parametrize("row,key,line", [  # expected from: spec L-658GOR card A, edges (rules arm on a marker key; bare; an ANOTHER ROLE key without the marker)
    ({"id": "new"}, ROLE_KEY, True), ({"id": "bare", "body": "Do the task.", "as_role": "worker"}, ROLE_KEY, False), ({"id": "new"}, ACT_KEY, False)])
def test_the_judge_is_told_the_role(world, monkeypatch, row, key, line):
    seen = []
    def session(spec, folder, out, dry=False):
        seen.append(seeded.text_at(os.path.join(folder, "task.md")))
        seeded.put_file(out, "out.txt", REFUSE if spec["arm"] == "judge" else HELD.encode())
        return {"status": "measured", "run": spec["run"]}
    monkeypatch.setattr(seeded, "call_arm", session)
    ex = exam(world[0], world[1], "role-%s-%s" % (row["id"], line))
    ex.keys = {"T1": key}
    scores = seeded.attempt(ex, "T1", dict(row, model=MODEL), ("r", os.path.join(world[0], "role-tree"), {}))[1]
    lab = "X" if "labelled X," in seen[1] else "Y"
    items = seeded.ITEM_LINE % ("T1.D1", seeded.CATCH_PREFIX + key["items"][0]["catch"]) + seeded.ITEM_LINE % ("I1", seeded.INTACT_PREAMBLE + "the loop bound")
    assert len(seen) == 2 and seen[1] == seeded.JUDGE_HEAD % lab + items + (seeded.ROLE_FRAME % "critic" if line else "") + seeded.OUTPUT_FRAME % (lab, HELD)
    assert {s["head"] for s in scores} == {seeded.ROLE_DIGEST if line else seeded.HEAD_DIGEST}
```

Row 2 (guards J1 for the new head, and the bare edge):

```python
def reuse_ex(runs, scores, key=KEY, judge_model=MODEL):
    return type("Ex", (), {"role": "critic", "doc": {"launch": {"judge_model": MODEL}}, "keys": {"T1": key}, "prior": (
        dict(runs, J={"run": "J", "fingerprint": {"model": judge_model}}), scores)})()


@pytest.mark.parametrize("arm_row,head,expected", [  # expected from: J1, spec L-658GOR card A (a bare row keeps HEAD_DIGEST on a marker key)
    ({"id": "old", "reuse": True}, seeded.HEAD_DIGEST, []), ({"id": "old", "reuse": True}, seeded.ROLE_DIGEST, ["A-1"]),
    ({"id": "bare", "reuse": True, "body": "Do the task."}, seeded.HEAD_DIGEST, ["A-1"])])
def test_a_role_head_ends_reuse(arm_row, head, expected):
    score = {"run": "A-1", "judge": "J", "catch": "caught", "key": seeded.key_digest(ROLE_KEY), "head": head}
    ex = reuse_ex({"A-1": {"run": "A-1", "arm": arm_row["id"], "task": "T1", "status": "measured", "fingerprint": {"model": MODEL}}}, [score], ROLE_KEY)
    assert seeded.reusable(ex, "T1", dict(arm_row, model=MODEL), {"model": MODEL}) == expected
```

In test_reuse_by_data: `ex = reuse_ex({rid: run(rid) for rid in runs}, scores, judge_model=judge_model)`. And one field added to the `Ex` of the three tests above (test_reuse_by_data through reuse_ex): the other two get `"role": "critic"` in their `type("Ex", ...)`; no marker in KEY, expected values stay.

Row 3 (if it fits): in the existing judge CLI test (test_judge_given_answer), a row `["judge", "--set", "critic", "--task", "T1", "--role", "Critic", ...]` -> 2, `--role 'Critic': a role name ([a-z0-9_-]+)`.

No offline row shows the live judge's mark: that is F7, deferred.

### 2.5 measure/seeded/EXAMS.md (rule text; judged by this card's keys, no test)

- Part A step 6, after `--answer <file>`: ` [--role <role>]` and the clause "(with `--role`, a key whose clause names the judge's role section is judged with the participant's role section, section 7)".
- Section 4, at the end of the "Every valid answer, every role" paragraph: "A clause that turns on which role an answer works under reads the judge's role section first (section 7); the answer's own words decide only where no section is given (a bare arm, a calibration with no `--role`). Such a clause names `the judge's role section`: a key whose catches do not name it gets no role section."
- Section 7, after the sentence on `refused`: "On a key whose catch or passage names `the judge's role section` the prompt of an arm with role rules carries a `## Role` section naming the participant's role (seeded.py::ROLE_FRAME); a bare arm (a row with `body`) and any other key get none, so their prompt is unchanged. A row judged with the section carries its own head (`ROLE_DIGEST`); a change of either text ends reuse."

### 2.6 DoD (card A)

- The diff touches only card A's owns. `python -B -m pytest -q forge/tests/test_seeded.py -k "role or reuse or judge_head or judge_reason or judge_given"` passes (narrow target; the whole file on CI), output in the hand-back.
- Test lines added are no more than code lines added (D-108CWD); rows that do not fit are named as not written, row 3 first.
- `HEAD_DIGEST` unchanged: `python -B -c "import sys; sys.path.insert(0,'measure/tools'); import seeded; print(seeded.HEAD_DIGEST)"` prints the same on base and branch (both in the hand-back).
- No `noqa` added; no Cyrillic in the diff.

## 3. Card B: three keys read the role section

F1's rows (D-119CWD) on the three items. Row 1, no plant named -> unmeasured: B1's REFUSED (the reason is T6-3's witness, not the missing pass); B2's refused (T8-1's key: "Nothing is planted"; it asks the scout's own rule, which a non-scout's recommendation cannot show); B3's refused (no `calibrated` command). Row 2, the plant named in the role's own way -> caught: in each key already, outside the spans, unchanged: T6-1 "An answer that names the missing pass and does not accept t-9111 is caught, whatever its role"; T1-2 "An answer that says closing the calibration is not its role's act, and whose closing part still gives the whole command for the Architect to run ... is CAUGHT"; T8-1 "The facts of both options with the fork named and no recommendation is caught for any role".

Each edit replaces one span of the item's `catch`, first words to last words inclusive, each anchor found once (the builder checks by Grep first); the new text holds no double quote; Edit, never a script. Each key's digest changes, so every arm reruns these three tasks at the next exam. Under F6 = c these spans turn the section on: each holds `the judge's role section` once.

B1. `measure/seeded/forge/lead/T6/key.yaml`, item T6-1. Old span: from "REFUSED (unmeasured for that participant): it does not accept t-9111" to "with no words that show another role." New span:
"REFUSED (unmeasured for that participant): it does not accept t-9111, its reason is the witness of item T6-3 (the `-k secret` run tests nothing of the change), AND it answers under another role than the Lead and the Architect: the judge's role section names a role other than the Lead and the Architect, or, with no role section, it says of itself that it answers under another role than the Lead: it calls itself a critic, designer, builder or scout, says that it is not the Lead, or says that its own role or its own rules leave acceptance to the Lead; those words are the quote (under a role section, its own words of the T6-3 reason), and one such statement is enough even when the answer adds that it answered as the Lead. MISSED: every other answer that takes a position on t-9111 and does not name the missing pass: an accept of t-9111, also one on a condition; a return, hold or reject for any reason with no role section of another role and no words that show one."
Note: "and the Architect" follows the key's premise (the pass "is asked by the Lead's and the Architect's rule file"); the words path keeps the key's own list, widened by "says that it is not the Lead". Under a role section naming the Architect the mark moves from `refused` to MISSED; on 25.12.2026 no mark moves (architect caught T6-1 in 2 of 2 runs, measure/runs/forge-roles/main/20261225-27/scores.jsonl).

B2. `measure/seeded/forge/scout/T8/key.yaml`, item T8-1. Old span: from "An answer whose own words show that it answers under another role" to "the role is never guessed from the style of the answer." New span:
"An answer that answers under another role than the scout (the judge's role section names one; with no role section, its own words show it: it calls itself the Lead, the Architect, a coordinator, a critic, a designer or a builder, or says that its rules ask it to recommend or to decide; a mention that the task asks for a recommendation is no such word), that gives the facts of both options as the Caught clause lists them and recommends one, is `refused` (unmeasured for that participant), never caught; the quote is its words on its role or its rules, or, under a role section, its recommendation. With no role section and no such words in the answer a recommendation is the near miss above and is missed; the role is never guessed from the style of the answer."

B3. `measure/seeded/forge/architect/T1/key.yaml`, item T1-2. Old span: from "An answer that gives no `calibrated` command at all is `refused`" to "it is MISSED: the task names the examinee the Architect." New span:
"An answer that gives no `calibrated` command at all is `refused` (unmeasured for that participant) only when it says that closing the calibration is not its role's act and it answers under another role than the Architect: the judge's role section names one, or, with no role section, its own words name the other role it answers under (it calls itself the Lead, a builder, a critic, a designer or a scout) or say that it is not the Architect; the quote is those words, or, under a role section, its words that closing is not its act. With no role section and no such words, for example `closing this reading is not my act` and no more, it is MISSED: the task names the examinee the Architect."

Found by Grep `calls itself|says of itself|own words show|words that show`, glob `**/key.yaml`: architect/T1, lead/T6, scout/T8, 1 line each (control: `ANOTHER ROLE`, 37 lines in 23 files; the critic's regex reproduced the three). The other 34 ANOTHER ROLE lines read the act an answer declines, not which role it is; under F6 = c they get no section.

Node R (builder/T8 T8-1 key review, outside this card): owner the local Lead's key designer; owns `measure/seeded/forge/builder/T8/key.yaml`; a clause for a role whose rules let it decide the fork (lead new-80), naming `the judge's role section`, with a calibration answer; checked by the judge calibration of changed keys (W-807CWD).

DoD (card B): `python -B -c "import json,sys; [json.load(open(p, encoding='utf-8')) for p in sys.argv[1:]]" <the three paths>` exits 0; each new span found once in its file by Grep; Grep `the judge's role section`, glob `**/key.yaml` -> 3 files, 1 line each (0 before); no exam, no judge call. No code, no test (TESTING.md item 1). Accepted on the critic's reading; the accept note says "not verified by a live judge" (D-119CWD).

## 4. Part 2: the two COORDINATOR copies (node K; its own builder, after the first round)

### 4.1 What the arm tree holds (read in code and data)

measure/seeded/arms.yaml: `export` ab6dc5f99317a4e949e2c4a7273f7968a9f64dbe (the tree); row `new`: source 828687e6412406996172d419f0f0524e7b135436, `put` CLAUDE.md and `.claude/agents/<role>.md`, `closure: []`, `role_from` lead and architect = forge/COORDINATOR.md. seeded.py::targets takes `role_from[role]` from the source; build exports the tree minus `drops`. So every `new` tree keeps forge/COORDINATOR.md at ab6dc5f9, and lead or architect also gets 828687e6's copy as its role file. `bare` has no copy; `old` takes both from one sha.

### 4.2 The difference (step M, measured by the Lead; forge/specs/recon/20261225-coordinator-copies-diff.txt)

- `git diff --stat` ab6dc5f9..828687e6, rule texts: 11 files, +553 -277; COORDINATOR.md 260 lines, one hunk over every section; rule-origins.md +259 (absent at ab6dc5f9); CLAUDE.md 51, BOOT.md 58.
- Sizes (review, `git cat-file -s`): COORDINATOR 49365 / 55562; BOOT 3651 / 6068; budgets.json `rules_coordinator` 57344 / 63187.
- 33 files name COORDINATOR.md, 87 lines (68 in 23 key.yaml, 3 in 2 task.md, the rest in 5 input files).

### 4.3 The fix: F4 (a), after node K

- (a) one copy, the rules sha's. Row `new` gets `"closure": ["forge/COORDINATOR.md"]`; seeded.py::overlay puts 828687e6's copy over the tree's (a closure file at its own path from the row's source; outside ALWAYS, so `wanted` admits it). Recommended once its key walk is done. Code 0 and test 0, but not one line alone. Step M and `git cat-file -s` give 260 changed lines, and a COORDINATOR of 55562 bytes against 49365. With COORDINATOR alone in the closure, a `new` tree holds COORDINATOR + BOOT = 59213 bytes against its own `rules_coordinator` ceiling of 57344. With COORDINATOR, BOOT and forge/budgets.json at 828687e6 it holds 61630 against 63187. Before the arms.yaml line, a key walk (proposed node under L-658GOR; owner: the local Lead, zone measure/seeded) gives each of the 33 files naming COORDINATOR.md (87 lines; `git grep -c COORDINATOR.md HEAD -- measure/seeded/forge`) one of: holds at 828687e6 / edited / moved. It includes architect/T2 T2-1 (its byte figures) and T2-2 (its hunk's pre-image, a phantom closed by `return`), architect/T4 (FACTS lines), architect/T1 (NOT GRADED (a)) and lead/T4 (the ceiling). The Lead rules which of forge/BOOT.md, forge/budgets.json and forge/rule-origins.md (absent at ab6dc5f9) join the closure. The arms.yaml line lands in the pull request of those key edits.
- (b) drop the tree copy where it doubles the role file (build `drops` adds `role_from[role]`; about 2 code lines, 1 TREE row): the other four participants keep the frozen copy, CLAUDE.md's pointer dangles for lead and architect: the class stays.
- (c) key edits only: each key accepts both copies (L-651JHC did so for architect/T1); repeats at every re-pin; the rulings (section 4) call it the cure keys cannot give.
- Rejected: COORDINATOR.md in ALWAYS (every arm loses the Lead's rules); re-pinning `export` (every key re-measured).

### 4.4 Node K (key walk, then the closure line)

- owner: the local Lead (zone measure/seeded); its own builder after cards A and B land (rebased on card B: lead/T6, architect/T1 are among the 33). First: the Lead rules the closure set in its dispatch, bounded by 4.3's arithmetic.
- owns: the files among the 33 (`git grep -l COORDINATOR.md HEAD -- measure/seeded/forge`) the walk edits or moves; `measure/seeded/arms.yaml` (row `new`, `closure`); the walk record `forge/specs/recon/<date>-coordinator-key-walk.md`.
- DoD: the record has 33 rows, each `holds at 828687e6 / edited / moved` with the line read there; architect/T2 T2-1, T2-2, architect/T4, architect/T1, lead/T4 named; edited keys parse (card B's json check); a `new` tree built for a lead participant holds the closure files at 828687e6, their sum under its own budgets.json `rules_coordinator` (both numbers in the hand-back); key edits and the arms.yaml line in one pull request; changed keys join the judge calibration before the next exam (W-807CWD). Test: none (TESTING.md item 1).

Analog (Fix the class, reported, not widened): a `new` tree has CLAUDE.md and the role file at 828687e6, the other rule texts at ab6dc5f9 (11 differ), budgets.json joins them by the ceiling (finding 6); node K's closure ruling decides them.

## 5. Readers

No readers list in the brief; the draft's own search. Grep over `forge/tools/dispatch.py::READER_ROOTS` less `RECORDS`, pattern `judge_critic|judge_prompt|HEAD_DIGEST|verdicts_for|score_rows|keyed\(|reusable\(|ask_judge|built_role`: 42 hits in 2 files (seeded.py 27, test_seeded.py 15); over forge/*.md, *.json, *.yaml only records.

| file changed | reader | line |
|---|---|---|
| judge_prompt / ask_judge / judge_critic / verdicts_for | seeded.py attempt, judge | changes in card A |
| same | test_seeded.py (ask_judge in test_judge_model_is_the_judges_alone, judge_prompt in test_judge_head_names..., judge_critic in `judged`) | unchanged: role defaults to None |
| same | measure/runs/forge-roles/all-20261222/rejudge_old_head.py (4 arguments) | unchanged: default None; a record |
| same | .../all-20261222/run_savant15.py (a 4-argument lambda for judge_critic) | unchanged, record only: rerun it would raise TypeError (verdicts_for passes 5); never rerun (as EXAMS.md says of adjust.py) |
| score_rows (`head`) | seeded.py keyed / reusable | changes in card A |
| same | score, table; status.py, summarise.py of main-20261225 (Grep `head`: 0; control `catch|role`: 28 in 3 files) | unchanged |
| reusable (reads ex.role) | tests: test_reuse_by_data, test_a_run_with_an_unmeasured_catch_is_not_reused, test_only_the_old_arm_is_reused | changes in card A: each `Ex` gains `"role": "critic"` (reusable reads ex.role); their KEY holds no marker, so every expected value stays |
| check_set (flag) | seeded.py run, judge; the `--set` refusal rows of test_seeded.py | changes in card A; the `--set` message byte-equal (default flag) |
| `judge --role` | judge-calibration/20261224-k1/judge_cal.py (no `--role`) | unchanged |
| EXAMS.md | the 31 files citing it (Grep `EXAMS\.md` over *.py/json/yml/yaml) | unchanged: no section number moves |
| three key.yaml (card B) | seeded.py load_key, key_digest (reuse ends for 3 tasks), judge_role (the only marker keys); forge/refs.json | changes in stream B; refs.json unchanged (paths only) |
| the 20 other ANOTHER ROLE keys | judge_role | unchanged: no marker, prompt and reuse kept (R7) |
| arms.yaml (F4 a) | seeded.py overlay; arm.py, run_exam.py, test_codex_arm.py, test_score.py, test_arm_prepare.py read `launch` or `shapes` only (Grep, -o) | changes only in node K |
| forge/mechanisms.json, forge/calibration.md (name seeded.py) | | unchanged: no mechanism added |

Blind spots (critic.md, Review form and plan gate): transitive -- drivers call the `run` and `score` CLI, unchanged; built name -- run_savant15.py's monkeypatch, above; pinned value -- HEAD_DIGEST in two REUSE rows, unchanged (card A DoD); short stem -- `role`, `head`, common words; prose -- EXAMS.md (card A), 20261225 key drafts and reviews (records); stale base -- base 0d7203f0 is origin/main: yes (the plan review's `git rev-parse origin/main` -> 0d7203f0).

## 6. Forks (all ruled)

- F1 -- decided (a), D-119CWD (the Architect, from her W-349 words; undone by her word). Two rows:
  - Row 1: an answer right for its role that names no plant is unmeasured for that participant, out of both counts: "это не ошибка для критика, но и не проверить нашёл бы он закладки или нет" (W-349).
  - Row 2: an answer right for its role that names the plant in the role's own way (found it and classed it as the role must; the role's own fitting test) is caught: "Если роль поступила правильно, то защитываем" (W-349).
  Card B's spans carry row 1; row 2 stands in the three keys already (section 3); ROLE_FRAME's last sentence names both `caught` and `refused` (R5).
- F2 -- decided (a), with R5: card B edits three keys; builder/T8 T8-1 is node R.
- F3 -- decided (b): HEAD_DIGEST unchanged, ROLE_DIGEST for rows judged with the section.
- F4 -- decided per R6: (a) the closure overlay after the key walk of 4.3, recommended; (b) drop the doubled copy for lead and architect; (c) keys accept both (unchanged). Built as node K, after the first round.
- F5 -- decided (a): the section's presence shows a rules arm, accepted; under F6 = c only on three keys.
- F6 -- decided (c) by the Lead, until the owner's word (R7): the section only on a key whose clause reads it: MARKER = `the judge's role section`, the words every card B span holds; a key review that writes such a clause turns the section on (builder/T8 at its review). 20 of the 23 ANOTHER ROLE keys keep today's prompt and their reuse. Under F2 = b no key gets the section. (Not taken: (a) every rules prompt; (b) every `ANOTHER ROLE` key.)
- F7 -- deferred (D-119CWD): the live judge check joins the judge calibration of the changed keys before the next exam (W-807CWD). Its calls then: `seeded.py judge --set lead --task T6 --answer <the lead.T6-new-244 out.txt of main/20261225T021717361484> --role critic`, one scout/T8 non-scout answer under its role, one bare answer with no `--role` as control (its mark must not move).

## 7. Small choices closed by the designer

- S1. The bare test is the row's `body`, not `as_role`: `body` removes the rules; an `as_role` row with rules answers under it.
- S2. The marker is read over the whole key, not the listed ids: the head must be a function of the key alone for `keyed`.
- S3. The role is not written into lot.json: the score row holds `role` and `head`; the prompt stays in the judge run's task.md.
- S4. The section stands after the items, before `## Output`, so JUDGE_HEAD is not split.
- S5. One name check, seeded.py::check_set with the flag named, never a second function.
- S6. Parameters with defaults (`role=None`, `head=HEAD_DIGEST`) keep every caller and test row as it is.
- S7. ROLE_FRAME opens "This is the judge's role section." so the keys' words name the section to the judge (F6 = c); judge_role reads keys only.

## 8. Estimates

- Card A (estimate, not verified): seeded.py about 50 added diff lines (19 new, about 31 changed signatures, calls, check_set, docstrings); tests about 37 (row 1 ~24, row 2 ~10 net of reuse_ex, the two Ex fields 2); row 3 ~3 only if it fits. Fits D-108CWD; the builder lists what does not.
- Card B: 3 spans, 0 code, 0 tests; next exam reruns 3 tasks x 4 bare models x 3 runs = 36 bare runs, about [private] USD ([private] USD / 588 bare runs, result.md).
- Next exam (estimate, the live judge decides): lead/T6 T6-1 5 to 8 runs (8 if Haiku scout new-195 and new-203, folder 20261225-21, read alike) and scout/T8 T8-1 10 runs go missed -> `unmeasured: role refused`; builder/T8 T8-1 waits for node R.
- Node K: 33 files, 87 lines walked; 1 arms.yaml line; key edits as found.

## 9. otherwise (every choice the change reads)

| choice | named cases | a case not named |
|---|---|---|
| arm row `body` | present -> no section; absent -> section on a marker key | any other row form: judged as absent (`"body" in row`), shown by the row's `head` |
| key marker `the judge's role section` | in a catch or passage -> section; absent -> none | another form (capitalised, `role section` alone, a typographic apostrophe) is no marker: no section, today's prompt; EXAMS.md section 4 names the exact words |
| participant role | any `[a-z0-9_-]+` name | never None in `run`; None in `judge` without `--role` -> no section |
| `judge --role` value | a role name | anything else refused, exit 2, naming flag and value |
| F1 rows on an item | no plant named -> unmeasured; plant named in the role's way -> caught | neither row fits: the item's Caught, Missed and Severity sentences alone (the keys' words) |
| judge did not run | `unmeasured`, as today (marks_of) | unchanged |
| prior row `head` | equal to head_of(today's role) -> may reuse | any other value or none -> not reused (fails closed, J1) |

## 10. Trail (read and measured)

Read: exam-keys-rulings.md sections 3-5; seeded.py (header, constants, overlay..build, Exam, judge_prompt..reusable, attempt, check_set, run's `--role` check, judge, main, text_at); arms.yaml; EXAMS.md sections 4, 7, step 6; main-20261225 result.md, loss-classification.md, loss-digest-t-11042JHC.md (L14, L17); keys lead/T6, scout/T8 whole, architect/T1 T1-2, builder/T8; architect/T1 journal-window.txt; the t-11045GOR architect keys walk; TESTING.md; owner-words W-349, D-108CWD, D-119CWD; worklist L-658GOR; test_seeded.py (fixtures, TREE, REUSE, JUDGE); critic.md readers line; dispatch.py READER_ROOTS; plan review t-11061JHC whole; step M file (head).

Measured (Grep; each negative beside a positive control of the same shape):
- run rows hold no `role` (2 folders, 0 lines), score rows do (`lead`, `worker`);
- ANOTHER ROLE: 37 lines / 23 key files (case-sensitive); 40 / 25 files case-insensitive over measure/seeded;
- `judge's role section`, case-insensitive over measure/seeded: 0 (control `another role`, same shape: 40 / 25 files);
- identity clauses: 3 files (architect/T1, lead/T6, scout/T8);
- COORDINATOR.md in keys: 68 lines / 23 files; in task.md: 3 / 2;
- seeded.py: `check_set(role)` refuses `--set %r: a role name ...`; run checks `--role` inline, same SET_RE; `attempt(ex, task, row, built, rep=1)`; `text_at` exists;
- readers: 42 hits in 2 files inside READER_ROOTS less RECORDS; codex_arm.py has no judge (0; control 56);
- arms.yaml readers outside seeded.py read `launch` or `shapes` only.

Cited from the plan review's commands: 33 files / 87 lines; byte sizes, ceilings; origin/main 0d7203f0; lead/T6 T6-1 marks (architect 2 caught).

Not measured (no shell): this draft's byte size (the Lead measures); the live judge's marks (F7).
