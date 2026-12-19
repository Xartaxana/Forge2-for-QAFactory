# Re-review 2: the free runner's ways out, fix round on re-review t-10442LOQ

Critic t-10443LOQ, 18.12.2026. Subject: `git diff ed3bda7b..8439f1e3` (commits dbd98ec5 and 8439f1e3) against the verdict forge/specs/reviews/20261218-t-runner-ways-out-rereview.md (A, B, C1-C5, the stopsHere seam note) and the two analogs the Lead widened (doubtFiles at the count sites; refusal reads requestEnded). Earlier rounds are not judged.

verdict: fit -- 0 blocking findings. A and B now go red (probes P1, P2 killed). C1-C5 are done as asked. stopsHere and the refusal switch are traced equal to the old code, and stopsHere is killed by an existing test (P3). One builder claim did not reproduce (finding 1, not blocking, no code fix).

## Verdict lines

- A (savers' proof row): fit -- run_test.go::TestSaversRefuseAfterTheEnd writes save.json with one new knowledge row after `stopped`. It asserts `len(knowledge.Texts(s))` and `doubtFiles` are unchanged on both claim halves (own, ""). P1 (saveOnce's `mayWrite` -> `error(nil)`) is killed: `knowledge rows 0 then 1` on both halves. The doubtOnce half is traced, not probed (cap of 3): collect.go::create picks a new `<stamp>-<n>.json` name on each call, and the control shows `doubt files 1`. So a doubtOnce that skips mayWrite makes it 2, and the row goes red.
- B (spec test 5): fit -- the block in run_test.go::TestLostClaimStopsTheRunner is the rewrite the verdict asked for: a checker's dead end at group 1, `checks/1.said.md`, its own retry claim, `stopped`, then runStages. It wants nil, unchanged rows, launches unchanged, and no `checks/1.dead.said.md`. P2 (runStages `!holds` -> false) is killed at run_test.go:540 (`dead replies set aside true`, and err non-nil). It is 7 lines with the comment, inside the cap of 8.
- C1 (afterClaim re-dispatch): fit -- the two cases are now one `case ... (dead_end || waiting): return r.entry(rs[:c], rs[c])`. Traced equal below (Spot-checks).
- C2 (closure): fit -- `paths` is gone, and pathLines is called at both sites of TestEndPrintAndSaversRunOnce.
- C3 (doc comments): fit -- the mayWrite, carrier and afterClaim comments are now 1 line each. The F2 history is in commit dbd98ec5's body.
- C4 (dead pathLines term): fit -- it is removed and replaced by the doubt-file count (A).
- C5: fit -- see B.
- stopsHere seam note: fit -- state.go::stopsHere is `requestEnded(word) || word == "dead_end"`, beside requestEnded. Both former 3-word sites read it: ask.go::askingStage (`slices.Contains([]string{"done","dead_end","stopped"}, state)`) and state.go::view (`word != "done" && word != "dead_end" && word != "stopped"` is `!stopsHere(word)` by De Morgan). P3 is killed.
- analog, doubtFiles at the count sites: fit -- TestStartRunsStages and TestGateReturnDeathAndDoubt read only the count, and both now call doubtFiles. The other doubt globs are not count sites: run_test.go:1007 removes the files and save_test.go:262 reads files[0]. Leaving them is correct.
- analog, refusal reads requestEnded: fit -- `switch word { case "dead_end" / case "done","stopped" }` -> `switch { case word == "dead_end" / case requestEnded(word) }`. The branch order is the same, and both texts are byte-identical in the diff.
- new logic beyond the verdict: fit -- none. stopsHere and the refusal edit are the seam note and the analog the dispatch names. doubtFiles is the observable the verdict's A asked for.
- tests (Q5): fit -- P1, P2 and P3 are killed. No new test file and no new world. The B row reuses the function's store. The A row reuses its fixture. No duplicate row: grepped `"collect", "doubt"` and `"collect", "paths"` in *_test.go.
- one road: fit -- one ended predicate (requestEnded). stopsHere composes it and adds no second list. One refusal builder (F4).
- factory node (`project differs:` / `free agent:`): fit -- unchanged. The round adds no form, path or person-facing text: the refusal texts are byte-identical.
- VARIETY: fit -- on an unknown state word, stopsHere is false, as the old lists were. view returns without the end tail, askingStage goes on, and refusal falls to the generic "cannot be continued here" door. No block and no silent default were added.
- architecture: fit -- I2 (mayWrite) is touched only in its comment. Its twins (writers appendRow/saveOnce/doubtOnce, reader holds) are unchanged. The commits name re-review A, B and C1-C5.
- DUPLICATION AND CONSISTENCY: fit -- none found. Grepped for done/stopped/dead_end lists in non-test free/*.go (`"(done|stopped|dead_end)",\s*"(…)"|== "done" (\|\||&&)|…`). The positive control is state.go:152, and the hits are stateKinds (state.go:34) and claim kinds (state.go:198), which are different predicates. doubtFiles mirrors pathLines (run_test.go:924). It is a sibling helper, not a second implementation.
- CODE QUALITY: fit -- no function over 60 lines or 3 levels, no dead branch, no unread result. run_test.go:538 `text, err := readText(t, rec), runStages(...)` relies on Go's lexical left-to-right order of calls in an assignment (Go spec, Order of evaluation). It is correct and commented, so it is not a finding.
- seams: fit -- ask.go and state.go edits are single-line and additive in meaning. Nothing is reordered.
- hygiene: fit -- no CR in the four files, and none in the base state.go, so LF is kept.
- size: the builder's claim +12 / -17 nonblank production reproduces.
- ratchets: not read -- the branch is not pushed, so there is no CI run.
- class completeness: walked afterClaim's new case for both state kinds before the carrier (dead_end, waiting) and the two unreachable entry arms (prev < 0, running). Walked every reader of the old 3-word list (2) and the 2-word list (refusal, mayWrite, resume, otherState, saidQuestion). Walked every collect doubt glob in tests (4) and both claim halves of A.
- probe: P1 killed, P2 killed, P3 killed (Trail).

## Findings

**1 (not blocking, report accuracy).** The builder claims "stopsHere and the refusal switch are equal to the old code by reading only; no test kills them". The first half holds by trace. The second does not reproduce. P3 (stopsHere without `|| word == "dead_end"`) is killed by run_test.go::TestWaitStatusRunAreReadOnly, whose `dead` case wants "Q?" in status and wait (run_test.go:744). By trace, a refusal mutant `case requestEnded(word)` -> `case word == "done"` turns the `stopped` refusal into "cannot be continued here". That would be red in state_test.go::TestClaimEndsAtAnyStateRow (`has ended`) and run_test.go:1146 (`has ended (stopped)`). This is an estimate, not verified, and was not probed because of the cap. No code fix. The claim understated the guard, so nothing is at risk. It is named so that the Lead does not schedule a test the package already has.

## Seam and class notes

- The two analogs and the seam note are closed in this round. No residual of the one-road class is left by this diff.
- The dispatch calls this the fix-round-3 diff, while the commits say "Fix round 2 of t-10440LOQ". The difference is in the naming only. The commit range is the one dispatched.

## Spot-checks

- C1 equality: old dead_end arm `afterDeadEnd(rs, rs[before], rs[c])`. New: `entry(rs[:c], rs[c])` -> `prev = lastKind(rs[:c], stateKinds...)` = `before` -> `afterDeadEnd(rs[:c], rs[before], rs[c])`. afterDeadEnd reads `rs` only in its walk back to the last `stage_start` of the stage (run.go:467-475), and `st < c` puts that row inside rs[:c]. The result is equal. The old waiting arm `afterWaiting(rs[before])` is the same as the new one. entry's `prev < 0` arm is unreachable (`before >= 0`), and so is its `running` arm (the kind is dead_end or waiting). Proof rows stay green: TestTakeoverKeepsTheDeadRunnersRetry passed inside the DoD run.
- B's red needs a side effect before the first appendRow. afterDeadEnd -> `retry` -> fresh(1) -> feed.go::retireSaid appends `checks/1.dead.said.md` through s.Append, with no mayWrite. This matches P2's fail line.
- A's two halves: with claim own, mayWrite returns ErrClaimLost (stopped ends the claim). With claim "", it returns the ended refusal. P1's fail lines show both texts, and the knowledge count moves on both. So each half is seen on its own.
- B row reuse: `rec` is rebound by `staged` in the same store, and launches stay at 1 from the first part. P2's control was green.

## Trail

- Read: the verdict (whole); `git diff ed3bda7b..8439f1e3` (whole) and both commit bodies; run.go 85-130, 195-240, 260-312, 450-520; state.go 140-165, 192-202, 325-350, 385-415; ask.go 198-206; feed.go 155-171; collect.go 209-229, 274-289; run_test.go 500-545, 676-705, 714-760, 926-955, 1005-1012, 1130-1150; state_test.go 255-285; save_test.go 260-268; forge/tools/mutate_once.py (whole); factory/RULES.md (whole: Writing factory code, a fix with a case that fails without it; Universality, the agent-led road row is A's claim "" half); spec section 10 (F2 asks a test for each saver, F4 one refusal builder).
- Nonblank count: `git diff ed3bda7b..8439f1e3 -- 'factory/*.go' ':!*_test.go' | grep -E '^[+-]' | grep -vE '^(\+\+\+|---)' | grep -vE '^[+-]\s*$' | cut -c1 | sort | uniq -c` -> `12 +`, `17 -`.
- DoD: `cd factory && go test -count=1 ./tools/free/...` -> `ok factory/tools/free 36.314s`; `go vet ./tools/free/...` -> exit 0, no output.
- Probes: `python3 -B forge/tools/mutate_once.py --root /home/user/wt/t-10443LOQ --package tools/free ...`. `git status --porcelain` was empty before and after each. Each control run was green (the runner refuses otherwise).
  - P1: run.go saveOnce `mayWrite(rs, r.claim, r.rec.ID); err != nil { // a stopped` -> `error(nil); err != nil { // a stopped`; TestSaversRefuseAfterTheEnd. Fail lines: `run_test.go:945: claim "JLU7…": saver free: the claim was taken over; …, knowledge rows 0 then 1, doubt files 1 then 1` and `claim "": saver free: the request has ended (stopped); …, knowledge rows 0 then 1, doubt files 1 then 1`. Outcome: killed.
  - P2: run.go runStages `if !holds(rs, claimID) {` -> `if false {`; TestLostClaimStopsTheRunner. Fail line: `run_test.go:540: a runner whose request was stopped: free: the plan cannot be read after its gate: … plan.json is missing, rows changed false, 1 launches, dead replies set aside true`. Outcome: killed.
  - P3: state.go stopsHere `return requestEnded(word) || word == "dead_end" }` -> `return requestEnded(word) }`; TestWaitStatusRunAreReadOnly. Fail lines: `run_test.go:744: [status --task r-99306c3b]: <nil>` and `[wait --task r-99306c3b --cap 1]: <nil>`. Outcome: killed.
  - Not probed (cap of 3): doubtOnce's mayWrite, which is traced red above, and the refusal switch, which is traced red in finding 1.
