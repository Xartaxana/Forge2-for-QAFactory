# Review t-10852IMT: the tests of factory/tools/free run side by side

Base a1a643a1 (origin/main, contained in the branch), head c40f167b, `git diff origin/main...HEAD -- factory` (11 test files, +123 -23).

## Verdict

- the change as a whole: fit_with_fixes -- one parallel test holds a 300 ms race that goes red when the machine is loaded (F1); nothing blocks the merge by a wrong result, both fixes belong to this round
- shared state of the 80 parallel tests: fit_with_fixes -- no second clash of the changes.Limit kind; F1 (clock) and F2 (an unmarked rule)
- one stub per world: fit -- key is the world's own package folder, a temporary folder per `host` call
- changed test lines against origin/main: fit -- no assertion removed or weaker
- tests (killing power, sources, rows, budget): fit_with_fixes -- F1; no new row, no new file
- DUPLICATION AND CONSISTENCY: none found: `sync.Map|stubOf|FREE_STUB` over factory/tools, only stub_test.go defines them; the old road (t.Setenv, stubReply) is gone
- CODE QUALITY: fit -- no function past the bounds, no dead branch, no CR in the diff
- one road, factory node, VARIETY, AR-n: fit -- test files only; no package text, table, gate or reader changes
- class completeness: axes walked: package variables of free and of the 14 factory packages it links, environment, cwd, clock and lock waits, fixed paths, package folder writes, goroutines and subtests, child process environment. Sibling journal/journal_test.go: one parallel test (TestConcurrentNumbersAndReservation), its own Wait of a minute, no variable or environment written in the file.

## Findings

**F1. factory/tools/free/run_test.go:388 (t.Parallel) with :405-409 -- fix before merge, not a blocker.** SURFACE: wall clock.
TestResumeRefusalsAndStop holds the rows lock, starts `resume --choice stop` in a goroutine, sleeps 300 ms and writes a `resumed` row. The goroutine must have read the rows within those 300 ms. If it is later, it reads `resumed` as the current state; there `stop` is allowed (free.go offeredAt, default branch), so the stop succeeds, err is nil and the test is red with a correct product. The sleep is old, but the test used to run alone; now it competes with other worlds that start git and stub processes. Same tests here took 8 s alone and 44 s among eight others.
Shown by the probe: lookup made 400 ms slower, product behaviour unchanged, gives
`run_test.go:415: stop over a newer state row: <nil> [start dead_end resumed save_note stopped]`.
Fix: move the locked part (from `s = fixture(t, "")` to the end) into its own test without t.Parallel, with a comment like the one on TestExitCannotList ("not parallel: the 300 ms must be enough for the stop to read the rows"); the rest stays parallel. Taking t.Parallel off the whole test also works. A longer sleep only moves the limit.
Neighbours walked: TestStartTakesTheFreeStartLock (Wait 50 ms) is not parallel; TestSaverNamesWhatItCouldNotDo (Wait 1 ms) meets a lock file that never goes away, so load cannot change it; TestRowsOfTwoWriters waits up to a minute; the default lock wait is 10 s per store and no two worlds share a store.

**F2. factory/tools/free/save_test.go:747 and :755 -- fix before merge, not a blocker.** SURFACE: package variable.
`builds` is one counter for the process: every parallel test that ends a request adds to it, and TestEndedRequestStartsOneBuild sets it to 0 and expects exactly 1. Correct today only because that test is not parallel (Go finishes all sequential tests before it releases the parallel ones). Nothing says so, while the same rule on changes.Limit is written at its test. The next person who adds t.Parallel there gets the same kind of odd failure.
Fix: the same comment on the function line: `// not parallel: builds is one for the whole process`.

## What is shared, and the verdict on each

| Shared thing | Who writes it | Verdict |
|---|---|---|
| changes.Limit | TestExitCannotList, restored by defer | safe: sequential, over before any parallel test goes on |
| dashboard.Start | init of save_test.go | safe: once, before the tests |
| builds | the hook above (atomic), TestEndedRequestStartsOneBuild | safe while sequential: F2 |
| knowledge.Answers | init of answers.go | safe: once |
| stubs (new) | host, its cleanup | safe: sync.Map, unique key; the `*stub` is used by its own test's goroutine only |
| dashboard.pageTemplate | Execute only | safe for concurrent use |
| dashboard.buildHTML, capUnit, executable | only dashboard's own tests | not this process |
| other package variables (regexps, errors, tables, word lists) | nobody after start | safe: read only |
| FACTORY_MODE | TestMain (unset); TestNextReturnsOnceThenDeadEndsDebtsAndDrops by t.Setenv | safe: that test is sequential, and Go refuses t.Setenv in a parallel one |
| host session variables | TestMain | safe: before the tests |
| FREE_* variables | only the child's cmd.Env, after os.Environ, so they win | safe |
| cwd | `project` (gates_test.go) by t.Chdir | safe: its five callers are sequential; the parallel tests read testdata after the folder is restored |
| shipped package folder, testdata | nobody; every write into s.Package is in a `host` copy | safe: read only |
| git | each world's own repository | safe |
| clock | F1 | fix |

The 80 parallel tests, each checked for the things above. Verdict "safe" for all but TestResumeRefusalsAndStop (F1):
- ask_test.go (10): TestUnattendedCarriesTheQuestion, TestAgentLedQuestionAndAnswerBrief, TestWithoutOnAWaitingFinal, TestReplyLandsByteIdentical, TestOnboardingAsksOnceAnyStage, TestOnboardingCapSumsRequests, TestOnboardingDamagedRecordCountsNoneAndIsNamed, TestBanRefusalsAndKeepClosed, TestStatusNamesATornOpenedLine, TestAskFileThroughALinkedWorkRoot (the junction is in its own temporary folder).
- changes_test.go (7): TestExitQuestionKeepAndUndo, TestExitUnattended, TestBaselineTable, TestStopPrintsAndBadChangesKey, TestOpenedPlaceOfThisBranch, TestAgentRoadAsksOnce, TestReturnTurnOfTheLastStageIsChecked (all read changes.Limit, none writes it).
- entry_test.go (2): TestSecondStartRefusedWithItsDoor, TestOtherRequestsNeverBlockBeyondTheTable.
- gates_test.go (1): TestDebtLineEndsBeforeTheWayOut (does not call `project`).
- next_test.go (7): TestNextWalksTheRoute, TestNextPagesAndSaid, TestNextReturnsOnceThenDebtsAnOmittedTarget, TestNextOverAFailingGate, TestNextAfterARetryOfAFailingGate, TestNextOnboardingHandsTheExecutorFirst, TestRunnerLedRequestOnlyStops.
- onboard_test.go (3): TestOnboardRouteSaves, TestGateOnboard, TestReonboardingOnlyOnANewVersion (edits its own package copy).
- prints_test.go (2): TestFreeRowPrintsKept, TestRetryBriefKeepsTheKnowledgePrefix.
- run_test.go (23): TestRenamedReorderedTablesSameRuns (edits its own copy), TestLeftoversAreDebtsAndDroppedRows, TestGroupsMinutesAndSubfolder, TestGateReturnIsKept, TestGateReturnCollectFailureKeepsRequest, TestDoubtCollectFailureKeepsRequest, TestOneReturnHoldsBothKinds, TestRenamedStandReturnsAtT1, TestResumeRefusalsAndStop (F1), TestRetryWritesOneResumedRow, TestDoubtAfterACutStep, TestEndingBeforeTheSavers, TestSaversCloseAcrossSessions, TestEndPrintAndSaversRunOnce, TestSaversRefuseAfterTheEnd, TestCutAtAFailingGate, TestCutAtAKnowledgeOnlyGate, TestPlanLearnedProblemIsADebt, TestStopAtEveryState, TestOnboardRouteCheck, TestOnboardingRunsOnlyTheExecutor, TestOnboardingRowDefectRefuses (its subtests are not parallel, so none outlives the parent), TestUnknownScopeProblem.
- save_test.go (22): TestKnowledgeSavedOrRefused, TestAnsweredFactSaved, TestOtherRequestAndOverflowSources, TestAnswerRouteIgnoresQuestions, TestNullKnowledgeReadAsAbsent, TestKeyRowIDIsLive, TestKeyRowsFirst, TestStaleRows, TestNewRowAndStaleRowOfOneAnswer, TestStaleKeyNameEndsTheOldValue, TestEndedTextInItsNewScope, TestOwnReportRefused, TestAbsoluteSourceStoredRelative, TestWorkLearnedAndAnswerRoute, TestAnswerSaveClosesItsOwnRequest, TestPathLine, TestSaverNamesWhatItCouldNotDo, TestDoubtMaskedAgain, TestCheckerAnswerRowOwned, TestAnswerRoutePlanLearnedWritten, TestTwoCheckerGroupsOneAnswer, TestFallbackOwnerIsTheFirstList. They add to `builds`; none reads it.
- state_test.go (3): TestRowsOfTwoWriters (its goroutines end before it does), TestEndPrintLeftOnlyWithoutSave, TestExistingNotes.

## Every other changed line against origin/main

- `patched` takes the world and sets that world's script; at each of its nine calls the world passed is the one driven next.
- t.Setenv("FREE_STUB", ...) became `stubOf(t, s).script = ...` in TestRenamedReorderedTablesSameRuns and TestOnboardingRunsOnlyTheExecutor: same file, same moment.
- `stubReply` became `st.reply`: set by every handed turn before `walk` reads it, as before.
- FACTORY_MODE "" per world became one unset in TestMain. record/mode.go, its one reader, treats both as live. In TestNextReturnsOnceThenDeadEndsDebtsAndDrops the earlier case's mode now stays set while the next world is built; nothing there reads it, and `begin` comes after the new value.
- takenOver has a new guard `g < 0` with t.Fatalf: a panic on the same input before, so red both ways, and now it does not end the other tests.
- TestExitCannotList: comment only.

## Trail

- Probe (F1), clean tree, control green first: `mutate_once.py --root C:/QAFactory/forge2-wt/free-tests --target factory/tools/free/state.go`, old `func lookup(s local.Store, id string) (Record, error) {`, new the same plus `time.Sleep(400 * time.Millisecond);`, `--package tools/free --test TestResumeRefusalsAndStop`. Control PASS 8.05 s, mutant FAIL 10.13 s, `outcome: killed`. Here the kill is the finding: a delay alone turns the test red. No mutant of the stub helper was run, the three runs were used.
- Narrow run on the head: nine tests, parallel and sequential mixed (TestExitCannotList, TestNextReturnsOnceThenDeadEndsDebtsAndDrops, TestEndedRequestStartsOneBuild, TestNextPagesAndSaid, TestResumeRefusalsAndStop, TestRenamedReorderedTablesSameRuns, TestLeftoversAreDebtsAndDroppedRows, TestCutAtAKnowledgeOnlyGate, TestCutAtAFailingGate): all PASS, `ok factory/tools/free 189.633s`.
- CI of the head, read only: run 51230975265 on c40f167b, all jobs green, go-race and go-windows included.
- A green go-race does not prove the absence of a clash: run 51225643944 on 38071038 was green, free included (110.778 s), while TestExitCannotList was still parallel there. The verdict rests on the walk above, not on that job.
- Package variables: a script listed each `var` of the 15 packages and searched for assignments, `&`, Add/Store/Delete/Execute, sort, append, delete. Positive control: it found changes.Limit, dashboard.Start, knowledge.Answers, builds and stubs.
- Environment, cwd, temporary folders, processes: grep over the same packages and the free tests; it found the known t.Setenv, t.Chdir and exec sites.
- Read: stub_test.go and changes.go whole; the diff whole; helpers of run_test, save_test, record_test, changes_test, gates_test, ask_test; free.go resume to endRequest; state.go claims; local/store.go Locked; record/mode.go; dashboard/end.go. The bodies of the parallel tests were scanned by pattern, and read whole where a clock, lock, goroutine, script or package write appeared.
- `git status --porcelain` printed nothing after the probe and the runs.
