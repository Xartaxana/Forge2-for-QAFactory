# Code re-review t-10329PGG: PR 101 piece 3 fix round 3 (aeb N1, cd N1-N5)

critic: t-10329PGG. Tree /home/user/wt/piece3-int at 3d72ea63 (read only). Diff `git diff 020dca16 3d72ea63 -- factory/tools/rows/assignments.go factory/tools/rows/rows_test.go factory/tools/record factory/cmd/factory/project.go`: 7 files, +18/-6. Commits: 08774cf2 (B) and 508518d7 (C). What I checked against: aeb re-review N1, cd re-review N1-N5.

## Verdict

overall: fit_with_fixes. There are 0 blocking findings and 1 fix-before-merge (R1).
aeb N1 (rows/assignments.go::validatedAssignment, launch_at on a staged row): fit_with_fixes. The row is now refused at load (assignments.go:94), which is the prescribed fix, and M1 was killed. The refusal is no longer silent, but its text still does not name the field. See R1.
cd N1 (checkStates had no killing row): fit. The reseal row at the end of TestStageOffTheRoute kills M2, the same mutant that survived as P2 last round.
cd N2 (refusal literal twice): fit. `errOffRoute` sits beside errFreePause, is used at pause.go:17 and pause.go:55, and its text is unchanged.
cd N3 (freeTicket comment): fit. The comment now reads "in cmd/factory". The residual is opened as node L-459PGG (notes).
cd N4 (fields.go::about accepted a stage of any route): fit. It now uses `v.doc.onRoute(value)` (fields.go:71), and M3 was killed.
cd N5 (redundant `d.rules == nil`): fit. onRoute already tests `d.rules != nil` (story.go:150), so the behaviour is the same. The tag-list node is opened as L-460PGG (notes).
Lead ruling on the N4 row: fit. about now refuses a value it used to accept, which is a new refusal, and the edge asks for a row that kills a mutant of it. The row costs 2 lines (Add + unchanged) in an existing test and world, and M3 is killed through it. `unchanged` asserts no reason. That is sound here: the M3 kill shows that under the mutant the same Add is accepted, so the refusal on the real code comes from about.
tests: fit_with_fixes. M1, M2 and M3 were all killed. Neither new row is a duplicate: `unknown stage` has 2 hits in record tests, both inside TestStageOffTheRoute, and `launch_at` has 2 hits in rows_test, the "undefined stage" row (a different refusal) and the new row. The rows row asserts only the prefix "assignments.yaml (C3-2)", which matches every assignments refusal. That is fixed with R1.
no logic beyond the findings: fit. The diff contains only the five record lines, one conjunct and one comment.
no stage, route or rule-ID literal added: fit for production. The quoted literals added are 0 (grep in Trail). The test rows use fixture stage names and the "(C3-2)" prefix, in the table's existing form (the rows above use C3-3 and C3-1).
RULES Refusals and doors: fit_with_fixes (R1). errOffRoute keeps its door text.
RULES Universality / one road / VARIETY: fit. Membership is read from the record's own routes.yaml row. A free record now refuses `about: <stage>` and still accepts a ref, which matches "a free record names no stage". An unknown launch_at placement is refused, not ignored.
architecture: fit. AR-1 is named in 508518d7. 08774cf2 changes only a table-load refusal, so no invariant producer or reader moves.
DUPLICATION AND CONSISTENCY: fit. N2 removed the only duplicate. none found: `grep -rn 'unknown stage; use' factory --include=*.go` gives 1 production hit. Positive control: `errFreePause` gives 3 production hits.
CODE QUALITY: fit. go-crap `0 findings; coverage 3322/3705`, go-cognitive `0 findings` (notes files). The new code has no function, so nothing is over 60 lines or 3 nesting levels.
siblings: other stage references in record fields. fields.go:160 stays out as ruled last round, because row.Stage has already passed rowStage. story.go:124 is reached only behind onRoute. `about` is the only field kind that takes a stage (fields.go case list: text/list, rung, ref/refs, about, obligation, path). Other row-shape-only fields of assignments: `default_of` is a universality marker valid on any row. `launch_at` is the only field that has a meaning on only one row shape. No open sibling.
class completeness: surface "a value accepted where no reader reads it". Walked: about, checkStates, enter, Required, fields.go:160, launch_at on staged rows, launch_at stage names (checkLaunchAt), default_of.
probe: 3 runs through forge/tools/mutate_once.py with --root on a clean clone at 3d72ea63. Each control was green and each mutant was killed (Trail).

## Findings

R1. fix before merge, not blocking -- rows/assignments.go::compileAssignments (assignments.go:76). The new refusal (a staged row with launch_at) reaches the old text "row %d has a bad kind, stage or text, or repeats kind/stage". Input: the row 1 fixture plus `"launch_at": ["plan"]`. Output: "row 1 has a bad kind, stage or text…", although kind, stage and text are all valid, and launch_at, the field aeb N1 said the walk is silent about, is not named. The sentence no longer covers what the body checks. Smallest fix: make the text "row %d has a bad kind, stage or text, launch_at on a staged row, or repeats kind/stage", and give the rows_test row (rows_test.go:82) the reason `launch_at on a staged row` instead of the bare prefix. The fix is text only, with no new logic.

## Seam and class notes

- The rows change is additive: one conjunct, no reorder. FindAssignment and Launchable are unchanged, and no shipped staged row carries launch_at (data/assignments.yaml has launch_at at :42 and :73 only, both on null-stage rows, which the green full run confirms).
- aeb N2 (local.PackageBytes) is held for node A (notes). It is outside this round and not judged.

## Spot-checks

1. Universality grep `(?i)(stage|route)\w*\s*[!=]=\s*"[^"]` over the added production lines: 0. Positive control: factory/tools/journal/commands.go gives 1, which is also the only file under factory that matches.
2. Hygiene: Cyrillic 0 and CRLF 0 in the diff (positive control `Ж`: 1). The touched files are LF in the base and stay LF. The commit messages contain no Cyrillic.
3. The rows fixture `"stage": "sources",` appears once (data/assignments.yaml:6, no prior launch_at), so the row's edit cannot fail on a duplicate key.

## Trail

- Read: notes.md; aeb N1; cd verdict whole; the diff; assignments.go:1-125; rows_test.go:55-115; record_test.go:63-122 and :500-538; story.go:145-160; fields.go case list and :60-72; data/assignments.yaml:1-14; factory/RULES.md (headings, Refusals and doors); the 08774cf2 and 508518d7 messages.
- `git -C /home/user/wt/piece3-int status --porcelain | wc -l` -> 0. Clone: `git clone --shared --no-checkout` to scratchpad/t-10329PGG-1/tree, checkout 3d72ea63, status 0.
- Control: `go -C factory test -count=1 ./tools/record ./tools/rows` -> `ok factory/tools/record 0.666s`, `ok factory/tools/rows 0.261s`. TestStageOffTheRoute and TestLoadRefusesBrokenStory both `--- PASS`.
- M1: assignments.go `identifier.MatchString(a.Stage) && len(row.LaunchAt) == 0` -> `identifier.MatchString(a.Stage)`, test TestLoadRefusesBrokenStory/staged_row_with_launch_at: `rows_test.go:89: got 1 stages, error <nil>; want "assignments.yaml (C3-2)"`, `outcome: killed`.
- M2: pause.go::checkStates `if !d.onRoute(stage) {` -> `if d.rules.stages[stage].ID == "" {`, TestStageOffTheRoute: `record_test.go:536: a resealed off-route stage loads: <nil>`, `outcome: killed`.
- M3: fields.go::about `return v.doc.onRoute(value) ||` -> `return v.doc.rules.stages[value].ID != "" ||`, TestStageOffTheRoute: `record_test.go:531: expected refusal without writing, got <nil>`, `outcome: killed`.
- The clone's status was 0 lines after each probe.
