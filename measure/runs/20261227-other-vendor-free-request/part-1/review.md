Part 1 at `dcb4e5b526bb`: blocker — 5 blocking findings and 1 nonblocking finding. `failure_class: capability`.

Q1 Spec fit: blocker — a stopped request can stay open in the journal, and a checker can panic when its recorded position no longer fits the plan.  
Q2 Unspecified inputs: blocker — overlapping `next` calls can both commit the same transition.  
Q3 Seams: fit for the snapshot — CLI argument checking, project opening and the global stop check use the existing command wrapper. The transition fixes need the rows and journal seams.  
Q4 Class completeness: blocker — the interruption findings cover brief hand-out, return collection, gate leftovers, doubt collection and final saving.  
Q5 Tests: blocker — the existing recovery rows cover useful checkpoints but miss the write boundaries in F2. Killing power, branch test budget and red-before output were unverified.  
Q6 Duplication and consistency: blocker — `run.go::deadEnd` independently appends a terminal `stopped` row. The existing ending path uses `save.go::closeEnded` through the state claim. Reuse that ending path for automatic stops.  
Q7 Code quality: blocker — `next.go::needSaid` indexes the plan using persisted coordinates before handling the reader’s error. F4 gives a reachable failure.  
Q8 Hygiene: CRLF and release-text history unverified in this read-only export.  
Q9 Ratchets: baseline changes and clone-ratchet output unverified. No base diff was supplied.  
Q10 Architecture: blocker — the AR-1 data-driven stage and ceiling paths are visible in `predicate` and `tallies`. Continuity fails between the `stage_start` producer and `gateHanded`, and between the gate row and its leftover reader.  
Q11 Role judgment: fit on the traced paths — the code checks artifact shape and budget. The keep-or-undo choice remains the person’s.  
Q12 One road: blocker — automatic and explicit endings diverge at the journal. Ordinary stage hand-outs share `hand`.  
Factory node: blocker — stage dispatch reads no harness name, and the design gives a harness without subagents the same `next` flow. A free agent can recover from a changed plan without the panic in F4.  
VARIETY: blocker — an unknown counter produces a named “not counted” line in `status`, while a checker position the current plan cannot resolve produces a panic.  
Otherwise: an unrecognized ceiling counter stays visible without comparison, an unknown ceiling-stop mode can resume with `go_on`, and a missing checker reply has a `said` door. A recorded page outside the current plan has no recovery door.  
Probe: none — the export provides read tools only.  
Replacement texts: none.

## Findings

1. **Blocking — `next.go::hand`. Two callers can issue the same hand-out.** Start a request and run `next` from two chats before either writes its first `stage_start`. Both may read the same rows, pass the first-brief ceiling check, write the same brief filename and append attempt 1. `appendRow` serializes the appends but checks only whether the request ended. Both callers can receive a launch instruction, and the ceiling counts both rows. Traced through `next → leadOn → hand → appendRow → mayWrite`. The frame plan’s stage order and the emergency-stop r4 N3 hand-out count require one committed transition. Use a request-scoped transition claim before either caller writes the brief or commits the gate. A stale contender should get the current state and its continuation door.

2. **Blocking — `run.go::giveBack`, `doubtOnce`, `saveOnce`. Recovery markers leave gaps on both sides of collection.** Interrupt after `gate_return` is appended and before `collect.Return`. On restart, `returnKept` suppresses collection and the agent gets the return without the collector entry required by W-675LOQ. Reverse the order and the sibling risk appears in `doubtOnce`: a cut after `collect.Doubt` succeeds and before `doubted` can write the entry again. `saveOnce → save → pathLine` has the same gap between the path file and `PathEnd`, before the journal guard can see an end. Traced through those functions. Give each collector write a stable identity tied to the request and its gate or attempt, and make retries finish the missing write or marker. `TestGateReturnIsKept` truncates rows after collection already happened. `TestDoubtAfterACutStep` removes the collector file, and `TestEndPrintAndSaversRunOnce` leaves `saved` intact. Those fixtures exercise adjacent checkpoints.

3. **Blocking — `run.go::overGate` and `left`. Recovery can count a debt for the wrong problem.** A T2 gate records problem A and writes its debt. Before the next hand-out, its `problems` field becomes unreadable and the work record is repaired for A but now fails with B. On `next`, `overGate` recomputes B as required, then `left` skips B because there is already one debt after the gate. The request keeps A and never records B. Traced through `leadOn → overGate → problems → left`. The runner-ways-out spec L-498LOQ requires recomputation for unreadable problems and forbids losing a debt. Match existing leftovers by stage, group and problem identity, preserving multiplicity. Cover the planner’s debt and dropped-ID siblings in the same fix.

4. **Blocking — `next.go::gateHanded` and `needSaid`. A readable replacement plan can strand an in-flight checker.** Hand out checker 1’s page 2, then replace `plan.json` with readable JSON containing only one page in that group. `readPlan` succeeds. `needSaid` evaluates `Pages[1]` before checking `err` or printing the missing-reply door. Removing the group entirely fails earlier inside `saidPages`. Traced through `gateHanded → readPlan → needSaid → saidPages`. `factory/RULES.md` requires an unresolved gate input to be named and routed to whoever can repair it. Validate the persisted checker and page against the plan before any indexing. Share that bounds check with `writeSaid` and name the in-flight brief and inconsistent plan in the refusal.

5. **Blocking — `run.go::deadEnd`. An automatic terminal stop can leave the journal open.** In a real session, reach a ceiling in comparison mode. `stopAtCeiling` calls `deadEnd`, which appends `stopped` and returns `errStop`. `next` prints the stopped state. A later call refuses the closed request, so it cannot reach the savers. The same branch handles a twice-failed planner in night mode. Traced through `ceiling → stopAtCeiling → deadEnd → next` and compared with `save.go::closeEnded`. The request-quality draft Q7 and A50 K1 require an ending before the savers to close the journal and name any failure. Route automatic terminal stops through the existing guarded ending operation and preserve the ceiling metadata on the stop row.

6. **Nonblocking — `next.go::next`. A refused checker advance can register the chat for cost accounting.** From a new chat, call `next` while a checker reply is missing. `goOn` runs before `gateHanded → needSaid` refuses. The continuing-chat-money spec item 2 places the registration after refusals. Traced through `next → goOn` and `leadOn → gateHanded → needSaid`. Move the registration behind the checker and package preconditions, keeping the journal failure advisory. The checker `said` path already registers after a successful write.

## Seam and class notes

The write-order findings share the request record as their recovery authority. A cut after the brief file but before its row can reuse the filename. A cut after the row but before output leaves a brief that `status` can name. The collector cases need a durable identity because the row and the collector file can disagree on whether the write happened. The leftover case needs an identity for each problem for the same reason.

## Spot-checks

`TestNextWalksTheRoute` and `TestNextPagesAndSaid` give positive controls for hand-out order and checker replies. `TestCeilingStopsAndGoesOn`, `TestCeilingSamePlace` and `TestCeilingModes` cover the ceiling boundary and resume position. The mode test asserts the stop row, while `TestEndingBeforeTheSavers` asserts journal closure on explicit `resume --choice stop`. The automatic journal closure in F5 falls between those assertions.

## Trail

Read whole `run.go`, `next.go`, `ceiling.go`, their three matching test files, `project.go`, and both `input/` reports. Read the relevant sections of `main.go`, `state.go`, `save.go`, `gates.go`, `feed.go`, `ask.go` and `free.go`. Cross-test coverage was sampled through direct reads and search of the brief, ask, changes, onboarding, entry, prints, saver and stub tests. Read targeted passages from the supplied plans, drafts, factory design and rules, plus the runner-ways-out, emergency-stop r4, continuing-chat-money and cut-request specs and the gate-return re-review.

The attached `go vet` output is `exit 0`. The attached local `go test` timed out after ten minutes. The attachment reports success for the Go jobs in CI run `52023414203` for this commit. No command, probe or test was independently run.
