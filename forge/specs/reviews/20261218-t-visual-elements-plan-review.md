# Plan review: spec 20261218-visual-elements (L-504LOQ), task t-10452LOQ

Critic, 18.12.2026. Plan gate on forge/specs/20261218-visual-elements-spec.md at fe761192.

## Verdict

- plan: blocker -- 1 blocking finding (F1, failure_class: spec); F2-F10 are fixes to the spec text, none blocking alone
- factory node (project differs / free agent): blocker -- F1
- edges of section 3: fit_with_fixes -- F7 (API row not decided by the text), F8 (view == test on the fail side), F10 (plan before the field)
- order of checks in 2.3 (existing messages byte-equal): fit -- traced below
- not tuned to the measured project (W-586LOQ): fit -- universal vocabulary, taken from manual-pass.md itself
- fixtures with tests_product true named in 4/5: fit_with_fixes -- F3 (the struct helper base() is the one that breaks), F4
- siblings of section 4: fit_with_fixes -- F2 (golden slots), F6 (same-artifact text neighbours) missing
- tests (Q5): fit_with_fixes -- F4, F5
- one road: fit -- view_page is a data key on the first row read by key; no page id, product or project literal in code
- VARIETY: fit -- an absent or non-boolean person_sees is a return turn naming its door, never a silent default or a block
- architecture: fit_with_fixes -- F10 (AR-n not named; all four touched hold)
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F9 (one helper needs the meaning tail too); no second reader: readPlan stays the one reader of plan.json, FreeStages the one reader of free-stages.yaml
- CODE QUALITY: fit_with_fixes -- F9 (TestPageProblem becomes a lying name)
- readers (section 7): fit -- every line answered; fc1d633a..HEAD holds only the spec commit
- class completeness: siblings named by the dispatch walked (FACTORY.md, gate-rules.yaml T1, pages_check and collect tests, stubs, register goldens, craft-pages.yaml); missing ones are F2, F3, F6
- probe: none -- plan gate, no code

## Findings

**F1 (blocks; failure_class spec). No `project differs:` / `free agent:` answers.** factory/RULES.md, Universality across projects: "Every factory node ... answers two questions in its own text ... `not said` returns the node to its author". `grep -n -i "project differs\|free agent"` over the spec: 0 hits; positive control, the same grep over 20261217-plan-test-field-spec.md: section 1.4 hits. Fix: a section 1.x as in plan-test-field 1.4: `project differs:` person_sees, view_page and the new messages are `n/a -- package-internal` (the free record's plan form and the package's own table; the list "a screen, a page, a message, an email, a document" is the planner's judgment, not a form imposed on a project); `free agent:` not worse, with the cost (the executor brief takes manual-pass.md whole, 12,798 bytes by `wc -c`, beside deep-look.md 9,651; one more page in a group) and what an agent-led free request gets (the same planner text and the same T1).

**F2 (fix in spec). golden.json needs a `view_page` slot, not only want edits.** Each of the three free_plan cases carries `slots` with `test_page` (golden.json:165, 222, 272), and RenderBrief fails on an unfilled slot (rows/brief.go, RenderBrief doc: "An unfilled slot or an unused one is an error"). Section 4 says only the `want` strings change. Fix: each case gains `"view_page":[{"text":"manual-pass"}]`; the want's second edit carries `manual-pass`, not `%(view_page)s`; the DoD python check compares the want with the slot filled.

**F3 (fix in spec). The helper that breaks is base(), not planWith.** TestCheckPlan base() (gates_test.go:75-78) is a Plan struct with TestsProductOK true; row "true valid" (gates_test.go:112) sets TestsProduct true and wants no problem; with PersonSeesOK at its zero value, check (4) fires and the row goes red. planWith (gates_test.go:187) feeds one T1 row checked by `has()` (line 221) and T2/T3 rows that never call checkPlan, so it needs nothing. Fix: section 4 names base() gaining `PersonSeesOK: true` (PersonSees false); planWith unchanged. ok/rec/plan.json gaining `"person_sees":false` is right as written.

**F4 (fix in spec). The (28) "present in both -> none" row cannot pass as written.** The test index is `{"deep-look","forms","p3","p4"}` (gates_test.go:18) and the shipped table will name manual-pass; a plan holding manual-pass then draws "checker N: page 'manual-pass' is not in the index" (gates.go:234-235) and "`executor_pages` names page 'manual-pass'" (gates.go:329-332). Section 5 also lacks the page-from-data control that test_page has (gates_test.go:132-137). Fix: the (28) rows run on `alt` with `alt[0].ViewPage = "p3"`; the want names 'p3' and never 'manual-pass'; that one table is the data control too. `index` stays.

**F5 (Q5, rows to cut, weakest first).** (a) run_test.go view_page row: run.go's call is unchanged and already proven by TestStartRefusesATestPageOutsideTheIndex; the view half of TestPageProblem is proven by walk_test "view page outside the index"; the row is a duplicate and builds a host world -- cut. (b) free_stages_test "empty" and "with a space" for view_page test the shared helper's trim branch the test_page rows already hold -- cut; keep "absent" and "later row", and add `got[0].ViewPage != "q"` to the copy assertion at free_stages_test.go:51 (a dropped copy in FreeStages survives every listed row there). (c) (27) "person_sees a string" in TestCheckPlan is the same struct input as "absent" (both PersonSeesOK false): a duplicate; the string case belongs at the readPlan door, one TestGates JSON row like gates_test.go:219.

**F6 (fix; same-artifact neighbours, class).** The planner's `executor_pages` line says "one page as a rule" (assignments.yaml free_plan, 1 hit; golden.json, 3), and part_exec_pages says "## Your page for the whole request, handed whole\n\nIts way of looking ..." (golden.json, 4 hits). Under this card every plan with both answers true has two executor pages, so the planner reads a rule of one beside a tie of two; a planner that keeps one fails T1 and takes a return turn (cost, not a leak). Fix: a third substring edit, "one page as a rule beyond the pages the rule below requires", with the 3 golden wants; the executor heading in plural with its 4 goldens, or named as a leftover with an executor (Lead's call).

**F7 (fix; edge row not decided by the text).** Row "check the REST API of orders -> false" against the meaning text "something a person sees or reads (... a message ...)": an API's error message is read by a person (a developer), so the text does not decide the row; the owner's words are «визуальные элементы которые увидит человек». True is the safe direction, so this is cost, not a leak. Fix, in the brief line, message (4) and the table alike: "true when what the request asks to test includes something shown to a person who uses the product (a screen, a page, a message, an email, a document); output only a program reads is false".

**F8 (minor). view_page == test_page on the fail side.** Section 3 decides only the pass ("both checks pass on the one page"); on a miss the plan gets two messages for one page. Fix: one line in section 3 accepting it, or skip the view checks when view == test (Lead's call).

**F9 (code quality, fix before merge).** (a) TestPageProblem will check view_page too, while its name and doc (free_stages.go:97-99) say test_page: a lying name. Fix: rename to TiedPagesProblem with walk.go and run.go in owns (one line each), or keep the name and the doc names both pages. (b) "One helper takes the key name and the pointer" cannot produce the two first-row messages byte-exact: their tails differ ("`tests_product` true" against "`tests_product` and `person_sees` true"). Fix: the helper also takes the meaning tail.

**F10 (minor). AR-n and one silent edge.** The spec names no AR-n. Touched and holding: AR-9 (each new refusal names its door), AR-10 (the tie is in the planner's brief before work, 2.4 edit 2), AR-19 (the check stays inside T1 of gate-rules.yaml), AR-27 (an absent person_sees never passes). Silent edge: a plan written before the field that reaches T1 under the new code gets message (4), a return turn -- the safe way, unstated. Fix: one line each in section 3; the commit names the four AR-n.

## Seam and class notes

- Order of checks (2.3), traced on gates.go:262-279: `!grouped` -> nil; `!TestsProductOK` -> the current text; `!TestsProduct` -> nil; then the two test_page texts. Spec steps 1-3 keep these branches as they are and steps 4-5 only append after them; a shared helper with the lead-in "`tests_product` is true" renders the rest (": page %s goes in ...") byte-equal. Tests check with `has()`, so the order of the appended texts pins nothing.
- Fork for the Lead, not a finding: a third tied question would repeat the pattern again (a key, a Plan field, a message pair); a table of tied pages `{page, when: [fields]}` would make it a row. With two it is not yet a class.
- ok/rec/plan.json ("check the login page") answering person_sees false runs against the meaning text; acceptable for a gate fixture (the meaning is the planner's, W-598LOQ).

## Spot-checks

- Premise of section 1 reproduced (python over the nine plan.json files, fields tests_product, executor_pages, checks, route only): 9/9 tests_product true, manual-pass with the executor 0/9, in a group 6/9, missing in n7-17, n7-23, n7-24; all work_checked.
- W-586LOQ: the factory texts list "a screen, a page, a message, an email, a document"; manual-pass.md's perception bullet already lists "a screen, a message, an email, a document, a notification". No product, screen, defect or project name. I did not read measure/ for defects.
- Fixtures with tests_product true: `grep -rln` of `tests_product": *true` and escaped forms over factory/ and forge/tools finds gates_test.go and ok/rec/plan.json only. Positive control: the same grep for `false` over stub/ gives 12 files, 12x `false` (spec's 12 of 12 reproduced). Go struct sets: gates_test.go:112-114, 123, 135 (F3). pages_check, collect, host_adapter tests: 0 tests_product hits; collect_test.go:158 names assignments.yaml as a path only.
- Siblings: FACTORY.md and rows/package.go 0 hits for test_page|deep-look (control: free-stages 2 and 1 hits); gate-rules.yaml T1 (read) names no field, the same as L-497LOQ; craft-pages.yaml holds manual-pass (id at line 411); register goldens hold no free_plan text (grep "planner of one request" hits only assignments.yaml and golden.json); factory/bin is gitignored (`git check-ignore`), so not a sibling; no slot registry beyond brief.go (grep knowledge_field).
- run tests copy the real package (stub_test.go host), so a TestPageProblem that checks manual-pass at start holds there.
- Base: `git log fc1d633a..HEAD` = fe761192 (the spec) only; no origin/main ref in this clone, so "base is origin/main" cannot be measured here.

## Trail

- Read whole: the spec; factory/tools/free/gates.go; factory/tools/rows/free_stages.go; free-stages.yaml; manual-pass.md. Read: brief.go:183-233, gates_test.go:55-139 and 183-303, run_test.go:170-185, run.go:70-86, the free_plan and part_exec_pages rows of assignments.yaml, gate-rules.yaml:44-58, frame spec invariants list, RULES.md Universality across projects (grep -n), owner words W-586/633/637/638LOQ.
- Commands: grep of tests_product, TestsProduct, test_page, TestPageProblem, ExecutorPages, knowledge_field, "must be true or false", "one page as a rule", "Your page for the whole request" over factory/; golden.json case slots by python; the premise python (output above); `wc -c` on deep-look.md (9651) and manual-pass.md (12798); `git check-ignore -v factory/bin/linux-amd64/factory` -> `.gitignore:3:factory/bin/`.
