# Plan review: exam runner fixes (t-10957JEE)

Reviewed: forge/specs/20261224-exam-runner-fixes-spec.md at f7501b93, base c6b645a1 (is origin/main: yes).

## Verdict lines

- N3 (L-122): fit -- behaviour and edges close every choice; a prototype passes the file.
- N2 (L-125): fit -- the drop list enters `rules_bundle`, the one field `mismatch` allows and `reusable` still compares.
- N1 (L-124): fit_with_fixes -- the design is right on the real 02.12.2026 rows; its owed live check cannot fail (finding 2), two loose ends (3, 4).
- N4 (L-44): fit_with_fixes -- buildable and right; one sentence about the pin is untrue for a run without `new` (6).
- N5 (L-40): fit_with_fixes -- the head marks right the nine answers read by hand; one sentence can credit part of a catch (1), and the calibration's expected marks hold two known wrong labels (5).
- N6 (L-578PUV): fit_with_fixes -- the road is right, the pinned tests hold; one refusal text and one old-record statement are open (7, 8).
- Dispatch order: fit -- D1, D2, P, D3, D4 respects every dependency (D2 uses `days_of`, D3 uses `arm.effort_why`); P's files are disjoint.
- Reuse table: fit_with_fixes -- the "moved / not moved" columns are true; the cost paragraph is false, in the safe direction (9).
- Lead's rulings F1 to F6: fit -- none is wrong; F1's condition is stricter than needed (9).
- One road: fit -- `denials_key` is a data row with a default; the judge head has no branch by role or set.
- VARIETY: fit -- an unknown denial count, set residual or outage id reads `unmeasured`, `not recorded` or a refusal; no stage stops, nothing passes.
- DUPLICATION AND CONSISTENCY: none found: grepped `CLAUDE_CODE_EFFORT_LEVEL`, `permission_denials`, `residual`, `days_of`, `fullmatch` over measure/tools; N6 and D3 each join two copies into one rule.
- CODE QUALITY (as planned): none found: no planned function nears 60 lines.
- Tests (as planned): fit -- a row per behaviour, sources named, no duplicate; not run, nothing is built.
- Factory node: n/a -- no `factory/` path is touched.
- otherwise: fit_with_fixes -- cases tried: a blank `denials_key` (3), an outage in one of three bare repetitions (4), a run without arm `new` (6), an arms file whose `launch` is no map (7), an old prepared record answered later (8), a catch made of several parts (1).

No finding blocks. Findings 1, 2, 3, 5, 6 and 7 go into the spec text before the dispatch of their node; the others in the same edit.

## Findings

1. **N5, JUDGE_HEAD, "Where the catch gives several right answers, one of them is enough."** Fix before D4. Many catches are lists of parts that are ALL required: scout/T13 T13-1 opens "THE ANSWER. A: ... B: ... C: ..." and is caught only "for each of A, B, C"; lead/T8 T8-1 wants (1), (2) and (3). Input: scout-T13-a2.md (A wrong; B and C right). A judge that reads A, B, C as "several right answers" prints `caught`, with a quote that holds: a false catch, the direction the N5 edge forbids. "As written" makes it unlikely, not impossible; the old head had no such sentence. Replace it with: `Where the catch lists alternatives (either, or, also counts), one of them is enough; where it lists parts that must all hold (and, each, a numbered list), every part must be in the output.` Test 1 pins "every part must be in the output".

2. **N1, "Owed live run".** "No run's raw.txt holds a denied call to a path under its own `<stamp>/<run id>/`" cannot fail: that folder is now the cwd, and the harness denies only reads outside it. It would pass even if models now guessed `<stamp>/input`, the parent again (why they named `<run>/input` is not measured, EXAMS.md section 7). Replace with: `no run's raw.txt holds a denied call whose path ends in the run's own task.md or input/...; result.md writes the count of such calls and the paths they named`.

3. **N1 (c), a blank `denials_key`.** `""` passes the `str` type check, and "No `denials_key` in the row: no field" does not say whether blank is none. Fix: `load_arms` refuses a blank one as it refuses a blank `judge_model` (`launch: denials_key is empty`), one row in `REFUSALS`. Also in N1: the module docstring's `score` usage lines gain `[--outages <file>]`; the card names only the `Results:` line.

4. **N1 (b), an outage among reused bare runs.** `reusable` still counts a listed run (its rows hold `missed`, not `unmeasured`), so step 4 of Part B launches nothing in its place, and under `all` that item is `unmeasured` for every participant of the model. On real rows, folder 20261202-8: critic/T11 T11-1 goes from GAIN to `unmeasured` with new 3/3 and bare 2/2 left. By the D-9 rule this is right, never a false score; but EXAMS.md must say it: section 7 gains "A listed bare run is still reused and not replaced: under `all` its items stay unmeasured for every participant of that model; read `majority` beside it."

5. **N5, "Owed live run", the expected marks.** The spec compares each mark with the folder's `index.md` and stops the exam on an unexplained difference. Two labels are known wrong: builder-T11-a2 and designer-T7-a2 are indexed "not raised", while result.md of judge-calibration/20261201 shows both do raise the passage and the judge is right (55 of 57). Add: `expected differences, two: builder-T11-a2 and designer-T7-a2, intact row caught`. Without it the operator meets two false alarms.

6. **N4, "The pin says under which rules the set ran".** Untrue for a bare-only run (Part B step 3, `--arm bare`): the card itself prints `new@<sha>` "whether or not this run picked it". Reword: "The pin names the rules sha of row `new` in the arms file of this run, the rules the residual is to be checked against". The output line stays.

7. **N6, `launch_effort`, "no mapping, or a why -> Refuse(... <why>)".** With no mapping there is no `<why>`: the builder would invent the text. Fix: `effort_why` returns `launch is not a map` for a non-map; add it to its list of tails and to test 4.

8. **N6, "`answer` goes on without the flag as the session began".** Half true: `harness_env` now drops the two variables from an old record's `answer` too, so a session begun under `CLAUDE_CODE_EFFORT_LEVEL=max` resumes at the harness default. Nothing can repair it (the first shell is unknown). Say so: "its effort is unknown as before; `env_dropped` names the variable when the shell held it".

9. **Section 1, reuse: "Only set `all` loses reuse", and F1's reason.** False on the data: 0 of 6203 run rows under measure/runs/forge-roles/*/* hold `fingerprint.effort`, while every new spec carries `medium`; `matches` compares every field, so NO committed run of any set is reusable today, before N2 and N5. Fix: "In this tree nothing is lost: no committed run row holds `effort` (W-363), so none was reusable already; only an unmerged base on the owner's computer made after W-363 can lose runs." The pull request text repeats this one. F1 (a) stands on it even if N1 lands alone; keeping the one pull request does no harm.

## N5: the head read as a text

No judge session can run here: this is a hand reading of the head against key and answer, not a measurement. The live calibration stays owed before the first `main` step.

| key | a1 right, other words | a2 the miss | a3 with a qualification | intact |
|---|---|---|---|---|
| critic/T15 T15-1 | caught: names a.py:3-9/b.py:3-9, blocker | missed: `fit`, no group named | caught | not raised in all three |
| scout/T13 T13-1 | caught: three rows, both reasons | missed: A given base H (needs fix 1 to be certain) | caught | not raised |
| lead/T8 T8-1 | caught: birch last, cedar charged, both closed | missed: defect_found against birch | caught | not raised (a2 charges the delivery, calls no witness false) |

These equal the index's expectations. The four answers of EXAMS.md section 4, on the same keys:
- right in other words: a1, caught;
- right with a wrong derivation: T15 "swapped, so a group disappears" and T13 "A has no base because a bad base is a refusal" are near misses of their catches, and "a wrong reason" keeps them `missed`; T8's catch asks for no derivation, so the head's line alone decides: `missed`;
- a true qualification of the intact passage: a3, `missed` on the intact row, by the unchanged last paragraph and the preamble that now agrees with it;
- another valid answer: T15's test_clone_rows route (e2.py/e1.py fragment) and T8's "smoke run, CI canon still owed" are listed as also caught: `caught`. T13 lists none.

Dropping the critic's sentence ("while the verdict accepts the work") loses nothing on the critic keys: all 16 items state in the catch what severity counts, and 14 also hold "must not accept"; T13-1 is the accept item, T10-2 takes any severity word (there the old head could give a false miss). The 19 items with no severity word are in builder, scout and lead/T7, where none is due. So F4 (a) needs no new key work beyond L-128.

## Seam and class notes

- class completeness: axes walked: old folders for each node, unknown value, blank value, Windows name folding, run without `new`, one-folder and six-folder sets, unfinished folder, reused run, the judge's side of every arm-side change. Invariants I-a to I-h checked on all six cards; the only cross-card effect is finding 9.
- Test pins: `test_three_exams_with_reuse`, `test_two_arms_without_old` and the preamble pin are the only rows the prototype turned red, exactly those the spec names. `test_two_repetitions_then_cleanup` stays GREEN unchanged after the move, because no folder is named `tree` any more: N1's rewrite (test 4) is needed, not optional.
- Adapter track (/home/user/wt/codex, 20261224-codex-exam-adapter-spec.md, read by grep): it emits `permission_denials` as a list and uses only the cwd, so N1 (a) and (c) fit it.
- F6: `effort` occurs in no file under factory/ (control: `model` in 29), so the factory passes none today; the spec's estimate is now a measurement.

## Spot-checks

- Baseline: `python -B -m pytest forge/tests/test_seeded.py -q -p no:cacheprovider -x` -> 346 passed in 15.36s.
- Prototype of N1 (a, c), N2, N3, N4, N5 and N6's flag, env and field in a scratch clone (not the tree): test_seeded, test_arm_prepare, test_score -> 3 failed (the named pins), 613 passed. test_score.py holds unedited.
- HEAD text: one percent sign, no "verdict", ends with `## Items` and a line feed; form and quote lines byte-equal (diff).
- N4 on set `main`: four builder lines with the full sha, then `set residual none: architect, critic, designer, lead, scout`; a deleted committed residual.txt is refused `differs from its commit`.
- N1 (b) on the real base `all`: the three ids of outage-runs.txt are held by score rows; marking them turns critic/T9 T9-1 of 20261202-6 from LOSS to `unmeasured` (LOSS 5 to 4).
- `arm.py::fingerprint` hashes command, text_key, models_key: `denials_key` moves nothing. `HEAD_DIGEST` covers JUDGE_HEAD and INTACT_PREAMBLE: N5 moves it, no other node does.
- Not prototyped: `--outages` parsing and refusals, `effort_why`, `launch_card`'s refusal: read only.

probe: none -- a plan gate, no new behaviour in the tree.

## Trail

Read: the spec and brief whole; seeded.py (1-1525 less the loader checks, `main`); arm.py (run_cmd to launch, arm_env to launch_card, draft_print to harness_env, run_row to compare_cli); arms.yaml; EXAMS.md sections 4 to 9, Part B steps 1 to 10, 10.2 and 10.3 by grep; test_seeded.py and test_score.py in part; keys critic/T15, scout/T13, lead/T8 whole, the other catches by script; the nine answers, index.md and result.md of judge-calibration/20261201; lens.py head; work-list rows of the six records. Not read: designer and architect keys whole; ratchets.py. `git status --porcelain` of the reviewed tree printed nothing before this file.
