# Review of the rework's texts (t-11443CWD, 28.12.2026)

texts 049d499a9..df153d03d: fit_with_fixes -- every ordered text stands; five places still lose a requirement or break its trace, nine more are small
code 500a02b8d..049d499a9: fit -- the patch of the second verdict, line for line
blocking: 0 for the branch; H1 to H5 before the paid pass, the rest in the same round
failure_class: spec (the texts are built as ordered; the gaps are in the orders)

## Findings

Each Old stands once in the place named.

**H1. The planner may leave the values out, and nobody after him has the page to choose them.** `story_plan`, step 5: "Name the classes ... never rows". `test-code` says "The values a test takes come from its check, which chose them by the `test-design` page"; the tester has no `test-design`. Case: the check says "invalid quantities"; the tester takes -1 and a text; 0 and the stored price of 0 are dropped, and the critic finds no value named that is missing.
- Old: "Name the classes of values and the outcomes that matter, never rows or a number of tests: that is the tester's to decide, unless the person or the project sets it."
- New: "Name the classes of values, each with its value and an ordered one with the values at its edges, and the outcomes that matter; how many tests or rows carry them is the tester's to decide, unless the person or the project sets it."

**H2. A requirement of two facts can be split by the planner alone.** The second reader's page asks "does any requirement fold two behaviours into one?" and the critic asks "Is one requirement in truth two?"; neither the reader nor the tester may split. Case: "the total is shown and holds the tax", agreed at the first stop, missed by the planner. The reader asks the person about bookkeeping; or the tester finds the tax wrong and the shown total is called broken (W-898CWD, W-901CWD).
- `story_plan_check`, step 3. Old: "is never changed, ended or made narrower: a doubt about it is a question (step 5)." New: "is never changed, ended or made narrower: a doubt about it is a question (step 5). Only a requirement that joins two facts may be split, when nothing is added or lost; `proves` then says which of the two each expected result proves."
- `story_test`, Part one. Old: "what the person agreed to you change only by their answer." New: "what the person agreed to you change only by their answer, but for one that joins two facts: split it when nothing is added or lost and put `proves` right, so that a fault in one does not break the other."

**H3. A source's statement that no requirement holds is found by the critic and not sent back.** `critic`, the `send_back` sentence names only "the plan or a requirement". Case: the critic opens the source, sees a rule nobody took and no `left out:` names; it becomes a remark in the report, and the tester with a return still open never checks it (W-900CWD; six and six losses).
- Old: "or when something the plan or a requirement asked for is missing and the tester can still make it:"
- New: "or when something the plan or a requirement asked for, or a source states with no requirement and no `left out:` for it, is missing and the tester can still make it:"

**H4. The trace stops where the project's own test holds the requirement.** `story_test`, second bullet, gives "a test of the project holds it already" as a reason for no link. Case: a lower test covers the rounding; `--chain` prints that sentence in place of the test and its assert, and nothing says it was run on this build. `tests.origin` has `existing` for this (W-901CWD).
- Old: "the test and the assert that proves it, or why there is none: no test can, a test of the project holds it already, or one look was enough by the page on automation."
- New: "the test and the assert that proves it, or why there is none: no test can, or one look was enough by the page on automation. Where a test the project already had proves it, link that one, with a `tests` row `existing` and a run of it."

**H5. Two orders on one `join`.** `critic`: a test that "repeats a body" gets `send_back`; three sentences on, a join that "would only save upkeep goes back when something else goes back too". Case: two bodies alike but for the value, nothing else wrong: a merge saves upkeep only, so the repeat stays (W-903CWD, W-906CWD).
- Old: "one that would only save upkeep goes back when something else goes back too."
- New: "one that repeats no body and would only save upkeep goes back when something else goes back too."

**H6. `not proven` has no place in the report's section.** `--chain` says `not proven` also of a fail with no bug (the stand, the test). `story_report`, step 3, lists only `not run`, `unknown`, `not_checked`. Case: a red of the environment: the requirement is not proven in one document and absent from what was not checked in the other.
- Old: "Then each requirement and expected result left `not run`, `unknown` or `not_checked`, with its reason;"
- New: "Then each requirement that print calls `not proven` or `not checked`, each expected result left `not run`, `unknown` or failed for a cause that is no bug, and each `not_checked`, with its reason;"

**H7. The page and the row disagree on an assumption nobody confirmed.** `report`: such a result "is listed under not proven, never under proven"; the row: the same word as in the print, which is `holds`. Case: the tester adds a requirement on an assumption with nobody to ask; it is counted as holding, and nothing says it is unconfirmed.
- `story_report`, step 3. Old: "one that rests on an assumption is called so."
- New: "one that rests on an assumption is called so; where the person agreed to it at no stop (added later, a stop lifted, nobody to ask) it keeps that word and that count and stands under not proven too, with the reason that nobody confirmed the assumption."

**H8. The planner is no longer told who asks for a place to write.** Step 6 lost its question, and the end of his brief says that where changes are not allowed the patch stays under the work folder. Case: he names `results/` for the autotests; the second reader sees no place in the repository and asks nothing.
- `story_plan`, step 6. Old: "else the project's own practice, else `%(task)s/results/`." New: "else the project's own practice, else `%(task)s/results/`. Where nobody has allowed writing there yet, name the place all the same: the second reader asks for it."

**H9. The second reader asks what was put off, and asks one who lifted the stop.** Step 5 spares only what "is answered above", and says "they answer it beside the plan" when there may be no plan to see. Case one: "no decision yet" at the first stop comes back at the second. Case two: the person wants no stop, and waits on doubts the work could go on without.
- Old: "What is answered above is not asked again."
- New: "What is answered or left undecided above is not asked again. When their standing word lifts the stop after this step, ask only what the plan cannot stand without; the rest stays `Open question:` rows for the critic at the end."

**H10. A change announced and not made.** The row `Plan changed:` is written before the change. Case: a cut between the two; the closing critic asks only whether the reason holds, and it does.
- `story_plan_check`, first paragraph. Old: "was cut or the person has replied: go on from there." New: "was cut or the person has replied: see that each change they announce was made, and go on from there."
- `critic`, question 4. Old: "does the reason of each hold, and is what was ended" New: "was each made, does its reason hold, and is what was ended"

**H11. A person who names `qa-story` where it was never placed goes free.** `START.md`: only "where the harness has no commands". Case: an installation updated without the third command (W-893CWD: the person chooses).
- Old: "or, where the harness has no commands, named it;" New: "or, where that command is not set up (a harness with no commands among such cases), named it;"

**H12. `red-analysis` against `blocked`.** The page: a check that cannot answer "is listed, with no run and no draft"; the step: its test is written and falls, and the record takes `blocked` only with a run or evidence. Case: the tester keeps to the page, the write is refused, he records `not run`, and the report loses the block (W-902CWD).
- Old: "is listed, with no run and no draft." New: "is listed, with no draft; its record is the run, or the look, that stopped at the defect."

**H13. The self-checks still count another class as surplus.** The bodies and the critic's criterion spare it, the questions do not (W-907CWD). Case: -1, 0 and a text red by one cause: "adds nothing" is answered yes twice.
- `test-code`. Old: "Is there a test, a parameter row counted as one, that adds nothing:" New: "Is there a test, or a parameter row whose value is of a class already tried, that adds nothing:"
- `automate`. Old: "Does each test, a parameter row counted as one, assert something" New: "Does each test, a parameter row counted as one unless its value is of another class, assert something"

**H14. `docs/story.md`** does not tell the new gate. Old: "a checker must record findings;" New: "the second reader of the plan and each checker must record findings;"

## Edges

- **K1: holds.** By script, over the quoted new texts it could cut out of the spec (98): 97 are in the files word for word, and T3.3 is there with T7.4 set inside it, as ordered; the T12.1 block is in its row but for the Lead's clause. None missing or doubled.
- **K2: fit_with_fixes.** 893 H11; 894, 899, 904, 905, 909 to 911, 913 met; 895, 900 H3; 898, 901 H2, H4; 902 H12; 903, 906 H5; 907 H13. 896, 908, 912 and 914 ask no text.
- **K3: fit_with_fixes:** H1, H2, H5, H7, H8.
- **K4: fit_with_fixes:** H9, H10. The Lead's clause is right: step 5 asks doubts, and the closing paragraph no longer sends them to the end. With no way to ask, the step says what to do.
- **K5: fit_with_fixes:** H1, H12, H13. -1, 0 and a text are parameters of one test in every body read; no text brings a test per value back.
- **K6: fit_with_fixes:** H4, H6, H7. Writers and readers of `blocked`, `blocked_by`, `assumption`, `proves` exist.
- **K7: fit_with_fixes:** H11. `--flow story` stands in the story's own command, `START.md` and documents only; another name is covered.
- **K8: fit.** The clause in `part_answer` binds story steps only; `part_safety` leaves a way without the person's word; the pages ask for no field a free request lacks.
- **K9: fit.** The changed lines equal the patch of G1 to G3 (diff: same, 45 lines); its commit carries the `docs:` line.
- **K10: fit.** One cut without loss, `story_plan_check`, step 1: "; say so at the end" (step 6 asks it). The critic's question 2 repeats its pages, but there it decides `join` or `keep`: leave it.
- **K11: fit_with_fixes:** H14. `project differs:`, `free agent:` and harness are answered in the spec and hold but for H11; the generated tables are fresh.

## Seam and class notes

- class completeness: surface "an order one role gets and the next cannot follow or see", walked over planner, second reader, tester, critic, report, each against its core pages; neighbours: the four pages against each other
- Q1, Q2: fit but for H1 to H13; Q3 seams: additive; Q4: above
- tests (Q5): fit -- the walk holds the new step and that `Plan changed:` is not shown; no row to cut
- DUPLICATION AND CONSISTENCY (Q6): none found: grepped the four old phrases of the pages, `five steps`, `stops.story_plan`; no hit left
- CODE QUALITY (Q7): none found; Q8: whitespace check clean; Q9: none raised; Q11: fit
- one road (Q12): fit -- no product, language or runner in the added texts
- Q10, VARIETY: no unknown value stops a stage
- otherwise: tried: command not set up (H11), "no decision yet" (H9), a red of the stand (H6), a cut (H10)
- exclusions that stay: none

## Spot-checks

- Run by me: `tools/rows`, `knowledge`, `pages_check`, `record`; `tools/free` for the walk and the lifted stop: ok. staticcheck: 0 findings.
- CI 52366781797 on df153d03d: 16 jobs success, `all-green` still queued when read.
- Probe, `mutate_once.py --root` on a clean clone, control green: the lines `not checked` dropped under blocked: `outcome: killed`; dropped in the last block: `outcome: killed`.

replacement texts: H1 to H14 re-read in place by reading; not run: all of them. Traced by reading: H2 (requirement revised, one added, `proves` revised, `then` untouched: `tied` accepts, results stay); H4 (the gate `links` takes an existing test).

## Trail

Read whole: the brief, three parts, both earlier verdicts, the diff, the printed rows, `trace.go`, `story_gate.go`, `stop.go`, `back.go`, the schema, the pages `check-selection`, `test-case`, `automate`. In part: `ask.go`, `fields.go`, `test-code`, `test-design`, `red-analysis`, `levels`, `requirements`, `report`, `questions-to-person`, `RULES.md`, `docs/story.md`, owner's words 893 to 914, the recon file. Not opened: the light-factory spec, the seeds, `docs/knowledge.md` beyond its diff. Scratch: `t-11443CWD-1`.
