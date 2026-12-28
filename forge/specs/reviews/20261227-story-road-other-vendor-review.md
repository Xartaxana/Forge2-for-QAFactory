other-vendor review | model: gpt-6.2-sol | reviewed: a9dc372495d596b33e6fd624b78f2b9342f3cd83 | sessions: 4 | parts not read: none
spec: forge/specs/20261227-story-road-part-A.md

## Part 1, the walk

L-698CWD, Part A request walk: **blocker** — four findings that block merge. `failure_class: capability`.

## Findings

1. **A second answer can miss the step that must act on it.** At the sources stop, answer “include tax” and run `next` to hand the analyst the answer brief. Before the analyst finishes, answer the same stop again with “only for business accounts.” `saidQuestion` accepts the new words because the stop has yet to be replaced. On the next `next`, `partition` sees the question number in the earlier hand-out and suppresses the new reply. `openStop` uses the same `consumed` check and can ask for agreement again before the analyst has seen the qualification. The final list has the same failure: a correction recorded after the tester’s answer brief can reach the new report without ever going through the tester. Part A §5 routes stop words back to the step, and §6 routes final-list answers through the tester. Use the existing reply counts to distinguish later words from the batch already handed to the responsible step. Cover both orders of `go_on` and words, a reply beside another question, and words after the step has passed. `factory/tools/free/ask.go:169`, `:502`, `:733`, `:850`; `factory/tools/free/stop.go:74`.

2. **A cut can turn a standing waiver into a live stop.** Start in live mode with the person’s `stops.story_plan=lifted` already recorded. Cut `next` after `writeQuestion` creates the stop file and before `liftStop` appends `carried`. On retry, `openStop` sees an existing unanswered stop and returns at its early guard. The gate then calls `asked`, which parks the request and asks the person about the waived stop. The same sequence follows an output error in `liftStop`, because it prints before recording the carry. The retry must finish carrying the existing stop under the standing word. The regular live stop should still park, and comparison, night, and `without` should still carry through the shared question path. `factory/tools/free/stop.go:74`, `:96`, `:105`; `factory/tools/free/ask.go:703`.

3. **A reply can satisfy a portion before that portion is handed out.** With `story_test` part 1 in flight, submit `said --page 2` with part 1’s reply by mistake, then submit it correctly as page 1. Both writes succeed. The flow branch checks that page 2 exists in the table, and `replyIn` stores the text under part 2’s heading. One `next` hands part 2. A second `next` can hand part 3 before the worker has done part 2, because `needSaid` finds the prematurely written block. That defeats the sequencing requirement in Part A §14. The same bounds-only path accepts a reply for a flow checker that has yet to start. Validate both flow reply forms against the portion actually handed out. A repeat for the current portion, an out-of-range reply, and the ordinary free checker’s reply are distinct cases. `factory/tools/free/next.go:127`, `:357`, `:449`, `:480`; `factory/tools/free/feed.go:113`.

4. **An ordinary checker reply now depends on the craft-page index.** Take an ordinary request with a readable plan, a checker page already handed out, and a readable assignment table. Make the package’s craft-page index unreadable before recording the reply. The previous `said` path read the stage table and plan, then wrote the reply using the assignment headers. The new path calls `newRunner`, which reads the index before it reaches `writeSaid`. The command now rejects words for a page the worker already has. Preserve the ordinary reply’s input dependencies while sharing the reply writer. The flow’s unread-record refusal is a separate case with an explicit recovery command. `input/diff-walk.txt:1222`; `factory/tools/free/next.go:445`; `factory/tools/free/run.go:65`.

## Seams and class completeness

**One road and duplication (Q6/Q12).** The flow uses the shared stage table, `next`, the question files, and the reply-file reader and writer. The fixes belong at those shared boundaries. In particular, delivery of an answer batch and display of subsequent words need to agree on which replies the responsible worker received. Stop recovery and ordinary unattended carry both use the same question state. The two forms of flow portion reply converge at `replyIn`, alongside the existing free-checker caller.

**Continuity and otherwise (Q10).** An unknown start flag names the available flows. A saved flow missing from the package names the original package and the stop command. An unread story record exits runner construction before `endWaiting`, and `closeList` has a plain-stop path. The cases that fail are a later reply to a previously delivered question, a partially recorded waiver, a reply to a future portion, and an unavailable dependency added to the ordinary reply path. Project delivery paths come from the record. The worker hand-off is harness-neutral: consecutive portions can go to the living worker or a fresh worker with the page references, replies, and new portion. The shipped code, test, and product page use fresh workers for the cross-stage return and final-list round.

**Cut checks.** Before the `start` row, `lookup` requires the rows file. After a valid portion reply, `next` can hand the next portion. An ordinary stop file without `waiting` can be parked on retry. A `check_return` row written before hand-out is reused, and the gate of the returned tester advances past the check. The collector-write gap in that sequence is assigned to L-701YTF by S13.

## Spot-checks and verification

**Tests (Q5).** The shipped walk asserts the ordered stages through `done`, with a question beside a stop, a check return, and a final-list reply. The stop tests exercise consent against a changed record and an uninterrupted standing waiver. The return test interrupts before hand-out by making the return text unavailable. The ordinary-flow fixture exercises both routes with a readable package. Those cases leave the four failure sequences above untested. The expected behavior comes from Part A §§4–7 and §14 and seams S6–S8 and S13.

**Probe:** none — this review used Read and Grep. The Lead reported passing factory package tests, zero static-check findings, and green branch CI. I did not independently verify those runs, mutation behavior, line endings, or the branch ratchets. The record gate’s rules and the craft text’s merits are outside this review. `replacement texts: none`.

## Trail

Read `CLAUDE.md`, `.claude/agents/critic.md`, `forge/BOOT.md`, the relevant factory and coordinator guidance, `forge/siblings.md`, `factory/RULES.md`, Part A and the seams in full, and selected Part B and C passages at the record, hand-off, and final-list seams. Used `input/diff-walk.txt` to locate changes and read the relevant code in `factory/tools/free/{free,next,run,flow,feed,ask,stop,back,brief,changes,state,record}.go`, with the `onboard.go` and `gates.go` diff hunks. Read the flow, stop, return, and shipped-walk tests and the request-walk sections of `factory/docs/story.md`.

## Part 2, the record

L-698CWD, Part B: **blocker** — four merge-blocking findings.  
`failure_class: capability`

## Findings

1. **A record write can land after its author’s step has closed. Blocks merge.** `factory/cmd/factory/record_cli.go:69–88,107–112` gets the writer from `StepOf` before calling the record package. `factory/tools/record/storage.go:24–28,90–103` takes the record lock and reloads the record, but never rechecks the active turn. Pause a planner’s `revise` after `StepOf`, let `next` accept the consent and close `story_plan`, then resume the command. The revision can replace a displayed check under the old planner identity after the gate has committed. This breaks Part B’s in-flight writer rule and S13’s binding between consent and the displayed version. The same gap affects `add`, `stale`, and checker handover. The request-row lock in `factory/tools/free/state.go:185–196` is separate. The fix needs to bind authorization, the record snapshot examined by the gate, and the corresponding commit to the same turn.

2. **An account row can clear a returned finding without answering it. Blocks merge.** `factory/data/record-schema.yaml:19–26` accepts a finding with `about` and `looks`, or `about` and `not_looked`, without `text`. After `FND-1` is sent back, submit `{"about":"TGT-1","looks":1,"answers":"FND-1"}` as the tester’s finding fields. The row is valid, and `factory/tools/free/story_gate.go:121–131,154–156` counts the citation as an answer. The `answers` ask goes green with no account of what was done about `FND-1`. The same bypass works with a `not_looked` reason about the target. Part B requires words about the returned finding. A nonblank `text` is a shape check. Whether it answers the finding belongs to the role.

3. **An unfamiliar run ending can prove a pass without evidence. Blocks merge.** `factory/tools/record/fields.go:265–282` uses `strings.EqualFold(run.Text("ended"), "finished")`. Record a nonempty output with `ended: "FINISHED"` and then a `passed` result naming only that run. The writer accepts the result, and the result gate sees it as passed. Part B §§4 and 9 declare `ended` open and require evidence for a pass on an ending other than `finished`. The neighbouring cases separate cleanly. Exact `finished` can support a pass on its own. A cut or unfamiliar ending needs matching-run or hand evidence. Empty output still fails, and a failed result follows its own proof rule. The current case fold silently adds another value to the evidence exemption.

4. **`load --open` can say the report is ready while `next` returns it. Blocks merge.** `factory/tools/free/story_gate.go:315–338` calls `exitProblems`, while the real gate calls `problems` in `factory/tools/free/run.go:460–475,498–517,591–601`. The latter also checks whether the person’s answers were taken in. After the final question list sends work back and the report is opened again, leave the original, otherwise complete `save.json` in place without `answers`. `load --open` prints “nothing is open; end your step.” `next` reports the missing `answers` and can spend the report’s form return. This contradicts Part B §6 and the CLI promise in `factory/docs/story.md`. The two callers need the same calculation of exit problems, including this answer-handling check.

## Seam and class notes

**Class completeness.** I followed each finding across its paired operations. Writer authorization covers all three mutation verbs and both kinds of handover. Returned-finding shape covers both account alternatives. Proof covers finished, empty, cut, unfamiliar and evidenced runs. Gate parity covers the record asks, T4 and the additional answer check. The sibling map’s one-road axis applies directly to the preview and exit in finding 4.

**Duplication and consistency / one road.** Both routes share target validation, the account-entry predicate and the missing-verdict wording. The record writer goes through `edit`, and path checks call `paths.Place`. Finding 4 is the divergence between readers of the gate result. **Code quality.** The findings concern authorization, row shape and incomplete gate evaluation. I did not verify the clone or function-size ratchets.

**Architecture and variety.** I traced the record writer to the trace and gate readers, the turn reader to the writer, and the shipped asks to their dispatcher. The gate generally checks form and leaves the meaning of reasons to roles. An unfamiliar check mode such as `automated` keeps its word and asks for a link. `unknown` can carry the tester’s own result wording in `why`. A seventh delivery label is retained and its path checked. Finding 3 is the exception in the open run-ending vocabulary. The schema accepts project terms and harness-specific commands, paths and assert names without introducing a harness-name check. The free route’s shipped rows continue through their existing gate predicates.

## Spot-checks

**Tests / proof.** I inspected the tests for batch refusal, checker ownership, replacement chains, proof on cut runs, mixed pass/fail, and individual gate asks. Their expected values come from the Part B edges. The concurrent storage test starts two writers under the same step, so it cannot detect finding 1. The answer test pairs a missing citation with a complete answer, so it misses finding 2’s citation-only case. The proof table exercises `cut` and `finished` but does not distinguish an unfamiliar spelling of the exempt value. The individual ask tests call `storyAsks` directly and cannot detect finding 4.

For an interrupted record edit, I traced the temporary-file write and rename, the surviving lock when a holder dies, and the “saved; do not write it again” diagnostic when lock release returns an error after a successful write. Missing or changed record bytes stop the story gate with a restore error. I traced per-value secret checking on writes and redaction on CLI reads. I also read the question boundary for live, comparison and night, including a late answer, a repeated answer, and words beside consent. Finding 1 concerns the separate record-write boundary after the consent check. I did not exhaustively replay all cuts across the request’s other stores.

`probe: none -- read-only tools`  
`replacement texts: none`

## Trail

Read Part B and S1–S13 in full, searched the other spec parts for answer, return, mode and cut contracts, and used `input/diff-record.txt` to identify the changed code. Read the six record source files, the CLI, the record schema and reader, the gate rules and stage rows, and the relevant portions of the record and gate tests, free request state, stop, answer and gate code, the shared store and path resolver, `factory/RULES.md`, the sibling map and the story documentation. The Lead reported factory tests passing, zero static-check findings and green CI. I ran no commands or probes and did not verify CI artifacts, CRLF, or ratchet results.

## Part 3, the texts

L-698CWD, part 3, performer texts: **blocker** — six findings block merge.  
`failure_class: capability`

## Findings

1. **Blocking — The first test has no durable handoff.** `input/texts-new.txt:314,323` tells the cases-and-tests performer to write the first test and reply, then tells the next performer to “Run the first test” before directing them to record `tests`. On a harness that hands the next portion to a fresh worker, a cut after writing the test leaves a file that the handoff does not require the writer to identify by path, runner name or command. With several existing test files, the next worker can run the wrong test or write the first test again. S6 explicitly allows a fresh worker. The brief needs to make that checkpoint usable from the record.

2. **Blocking — Two valid check modes reach the testing gate without complete instructions.** `input/texts-new.txt:121–122,314` requires links only for checks “marked auto” and directs manual walks only for checks “marked manual.” A project that calls its automated mode `automated` can produce a result and still receive a missing-link refusal. `factory/tools/free/story_gate.go:175–182` requires a link or reason for every mode except `manual` and `person`. For a `person` check, the case page hands execution to the person, while the tester still owes an outcome or reason. The testing instructions need to cover both the open vocabulary and the handoff when the person's result has yet to arrive.

3. **Blocking — The default case format gives the planner and tester incompatible output instructions.** `input/texts-new.txt:77,123` specifies one Markdown file and tells the tester to use the file the plan names. `factory/craft/test-case.md:15` directs that performer to write each case in “its own file,” even when the story plan names a file. With two checks, no project case form and a planned `cases.md`, following the craft page leaves two files and can leave the named file absent. The reporting gate checks the named path and can return work that already exists. The same rule needs to govern the planner, case writer and delivery check.

4. **Blocking — An unconfirmed defect is promoted to a bug before the answer.** `input/texts-new.txt:131–132,332` says that a look which finds something “becomes a bug when the page on bugs has come,” then tells the tester to write bugs from the looks. Take an observed cancellation state whose intended behaviour neither the ticket nor the other sources settles. In live mode the answer can arrive after testing has moved on. In comparison and night there may be no answer during the run. The brief gives the observation an unconditional promotion and separately says to ask and go on. A performer can file the suspected defect and supply the observation as proof before anyone has established the expectation. S8 and the schema's `bugs.rests_on` require the brief to distinguish proof of what happened from the source that says it was wrong.

5. **Blocking — A late answer can leave the old verdict with no durable account of what changed.** `input/texts-new.txt:407,410` says to change the affected check, test or bug and asks for a finding only “If nothing changes.” The reopened reporter then has to match each numbered answer against the newest rows. If the person says an alleged bug is intended, the tester can end the bug, revise the test and stop after the rerun without leaving a live account keyed to the question. A fresh reporter can see the new outcome yet be unable to tell which reply caused it or which evidence to open. `factory/tools/free/run.go:460–476` skips the file-based answer check for the testing step, whose record gate instead checks `answers` against checker returns. The late-answer instructions need a durable account for each supplied answer, including an answer with no effect, so a replay or a second answer can be distinguished from work already taken in.

6. **Blocking — The overflow entry can point to a questions file the user declined.** `input/texts-new.txt:278,289` permits the final message to carry the detail when there is no questions destination, but the overflow entry must name “the file that holds them all.” With eleven unresolved questions, a capped report format and a valid `delivery` row declining a questions file, the performer must invent a destination or produce a numbered closing list that points nowhere. The brief needs the same usable fallback for the report and the numbered list, so an answer to a question beyond the displayed entries can still be placed.

7. **Non-blocking — Shared craft assigns a review to a role the story never runs.** `factory/craft/check-selection.md:73` and `factory/craft/stand.md:16` assign the sequencing judgment to the plan's critic. The story sends the plan from its performer to the person, then to testing. On a shared stand with one mutable account, this leaves the planner expecting a review before execution that the stage table never hands out. Keep the serialization rule and identify who applies it on the story route.

## Seam and class notes

`class completeness:` Followed the brief through its writer, the next performer and the gate. Checked existing and absent project forms, known and unfamiliar modes, human execution, unanswered findings, a fresh worker after a cut, and a declined output destination.

`one road:` The stage table keeps both routes in one table. Findings 2, 3 and 6 require the texts to agree with the existing schema, craft and gate contracts. The shared serialization rule still serves both routes.

`otherwise:` An unfamiliar mode keeps its name and is asked for a link. A suspected bug can remain unresolved. The seventh delivery kind is supported by the schema and path check, but the six-item planner brief leaves that extension implicit. A malformed record is a refusal case, distinct from a readable record with open work.

## Spot-checks

I traced the live stop with a substantive answer beside consent, the comparison and night carry paths, an unreadable record, a cut at the first-test handoff, and a late closing-list answer. For the stop and unreadable-record cases I checked the specified consumer and error direction. I did not verify recovery at every write boundary or replay duplicate replies. I checked the free route's stage rows and the supplied shared craft changes. A full free-route regression review is outside this verdict.

`tests:` The Lead reports passing factory package tests, zero static-check findings and green branch CI. I did not independently verify those runs, test coverage, line endings or ratchets.  
`probe: none -- Read, Glob and Grep only.`  
`replacement texts: none`

## Trail

Read Part C and S1–S13, both supplied text exports, `factory/RULES.md`, the record schema and gate rules. Searched Parts A, B and M for stops, cuts, unfamiliar modes and the measurement mode. Read the relevant sections of `factory/tools/free/{brief,flow,run,back,story_gate}.go`, the shared ask row in `factory/data/assignments.yaml`, and the sibling map.

## Part 4, the free request and the pages

L-698CWD, part 4: **blocker** — two failures in stop handling, a misleading dashboard metric, and a duplicate reader.  
failure_class: capability

## Findings

1. **Blocks merge — a restart can ask for a permanently lifted stop.** In `factory/tools/free/stop.go:76`, `openStop` returns early for an existing unanswered stop. The standing preference is applied only after `writeQuestion`, at `stop.go:96–112`. In live mode, take a project with a valid `stops.story_sources=lifted` row and cut the request after `questions/<n>.json` is written but before the `carried` row is appended. On the next `free next`, `openStop` finds the existing question and skips the lift. `ask.go:713–720` then parks on it. The person must answer a stop they already lifted, contrary to `docs/story.md:59` and A7. The same cut on an ordinary live stop correctly recovers by parking. Comparison, night, and live after `without` instead use the unattended path to carry the question. Apply the standing preference to the recovered open stop through the existing question road.

2. **Blocks merge — a second reply to a current stop can be recorded and omitted from the correction turn.** `factory/tools/free/ask.go:523` accepts another reply to the current stop. `consumed` at `ask.go:170` tracks the question number alone, and `partition` at `ask.go:740` excludes a question as soon as any brief has carried that number. Give correction A, run `next` to hand the correction brief, then give correction B before that brief finishes and before a replacement stop exists. The brief already handed contains A. The next `next` treats the number as consumed, and `stop.go:76–87` can open a replacement stop over a record that reflects only A. This breaks the promise that the step takes the person's words in before asking again (`docs/story.md:53`). Two replies recorded before the first handout reach the same turn. An answer to a superseded stop is refused, and a late answer after the gate belongs in later briefs. The regression case is the interval between handout and gate. Track delivery of the reply in that interval.

3. **Blocks merge — the dashboard loses a return at a week boundary.** `factory/tools/dashboard/factory.go:195` adds a `check_return` at its own timestamp to `returns` alone. `trends.go:595–600` buckets returns and hand-ins independently, and `trends.go:619–623` shows a share only if that week has a hand-in. Cut after the last checker's gate in one reporting week and resume in the next. If the check return is the only event in the second week, the return exists in the request's Factory card but disappears from the weekly series. If the second week has one unrelated hand-in, that hand-in becomes the denominator. The ordinary `gate_return` path records both contributions together. Keep the story return and the form return distinguishable as Part A §6 requires, and define the weekly numerator and denominator over the same population.

4. **Blocks merge — the dashboard and runner decode the persisted flow independently.** `factory/tools/dashboard/factory.go:254` scans `start` rows and asserts a string. `factory/tools/free/flow.go:19` finds the last `start` and decodes `flow` separately. Both agree on the shipped string and on old starts with the field absent. A future compatibility change to decoding in either place can leave the same request on the story walk while the dashboard reports its plan as missing, or the reverse. Share the start-row reader. The stage table's `rows.flowOf` answers a different question about route membership and should stay with that table.

5. **Page fixes — align the instructions with the executable paths.** `factory/START.md:31` says to send the reply to “each part.” For the last tester part, `replyDue` excludes the reply and the program prints no reply instruction. `docs/story.md:40` gives the correct boundary. The same START paragraph should distinguish a story checker's last part from a free checker page, whose reply remains due. At `START.md:34`, the emergency-stop exceptions omit `factory record load`, which the command table permits through `recordReadOnly`. An agent following the page can withhold an inspection that works while stopped. Finally, `docs/story.md:71` presents a test link as mandatory for every non-hand check. `story_gate.go:175–182` explicitly accepts a link row giving the reason no test proves the expected result. The page should show that route.

## Seam and class notes

**Free requests — fit on the paths traced.** I compared the five changed performer rows with Part C §2.8 and followed `%(aim)s` into `fill.shared`. `newRunner` filters by the flow on the start row, and `slots` selects the role by position in the free-only table. An old request without a flow still plans as a free request, and the final brief of a checked request still resolves to `free_final` with the story rows present. I also traced the onboarding branch and the free checker's reply requirement.

**One road and duplication — blocker, finding 4.** Both walks share stage data, question storage and the parts feed. Host registration reads `qa-story` from the command table and applies the same profile or plain-word fallback, including package-path substitution. **Code quality — blocker, findings 1–3.** Recovery and reporting each lose an association the reader needs. **Class completeness.** I walked ordinary and lifted stops, the three modes and `without`, first and successive replies, current and superseded question numbers, and form versus checker returns in the dashboard. The fixes belong at the shared readers and transitions named above.

**Otherwise and variety.** An unfamiliar installed flow word has a refusal with the known words. A removed flow has the previous-version and stop doors. An unreadable story record fails runner construction before `endWaiting`. An unfamiliar check mode still owes a link and has the reason route. An unreadable knowledge store lifts no stop. The free request keeps its own scope, and the unnamed harness gets the command fallback. The free-agent comparison remains unverified here.

## Trail

Read the worker and critic rules, `forge/BOOT.md`, the relevant `forge/FACTORY.md` and `forge/COORDINATOR.md` sections, `factory/RULES.md`, the sibling map, Parts A–C and the seams, and both input files. Compared the changed README, START, free-request, story, install and knowledge passages with their readers. Cross-checked the dashboard page, the stage and command tables, and the relevant `free`, `rows`, `knowledge`, `host_adapter`, `pages_check`, dashboard and record CLI code.

**Tests and probe.** Read the free-beside-flow and unreadable-record cases in `flow_test.go` and the stop and lift cases in `stop_test.go`. The Lead reported passing factory package tests, zero static-check findings and green branch CI. I ran no commands or mutations. I did not verify test killing power, full test coverage, CRLF, ratchet deltas, per-commit `docs:` lines, invariant declarations, or every write boundary in the record internals. No replacement text supplied.

## Marks of the Lead (28.12.2026)

Each finding reread at its source at a9dc37249; the fixes are the commits e8c97ead2 and the one after it on `w/story-road`. 20 findings: 15 real and fixed (two of them name one defect twice), 1 false, 4 taste, which here means true or partly true and not fixed. The five not fixed (1.4, 2.1, 2.3, 4.3, 4.4) were ruled by the Architect in D-166CWD.

1.1 real, for a stop: `ask.go::consumed` read the question's number and not the count of replies, so words said while the step worked on the first ones reached no step. Fixed there, with a test. For the final list no fix: `part_final_again` has the report name an answer missing from the rows as not taken in, so nothing is lost in silence.
1.2 real: `stop.go::openStop` returned at an open stop before the standing word was read. Fixed, the cut is a test.
1.3 real, and the same on the free road: a reply to a part not handed out was stored. Fixed on both by `next.go::givenOut`, tests on both sides.
1.4 taste, left by D-166CWD: true as read, `next.go::saidPart` now goes through `run.go::newRunner`, which reads the craft index before the reply is written. `next` builds the same runner, so with that index unreadable the request cannot go on anyway; the refusal comes before any write, and the reply is given again after the repair.
2.1 taste, left by D-166CWD: true as read. `record_cli.go::fromFile` asks `free.StepOf` first, and `storage.go::edit` takes the record's lock after it and does not ask again. It needs `next` to pass the gate between the two, while the performer's own command still runs; the road runs `next` after the performer's turn has ended. The cost if it happens: at the two steps with a stop, a row changed after the consent, under its author, which no later stop shows. A second look under the lock alone would not close it: the gate reads by `story.Load` and takes no such lock; closing it means the gate and the writer share one. Closed in text instead: `START.md` (Work on one request) says to ask for the next step only when the subagent has ended its turn, and the command `qa-story` sends its reader to that section; the print of each hand-out ends with "When the step is done: factory free next"; the section on the record in the six story briefs of `data/assignments.yaml` says to leave none of its commands running. Before this round neither place said so (searched with a control word that was found). The fourth pass looks for a case: runbook, step 10.
2.2 real: a row with `answers` and no `text` settled a returned finding. Fixed in `story_gate.go::askAnswers`, with a test.
2.3 false: `fields.go::onRun` compares the ending with `finished` without regard to case, so `FINISHED` is that word and no unfamiliar one. Every other word, known or not, still asks a pass for evidence, as part B says of an ending other than `finished`.
2.4 real: `load --open` left out `takenProblems`. Fixed: `openAt` calls the gate's own `problems`; seen in the walk's test.
3.1 real: the reply of the first test now gives its file, its name and its command.
3.2 real: the text asked links of checks "marked auto", the gate of every mode but manual and person. The text now says the latter, and what a check for a person gets until the result comes.
3.3 real: `craft/test-case.md` could be read as a file a case even in a story. Reworded: all in the file or folder the plan names.
3.4 real, in wording: a look "becomes a bug when the page on bugs has come". Now: whether it is a bug is settled then, by that page, which asks for a source.
3.5 real: one `findings` row for each answer taken in, by the question's number.
3.6 real: the last entry of the list pointed at "the file" also where there is none. Now it points where step 3 of the same brief puts them.
3.7 real: two shared pages named the plan's critic, whom a story does not have. Now: whoever judges the plan.
4.1 real: the same as 1.2.
4.2 real: the same as 1.1.
4.3 taste, left by D-166CWD: true as read, `dashboard/factory.go::found` adds a `check_return` to the returns and not to the hand-ins. `back.go` writes that row in the same `next` that writes the last checker's gate, a hand-in; only a cut between the two, with the retry in another week, parts them. Then one weekly bar lacks a return or counts it over that week's other hand-ins; the request's own page shows it.
4.4 taste, left by D-166CWD: true as read, `dashboard/factory.go::flowOf` and `free/flow.go::flowOf` both take the `flow` of the last start row. The dashboard reads every kind of these rows by its own hand (`onboarding` beside it reads `onboard` of the same row), and the two packages have two row types; one shared reader is possible, since `free` imports `dashboard`, at the price of a conversion at each call for a read of one field.
4.5 real, all three: the last part takes no reply (`START.md`), `factory record load` answers under a stop (`START.md`, and its sibling `docs/safety.md`), a link may be a reason (`docs/story.md`).
