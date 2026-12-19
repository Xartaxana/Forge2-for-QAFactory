# Re-review t-10382LOQ -- N4a round 3 (e4bdbd49..c2b4aee1)

Critic t-10382LOQ, 16.12.2026. Answers the review `20261216-t-10382LOQ-free-n4a-review.md` (F1-F10, N1, N2, N6). Spec: part B N4a and Common; part C N4a delta; factory/RULES.md. Tree: clone t-10382LOQ-3 at c2b4aee1. Scope: the fix diff only.

verdict: blocker -- 2 blocking findings (F9 rest: failure_class spec, the round's owns left out record.go; F11: failure_class capability)

## Item lines

- F1: fixed -- `session != "" && r.canResume` (run.go gate). TestNoResumeLeavesDebts uses a profile with no resume_argv. Probe 1 killed.
- F2: fixed -- n = 1 + the stage_start rows of the same stage and group, so FACTORY_ATTEMPT and stage_start.attempt follow the frame form. The pin is now `free_check/2/1`, and the debt test pins `free_execute/0/1`, `free_execute/0/2`. Probe 2 killed.
- F3: fixed -- `launchesOf` is the one parse, and walkLaunches and ReadLaunches both call it; `table[]` keeps the schema and non-empty checks the walk had (rows.go `table`). host_adapter/grant.go:151 is still a decoder, already queued as L-478LOQ.
- F4: fixed -- on a readable plan, form problems and knowledge leftovers go back together. TestOneReturnHoldsBothKinds; probe 3 killed.
- F5: fixed -- `beats` ends only on ErrClaimLost. TestBeatsSurviveABusyLock passed 25 out of 25 runs. By trace, the old `!= nil` return ends at the first ErrBusy tick and the test's beat count is 0.
- F6: fixed -- blocks are found by the rendered `header(pg)` of each plan page, with no regex. TestSaidBlocksFollowTheHeaderRow rewords the row.
- F7: fixed -- `start` is 40 lines, `sayFront` 19, `launched` 19 (awk count, trail).
- F8: fixed -- the tool comes from `slices.IndexFunc` over the row's tools. The index cannot be -1: Granted's only ErrNotGranted comes from the same loop over the same `tools` against the same `g.Tools` (host_adapter/launch.go, Granted's tool loop).
- F9: partial -- `place` validates the id and `lookup` uses it, so `../x` is refused (TestLookupRefusesAnIdLikeOpen). Open still builds the same names a second time, with the ValidTicket error text copied word for word (F9 rest, blocking).
- F10: fixed for (a) and (b) -- TestLostClaimStopsTheRunner passed 25 out of 25 runs. By trace it kills both F10 mutants: without `errors.Is(err, ErrClaimLost) ||`, runner A returns an error and the test's Fatalf fires; without the entry claim test, the second runStages reaches the `prev` check (stateKinds holds `running`), returns "the entry after a running row ...", and Fatalf fires. The lower rows are not written; none blocks (see Tests).
- N1: partial -- the "no grant at the claim" case keeps Confirmed's reason, but the diff introduced a new wrong reason (F11).
- N2: fixed -- `modeWords` in mode.go, which storage.go calls. Analog N8 below.
- N6: fixed -- `knowledge_dropped` has `what` = the id or "field", with the sentence in `problem`; the test pins `what` exactly.

## Verdict lines

- run.go: blocker -- F11.
- state.go / record.go: blocker -- F9 rest.
- feed.go, free.go, rows/launches.go, rows/walk_data.go, record/mode.go, record/storage.go: fit.
- tests (Q5): fit -- the 3 probes killed. The source of every expected value is named in the new rows' comments. No duplicate row: the new rows are the F1, F4, F5, F6, F9 and F10 cases, and no older row covered them. One world per test.
- one road: fit -- no stage, harness or model literal in the changed code (grep, 0 hits; positive control: run_test.go, 10). The no-resume road is taken from the profile's `resume_argv`, the same carrier the feed uses.
- VARIETY: fit -- a profile without resume_argv now leaves debts, and the run goes on. A row whose `group` is not a number is not counted; that lowers n and blocks nothing.
- factory node (project differs / free agent): fit_with_fixes -- the commit carries neither answer and no AR-n; N3 goes to the NX squash (dispatch non-goal), so this round answers nothing new.
- DUPLICATION AND CONSISTENCY: blocker -- F9 rest (record.go Open vs state.go place). Non-blocking: N8, N9. The F8 predicate repeats Granted's membership test by design (the F8 option the first review offered).
- CODE QUALITY: fit -- no new function over 60 lines or 3 nesting levels; no dead branch.
- class completeness: walked (a) the record-name builders: grep `ValidTicket(|filepath.Join(s.Work, "free"|"free/" + ` finds exactly two, record.go Open and state.go place (F9 rest); (b) launches.yaml readers: walk_data, launches.go, grant.go:151 (L-478LOQ); (c) rendered text parsed back: feed.go is gone; brief.go `rowLine` is doored (`remains:`, node P-NB1); (d) Confirmed's reasons against the runner's grant check: F11; (e) mode-word lists in code: storage.go refusal (N8).

## Findings

F9 rest (blocking; free/record.go Open's name block vs free/state.go `place`). Open still runs `journal.ValidTicket`, builds `Record{name: "free/"+id, Dir: filepath.Join(s.Work, "free", id)}`, and runs `paths.Rel` itself. Its error text "free: %q is not a request id: %w" is copied into place. A change to the name rule, for example a Rel that is no longer relative to Project, has to be made twice, and a miss splits `start` from `run`. The first review's fix was one helper used by both. Fix: Open calls `place(s, req.ID)` after its maxRecord check, and place takes Open's more precise "work folder ... not inside the project" message. Next round owns: free/record.go (Open's first block, about 12 lines, additive and localized).

F11 (blocking; free/run.go `call`, the grant switch). Since this diff, `case !ok || !granted || g.FileSHA256 != stood` sends every failure of Confirmed after a claim with a grant to "the grant changed after this run started". Scenario: the harness is upgraded between stage 1 and stage 2. Confirmed then returns `false, "harness version changed"` (launch.go Confirmed's version check), while Grant is unchanged (granted, same sha). The road row says the grant changed, but it did not. The same happens for "no confirmed test launch in the probe receipt" after a new probe. At e4bdbd49 this case gave Confirmed's reason. Part C's "changed" text covers only a grant that is missing, `none`, or has another sha. Fix: decide "changed" by the grant alone (`stood != "" && (!granted || g.FileSHA256 != stood)`, or `stood == "" && granted`), then `!ok` -> `why`. Add a row to TestGrantChangeLeadsTheRequest if the stub's version reply can be changed after the claim. Otherwise name the gap in the report.

## Non-blocking

N8 (record/storage.go:86). The refusal "expected mode live, comparison or night" is a second list of the mode words in code. A schema row `live|comparison|night|dry` would accept `dry` while this refusal still names three words. This line existed before the diff, but the file is in this round's owns. Fix in the open round: render the refusal from `modeWords`.
N9 (rows/walk_data.go `walkLaunches`). Its error now reads "launches.yaml (A1): launches.yaml (C3-2): ...", which names two card ids. Drop the outer wrap or keep one id.
N10 (feed.go writeSaid). If the header row is reworded between page 1 and page 2 of one request (a package update mid-run), page 1's block is lost. The old regex had the same loss. Name it as a limit; no change asked.

## Siblings (the dispatch's three)

1. record.go Open beside place: blocks merge. The next round owns free/record.go (F9 rest).
2. gates.go has no `droppedKnowledge`: does not block. `knowledgeLeft` calls checkKnowledge once per id, and checkKnowledge has no list-level rule besides the field form (gates.go checkKnowledge: index empty -> none, not a list -> one sentence, then per-id membership), so the output equals one whole-list call. The doc line "the runner repeats no loop of it" means the membership rule only. Seam for N4c (which opens gates.go for N5): converge to a `droppedKnowledge` returning (id, sentence), or keep knowledgeLeft in step if NG ever adds a list-level rule.
3. host_adapter/grant.go:151: stays with L-478LOQ (import cycle). Not blocking.

## Tests (Q5)

The lower F10 rows not written: fixture table reorder/rename, the stub step `run factory free status`, a missing request file, readRows on a broken line and on an oversized file. None blocks. readRows and readRequestFile both refuse the safe way (state.go readRows: "is not a JSON object"; free.go readRequestFile: missing/empty/over the bound). An untested refusal there turned into a skip would make a later stage read fewer rows, but it would not launch beside a live claim. That makes these rows weaker than the claim-road rows (a) and (b), which are now written. Since a round is open for F9 rest and F11, the two Common read rows (missing request file; readRows broken line) are cheap to add there. They are recommended, not required.

## Spot-checks

- No Cyrillic in the diff or the commit message (python count 0; positive control on a Cyrillic word: 5). The diff adds no CR.
- `stateKinds` holds `running` (state.go), so the F10(b) trace holds.
- F4 test: the 2nd launch's stdin holds "`checks` holds 3 checkers" and, without the mutant, KN-999 (probe 3 output).
- CI and ratchets of c2b4aee1: not read; the dispatch names no CI run. The builder's report with `similar:`/`friction:` was not attached and was not checked.

## Trail

- Read: the first review whole; part C N4a delta (lines on Road, launch fields, T1 knowledge, tests); the diff e4bdbd49..c2b4aee1 whole; run.go runStages and gate/call; state.go place/lookup/readRows/stateKinds; feed.go writeSaid; free.go readRequestFile/start; record.go Open; gates.go checkKnowledge; rows.go `table`; host_adapter launch.go Confirmed and Granted; grant.go Grant; brief.go rowLine; testdata/stub/planbad.json.
- `git status --porcelain` printed nothing before probe 1, between the probes, and after probe 3; HEAD c2b4aee1470b.
- Control: `GOTOOLCHAIN=go1.26.12 go test -count=1 ./tools/free/ ./tools/record/ ./cmd/factory/ ./tools/rows/` -> `ok factory/tools/free 9.106s; ok factory/tools/record 1.370s; ok factory/cmd/factory 0.804s; ok factory/tools/rows 0.716s`.
- `go test -count=25 -run 'TestLostClaimStopsTheRunner|TestBeatsSurviveABusyLock' ./tools/free/` -> `ok factory/tools/free 26.087s`.
- Function lengths: `awk '/^func start\(/,/^}/' free.go | wc -l` -> 40; sayFront 19; launched 19.
- probe 1 (mutate_once.py --root clone): run.go `session != "" && r.canResume {` -> `session != "" {`; TestNoResumeLeavesDebts; control PASS; mutant `run_test.go:403: executor launches 1, kinds [... stage_start dead dead_end]` -> `outcome: killed`.
- probe 2: run.go `kindOf(row) == "stage_start" && row["stage"] == st.ID && row["group"] == float64(k)` -> `kindOf(row) == "stage_start"`; TestStartRunsStages; mutant `run_test.go:96: launch fields or the second checker's brief`, log holds `"attempt":"free_check/2/4"` -> `outcome: killed`.
- probe 3: run.go `if pred != pagescheck.PlanForm {` -> `if pred != pagescheck.PlanForm || len(form) > 0 {`; TestOneReturnHoldsBothKinds; mutant's 2nd launch stdin lists only form problems -> `outcome: killed`.
- Greps: record-name builders (2 hits, record.go:36/43-44, state.go:41/44); launches.yaml readers (walk_data.go:121, launches.go:16/22, grant.go:151, run.go:358); literals as in One road.
