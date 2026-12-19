# Code review t-10326PGG: PR 101 piece 3 fix round, nodes C and D

critic: t-10326PGG. Tree /home/user/wt/t-10324PGG at 93489af5, diff 82608276..93489af5 (C 5e340049, D cbeb2aca + 93489af5). Spec: forge/specs/20261215-pr101-piece3-fix-draft.md (nodes C, D, sections 1, 3, 4, 12, 13).

## Verdict

overall: blocker -- failure_class: capability. 3 blocking findings, all in C's files, each a small fix (F1, F2: go_checks reds that fail D's DoD key "crap 0, cognitive rc 0"; F3: a record admits stages that are not on its own route).
node C (record, cmd record): blocker -- F1, F2, F3; F4 to fix in this round. The rest is as written.
node D (exit_check, exit_cli): fit_with_fixes -- F5, F6 (non-blocking). Every behaviour item is done as written, and the three test rows I probed kill their mutants.
tests: fit_with_fixes -- 3 of 3 probe mutants killed. F6: one contract_test row claims more than it pins. Sizes: TestLocalCoverage 59 lines, TestRecordValidators 35, TestTypedStory 30, TestProtectedBatch 41, TestLocalFiles 28.
RULES Minimal code: fit -- removed lines exceed the estimates (C -474 against 300, D -134 against 70). None of the deleted symbols has a caller left (siblings below).
RULES Refusals and doors: fit -- every new or reworded refusal names a door this tree has, and a test opens it (spot-check 3).
RULES Identity and evidence: fit -- the free record has no stage state. A paused routed record still leaves through `record resume` (unchanged).
RULES Writing factory code: blocker -- F1, F2. Each fix has a case that fails without it (probes).
RULES Universality across projects: blocker -- F3: the closed route variety is read as a union of all routes. The spec greps find 0 hits in C/D files.
RULES One action, one way: fit_with_fixes -- F4, F5.
RULES Continuity between stages: fit -- X7 is always unknown and never met. An invalid gate table gives unknown with exit 3. A free record gives unknown "stages".
RULES Changing the factory: fit_with_fixes -- F7.
architecture (AR-1, routes/gate rules/empty outcomes/writer as rows): blocker -- F3. AR-1 is touched but not named (F7).
VARIETY: fit -- an unknown stage gives exit_check unknown. An unknown route in a sealed record is unreachable, because the package digest binds routes.yaml. On the free path nothing blocks: Pause refuses with a door, and the exit check adds no demand.
one road: fit -- the free record runs through the same Init/Add/Revise/Stale/Load/validate with one branch (stageFor; body's Free branch). That branch serves only the task's own condition (no stage) while the shared mechanism is still reached. Pause/Resume refuse on a free record with a door that leads into the same Load (spec node C, W-564PGG).
factory node (project differs / free agent): fit -- C and D carry both answers, and the code matches them (TestFreeRecord shows the shared writer on a path with no stages).
DUPLICATION AND CONSISTENCY: fit_with_fixes -- F4 (FACTORY_STORY read twice beside local/caller.go), F5 (predicate words repeated). The schema and route are each read through one reader: grep for `ReadSchema|Routes` gives 19 hits, all through rows.
CODE QUALITY: blocker -- F1, F2. No function over 60 lines or 3 nesting levels in the diff. No dead branch apart from the one noted under seams (ExitCode's `met`, by ruling F-a).
W-564PGG: fit -- the free record keeps notes rows plan, evidence (path under stories/<id>/evidence/), change, question and next_step. A next-day Load in a new Store returns the five live rows (TestFreeRecord), and through the CLI: start, add, load (TestRecordFreeSession).
production lines against the estimates: C +117/-474 against +70/-300; D +41/-134 against +15/-70 (my count of nonblank lines, the same as the builders'). C's extra adds are the start action, the F-f guard, Free/Routed/IsFinal and stageFor; D's are the two constants and the new loadRules signature. I found no padding. Tests: C +198/-91, D +98/-227.
class completeness: surface "stage admitted to a record": enter, checkStates, checkItem, Required and IsFinal walked (F3); the removed-symbol callers and the exit result readers walked (siblings); go_checks reds read for every node, and the ones outside C/D are named with their files under seams.
probe: 3 runs through forge/tools/mutate_once.py --root /home/user/wt/t-10324PGG, each with its control run green -- P1 killed, P2 killed, P3 killed (Trail).

## Findings

1. blocks -- factory/tools/record/history.go::checkItem (history.go:31). go-crap: cyclomatic 17 > 15, crap 23.7 > 20. The cause is C's stage condition `v.doc.Free() && row.Stage != "" || !v.doc.Free() && v.doc.Stages[row.Stage].State == ""`. Smallest fix: move it into `func (d Story) rowStage(stage string) bool { if d.Free() { return stage == "" }; return d.Stages[stage].State != "" }` and call `!v.doc.rowStage(row.Stage)` (cyclomatic 14). TestRecordValidators' two stage rows pin it.

2. blocks -- factory/tools/record/pause.go::checkStates (pause.go:13). go-cognitive 16 > 15. C added the free-map check and inlined the timestamp check of the removed checkStageDetails. Smallest fix: move `if d.Free() && len(d.Stages) != 0` into storage.go::checkHeader, next to the route check (14).

3. blocks -- factory/tools/record/contract.go::loadContract binds `stages` as the union of all routes. pause.go::enter, pause.go::checkStates and story.go::Required then check a stage against that union, not against the record's own route. Before C, the contract held one route's list (rows.Load). Witness, in a scratch copy of the module (not the review tree) with a second routes.yaml row `quick: [sources, report]`: `Init(quick)`, then `Add(stage "plan", diff_hunks empty)`, gives err=nil. Load is ok, Stages=map[plan:open] and Required("plan")=[expectations checks diff_hunks]. So exit_check would judge `plan` on a route that has no plan (IsFinal is correct, because it reads its own route). Surface: route->stage membership. Neighbours walked: checkItem (correct once Stages is), IsFinal (correct), Check (Routed only). Smallest fix: `func (d Story) onRoute(stage string) bool { return slices.Contains(d.rules.routes[d.Route], stage) }`, used in enter and checkStates in place of `d.rules.stages[stage].ID == ""` and as a guard in Required. Add one TestRecordValidators-style row with a second route in a testpkg copy.

4. fix in this round -- cmd/factory/project.go::operatorProject (LookupEnv + TrimSpace) and cmd/factory/record_cli.go::recordCommand (Getenv, untrimmed) each parse FACTORY_STORY. local/caller.go::InLaunch/LaunchField is the env reader the repo has. The two semantics agree today only because operatorProject runs first; a caller of recordCommand that skips it gets the untrimmed reading. Smallest fix: one reader, `local.FreeTicket() (ticket string, marker bool)` in caller.go (A's file; the Lead routes it), or, inside C's owns, one helper in project.go that both call. Extend it, don't re-implement.

5. non-blocking -- the predicate words `row_or_empty` and `knowledge_outcome` exist as literals at factory/tools/pages_check/due.go::gatePairs and ::DueRuleLines' `r.Predicate == "row_or_empty"`, and again as constants at factory/tools/exit_check/check.go. Smallest fix: pagescheck exports the two names, and gatePairs and exit_check use them (due.go is A's file; the Lead routes it).

6. non-blocking -- factory/tools/exit_check/contract_test.go::TestAbsentGateRules, the new row's comment reads "implied column present, but no rule carries the knowledge predicate". Trace: pages_check/due.go::checkGateRows requires exactly one rule per gatePairs pair. The row has no knowledge_outcome@exit and no rows_walk@ci, so ReadGateRules errs and loadRules returns before RuleFor. The `{"rows":[]}` row of the same table already pins that refusal. No row reaches loadRules' `okKnowledge` false branch, and while checkGateRows holds that branch cannot be reached. Fix: drop the row, or say what it pins ("a table missing a declared pair is refused"). Keep loadRules' comma-ok (safe direction).

7. non-blocking -- commits 5e340049, cbeb2aca, 93489af5 and the hand-back notes name no AR-n or RULES lines (RULES Changing the factory). They touch AR-1, Universality, One action, Continuity, and Refusals and doors. Fix: the Lead's merge commit names them.

## Seam and class notes

- C -> D seam kept: record.Story.Free/Routed/IsFinal, and exit_check has no route literal. The spec greps (section 1) over rows, record and exit_check non-test files give 0 hits for `.note(` and, for `(stage|route)... ==`, only rows/walk_data.go::validPair (B's; section 13 Q1 rules it for B's fix round). The positive control is 6 and 3 hits on 895ce1a0's trace.go.
- go_checks reds outside C/D, for the Lead: rows/schema.go::check, ::bindEmpty, rows/rows.go::readRoutes, ::load, rows/walk_data.go::validPair, ::walkReaders (B); pages_check/due.go::checkGateRows, errcheck at local/package_data_test.go:33 and pages_check/pages_check_test.go:297, :360 (A); rows/walk_test.go:36 (B); secret_rows/secret_rows.go::LoadWithPatterns, and errcheck at secret_rows.go:87 (E). C/D files have no errcheck red.
- result.go::ExitCode's `met` case and the `provisional` field have no producer in piece 3. That follows ruling F-a and the F-c move, and later readers are planned (the frame spec's section 2 dashboard reads provisional reasons). Not a finding; the piece 6 carrier should list the Provisional producer with item (3).
- Deviations judged: C embeds *rows.Schema in contract (one reader, sound). C added a `--route` flag on start (it carries the routed refusal, and its door exists). D owes the plan check note for a requirement added at a later stage (safe direction, a consequence of F-c). D flags both rows when two live results share a key (matches "count above 1"). D's renamed-final row rewrites four files (sound). Lead rulings F-a, F-b, F-c and F-f are applied, and I found none unsound.

## Spot-checks

1. Siblings: grep for every removed symbol (Explained, IsLocalLateRequirement, DeferLocalPlan, LocalLateRequirements, AskLocal, AnswerLocal, LocalQuestion(s), repairFrom, storyRoute, SupportedPilot, validIssued, checkKnowledge, lateTestLinks, lateCheck, editSource, rewind, nextStage, checkRoute, recordQuestion, rows.Load) over factory *.go/md/yaml/json gives 0 hits. The positive control, `ReadSchema|Routes` with the same shape, gives 19. The prose search `ask-local|answer-local|local_questions|story start` gives only the new `record start` texts (control: `record load` gives 3).
2. Exit result readers: only cmd/factory/exit_cli.go (grep `exitcheck.`). The Result shape is unchanged, and `--issued` is refused as before (TestExitCLIIsNotAnApproval).
3. Doors: "names no stage" -> add without --stage (TestFreeRecord). errFreePause -> a next_step note plus load (TestFreeRecord, TestRecordFreeSession). The checkHeader route text and the "story absent" message -> `record start` (TestRecordFreeSession). The ticket refusal names QA-1 (same test). writerDoor -> a findings row (record_test.go findings rows). requirePlan and requireResults name the record's own stage -> `record add --stage` (TestLocalCoverage "planned").
4. F-f: an empty FACTORY_STORY is refused (TestRecordEmptyTicketIsAMarker), and so is FACTORY_KIND (TestRecordFreeSession). The CLI add row goes through runRecord, past operatorProject, but the load and start rows cover the same action-agnostic branch.
5. Gate validator: the only call is pagescheck.ReadGateRules (check.go::loadRules). RuleFor finds rules by predicate.
6. The evidence path accepts only `stories/<id>/...` (fields.go::checkPath, shared with routed rows, pinned by record_test.go's path rows). The file need not exist yet; that behaviour predates C.
7. Hygiene: no CRLF change in modified files; 0 Cyrillic lines in the diff (positive control on `Ж`: 1).

## Trail

- Read: spec sections 1, 2 (C, D), 3, 4, 12, 13; factory/RULES.md whole; frame spec section 1 (variety walk, AR-1); notes.md, go-crap.txt, go-cognitive.txt, go-errcheck.txt; `git diff 82608276 5e340049` and `5e340049 93489af5` (all 22 files); record storage.go, history.go, pause.go, story.go, fields.go::checkPath/availablePath; rows/rows.go::readRoutes; pages_check/due.go::checkGateRows/RuleFor; exit_check result.go, exit_cli.go; data routes.yaml, stages.yaml, record-schema.yaml; deleted local_route.go::editSource/checkRoute at 82608276.
- `git status --porcelain | wc -l` -> 0 (before, between and after the probes).
- Control: `GOTOOLCHAIN=go1.26.12 go test -count=1 ./tools/record ./tools/exit_check` -> `ok factory/tools/record 0.634s`, `ok factory/tools/exit_check 0.352s`. `go test -count=1 -v -run 'TestRecordFreeSession|TestRecordEmptyTicketIsAMarker|TestLocalRecordCommandsRefuseAWorker' ./cmd/factory` -> three `--- PASS`, `ok factory/cmd/factory 0.042s`.
- P1: target record/fields.go, `if c.Sections[row.Section].Writer == "tool" && row.Empty == "" {` -> `if false && ...`, TestWriterColumn: control `--- PASS`, mutant `record_test.go:451: expected refusal without writing, got <nil>` / `--- FAIL`, `outcome: killed`.
- P2: target exit_check/trace.go::priorResults, `if row.Stage == r.Stage || row.Section != "results"` -> `!=`, TestLocalCoverage: control all rows PASS, mutant `--- FAIL: TestLocalCoverage/unlinked_tests_result_seen_at_the_final_stage` and `.../renamed_final_stage_gives_the_same_notes` (diagnostics lack RES-1). Killed. My output filter cut the runner's `outcome:` line; the tree was clean after the run, and a mismatch would have left it dirty.
- P3: target record/story.go::IsFinal, `return stage == list[len(list)-1]` -> `return stage == "report" && list != nil`, TestLocalCoverage: control PASS, mutant `--- FAIL: .../renamed_final_stage_gives_the_same_notes` (`Diagnostics:[]`). Killed; same note on the outcome line.
- F3 witness, in a scratch copy /tmp/claude-0/s/994208489731/scratchpad/t-10326-1/factory (the routes.yaml row added and zz_route_test.go placed only there): `add at plan on route quick: err=<nil>; load err=<nil>; stages=map[plan:{open ...}]; IsFinal(report)=true; Required(plan)=[expectations checks diff_hunks]`.
- Function sizes: a Python counter over the touched files (listed under tests).
- Line counts: a nonblank +/- count of `git diff` for production and _test files per node (above).
