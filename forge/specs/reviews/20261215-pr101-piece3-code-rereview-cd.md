# Code re-review t-10328PGG: PR 101 piece 3 fix round 2, nodes C and D

critic: t-10328PGG. Tree /home/user/wt/piece3-int at 020dca16 (read only). Diff `git diff 93489af5 020dca16 -- factory/tools/record factory/cmd/factory factory/tools/exit_check/contract_test.go` (C 4ce2cca1, D 66ff94ed): 8 files, +64/-13. The list to check is the previous verdict, 20261215-pr101-piece3-code-review-cd.md (F1..F7).

## Verdict

overall: blocker -- failure_class: capability. 1 blocking finding (N1). The probe shows the reworded checkStates refusal has no row that kills a mutant of it, which leaves the dispatch edge "each new refusal has a test row that kills a mutant" unmet. N2..N5 are fix-before-merge items for the same small C round. All seven previous findings are closed or ruled.
previous F1 (history.go::checkItem crap): fit -- fixed at history.go:39 with story.go::rowStage (story.go:154), exactly the prescribed move. Same truth table: free gives stage=="" and routed gives State!="". go-crap on 020dca16: `0 findings`.
previous F2 (pause.go::checkStates cognitive): fit -- the free-map check moved to storage.go::checkHeader (storage.go:78). checkStates' only caller is storage.go:88, at the end of checkHeader, so the move is equivalent. The only side effect is the order of messages when a record breaks both checks, which is harmless. go-cognitive: `0 findings`.
previous F3 (route membership): fit_with_fixes -- fixed in enter (pause.go:54), checkStates (pause.go:16) and Required (story.go:121) through story.go::onRoute, which reads the record's own route from routes.yaml rows. P1 and P3 kill their mutants. N1: the checkStates arm has no killing row (P2 survived). N4: the sibling fields.go::about is still open.
previous F4 (FACTORY_STORY parsed twice): fit_with_fixes -- the fix takes the option F4 allowed inside C's owns: project.go::freeTicket, called by operatorProject (project.go:140) and recordCommand (record_cli.go:94). recordCommand now trims; I judge that extra sound, because it gives one reading. N3: the freeTicket comment overclaims.
previous F5 (predicate words): fit -- A exports pagescheck.RowOrEmpty and KnowledgeOutcome (due.go:36-37), and they are used at due.go:77 and check.go:39-40. A's deviation, "rows_walk stays a literal", has 1 non-test site (grep), so nothing is duplicated. Accepted.
previous F6 (contract_test row): fit -- the row is dropped (contract_test.go). The refusal it claimed is still checked by the `{"schema":"gate-rules/1","rows":[]}` row of the same table (TestAbsentGateRules). D's deviation, dropping the row instead of rewording it, is accepted: F6 offered both.
previous F7 (AR/RULES naming): fit_with_fixes -- 4ce2cca1 names Universality, Writing factory code, One action, AR-1. 66ff94ed names Refusals and doors, AR-18. Still unnamed: C's reworded refusal (Refusals and doors) and Required's reader exit_check (Continuity), plus the first-round commits. The merges 6cd0c4cf and 81c12a53 are plain. Non-blocking. Fix: the Lead's PR 101 merge commit names them.
tests: blocker -- N1. P1 killed, P2 survived, P3 killed. The new row TestStageOffTheRoute is 32 lines in an existing file and builds one world. Expected values come from F3, and it is no duplicate (`unknown stage` has 1 hit in the record tests).
RULES Writing factory code: fit -- F1 and F2 move to the root cause. go_checks crap, cognitive and errcheck all return rc 0 on 020dca16.
RULES Universality across projects: fit_with_fixes -- membership is read from routes.yaml rows, and the diff adds no stage or route literal in production (grep below). N4: about still accepts a stage of any route. N5: the tag literal (pre-existing) is proposed as a node.
RULES One action, one way: fit_with_fixes -- F4 has one reader in cmd/factory. N3 covers the comment and the presence readers that remain.
RULES Refusals and doors: fit -- the new text "use a stage of this record's route in routes.yaml" names a door the writer has (`record add --stage <route stage>`). Routed writes at a route stage open it (TestRecordValidators control row). N1 is about the row that kills the refusal, not about its door.
RULES Continuity between stages: fit -- reader walked: exit_check/check.go:24-26. With an off-route stage, Required gives nil, which leads to unknown "stages" and never a pass. trace.go:187 is reached only after that check.
RULES Changing the factory: fit_with_fixes -- F7 residual.
architecture (AR-1, AR-18): fit -- AR-1: route membership now has one reader (contract.routes from rows.Routes). AR-18 is untouched: the exit result shape is unchanged.
VARIETY: fit -- an unknown or off-route stage is refused with a door on write and load, and exit_check gives unknown. No silent default.
one road: fit -- the free and routed records take the same enter, checkHeader and validation road. onRoute on a free record is false because the free route has no stages, which matches "a free record names no stage".
factory node (project differs / free agent): fit -- the answers are unchanged from the previous verdict. The fix adds no form a project holds.
DUPLICATION AND CONSISTENCY: fit_with_fixes -- N2 (the error literal twice in pause.go). rows/rows.go::bindRoutes' `onRoute` map is the union over all routes, used to check definitions. That is a different fact, not a second reader. A grep of `routes\[d.Route\]` gives 3 hits, all in story.go.
CODE QUALITY: fit_with_fixes -- N2 and N5. No function over 60 lines or 3 nesting levels. The clone ratchet output is rc 0 (notes).
builder deviations: C "did not re-read RULES" -- accepted, with F7's residual. C "red-before via Required, not via the Add witness" -- accepted. On the old code the Add is refused anyway, for `from: expected an earlier data row` (seen in P1's output), so the Add half kills only through the message assert. That is valid, and N1 closes the stored-record arm. D: both deviations accepted (F6).
siblings: fields.go::about stage arm -- in this round (N4): same class, one line. fields.go:160 body -- out: row.Stage has already passed rowStage, and Stages holds only on-route stages after checkStates. IsFinal and Routed -- out: they already read the record's own route. The about tag literal -- out of this round, proposed node (N5).
class completeness: surface "stage admitted to or named by a record". Walked: enter, checkStates, checkItem/rowStage, Required, IsFinal, Routed, body, about, stageFor, Pause/Resume. Reader side: exit_check check.go and trace.go.
probe: 3 runs through forge/tools/mutate_once.py with --root on a clean clone at 020dca16 (trail). Each control run was green: P1 killed, P2 survived, P3 killed.

## Findings

N1. blocks -- factory/tools/record/pause.go::checkStates (pause.go:16), test gap. Mutant P2 sets `!d.onRoute(stage)` back to the old union check, `d.rules.stages[stage].ID == ""`, and it survives TestStageOffTheRoute. No record test reseals Stages with an off-route or unknown stage: a grep of `Stages\[` in *_test.go finds only "sources" rows (record_test.go TestRecordValidators "state done" and "free stage map"). Scenario: on route quick, a resealed record holding Stages{plan} loads green under the mutant. Smallest fix: at the end of TestStageOffTheRoute, add `reseal(t, s, func(d *record.Story){ d.Stages["plan"] = record.StageState{State: "open", Since: "2026-01-01T00:00:00Z"} })` and require Load to fail with "unknown stage". Then the P2 mutant above must be killed.

N2. fix before merge -- pause.go:17 and pause.go:55 repeat the same refusal literal. Smallest fix: `var errOffRoute = errors.New(...)` beside errFreePause, used by both.

N3. fix before merge -- cmd/factory/project.go::freeTicket comment, "the one reader of FACTORY_STORY". There are 3 LookupEnv sites: project.go:132, tools/local/caller.go:10 (InLaunch) and tools/install/install.go:115 (presence). Fix: "the one reader of the FACTORY_STORY value in cmd/factory". Residual, proposed node P3-free-ticket-reader, owner the Lead: move freeTicket to local/caller.go as local.FreeTicket, and have InLaunch and install.go:115 call it (A's and install's files).

N4. fix before merge -- factory/tools/record/fields.go::about (fields.go:71) is a sibling C reported. `v.doc.rules.stages[value].ID != ""` accepts a stage of any route. Input: route quick, a findings row with `about: "plan"`. It is accepted, and it names a stage this record can never enter. No production reader matches about to a stage: a grep of `about` over exit_check non-test files finds 0 field hits, against a positive control of fields.go:126 `case "about"`. So the harm is a dangling reference, not a wrong gate. Smallest fix: `v.doc.onRoute(value) || v.seen.ref(...)`, with one row. The Lead widens C's owns by fields.go::about.

N5. fix before merge -- story.go:121 `d.rules == nil || !d.onRoute(stage)`: the first disjunct is redundant, because onRoute already tests `d.rules != nil` (story.go:150). Drop it.

Proposed node P3-about-tags, owner the Lead, outside this round. fields.go:69 keeps a closed tag set `{"knowledge","plan","onboard"}` in code (RULES Universality: closed variety lives in data). It predates C: `git log -S` gives 94e64dcf, the piece 3 base. Move it to a record-schema.yaml row read by contract.

## Seam and class notes

- C -> D seam kept: exit_check calls only Required, IsFinal and Routed. Required on an off-route stage gives nil, which leads to unknown.
- The Lead's 020dca16 edit (exit_check/check_test.go) and A, E, B's deviations belong to the other topic's diff and are not judged here.

## Spot-checks

1. Universality grep `(?i)(stage|route)\w*\s*[!=]=\s*"[^"]` over the added lines: 0. Positive control journal/commands.go: 1. The quoted stage names `"plan"`, `"quick"` and `"sources"` appear only in record_test.go.
2. Hygiene: 0 Cyrillic lines and 0 CRLF in the diff and in the 4ce2cca1/66ff94ed messages (positive control `Ж`: 1).
3. go-crap.txt `go-crap: 0 findings; coverage 3321/3705`; go-cognitive.txt `cognitive: 0 findings`; go-errcheck.txt `errcheck: 0 findings`.

## Trail

- Read: previous verdict; notes.md; the three go_checks files; the C/D diff; record story.go:110-160, storage.go:60-100, pause.go:1-95, edit.go:40-60, contract.go, fields.go:60-75 and :150-165, history.go; rows/rows.go:49-75 and :155-176; exit_check/check.go:15-40; record_test.go:405-528; factory/RULES.md (headings and the touched sections); frame spec AR-1 and AR-18.
- `git -C /home/user/wt/piece3-int status --porcelain | wc -l` -> 0. Clone: `git clone --shared --no-checkout` of the main checkout to scratchpad/t-10328PGG-1/tree, `git checkout 020dca16`, status 0. I probed a clone so the read-only integration tree that the other topic's critic reads was never mutated. The runner docstring names "the critic's clean review tree".
- Control (clone): `go -C factory test -count=1 ./tools/record ./tools/exit_check ./cmd/factory` -> `ok factory/tools/record 0.740s`, `ok factory/tools/exit_check 0.462s`, `ok factory/cmd/factory 0.358s`.
- P1: pause.go::enter `if !d.onRoute(stage) {` -> `if d.rules.stages[stage].ID == "" {`, TestStageOffTheRoute. Control `--- PASS`. Mutant `record_test.go:525: refused for another reason: refused: row 1: from: expected an earlier data row; name a live row id`, `--- FAIL`, `outcome: killed`.
- P2: pause.go::checkStates, the same change. Control `--- PASS`, mutant `--- PASS`, `outcome: survived`.
- P3: story.go::Required `if d.rules == nil || !d.onRoute(stage) {` -> `if d.rules == nil {`. Control `--- PASS`. Mutant `record_test.go:528: a stage off the route requires [expectations checks diff_hunks]`, `--- FAIL`, `outcome: killed`.
- After each probe the clone's status showed 0 lines.
