Part 5, `dcb4e5b526bb`: blocker -- 4 blocking findings and 2 nonblocking findings.  
failure_class: capability

Q1 — Fit to spec: blocker. Checker replies can satisfy the wrong page, and a malformed `outputs` value can suppress a changes question.  
Q2 — Behavior on unspecified inputs: blocker. An interrupted close can reopen an answer turn, and read-only status depends on session setup.  
Q3 — Seams: fit for the interfaces traced. CLI dispatch and the existing record readers provide the seams for the fixes.  
Q4 — Class completeness: blocker. The neighboring cases are recorded below.  
Q5 — Tests: fit_with_fixes. The attached Windows run timed out. A repeated-`next` assertion reads stale rows, and the feed tests leave the page-boundary failure uncovered.  
Q6 — Duplication and consistency: fit for the readers traced. `CheckArgs` and `Run` share `parse`. `maker` delegates rendering to `rows.RenderBrief`, and both feed callers share `saidPages`. Clone ratchet output was unavailable.  
Q7 — Code quality: blocker. `saidPages` treats a display substring as record structure.  
Q8 — Hygiene: unverified. The read interface did not establish the export’s line endings.  
Q9 — Ratchets: unverified. The export provides the reviewed snapshot.  
Q10 — Architecture: blocker. AR-1’s data-driven stage naming has a positive control in `TestStageIDRenameInData`. The checker reply writer and its advance predicate share the ambiguous format in F1.  
Q11 — Judgment boundary: blocker. F2 grants output classification to a string synthesized from a number the planner never named as a path.  
Q12 — One road: fit for the entry seams traced. `main.go` uses the common project wrapper, and the package reads stage and route data by capability.  
Factory node: blocker. The December 25 fixes spec §3.9 lets the project determine where results go. F1 loses a distinction a free agent can preserve, and F4 affects a harness with a stale explicit profile selection. An unnamed harness without a matching profile reaches the empty-session path by inspection.  
Otherwise: blocker. An unfamiliar onboarding outcome with a reason survives, and a damaged earlier onboarding record is named. A malformed output element becomes a path, an interrupted stop can become an answer turn, and an invalid explicit profile prevents status. An unfamiliar mode is refused with the supported words, as the stages amendment specifies.

## Findings

1. **Blocking — `feed.go::saidPages`.** In a group with pages `levels` and `report`, let the `levels` reply quote the rendered `report` heading followed by a blank line and more text. `saidPages` locates that heading anywhere in the saved reply and reports a `report` block. `next` hands out `report`, then a further `next` can reach the checker gate without a separate reply for it. A later write also splits the original `levels` reply at the quoted heading. The stages plan’s Feed section and N4a require a separate reply per page and preservation of each reply. Store page identity separately from reply text and render headings for display. Keep the existing Markdown reader for old records, with a repair door when boundaries are ambiguous. **Traced** through `said`, `writeSaid`, `saidPages`, `gateHanded`, and `needSaid`. The sibling question-answer format has a separator guard in `replyProblem`. The feed tests cover ordinary and reworded headings, including identical reply bodies, with no case where the body quotes another page’s heading.

2. **Blocking — `changes.go::madeHere`.** Give the plan `"outputs":[5]` and change a readable file named `5 (not a string)`. `readPlan` discards the validity result from `strs`, which formats the number as that exact string. `madeHere` accepts the string as a path, and `exitChanges` lists the file as a planned result instead of asking about it. The December 25 fixes spec §3.8 sends malformed outputs to the changes question. Its mixed-list example also expects valid strings to retain their effect. Read only actual string elements for this field and preserve the existing glob validation. **Traced** through `readPlan`, `strs`, `exitChanges`, `madeHere`, and `opened.Refuse`/`Match`. A non-list produces no candidates, and a deletion or unreadable file fails `Stands`. `TestOutputsAreNotAsked` supplies a numeric element but never creates a path that matches its synthesized text.

3. **Blocking — `free.go::closeList`.** At an open-list wait with a reply already recorded, choose `stop` and interrupt the process after the `unattended` row is written, before the reply’s `carried` row. On restart, `next` can treat that reply as pending and hand out an answer turn. A lock serializes writers, but the committed prefix survives the interruption. The open-list close contract exercised by `TestOpenListLaterAndClose` requires saving and reaching `done` without another stage handoff. Persist the close intent before its effects and replay the missing effects before taking any pending reply. **Traced** through `resume`, `closeList`, `claimRows`, `endWaiting`, `asked`, and `partition`. The same multi-row boundary exists for `without`. The uninterrupted close and ordinary answer-turn tests establish the two distinct outcomes.

4. **Blocking — `main.go::commands` and `project.go::prepare`.** With an approved project and `FACTORY_HOST_PROFILE` set to an invalid ID, `factory free status` passes the global stop precheck, then session setup refuses it before `free.Run`. This affects both the list and single-request forms. It removes the inspection command that the L-589NRG stop contract leaves available, including while the factory is stopped. Use the existing `free.ReadOnly` classification to skip session setup for status and retain the common store checks. **Traced** through `run`, `refusedByStop`, `project`, `prepare`, `hostadapter.Session`, and `active`. The no-profile case continues with an empty session. `TestStatusUnderAStop` calls the package directly and bypasses this boundary.

5. **Nonblocking — `free.go::startRecord`.** With no unfinished request, start onboarding with a valid request file exactly `maxRecord` bytes long. The file passes its individual bound, but the onboarding text pushes the combined request over it. `journal.Start` runs before `Open` refuses, so retrying the same input can allocate another journal entry without a usable record. The stages plan’s bounded record contract and `RULES.md`’s state-exit rule favor checking this predictable refusal before allocation. Validate the composed text’s size before `journal.Start`, using the same limit and error as `Open`. **Traced** through `onboardRequest`, `readRequestFile`, `start`, `startRecord`, and `Open`. A plain request at the same size has no composed prefix.

6. **Nonblocking — `changes_test.go::TestReturnTurnOfTheLastStageIsChecked`.** If its repeated `next` adds a duplicate question, the final assertion passes the original `rs` to `questionsOf`. Reload the rows after the command and count the newly observed questions. The expected count comes from the repeated-wait contract. **Traced** through the test and `questionsOf`. `TestAgentRoadAsksOnce` does reload the rows, for the ordinary exit case.

## Seam and class notes

The page boundary joins `writeSaid`, `needSaid`, `pageText`, and the final brief. The fix needs to keep the separate question-reply format and the missing, unreadable, and oversized file behavior. The exit check uses `exitChanges` for both the question and the end print, so the malformed-output fix belongs before both consumers. The tests for branch-specific permission, deletion, old keeps, and a repeated ordinary exit give neighboring controls.

replacement texts: none  
probe: none -- read-only export with no command runner.

## Trail

Read whole under `factory/tools/free/` — `free.go`, `entry.go`, `brief.go`, `changes.go`, `feed.go`, `onboard.go`, `mode.go`, `readonly.go`, their six same-name test files, and `prints_test.go`. Read both attached input files whole.

Read in part — `main.go`, `project.go`, the package’s `next.go`, `ask.go`, `state.go`, `record.go`, `run.go`, `gates.go`, and related test excerpts in `next_test.go`, `ask_test.go`, `state_test.go`, and `run_test.go`. Followed calls into the matcher, local store, and host session resolver. Consulted the assignment rows, `FACTORY.md`, `RULES.md`, and relevant passages in the six supplied specs. The related-test review was partial.

The attached `go vet` result says `exit 0`. The attached `go test` result reports `panic: test timed out after 10m0s (Go's default)` and reports successful Go jobs for CI run `52023414203`. These results were read from the attachments.  
environment check is outside this role's tools -- a tier with Bash is needed
