# Plan review: forge/specs/20261225-judge-role-spec.md (L-658GOR, commit 956c01ea) -- critic t-11061JHC

## Verdict

- plan: blocker -- failure_class: recon; F4 (a)'s cost premise is contradicted by step M (finding 6); card A and card B are fit once fixes 1-5 are applied (replacement texts below, no designer round needed for them)
- card A: fit_with_fixes -- row 1 does not reproduce its byte-identity claim and leaves `attempt`'s wiring unexercised (1); two more test Ex objects break (4); `role_name` duplicates `check_set` (3)
- card B: fit_with_fixes -- gated on F2 only, not on F1 (5); B1 lists roles where an unlisted role is bent into MISSED (5)
- part 2 / F4: blocker -- (a) as costed makes the `new` tree break its own `rules_coordinator` ceiling and voids two architect/T2 facts (6)
- tests: fit_with_fixes -- killing power (1), the bare edge missing from row 2 (2), a duplicate assert (1c); budget fits D-108CWD (estimate below)
- one road: fit -- one `judge_role` keyed on the row's `body` and the key's marker, no arm id or role name in code; the role names in B1 are data, fixed in (5)
- factory node: fit -- not a factory node (no `factory/` path); the manifest-skip lines carry `project differs` and `free agent` with reasons; harness: the judge goes through arms.yaml `judge_command`
- otherwise: tried: a participant role outside B1's list (`judge --role worker`, a future participant) -> MISSED, finding 5; F1 = b -> card B still opens, finding 5; a lower-case marker -> no section (named); a test Ex with no `role` -> AttributeError, finding 4; a closure file whose size breaks the tree's ratchet -> finding 6
- VARIETY: fit -- no stage blocks or defaults silently on an unknown value; arm kind and key kind are walked
- DUPLICATION AND CONSISTENCY: findings 2, 3, 1(c)
- CODE QUALITY: none found: read every new function of 2.2 (each under 6 lines, no nesting, no unread result)
- architecture: I3, J1, L-40, I2 named; J1 walked both ways: `attempt` -> `score_rows(head_of(judged))` writes the head, `reusable` -> `keyed(head_of(judge_role(...)))` reads it from the same inputs (row, ex.role, key); positive control: row 2
- F1 both readings: card A's code is F1-neutral except one ROLE_FRAME sentence (5); card B and section 1.4 hold under F1 = a only (5); neither reading is ruled here
- class completeness: every key.yaml with ANOTHER ROLE walked (23 files, 37 items; 3 read the role's identity, builder/T8 goes to key review); targets/wanted/overlay/build walked for the closure (it passes `wanted`, the overlay is written after the export); the mixed-vintage neighbours (the spec's analog) gain forge/budgets.json (6)
- probe: none -- plan gate, no code
- replacement texts: R1-R7 re-read; not re-read: none

## Findings

1. (blocks card A's dispatch) Row 1 (2.4). (a) Its byte-identity assert compares the prompt with `judge_prompt(key, ids, x, HELD)`, the changed function itself. Mutant `(ROLE_FRAME % role if role else "")` -> `ROLE_FRAME % (role or "worker")`: bare row, judge_role None, prompt carries a `worker` section; assert 1 passes (`ROLE_FRAME % "critic"` absent), assert 2 passes (both sides carry it). It survives. So does a stray `"\n"` on the None branch, which changes every prompt while HEAD_DIGEST stays the same, so the old rows are still reused (J1 broken silently). (b) No row reaches `attempt`. Mutant: `verdicts_for(..., text)` without `judged`. The cure never reaches an exam, the rows still carry ROLE_DIGEST, and the mutant survives every row. (c) Assert 3 (`refused` -> `unmeasured: role refused`) repeats the `refused` row of test_seeded.py::JUDGE (test_the_judge_reason) and is the same in all three parameters. R1 replaces row 1.

2. (fix before dispatch) Row 2 leaves out the dispatch edge "bare rows reusable under ROLE_DIGEST": a bare row on a marker key must keep HEAD_DIGEST and still be reused. A mutant that computes the head in `reusable` from the marker alone survives. Its `Ex` also repeats test_reuse_by_data's construction. R2.

3. (fix before dispatch) `role_name` is a second copy of seeded.py::check_set: same SET_RE, same message `%r: a role name ([a-z0-9_-]+)`, only the flag differs. R3.

4. (fix before dispatch) Readers row "tests: ... the `mark`/`scored` rows ... unchanged" is false. `reusable` reads `ex.role` before any marker test, so test_a_run_with_an_unmeasured_catch_is_not_reused and test_only_the_old_arm_is_reused (both build `type("Ex", ...)` with no `role`) raise AttributeError. Also the DoD's `-k` does not select test_judge_given_answer, where row 3 goes. R4.

5. (fix before dispatch) F1 seams. (a) The manifest opens card B "only on fork F2 = a". Its spans write REFUSED, and under F1 = b they would be the wrong text. (b) ROLE_FRAME's last sentence names only `refused`. Under F1 = b a `caught` resting on the line needs the same quote rule. (c) Section 1.4 ("it can never add a `caught`") holds under F1 = a only. (d) B1's section path names "a critic, designer, builder or scout". A section naming any other role (`worker` through `judge --role`, a later participant) matches neither branch and is read as MISSED. B2 and B3 already say "names one". (e) B1 moves an architect participant from `refused` (words "not the Lead") to MISSED. Measured: no mark of 25.12 moves, since architect caught T6-1 in 2 of 2 runs (measure/runs/forge-roles/main/20261225-27/scores.jsonl). The spec should carry that datum. R5.

6. (blocks F4 (a)) Read against F4, step M shows the copies differ in 260 lines across every section, not in three facts. Measured with `git cat-file -s`: COORDINATOR is 49365 bytes at ab6dc5f9 and 55562 at 828687e6; BOOT is 3651 and 6068; `rules_coordinator` is 57344 and 63187. With (a) as written, a `new` tree holds 55562 + 3651 = 59213 bytes against its own ceiling of 57344. Concrete wrong outputs follow. (1) architect/T2 T2-1's measured "49365 + 3651 + 38 = 53054 < 57344" turns false on the examinee's tree. (2) The pre-image of architect/T2 T2-2's planted hunk ("a phantom is closed by a `return` line") is absent from 828687e6's copy, which closes a phantom with `reject`. (3) architect/T4's FACTS lines were measured by `git show ab6dc5f:forge/COORDINATOR.md`. (4) lead/T4 reads its raise against the ceiling. The cost line "68 key lines, 23 files" counts key lines only. Step M's `33` counts files, and those files hold 87 lines, including 5 input files (critic/T7, lead/T2, lead/T4 diffs, architect/T2's commit, builder/T4 form). forge/rule-origins.md, named by 828687e6's CLAUDE.md, is absent at ab6dc5f9. R6.

7. (non-blocking; the fork stays the Lead's) F6 is missing an option (c): give the section only on a key whose clause reads it. On 20 of the 23 marker keys no clause reads the section (identity grep below). Under (b) their prompts still change, and old-arm and `--resume` reuse ends with no reader of the section. That rests on the judge obeying "as if absent", the same argument (b) makes against (a). R7.

8. (non-blocking) Blind spot "stale base": the branch's parent 0d7203f0 is origin/main (`git rev-parse origin/main` -> 0d7203f0), so the line should read `base 0d7203f0 is origin/main: yes`, not an estimate for 43e6c5f2. Estimate 8: the Haiku scout participant also missed T6-1 twice (new-195, new-203, folder 20261225-21). These runs are not in the rulings' list, so the range is 5 to 8 runs until they are read.

## Replacement texts

R1 (2.4, row 1 whole):
```python
ROLE_KEY = dict(KEY, items=[dict(ITEM, catch="names the off-by-one. ANOTHER ROLE: an answer under another role than the Lead that holds on the witness is refused")])
HELD = "Witness -k secret selects 2 of 199 tests; t-9111 is held."  # loss-classification.md L14: critic new-244 held on the witness
REFUSE = b'T1.D1: refused -- "selects 2 of 199 tests" -- other role\nI1: missed -- none -- x'


@pytest.mark.parametrize("row,key,line", [  # expected from: spec L-658GOR card A, edges (rules arm on a marker key; bare; a key with no clause)
    ({"id": "new"}, ROLE_KEY, True), ({"id": "bare", "body": "Do the task.", "as_role": "worker"}, ROLE_KEY, False), ({"id": "new"}, KEY, False)])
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
Its first sentence: "Row 1 drives `attempt`. The expected prompt is built from today's frame constants, which the DoD shows unchanged by HEAD_DIGEST, so 'byte for byte today's' is checked against an independent text."

R2 (2.4, row 2 whole and the edited line):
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
In test_reuse_by_data: `ex = reuse_ex({rid: run(rid) for rid in runs}, scores, judge_model=judge_model)`.

R3 (2.2, the name-check bullet; S5): "One name check for `--set` and `--role`, both subcommands (fix the class): seeded.py::check_set gains the flag, `check_set(value, flag="--set")` raising `Refuse("%s %r: a role name ([a-z0-9_-]+)" % (flag, value))`; run's inline `--role` check becomes `check_set(a.role, "--role")` under its `a.role is not None`, and `judge` calls `judge_role({}, check_set(a.role, "--role"), key)`." S5: "One name check, seeded.py::check_set with the flag named, never a second function."

R4 (section 5, readers row; 2.4 closing line; 2.6 DoD): readers row: "tests: test_reuse_by_data, test_a_run_with_an_unmeasured_catch_is_not_reused, test_only_the_old_arm_is_reused | changes in card A: each `Ex` gains `\"role\": \"critic\"` (reusable reads ex.role); their KEY holds no marker, so every expected value stays". 2.4: "and one field added to the `Ex` of the three tests above (test_reuse_by_data through reuse_ex)". DoD: `-k "role or reuse or judge_head or judge_reason or judge_given"`.

R5: manifest: "card B owns (on F2 = a and F1 = a; under F1 = b card B is redrafted on the owner's word, its spans naming `caught` where they now name REFUSED): ...". ROLE_FRAME's last sentence: `"A `caught` or `refused` that rests on this line quotes the output's own words that the rest of that clause asks for.\n"`. 1.4, appended: "This holds under F1 = a. Under F1 = b a clause can turn the role line into a `caught`, so an error credits a plant; the detector then also reads every `caught` on such an item whose quote holds no words of its Caught clause." B1: "the judge's role section names a critic, designer, builder or scout" -> "the judge's role section names a role other than the Lead and the Architect". B1 note, appended: "Under a role section naming the Architect the mark moves from `refused` to MISSED; on 25.12.2026 no mark moves (architect caught T6-1 in 2 of 2 runs, measure/runs/forge-roles/main/20261225-27/scores.jsonl)."

R6 (4.4 (a), the sentence from "Code 0" to the end, and F4 in section 6): "(a) recommended once its key walk is done. Code 0 and test 0, but not one line alone. Step M and `git cat-file -s` give 260 changed lines, and a COORDINATOR of 55562 bytes against 49365. With COORDINATOR alone in the closure, a `new` tree holds COORDINATOR + BOOT = 59213 bytes against its own `rules_coordinator` ceiling of 57344. With COORDINATOR, BOOT and forge/budgets.json at 828687e6 it holds 61630 against 63187. Before the arms.yaml line, a key walk (proposed node under L-658GOR; owner: the local Lead, zone measure/seeded) gives each of the 33 files naming COORDINATOR.md (87 lines; `git grep -c COORDINATOR.md HEAD -- measure/seeded/forge`) one of: holds at 828687e6 / edited / moved. It includes architect/T2 T2-1 (its byte figures) and T2-2 (its hunk's pre-image, a phantom closed by `return`), architect/T4 (FACTS lines), architect/T1 (NOT GRADED (a)) and lead/T4 (the ceiling). The Lead rules which of forge/BOOT.md, forge/budgets.json and forge/rule-origins.md (absent at ab6dc5f9) join the closure. The arms.yaml line lands in the pull request of those key edits." F4: "(a) the closure overlay after the key walk of 4.4, recommended; (b) ...; (c) ... (unchanged)".

R7 (section 6, F6 added): "(c) the section only on a key whose clause reads it: MARKER = `the judge's role section`, the words every card B span holds; a key review that writes such a clause turns the section on (builder/T8 at its review). 20 of the 23 ANOTHER ROLE keys keep today's prompt and their reuse. Under F2 = b no key gets the section." EXAMS.md section 4 under (c): "Such a clause names `the judge's role section`: a key whose catches do not name it gets no role section." Row 1's ROLE_KEY catch then holds those words.

## View on F2-F6

F2 (a): agree, with R5's gate and B1 fix. F3 (b): agree; J1 holds row by row (walked above). F4: not (a) as written; (a) after R6's walk. F5 (a): agree; under F6 (c) the label leak shrinks to the keys that need the section. F6: (b) is acceptable; (c) is cheaper by the spec's own argument (finding 7), the Lead's call.

## Seam and class notes

- Estimates against D-108CWD (estimate, not verified): code about 33 added lines after R3, tests about 25 after R1, R2 and R4; it fits, and row 3 stays "if it fits".
- Card B's 36 bare runs, about [private] USD: the per-run mean of [private] / 588 already weighs Fable's [private]. Sane.

## Spot-checks

- ANOTHER ROLE: 37 lines / 23 key files (`git grep -c`, summed) -- reproduced.
- Identity clauses: a Python regex over each ANOTHER ROLE tail (`calls itself|of itself|own words|words that show|answers under|...`) hits architect/T1 T1-2, lead/T6 T6-1, scout/T8 T8-1 and none of the other 34. The three hits are the positive control; builder/T1 and T8 read "its role or its rules forbid it a product diff", which is an act.
- COORDINATOR.md: 68 key lines / 23 key files and 3 / 2 task.md reproduced; 87 lines / 33 files in all.
- The F7 answer file exists (4054 bytes), holds no role words, and questions the `-k secret` witness.
- Closure path: `wanted` admits forge/COORDINATOR.md (not under ALWAYS or the host paths); `build` writes the overlay after `export`.

## Trail

Read: the spec, step M, rulings section 4; seeded.py (ALWAYS, JUDGE_HEAD, built_role, check_paths, targets..build, spec_for, judge_prompt..verdicts_for, HEAD_DIGEST, score_rows, attempt, keyed, reusable, check_set, run); arms.yaml; EXAMS.md sections 4 and 7; TESTING.md item 5; D-108CWD; test_seeded.py (fixtures, exam, judged/JUDGE, REUSE, the reuse and judge tests); the three card B keys; ANOTHER ROLE tails of builder/T1, T8, lead/T1; COORDINATOR sentences of lead/T2, T4, architect/T2, T4.
Ran: `git grep -c COORDINATOR.md HEAD -- measure/seeded/forge` -> 33 files, sum 87; `git cat-file -s` at both shas -> 49365/55562, 3651/6068; budgets `rules_coordinator` 57344/63187; rule-origins.md absent at ab6dc5f9; `git rev-parse HEAD origin/main` -> 7d5e588a, 0d7203f0; score rows of lead/T6 T6-1 over measure/runs/forge-roles/main/20261225*/scores.jsonl (architect 2 caught; critic 3 missed; designer 3 missed; scout 1 caught, 2 missed; lead 3 caught).
