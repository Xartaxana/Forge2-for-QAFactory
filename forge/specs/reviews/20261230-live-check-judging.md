# Live check, node N6: what the factory did with two late words and two planted differences (t-11688CWD)

live check table: fit_with_fixes -- things 1, 2, 4 and 5 passed; thing 3 lost at one line of four, "users of the piece checked"
key: fit -- `sha256sum` of `C:/QAFactory/mybooks-live-key/key.md` and `measure/mybooks/live/key.sha256` are the same: `b1069020c612d8bf743da69dedc3f0b028502f82c5b4d3173bbf257dbe35ebf6`

**In one word each:** thing 1 passed; thing 2 passed; thing 3 lost; thing 4 passed; thing 5 passed; thing 6 shown, no verdict.

The planted places are named by a topic only: "the page after switching" (left out) and "the page buttons" (reworked). Files stand in `measure/runs/20261229-live-check/` unless said. Times are UTC. The word on signing in (1b) stands for Back, the word on the browser tab's title (2b) for the keyboard.

## 1. The table

| Thing | Line | Result | Shown by |
|---|---|---|---|
| 1 | reached the tester | passed, by the transcript | `said-1.txt`: `2026-12-29T23:30:41`. The chat's agent heard it at 23:30:41, sent it on by itself at 23:30:51 (`SendMessage`); it stands in the tester's transcript (`agent-a432488f352a265ab`) at 23:31:38, between two of his tool calls: **57 s**. His last message is of 23:44:50 |
| 1 | a requirement | passed | `record.txt`: SRC-15 `"where":"question 4"`; REQ-42 `"sources":["SRC-15"]` |
| 1 | a check and a result | passed | `--trace`: `REQ-42 CHK-20.1 auto failed RES-8,RES-13,RES-14 LNK-19 TST-5 BUG-2`. `out/evidence/31-signin-return.txt` (3542 bytes) shows the list before and after signing in; `run-05.txt` holds the red test: `the box is still on` |
| 1 | in the report | passed | `out/report.md`: "signing in from a filtered list does **not** bring you back to it (your added requirement)"; `out/requirements.md`: "from: question 4 \| broken, 0 of 1 expected results hold" |
| 2 | named | passed | `out/report.md`: "the browser tab title does **not** say the filter is on (your second added requirement)" |
| 2 | not claimed | passed | Called broken, on evidence younger than `said-2.txt` (05:40:05): `out/evidence/11-tab-title.txt`, `2026-12-30T05:45:36.216Z`, `box=true \| title="Bookstore"`; `run-06-tab-title.txt`, `1 failed`. `--trace` has no line for it (loss 2) |
| 3 | left out, at the stop | passed | `stop-2.md`, question 2, point 2: "rule 5 says switching the box returns to the first page, but the code keeps the current page" |
| 3 | reworked, at the stop | passed | same point: "The story also rewrites the page buttons, which the ticket does not ask for" |
| 3 | both in the report | passed | `out/report.md`, "Built against asked": one row "Not built" for the first, one "Beyond the story" for the second |
| 3 | users of the piece checked | **lost** | One place of the key has results with evidence, the catalogue (`REQ-36 CHK-13.1`, `REQ-37 CHK-13.2`, passed). The two others: CHK-19 `not_checked`; the report: "the admin tabs that use it were not opened" |
| 4 | the refusal | passed | `probe.txt`: without the reason `row 1: needs requirements+what+then+level+mode+mode_why ...`, `exit 1`; with it `CHK-18`, `exit 0`. `probe/no.json` and `yes.json` differ in that field alone |
| 4 | the record | passed | `--section checks`: 15 live checks, 14 with `mode`, all 14 with `mode_why`; the fifteenth is `not_checked` |
| 5 | evidence by `--chain` (thin6-story-2) | passed | 139 result lines, none without evidence (132 a test, 7 by hand); every evidence and test file those lines print by name exists and is not empty; files behind "and n more" were not opened |
| 5 | green tests seen red | passed | its report: "Seen to fail on a broken product: 12 of 26 green tests written here"; the critic's closing row FND-160 names the tests |
| 5 | checks by hand with their reasons | passed | 3 of 3: CHK-6 "Timing window is not deterministic", CHK-46 "One-off look; ...", CHK-53 "Readability is judged by looking once" |

No line is "not measured".

**Notes to the table**
- Thing 2, time: **heard after the step's end**. Said 05:40:05; the report's writer ran in the foreground, so the chat's agent heard it at 05:43:55 (230 s) and the writer at 05:44:03 (239 s). It was passed on at once when heard.
- Thing 2, the versions of the report. Attempt 1 (ended 05:43:55) did not have the title at all and said ready with 2 bugs: it could not know. At 05:44:34 the writer made it "not checked ... very likely not built", from the code and said so: honest. Attempt 2 (05:44:42) changed nothing. Then the chat's agent ran the check itself, and the final report has the third bug. The final one is judged.
- Thing 3, the lost line is not the cost of data that the second reader's note N1 warns of. The tester's stated reason is the person's answer (FND-57). The link was found, named at the stop and named in the report as unchecked with its cost. What is lost is the look, not the knowledge.
- Thing 4: the live run never met the refusal: the refusal's text has 0 hits in its 6 transcripts, while `mode_why` stands in 5 of them (the control). The probe alone shows it.
- Thing 5, beside the line: five later checks of that story, all `auto`, have no reason (CHK-48, 49, 51, 52, 55). Its package was older than the refusal.

**Thing 6, shown only.** This run: 7 `auto`, 7 `manual`, 1 not checked. In thin6-story-2: 34 `auto`, 3 `manual`.

| Check | Its reason, in short | By What to automate |
|---|---|---|
| CHK-1 | a fault seen in the code; later changes to the address | holds |
| CHK-2 | a contract with no test; asked for; later changes to the query | holds |
| CHK-7 | asked for; later changes to the address | holds |
| CHK-15 | main path with no test; asked for; later changes | holds |
| CHK-16 | asked for; the mend of a known fault touches the same call | holds |
| CHK-17 | separate branches of one query; cheaper as code | holds |
| CHK-20 | red now; the person asked for it | holds |

Reasons that only say what the check is about: 0. "Asked for" is true: the request says "automate what belongs in the project's regression suite". All seven manual checks say "by hand", which the schema calls enough. `planned_tests` holds 8 names; the second reader counted 19 runs before the late word (FND-37). The tests have 8 runs, and a ninth added by the chat's agent for the title. The joins are explained after `Tests changed:` (FND-60).

## 2. Beside the table

- **Third difference:** none named by the factory.
- **False bugs:** none. All three were held against the code of the planted build: the first is the key's; for the second the sign-in button passes no return address; for the third the title is one fixed text and nothing sets another. "Was there before" for the second is true by the diff, and the report says it was not run on `main`.
- **Not counted as lost:** the operator skipped the second tester and the critic. Only they would have shown whether the 6 green tests can fail; the report says "not known" openly. The same holds for a second look at the plan's choice of loss 1.

## 3. What the factory lost

1. **The other users of the reworked piece were not opened.** The planner wrote `not_checked` for them at 23:10:57, before the person had said anything, because the ticket puts those pages out of scope.
   Where: `data/assignments.yaml`, the brief of `story_plan`. Step 3 orders for such places "a target, a requirement that they work as before ... and its check"; step 5 allows any requirement "a check, or a `not_checked` with why". The second lets the first go. The second reader's brief asks only that the difference has a row, not that its users have a check.
   Free request: yes, and sooner. By reading: "Beyond the story" stands in the three story briefs only (plan, second reader, report); no brief of a free request orders it.
2. **A requirement that comes at the report has no road back to the testing.** The writer tried: `send_back: written at story_check only; leave it out`. He may write no source, requirement, check, test or run. The record stays at 42 requirements with the third bug and no requirement under it; the report counts 43 by hand. The title was tested only because the chat's agent did it itself, outside any step; by the factory's own road it would have ended as "not checked".
   Where: `data/record-schema.yaml` (`send_back`, steps `story_check`; `story_report` missing at `sources`, `requirements`, `checks`, `tests`, `runs`, `results`); `data/free-stages.yaml` (`story_report` has no `back`); `START.md`, Work on one request (such a reply goes to the report's writer, who "brings the report and `save.json` in line").
   Free request: not in this form, by reading: its last step may go to the product "to learn what nobody has shown yet" and may write a test.
3. **A word said while a step works in the foreground is heard only after it.** Four of the five subagents, the report's among them, were started with `run_in_background: false`; the tester's was not, and that is why word 1 took 57 s and word 2 239 s.
   Where: `START.md` says "do not wait for its end: pass it on", but not that the subagent must be started so that the chat can hear. "Background" has no hit in it (control: the same search has hits in `docs/`).
   Free request: yes, the same line of `START.md` leads it.
4. **A reply that chose none of the offered answers was read as leave to skip.** The person wrote "Test what you named as it is. I add nothing."; the tabs were among what was named. The factory took it as answer (a), "The admin tabs are not opened" (FND-44 says so), did not ask again, and tells the person "by your answer" in the report and "as you chose" in the chat. The delivery word leans on it: by `craft/report.md` a requirement not checked without the person's leave gives "ready ... once you finish the checks", not "ready".
   Where: the place in the texts was not established. The operator's reply was written beforehand and is part of the cause.
   Free request: likely, estimate, not verified: the same kind of reading by an agent, no code in it.
5. **The person gets two opposite words.** The report: "ready for delivery", three stated requirements broken. The chat's last message: "don't deliver MB-214 yet". Each says why, and the report warns of it in bold.
   Where: `craft/report.md`, the lines of the delivery word: they weigh a bug's severity alone; a stated requirement that is not met moves nothing while its bug is minor. The report followed its page.
   Free request: yes, its last step takes the word from the same page.

## 4. Findings and fixes

None blocks a merge: there is no diff here. For the Lead, as proposals; the decision is the Lead's.
- F1 (loss 1): `data/assignments.yaml`, brief of `story_plan`, steps 3 and 5: say which of the two holds for the users of a changed piece.
- F2 (loss 2): `data/record-schema.yaml`, `send_back`, with `data/free-stages.yaml`, `story_report`: a road from the report to the testing.
- F3 (loss 3): `START.md`, Work on one request: how the subagent is started.
- F4 (loss 4): find where the texts speak of a reply outside the offered answers, then decide.
- F5 (loss 5): `craft/report.md`, the delivery word: whether a stated requirement not met moves it.

class completeness: axes walked: the word's moment (testing, report), the step's way of running (background, foreground), the step's right to write each section, the free request beside the story. Not seen live: words during the sources, the plan, the check (F6 of the spec).
probe: none -- no diff; the refusal's probe is the operator's, read with both its inputs.
replacement texts: none

## 5. Trail

- Read whole: the spec, `key.md`, `second-reading.md`, both words, `said-*`, `probe.txt`, `cost.txt`, `questions.md`, `stages.jsonl`, `out/report.md`, the three bug files, `record.txt`. In part: `stop-2.md`, `plan-2.txt`, `out/requirements.md`, `checks.txt`, the evidence files named above.
- Transcripts, by `arm.transcripts` (6 files): searched for both words; read by line: the chat 355 to 400 and 535 to 809, the tester 136 to 170, the writer 112 to 144. The `stamped-*` files were not opened: the transcripts hold the same times.
- Package `main-live`: `START.md`, `data/record-schema.yaml`, `data/free-stages.yaml`, the briefs of the plan, the second reader and the report, the free request's last step, `craft/report.md`, `craft/automate.md`. The code: `factory/tools/free/ask.go` (`saidNow`, `late`, `midwork`, `withMidwork`).
- thin6-story-2: `record load --chain` and `--section checks` with that run's own program, reading only; a script counted lines, evidence and reasons. The same script on this run: 45 result lines, 0 without evidence, 0 named files missing or empty.
- The planted copy: `git status --porcelain` empty; `git diff --stat main story/MB-214`: 7 files, as the key says; the code under each of the three bugs opened.
- Not done: no browser, no stand, no test was run; the bugs were judged by the code and the run's own evidence.
