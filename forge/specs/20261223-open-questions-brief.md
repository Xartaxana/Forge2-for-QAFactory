# Brief: the questions a request gathered are shown before it closes (L-614IMT; the owner's yes: W-733IMT)

Read L-614IMT and W-733IMT whole. The factory is the free request led by the chat's agent (one road, D-89IMT); no stage is launched by code.

## Measured (run story-1b, LOCAL-1, factory 1.1.0, claude-sonnet-5-5)
- The executor's `work.json` said "Q1-Q5 in out/questions.md (not sent with factory ask; nothing blocks on them)"; `save.json` has `questions_open`; the person met seven questions in the final report, the request had ended (`done`).
- Their seven short answers became request r-7ae84bd1: plan, execute, two checkers by three pages, final, two returns = 11 handed steps, the price grew 1.7 times, about 20 minutes. The free agent took the same kind of answers in its chat for [private] USD. What the answers changed: one question became a defect (quantity 0, -1, 1.5, "abc"), two were confirmed as right, four stayed open, tests were added.
- The chat's command text sends any message after the end to a new request from step 1.

## Approved by the owner (W-733IMT), do not reopen
1. When the check is finished and before the request closes, the gathered questions are shown to the person as ONE list. They answer all, some, or say later.
2. The same agent that did the work takes the answers in; only what the answers changed is checked again.
3. After "later" the answers, whenever they come, go on with the same request from that place, no new request.
4. The price is one more stop.

## Decided by the Lead
- S1, the seam with the sibling draft (forge/specs/20261223-cut-requests-draft.md, task t-10870IMT, written now): "later" is an open state of the request, not an end. The person gets the whole answer (verdict, defects, what stays unchecked, the open questions) at once, and the request then stands and waits for their words. It is listed and counted there as one that waits for answers, it never blocks a new request, and the person can end it in one word. An ended request is not reopened.
- S2: with no gathered question nothing changes: no stop, no new step.
- S3: answers that change nothing cost no checker. "No decision yet" is an answer: the question stays in the report as open and is not asked again.
- S4: a question that blocks work is asked at once, as today. A question already answered or already settled by the project's documents or knowledge is not in the list.
- S5: use what stands: `free ask` / `free said`, the `waiting` state, the answer turn, `questions_open`, the pages of a checker. A new state, command or stage needs its reason.

## Open for you
- Where the stop stands: after the checkers and before the final stage (the final is done once, with the answers in it, but the checkers' own questions are not yet merged), or inside the final stage (its merged list, then a second turn). Weigh by price and by the person's view; the final stage costs about 0.4-0.6 USD here.
- Who looks at what the answers changed, and at which craft page, so that a new defect is not reported on the executor's word alone; the smallest such check.
- The road without checkers (`work`) and onboarding.
- What the list holds for each question: enough to answer without opening a file (what was seen, the options, what each would mean for the verdict), in the person's language, capped.
- Answers in one message to many questions: today `said` takes one question number. Partial answers.
- Nobody there: a run with no person present must still give its answer.

## Facts
Память: "вопросы; до закрытия; ответ; позже" -- found: W-733IMT, L-614IMT; look up more by `forge/owner-words.yaml` on questions to the person (P27, W-711IMT, W-714IMT).
facts: where the questions went | work.json of r-adcd3b37 | "Q1-Q5 in out/questions.md (not sent with factory ask; nothing blocks on them)"
facts: the second request | stages.jsonl of r-7ae84bd1 | 11 `stage_start` rows
facts: the price | arm.py recount before and after | 1.7 times
context: facts code found for the owns at HEAD fa02b05e (names from HEAD, bytes from the working tree), never a verdict (scope: dispatch.py::READER_ROOTS less RECORDS; lists: MECHANISM, size_ratchet.MECH, less RECORDS)
mechanism: factory/data/assignments.yaml (MECH), factory/data/free-stages.yaml (MECH)
readers: factory/tools/free/ask.go: 0 outside owns
readers: factory/tools/free/next.go: 1 outside owns: forge/mechanisms.json
readers: factory/tools/free/save.go: 2 outside owns: factory/tools/free/gates.go, factory/tools/free/save_test.go
readers: factory/data/assignments.yaml: 14 outside owns: factory/tools/collect/collect_test.go, factory/tools/exit_check/check_test.go, factory/tools/free/brief_test.go, factory/tools/free/run_test.go, factory/tools/free/state_test.go, factory/tools/rows/assignments.go, factory/tools/rows/assignments_test.go, factory/tools/rows/package.go, factory/tools/rows/rows_test.go, factory/tools/rows/walk_check_test.go, forge/archive/20261219-free-road-safety-hook-profile-c-draft.md, forge/archive/20261219-release-addresses-outgoing-b-draft.md, forge/archive/reviews/20261215-selfcheck-actions-plan-review.md, forge/mechanisms.json
readers: factory/data/free-stages.yaml: 8 outside owns: factory/tools/free/onboard_test.go, factory/tools/free/run_test.go, factory/tools/rows/free_stages.go, factory/tools/rows/free_stages_test.go, factory/tools/rows/package.go, factory/tools/rows/walk_check_test.go, forge/FACTORY.md, forge/mechanisms.json
readers: 1 files not read (absent, binary, not UTF-8 or over 1 MiB): factory/tools/free/testdata/gates/ok/out/a.png
