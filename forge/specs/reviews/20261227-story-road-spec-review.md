# Review of the spec "Story on the request's road" (parts A, B, C, M and the seams), t-11181JHC

Read at 39766621; code of part D at 7e676f79 (worktree t-11169JHC, clean). Plan gate: no diff, so every code claim below was traced by reading, none was run.
"The road" below is `factory/tools/free/`. A fix names the node that carries it.

## Verdicts

- part A: blocker -- F1, F2, F3, F4, F7; failure_class: spec
- part B: blocker -- F7, F8; failure_class: spec
- part C: blocker -- F5, F6; failure_class: spec
- part M: fit_with_fixes -- F14
- seams: fit_with_fixes -- S4 against the plan (F9), S6 (F10)
- Q1, Q2 fit to the plan, error direction: blocker -- F8 (an unknown word of `mode` passes), F9
- Q3 seams, node order: blocker -- F7, F11
- Q4 class completeness: fit_with_fixes -- one positional read missed in main's code (F1), one in D's (F12)
- Q5 tests: blocker -- F7. Sums, code / tests: A 515 / 415, B 980 / 700, C 0 / 45, M 45 / 35. No branch is cut, so main adds none. A6 (5 / 15) and C1 (0 / 45) break item 5 of forge/TESTING.md alone
- Q6 duplication: fit -- one table, one feed, one question store. The `save.json` twin is named and tested
- Q7 code quality: n/a at a plan. Q9 ratchet raises: none named in the spec
- Q8, Q11: fit -- nothing moves a judgment into code; `send_back` is the checker's field
- Q10 VARIETY: fit_with_fixes -- F8; no other unknown value stops a stage or takes a silent default
- Q12 one road: fit_with_fixes -- the flow is a data row; F1 is the one place where the story's rows reach the free walk
- factory node: fit -- `project differs:` and `free agent:` stand in each node of A and B, and in C section 9 for C1. An unnamed harness gets the same prints
- otherwise: fit_with_fixes -- cases tried: mode `automated` (F8), a target weight of its own (kept), a seventh `doc` (kept), "ok, but ..." at a stop (words), a question nothing rests on (F6), a story too big for one tester (F9)
- probe: none -- a plan gate, no new behaviour in a tree
- class completeness: axes walked: table position, readers of `plan.json`, readers of question text, writers against the sections they may write, nodes against shared files

## Findings that block

**F1. The free request's last brief breaks when the story's rows land. A section 2, row `brief.go::roleOf, planner, slots`; node A2.**
A says "not reached for a flow row". But `brief.go::slots` reads the whole table itself (`freeTable(s)`), not `r.table`. After A6 the last row is `story_report`, so `roleOf(table, "free_final")` returns executor (`i == len(table)-1` is false). `f.executor()` fills other slots, and `RenderBrief` fails on `%(checks)s`. No free request with checkers can end.
A2's guard ("existing tests unedited") runs on a table without flows and stays green. A6's DoD leaves out `./tools/free`.
Fix: `slots` reads `Walk(table, "")`; a flow row never enters it. Add `./tools/free` to A6's DoD.

**F2. The reply rule is wrong for both roads. A section 4, "when `len(parts) > 0`, not when `k > 0`"; node A2.**
- Free road: `plan.json` whose `checks` became `[]` under a checker in flight. Today: the refusal "no longer holds checker 1 page 2" (`next_test.go`, the loop over `[]any{}`). New: no parts, the block is skipped, the gate runs. That test goes red.
- Story: sources, plan, report and the critic have one part each. The rule demands a reply for it, against the walk in section 1 and against S6 ("between two portions"). Nobody reads that reply. It costs the leading agent about two turns a step, which C's 34 turns do not hold.

Fix: see R1.

**F3. `story_check` cannot pass its gate. A section 4, "The gate"; B section 12 item 2; node A2.**
`predicate` accepts T6 "when the row has `asks`". The row `story_check` has none: they stand on the checkers' entries. Result: `exit "T6" of story_check names no gate rule with a free gate`. No A2 test has a row with checkers.
Fix: "when the row, or each of its checkers, has `asks`". Give the A2 road test a row with two checkers.

**F4. Each stop's whole text is loaded into every later brief. A section 4, slot `said`; nodes A2, A3.**
`askedText` prints the text of every question. A stop's text is all rows it showed: the checks alone are about 36 KB by B section 10. The tester's four parts, both checkers, the return and the report would each carry both stops, roughly 12,000 tokens a brief (estimate). An answer turn carries the text twice (`partAnswer`). `status` and the print at `done` hold it too. The price has a slack of 0.3 USD.
Fix: see R2.

**F5. The tester's permission to write tests comes after all its parts. A section 4; C 2.2, 2.3 and `part_stop` / `story_plan`; node C1.**
`gateHanded` hands the next part before it looks at questions. In live mode `part_ask` orders a stage that writes test files to ask with `--ban write --glob`, "then end". So: `first_case` asks, `first_run` is handed ("Run the first test") without the answer, then `first_bug`; only then is the person asked, and the tests move in one more turn.
The second stop has just promised "the results go to the places named".
Fix: the planner asks, beside its stop (R3). No code; one more planner turn when the person answers.

**F6. Three texts order rows their reader cannot write. C `{WAIT}`, 2.1 to 2.5; node C1.**
- The second tester and the critic are told that an answer "is a `sources` row". B gives `sources` to steps 1 to 3 only: the write is refused.
- `part_ask`, added to every live brief, sends a question nothing rests on to "`questions_open` of your record file". Steps 1 to 4 have no such file, and the record has no such section. The question is lost, and questions are one of the six results.
- `part_answer` tells "the planner" to write `plan.json` and a checker to write its checks file. C calls this text neutral, yet a cheaper model told "You are the test planner" will follow it.

Fix: see R4.

**F7. The road cannot be tested where the spec says, and nobody walks a story before the paid run. A nodes A2, A6; B node N3; C node C1.**
- `pages_check/due.go` refuses a rule outside `gatePairs` ("no code checks") and wants exactly one rule a pair. `StoryForm` lands in A6, so no fixture of A2 or N3 can hold T6.
- A6 tests tables, N4 one written row, C1 rendering. F1, F3 and F6 are faults of the joins; every named test stays green over them.
- C1 has 45 test lines on no code, A6 15 on 5.

Fix: in A2's fixture each flow row has `exit` T4 and its stand-in worker writes a small valid `save.json`; N3 calls `storyAsks` directly. N4, C1 and A6 become one branch, after A4: 165 code, 140 tests. It gains one row: a story over the shipped package from `free start --flow story` to `done`, both stops answered, one finding with `send_back`, one reply to the list. If that does not fit, C1's third test goes first, then its first, which the walk covers.

**F8. An unfamiliar `mode` drops the tracing without a word. B section 7 ask `links`, sections 8 and 9; C section 9; node N3.**
Input: a planner writes `mode: "automated"`. Result: no link is asked, the gate is green, and the assert is never named. B's own direction is "toward asking".
Fix: `links` asks for every check with `then` whose `mode` is neither `manual` nor `person`; the door (a `why`) stands already. Change the edge row, B's and C's `otherwise` rows, and the row "a check done by hand".

**F9. Two lines of the accepted plan are not built. Seams S4, C node C1; plan, axis 11.**
The plan: groups stay in the record; one tester; when the story does not fit its context, the tester says so by a question. S4 drops groups and C1 takes `check_group` out of three pages. No text tells the tester what to do with a story too big for it.
Fix: the question is one sentence (R5). Dropping groups looks right (one tester, little code), but it changes the plan: the Lead marks it for the tier above, and the pages wait for that word.

## Findings that do not block, fix in the same round

- **F10. What can go.** B sums its nodes as 950; they add up to 980. A gives 510; they add up to 515. Together 1,495, five under the bound of S10. Cut now: the neighbours in `load --id` (35 lines; no text of C uses them) and `added_pages.moment` (10 lines; no text tells the planner which moments exist, so the field has no producer). S6 then says: an added page comes with the first portion. N4's test row on `--id CHK-n` then asks for the row alone.
- **F11. Node order.** A5 reads `Flows`, so it waits for A1. `walk_check_test.go` is A1's in A section 8 and A6's in section 10: A6. A4 and N4 write `factory/docs/story.md` in one wave: A4 first (F7 settles it). `code.map` rows of N1 and N2 name a page A2 creates: they come with A2. A3's test "the walk goes on in the same call" needs A2: test `asked` there.
- **F12. A missed positional read in D's code.** `next.go::knowledgeCounts` compares with `r.table[0]`. After `story_sources` it counts, and `status` prints "knowledge handed", which A section 4 says a story does not print. Fix: return nil when `r.noPlan`.
- **F13. Left unsaid in A.** `Usage` lacks `go_on` and the form `said --task <id> --page <p> --file <file>`. `saidWrite` refuses a words file that begins with `option: ` only for a permission or a changes question: add `q.Stop`. The slot `findings` of `part_check_return`: one line a finding, its id and its `send_back`. The slot `shown` needs each section's name above its rows.
- **F14. M, precondition 3.** `startRequest` runs first, so `free start --flow nosuch` without a request file answers about the file. Fix: A checks the word before `startRequest`.
- **F15. A stop's print can be cut by the harness.** In this session a print of 45.9 KB came back as its first 2 KB. The person would approve a plan they saw in part. Fix: R6.
- **F16. C 3, `first_run`.** "`reds`; a red that is the product's waits for its bug": a `reds` row with neither `bugs` nor `why` is refused. Fix: R7.
- **F17. C 2.6, `existing`.** It asks `how` and `lost` of each changed test or case; the record keeps only `origin`. Both would be null, and the end print loses what the person should hear. Fix: R8.

## Replacement texts

- **R1 (A section 4).** "`gateHanded`: for a checker of the free request the block of reply and next page runs as today, whatever `parts` holds, so a shrunk plan is refused as today. For a flow row it runs only while the page in flight is not the last part: the reply is needed, then the next part is handed. The reply to a step's last part is not asked for; `hand` prints its reply line, and `handOut` its check of all replies, under the same condition." In section 7 the row "portion p handed, its worker gone" says "p not the last"; for the last part the gate's lines go back.
- **R2 (A section 5, node A3).** "Of a stop that is no longer open `askedText` prints, in place of its text, `the stop after <step>; what it showed: questions/<n>.json`, then the replies as for any question. `partAnswer` gives the same line as the question. An open stop is printed whole." Test: the brief after a passed stop holds the reply and none of the shown rows.
- **R3 (C 2.2, end of item 6).** "When the end of this brief tells how to ask the person, and a place lies in their repository where neither the request nor an answer named there allows changes, ask for it now with that command and `--ban write --glob`, one question a place: they answer it beside your plan, and the later steps write there without asking."
- **R4 (C, `{WAIT}`).** For steps 1 to 3: "What the person answers decides. An answer a row rests on is a `sources` row whose `where` is `question <n>`; what outlives the request is kept by the last step, not by you. You write no `plan.json`, `work.json` or checks file, whatever a text on questions or answers names. A question nothing rests on is one `findings` row that begins `Open question:` and holds it whole, with the answers you foresee; the last step puts it to the person." For the two checkers the second sentence begins: "A finding that rests on an answer names `question <n>` in its text;". In 2.6, `questions_open`, after "changes most;": "each `findings` row that begins `Open question:` and is still unsettled is one;".
- **R5 (C 2.3, before "End this part").** "When the plan is more than you can test well in this work, ask the person what comes first, with your proposal; what is left out gets `not run` with why."
- **R6 (C 4, all three `part_stop` rows, a line of its own after the first paragraph).** "For the agent only: if this print reached you cut, the whole text is the field `text` of `%(task)s/questions/<n>.json`; show the person all of it."
- **R7 (C 3, `first_run`).** "Record `runs`, `tests`, `links`, `results`, and `reds` for every cause that is not the product's; a red of the product gets its `reds` row in the next part, together with its bug."
- **R8 (C 2.3, the line on tests).** "For an existing test or case you changed, one `findings` row says what is different now and which check, if any, nothing makes any more."

replacement texts: R1 to R8 re-read; not re-read: none. Traced: R1 on a free checker with one page, with three pages and with `checks` emptied, on a story step of one part, on part 4 of the tester and on the return; R2 on an open, a passed, a worded and a carried stop; R3 with allow and with deny (the planner's answer turn revises `delivery`).

## The dispatch's five questions

1. Joins: signatures and stores agree. The faults are F1 to F4, F7, F11.
2. Walks:
   - Story, once the fixes stand: start, sources, first stop (words, answer turn, asked again with the new ids, `go_on`), plan, second stop (the same), four parts, two checkers, `check_return`, tester's gate, report, list, tester, report, `done`. The bug question is put to the person after part 4, then an answer turn.
   - Cuts. Between `check_return` and its hand-out: rule 2 hands it. Between `go_on` and the gate row: passed, one question. After the tester's gate over the list: `reopened` sends the walk to the report, and `checkReturn` stays quiet by rule 3 or an empty `SendBacks`. All hold.
   - Free request: broken by F1 and, with a shrunk plan, by F2; else unchanged.
3. Promises: own performers, two stops, tracing, core pages and one return are built. Not built: F9. Built and not asked for: F10. No code reads a language.
4. Texts: rows 5 and 12 of the pass line (requirements, tracing) should beat a free request; seeds, bugs and verdict should hold (estimate, not verified). F4 to F6 cost the turns and the permission that would lose it. The weak point is C's own: 3.9 USD for testing is not measured.
5. Tests: F7, F8 and the row in R2 are missing. Extra: C1's third test, the weakest.

## Spot-checks

- Positional reads: my grep over non-test Go gives A's list plus `next.go::knowledgeCounts` (D's); control: the reads A names were all found.
- "The calls of `readPlan(` left are four": holds after the changes A names.
- `"story` in non-test Go of the road: 0 hits; control of the same shape, `"free`: 70 hits.
- `gatePairs` and `checkGateRows`: read whole. `part_ask`, `part_answer`, `part_ask_led`, `part_ask_list`: read whole from `assignments.yaml`.

## Trail

Read whole: seams, A, B, C, M, `run.go`, `next.go`, `feed.go`, `ask.go`, `brief.go`, `changes.go`, `free_stages.go`, `free-stages.yaml`, `START.md`, `forge/TESTING.md` rules, `walk_check_test.go`. In part: the plan (facts, changes, axes), `gates.go`, `save.go`, `state.go`, `free.go`, `ceiling.go`, `onboard.go`, `record.go`, `due.go`, `numbers.go`, `next_test.go`, `RULES.md`, `readers-C.txt`.
Not opened: `readers.txt`, the frame spec, part D's brief beyond its start, the branch's `record/` beyond names and size, bodies of the craft pages, `stage_cost.py`. The figures of C section 7 were not recounted.
