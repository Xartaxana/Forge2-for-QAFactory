# Plan gate: the rework of the story (t-11419CWD, 28.12.2026)

spec 20261228-story-rework (three parts): blocker -- five places go against the owner's words or give a requirement a false word; all are mended by the texts below, the design and the node cut stand
failure_class: spec
probe: none -- plan gate, no built behaviour

Judged against the brief with its sixth section (W-913CWD, W-914CWD). Branch w/story-road, d90cc67d7. "Blocks" means: before a builder starts.

## Findings

**1. Blocks. The changes of the plan's critic are shown (W-913CWD).** Case: the critic changes nine rows; the person gets nine `Plan changed:` lines beside the plan. What hangs on it, what is lost and the texts: section "The sixth section" below.

**2. Blocks. An undecided question is asked twice and the report is made twice (TF2, W-911CWD).** `story_report` puts every unsettled `Open question:` row into `questions_open`; `ask.go::openList` asks that list whenever it is not empty; any reply goes to the tester and the report again (`takerOf`, `reopened`). Case: before the report the person says "no decision yet" to one question of five (story-2 ended with one open): the same question comes back with the report, and the round F2 was to save is paid. Fix:
- `story_report`, step 5, add after "none that a source or a reply settles.": " A question put to the person before the report, which they left undecided or went on without, is no entry: it stands in the report and in the list of questions as open, with what waits for it. One that nobody was asked, for nobody could be, is an entry."
- TF2, old "ask them all as one question, numbered, each with its answers," new "ask them all as one question, once, numbered, each with its answers, but for those already answered or left undecided above,".
- Price of the fix: such a question is missing from the open questions that `status` and the dashboard read from `save.json`; it stands in the two files.

**3. Blocks. The word of a requirement in C3.3 is wrong in two mixes (K4).**
- A failed result whose red is the test's, the data's or the environment's stays `failed` until its cause is gone (moment `first_bug`), so the requirement reads `broken` with no bug: a fault of another thing.
- A requirement with one check that holds and a second row `not_checked` reads `holds`.

Fix, C3.3: "The word, first that fits: no expected result proves it -> `not checked` with the `not_checked` text; one failed whose `reds` name a live bug -> `broken`; one blocked -> `blocked`; one failed with no such bug, not run, unknown or with no result, or a `not_checked` row beside its results -> `not proven`, with the red's cause or the why; else `holds`." Also "from: ..." and "assumption: ..." are both printed when a requirement has both; "N are assumptions" counts the rows with `assumption`. Two rows more in R3's table test: a red of the environment; `not_checked` beside a pass.

**4. Blocks. A requirement that rests on an assumption gets no test (W-901CWD, W-902CWD).** D3.1 and T3.3 make such requirements full ones, but the pages of the planner, the plan's critic and the tester forbid their test: `automate`, "An expectation that rests on common logic or an assumption is not a reason to write a test"; `check-selection`, "a reason to look and ask, never to write a test". Case: the tester obeys the page and links it with `why`; the trace stops before the assert. The pages stay (they serve the free request). Fix, R2:
- `story_plan`, step 5, after T3.2's text: " A requirement that rests on an assumption gets its check like any other: the person was shown it, marked so, and a page that keeps a test back until they answer speaks of what they were not shown."
- `story_test`, second bullet, after T6.9's text: " A requirement on an assumption the person was shown gets its test like any other; for one you add yourself, write an `Open question:` row beside its case, and its test too when nobody can be asked."
- T12.1, step 2, one more line: "- Does a requirement on an assumption have its check like any other? The person was shown it."

**5. Blocks. T2.4 lets the planner change or end what the person agreed to, with a note.** Same word as 1; text below.

**6. Fix before merge. T3.4 contradicts the page the tester and, by T11.5, the critic judge by.** `test-case`: a case "covers several checks only where the project groups its cases that way". Case: the tester joins two checks in one case, the critic returns it. Fix, T3.4: " A case is one `cases` row with its name. Requirements proved by the same steps are one check, and so one case." This still gives the owner's "one case may check several".

**7. Fix before merge. The chain of blockers may never end (C5.2, K5).** `blocked_by` can name the result's own expected result, or two can name each other; section 1 names the case, C5.2 and its tests do not. A plain walk loops and `next` hangs. Fix, C5.2 add: "The walk keeps the ids it has seen: a loop has no failed one behind it and is given back." R3's gate test gains: blocked by itself, two by each other, blocked by a blocked with a failed one behind (quiet).

**8. Fix before merge. A fail that was in truth never reached cannot be corrected.** Moment `first_bug`: "A failed one goes only when its cause is known, not the product's and gone"; so an expected result first written `failed`, then understood as behind another bug, stays failed. Fix, `first_bug`, after "the cause stands in `reds`.": " One that was never reached is corrected to `blocked`, with what stopped it." Node R2.

**9. Fix before merge. T3.6 against the language and project of the report (K12).** The print has English words ("holds", "by hand"), "whole ... you change none"; `part_language` lets the person ask for another language. Fix, T3.6, old "and you change none;" new "and you change none; in another language each fixed word of it gets one word, always the same;".

**10. Fix before merge. The tester's own changes of requirements are told nowhere.** The table of item 2 says "the tester's stand in the report"; no text makes it so. Fix, T3.3, at its end: " A requirement you add is named in a `findings` row with why; what the person agreed to you change only by their answer." `story_report`, step 3, after the sentence on the repair: " Requirements added after the first stop are named as such."

**11. Fix before merge. Pages that become false by TF2.** `START.md`, second bullet, old "The questions that held nothing up come once, as one list, with the finished answer;" new "The questions that held nothing up come once, as one list, with the finished answer (in a story, most of them come in one message at the end of the check, before the report);". Node R1.

**12. Fix before merge. The shape of `proves` is easy to miss.** A nested list, the natural form in JSON, is refused with "an empty text; say it". `says`: add "a list of texts: [\"REQ-3, REQ-7\", \"REQ-3\"]".

**13. Fix before merge. The price counts one saving twice (K9).** F2 takes the whole last round ([private], [private]) as saved. By `brief-cost.txt` it is the tester's turn ([private], [private]) and the second report ([private], [private]). New bugs and changed tests are still made, now in the return. Sure is about [private]; the rest is not known. The critic of the plan at 0.4 stands under the cheapest fresh step measured ([private]) and leaves out the leading agent's share ([private] to [private] a story). My estimate, not verified: F2 -1.1 to -0.4; item 12 0.55 to 1.0; together about -0.2 to +2.0, over five times. No reason to cut a step (W-914CWD); correct the table.

## The sixth section: what hangs on the rows being shown

Places: part one, item 2's table (last row), T2.4, section 6 "A requirement changed at the plan step is shown through `findings`"; part three, the table of section 1 (rows independence, what the person sees, where it breaks), the Ruling, `RULE` in Direction of error, D12.1 `stop`, T12.1 steps 3, 5 and 6, T12.3, T12.4, T12.5 (`docs/story.md`), section 3 (rows: whole, empty, cut, lifted, adds a requirement; "What the stop's change list sees"); the walk's test.

What would be lost with `findings` off the stop, and where it goes:

| lost | goes to |
|---|---|
| `Open question:` rows, which the person read at the second stop until now (fourth pass: FND-12, FND-14) | the critic asks them beside the stop, step 5 |
| that the plan had no second reading | the gate's line under "Still open" stays; T12.3 explains it |
| a cut after some rows, a wrong change by the critic: nobody saw it, and A1 rested on the person seeing it | the critic at the end, TP2 |
| a check ended or made narrower | `not_checked` with why, which the stop shows |
| planner's rows on a change not read or not covered | the report, as remarks; a question when it changes the plan |

A1 still stands: a return to the planner would have no more readers, and the last critic now reads the changes.

Texts to stand:
- **D12.1**: `"stop":["checks","assumptions","added_pages","delivery"]`. `asks` stays, `filled:findings` with it.
- **T2.4**: " What the person agreed to in the requirements you do not change or end. You may split one that joins two facts, when nothing is added or lost. Any other change, and what you would add, is one `findings` row that begins `Open question:`: what stands, what you propose, why. Plan by what stands; what you add from a source is planned at once."
- **T12.1 step 3**, from "What the person said" to its end: "What the person said or agreed to, a requirement among it, is never changed, ended or made narrower: a doubt about it is a question (step 5). A check you end leaves its requirement another check as strong, or a `not_checked` with why. Before each change write one `findings` row that begins `Plan changed:` and says what stood there, what stands now and why; it is for the later steps, and the person is not shown it. Where your page has you keep a field you disagree with and say so, here you change it."
- **T12.1 step 5**, before the present text: "Take the live `findings` rows that begin `Open question:` whose answer could change the plan, and your own doubts of step 3. When the end of this brief tells how to ask the person, ask them all as one question, once, numbered, each with the answers you foresee, though your work could go on without it: they answer it beside the plan. What is answered above is not asked again. With none, ask nothing. With no way to ask, a doubt stays an `Open question:` row and the plan goes by what stands." The question about a place stays a question of its own.
- **T12.3** new: "Is this the right set of checks? A second reader who did not write the plan has held it against the sources, unless a line under \"Still open\" says that nothing is recorded in findings. Below is".
- **T12.4**: its first sentence goes; the rename of the key stays.
- **TP2**, add: " The rows that begin `Plan changed:` were shown to nobody: does the reason of each hold, and is what was ended or narrowed still checked? With no row that begins `The plan was read a second time:`, write a finding that the second reading has no end."
- **T12.5** `docs/story.md`, in place of "At the second stop you also see ...": "Your words at the second stop go to that reader. What the reader changed is kept in the record and not shown; a doubt about something you agreed to comes to you as a question."
- Section 3, "cut after some rows": the last critic names it, not the stop.
- **Walk test**: the critic of the plan writes a row `Plan changed: ...`; the print of the second stop does not hold it. The numbering FND-3 to FND-4 stands.

## Seam and class notes

class completeness: axes walked: every mix of result words; blocker chains; stops by live, night, lifted, `without`, cut, old request; three classes under one cause; other language, no tests, cases only, no commands. Neighbours: the free request's four pages.

- DUPLICATION AND CONSISTENCY (Q6): fit -- `tied`, `proven`, `Chain` reuse `Current`, `Outcomes`, `ByExpected`; none second. Contradictions: 4, 6, 8, 11.
- CODE QUALITY (Q7): fit -- `Chain` at 46 lines is near the bound; the word goes into a function of its own.
- One road (Q12): fit -- no product, language or runner in the added texts.
- project differs / free agent / harness: fit -- answered; fix 9 for the language.
- otherwise: fit_with_fixes -- tried: a red of no known cause (3), a loop (7), "no decision yet" (2), an unread project store (lifts nothing), a harness with no commands (`qa-story:`).
- VARIETY (Q10): fit -- no unknown value stops a stage once 7 is in.
- exclusions that stay: none named, none found.
- test volume: R3 about 155 code lines and three table tests; R2 +10; carried. No row to cut.

## K1 to K12

- **K1** fit_with_fixes. 893: T1.1 to T1.8. 894: T2.1 to T2.3; T2.4 by fix. 895: T4.2, T5. 896: no merge. 898, 901: item 3, fixes 3, 4. 899: T6.6, T6.9. 900: T4.1 to T4.4. 902: item 5, fix 4. 903, 905, 907: T6.1 to T6.3, T6.10. 904: item 7. 906: item 11. 908: section 4. 909: T7.3. 910: item 12. 911: fix 2. 912: the order after the build, the Lead's. 913: fix 1. W-897CWD does not exist in the store.
- **K2** fit. 55 Old/New pairs and 40 anchors searched by script: each stands once in the file or row named; two (T5.5, TF2) stand in other rows too, the spec names the row. T2.1 is for all three `part_stop` rows. No two rulings take one sentence.
- **K3** fit_with_fixes: 12. A replaced requirement passes through `Current`; an ended one is named by `refs`; an old check is asked when revised. A refusal costs one more call, nothing is written.
- **K4** fix 3. **K5** fixes 7, 8; `Outcomes`, `askReds`, `askLinks`, `save.json` hold as they are.
- **K6** fixes 4, 6, 8, 9. **K7** fit: -1, 0 and a text stay three parameters of one test in every text read.
- **K8** fit: the free request gets the four pages, T9.1 and a clause in `part_answer`; more classes cost it a little; nothing worse.
- **K9** fix 13. **K10** fit_with_fixes: 1, 2. By the code: the hand-out, the gate's one return, the stop, the correction, a lifted stop, night and an old request waiting at the planner's stop all go through.
- **K11** fit_with_fixes: owns are disjoint once R3 has landed; R1's block Commands needs R3, R2's tables are made anew by `forge/tools/product_docs.py`, name it in R2. **K12** fix 9; else fit.

## Spot-checks

- Part three's claim "no code": the step, its assignment, stop, schema and key put into a copy, three packages run: red only `TestShippedStoryWalk` ("no question 4 was asked") and `TestStopLiftedByTheirWord`, the two the spec names; `rows`, `knowledge` green. The copy held D12.1 with `findings`.
- "By name `story_plan` stands in tests alone": search over `factory/**/*.go`: 6 test files, no other. Control: the same search finds them.

## Trail

Read whole: the three parts, brief, recon file, schema, stages, `record/*.go` but tests, `story_gate.go`, `stop.go`, `back.go`, `flow.go`, `run.go`, `next.go`, `record_cli.go`, the story's rows, `check-selection`, the walk test. In part: `ask.go`, `test-code`, `test-design`, `automate`, `red-analysis`, `test-case`, `START.md`, `docs/story.md`, rows 8 to 10. The changed rows were read as old text with the new laid beside it, not printed as one text; only the T12.1 row was assembled by script.
Not opened: the light-factory spec, the lost-requirements and tests-needed files, `levels`, `RULES.md`, `readers.txt` against each reader, the CI. C3.1 to C5.2 were judged by reading; no code of them was tried.

replacement texts: 1 to 12 and the sixth section re-read in place against the neighbouring sentences; not re-read by a run: all of them
