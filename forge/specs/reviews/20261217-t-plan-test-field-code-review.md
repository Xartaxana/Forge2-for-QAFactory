# Code review: plan test field, N1 (t-10423LOQ, critic)

Diff: `git -C /home/user/wt/t-10422LOQ diff HEAD~1 HEAD`, commit d5e3d185 on w/t-10422LOQ (28 files). Spec: forge/specs/20261217-plan-test-field-spec.md N1 as amended by "Revision r2". Coordinator rank: Lead.

## Verdict lines

- N1 diff: fit_with_fixes -- the code matches N1 as amended by r2 and all three probes were killed. Five test/commit fixes are owed before merge, and none of them blocks.
- fit to spec (r2): fit_with_fixes -- (19)-(21) are read only on `known && grouped[route]` (F6). There is one helper, `rows.TestPageProblem`, called by the walk and by `newRunner` (F10). `PackageDefect` is raised at `newRunner`. The slot is filled from `table[0].TestPage`, and assignments.yaml is byte-exact. The deviations are F11 (a cut row was kept, and the required `Expected from:` was not written) and F12 (stub bytes): findings 2, 3, 4.
- tests (Q5): fit_with_fixes -- 3 of 3 probe mutants were killed. Each new branch has a killing row (see the trace below). Problems: one row was cut by the spec but kept, two duplicate rows, a misplaced source comment, and missing sources: findings 1-3, 6.
- one road (Q12): fit -- `free run` (run.go `runStages` -> `newRunner`) and `free next` (next.go `next` -> `newRunner`; `gateHanded` -> `r.gate` -> `problems` -> `Gates[plan_form]` -> `checkPlan` -> `testingProblems`) pass through the same T1 and the same start check. The page id is one data row read by `rows.FreeStages`. No language, project or case branch.
- factory node (`project differs:` / `free agent:`): fit -- spec 1.4 carries both answers. The diff adds no project-facing form.
- VARIETY: fit -- if the field is absent, null or not a boolean, the plan gets a T1 problem the planner can fix (door: plan.json). An unknown test_page gives `local.PackageDefect` with the install door. A blank page is caught by the reader. No silent default, no hand-off to a person.
- architecture / invariants: fit_with_fixes -- the producer (planner text: `tests_product` line + slot) and the reader (`readPlan`/T1) land in one commit. The `test_page` producer (data) has its readers (FreeStages, brief, walk, newRunner). The commit names the 1.2 rows only in part: finding 5.
- DUPLICATION AND CONSISTENCY: fit -- none found. I grepped `range p.Checks|ContainsFunc(p.Checks` over free/*.go (non-test): the only hits are checkerProblems:200 and the new line 247. checkerProblems counts pages per group for (14) and is no reusable "page in any group" helper. The problem text has one builder (`TestPageProblem`), called by walk.go:83 and run.go:81. No new tokenizer or path resolver.
- CODE QUALITY: fit_with_fixes -- testingProblems is 20 lines with nesting 1. freeRowProblem gains 2 cases. checkPlan gains 1 line. No dead branch and no unread result. One misplaced comment (finding 1).
- seams: fit_with_fixes -- the r2 additions to golden.json, assignments.yaml and mechanisms.json are additive and in place. run_test.go reorders a neighbour's doc comment (finding 1).
- class completeness: the sibling axes walked are: the led road (`free next`), which gets the same T1 and the same start check through `newRunner` (next.go:39), checked by trace; T2-T4 untouched (no hunk in the `Gates` entries for work/check/save forms, and `afterGate` is untouched, as F6 of section 6 ruled); `cmd/factory/project.go::freeToolWords` and `rows/walk_data.go::walkLaunches` (unchanged readers of `FreeStages` that now also refuse a table without test_page, which the spec intends). Neighbours in the same artifact (TestGates, TestFreeStages, walkCases) were walked for `Expected from:` sources (finding 3).
- shrink-only ratchets: none -- the diff touches no ratchet file. mechanisms.json is read by `size_ratchet.py` (the builder's layer reports exit 0; CI not read by me).
- tuned to U3 (W-586LOQ): fit -- no `U3`, `U-D<n>` or `n7-` token in the `factory/` additions (grep count 0). The only production occurrence of `deep-look` is the data row of free-stages.yaml. The rule is keyed on the planner's answer "tests a product", not on U3's defects. Origin text (n7-13) appears only in forge/mechanisms.json, which is the right place for it.
- mechanisms.json: fit -- both rows have all six answers. `gate:T1` gained the clauses of protects, origin, cost (F8 wording) and detector (F5), with no new id. The detector's calibration row exists: forge/calibration.md K18 (L-497LOQ, W-630LOQ) on main.
- RULES.md headings touched: Minimal code (gate boundary), Refusals and doors, Contracts between code and roles, Universality across projects, One action one way, Continuity between stages, Writing factory code, Changing the factory. That is the 1.2 list. No RULES.md text is edited.
- probe: 3 runs via forge/tools/mutate_once.py --root /home/user/wt/t-10422LOQ: 3 killed, 0 survived, 0 invalid. Before the first run the tree was clean, and each run's own control passed.
- similar:/friction: not checked -- the builder's report prose was not attached, only its mechanical layer.

## Findings

1. run_test.go:175-177, fix before merge (non-blocking). `TestStartRefusesATestPageOutsideTheIndex` was inserted between `TestGrantChangeLeadsTheRequest` and that test's doc comment. As a result, the grant test's `Expected from: part C N4a delta, 13.1 and 13.9 ...` now sits above the new test, and the grant test has no source line. Base: lines 175-177 were comment, comment, `func TestGrantChangeLeadsTheRequest`. Fix: move the new function and its own single `Expected from:` line above line 175, or below the grant test, so the grant comment again sits directly over `func TestGrantChangeLeadsTheRequest`.
2. gates_test.go:203, fix before merge (non-blocking). The row "T3 plan from before the field (E7)" is the `Gates[CheckForm]` half that r2 F11 cut. `CheckForm` never reads `tests_product`, so the row kills no mutant of new code. The half F11 kept (readPlan adds no `Malformed` entry) was not written as its own row. That behaviour is still checked by the existing gates_test.go:200 "T1 null lists read as absent" (route work, no `tests_product`, want ""): a `Malformed` entry from readPlan would be appended by checkPlan line 265 on any route, and that row would fail. Fix: delete row 203. The report should name gates_test.go:200 as the row carrying E7's readPlan half.
3. gates_test.go:69-71 (TestCheckPlan), gates_test.go:175 (TestGates), free_stages_test.go:16, fix before merge (non-blocking). F11 requires the new rows (19)-(21) of TestCheckPlan to name W-630LOQ and this spec in their `Expected from:`. The comment still says "checks (2)-(17)" only. The new TestGates rows (201-202) and the new TestFreeStages rows (test_page absent / on a later row) have no source either. Fix: add `(19)-(21) and the test_page column: W-630LOQ, spec 20261217-plan-test-field r2 (E1, E2, F6)` to those three comments.
4. testdata/stub/*.json (12 files), non-blocking, the Lead's call. F12 asks for the anchor `...checker\", ` to be replaced exactly by itself plus `\"tests_product\": false, `. All 12 stubs instead read `... \"tests_product\": false,\"actions\"`, with the trailing space missing (word-diff: 12 x `+\"tests_product\": false,\"actions\":`). The embedded JSON is unchanged in meaning, so nothing fails today. Fix: add the space in the 12 files, or the Lead records the deviation.
5. Commit d5e3d185 message, DoD (g), non-blocking. The message gives how each invariant is kept for 7 of the 13 rows of 1.2. Missing: "Universality: project differs / free agent" (1.4), "a change finds its twins" (similar:), "Writing code: function bound", "Changing the factory: producer and readers in one commit". The fixtures and the axis block are present, with no Cyrillic. Fix: amend the message with those four lines before merge.
6. gates_test.go:110 and :114, non-blocking, a defect in the spec's test list (designer). "false not judged" (line 110) is byte-identical in edit, answer and want to "valid" (line 84), since base now carries `TestsProductOK: true, TestsProduct: false`. "14 true, page in two groups" (line 114) passes on checkerProblems' text whatever testingProblems does: `has()` checks presence only, and the only new code that row reaches emits nothing for a page that is already in a group. It duplicates line 100. Fix: cut line 110 (or rename line 84 "valid, false not judged") and cut line 114.

Not a finding: freeRowProblem's blank and whitespace sub-cases (free_stages.go:45) have no row. That mutant is equivalent at the door: any id not in the index, `""` and `" deep-look"` included, is refused by `TestPageProblem` in the walk (walkCases "test page outside the index") and at `newRunner`.

## Seam and class notes

- Twins: the producer (assignments.yaml line B + slot `%(test_page)s`, brief.go:188) and the reader (`readPlan`, gates.go:172) are in one commit. `TestPageProblem` has two callers with one text. `newRunner` refuses before `noFlowFirst` on the led road and before any launch on the code road.
- Builder's note on test 2 (rows on `work_checked` instead of `work`): correct under r2 F6. On `work`, (19) is not read, so the spec's r1 rows would have wanted "".
- F6 of section 6 (`afterGate` past a failing gate row) remains a separate work-list node, as the Lead ruled. Not reopened.

## Spot-checks

- assignments.yaml byte-exact: script /tmp/claude-0/s/381213511738/scratchpad/t-10423LOQ-1/bytes.py printed `assign A,C counts 1 1`, `assignments equal True CRLF old/new 0 0`. Golden: 3 changed cases of 21, each `A,C 1 1 want ok True added slots {'test_page': [{'text': 'deep-look'}]} slots kept True rest same True`. Positive control: the same script's stub check, run with a wrong anchor (a space before the insert), printed `MISMATCH` for all 12. So the comparator does fail on a byte difference.
- DoD (d): `grep -rn deep-look --include=*.go factory/tools factory/cmd | grep -v _test.go | wc -l` -> 0. Control without the filter: walk_test.go, gates_test.go, save_test.go.
- DoD (e): deep-look in assignments.yaml 0, `%(test_page)s` 1, test_page in free-stages.yaml 1.
- Cyrillic: diff 0, commit message 0, by a Python regex over U+0400-U+04FF. Control: 'тест' -> 4.
- CRLF: no changed file differs in CR count between base and head.
- `PackageDefect` text names `factory install --project <folder> --trust-sha256 <digest>` (local/refusal.go:23).

## Trail

Read: spec whole (r2 first); diff of factory/tools, factory/data, forge/mechanisms.json; gates.go 177-190, 194-215, 234-270; gates_test.go 62-130, 175-205; run.go 50-86, 595-625; run_test.go 165-190 (base 174-178); next.go 30-60; walk.go 30-90; free_stages.go diff; local/refusal.go PackageDefect; forge/tools/mutate_once.py whole; forge/calibration.md K18; RULES.md headings; owner-words W-586LOQ.

Commands (output verbatim, trimmed):
- `git status --porcelain | wc -l` -> 0 (before probes and after each).
- `go test ./tools/free ./tools/rows` (control) -> `ok factory/tools/free 30.900s`, `ok factory/tools/rows 0.360s`.
- probe 1: gates.go `case !p.TestsProduct:` -> `case false:`, TestCheckPlan. Control PASS; mutant `one-page group: want "", got ["`tests_product` is true: page 'deep-look' goes among the pages of one checker in `checks`"]`, `outcome: killed`.
- probe 2: run.go `...TestPageProblem(r.table, r.index); why != ""` -> `why == "x"`, TestStartRefusesATestPageOutsideTheIndex. Control PASS; mutant `test_page outside the index: <nil>`, `outcome: killed`.
- probe 3: gates.go `known && grouped[p.Route]` -> `known && later[p.Route]` in the testingProblems call, TestCheckPlan. Control PASS; mutant fails `19 absent, work` and `true on work, no page`, `outcome: killed`.
- Traced, not probed: dropping the executor check -> row "20" fails; dropping the group check -> row "21" fails; readPlan always OK -> TestGates "T1 tests_product a string" fails; `TestPageProblem` always "" -> walkCases "test page outside the index" and run_test fail; brief slot dropped -> TestChosenKnowledgeSlots clause and RenderBrief's unused/unfilled refusal; `stage.TestPage` copy dropped -> TestFreeStages valid case `got[0].TestPage != "p"`; later-row case dropped -> "test_page on a later row".
- stub word-diff: `12 +\"tests_product\": false,\"actions\":` / `12 -\"actions\":`.

## Lead check of the fix round (076240f0 on reviewed d5e3d185)

Border: 0 (15 files, +17/-17; test files and stub fixtures only; `git diff d5e3d185 076240f0 -- factory ':!*_test.go' ':!*testdata*'` empty; no new function, branch, state or write path). Builder model below the Lead: the Lead checks.
- fixed: 1 run_test.go, TestStartRefusesATestPageOutsideTheIndex above the grant test's comment, its own Expected-from kept.
- fixed: 2 gates_test.go, row "T3 plan from before the field (E7)" cut; TestGates comment names the null-lists row as E7's readPlan half.
- fixed: 3 Expected-from lines naming W-630LOQ and spec r2 in TestCheckPlan, TestGates, TestFreeStages.
- fixed: 4 12 stubs read `false, \"actions\"` (happy.json diff read).
- fixed: 5 commit message carries the four lines, axes and tier.
- fixed: 6 rows "false not judged" and "14 true, page in two groups" cut.
Questions: spec fit, edges, error direction -- unchanged (no product code); tests -- the three probes ran on kept rows (rows 20, 21, 19 absent work); duplication -- two duplicate rows removed, none added; code quality -- n/a (no code); seams, ratchets, universality, architecture, CRLF -- no file of those kinds touched; class completeness -- the stub class closed (12 of 12).
