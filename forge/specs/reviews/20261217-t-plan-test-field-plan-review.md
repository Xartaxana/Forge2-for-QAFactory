# Plan review: plan test field and T1 page rule (spec 20261217-plan-test-field, designer t-10420LOQ)

Critic t-10421LOQ, 17.12.2026. Plan gate (COORDINATOR: a spec that changes a gate's condition). Base read: a26460aa (branch head).

## Verdict

- spec 20261217-plan-test-field: blocker -- 6 blocking findings (F1-F6), all cheap spec edits; failure_class: spec (F1-F3, F5, F6), recon (F4)
- edges E1-E8 decided: fit_with_fixes -- every edge decided; E3, E6, E7 traced and hold; E2 breaks the rule its row cites (F6)
- data premise: fit_with_fixes -- re-run: checker groups 4 of 9, not 3 (F7); executor 8 of 9 and n7-13 reproduce
- direction of error and awkward inputs: fit_with_fixes -- adversarial list traced; no-resume profile dead-ends at the first miss (F8)
- readers: fit_with_fixes -- route-set/run.py missed (F4); size_ratchet claim wrong (F5)
- N1 step order produces passing tests: fit_with_fixes -- traced green in one commit; DoD (c), (d) cannot pass (F1, F2); F12
- free_plan text edit byte-exact: fit_with_fixes -- anchors once each, result parses (scratch run); D narrows the rule (F3)
- tuning to U3's defect (W-586LOQ): fit -- none found: no U3 term, defect or manual-pass in factory text or code; the rule is W-606LOQ item 2's
- mechanism row: blocker -- `gate:T1:test-page` names no ratchet item, so its six answers are never checked (F5); detector does not read the leak (F9)
- one road: fit -- both roads reach `runner.gate` -> `checkPlan` through `newRunner`; page id is data; no language, project or case branch
- factory node (`project differs:` / `free agent:`): fit -- both answered in 1.4
- VARIETY: fit_with_fixes -- unknown answer -> return, unknown page -> PackageDefect with a door; host axis misstated (F8)
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- the test_page-in-index check is built twice (walk, newRunner) (F10); positive control: `grep -rn "slices.Contains(.*index" factory/tools/free/*.go` finds the shape in gates.go only
- CODE QUALITY: fit -- helper about 15 lines, nesting 1; `checkPlan` +1 line
- tests (Q5): fit_with_fixes -- tests 1, 2, 4, 5 kill; 3, 6, 7 partly not (F11)
- class completeness: the class "a planner rule the text states and nothing holds" walked over the free_plan rows: `part_checkers` (one group for requirements) is the same class with no node (F13); "one page as a rule" and "About %(pages)d pages" are advice by W-594LOQ (not the class); F6 of the spec has its node L-498LOQ (status open, read)
- probe: none -- plan gate, no code yet

## Findings

F1 (blocks). DoD (d), spec section 8. "Grep `deep-look` over `factory/tools/` with glob `!*_test.go` -> 0" fails on the base and after N1: non-Go testdata holds it (`grep -rl deep-look factory/tools | grep -v _test.go` -> golden.json, rows/testdata/briefs/record/{plan.json, checks/1.said.md, checks/1.md, pages/deep-look.md}, free/testdata/gates/ok/rec/plan.json), and N1 step 8 adds more to the ok fixture. Fix: `grep -rn deep-look --include=*.go factory/tools factory/cmd | grep -v _test.go` -> 0; control the same with `_test.go` kept -> gates_test.go, save_test.go.

F2 (blocks). DoD (c) "exactly two changed spans" is false. Measured (scratch copy, A->A+B, C->D, `git diff --no-index --word-diff`): four sites -- `{+\"tests_product\": ...,\n+}`, `{+(`tests_product` true)+}`, `[-`deep-look`-]{+`%(test_page)s`+}`, `[-places,-]{+places when its route has checkers,+}`. Fix: DoD (c) checks bytes: the new file equals the base with A->A+B and C->D, each anchor once (one-off script, output in the report); the same for each golden `want`.

F3 (blocks). N1 step 4, line D. "in two places when its route has checkers" makes the WHOLE rule conditional, so a testing request on `work` (e.g. "run the existing checks and tell me what fails", which the route text calls `work`) loses the instruction to hand the executor `deep-look`, which today's text gives. Beyond brief item 1 ("ties the existing sentence to it"), against W-606LOQ item 2 ("У исполнителя и одного из проверяющих если вопрос касается тестирования": no route condition), and 1.6's "never worse than today". Fix: D = "A request that asks to test or check a product (`tests_product` true) always has the page `%(test_page)s` in two places, whatever else you choose:". The gate still holds grouped routes only (spec 7); the text keeps the measured rule.

F4 (blocks, recon). N2 item 1 cannot measure N1. `measure/free-path/route-set/run.py` runs the MOCK `road/stages.py --only-plan` (its text and gate, unchanged by the spec's design) and records route, actions, checks, not `tests_product` or `executor_pages`; the readers search covered `measure/tools/` only and missed it. Acceptance rests on N2 (DoD (h)). Fix: N2.1 names its road -- the factory build per route-set request read up to T1's gate row and return, or a `--stages` trial copy of the mock with the same text edits and (19)-(21), labelled a mock witness; `run.py` records the two fields; the readers table gains the line.

F5 (blocks). Section 5 and the readers row "size_ratchet.py: complete six answers required". `size_ratchet.py::gaps` checks rows of items only (files, Go dirs, `ci:` ids, `gate:<id>` of gate-rules.yaml); `gate:T1:test-page` is no item, so `owed` prints "ignored: ... names no item" and checks none of its answers. No current row is such an orphan. Fix: amend the existing `gate:T1` row (protects, origin, cost, detector gain the clauses of section 5) instead of a new id; DoD (f) then really checks it.

F6 (blocks, decided by the Lead). E2 and step 6 `onLater`: (19) is demanded on `work`, where nothing reads the field: no page is required there and the spec's F5 detector reads `work_checked` only. RULES Universality: "a mechanism only one route needs limits its demands to that route"; the spec's own E2 row cites "the gate holds only the work that depends on it". Scenario: "rename the test folder", route `work`, field omitted -> one T1 return turn; on a profile with no resume -> dead end (F8), for a field with no reader. The brief item 2 asks it ("routes with an executor"), so the fork is the Lead's: (A) scope (19) to `known && grouped[p.Route]`, row "19 absent, work" -> ""; (B) keep it and name its reader on `work` (e.g. the calibration row counts `true` on `work` as a route signal).

F7 (fix, not blocking). 1.4 and the section 5 origin say "3 of 9". Re-run (command in Trail): checker groups hold deep-look in n7-12, n7-5e, n7-8p and n7-9 (4 of 9). A measured number in a mechanism row must be right; write "4 of 9 (n7-12, n7-5e, n7-8p, n7-9)" with the command as carrier. The motive stands (5 of 9 lack it; n7-13 has neither deep-look nor manual-pass in a group).

F8 (fix, not blocking). 1.3 axis 9, 1.6 and the section 5 cost say "at most one return; the dead end follows a second miss". `runner.gate` returns only when `r.agent || r.lastSession != "" && r.canResume`, `canResume = len(l.ResumeArgv) > 0`; with empty `resume_argv`, `planLeft` dead-ends at the first miss. Shipped codex also has `argv: []` (led road only), so today only a project profile. Fix: say it in the three places.

F9 (fix, not blocking). F5(A) detector: "plans with `tests_product` true whose page is missing" reads 0 while T1 holds by construction. The leak the gate cannot see is E8 (`false` on a testing request), which COORDINATOR (Cost of a mechanism: "on discipline alone ... an EXPLICIT line naming the registered detector for the leak") requires a detector for. Fix: the calibration row also reads `work_checked` plans with `false`, judged against `request.md` by the calibrating agent.

F10 (fix, not blocking). Steps 3 and 7 build one cross-reference twice, with two texts: `walkTestPage` (rows, craftFiles map) and `newRunner` (free, `slices.Contains(r.index, ...)`). Fix: one exported rows helper (e.g. `rows.TestPageProblem(free []FreeStage, ids []string) string`) called by both, one problem text; walk passes the craft-pages ids.

F11 (fix, not blocking; tests, weakest first). (a) test 7 second half ("text holds `%(test_page)s` and no `deep-look` literal") pins role text; DoD (e) already greps it: cut. Its first half (slot equals `shipped(t)[0].TestPage`) alone kills a wrong value in brief.go: keep, as a clause of the planner assertion in TestChosenKnowledgeSlots. (b) test 6 repeats next_test.go TestNextReturnsOnceThenDeadEndsDebtsAndDrops row "dead end" (led road dead-ends on a T1 problem); with one `checkPlan` call site no mutant survives tests 1-2 and dies here, at three subprocess turns: cut. (c) test 3: the `Gates[CheckForm]` half cannot fail from N1's code (T3 never reads the field): cut; keep the `readPlan` "no Malformed entry" half. (d) `TestShippedFreeStages` `got[0].TestPage != ""` repeats the reader's own refusal: cut. (e) test 2 "T1 valid" is the existing row: say "unchanged row". (f) TestCheckPlan's `Expected from:` names stages.py at fd35e9c; new rows (19)-(21) need W-630LOQ and this spec as their source.

F12 (fix, not blocking). Step 8: "right after its route_why value" read literally puts the bytes before `, ` and breaks the JSON; test 6's patch implies after it. Fix: "replace `\"route_why\": \"a result needs a checker\", ` with the same bytes plus `\"tests_product\": false, `" (12 stubs on `work_checked`; answer.json on `answer` keeps none; ask.json and sleep.json hold no plan).

F13 (proposed node, owner: the Lead; the question is the owner's). `part_checkers` ("A request whose result is requirements gets one checker group: never none, never two") is the same class: a planner rule stated in the text and held by nothing; spec 9.4 names it "owner decision" with no id. Proposed node: ask the owner whether that rule gets the same form (a planner boolean, T1 holding the group count on it); the coordinator opens it.

## Seam and class notes

- L-498LOQ (afterGate over T1-T4, open) must keep E7: a T1 gate row with empty `problems` resumes past T1 with no re-gate; its spec should cite this spec's E7.
- N1 owns `run.go` (`newRunner` only); L-498LOQ touches `takeover`/`afterGate` in the same file: additive, no reorder.
- AR naming for the commit (g): 1.2 names RULES headings; add AR-1 (closed variety as rows: `test_page`) and AR-2 (the planner judges, T1 returns), the frame ids the critic checks.
- Stale base: `base a26460aa is origin/main: no` -- local `origin/main` 6037c68a is an ancestor, 669 commits behind; not fetched (estimate, not verified against the remote).

## Spot-checks

- E3: `freeRowProblem` refuses `groups_max < 1`, `FreeStages` a table with no grouped row (shipped rows "groups_max 0", "no groups_max row"). E6: next.go:39 and run.go:100 both reach `newRunner` -> `runner.gate` -> `Gates[pred]`. E7: `takeover` -> `afterGate` returns `{i+1, 0}` past the last gate row; `planBefore` only re-reads the plan. All hold.
- (14) as "exactly one": `checkerProblems` refuses a page seen twice when it is in the index, which walk + start guarantee.
- Anchors: assignments.yaml A (with its following `\"sources`) 1, C 1, `deep-look` 1; each of the 3 golden free_plan wants A 1, C 1; slots render through `RenderBrief`, which refuses unfilled or unused slots.
- Stub host copies the real `data` and `craft` (stub_test.go `hostOf`); no inline free-stages table outside free_stages_test.go (`free-stages/1`: 1, 1, 7); the sha pins in assignments_test.go and brief_test.go cover the `free` row and the knowledge slot only.

## Trail

- Read: spec, brief, the four owner words, RULES (3 sections), frame AR list; gates.go, free_stages.go, walk.go, pages.go whole; brief.go, run.go, next.go, rows.go, save.go and the tests named above in part; size_ratchet.py 15-150; route-set/run.py; L-498LOQ; hosts/codex.yaml.
- Premise: `for f in /home/user/mybooks-runs/n7-*/free+factory/test-automation-framework/.light-factory/free/r-*/plan.json; do python3 -c "<deep-look in executor_pages; groups holding deep-look; manual-pass>" "$f"; done` -> exec True in all but n7-8p; groups 1 in n7-12, n7-5e, n7-8p, n7-9 (`checks[0].pages = ["deep-look","test-design"]`); n7-13 groups 0, manual-pass 0.
- Word-diff: scratch `/tmp/claude-0/s/381213511738/scratchpad/t-10421LOQ-1`, `git diff --no-index --word-diff old.yaml new.yaml` -> the four sites of F2; new.yaml parses.
- `grep -rl deep-look factory/tools | grep -v _test.go` -> 6 files (F1). `grep -rIln plan.json measure/ forge/tools | grep -v runs/` -> stages.py, route-set/run.py, worklist.py (board plan, unrelated). Ratchet: gate-rules ids T1-T4, W1, X1, X7; mechanisms.json `gate:` rows naming no item: none.
- Not run: go tests, walk, size_ratchet (CI's; plan gate).
