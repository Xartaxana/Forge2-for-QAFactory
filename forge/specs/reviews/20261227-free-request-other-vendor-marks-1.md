Marks (critic t-11138YTF) on `measure/runs/20261227-other-vendor-free-request/part-1/review.md`, reviewed commit dcb4e5b526bb: 6 findings, real 4 (F1, F2, F4, F5), false 0, taste 2 (F3, F6). F1 and two of the three parts of F2 were already known.

Paths without a root are under `factory/tools/`. "Probe" is a test run in a scratch export of that commit (Trail). "Blocks" is judged by our rules, not by the review's word.

## Marks

F1: real (known: `forge/specs/20261223-cut-requests-draft.md`, section 5, row "one request led from two chats": "both may do the step twice ... code cannot know") -- `free/next.go::hand` reads the rows, then writes the brief, then calls `appendRow`, whose locked check (`state.go::mayWrite`) asks only whether the request ended. Probe: two `next` started together on a fresh request, 10 of 10 times both got "Give this brief file to a subagent", with two `stage_start` rows, both attempt 1, both `briefs/1-free_plan.md`. One after the other, the second caller is warned ("do not start a second one"); at the same instant nobody is.
- Cited requirement: emergency-stop r4, N3 item 2, only says that each hand-out counts. It asks for no single committed transition; the review reads that in.
- Blocks: no. Two chats must call within the same moment, and the doubled step is an accepted residual. New here is only that the warning is missing in that moment.
- Nearest test: `free/run_test.go::TestStopRefusedOverANewerRow` (a stale read refused, for `stop` only).
- Smallest fix (not tried): `hand` appends its row through a locked precondition like `state.go::stillAt`: the last `stage_start` and `gate` rows are still those it read, else "the request changed since it was read; see status".
- Siblings: the other writes made after an unlocked read: `run.go::gate`, `giveBack`, `doubtOnce`, `saveOnce`.

F2: real (parts b and c known: `forge/specs/reviews/20261217-t-10387LOQ-free-ne-rereview-2.md`, Rulings (a) 2 and (b), ruled droppable, one node proposed; I found no work-list record of it. Part a not known) -- probe, three cuts:
- a. `run.go::giveBack`, cut after the `gate_return` row and before `collect.Return`: the request goes on to `done` with 1 row, 0 files in `collect/return` and no note. `returnKept` skips both writes. This order came with the fix of finding F1 in `20261220-t-10721LOQ-gate-return-review.md`; its re-review checks for a second file, not for a lost one.
- b. `doubtOnce`, cut before the `doubted` row: 1 doubt file, then 2.
- c. `save.go::pathLine`, cut between `collect.Path` and `PathEnd`: 1 path file, then 2.
- Cited requirement: W-675LOQ exists: the factory keeps the reason of a return and collect gathers it. In part a the reason is not lost: it stands in the `gate_return` row, which the dashboard reads (`dashboard/factory.go`). Only the collect copy is missing, and no code reads that copy.
- Blocks: no. The process must die between two adjacent writes; no work of the person is lost, only the factory's own statistics are off by one.
- Nearest tests, as the review says: `TestGateReturnIsKept`, `TestDoubtAfterACutStep`, `TestEndPrintAndSaversRunOnce`.
- Smallest fix (not tried): the node proposed on 17.12: `collect.go::create` takes a name made of the request id and the gate or attempt, so a repeat meets its own file; then `giveBack` can call `collect.Return` on re-entry too.
- Siblings: none beyond the three.

F3: taste -- the mechanism is as described, but its state is written by no code, and the count is the spec's own choice. `run.go::left` skips as many problems as there are `debt` rows after the gate. Probe: the gate row's `problems` replaced by hand with `"x"`, `work.json` replaced so that the gate finds two other problems: the first of them gets no debt. With the row left readable, the recorded problem stands and nothing is lost.
- Not reachable by the factory: `gate` is the one writer of the field and writes a list of strings or null; both are read. A torn line does not get this far: `state.go::readRows` refuses the file. It takes a hand edit of `stages.jsonl` that keeps valid JSON, plus a changed record file, after the debt was written.
- The cited spec exists (`20261218-runner-ways-out-spec.md`, L-498LOQ) and does forbid a lost debt. It also chose the count: "Rows are written in order, so a count is enough", and it allows the second gate run "on files that did not change".

F4: real (not known: the specs and reviews that name `needSaid` or `gateHanded` never speak of a plan that shrank after its gate, nor of a panic; the work list names neither function) -- `next.go::needSaid` evaluates `r.plan.Checks[n-1].Pages[p-1]` in the `if` header, before `err` is looked at; `feed.go::saidPages` indexes `Checks[n-1]` with no check. Probe with page 2 of checker 1 handed out: plan cut to one page: `index out of range [1] with length 1`; group removed: `index out of range [0] with length 0`. `free said --page 2` then refuses and sends the agent to `free next`, which panics again: a loop with no door. With the plan put back the request goes on; nothing is lost.
- Reachable: only by a rewrite of `plan.json` after its gate. No factory command does that, but every stage works in that folder with a write tool, and `20261216-t-10378LOQ-free-ng-gates-review.md` F5 already took "rewritten later" as an input.
- Blocks: yes, as a small fix before merge. `factory/RULES.md` (Refusals and doors; "a gate that cannot read its input ... names what it could not establish") allows no refusal without a move, and here the agent gets a Go stack trace.
- Nearest test: `next_test.go::TestNextPagesAndSaid`; the bound itself is tested only for `said` (page 0, `TestNextWalksTheRoute`).
- Smallest fix, tried in the scratch copy: at the head of `needSaid`, `if n > len(r.plan.Checks) || p > len(r.plan.Checks[n-1].Pages)` return an error that names the checker, the page and `plan.json`, and says to put the plan back and run `next`. Both panics became that refusal; `TestNextPagesAndSaid` stays green.
- Siblings: `next.go::gateHanded` (`Checks[k-1]`) and `lastPage`, both reached only after `needSaid`; `feed.go::saidPages`.

F5: real (not known: a grep of `forge/specs/` and the work list for comparison or night beside `path_end`, `closeEnded` or an open journal gives nothing on it) -- `run.go::deadEnd` writes `stopped` through `appendRow` and never calls `save.go::closeEnded`; its one non-test caller is `free.go::endRequest`. Probe with a real session id: a ceiling in `comparison`, a twice-failed plan in `comparison` and in `night`: each ends `stopped` with 0 `path_end`, no note, and `factory journal tickets` lists it `open`. `next` and `resume --choice stop` both refuse it as ended, so nothing can close it later. Control: the same road to `done` gives 1 `path_end` and `ended`.
- Consequence by reading, not run: `dashboard/capture.go::end` says "open, until ..." on the Cost page, and `closeAtEnds` finds no end, so later work in the same chat can stay counted for the stopped request.
- Cited requirement: `20261219-free-request-quality-draft.md`, C3, Q7 and fork F2, exists. Its letter covers `answerAt` (a person's stop), not the automatic stop; its reason covers both: F2 (c), leaving it, is called "a state with no way out in the listing" and was not chosen.
- Blocks: yes: the class that Q7 closed (every state has a way out) is left open on its sibling. `live`, the default mode, is not touched: there both cases ask the person.
- Nearest tests: `ceiling_test.go::TestCeilingModes` and the `comparison` row of `next_test.go::TestNextReturnsOnceThenDeadEndsDebtsAndDrops`; both look at rows, not at the journal. `TestEndingBeforeTheSavers` looks at the journal, for `resume` only.
- Smallest fix, tried in the scratch copy: when the row is `stopped`, `deadEnd` writes it with `claimRows(s, rec, "stopped", pre, row)`, where `pre` is `mayWrite`, then `closeEnded`. All three cases then give 1 `path_end`, 1 note and `ended`; the `ceiling` field stays; the three tests above stay green.
- Siblings: none in `run.go`: `planLeft` and `ceiling.go::stopAtCeiling` both end in `deadEnd`.

F6: taste -- true as a fact: probe: chat B's first `next` is refused for a missing checker reply, and the journal gains `free_on` for chat B. But this is the place the spec chose. `20261223-continuing-chat-money-spec.md` item 2 says "after the request was found and its refusals passed, before the work of the command"; `goOn` stands after `refuseRunnerLed` and `agentLed`, and `needSaid` belongs to the work (gating the step in flight). Moving it would cost something: `journal.GoOn` writes nothing once the request has ended, so the chat whose `next` finishes a request would lose its mark (`free.go::endRequest` calls `goOn` before `closeEnded` for this reason). Nor is the count wrong: chat B named this request and is told to bring its reply.

replacement texts: F4, F5 re-read and run on the inputs named; F1, F2 are directions, not text. Not re-read: none.

class completeness: walked per real finding, in its Siblings line.

## Trail

- `git diff --quiet dcb4e5b526bb HEAD -- factory`: silent. Read whole: `free/next.go`, `run.go`, `ceiling.go`, `save.go`, `state.go`. In part: `free.go`, `feed.go`, `gates.go`, `ask.go`, `entry.go`, `journal/journal.go`, `collect/collect.go`, `local/store.go`, `dashboard/capture.go`, `archive.go`, and the tests named above.
- Known or not: `worklist.py list --all` (723 lines), searched for the function names, `plan.json`, `doubt`, `free_on`, `two chats`, `comparison mode` and others (control: `free/` gives hits), and greps of `forge/specs/` for the same functions and for the two states of F4 and F5.
- Scratch export: `<scratchpad>/t-11138YTF-1`, probe file `factory/tools/free/probe_marks_test.go`.
- Run 1, code as committed: `go test ./tools/free/ -run '^TestMarkF' -v -count=1 -timeout 5m`: `ok factory/tools/free 98.120s`. The probes print what happens and assert nothing, so `ok` is no verdict; the marks rest on the printed lines.
- Run 2, after the F4 and F5 fixes in the scratch copy only: `-run` of `TestMarkF4`, `TestMarkF5`, `TestCeilingModes`, `TestNextReturnsOnceThenDeadEndsDebtsAndDrops`, `TestNextPagesAndSaid`, `TestEndingBeforeTheSavers`: all PASS, `ok factory/tools/free 79.482s`.
- Not done: the whole package's tests, and the race detector on F1.
