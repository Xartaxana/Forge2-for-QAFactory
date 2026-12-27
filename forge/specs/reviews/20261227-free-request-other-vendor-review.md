model gpt-6.2-sol (requested; the served model is not reported), reviewed commit dcb4e5b526bb, sessions spent 5, parts not read: none

# Other-vendor review of the free request package `factory/tools/free/` (t-11136YTF)

A trial run on the owner's word of 27.12.2026, by `.claude/skills/other-vendor/SKILL.md`: the Codex host's critic model
read the package in five parts by area, one session a part, file tools only. Every finding was then reread at its
source by our critic, one task a part; its marks stand under each part, one line a finding, and the whole check is in
the marks file named there. The run's record and price: `measure/runs/20261227-other-vendor-free-request/README.md`.

Counted over the mark lines below: 27 findings claimed; real 22, false 1, taste 4. Two real ones repeat another part's
point (part 4 F1 is part 1 F2; part 5 F2 is part 2 F5), so 20 distinct real points:

- 6 new, blocking by our rules: part 1 F4 and F5, part 2 F4, part 3 F1, part 4 F3 (its first claim) and F5;
- 5 new, not blocking: part 2 F2 and F5, part 4 F2, part 5 F3 and F5;
- 3 known in part, with a new effect: part 3 F2, F3 and F4;
- 6 already known to a spec, a review or the work list: part 1 F1 and F2, part 2 F1, part 3 F5, part 4 F4, part 5 F1.

The other vendor called 22 of its 27 findings blocking; our critic's reading blocks on 6. Its proposed fix was wrong
or unsafe as written for part 2 F2 and F4 (the marks say where the fix belongs).

Session 2 ended with the adapter's exit 17 and no result; its answer was taken by hand from the vendor's session file
in the exam home and is `unproved: exit 17` (the README says what the session file shows).


## Part 1: the launch of a stage, the next step and the cost ceiling (run.go, next.go, ceiling.go)

Session: exit 0, 265.4 s; the review as the session gave it:

> Part 1 at `dcb4e5b526bb`: blocker — 5 blocking findings and 1 nonblocking finding. `failure_class: capability`.
>
> Q1 Spec fit: blocker — a stopped request can stay open in the journal, and a checker can panic when its recorded position no longer fits the plan.  
> Q2 Unspecified inputs: blocker — overlapping `next` calls can both commit the same transition.  
> Q3 Seams: fit for the snapshot — CLI argument checking, project opening and the global stop check use the existing command wrapper. The transition fixes need the rows and journal seams.  
> Q4 Class completeness: blocker — the interruption findings cover brief hand-out, return collection, gate leftovers, doubt collection and final saving.  
> Q5 Tests: blocker — the existing recovery rows cover useful checkpoints but miss the write boundaries in F2. Killing power, branch test budget and red-before output were unverified.  
> Q6 Duplication and consistency: blocker — `run.go::deadEnd` independently appends a terminal `stopped` row. The existing ending path uses `save.go::closeEnded` through the state claim. Reuse that ending path for automatic stops.  
> Q7 Code quality: blocker — `next.go::needSaid` indexes the plan using persisted coordinates before handling the reader’s error. F4 gives a reachable failure.  
> Q8 Hygiene: CRLF and release-text history unverified in this read-only export.  
> Q9 Ratchets: baseline changes and clone-ratchet output unverified. No base diff was supplied.  
> Q10 Architecture: blocker — the AR-1 data-driven stage and ceiling paths are visible in `predicate` and `tallies`. Continuity fails between the `stage_start` producer and `gateHanded`, and between the gate row and its leftover reader.  
> Q11 Role judgment: fit on the traced paths — the code checks artifact shape and budget. The keep-or-undo choice remains the person’s.  
> Q12 One road: blocker — automatic and explicit endings diverge at the journal. Ordinary stage hand-outs share `hand`.  
> Factory node: blocker — stage dispatch reads no harness name, and the design gives a harness without subagents the same `next` flow. A free agent can recover from a changed plan without the panic in F4.  
> VARIETY: blocker — an unknown counter produces a named “not counted” line in `status`, while a checker position the current plan cannot resolve produces a panic.  
> Otherwise: an unrecognized ceiling counter stays visible without comparison, an unknown ceiling-stop mode can resume with `go_on`, and a missing checker reply has a `said` door. A recorded page outside the current plan has no recovery door.  
> Probe: none — the export provides read tools only.  
> Replacement texts: none.
>
> ## Findings
>
> 1. **Blocking — `next.go::hand`. Two callers can issue the same hand-out.** Start a request and run `next` from two chats before either writes its first `stage_start`. Both may read the same rows, pass the first-brief ceiling check, write the same brief filename and append attempt 1. `appendRow` serializes the appends but checks only whether the request ended. Both callers can receive a launch instruction, and the ceiling counts both rows. Traced through `next → leadOn → hand → appendRow → mayWrite`. The frame plan’s stage order and the emergency-stop r4 N3 hand-out count require one committed transition. Use a request-scoped transition claim before either caller writes the brief or commits the gate. A stale contender should get the current state and its continuation door.
>
> 2. **Blocking — `run.go::giveBack`, `doubtOnce`, `saveOnce`. Recovery markers leave gaps on both sides of collection.** Interrupt after `gate_return` is appended and before `collect.Return`. On restart, `returnKept` suppresses collection and the agent gets the return without the collector entry required by W-675LOQ. Reverse the order and the sibling risk appears in `doubtOnce`: a cut after `collect.Doubt` succeeds and before `doubted` can write the entry again. `saveOnce → save → pathLine` has the same gap between the path file and `PathEnd`, before the journal guard can see an end. Traced through those functions. Give each collector write a stable identity tied to the request and its gate or attempt, and make retries finish the missing write or marker. `TestGateReturnIsKept` truncates rows after collection already happened. `TestDoubtAfterACutStep` removes the collector file, and `TestEndPrintAndSaversRunOnce` leaves `saved` intact. Those fixtures exercise adjacent checkpoints.
>
> 3. **Blocking — `run.go::overGate` and `left`. Recovery can count a debt for the wrong problem.** A T2 gate records problem A and writes its debt. Before the next hand-out, its `problems` field becomes unreadable and the work record is repaired for A but now fails with B. On `next`, `overGate` recomputes B as required, then `left` skips B because there is already one debt after the gate. The request keeps A and never records B. Traced through `leadOn → overGate → problems → left`. The runner-ways-out spec L-498LOQ requires recomputation for unreadable problems and forbids losing a debt. Match existing leftovers by stage, group and problem identity, preserving multiplicity. Cover the planner’s debt and dropped-ID siblings in the same fix.
>
> 4. **Blocking — `next.go::gateHanded` and `needSaid`. A readable replacement plan can strand an in-flight checker.** Hand out checker 1’s page 2, then replace `plan.json` with readable JSON containing only one page in that group. `readPlan` succeeds. `needSaid` evaluates `Pages[1]` before checking `err` or printing the missing-reply door. Removing the group entirely fails earlier inside `saidPages`. Traced through `gateHanded → readPlan → needSaid → saidPages`. `factory/RULES.md` requires an unresolved gate input to be named and routed to whoever can repair it. Validate the persisted checker and page against the plan before any indexing. Share that bounds check with `writeSaid` and name the in-flight brief and inconsistent plan in the refusal.
>
> 5. **Blocking — `run.go::deadEnd`. An automatic terminal stop can leave the journal open.** In a real session, reach a ceiling in comparison mode. `stopAtCeiling` calls `deadEnd`, which appends `stopped` and returns `errStop`. `next` prints the stopped state. A later call refuses the closed request, so it cannot reach the savers. The same branch handles a twice-failed planner in night mode. Traced through `ceiling → stopAtCeiling → deadEnd → next` and compared with `save.go::closeEnded`. The request-quality draft Q7 and A50 K1 require an ending before the savers to close the journal and name any failure. Route automatic terminal stops through the existing guarded ending operation and preserve the ceiling metadata on the stop row.
>
> 6. **Nonblocking — `next.go::next`. A refused checker advance can register the chat for cost accounting.** From a new chat, call `next` while a checker reply is missing. `goOn` runs before `gateHanded → needSaid` refuses. The continuing-chat-money spec item 2 places the registration after refusals. Traced through `next → goOn` and `leadOn → gateHanded → needSaid`. Move the registration behind the checker and package preconditions, keeping the journal failure advisory. The checker `said` path already registers after a successful write.
>
> ## Seam and class notes
>
> The write-order findings share the request record as their recovery authority. A cut after the brief file but before its row can reuse the filename. A cut after the row but before output leaves a brief that `status` can name. The collector cases need a durable identity because the row and the collector file can disagree on whether the write happened. The leftover case needs an identity for each problem for the same reason.
>
> ## Spot-checks
>
> `TestNextWalksTheRoute` and `TestNextPagesAndSaid` give positive controls for hand-out order and checker replies. `TestCeilingStopsAndGoesOn`, `TestCeilingSamePlace` and `TestCeilingModes` cover the ceiling boundary and resume position. The mode test asserts the stop row, while `TestEndingBeforeTheSavers` asserts journal closure on explicit `resume --choice stop`. The automatic journal closure in F5 falls between those assertions.
>
> ## Trail
>
> Read whole `run.go`, `next.go`, `ceiling.go`, their three matching test files, `project.go`, and both `input/` reports. Read the relevant sections of `main.go`, `state.go`, `save.go`, `gates.go`, `feed.go`, `ask.go` and `free.go`. Cross-test coverage was sampled through direct reads and search of the brief, ask, changes, onboarding, entry, prints, saver and stub tests. Read targeted passages from the supplied plans, drafts, factory design and rules, plus the runner-ways-out, emergency-stop r4, continuing-chat-money and cut-request specs and the gate-return re-review.
>
> The attached `go vet` output is `exit 0`. The attached local `go test` timed out after ten minutes. The attachment reports success for the Go jobs in CI run `52023414203` for this commit. No command, probe or test was independently run.


Marks of part 1 (our critic t-11138YTF; the whole check: `forge/specs/reviews/20261227-free-request-other-vendor-marks-1.md`):

- F1: real (known: `forge/specs/20261223-cut-requests-draft.md`, section 5, row "one request led from two chats": "both may do the step twice ... code cannot know") -- `free/next.go::hand` reads the rows, then writes the brief, then calls `appendRow`, whose locked check (`state.go::mayWrite`) asks only whether the request ended. Probe: two `next` started together on a fresh request, 10 of 10 times both got "Give this brief file to a subagent", with two `stage_start` rows, both attempt 1, both `briefs/1-free_plan.md`. One after the other, the second caller is warned ("do not start a second one"); at the same instant nobody is.
- F2: real (parts b and c known: `forge/specs/reviews/20261217-t-10387LOQ-free-ne-rereview-2.md`, Rulings (a) 2 and (b), ruled droppable, one node proposed; I found no work-list record of it. Part a not known) -- probe, three cuts:
- F3: taste -- the mechanism is as described, but its state is written by no code, and the count is the spec's own choice. `run.go::left` skips as many problems as there are `debt` rows after the gate. Probe: the gate row's `problems` replaced by hand with `"x"`, `work.json` replaced so that the gate finds two other problems: the first of them gets no debt. With the row left readable, the recorded problem stands and nothing is lost.
- F4: real (not known: the specs and reviews that name `needSaid` or `gateHanded` never speak of a plan that shrank after its gate, nor of a panic; the work list names neither function) -- `next.go::needSaid` evaluates `r.plan.Checks[n-1].Pages[p-1]` in the `if` header, before `err` is looked at; `feed.go::saidPages` indexes `Checks[n-1]` with no check. Probe with page 2 of checker 1 handed out: plan cut to one page: `index out of range [1] with length 1`; group removed: `index out of range [0] with length 0`. `free said --page 2` then refuses and sends the agent to `free next`, which panics again: a loop with no door. With the plan put back the request goes on; nothing is lost.
- F5: real (not known: a grep of `forge/specs/` and the work list for comparison or night beside `path_end`, `closeEnded` or an open journal gives nothing on it) -- `run.go::deadEnd` writes `stopped` through `appendRow` and never calls `save.go::closeEnded`; its one non-test caller is `free.go::endRequest`. Probe with a real session id: a ceiling in `comparison`, a twice-failed plan in `comparison` and in `night`: each ends `stopped` with 0 `path_end`, no note, and `factory journal tickets` lists it `open`. `next` and `resume --choice stop` both refuse it as ended, so nothing can close it later. Control: the same road to `done` gives 1 `path_end` and `ended`.
- F6: taste -- true as a fact: probe: chat B's first `next` is refused for a missing checker reply, and the journal gains `free_on` for chat B. But this is the place the spec chose. `20261223-continuing-chat-money-spec.md` item 2 says "after the request was found and its refusals passed, before the work of the command"; `goOn` stands after `refuseRunnerLed` and `agentLed`, and `needSaid` belongs to the work (gating the step in flight). Moving it would cost something: `journal.GoOn` writes nothing once the request has ended, so the chat whose `next` finishes a request would lose its mark (`free.go::endRequest` calls `goOn` before `closeEnded` for this reason). Nor is the count wrong: chat B named this request and is told to bring its reply.


## Part 2: the gates (gates.go)

Session: exit 17, 158.1 s; the review as the session gave it:

> **Verdict:** `blocker` — 5 blocking findings in the free-request gates at `dcb4e5b526bb`. `failure_class: capability`.
>
> Q1 — Fit to spec: T1 can reject a valid checker group, and T4 can pass a test row that omits its not-run results.  
> Q2 — Direction of error: an unreadable evidence file can pass, and a malformed output entry can be treated as a declared path.  
> Q3 — Seams: the CLI opens the project store and delegates to `free.Run`. The shared exit path dispatches by predicate. Preserve that seam in the fixes.  
> Q4 — Class completeness: walked the sibling file checks, checker-group membership, test-result categories, list readers, and gate replay. The affected siblings are named below.  
> Q5 — Tests: the direct table cites the plan and testing-page contracts. The cited assertions cover missing files, duplicate pages across groups, empty not-run lists, and replay with fixed inputs. They would miss the specific cases below. Killing power, branch test budget, and duplicate rows remain unverified.  
> Q6 — Duplication and consistency: predicate dispatch and the checker-file reader are shared. Gate recovery derives a problem’s category again from mutable input instead of reading the category established by the gate.  
> Q7 — Code quality: the global `seen` list in `checkerProblems` loses the group identity its diagnostic claims. The default in `wordProblems` treats every other result as a not-run result.  
> Q8 — Hygiene: CRLF preservation is unverified in the text export.  
> Q9 — Ratchets: row changes are unverified without a baseline.  
> Q10 — Architecture: the gate producer and replay reader disagree on what the gate row establishes. The row preserves rendered text and replay needs typed outcomes.  
> Q11 — Role judgment: the fixes concern readable files, group membership, record shape, and replay. The tester still judges what evidence proves and what a project’s own result word means.  
> Q12 — One road: keep launched and agent-led requests on the shared exit checks. Apply the evidence and replay fixes there.  
> Factory node — The gate dispatch and page ties consume capability data. The review did not run a fixture for an unlisted harness or a free-agent comparison.  
> VARIETY — An unfamiliar test result can remain visible under its own name. It cannot establish that the row accounts for a not-run test.  
> otherwise: an unfamiliar route gets a T1 form problem, an unfamiliar nonempty target weight is accepted alongside a `main` target, an unfamiliar result can satisfy the wrong count, and an unavailable knowledge index can change a recorded gate outcome.  
> class completeness: file readability across T2 and T4, duplicates within and across T1 groups, test-result count reconciliation, malformed output elements, and replay of form problems, debts, and dropped IDs.
>
> ### Findings
>
> 1. **Blocking — `factory/tools/free/run.go::overGate` reclassifies a recorded knowledge leftover as a plan failure.** Take a valid plan that still names `KN-999` after the one return, with a nonempty live knowledge index that lacks the ID. Interrupt after the `gate` row is written and before `knowledge_dropped`. If the index is empty or unreadable at takeover, the same recorded sentence now becomes a form problem and the request enters `dead_end`. An uninterrupted exit writes the dropped-ID row and proceeds. The free-stages amendment, NG and N4a, requires the latter outcome, and `forge/FACTORY.md` reserves this dead end for plan form. Persist the ordered problem categories and payloads in the gate row and replay that snapshot, with an explicit compatibility path for older rows. **Traced** through `gate → overGate → problems → exitProblems → droppedKnowledge → split → left → planLeft`.
>
> 2. **Blocking — `factory/tools/free/gates.go::isFile` accepts evidence the stage cannot open.** Use an in-project `out/proof.txt` whose metadata the stage can stat but whose contents it has no permission to read. A T2 `done` row citing it passes `evidenceFault`. T4 uses the same helper for both an answer file and a defect file. `factory/RULES.md`, “The gate boundary,” requires code to establish that evidence opens. The smallest shared fix is to require a regular file that can be opened through the project-confined reader and keep the existing repair instructions for evidence and defect paths. **Traced** through `gateWork → evidenceProblems → evidenceFault → isFile` and `gateSave → isFile / defectProblems`. The permission state is a proposed fixture.
>
> 3. **Blocking — `factory/tools/free/gates.go::wordProblems` lets an unrelated result satisfy `not_run`.** Give T4 a test row with `"not_run":1` and `"list":[{"result":"unknown"}]`, with the rest of the save record valid. The row has one list item and zero passed or failed items, so the equality used to detect missing not-run entries is false and the gate reports no problem. The testing-page follow-up, item 20, calls for a return when the count is positive and the list has no `not run` entry. Recognize the trimmed, case-insensitive form explicitly. Preserve unfamiliar result words for display. One recognized entry can still cover a group skipped for the same reason. **Traced** through `runner.exitProblems → gateSave → shownProblems / countProblems → wordProblems`.
>
> 4. **Blocking — `factory/tools/free/gates.go::checkerProblems` reports one checker as two.** For an otherwise valid grouped plan, give its only checker `["forms","forms"]`, with `forms` in the craft index. The second occurrence produces “page 'forms' is given to two checkers” and can end planning after the return. The free-stages plan A2 check 14 is about assignment to two groups. Track the first checker number for each page and report a conflict only when another checker owns it. **Traced** through `readPlan → checkPlan → checkerProblems`. The existing cross-group test should still fail for its intended reason.
>
> 5. **Blocking — `factory/tools/free/gates.go::readPlan` converts an invalid `outputs` item into a usable pathname.** With `"outputs":[5]`, `strs` emits `5 (not a string)` and `readPlan` discards the type error. A changed regular file with that literal project-relative name can therefore enter `made` and skip the keep-or-undo question. The free-fixes spec N2 §§3.1–3.3 gives an undeclared or malformed output the question path. Retain the actual string entries and exclude non-string entries from matching. Keep diagnostic placeholders out of path data. **Traced** through `readPlan → strs → exitChanges → madeHere`. The filename collision is inferred from the literal conversion and match call.
>
> ### Seam and class notes
>
> Readable but torn stage records reach `readObject` and get a form problem. A missing stage-owned file on the led road can trigger `handCut` before the gate spends its return. After a recorded T2–T4 gate, replay uses the recorded problem text and skips debts already written. The T1 case in finding 1 differs because replay rebuilds the categories from the current store. The existing replay tests vary which rows were written before the cut and also exercise unreadable problem fields. They keep the knowledge inputs fixed.
>
> ### Spot-checks
>
> The attached `go vet` output records `exit 0`. The attached Windows `go test` run timed out at Go’s ten-minute limit. `input/go-test.txt` reports green Go jobs, including staticcheck, for CI run `52023414203` at the reviewed commit. Those results are from the attachment. No command was rerun in this read-only session.
>
> `probe: none -- Read, Glob, and Grep were available. The mutation runner and control execution require a command tool.`  
> `replacement texts: none`
>
> ### Trail
>
> - Read whole: `factory/tools/free/gates.go`, `factory/tools/free/gates_test.go`, `input/go-vet.txt`, and `input/go-test.txt`.
> - Read in part: `factory/tools/free/{run,next,changes,save,state}.go`, the replay cases in `run_test.go` and `next_test.go`, and the output classification case in `changes_test.go`. Read the command registration and dispatch in `factory/cmd/factory/main.go` and the store wrapper in `project.go`.
> - Consulted the gate, continuity, and variety passages in `factory/RULES.md` and `forge/FACTORY.md`, the free-stages plan A2, nodes NG and N4a, the amendment, both named December 19 drafts, and the free-fixes spec N2. Read the testing-page follow-up items 15, 19, and 20 beyond the manifest because `TestWordProblems` cites that contract.


Marks of part 2 (our critic t-11139YTF; the whole check: `forge/specs/reviews/20261227-free-request-other-vendor-marks-2.md`):

- F1: real (known: forge/specs/20261218-runner-ways-out-spec.md, 1.6 and D3) -- run. A plan naming KN-999, the rows cut right after T1's `gate` row, then `next`:
- F2: real -- run. A file with read denied (icacls): `os.ReadFile` fails, `evidenceFault` returns "" (pass); a missing file gives "is not a file here" (control). `isFile` is `os.Stat` and "not a folder". `gateSave` (`answer`) and `defectProblems` call the same function (read).
- F3: taste -- run and read. The behaviour is as described: `not_run: 1` with `[{"result":"unknown"}]` gives no problem; `[]` and `[{"result":"passed"}]` are returned (controls). It is a choice the spec made knowingly. Testing-page item 20 first asked for a "not run" entry, and the code of 278ee452 did that (`results["not run"] == 0`). Commit f5e2bf11 replaced it by spec 20261224-factory-blocks-spec.md, 3b, which stands where it differs from the spec's earlier sections: "A test's `result` that is neither passed nor failed counts as not run". The code says so in its comment ("any other word is a not-run word"), and `TestWordProblems` pins it with "skipped" and "blocked". The review read that test file whole, did not name the row, and cites the older item only. Its fix would return a correct record that says "skipped" and turn that row red.
- F4: real -- run. One checker with `["forms","forms"]` gives "page 'forms' is given to two checkers"; `["forms"]` gives nothing (control). `checkerProblems` adds each page to `seen` inside the same checker's loop. The citation is right: free-stages plan A 2, check (14), is "a page in two groups". The behaviour came with the spike's `stages.py::gate_plan` (fd35e9c), which has the same loop; no spec or work-list record names it.
- F5: real -- run. With `"outputs":[5]` and changed files `5 (not a string)` and `5`: `made` is `["5 (not a string)"]`, `left` is `["5"]`. `readPlan` drops the `ok` of `strs`, and `madeHere` matches the placeholder as a path. The citation is right: free-fixes spec 3.6, "Every doubt ends in the question", with "a number" among its adversarial inputs; 3.1 prices a malformed field at a question.


## Part 3: the questions to the person and their answers (ask.go, answers.go)

Session: exit 0, 253.3 s; the review as the session gave it:

> Part 3, questions and answers at `dcb4e5b526bb`: blocker — four blocking findings and one nonblocking finding.  
> failure_class: capability
>
> ## Standing questions
>
> - **Q1 Spec fit — blocker.** A closed request can still change standing permissions, an interrupted permission reply can change the order of decisions on retry, and a damaged question can be mistaken for a question that does not block the stage.
> - **Q2 Unspecified cases — blocker.** The permission log and answer file can disagree after a failed write. A subsequent `said` checks only the answer file before accepting an option.
> - **Q3 Seams — fit for the snapshot reviewed.** The CLI dispatches through `project(free.Run, true)`. Knowledge citations use `knowledge.Answers = AnswerOf`, and `AnswerOf` reads the question record without reading the knowledge store back.
> - **Q4 Class completeness — blocker.** The findings cover ordinary replies, permission options, exit options, and the shared question reader. The permission regression needs both `allow` and `deny`, including an overlapping decision between attempts.
> - **Q5 Tests — blocker.** `TestBanRefusalsAndKeepClosed` exercises a failure before the permission row commits. The failing sequence is after that commit. `TestAskAndSaidRefusals` checks late prose, and `TestExitQuestionKeepAndUndo` accepts the reissued question without checking the contradictory continuation prompt. The expected behavior comes from NQ, safety N2, and the fixes spec’s exit edges. Probe strength and test volume remain unverified.
> - **Q6 Duplication and consistency — fit for the reader, writer, and resolver paths traced.** `replyHead` is shared by the reader and writer, `AnswerOf` calls `questionsOf`, and `questionFile` uses the shared `paths` resolver.
> - **Q7 Code quality — blocker.** The “a duplicate is harmless” comment in `saidQuestion` contradicts the permission reader’s ordering rule. `readQuestion` also accepts `null` through its JSON-object check.
> - **Q8 Hygiene — unverified.** The available file views do not establish CRLF preservation against a base.
> - **Q9 Shrink-only ratchets — unverified.** The dispatch supplied a snapshot and Go job results, with no ratchet diff or output.
> - **Q10 Architecture — blocker.** AR-9’s continuation door and AR-14’s record ownership are implicated. I traced question creation and reply writing to the wait, brief, and citation readers, and permission-row writing to the standing decision. The ordinary answer-turn and first permission-answer tests provide controls for those paths.
> - **Q11 Role judgment — fit for the choices traced.** Code compares offered tokens, including a label alone. The performer gets the meaning of ordinary replies. F3 concerns the factory’s continuation state.
> - **Q12 One road — fit for project and harness routing in the code read.** Question and answer files use the same path through the CLI and package on the agent-led road. The findings occur inside that shared path.
> - **Factory node — blocker.** For `project differs:`, the person chooses permission scope, route data determines the last stage, and the record paths are package-owned. For `free agent:`, a reissued exit question and an inaccurate account of which reply was used make the factory worse on these cases. The stub exercises the agent-led path. A live run on an unnamed harness remains unverified.
> - **Variety / otherwise — blocker.** Ordinary prose reaches the asking stage, and a permission refusal with unreadable HEAD gives the work-root door. Unfamiliar exit prose gets conflicting directions, and a damaged question with no stage silently falls out of the wait.
>
> ## Findings
>
> 1. **Blocking — `factory/tools/free/ask.go::saidQuestion`, `::saidNext`. A late option changes permissions after the request has ended.** Stop a live request while its permission question is unanswered, leaving the question uncarried. A later `--option allow` passes `optionOffered`, appends a standing permission, writes the answer, and prints that the request has ended. NQ’s closed-state contract keeps late words without acting on them. Safety N2 makes the permission row effective beyond the question’s own print. Refuse closed options on ended requests before the permission append, with the new-request door. Keep the existing late-prose path. Apply the same check to a bare offered word supplied by file. **Traced** through `said`, `saidQuestion`, `optionOffered`, `opened.Add`, and `saidNext`.
>
> 2. **Blocking — `factory/tools/free/ask.go::saidQuestion`. Retrying an interrupted reply can reverse a newer decision.** Suppose `allow` commits to the permission log, then the answer-file write fails. The question still looks unanswered. The person later denies the same scope through another question. Retrying the first `allow` appends it at the end and makes it newer than that denial. An answer file filled to its permitted size with prose can cause the second write to fail even without a process interruption. Safety N2 requires the person’s decision to stand for its scope, and `RULES.md`, *Refusals and doors*, requires interrupted work to preserve valid records. Validate the complete answer write before committing the permission. On recovery, use the existing row’s request and question identity to finish the answer with the recorded option in its original order, refusing a conflicting retry. **Traced** through `optionOffered`, `opened.Add`, `saidWrite`, `writeReply`, and `opened.Standing`/`Allowed`.
>
> 3. **Blocking — `factory/tools/free/ask.go::saidQuestion`, `::saidNext`, `::partition`. Free prose produces contradictory instructions at the exit stop.** With only a keep-or-undo question open, reply “I need to inspect those files first.” `wordsNote` asks for the offered option, then `saidNext` says to continue. `Q.open` sees a nonempty reply, so `next` ends the wait. The exit check sees no keep and creates a new question for the same unchanged set. The fixes spec §3.8 says prose settles nothing, and `RULES.md`, *Text shown to a person*, requires one consistent packet. Keep this exit question pending until an option or carry settles it. Use the same pending state for the `said`, `status`, and `next` doors. Preserve the permission-question path that delivers explanatory prose to its performer. **Traced** through `Q.open`, `waitingOpen`, `wordsNote`, `saidNext`, `endWaiting`, `partition`, and `changes`/`kept`.
>
> 4. **Blocking — `factory/tools/free/ask.go::readQuestion`, `::writeQuestion`. An invalid question record can disappear from the stage wait.** If the only recorded question contains JSON `null`, unmarshalling into the map succeeds with a nil map. The returned question has an empty stage, so `openNums` and `partition` omit it. A process interrupted during exclusive creation can instead leave an empty or partial file. That form raises an error, but another `ask` skips the occupied number and leaves the unreadable file blocking subsequent scans. NQ requires a question record tied to its asking stage, and `RULES.md`, *Continuity between stages*, requires unreadable input to stay visible at the boundary. Validate the object and required stage before returning a question, preserving the legacy optional fields. Publish a complete record with exclusive creation semantics and name the damaged file on recovery. **Traced** through `writeQuestion`, `Store.Create`/`fresh`, `questionsOf`, `readQuestion`, `openNums`, and `partition`. The same reader feeds `AnswerOf`.
>
> 5. **Nonblocking — `factory/tools/free/ask.go::taken`. A legacy brief can override newer delivery evidence.** An older brief row lacking `replies` causes `taken` to return the current reply count immediately. If a later brief explicitly records one delivered reply and a second reply arrives after that brief, the print labels both “reply used.” `RULES.md`, *Identity and evidence*, requires the print to follow the authoritative evidence. Prefer explicit counts for this question when present and use the legacy fallback when delivery remains unknown. **Traced** through `askedText`, `replyPart`, `taken`, and `replyRuns`.
>
> ## Seam and class notes
>
> class completeness: walked the shared reader across plain, permission, list, and exit questions, and checked first reply, repeat reply, interruption, and resume where the paths differ. `AnswerOf` inherits the reader defect in F4. Exit options skip the permission log, so they do not have F2’s split write.  
> replacement texts: none
>
> ## Spot-checks and trail
>
> `input/go-vet.txt` records `exit 0`. `input/go-test.txt` records a Windows timeout at `10m0s` and reports all five Go jobs green for CI run `52023414203` on this commit. I read those attachments. I could not rerun the commands or independently query CI.  
> probe: none — this read-only export exposes no command runner.
>
> Read whole: `ask.go`, `answers.go`, `ask_test.go`, `answers_test.go`, and both input reports. Read relevant passages in the two CLI callers and in `free/{feed,next,state,onboard,run,changes,record}.go`, with the question-related test passages in `ceiling`, `changes`, `entry`, `next`, `save`, and `stub`. Followed the storage and permission calls into `local/store.go` and `opened/opened.go`. Read the relevant passages in the six supplied specs, `forge/FACTORY.md`, `factory/RULES.md`, `forge/BOOT.md`, and `forge/COORDINATOR.md`.


Marks of part 3 (our critic t-11140YTF; the whole check: `forge/specs/reviews/20261227-free-request-other-vendor-marks-3.md`):

- F1: real (not known) -- `ask.go::saidQuestion` calls `opened.Add` with no look at the request's state; `optionOffered` checks only that the question is open. Probe: permission asked, `resume --choice stop` (state `stopped`, no `carried` row), then `said --option allow`. The print is "your words are kept; this request has ended, so no stage reads them", yet `opened.jsonl` holds the `allow` row and `opened.Allowed` for `src/b.go` is true. The bare word `allow` by `--file` does the same.
- F2: real (the retry's second row is a known decision; that it can overturn a later answer is not known) -- probe: a prose reply to question 1 fills its answer file; `allow` on question 1 returns the error "would pass 1048576 bytes", but the row is written and the place is open; `deny` on question 2, same glob, closes it; the same `allow` sent again returns the error again, and the rows are allow, deny, allow: open.
- F3: real (the repeated question is a known choice; the contradicting print is not known) -- probe with prose to a keep-or-undo question. `said` prints "words settle nothing: show them the offered words (keep, undo) once more" and then "recorded; continue: factory free next". `status` prints "answered in words, no option chosen: show the offered words once more" and, below, "answers in; continue: factory free next". `endWaiting` ends the wait and the exit check asks question 2 with the same text.
- F4: real (part b's class is known for another request's record, not for the current one) -- two parts of unequal weight.
- F5: real (known: `forge/specs/20261225-mask-doors-brief.md` B2 items 2 and 3, and D11 in `20261225-mask-doors-lead-decisions.md`: a record with any brief row that has no `replies` prints as before) -- probe: rows with `replies: {1: 1}` and two replies print the second as "not taken in"; the same rows after one old row without the field print "reply used" for both. What the brief does not name is the mixed record, where later rows can tell.


## Part 4: the record, its state and its saving (state.go, record.go, save.go)

Session: exit 0, 214.1 s; the review as the session gave it:

> Part 4, record, state and saving: blocker — 4 blocking findings and 1 nonblocking finding at `dcb4e5b526bb`.  
> failure_class: capability
>
> ### Standing questions
>
> - **Q1 Spec fit: blocker** — interrupted saves can duplicate path evidence or repeat a completed knowledge mutation. A legal append can make the record unreadable.
> - **Q2 Unspecified cases: blocker** — a failed start can leave an open journal entry with no request the user can resume.
> - **Q3 Seams: fit_with_fixes** — retain the shared `local`, `journal`, `collect`, and `knowledge` entry points. Recovery must span the writer and its caller.
> - **Q4 Class completeness: blocker** — the same interruption window affects path files, doubt files, knowledge receipts and onboarding markers. The stage record and request journal also diverge during an interrupted stop.
> - **Q5 Tests: blocker** — `TestEndPrintAndSaversRunOnce` leaves `saved` intact, `TestWorkLearnedAndAnswerRoute` reruns after `path_end`, and `TestStaleKeyNameEndsTheOldValue` saves once. Their expectations come from the saver and continuity contracts, but those fixtures cannot distinguish the failure states in F1–F2. `TestLookupRefusesLikeOpen` exercises an already oversized file. The branch test budget and mutation killing power were unverified.
> - **Q6 Duplication and consistency: fit on the traced paths** — `Open` and `lookup` share `place`. The state writer delegates persistence to `local.Store`, and the saver uses the existing knowledge and collect writers.
> - **Q7 Code quality: fit_with_fixes** — `handed` reports a historical count from mutable live inputs. F5 gives the concrete disagreement.
> - **Q8 Hygiene: unverified** — CRLF preservation requires byte-level evidence from the reviewed tree and its base.
> - **Q9 Shrink-only ratchets: unverified** — the export supplies neither a base diff nor row-level ratchet output.
> - **Q10 Architecture: blocker** — AR-14’s shared writers are present. Their callers can lose the association between a durable effect and the request that produced it. The original commit’s invariant declaration was unavailable.
> - **Q11 Role judgment: fit on the traced paths** — the saver checks source, shape and ownership. The stages supply what the person’s answer means.
> - **Q12 One road: fit on the traced paths** — `ran` resolves route stages through table predicates and uses the shared savers. Legacy runner requests have the stop door specified in plan §16.1.
>
> **Factory node: blocker.** `project differs:` scopes and craft pages come from project and package data. `free agent:` the factory is responsible for preserving the request and its evidence across a restart, which F1–F4 break. `harness:` the traced saving operations use the store and session interfaces. An unlisted harness was unverified.
>
> **otherwise: blocker.** Traced a fresh path with no session ID, an interruption before a real session’s end row, a readable log at its byte limit, a missing stage log after `free_start`, and a live knowledge store changed after delivery. The printed-session journal behavior is documented. The real-session failures below still occur.
>
> ### Findings
>
> 1. **Blocking — `save.go::(*runner).pathLine`.** Interrupt a real-session work request after `collect.Path` creates its file and before `journal.PathEnd` records it. On `next`, `saveOnce` finds no `saved` row and `journal.Ended` finds no end. `collect.Path` creates another file under a fresh name, then `PathEnd` associates only the second with the request. The plan’s A §5 item 8 and node NS specify one path line per request. Give the existing collect writer a stable request-scoped identity so the retry can recover the first file before writing the end. Apply the same rule to `doubt`, keyed to the T1 pass, since `doubted` also follows file creation. **Traced** through `next`, `leadOn`, `stages`, `saveOnce`, `pathLine`, `collect.Path`, and `PathEnd`, and through the sibling `doubtOnce` and `collect.Doubt`.
>
> 2. **Blocking — `save.go::(*runner).writeFact`.** Start with `commands.test=old`, then save a stale row targeting `commands.test` and a replacement `commands.test=make` citing the same valid answer of this request. Interrupt after the replacement is stored and before `saved`. On retry the stale row runs first again. The key lookup now resolves to `make`. `answerRule` allows the write because the cited answer belongs to this request, so the saver stales the replacement and writes it again under a fresh ID. Even a plain fact has a related receipt gap. If interrupted after `Add` and before `knowledge_written`, replay can report a duplicate refusal for a fact that this request actually stored. `FACTORY.md` §7 requires durable, deduplicated knowledge and an end print that shows what was kept from the person’s answer. Persist an operation identity with each knowledge mutation so replay can recover the resolved target and result, then fill in its receipt. Include onboarding’s marker, which currently appends again on replay. **Traced** through `saveOnce`, `knowledge`, `writeFact`, `ending`, `put`, `staleTarget`, `answerRule`, and `MarkOnboarded`.
>
> 3. **Blocking — `state.go::writeRow`, `state.go::claimRows`.** Start with valid JSONL exactly at `journal.MaxRecord`, padded with JSON whitespace. `readRows` accepts it. The next append replaces it successfully with a larger file, which `lookup` and `readRows` then refuse. That takes away `status`, `next`, and `resume`, including stop. The related stop window occurs when `closeEnded` commits the journal end and a later stage-log append fails. The stage record can still offer continuation. Plan node N4b requires a way out of each state, and the request-quality draft Q7 treats the ending as one locked step. Enforce the resulting byte limit in the shared writer, preserve capacity or a recovery door for ending, and publish claim rows as one bounded replacement. Reconcile a committed journal end before allowing another continuation. **Traced** through `appendRow`, `writeRow`, `Store.Append`, `StageRows`, `endRequest`, and `closeEnded`.
>
> 4. **Blocking — `record.go::Open` and `free.go::startRecord`.** Interrupt after `journal.Start` commits `free_start` and after the first page copy, before `request.md` and the `start` row. `status --task` reports missing rows, the open-request scan omits the entry, and another `start` allocates a different ID. Calling `Open` with the original ID collides with the first page. Under `RULES.md`, Refusals and doors, interrupted artifacts with usable data are continued by default. Make an unfinished creation discoverable under its original ID and let initialization finish from verified existing copies. A start that cannot be recovered needs an explicit ending and an explanation. **Traced** through `journal.Start`, `Open`, `Store.Create`, `lookup`, and `openOthers.look`.
>
> 5. **Nonblocking — `state.go::handed`.** Complete a request against an empty knowledge store, then add an unrelated live project row. Repeating `status` can now print `knowledge handed: 0 of 1 rows`. The denominator uses today’s index and excludes only this request’s recorded writes. The amendment’s N4b line describes what was handed, with no line for an empty store. Capture the count at hand-out and report it from that evidence. Older records without evidence need an unknown count. **Traced** through `status`, `view`, `handed`, `knowledge.Index`, and `knowledge.Selected`.
>
> ### Seam and class notes
>
> **class completeness:** Walked creation and lookup, single and multirow writes, stop and journal closure, save and doubt replay, stale targets by key and ID, onboarding markers, and status before and after the store changes. The path replay check also covered the completed file-bearing end, where `endedFirst` correctly skips the second write.
>
> **replacement texts:** none.
>
> ### Spot-checks
>
> `input/go-vet.txt` records `exit 0`. `input/go-test.txt` records `panic: test timed out after 10m0s` and reports successful Go jobs on CI run `52023414203` for this commit. I did not independently verify CI.  
> probe: none — this dispatch supplied read-only file tools.  
> environment check is outside this role's tools -- a tier with Bash is needed
>
> ### Trail
>
> Read whole `state.go`, `record.go`, `save.go`, their three matching test files, and both attached DoD files. Read relevant passages of the six specified design and spec documents and `factory/RULES.md`. Read the CLI dispatch and store setup in `main.go` and `project.go`, the calling paths in `free.go`, `entry.go`, `next.go`, and `run.go`, and the called persistence functions in `local/store.go`, `journal/journal.go`, `collect/collect.go`, and `knowledge/{knowledge,keys}.go`. Read the relevant saver, stop, and interruption cases in `run_test.go` and `onboard_test.go`. Searched the other package tests for calls into this part. That cross-test pass was partial.


Marks of part 4 (our critic t-11141YTF; the whole check: `forge/specs/reviews/20261227-free-request-other-vendor-marks-4.md`):

- F1: real (known: the same point as F2, parts b and c, of `20261227-free-request-other-vendor-marks-1.md`; first named in `20261217-t-10387LOQ-free-ne-rereview-2.md`, Rulings (a) 2 and (b), ruled droppable) -- reread `save.go::pathLine`: `collect.Path` writes the file, `journal.PathEnd` the row; a cut between them makes `journal.Ended` read false on the rerun, so a second file is written. Not probed again: the sibling's probe gave 1 path file, then 2, and 1 doubt file, then 2.
- F2: real (not known: the specs and the NS review say a rerun is safe because "duplicates are refused"; none speaks of a stale row before its replacement) -- probe with a real session, `save.json` holding a stale row on `commands.test`, its new value `make`, and a fact, all citing answer 1:
- F3: real (known in part) -- three claims, taken apart:
- F4: real (known: `20261223-cut-requests-draft.md`, 3.2: "a request with no rows file is not listed (today's rule, 'a cut before Open')", and the same words in `entry.go::look`) -- probe, `journal.Start` and one page copied, then cut: `status --task`, `next` and `stop` say "no request ... its rows file is missing; start it with factory free start"; `status` lists nothing; `Open` with the old id collides with the page; a new `start` works, is not held, and gets another id.
- F5: real (not known: `handed` was corrected twice, `20261216-t-10384LOQ-free-n4b-review.md` finding 3 and its re-review R3, both for rows the request ADDED) -- probe: a request finished on an empty store prints no line; after one unrelated row is added its `status` says "knowledge handed: 0 of 1 rows".


## Part 5: the entry, the brief, the changes, the feed, the onboarding and the modes

Session: exit 0, 247.9 s; the review as the session gave it:

> Part 5, `dcb4e5b526bb`: blocker -- 4 blocking findings and 2 nonblocking findings.  
> failure_class: capability
>
> Q1 — Fit to spec: blocker. Checker replies can satisfy the wrong page, and a malformed `outputs` value can suppress a changes question.  
> Q2 — Behavior on unspecified inputs: blocker. An interrupted close can reopen an answer turn, and read-only status depends on session setup.  
> Q3 — Seams: fit for the interfaces traced. CLI dispatch and the existing record readers provide the seams for the fixes.  
> Q4 — Class completeness: blocker. The neighboring cases are recorded below.  
> Q5 — Tests: fit_with_fixes. The attached Windows run timed out. A repeated-`next` assertion reads stale rows, and the feed tests leave the page-boundary failure uncovered.  
> Q6 — Duplication and consistency: fit for the readers traced. `CheckArgs` and `Run` share `parse`. `maker` delegates rendering to `rows.RenderBrief`, and both feed callers share `saidPages`. Clone ratchet output was unavailable.  
> Q7 — Code quality: blocker. `saidPages` treats a display substring as record structure.  
> Q8 — Hygiene: unverified. The read interface did not establish the export’s line endings.  
> Q9 — Ratchets: unverified. The export provides the reviewed snapshot.  
> Q10 — Architecture: blocker. AR-1’s data-driven stage naming has a positive control in `TestStageIDRenameInData`. The checker reply writer and its advance predicate share the ambiguous format in F1.  
> Q11 — Judgment boundary: blocker. F2 grants output classification to a string synthesized from a number the planner never named as a path.  
> Q12 — One road: fit for the entry seams traced. `main.go` uses the common project wrapper, and the package reads stage and route data by capability.  
> Factory node: blocker. The December 25 fixes spec §3.9 lets the project determine where results go. F1 loses a distinction a free agent can preserve, and F4 affects a harness with a stale explicit profile selection. An unnamed harness without a matching profile reaches the empty-session path by inspection.  
> Otherwise: blocker. An unfamiliar onboarding outcome with a reason survives, and a damaged earlier onboarding record is named. A malformed output element becomes a path, an interrupted stop can become an answer turn, and an invalid explicit profile prevents status. An unfamiliar mode is refused with the supported words, as the stages amendment specifies.
>
> ## Findings
>
> 1. **Blocking — `feed.go::saidPages`.** In a group with pages `levels` and `report`, let the `levels` reply quote the rendered `report` heading followed by a blank line and more text. `saidPages` locates that heading anywhere in the saved reply and reports a `report` block. `next` hands out `report`, then a further `next` can reach the checker gate without a separate reply for it. A later write also splits the original `levels` reply at the quoted heading. The stages plan’s Feed section and N4a require a separate reply per page and preservation of each reply. Store page identity separately from reply text and render headings for display. Keep the existing Markdown reader for old records, with a repair door when boundaries are ambiguous. **Traced** through `said`, `writeSaid`, `saidPages`, `gateHanded`, and `needSaid`. The sibling question-answer format has a separator guard in `replyProblem`. The feed tests cover ordinary and reworded headings, including identical reply bodies, with no case where the body quotes another page’s heading.
>
> 2. **Blocking — `changes.go::madeHere`.** Give the plan `"outputs":[5]` and change a readable file named `5 (not a string)`. `readPlan` discards the validity result from `strs`, which formats the number as that exact string. `madeHere` accepts the string as a path, and `exitChanges` lists the file as a planned result instead of asking about it. The December 25 fixes spec §3.8 sends malformed outputs to the changes question. Its mixed-list example also expects valid strings to retain their effect. Read only actual string elements for this field and preserve the existing glob validation. **Traced** through `readPlan`, `strs`, `exitChanges`, `madeHere`, and `opened.Refuse`/`Match`. A non-list produces no candidates, and a deletion or unreadable file fails `Stands`. `TestOutputsAreNotAsked` supplies a numeric element but never creates a path that matches its synthesized text.
>
> 3. **Blocking — `free.go::closeList`.** At an open-list wait with a reply already recorded, choose `stop` and interrupt the process after the `unattended` row is written, before the reply’s `carried` row. On restart, `next` can treat that reply as pending and hand out an answer turn. A lock serializes writers, but the committed prefix survives the interruption. The open-list close contract exercised by `TestOpenListLaterAndClose` requires saving and reaching `done` without another stage handoff. Persist the close intent before its effects and replay the missing effects before taking any pending reply. **Traced** through `resume`, `closeList`, `claimRows`, `endWaiting`, `asked`, and `partition`. The same multi-row boundary exists for `without`. The uninterrupted close and ordinary answer-turn tests establish the two distinct outcomes.
>
> 4. **Blocking — `main.go::commands` and `project.go::prepare`.** With an approved project and `FACTORY_HOST_PROFILE` set to an invalid ID, `factory free status` passes the global stop precheck, then session setup refuses it before `free.Run`. This affects both the list and single-request forms. It removes the inspection command that the L-589NRG stop contract leaves available, including while the factory is stopped. Use the existing `free.ReadOnly` classification to skip session setup for status and retain the common store checks. **Traced** through `run`, `refusedByStop`, `project`, `prepare`, `hostadapter.Session`, and `active`. The no-profile case continues with an empty session. `TestStatusUnderAStop` calls the package directly and bypasses this boundary.
>
> 5. **Nonblocking — `free.go::startRecord`.** With no unfinished request, start onboarding with a valid request file exactly `maxRecord` bytes long. The file passes its individual bound, but the onboarding text pushes the combined request over it. `journal.Start` runs before `Open` refuses, so retrying the same input can allocate another journal entry without a usable record. The stages plan’s bounded record contract and `RULES.md`’s state-exit rule favor checking this predictable refusal before allocation. Validate the composed text’s size before `journal.Start`, using the same limit and error as `Open`. **Traced** through `onboardRequest`, `readRequestFile`, `start`, `startRecord`, and `Open`. A plain request at the same size has no composed prefix.
>
> 6. **Nonblocking — `changes_test.go::TestReturnTurnOfTheLastStageIsChecked`.** If its repeated `next` adds a duplicate question, the final assertion passes the original `rs` to `questionsOf`. Reload the rows after the command and count the newly observed questions. The expected count comes from the repeated-wait contract. **Traced** through the test and `questionsOf`. `TestAgentRoadAsksOnce` does reload the rows, for the ordinary exit case.
>
> ## Seam and class notes
>
> The page boundary joins `writeSaid`, `needSaid`, `pageText`, and the final brief. The fix needs to keep the separate question-reply format and the missing, unreadable, and oversized file behavior. The exit check uses `exitChanges` for both the question and the end print, so the malformed-output fix belongs before both consumers. The tests for branch-specific permission, deletion, old keeps, and a repeated ordinary exit give neighboring controls.
>
> replacement texts: none  
> probe: none -- read-only export with no command runner.
>
> ## Trail
>
> Read whole under `factory/tools/free/` — `free.go`, `entry.go`, `brief.go`, `changes.go`, `feed.go`, `onboard.go`, `mode.go`, `readonly.go`, their six same-name test files, and `prints_test.go`. Read both attached input files whole.
>
> Read in part — `main.go`, `project.go`, the package’s `next.go`, `ask.go`, `state.go`, `record.go`, `run.go`, `gates.go`, and related test excerpts in `next_test.go`, `ask_test.go`, `state_test.go`, and `run_test.go`. Followed calls into the matcher, local store, and host session resolver. Consulted the assignment rows, `FACTORY.md`, `RULES.md`, and relevant passages in the six supplied specs. The related-test review was partial.
>
> The attached `go vet` result says `exit 0`. The attached `go test` result reports `panic: test timed out after 10m0s (Go's default)` and reports successful Go jobs for CI run `52023414203`. These results were read from the attachments.  
> environment check is outside this role's tools -- a tier with Bash is needed


Marks of part 5 (our critic t-11142YTF; the whole check: `forge/specs/reviews/20261227-free-request-other-vendor-marks-5.md`):

- F1: real (known: L-675GFU, open, P3; first found by our critic, `20261226-mask-doors-code-rereview-2.md`, N1) -- run. Checker 1 with pages `levels` and `report`:
- F2: real (known: `20261227-free-request-other-vendor-marks-2.md`, F5) -- the same point, not traced again: `"outputs":[5]` and a changed file named `5 (not a string)`. It adds nothing to that mark. Its other citation also holds: free-fixes spec 3.8 has the row "a plan with no `outputs`, a malformed one".
- F3: real (known: nowhere) -- run. The request waits at its final list, one reply is recorded, the person says stop, and the command ends after the `unattended` row and before the `carried` row:
- F4: taste -- run and read. The behaviour is as described: with `FACTORY_HOST_PROFILE` set to `../x` or `no-such`, `free status` exits 1, stopped or not; with it empty it exits 0 (control). `journal tickets` does the same, which the review does not say.
- F5: real (known: nowhere) -- run. `free start --onboard` with a words file of exactly 1,048,576 bytes: refused as 1,049,394 bytes, and the journal gains one line each time, with no record folder. Two tries leave two requests in `journal tickets`; `free status` shows neither. One byte more is refused with no line, a plain start at the same size succeeds (controls), and a short onboarding afterwards starts normally.
- F6: false -- run. The test passes the old `rs` to `questionsOf`, but `questionsOf` does not count rows: it reads `questions/1.json`, `questions/2.json` and so on from the folder until one is missing (`ask.go::questionsOf`, `rec.read(s, fmt.Sprintf("questions/%d.json", n))`), and uses `rs` only to fill `Carried`. With the same old rows it returned 1 question, then 2 after a second one was written. A duplicate question would therefore turn `TestReturnTurnOfTheLastStageIsChecked` red.
