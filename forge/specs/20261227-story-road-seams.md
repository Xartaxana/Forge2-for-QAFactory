# Story on the request's road: the seams between the parts of the spec (27.12.2026)

The Lead's rulings for step 5 of L-698CWD. The intent is `forge/specs/20261227-story-on-request-road-plan.md` (v4, accepted by the owner); this file rules only what two parts share. A part that finds a ruling wrong returns a fork, it does not write round it.

other-vendor: owed once on the whole spec, at the commit our plan critic reads (`.claude/skills/other-vendor/SKILL.md`, place 1). Budget: 4 sessions, A, B, C with M, and one for the seams between them; the ceiling is six.

other-vendor, place 2 (the piece, after its last node was accepted on 27.12.2026): on the diff of `w/story-road` against `main`, the pull request that waits for the fourth pass. Budget: 4 sessions, one at a time: (1) the walk, `factory/tools/free` with part A; (2) the record, `factory/tools/record`, `factory/cmd`, the story's gate and the schema with part B; (3) the texts of the story's steps with part C; (4) what changes for a project that never starts a story, with the pages. Verdict: `forge/specs/reviews/20261227-story-road-other-vendor-review.md`.

## S0. The parts

| part | file | what it holds | drafted |
|---|---|---|---|
| D | `forge/specs/20261227-free-request-defects-brief.md` | the open defects of the free request (L-689YTF, L-691YTF), closed first: the story inherits this code | the Lead; built now, no wait for A to C |
| A | `forge/specs/20261227-story-road-part-A.md` | the road: the route's rows and their reader, the start, the walk of five steps, the feeding of pages, the stops, the return after the check, the modes, the story's own results at the keep-or-undo question (L-693CWD) | designer, in parallel with B |
| B | `forge/specs/20261227-story-road-part-B.md` | the story record: what is taken from `w/story-flow`, its sections and fields, the links by expected result and assert, the exit gate of each step | designer, in parallel with A |
| C | `forge/specs/20261227-story-road-part-C.md` | the five briefs and the critic's questions, the core pages of each step and their moments, the six results, the price table | designer, after the drafts of A and B |
| M | `forge/specs/20261227-story-road-part-M.md` | the measuring files of the fourth pass, cut from C by the Lead | with C |

The texts of `forge/BOOT.md` and `forge/FACTORY.md` are no part of this spec: a separate step with its own critic, after the spec is accepted.

## S1. Writers (one a file)

- A: `factory/data/free-stages.yaml`, `factory/tools/rows/free_stages.go`, `factory/tools/free/{free,next,run,brief,feed,ask,changes,ceiling,state,save,entry}.go`, one new file for the story's walk, `factory/START.md`.
- B: `factory/tools/record/*` (new in main), `factory/data/record-schema.yaml` (new in main), its reader in `factory/tools/rows/`, `factory/cmd/factory/{main,record_cli}.go`, `factory/data/gate-rules.yaml`, `factory/tools/free/gates.go` and one new file for the story's gate.
- C: `factory/data/assignments.yaml` and its golden, `factory/data/craft-pages.yaml`, `factory/craft/*`, `measure/mybooks/seeded/*`, `forge/calibration.md`.

A part that needs a line in another's file says so under "for part <X>", with the exact need; that part's draft (C) or the Lead (A against B) places it.

## S2. The route and its rows

- The story is a route of the one table `factory/data/free-stages.yaml`; no second table and no `stages.yaml`. Its five rows, in order: `story_sources`, `story_plan`, `story_test`, `story_check`, `story_report`, each with `runs_on: ["story"]`. The rows of the free request do not change.
- Today the code reads the planner as the table's first row and the final stage as its last. With two routes in one table those are the first and the last row of the request's own walk. Every positional read is found and listed by A, each with its new form.
- The route is known at the start, not chosen by a planner: `factory free start --flow story --request-file <file>`, the flag the runbook already uses; the `start` row names it. With no flag the request is free, as today. An unknown word is refused with the known ones named.
- What only one route has stands in its rows as data read by a key (core pages, checkers, a stop), never as a branch on the route's name in a shared function.
- A project not got to know is onboarded first by the same rule as for a free request.

## S3. The story has no plan.json and no work.json

What a step leaves for the next stands in the story record; files the record names (cases, evidence, bug files) are files. Kept from the request's road: `save.json` at the last step with its gate T4, `checks/<n>.said.md` (the feed's own store), `briefs/`, `questions/`, the rows file, `knowledge.md`, `pages/`. Code that asks the free `Plan` for something the story also needs (the checkers' pages, the targets, the outputs) gets it through one small reader per question, filled from the record or the row for a story. A names each such question; B gives the record's side.

## S4. The record: what A may rely on

From package `factory/tools/record` as it stands on `w/story-flow` (names kept where taken): `Init`, `Load`, `Story.Live(section)`, `Item.Text`, `Item.List`, and one function of the gate, `the problems of step <id>`, that returns the lines to give back, empty when the step may pass. A calls these and reads no record bytes itself. Performers write through `factory record add|revise|stale|load`.

Sections (B rules their fields; a field stays only with a named reader: a later step's brief, the gate, a stop's text or one of the six results):

`sources`, `understanding`, `requirements`, `targets`, `findings`, `assumptions`, `added_pages`, `delivery`, `checks`, `runs`, `evidence`, `cases`, `tests`, `links`, `results`, `reds`, `bugs`.

- `targets`: the scope's parts and every way in, with the weight, the same meaning and the same form checks as the free plan's `targets`; the account of looks of the tester and of the second tester is kept against it in the record. One list, no block of text inside a finding.
- `added_pages`: `step` (and which checker, when the step has two), `page`, `why`; no moment (S13). Written at `story_plan`. A page no index row knows is a problem of that step's gate. A core page cannot be taken away, because the code hands the row's core whatever this section holds.
- `delivery`: `doc` and `path`. `doc` is one of the six results: requirements, cases, autotests, bugs, questions, report. Written at `story_plan` (the project's practice, or the person's word, else the default place under the story's folder), shown at the second stop, read by the keep-or-undo question as the story's own output places (L-693CWD) and by the last gate: each of the six is named with a file that exists, or with why there is none.
- Not taken: `expectations` and `diff_hunks` as sections of their own, `unknowns`, `exits`, the critic's authorship fields, groups. Groups: D-151CWD, the plan's axis 11 was rewritten. Where their content is needed (the source of an expectation, a changed piece of code nobody checks) it is a field of `checks` or a finding; B says where, or returns a fork if a listed reader is left without it.

## S5. Tracing

- The unit is an expected result: position k of the `then` list of check CHK-n, written `CHK-n.k` (the branch's `ObligationID`). Both a check done by a test and one done by hand have them.
- A `links` row: the expected results it proves (one or more), the test, the assert that proves them. The assert's place is the tester's own words (file and line, or a name in the framework's terms); code checks only that it is there. No code reads a test file.
- A `tests` row names no requirement and no check: the requirement is reached through the expected result. One test may stand in many links and one expected result in many.
- A `results` row: the expected results it speaks of (one or more, when one run gave them all the same outcome), the outcome, the run or the evidence, the reason when it did not run.
- One row may name many expected results so that the record costs fewer rows; that is a price ruling, B keeps it.
- The gate of `story_test`: every expected result of every live check has a result or a reason; every one of a check whose `mode` is not a walk by hand has a link with a test and an assert, or a reason. A reason is judged by the critic, never by code.

## S6. Pages

- The row of a step holds its core as ordered portions: `core: [{"moment": "<id>", "pages": ["<page>", ...]}]`. The first portion comes with the step's brief; a later portion is handed to the same subagent by `next`, page text in the brief file, by the road that feeds a checker its next page (`next.go::handPage`, `feed.go::pageText`). No second way of feeding, no verb by which a performer fetches a page.
- A portion begins where the order of work is known: the page on red analysis comes before the first run of the new tests, the bug page before the first bug. Where no moment can be named the page is in the first portion.
- What a moment asks to be done is text of C, found by the moment's id; A defines the row kind and the slots. Between two portions the subagent's short reply is kept by the road as a checker's reply is.
- Pages the planner added come with the first portion of their step.
- A harness that cannot send a message to a living subagent gives the next portion to a fresh one, as today for a checker's page: the record is what it goes on from.

## S7. The check and the one return

- `story_check` has two checkers in its row, one after the other: the second tester, then the critic. Each has a fresh context and its own core. They write `findings` rows and change nothing else.
- A finding says by one field whether it goes back to the tester. When at least one does, `story_test` is handed once more, to the subagent that did it where it still lives, with the ids of those findings; its gate runs again. When none does, the walk goes on. There is no second reading and no second return; the report says that what was repaired after the check was seen by nobody but its maker.
- The gate's own return for form (once a step) stays as on the request's road and is counted apart.
- A returned step and the return after the check each leave the line the collect skill reads (L-379JGZ, its phase 3 is folded in here).

## S8. The stops

- Two stops by a key of the row: after `story_sources` and after `story_plan`. A stop is a blocking question of the finished step, on the existing road of questions (`questions/<n>.json`, `waiting`, `said`, the answer turn), with what the person is shown named in it: at the first the sources, the understanding, the requirements and the open questions, in one message; at the second the check plan with the places of the six results.
- Answers: go on; or words, which go back to the step that asked, which corrects the record and is asked about again with what changed. Free words never pass a stop. The project's standing word that lifts a stop keeps working (axis 9 of the plan) if the store of such words exists in main; if it does not, A says so and names what is needed, it builds no store.
- Before any write outward: the last step sends nothing itself; the report names what could be sent and asks once. Nothing in main writes outward today, so this stop is a question at the last step, no new machinery.
- Bug or not: the performer asks through the existing `ask` when no source settles it; the branch's `--bug` flag and its code are not taken.
- Comparison and night: a stop is written and carried like any question there, its text printed nowhere; the run does not wait. A measured run whose operator answers the stops runs in `live` (C-F1).

## S9. Price

The ceiling is five prices of the free agent. On the third pass's figures (free run [private] USD, `measure/runs/20261226-story-thin-3/cost.txt`) that is five times that price. The budget the parts design to, USD: sources 0.6, check planning 0.8, testing 3.9, check 2.2, return 0.5, report 0.8, the leading agent 0.7; together 9.5. It is an estimate, not verified. C keeps the table and grounds each line in `brief-cost.txt`; A and B name what their part adds or saves in turns and in tokens loaded. What cuts the price: no critic rounds at plan and report (43% of the first story's price went to critics and their fix rounds), pages in portions, one row for many expected results, one worker for the whole of testing.

## S10. Little code

The owner wants little code (W-794CWD). The branch's story is about 11,400 inserted lines in `factory/`; this spec is not a port of it. Each function taken is named with the case it holds; what served six stages, groups, critics as authors or fix rounds stays behind. Each part gives its estimate of nonblank lines, code and tests apart; A and B together above 2,500 lines of code go to the Architect with the critics' tables of pieces, least useful first, before that node's accept (D-159CWD of 27.12.2026, after node A2: 2,166 built, 334 estimated; before it 2,300 by D-154CWD, first 1,500). Tests cover the scenarios that are needed and no more (W-859CWD).

Measured on the four nodes built, 27.12.2026 (nonblank lines added against `origin/main` in non-test Go files, comments included, after the critic's cuts):

| node | estimate | built | ratio |
|---|---|---|---|
| A1 | 92 | 176 | 1.91 |
| N1 | 85 | 130 | 1.53 |
| A5 | 25 | 25 | 1.00 |
| N2 | 445 | 675 | 1.52 |
| together | 647 | 1,006 | 1.55 |

Two critics read every built function and found 8 and about 20 lines to cut: the estimates were low, not the code fat. So each node not built is estimated again by 1.55: A3 163, N3 450, A2 349, A4 93, A6 8 with N4 194, A7 39, together 1,296; A 853 and B 1,449, the whole 2,302, with no reserve under the bound of that day. A node over twice its new number goes to an audit (W-625LOQ). The critic of each node left gives the table of its pieces, least useful first, as the review of N2 did (D-154CWD).

## S11. Rulings on the forks of the drafts

- A-F1 (the person's standing word that lifts a stop has no store in main): (a), a small node after A4 over `knowledge.go` and `stop.go`: a key a step, value `lifted`, source the person's own answer only. W-374 gave this right, and without a store it cannot be kept. The question before a write outward has no such key.
- A-F2 (the record's `questions` section): dropped. `questions/<n>.*` stays the one store; a row that waits names `question <n>`.
- A-F3 (`free/onboard.go`, `dashboard/{numbers,testing,factory}.go` have no writer in S1): part A's.
- B-F1 to B-F4: as part B drafted them; the reasons stand in its section 14. The rule T6, `StoryForm` in `due.go` and the rows land together, in A6.
- Where A and B said it differently: a finding goes back by the presence of `send_back` (B), read by `SendBacks()`; the gate is `r.storyAsks` over the row's `asks` (B); `StepOf` stands in `story_gate.go` (B); a checker is named by its number (B); `Init(s, id)` (B); rows carry no `seq`, a stop keeps the ids it showed (`Q.Shown`) and a repeat shows the rows it had not (A, changed); a stop shows the fields the schema marks `shown`, through `Line`; an answer a row rests on is a `sources` row that names the question.
- What the stops show: at the first `sources`, `understanding`, `requirements`, `assumptions`; at the second `checks`, `assumptions`, `added_pages`, `delivery`, `findings`. `targets` are not shown: the checks say the scope in the person's terms.
- C-F1: the story's card runs in `live`, as the request's. The plan's line "the operator answers at the stops, the run does not wait for a person" holds: the operator is the one who waits on nothing. In comparison mode nobody could answer a stop without code of its own.
- C-F2: a checker's text is found by the entry's `id`. C-F3: the tester takes in the answers to the final list, then the report is made again.
- C, node C1: "one `check_group`" becomes "run one after another" in three craft pages: the field it names is gone, the rule stays.

## S12. The product documentation (added 27.12.2026, after A and B)

`factory/README.md` and the pages of `factory/docs` reached main with pull request 328, after A and B were drafted; `forge/product-docs.json` maps code to its page. W-860ERL: the page of the story route is written when the route is built. So:

- Part C names the story's page `factory/docs/story.md` and its sections, its rows of `code.map` (`factory/tools/record/`, `factory/data/record-schema.yaml`, the new files of `factory/tools/free/`), and what changes in `factory/README.md` and `factory/docs/free-request.md`: the table of steps, the two stops, the return after the check.
- The node that builds a step, a section of the record or a stop also writes its part of that page; the page has one writer at a time, in the order of the nodes. Every builder's dispatch carries a `docs:` line naming the page and the section, or `docs: none -- <why>`.
- A pull request of the story shows the output of `product_docs.py changes` and `product_docs.py blocks` in its text.

## S13. Rulings after both critics (27.12.2026)

Verdicts: `forge/specs/reviews/20261227-story-road-spec-review.md` (ours, F1 to F17) and `...-spec-other-vendor-review.md` (the other vendor's, marks under it). The parts already hold every fix; here stands what two parts share.

- **A stop's consent holds for the version the person saw.** An answer given beside `go_on` that makes the step replace, end or add a row the stop shows opens the stop once more, with that change alone (A section 5). A row in `sources` alone, the answer itself, does not.
- **The table is shared, so the free side is tested too**: `slots` reads the free walk; a free request with a checker walks to `done` over a table that holds flow rows (A2), and the free package's own tests run over the shipped table in A6.
- **A6, N4 and C1 are one branch**, whose first test walks a whole shipped story from `free start` to `done`. It lands before the fourth pass.
- **D lands before A3, A2 and N3**: they change the same files.
- **The planner asks for the right to write** in the person's repository beside the second stop, so the tester is not stopped at the end of its work.
- **A story too big for one tester** is asked about, never cut silently (D-151CWD): the report names what is `not run` and never counts it as checked; the critic takes that reason only on the person's word.
- **A mode the record does not know is asked a link**, as `auto`; only `manual` and `person` are walks by hand.
- **After the one return for form, what is left open goes on as a debt**, as on the request's road: the person sees it at a stop (`problems`), the critic as a `-` in the trace, the end print names it. A second return would be the fix rounds the plan removed.
- A cut between a return's row and its line for the collect skill loses that line, on both kinds of return: L-701YTF, not this spec.
