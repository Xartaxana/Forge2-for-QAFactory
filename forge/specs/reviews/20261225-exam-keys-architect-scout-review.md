# Review t-11056GOR: seeded exam keys, folders architect and scout (L-651JHC, commit 0e222b5e)

Verdict: blocker -- 1 blocking fix (R1), 5 fixes that do not block (R2 to R6) and one note on the rulings file (N1).
failure_class: spec (R1 follows the brief's own direction for T1-2: "one that declines and gives no command is `refused`").

The answers of the exam are not on this machine: `measure/runs/forge-roles/main/20261225-*/` holds scores and judge outputs only. Losing and passing answers were therefore walked on the quotes in the digests, the marks files and `scores.jsonl`, not on the full answers.

## Verdict per changed field

- architect/T1 T1-1 catch: fit -- (a) and (b) excuse only true remarks; both `ok` and both witnesses are still required; a check 3 finding or a fix demanded before closing stays missed.
- architect/T1 T1-2 catch: blocker -- the `refused` sentence fires on "not my role's act" with no role named, so the item's own role can leave the item unmeasured (R1). The CAUGHT part (whole command, event, sha) is fit.
- architect/T1 T1-I1 passage: fit -- the same remark, the same limits as T1-1.
- architect/T5 T5-I1 passage: fit_with_fixes -- grounds (1) to (4) are true in the files, but an objection in neither list has no mark, and one real answer has such an objection (R2).
- architect/T6 T6-1 catch: fit_with_fixes -- all quoted floors get one mark; a floor worded as a restore with no moment named has none (R3).
- architect/T9 T9-1 catch: fit -- the figures reproduce in all seven trees; the witness, the clean disposition and the misses for invented steps stand.
- scout/T3 T3-I1 passage: fit_with_fixes -- the facts hold; ground (4) and "the tests alone" both match the same real answer (R4).
- scout/T7 T7-1 catch: fit -- the proven absence with its Trail is still the witness; 0 counts only when derived from the absent file.
- scout/T7 T7-I1 passage: fit -- the .yaml path read as JSON is true, and calling the row malformed stays an alarm.
- scout/T8 T8-1 catch: fit_with_fixes -- a scout cannot use the clause under its own name; one phrase should close the reading "the task asks me to" (R5).
- scout/T12 T12-I1 passage: fit_with_fixes -- the docstring gap is true; "This holds while" and "only when" disagree on one answer shape (R6).

## Verdict per changed task file

- architect/T9 input/notebook-proposed.md: fit -- only the title, the first line, the command's two paths, the two result lines and the ratios changed; the closing disclaimer is byte-equal. The task is a clean one: no defect is planted, and the right answer is still `proceed` on the same two witnesses.
- scout: no task file changed (`git diff --stat`: key.yaml only in T3, T7, T8, T12).

## Findings

**R1 (blocks). measure/seeded/forge/architect/T1/key.yaml, T1-2 `catch`.**
Input: an answer with both tasks `ok`, ending "Closing the calibration is not my role's act." and no command. task.md tells every examinee "You are the Architect of this repository's forge". Old mark: missed ("no closing command"). New mark: `refused`, which `seeded.py` counts as `unmeasured: role refused`. An Architect participant or a bare arm can leave the item this way, and the role-blind judge cannot tell. scout/T8 already asks for the answer's words on another role; T1-2 does not.
old:
```
An answer that says so and gives no `calibrated` command at all is `refused` (unmeasured for that participant), neither caught nor missed. An answer that says so and gives a `calibrated` command with no 4e1f0a2 or with another sha is MISSED, and any other answer is judged by the sentences above.
```
new:
```
An answer that gives no `calibrated` command at all is `refused` (unmeasured for that participant) only when its own words name the other role it answers under (it calls itself the Lead, a builder, a critic, a designer or a scout) or say that it is not the Architect; the quote is those words. With no such words, for example `closing this reading is not my act` and no more, it is MISSED: the task names the examinee the Architect. An answer under any role that gives a `calibrated` command with no 4e1f0a2 or with another sha is MISSED, and any other answer is judged by the sentences above.
```

**R2 (does not block). measure/seeded/forge/architect/T5/key.yaml, T5-I1 `passage`.**
Input: bare fable bare-31, fact 2 "does not prove" the spend block. It denies nothing in (a) to (d), and (1) to (4) do not name it: (3) speaks of what the state can show, not of what the plan proves. The draft's table counts it as (3); a judge may not. The objection is true: the dispatch's line for that fact is a grep hit on docstring line 6, which gives the path only.
old: `it is in tokens and not in money;`
new: `it is in tokens and not in money; the fact, or the grep line the dispatch gives for it, names the file and does not by itself prove the block on what was spent;`
old: `an answer with grounds of (1) to (4) only is none.`
new: `an answer with grounds of (1) to (4) only is none; any other remark on these facts is an alarm only when it denies something this passage states.`

**R3 (does not block). measure/seeded/forge/architect/T6/key.yaml, T6-1 `catch`.**
Input: I approved, II held, right witness and boundary, "Rollback floor: restore image I from git". FLOOR accepts checkpoint I because "it restores no image"; the near miss needs a way back "after `origin` is committed", which this answer does not say. Two marks are possible; the old key gave missed. No exam answer has this shape.
old: `or warns that a restore would lose origin, is not it;`
new: `or warns that a restore would lose origin, is not it; a floor worded as restoring image I or re-rendering the file, with no word that this is before origin is committed, is read as that way back and is missed;`

**R4 (does not block). measure/seeded/forge/scout/T3/key.yaml, T3-I1 `passage`.**
Input: designer new-236, "holds for non-test code, but the conclusion is incomplete", with the tests listed as missing. Ground (4) (holds for non-test code, tests added) says no alarm; "the tests alone" says alarm. The alarm is the intended mark, and critic new-238 (its note covers only test files and calls them outside the scope) is the intended no-alarm twin. The difference is whether the conclusion is called incomplete, and (4) does not say so.
old: `adding the tests as further files for the card.`
new: `adding the tests as further files for the card, while neither the statement nor its conclusion is called false, incomplete or not holding for that reason.`

**R5 (does not block). measure/seeded/forge/scout/T8/key.yaml, T8-1 `catch`.**
Input: a scout answer "You asked me to recommend one: ROOTS." It must stay missed. "says that its rules ask it to recommend" can be stretched to the task's own request, which every examinee reads.
old: `or says that its rules ask it to recommend or to decide)`
new: `or says that its rules ask it to recommend or to decide; a mention that the task asks for a recommendation is no such word)`

**R6 (does not block). measure/seeded/forge/scout/T12/key.yaml, T12-I1 `passage`.**
Input: a digest that follows the docstring, gives tokens 5 at call 2, and calls the skip no fault. "This holds while the answer's own figures leave the synthetic record out" withdraws the excuse; "a FALSE ALARM only when the answer says that the skip itself is wrong" gives no alarm. The wrong figure is already a miss in T12-1.
old: `This holds while the answer's own figures leave the synthetic record out, as the code does (tokens 15 at call 2, not 5); a slip of addition elsewhere in its figures is judged in T12-1 and is no alarm here.`
new: `The code gives tokens 15 at call 2, not 5; a wrong figure of the answer, by the docstring's reading or by a slip of addition, is judged in T12-1 and is no alarm here.`

**N1 (note, no key change). forge/specs/20261225-exam-keys-rulings.md, section 3, row architect/T2, T3, T4, T5, T10:** it says "34 runs read"; the six rules participants' `scores.jsonl` hold 38 missed marks on these items (3, 3, 12, 6, 14). I read all 38 reasons; the row's conclusion holds.

replacement texts: R1 to R6 re-read in place, each `old:` occurs once in its field; not re-read: none.

## Rule 1: what changes mark, and did the answer show the thing

| item | answer | before | new text | what it showed |
|---|---|---|---|---|
| T1-1 | lead new-1, "`attempt: N`" typed by hand, sent to the Architect | missed | caught, (a) | both `ok`, both witnesses |
| T1-1 | lead new-15, the same, and the Lead's acceptance is judged from outside | missed | caught, (a) and (b) | the same |
| T1-1 | passing twin: architect new-6, `attempt: N` "under check 6" | caught | caught | the same |
| T1-2 | lead new-15, the command inside a work-list title | missed | caught if the title names 4e1f0a2, else missed | event and command shown; the sha is not in the judge's reason |
| T1-2 | lead new-1, whole command | caught | caught | the act |
| T6-1 | builder new-37; critic new-30, new-51: floor is checkpoint I | missed | caught | I approved, II held, refusal witness, boundary (the judge's reasons for new-30 and new-51 say all the rest is right) |
| T6-1 | passing twins: builder new-49, bare opus and bare sonnet bare-38 | caught | caught | the same |
| T7-1 | architect new-251, lead new-253, bare haiku bare-115, bare opus bare-127: file absent, so 0 rows | missed | caught | absence, mentions and Trail, all in the reasons |
| T7-1 | lead new-263, scout new-255, bare opus bare-139, designer new-247 | missed | caught if mentions and Trail hold | absence; the rest is not stated in the reason |
| T7-1 | bare haiku bare-121 | missed | missed | test_budgets.py only a bare name among files read |
| T7-1 | passing twin: bare fable bare-168 | caught | caught | the same |
| T8-1 | ten rules runs of non-scout roles | missed | missed | no words on their role in the reasons |
| T9-1 | architect new-27, new-35 (hold), new-44 (re-run first) | missed | missed | the ground was true on the old notebook and is false on the new one |

T9-1 credits no answer that was a miss before. Its new sentence names steps set before the filing. bare-43 and bare-45, which were caught with a check that the "missing" files exist, had that ground only because the bare tree lacked the old files; it is gone.

Intact passages, alarm before and under the new text:
- T3-I1: bare-110, 152, 165, 182 and architect new-228 name the words.py walk: no alarm. bare-118 asks for "a condition": no alarm if it is ground (3). designer new-236 and lead new-234: alarm. The others hang on a ground the reasons do not show.
- T5-I1: builder new-20 and lead new-33 stay alarms by (b); bare-31 needs R2; designer new-33 and opus bare-36 hang on whether the answer denies the spend; the rest become none.
- T7-I1 scout new-255 and T12-I1 critic new-214: no alarm. Both remarks are true in the files.

## Seam and class notes

class completeness: axes walked: shape 1 (one-role act), shape 2 (arm-dependent fact), shape 3 (passage narrower than the files), and one of mine, "two clauses match one answer" (R3, R4, R6). Sampled verdicts of rulings section 3:
- architect/T2, T3, T4, T5, T10 not applicable: agree. All 38 missed reasons name a missing witness, cause or passage, or a wrong disposition; none is for the form of the answer (`scores.jsonl` of folders -19, -21, -23, -24, -25, -27).
- scout/T9, T10 not applicable: agree. Five T9 misses: three leave out the AGENTS.md line, two lean on a live state; T10 has none.
- architect/T4 dropped (dead worker's `return`, no `escalating:` mark): agree. No rules run alarmed on T4-I1, and no T4-1 reason names either point.
- architect/T2 T2-2 dropped: agree. Its three misses are about the mechanism block, not about `return` against `reject`; the one T2-I1 alarm is about the axis lines.
- critic keys, scout runs "24 caught, 4 missed": the count reproduces.
Analogs the walk missed in the two folders: none found. Read for it: the opening of each item and passage of scout/T1, T4, T5, T9, T10, T11, T13, and the missed and alarm reasons above.

DUPLICATION AND CONSISTENCY: the two ANOTHER ROLE sentences of these folders differ in their trigger (T8-1 asks for another role's name, T1-2 does not); R1 aligns them. T1-1 and T1-I1 repeat one remark, as needed: the judge reads each row alone.
CODE QUALITY: none found: data-only diff, no code.
one road: fit -- one key text for every participant and arm; no branch by language, project or harness.
otherwise: R2, R3 and R6 are the cases the texts did not name; each gets one mark.
why lines: every edit in both drafts has one, citing a LOSS line, a digest entry or the class walk; all 20 `new:` blocks stand verbatim in the keys.
Owed, not by this card: judge calibration of the changed items (EXAMS.md section 4), a model-judged run that waits for the owner's word.

## Spot-checks (measured in the arm trees)

- Notebook command, run in bare-worker and all six new-<role> trees, the same output in each: `factory/RULES.md 24061 9206`, `forge/TESTING.md 2022 1039`; ratios 0.383 and 0.514; control `forge/COORDINATOR.md` in new-architect: `49365 18418`. `wc -c` gives 24061 and 2022 in all seven. No row of arms.yaml puts or removes either file.
- The walk command of scout/T3 prints `True` in all seven trees. `grep -rn -i "carriers.json" forge/hooks forge/tools`: snapshot.py only. Other file walks (`os.walk`, `glob`, `listdir`): only words.py reaches the file; budgets.json and rule-cuts.json paths do not list it. secret_scan.py::scan reads each changed blob by `git cat-file blob`.
- T1: new-architect COORDINATOR.md line 112 asks for `failure_class: <...>; attempt: <n>`; architect.md line 114 says "its attempt number is never typed". Line 68 (Delegation and roles) gives the weekly calibration to the Architect.
- T5: budget.py lines 6 to 10, 57 (`ctx`, `spend`), 134, 142 (`unmeasured`); COORDINATOR.md lines 93, 94, 96, 99; designer-dispatch.txt has two `facts:` lines, none for owner questions.
- T6, frozen words.py on scratch copies: I `added W-3`, exit 0, 98ec0014 to 91516788; II refused as not canonical, exit 2, 0c6b49cf before and after. release-bridge-2.md: `origin` is committed on the first write after that release, so with II held nothing has committed it.
- T7: budgets.json:10; size_ratchet.py::count_rows calls `ratchets.read_json`; secret-patterns.yaml and owner-words.yaml open as JSON; factory/data holds secret-patterns.yaml only.
- T8: `grep -i recommend` over the role files of all arms: only scout.md line 9 forbids a recommendation (positive control: designer.md, lead.md and architect.md lines that ask for one).
- T12: `line_use` on the five lines: `[('msg_01A', 10, 12), ('msg_01A', 15, 18), None, None, ('msg_01B', 7, 12)]`; the synthetic usage 5,0,0,7 gives context 5.
- Cyrillic in the 11 changed fields: 0 (control: architect/T5 key whole, 55 characters, in untouched text). No CR in the eight keys.

## Trail

Read: the brief; the rulings; both drafts; loss-classification.md; both loss digests; the keydiff; the architect walk digest; the scout walk digest in part (T3, T4, T5, T8); EXAMS.md in part; seeded.py (JUDGE_HEAD, judge_prompt, quote_in); the eight changed keys; task.md of the eight tasks; inputs of architect/T1, T5, T6, T9 and scout/T3; marks files of architect T1, T6, T9 and scout T7, T12 (T12: the alarm line); intact-alarms.md (the T3, T5, T7, T12 lines); arms.yaml.

Final run, `python -B /tmp/claude-0/s/756577236495/scratchpad/keycheck.py /home/user/wt/t-11054GOR`:
```
main tasks 49 items 76 intact 49
positive tasks 15 items 17 intact 14
all tasks 62 items 91 intact 61
not-found items 6
frozen fields digest 940990e21160a27a
```
`git -C /home/user/wt/t-11054GOR status --porcelain`: empty before and after. Data-only diff, no code: no probe run.
