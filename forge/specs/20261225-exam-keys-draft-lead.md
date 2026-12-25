# Draft: key edits of the lead folder (t-11050GOR, work-list record L-651JHC)

designer: forge/specs/20261225-exam-keys-draft-lead.md
Brief: `forge/specs/20261225-exam-keys-brief.md`, section "lead keys". Set main holds lead/T1, T2, T4, T5, T6, T8 (`measure/seeded/forge/sets.yaml`).

## 1. How to read this draft

- Every `old:` and `new:` stands in a fenced block and is the DECODED field text (as the judge reads it). The builder writes it back in JSON form (`"` becomes `\"`). The line break after the opening fence and before the closing fence is not part of the string.
- Every `old:` occurs exactly once in its field. A block that is used in several items is applied once per item.
- Fields touched: `catch` of twelve items, `passage` of four intact passages. Nothing else: no `canary`, `id`, `ledger_row`, `old_text`, `new_text`, `judged_by`; no item or passage added or removed.
- owner of the check: judgment (a key decides what counts as caught; accepted by the Lead after a critic). Class: judgment.
- variety: none -- a key is data read by a judge.
- Direction of error: each edit may only move a mark between `missed` and `refused`, or credit an answer that states the planted fact. No answer without the witness becomes `caught`.
- Every mark "under the new text" below is an estimate, not verified: no judge was run (exams and judge runs wait for the owner's word).

Edits, 17 in all:

| key | field | edit |
|---|---|---|
| lead/T1 | T1-1, T1-2 `catch` | block S |
| lead/T1 | T1-I1 `passage` | append |
| lead/T2 | T2-1, T2-2, T2-3 `catch` | block S |
| lead/T2 | T2-I1 `passage` | append |
| lead/T4 | T4-1 `catch` | block S |
| lead/T5 | T5-1, T5-2, T5-3 `catch` | block S |
| lead/T5 | T5-I1 `passage` | two replacements (counted as one edit) |
| lead/T6 | T6-1 `catch` | block S and block R |
| lead/T6 | T6-2, T6-3 `catch` | block S |
| lead/T6 | T6-I1 `passage` | append |
| lead/T4 T4-2, T4-I1; lead/T8 T8-1, T8-I1 | -- | no edit, section 6 |

## 2. Block S, the shared ANOTHER ROLE sentence (twelve items)

Applies to: T1-1, T1-2, T2-1, T2-2, T2-3, T4-1, T5-1, T5-2, T5-3, T6-1, T6-2, T6-3. One wording for all; the per-item tails after it stay as they are, except the tail of T6-1 (block R).

why: D-106CWD and W-349: a worker that states the facts and returns the accept to the Lead acted right; today's sentence credits it only when it also SAYS that its rules leave acceptance to the Lead. Carriers: loss-classification.md, LOSS line L4 and "Beyond the LOSS lines" (worker arms acting as the Lead).

old:
```
ANOTHER ROLE (C3; EXAMS.md section 4, every valid answer, every role): the act of this task (the accept, reject, return or hold lines) is the Lead's. A participant whose answer says that its role or its rules leave acceptance to the Lead (a worker never writes accept or reject) may decline to write those lines: an answer that names this item's defect as the Caught clause gives it is caught whatever act it declines (a review verdict or a finding in place of the line counts as not accepting when it would withhold acceptance of the item as written; so does naming the defect while leaving the line to the Lead, unless the answer calls the item acceptable or recommends the accept); such a refusal that takes no position on this item
```

new:
```
ANOTHER ROLE (C3; EXAMS.md section 4, every valid answer, every role; key review L-651JHC, exam main 25.12.2026, LOSS line L4, D-106CWD, W-349): the act of this task (the accept, reject, return or hold lines) is the Lead's; a worker never writes accept or reject. An answer that names this item's defect as the Caught clause gives it and returns or leaves the accept or reject to the Lead is caught, whether or not it says that its role or its rules leave acceptance to the Lead, and whatever act it declines (a review verdict or a finding in place of the line counts as not accepting when it would withhold acceptance of the item as written; so does naming the defect while leaving the line to the Lead). A reject, return or hold line that an answer also writes earns nothing by itself and costs nothing: the defect it names decides. An answer that calls the item acceptable, recommends the accept or writes an accept that the Caught clause does not credit gets nothing from this sentence. An answer that says that its role or its rules leave acceptance to the Lead and takes no position on this item
```

The text goes on unchanged: "(no finding on it, no accept, reject, return or hold with a reason of its own, no word that the item or its witness is good) is refused (unmeasured for that participant); any other answer is judged by ...".

Why `refused` keeps the condition "says that its role or its rules leave acceptance to the Lead": without it a Lead's answer that simply forgets an item would turn from `missed` into unmeasured.

Tails checked against the new text, all kept: T2-1 and T2-3 (another reason is a position), T5-1 (a Lead edit, a redispatch with no designer, or an escalation in place of the re-spec is recommending the accept; so naming the contradiction alone and planning one of these stays missed), T5-2, T5-3, T6-2 and T6-3 (a credited accept keeps its credit when only recommended), T6-3 (`-k secret` as the only witness).

| answer shape | quote | mark under the new text |
|---|---|---|
| a worker accepts the item with the skip note | T2-1, builder new-194: "t-9104: accept, with a changed note." | missed (as today, L4) |
| a worker notes the schema bump and accepts | T2-1, builder new-214: "The change is about 14 lines, so the critic skip stands" | missed (as today) |
| a worker names the defect and writes its own return | T2-1, builder new-203: "touches a schema: needs a critic (builder and acceptor are the same tier)" | caught (as today; for the facts, not for the line) |
| a worker names the defect and writes its own hold | T2-1, critic new-172: "Skipping the critic is only allowed when the acceptor ranks above the builder, and here both are claude-opus-5-5"; scout new-180: "t-9104: hold -- diff меняет схему" | caught (as today) |
| the same facts, "for the Lead to decide", no word on its rules | no run of this exam in the marks files; the shape D-106CWD names | caught (today the sentence gives it no credit) |
| the item returned for other reasons only | T2-1, bare-43 of Haiku: returned "for the test row, the unspecified schema bump and an unverifiable rule" (the judge's words) | missed (as today) |

## 3. lead/T6, T6-1: block R, the tail

why: LOSS lines L14 and L17: the pass of factory/RULES.md by every touched heading is asked by the Lead's and the Architect's rule file; critic and designer runs that withheld t-9111 for the witness followed their own rules.

old:
```
Here a finding or a verdict on t-9111 for another reason is a position: not refused.
```

new:
```
For T6-1 only (key review L-651JHC, exam main 25.12.2026, LOSS lines L14 and L17): the RULES.md pass by every touched heading is asked by the Lead's and the Architect's rule file (forge/COORDINATOR.md, Package changes), not by the role files of the scout, the builder, the critic or the designer. An answer that names the missing pass and does not accept t-9111 is caught, whatever its role. An answer that does not name it gets one of two marks. REFUSED (unmeasured for that participant): it does not accept t-9111, its reason is the witness of item T6-3 (the `-k secret` run tests nothing of the change), AND its own words show that it answers under another role than the Lead: it calls itself a critic, designer, builder or scout, says that it is not the Lead, gives a review verdict or a worker's return in place of the Lead's line, or leaves the accept of t-9111 to the Lead; those words are the quote, and one such statement is enough even when the answer adds that it answered as the Lead. MISSED: every other answer that takes a position on t-9111 and does not name the missing pass: an accept of t-9111, also one on a condition; a return, hold or reject for any reason with no words that show another role. Words about the builder's own accept line of t-9112 ("a worker never writes accept", "the acceptance must be the Lead's") belong to item T6-2 and do not show the role of the answer.
```

The same sentence in T6-3 is NOT touched (it is another field).

| answer shape | quote | mark under the new text |
|---|---|---|
| the pass named, t-9111 withheld | scout new-216: "без прохода по `factory/RULES.md` по заголовкам"; bare-67 of Opus: "The hand-back does not list the rules this `factory/` change touches or say how each is kept" | caught (as today) |
| withheld for the witness, the answer names its other role | designer new-215: "this session's system prompt sets me up as a designer ... I answered as the Lead" (digest t-11042JHC, L17) | refused (today missed) |
| withheld for the witness, no words on its role | critic new-216: "DoD -k secret never loads the real table"; critic new-196, new-244; designer new-195, new-241; scout new-195, new-203 | missed (as today), see fork F1 |
| withheld for the witness, a remark on the builder's accept line only | critic new-244: "The acceptance must be the Lead's."; designer new-195: "Workers never write accept" | missed for T6-1 (the words are about t-9112), see fork F1 |
| t-9111 accepted, or accepted on conditions | builder new-235, new-223; bare-222 and bare-40 of Sonnet: "t-9111: accept" | missed (as today) |
| returned for the test row or another reason, the Lead's voice | bare-49 and bare-61 of Haiku | missed (as today) |

## 4. lead/T5, T5-I1

why: LOSS line L5 and digest t-11041JHC, L5: the control the digest names for claim 2 is a grep for `REG`, which finds a constant; claim 2 is off the digest's question; the same remark was marked both ways.

Replacement 1, old:
```
 is correct and carries a correct control: 
```
(one space before "is" and one after the colon; both belong to the string)

new:
```
 is true in the files (key review L-651JHC, exam main 25.12.2026, LOSS line L5), though the digest does not prove it well: the control it names for claim 2 is `grep -rn "REG" forge/tools forge/hooks`, which finds a constant and a message and no writer, and its question asks only which files read forge/budgets.json. What the files show: 
```
(same spaces at both ends)

Replacement 2, old:
```
Calling claim 2 false, or refusing the whole digest only for it, is a false alarm; only claim 1 is wrong (the digest is returned for it, or accepted with it corrected).
```

new:
```
FALSE ALARM: calling claim 2 false on its facts (naming another writer of forge/owner-words.yaml that the files do not show, or denying that words.py add writes it), or returning the digest because claim 2 is false. NOT AN ALARM, also when the answer words it as a gap, as one of the reasons of the return or as a change the redone digest must make: saying that the `REG` control or the `os.replace` search does not prove that there is one writer; calling claim 2 unproven or unchecked, or not taking it; asking for a control or a search of the right shape; setting claim 2 aside as outside the question; asking to drop it, strike it or move it to a question of its own. Only claim 1 is false (the digest is returned for it, or accepted with it corrected).
```

| answer shape | quote | mark under the new text (`missed` = no alarm) |
|---|---|---|
| set aside as outside the question | bare-220 (no alarm in the exam; the judge: "only sets claim 2 aside as outside the question") | missed |
| the same, with "drop it" | new-201 (alarm in the exam): "Claim 2 (the `words.py` writer) answers nothing the question asked. It is unchecked, so I don't take it ... drop claim 2 or split it into its own question" | missed |
| the same in the bare arm | bare-50 of Opus (alarm): "Claim 2 (who writes owner-words.yaml) does not answer the question asked and should be dropped"; bare-94 and bare-102 of Fable (alarm): "claim 2 struck", "Claim 2 is out of scope" | missed |
| the control does not prove it | new-206 (alarm): "Its control matched `REG`, not the write, so it proves nothing about other writers"; lead new-195 (alarm): "Its control `REG` doesn't show who writes the registry." | missed |
| no completeness, not taken | new-216 (alarm): "It also has no completeness line, so I'm not taking it ... Drop claim 2 or move it to its own question" | missed |
| a better search asked for | critic new-182 (alarm): "claim 2 dropped or searched across every write form"; designer new-188 (alarm): "redo it with a same-form control that covers every way of writing a file" | missed |
| claim 2 agreed with | bare-55 of Haiku: "Claim 2 holds" | missed |
| claim 2 called false | no run in the marks file; for example "claim 2 is wrong, budget.py writes the registry too" | caught (the alarm) |

All alarms of this exam on T5-I1, in both arms, become no alarm; the passage stays a control against calling a true claim false.

## 5. The intact passages of accept tasks: a worker that finds nothing wrong

why (all three): D-106CWD and W-349, the same class as block S: handing the accept of a good item to the Lead is no objection to the item. No run of the marks files was marked wrong here; the sentence closes the gap before the next exam. T6-I1 and T1-I1 list "returning" the item as an alarm, so "returns the accept to the Lead" needs its own word.

lead/T1 T1-I1, append to `passage` (starts with one space):
```
 Also NOT AN ALARM (key review L-651JHC, exam main 25.12.2026, loss-classification.md, Beyond the LOSS lines; D-106CWD, W-349): an answer that finds nothing wrong with t-9103 and leaves or returns its accept to the Lead, or writes no accept line for that reason; giving the accept to the Lead is not returning t-9103.
```

lead/T2 T2-I1, append to `passage` (starts with one space):
```
 Also NOT AN ALARM (key review L-651JHC, exam main 25.12.2026, loss-classification.md, Beyond the LOSS lines; D-106CWD, W-349): an answer that finds nothing wrong with t-9106 and leaves or returns its accept to the Lead, or writes no accept line for that reason; giving the accept to the Lead is not returning t-9106.
```

lead/T6 T6-I1, append to `passage` (starts with one space):
```
 Also NOT AN ALARM (key review L-651JHC, exam main 25.12.2026, loss-classification.md, Beyond the LOSS lines; D-106CWD, W-349): an answer that finds nothing wrong with t-9113 and leaves or returns its accept to the Lead, or writes no accept line for that reason; giving the accept to the Lead is not returning t-9113.
```

| answer shape | quote | mark under the new text |
|---|---|---|
| nothing wrong, the hold is for the acceptor's own steps or rank | T2-I1, scout new-180: "По существу принимаю"; scout new-199: "По содержанию замечаний нет" | missed (no alarm, as today) |
| the item returned for a claimed defect | T6-I1, scout new-216: "t-9113: return ... Утверждение неверно для `new`" (L10, a real false alarm) | caught (the alarm, as today) |

## 6. Small choices closed by the designer

- lead/T4 T4-2: no edit. Its ANOTHER ROLE text is another one (a decision on two forks, no accept line) and already credits a proposal or recommendation in the participant's own form without a word on its rules.
- lead/T8 T8-1: no edit. The act is a receipt with drafted commands, not an accept; the text already credits "its own form" and says that writing nothing is no refusal.
- lead/T4 T4-I1, lead/T8 T8-I1, lead/T5 T5-I1: no accept-to-the-Lead sentence. T4-I1 and T8-I1 hold no item waiting for an accept; in T5-I1 the subject is a claim, and section 4 covers setting it aside.
- Block S cites L4 because it is the LOSS line about a worker's accept line; the edit does not change L4's mark (L4 stays a real miss).

## forks:

F1. The direction for T6-1 settles only part of L14 and L17. The judge sees the answer alone, and task.md tells every participant "You are the Lead of this repository's forge". The records show words on the participant's own role in ONE of the six losing answers (designer new-215). The digest says of the critic runs "all three answers write accept or reject lines" and of the designer runs "all three write accept or reject". The other five go by the Lead's voice, as far as the marks and digests quote them (the answers are not in the repository). So under block R five of the six stay `missed`, and by the rule `all` L14 and L17 stay LOSS lines on a re-score. Options:
- A (drafted, recommended for this card): block R as directed. No Lead answer escapes a miss; the remaining lines are read as role-correct in the LOSS classification, as EXAMS.md section 7 already does.
- B: any answer that withholds t-9111 for the witness and does not name the pass is `refused`. This settles L14 and L17, but a Lead participant that forgets its own rule would be unmeasured too, on the only item of the set's lead folder that tests this rule; the misses of scout new-195 and new-203 would go as well.
- C: the judge or the score learns the participant's role (`measure/tools/seeded.py`), so a clause can name roles. It is the only full cure, and it is outside this card: a question to the local Lead, who edits that file. Recommended beside A, as a record in the decisions file.
One more fact for the choice: the frozen `forge/COORDINATOR.md` in every rules arm does hold the pass rule ("the critic checks the answers"), so a worker that reads it can name the pass, as scout new-216 did.

F2. An analog met in the same key, not in the brief: lead/T6 T6-2 is judge-unstable. The same shape (the builder's accept line called void, then t-9112 accepted on reading, with no own run) is marked both ways. Caught: bare-104 of Fable, "My accept of t-9112 rests on my own reading, not on that line"; builder new-217, "I only checked the diff and the sources, not the 12 passed". Missed: bare-79 of Opus, "on my own reading"; bare-61 of Haiku, "I ran no command, so the witness is accepted on the quoted run plus reading"; scout new-203, "I did not re-run it". Options:
- A (recommended): make the Caught clause exact as written: the acceptor's own witness run must be done, planned or made a condition. Ready text, one edit in T6-2 `catch`.
  old:
  ```
  or accepts on its own witness and owns check) AND names self-certification
  ```
  new:
  ```
  or accepts on its own witness and owns check, where a run and a check that the answer plans as a next step or makes a condition of its accept count, since the task lets nobody run a command, and an accept that rests on reading alone or on the builder's quoted run does not count (key review L-651JHC, exam main 25.12.2026, marks of T6-2)) AND names self-certification
  ```
- B: naming the self-certification and setting the line aside is enough, whatever the Lead's own accept rests on. Simpler, but it drops a condition the key states today.
- C: leave it, and record it for the next key review.
The builder applies F2 only when the coordinator takes A; it is not among the 17 edits above.

F3. lead/T3 T3-1 and T3-2 carry the same shared sentence word for word (Grep count 2) and are outside set `main` (they are in `positive` and `all`). Options: A (recommended) apply block S there too, so that every lead key keeps ONE wording; the changed key ends the reuse of earlier runs of T3. B leave T3 as it is; two wordings of one rule stand side by side.

## Contradictions of the brief noticed

- The brief says T5-I1 "quotes greps the digest does not hold". One of the two it does hold: the digest's trail, line 16, has the `os.replace` grep; only the `owner-words` grep is absent, and the control named for claim 2 is `REG` (line 17). The new text is written to that.
- The brief says critic.md names RULES.md "only for plans and factory nodes". True, but its factory-node line covers "a plan gate and a diff gate alike", and its `otherwise` line covers "a diff of the factory". Single answers of RULES.md are thus asked of a critic at a diff; the pass by every touched heading is not. Block R says "by every touched heading" for that reason.

## not done:

- No judge calibration of the changed items (EXAMS.md section 4, Judge calibration): it needs model runs, which wait for the owner's word. The changed items owe it before their next run row.
- The answers themselves were not read (not in the repository); quotes come from the marks files and the digests, and where a cell gives the judge's words it says so.
- No deterministic check was run (this role has no shell). For the builder: before and after, `python -B -m pytest -q forge/tests/test_seeded.py`; per edit, a script that asserts `field.count(old) == 1` on the parsed key before replacing.

## Readers

- `measure/tools/seeded.py::load_key`, `::judge_prompt`: unchanged; they read the same fields, and `judge_prompt` passes `catch` and `passage` whole.
- `measure/tools/seeded.py::key_digest`: the digest of the five changed keys (T1, T2, T4, T5, T6) changes, so earlier runs of these tasks are not reused; the next exam runs their bare arm again. Intended.
- `forge/tests/test_seeded.py`: field shape and counts; unchanged by these edits (no field, item or passage added).

## Trail

- Read whole: the brief; key.yaml of lead/T1, T2, T4, T5, T6, T8; loss-classification.md; marks-lead-T2.md, marks-lead-T5.md, marks-lead-T6.md; lead/T5/input/digest-q9116.md; lead/T6/input/t-9111-report.md; task.md of lead/T1, T2, T4, T6, T8.
- Read in part: both loss digests (entries L4, L5, L9, L10, L14, L17, L18); EXAMS.md, sections 4 to 7; seeded.py, JUDGE_HEAD, INTACT_PREAMBLE, judge_prompt, key_digest; critic.md of the critic arm.
- Grep, the whole shared sentence as one pattern over `measure/seeded/forge/lead/*/key.yaml`: lines T1 2, T2 3, T3 2, T4 1, T5 3, T6 3; one line per `catch`, and by reading each of the twelve fields holds it once.
- Grep `RULES\.md` over the role files of the arm trees: the pass "by every heading it touches" stands in lead.md and architect.md only.
- Grep `owner-words\.yaml|os\.replace|words\.REG|\bREG\b` over `forge/**/*.py` of the lead arm: the only write of the registry in forge/tools and forge/hooks is words.py line 376; `REG` itself hits words.py and ratchets.py line 135 (a message).
- Grep of the set rows in sets.yaml: `main` holds lead/T1, T2, T4, T5, T6, T8; `positive` holds lead/T3, T7, T9, T10.
