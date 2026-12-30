# Plan gate: the story after the fifth pass, plan v1 (t-11548CWD, 29.12.2026)

Read: `forge/specs/20261229-story-after-pass-5-plan.md` against the branch `w/story-road` at 9d1f75236. The count of tests under point 1 is another critic's. "Blocks" means: before the designer starts. Every estimate below is mine, not verified by a run.

## Verdict lines

- 1 fewer tests: blocker -- rules 1 and 2 answer the same case two ways, and one reading loses a seeded bug
- 2 nothing lost in silence: fit_with_fixes -- all five causes K1 to K5 are met; the reading has no bound and no fixed form
- 3 the mend goes back to the critic: fit_with_fixes -- the last mend is still read by nobody, and the critic is not told what changed
- 4 questions and confirmations: blocker -- its second bullet contradicts W-894CWD and names a word that does not say it
- 5 two checks at once: blocker -- as written the record takes both checkers for one; not worth building in this round
- 6 time without losing checks: fit_with_fixes -- "once, at the end" names no end, and the plan has four
- 7 numbers counted by a program: blocker -- it asks for a row the report step may not write, and would return a right report
- 8 links without line numbers: blocker -- a check for the test's title in the file fails on every parameterised test
- 9 a folder of its own: fit_with_fixes -- the folder's name in the brief is nearly all of it; no clean-up by code
- 10 the plain request: fit_with_fixes -- it mends 6 of 14 and leaves her question open
- order of work: blocker -- its success line cannot be met by the plan, and time, the thing she asked for, is not in it
- one road (Q12): fit_with_fixes -- 3, 5, 8 and 9 have twins in the free request that the plan does not name
- project differs / free agent: blocker -- the plan answers neither for any point; points 1 and 8 fix a form a project may lack
- otherwise: fit_with_fixes -- cases tried are in the table below
- architecture (Q10), VARIETY: blocker -- 7 and 8 return work on a value the code does not know; 1 to 6, 9, 10 stop nothing
- duplication (Q6): fit_with_fixes -- 7 repeats counts that already exist

failure_class: spec.

## Findings

**1. Fewer tests.**
- F1, blocks (plan, point 1, rules 1 and 2). Rule 1 gives the screen one test "that a refusal is shown". Rule 2 gives each button with its own code all its failures. The three Add buttons have their own error code (tests-needed, B2). Input: the one screen test stands on the catalogue card. Output: the vanishing refusal on the book page (seed S-D3, red in C16 and in one row of C22) has no test. It also contradicts W-899CWD. Mend, one sentence: "One screen test is enough only where the code or a look shows that the places share what displays the refusal; else each place shows it once, as a step of that place's own test."
- F2, blocks. "At the API level" is fixed. A project with no reachable API (desktop, mobile, a closed service) gets no home for the rule. Say "at the lowest level this project can reach", as the page `automate` does.
- F3, fix before merge. Principle P17: the case says what, the automator decides how. The text of `story_plan` says the number of tests "is the tester's to decide". The plan moves that to the planner. Keep the list as a proposal: the tester may join further without asking, and gives a reason only for one more.
- F4, fix before merge. "Texts" is not true for rule 5: no record section holds a planned test and the stop prints only `checks`. Least: one shown text field in `checks` of `record-schema.yaml`. That is data; the schema reader is generic.
- F5, fix before merge. A test that holds several faults is red as a whole while one stands, so a green main path hides behind a minor bug. Say: the assert of a known fault does not stop the test, stands after the main path, and names its bug in its message. Where the framework has no such assert, the value stays a parameter row.

**2. Lost requirements.**
- F6, fix before merge. "Each source, line by line" has no bound: a wiki or a 300-page specification eats the step. Say "each statement about the scope", and name what was not reread.
- F7, fix before merge. The same kind of text failed once: story-1's plan critic had all four lines on the screen. Give the row a form that shows it: a `findings` row per source, `about` its SRC id, saying what was compared and what was missing. A source out of reach at the second reading is a row too. No code now; the last critic sees a missing row.

**3. The critic reads the mend.**
- F8, fix before merge. After the second return nobody reads, so "nobody will read your mend" is still true there. Keep the limit, keep that sentence for the second return, and let the report name what was mended and unread. This differs from the forge, where the verdict must be fit: tell the owner.
- F9, fix before merge. The critic gets a fresh worker (`next.go::door`) and cannot see what changed. The brief must list the returned ids, their `answers` rows, and the rows the tester wrote since `check_return`. `back.go::checkReturn` and `run.go::afterGate` allow one return and jump past the checkers; both change.
- F10, fix before merge. "Tests written after the answers are read too" fits answers given before the report. After it, this would be a third reading and a second report. There the report step looks at the evidence, as `part_final_again` does today, and says so.
- Second-tester findings need a look at the product, and the critic does not test. He reads the new evidence only; say it.

**4. Questions and confirmations.**
- F11, blocks. W-943CWD is her "yes" to "all questions before the report". The second bullet rests on finding 1, and contradicts W-894CWD ("yes" to showing the corrected list once more, also after a go on). It needs her word. It also errs the unsafe way: an answer misread goes on unseen.
- What needs no word: story-2's 27 rows changed only the mark of their source. Code can compare: a row whose `text` is unchanged is not shown again (`stop.go::stands` and `stopShown`, about 10 lines). A new row may name the one it replaces (finding 2).
- F12, blocks. The critic already asks before the return, and both stories still asked afterwards: five and seven questions (`questions.md`; which of them were born in the mend was not traced). Fix the order: check, questions, return, mend, the critic's rereading with the questions left, report. Exceptions to name: sending out, "keep or undo", and answers that come after the report; that road (`part_answer_list`) must stay.

**5. Two checks at once.** How a step with checkers is handed out now: `run.go::stageGroups` hands group k+1 only after group k's gate row, and `state.go::inFlight` knows one step in flight, the last `stage_start`.
- F13, blocks. Input: both briefs out. `ask.go::askingStage` answers "the critic" to both, so `StepOf` signs the second tester's rows as the critic's; his gate then finds no findings and no account. If one asks the person, the whole request waits. If one is cut, `handCut` hands out only the last.
- Two losses the plan does not name: the critic asks the second tester's open questions in his one message, and side by side they do not exist yet; the same for his findings.
- Least change: the row says `together`; one `stage_start` names both; each checker gets his pages in one part, so no replies between; `record add`, `load --open` and `ask` take `--checker`; `next` gates both, returns or re-hands only the one that failed, and waits when either asked; the critic's questions move to his rereading (point 3). About 60 to 100 lines in the leader the free request shares.
- The saving: 405 of 4620 s and 522 of 8429 s, 9 and 6 percent, no money, less when they queue for a common stand. With one account or one device it is nothing.
- **Advice: not now.** Points 1, 4 and 6 save more with less. If built later, build it for the free request too: its two checkers took 1476 and 1836 s one after another. The owner agreed on a condition, so the Lead tells her why it waits. The table on parallel rules stays useful for the page on data.

**6. Time.**
- F14, fix before merge. The ends are: testing, the mend, the second mend, the answers. Say: "the whole set runs once, after the last change before the report; until then the new and changed tests, and those that use a changed shared part." The report step ran tests for 113 and 283 s in story-2: say it runs none.
- F15, fix before merge. The 30 seconds are the factory's own number: the planner put them into its question and the operator agreed. Say it to the owner, who asked. The rule: a time no source names is an assumption, and the shortest that shows the thing.

**7. Numbers.** The four mismatches are of four kinds:

| mismatch | what it is | mend |
|---|---|---|
| 20 against 23 added | the count by hand | code prints it; name the list it is counted from (story-2: 23 by the second list, 63 by the first) |
| 29 against 28 bugs | a bug found by the report step | the gate checks record to `save.json`, not back: add the reverse |
| 46 against 48 hold | a judgment, said openly | none; no return |
| 1 against 0 open | the factory's own rule: a question left undecided is no entry of `questions_open` | none; a comparison would return a right report |

- F16, blocks. The report step may not write `bugs` (`record-schema.yaml`: `story_test` alone). The demand has no door until the data row allows it.
- F17, fix before merge. The record holds no outcome per test, so code cannot count tests from it; `gates.go` already holds the counts of `save.json` against its own lists. Counts of requirements exist in `trace.go::Chain`. New code: the reverse check and one number, about 25 lines. The prose of the report is never parsed.

**8. Links.**
- F18, blocks. In story-1 titles read `product page rejects quantity "${value}"`: the runner's name is not in the file. The same for test classes with display names, scenario tables, tests kept in a tool. A gate that asks for the title returns good work.
- Least: the `assert` field says "words copied from the assert, and the value"; two tests with one title are told apart by the file and the group's title. Code, if any (about 15 lines), looks for those words in the test's files and only prints what it did not find, never as a return; a renamed test then shows as a line to the critic. The row 12 judge found that the title already leads the reader there, so the text comes first.
- The twin: `craft/test-code.md`, How checked ("file and line"), read by the free request.

**9. The folder.** The text that failed did not name a place: "a file in a shared temporary folder gets a name nobody else has". It allows the shared folder. So this is not the same text again. D-173SKE does not speak of code; the Architect's file does: "the request's own folder ... set by the leader".
- Needed: one sentence in `part_safety` with the path, `%(task)s/tmp/`, for scripts, outputs, browser profiles, by the tool's own setting; and the slot, since `run.go::brief` renders that part with none. A few lines. Code can enforce nothing: it starts none of the processes.
- F19, fix before merge: drop the clean-up by code. Input: evidence or a report names a file there, or a stopped request is resumed. Output: the proof is gone. The performer removes his own.

**10. The plain request.** F20, fix before merge. She asked why the request gathers so few requirements. Six had a green test and no line; eight more, by this plan, stay unnamed. Answer her: the free road has no step that collects requirements. Put the line in the text of `free_final`, not on the page `report`, which the story also reads.

**Order of work.**
- F21, blocks. The ceiling is five times the free run. The ten together, by the stages' prices:

| | story-1, times the free run | story-2, times the free run |
|---|---|---|
| the fifth pass | 6.71 | 10.24 |
| point 1 (20 to 30 percent of testing and mends) | -0.51 to -0.81 | -1.07 to -1.58 |
| points 4 and 6 | -0.41 to -0.66 | -0.46 to -0.81 |
| point 2 | +0.10 to +0.20 | +0.10 to +0.20 |
| point 3, one rereading; with a second return | +0.25; +1.42 | +0.31; +1.78 |
| sum | 5.6 to 7.4 | 8.2 to 10.7 |

  Both stay over, and story-2 may meet the price stop again (L-736CWD is open). W-914CWD and the word quoted in L-731CWD ("the price is normal ... but it takes too long") let the price wait. So: take the price out of the success line, or name the cut; put in a time.
- F22, fix before merge. One pass of two stories does not show "nothing lost": they differ 1.5 times from each other. Call it a direction.
- F23, fix before merge. Step A lands texts that need B: rule 5 of point 1 needs its field, "ask before the report" needs the rereading. Move the schema rows into A.
- F24, fix before merge. Before the paid run: the answer files for W-945CWD to W-949CWD. The plan does not name them.

## What the plan does not hold, of the README's findings 1 to 16

- 7: the second "keep or undo", for the factory's own evidence. It costs a stop and left story-2 unclosed.
- 8: the try to read the product's public repository.
- 9: `requirements.md` behind the record; the report must print it last.
- 11: a requirement weaker than her word; how clear a message must be.
- 13: check numbers in what a person reads (137 times).
- 15: the free book (W-909CWD) and the switched-off account.
- 16: eight bugs of the request with no test.
- 5, in part: a row of the record that contradicts a bug.

Each needs a point, or a line in "consciously not done" with its reason.

## Seam and class notes

class completeness: axes walked -- one step or two in flight; answer before, during and after the report; first and second return; title unique, repeated, generated, renamed; project with no API, browser, accounts, network, one device; harness with no subagent (one agent does both checkers, so point 5 gives nothing there). Neighbours: `free_check`, `free_final`, `part_safety`, `test-code`, `docs/story.md` (three sentences on the one return become false with point 3).

Otherwise, the case tried: a server rule with no API (F2); a source too large (F6); a second refusal (F8); a late answer (F12); one checker cut (F13); a title not in the file (F18); a cited temporary file (F19).

Test volume: no `test:` table in the plan; nothing to count. Base: 9d1f75236 is the head of the branch, not main.

replacement texts: F1, F14 re-read; not re-read: none.

## Spot-checks

- 405 and 522 s: the shorter checker of each story in `time-thin5-story-1.txt` and `-2.txt`. Reproduced.
- Prices: `brief-cost.txt` by stage; story-1's report and answer round [private] and [private].
- "The gate does not check back": `story_gate.go::askSixResults` walks live bugs into `defects` only; the same search shows the forward check as control.
- Not checked: the old factory's rows and the outside pages of the plan's tables.

## Trail

Whole: the plan, the README, the lost-requirements and tests-needed files, the frame plan, both PRINCIPLES, RULES, ROLES, `assignments.yaml`, `free-stages.yaml`, `next.go`, `back.go`, `flow.go`, `stop.go`, `trace.go`, `docs/story.md`. In part: `run.go`, `ask.go`, `story_gate.go`, `ceiling.go`, `record-schema.yaml`, `edit.go`, rows 8 to 10, row 12, `questions.md`, `checks.txt`, the pages `automate`, `test-code`, `test-data`; the words by script from `owner-words.yaml` (`words.py` without a verb prints none). Nothing was run on a stand.

probe: none -- a plan gate, no new behaviour.
