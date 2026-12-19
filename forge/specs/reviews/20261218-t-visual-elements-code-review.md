# Code review: visual elements, L-504LOQ (t-10454LOQ, critic)

Diff: `git -C /home/user/wt/t-10453LOQ diff a4e7df7b 81dcb31e`, one commit 81dcb31e on w/t-10453LOQ, 16 files. Spec: forge/specs/20261218-visual-elements-spec.md, with section 8 (r2) taking precedence. Plan review: forge/specs/reviews/20261218-t-visual-elements-plan-review.md. Gate: the planner's T1.

## Verdict lines

- diff 81dcb31e: fit_with_fixes -- 0 blocking findings. All three probe mutants were killed. My own whole-structure byte check came out equal. Three findings are non-blocking: one lying private name (F1), one test clause with no killing power (F2), and one witness count I could not reproduce (F3).
- fit to spec (r2): fit -- 2.1, 2.2 with 8.4, 2.3, 2.4 with 8.2/8.3 edits 1-4, 2.5, the section 4 siblings, and 8.6 are each present as written. The texts were checked word for word against the spec. Spot-checks below.
- edges (dispatch): fit. Traced on gates.go:266-283 at 81dcb31e:
  - `!grouped` returns nil before anything is read, so an ungrouped route gets nothing.
  - `!TestsProductOK` returns the old text unchanged.
  - `!TestsProduct` returns nil before `PersonSees*` is touched, so on tests_product false person_sees is not read.
  - Then the test_page pair comes through `heldProblems(p, test, "`tests_product` is true")`. With that lead-in the format renders the two old strings byte for byte.
  - Then `!PersonSeesOK` gives message (4), which matches 8.2 exactly.
  - Then `PersonSees` gives the view pair.
  - If view == test and the page is missing, both pairs come back (one per lead-in), as 8.5 accepts.
  - The free_stages messages are built as "the first row needs " + key + ": " + meaning and key + " belongs to the first row only". These equal the old test_page literals byte for byte.
- edits to free_plan and part_exec_pages: fit -- my own check (Trail) compares the whole parsed assignments.yaml (67 rows, every field) and the whole golden.json (23 cases, slots included). In each, the old file with exactly the four edits applied equals the new one: `WHOLE EQUAL True` for both.
- tests (Q5): fit_with_fixes -- each new branch has a killing row (probe 3/3 killed). No new file, no subprocess per check, no duplicate row. The rows to cut, weakest first: F2. One spec value was left silent: the (27)/(28) numbering. It is taken from the code's own (n) series, so it is not a finding against the spec.
- one road (Q12): fit -- `view_page` is a data key on the first row and is read by key in one reader (FreeStages). No page id is a literal in production Go (grep of added non-test lines for manual-pass|deep-look: 0). `free run` and `free next` both reach `newRunner` -> `TiedPagesProblem` and the same T1.
- factory node (`project differs:` / `free agent:`): fit -- spec 8.1 carries both answers. The diff adds no form for a project to fit.
- VARIETY: fit -- an absent, null or non-boolean person_sees with tests_product true is a T1 return turn that names the field (its door is plan.json). It is never a pass, a default or a hand-off to a person. An unknown view_page is refused at the walk and at start (`TiedPagesProblem`).
- architecture / invariants: fit -- the commit names AR-9, AR-10, AR-19 and AR-27, which is the plan review's list. Producer and reader were walked both ways:
  - planner text (field line plus slot) -> readPlan -> T1;
  - data view_page -> FreeStages -> brief fill, T1 and TiedPagesProblem.
  - Every production reader of TestPage has its ViewPage twin. I grepped `TestsProduct|\.TestPage\b` in non-test Go and got 5 sites, each paired.
- DUPLICATION AND CONSISTENCY: fit -- none found. The held-page rule is one helper (`heldProblems`, gates.go:286) and the first-row rule is one helper (`pageKeyProblem`, free_stages.go:69). readPlan is still the one reader of plan.json, and FreeStages the one reader of free-stages.yaml. I grepped `ContainsFunc(p.Checks` and `range p.Checks` in free/*.go non-test: the only hits are checkerProblems and heldProblems. The two near-twin `if !slices.Contains(ids, ...)` blocks in TiedPagesProblem are the shape spec 8.7 chose (a table of tied pages is deferred).
- CODE QUALITY: fit_with_fixes -- F1. testingProblems is 18 lines at nesting 1, heldProblems 9, pageKeyProblem 9. There is no dead branch and no unread result.
- seams: fit -- the walk.go and run.go edits change one call name each. The golden, assignments and mechanisms edits are in place and nothing is reordered. heldProblems was split out of testingProblems with its two branches kept in the same order.
- class completeness: the axes walked:
  - mechanisms.json rows `factory/data/free-stages.yaml` (protects, origin) and `gate:T1` (protects, cost, detector), JSON valid;
  - calibration K18 (detector extension, with the column 1 premise "0 of 9 ... 6 of 9");
  - golden slots (3 view_page slots) and wants (3 plan, 4 exec);
  - the rows/brief_test.go source comment;
  - the fixtures (ok/rec/plan.json, project() in gates_test.go, base() PersonSeesOK);
  - stubs: 12 of 12 answer `tests_product\": false`, positive control the same grep over gates/ giving 1 true;
  - the old name TestPageProblem: 0 hits outside specs and reviews, positive control TiedPagesProblem with 3 code hits;
  - the led road `free next`.
  - Leftover: the private twin of the renamed function (F1).
- shrink-only ratchets: none -- no ratchet file is in the diff.
- exclusions that stay: none -- no allow row, no `default_of`, no `remains:`.
- tuned to the measurement (W-586LOQ): fit -- the factory texts name no product, screen, defect or project. The meaning is general ("something shown to a person who uses the product ..."). I did not read measure/.
- hygiene: fit -- 0 CR before and after in all 16 files. 0 Cyrillic in the added lines and the commit message (positive control: the spec has 182 Cyrillic characters, counted by the same python).
- CI: not read -- `git ls-remote origin w/t-10453LOQ` printed nothing, so the branch has no CI run yet. The ratchets are the CI run's job once it is pushed.
- similar:/friction: not checked -- only the builder's mechanical layer was attached, not its report prose.
- probe: 3 runs via `forge/tools/mutate_once.py --root /home/user/wt/t-10453LOQ`: 3 killed, 0 survived, 0 invalid. `git status --porcelain` was empty before the first run and after each run, and each run's own control passed.

## Findings

**F1. free_stages.go:49 and :60-61, CODE QUALITY, fix before merge, does not block.** `testPageRowProblem` now checks `test_page` and `view_page` (lines 62-65), but its name says test_page. Its doc comment already says "tied-page cases". This is the same lying-name axis that plan review F9(a) fixed for the exported `TestPageProblem` -> `TiedPagesProblem`. The private twin in the same file was left behind.
- Failure scenario: a reader looking for the view_page row rule finds a function named for test_page only.
- Fix: rename it `tiedPageRowProblem` at :49 and :61, and change the comment at :60.

**F2. gates_test.go:160, Q5 (rows to cut, weakest first), fix before merge, does not block.** The clause `|| has(got, "manual-pass")` in the (28) loop is a negative control inside a test, and it adds no killing power. Traced row by row:
- The rows with `want == ""` already fail on any non-empty `got`.
- The two rows with a want already fail unless `got` names 'p3'.
- A mutant that hard-codes or swaps the view page is killed by the want before this clause runs (probe 1: the swap to `test` was killed at :161 by both want rows).

The clause also writes the shipped page id into a test, which 8.6 meant to keep out ("No want names 'manual-pass'"). Fix: drop the clause.

Same-artifact neighbour, older than this diff: gates_test.go:139 `|| has(got, "deep-look")` has the same shape. Its want 'forms' kills the literal mutant on its own. It is named here so the fix round can cut both, one clause each. Whether that wider cut goes into this round is the Lead's call.

**F3. Builder's witness, does not block, no code fix.** The hand-back says the byte check gave "3 PLAN and 3 EXECUTE golden wants changed equal, 17 same equal". By my count golden.json has 23 cases and 7 of them changed:
- the 3 free_plan cases;
- the 3 EXECUTE cases;
- the part case "exec pages, planner named a page", which holds part_exec_pages.

So 16 are unchanged, not 17, and 7 changed, not 6. The edits themselves are right (my check: WHOLE EQUAL True, 4 exec cases edited). Two more points:
- The builder's script keys assignments rows by (stage, kind) in a dict, so a key collision would hide a row.
- My check compares the whole row list.

Fix: the acceptance record quotes this review's count, not the hand-back's.

## Seam and class notes

- On tests_product true, an old record resumed under the new code (no person_sees) gets message (4). That is one return turn, the safe direction (spec 8.5). The ok fixture and project() answer false, so other checks keep their meaning.
- `TiedPagesProblem` names test_page first and returns at the first failure, as 2.2 says. Both callers only test for "".
- `checkPlan`'s doc now says "(19)-(28) of A 2". A 2 is a history spec that earlier cards (L-497LOQ, whole-scope-look) also outgrew in code only, so it is not a sibling.

## Spot-checks

- Message (4) in gates.go:278 equals spec 8.2 message (4). Field line equals 8.2. Edit 2 sentence equals 2.4 item 2. Edit 3 and edit 4 equal 8.3. All checked inside my whole-structure check: it builds the expected text from the spec strings and compares.
- View message texts: "`tests_product` and `person_sees` are true" + ": page %s goes in `executor_pages`, and it also stays among the pages of one checker in `checks`" (and the checks variant), as 2.3(5).
- free_stages: "the first row needs view_page: the craft page a plan holds when the plan answers `tests_product` and `person_sees` true" (8.4). "free-stages.yaml: view_page %s is not a page of craft-pages.yaml" (2.2).
- Builder's 42 nonblank non-test Go lines: reproduced as 42 with comment lines excluded (54 with them).
- Fixture reach: `tests_product":true` appears only in gates/ok/rec/plan.json and gates_test.go. Both gained person_sees false (and base() gained PersonSeesOK true).

## Trail

- Read: the spec (whole) and the plan review (whole). From the diff: Go, data and forge hunks in full; assignments.yaml and mechanisms/calibration by word-diff. gates.go:170-190, 255-300, 318-330; free_stages.go:1-130; gates_test.go:100-161; walk_test.go:155-190; forge/tools/mutate_once.py (whole); the builder's bytecheck.py (whole); the prior code review 20261217-t-plan-test-field (format).
- My byte check: /tmp/claude-0/s/381213511738/scratchpad/t-10454LOQ-1/check.py, run on `git show` of a4e7df7b and 81dcb31e. Output:
  - `exec edit in free_execute part_exec_pages`
  - `assignments rows 67 67 plan edited 1 exec edited 1 WHOLE EQUAL True`
  - `golden cases 23 23 plan cases 3 exec cases 4 WHOLE EQUAL True`
  - trailing newline kept True for both files.
- `go test -count=1 ./tools/rows/... ./tools/free/...` from factory/: `ok factory/tools/rows 0.378s`, `ok factory/tools/free 40.321s`. The tree was clean afterwards.
- Probe 1: gates.go `heldProblems(p, view, ` -> `heldProblems(p, test, `, TestCheckPlan. Control pass. Mutant FAIL at gates_test.go:161 ("28 no view page with the executor ... got []", "28 no view page in a group ... got []"). `outcome: killed`.
- Probe 2: gates.go `case !p.PersonSeesOK:` -> `case false:`, TestCheckPlan. Control pass. Mutant FAIL at gates_test.go:132 ("27 true, person_sees absent ... got []"). `outcome: killed`.
- Probe 3: free_stages.go `if !slices.Contains(ids, free[0].ViewPage) {` -> `if false {`, TestWalkStory/view_page_outside_the_index. Control pass. Mutant FAIL at walk_test.go:174 (Findings []). `outcome: killed`.
- Greps:
  - `TestPageProblem|testPageRowProblem` over factory, forge/tools, .claude;
  - `TestPageProblem` and `TiedPagesProblem` over the tree (md/json/yaml/go/py);
  - `TestsProduct|\.TestPage\b` in non-test Go;
  - `tests_product[\"]*: *(true|false)` over stub/ (12 false) and gates/ (1 true);
  - `PlanForm` and `executor_pages` in non-test Go;
  - `tests_product` vs `person_sees` file lists (the difference is only the 12 stubs and two forge registries);
  - added lines for manual-pass|deep-look;
  - CR count per file;
  - Cyrillic by python.
- `git ls-remote origin w/t-10453LOQ` printed nothing. `python3 -c json.load(forge/mechanisms.json)` ok.
