verdict: blocker

failure_class: spec

# t-10898IMT: plan review of the Testing page (L-608IMT)

Six findings block, eight should be fixed, four are small. Each has a text fix; the page's idea stands. Runs: A = story-1b r-adcd3b37, B = story-1b r-7ae84bd1, C = story-2 r-f9b79448. "13 records" are the finished testing requests under `mybooks-runs` (`packages` left out).

- N1 page: blocker -- 1, 2, 5
- N2 fields: blocker -- 3, 4
- factory node: blocker -- 6
- Q1 sources: fit_with_fixes -- 7, 8, 10
- Q2 bug count: blocker -- 1, 2
- Q3 new fields: blocker -- 3, 4
- Q4 page words: blocker -- 5, 8, 9
- Q5 seams: fit_with_fixes -- 11, 13
- Q6 size: fit_with_fixes -- last section
- edges: fit_with_fixes -- 12
- one road: fit -- no harness, language or project name in the mechanism
- VARIETY: blocker -- 3, 4
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- 13
- CODE QUALITY: none found: a plan, no code
- tests: fit_with_fixes -- 1, 12
- class completeness: every sum over requests (bugs, questions, tests, verdicts, looks) and every N2 field walked against the records

## Blocking

**1. "Per ticket" does not join the two requests: the page would say 11 bugs, not 6.**
Rules, "The count of bugs over requests"; "Questions of a ticket". In story-1b's `requests/journal.jsonl`, A is `LOCAL-1` and B is `LOCAL-2`, both `ticket_by: assigned`. All 13 records have an assigned number, a new one per request. Measured: 5 live files in A + 6 in B = 11; union by file with no ticket = 6. Questions have the same fault: 7 + 8 = 15, while B's 8 are the open ones.
Fix: "Bugs are joined by file over the whole project; the ticket takes no part. Questions are shown per request and never summed." The test uses two different tickets.

**2. "The newest request's row wins" changes who found the bug and can still double.**
- `found_by` of BUG-4, 5 and 6 is `check:1` in A and `executor` in B, so newest-wins credits the checkers with none of story-1b's bugs.
- The title does not identify a bug across requests: all 5 files shared by A and B have different titles. In walk11-claude three defects share `shop/basket.py`; a second request naming that file again would make 6.
- In 5 of 13 records the file lies in the request's own folder (`answer.md`, `evidence/bugs.md`), so it can never match another request's.

Fix: "For each file, all rows of the newest request that names it count, and its older rows do not. `found_by` comes from the oldest request that names the file. Rows whose file lies under `free/<id>/` are counted, and the card says they may repeat between requests. Rows whose file is gone are a line of their own ('N more: the file is gone'), never dropped silently."

**3. The verdict's three words lack one the person asks for, and T4 refuses it.**
The run requests ask for "ready for delivery / not ready / ready once a person finishes the checks you list". `craft/report.md` and `factory/RULES.md` (Delivery and reporting) hold the same three. N2 has no word for the third and adds `not decided`. The brief gives a verdict only "where the request asks for one", so a request that asked for none must record "not decided", which is false.
Fix: "`verdict.word`: ready | ready after your checks | not ready | not decided. `verdict` is left out when the request asks for none; the page then says 'no verdict asked or recorded'."

**4. T4 demands facts the last stage may not have, so an unknown becomes 0.**
- "The three counts are whole numbers from 0" is required per row. C and roads1-led wrote and ran tests but kept no runner output: no file under `out`, `evidence` or `checks` holds one (control: the same search finds story-1b's three runs). C's report says "all pass" with no number. The stage must rerun, which is new work on the product, or invent.
- "The last run counts" is wrong after an answer turn: `part_final_again` says "Run a changed test once", so the last run is one test, not 22.
- A request open across the upgrade has a `save.json` written by the old brief; T4 would return it. RULES (Every config key has a default) forbids refusing a story in flight for a missing new field.
- `waits_for` refuses any fourth answer, such as a developer's fix.

Cost of a refused close: one more agent. Measured once, in walk14-codex: 39 s. A second failure becomes a debt.
Fix: "T4 checks only the form of what is present: a wrong type, a negative or fractional count, a `verdict.word` outside the four. An absent field, a null count or another `waits_for` is no problem; the page says 'not recorded' or shows the word as written. Per test, its latest result in this request counts. Nothing is rerun to fill a field."

**5. Tests summed over requests count the same tests twice.**
Item 1 (cards) and item 2 (donut, pyramid) have no rule for several requests. A's run is 14 tests (12 passed, 2 failed). B's is 22 (15 passed, 7 failed), the same files grown. The sum says 36 tests, 9 failed; the project has 22 and 7. "Verdicts by word" would say "not ready: 2" for one feature.
Fix: "Tests, verdicts, questions and looks are never summed over requests. The donut and pyramid stand in a request's tab. The tab for all shows one row per request; its only sums are requests and bugs."

**6. The node's answers are incomplete.**
RULES (Universality) and W-662LOQ ask for a harness answer; there is none. `project differs:` is silent on the verdict words, on `waits_for` and on a project that names no level.
Fix: "harness: the page reads the journal and the record only, so an unknown harness gets the whole page (`dashboard/capture.go::Capture` makes a span per `free_start` before any transcript is read). project differs: a level or severity the project does not name is blank, shown 'not recorded'; the verdict words are the factory's default, and the project's own wording stands in `why`."

## Should fix

**7. Targets the testers added are thrown away.** Edges: "left out". The brief tells testers to add targets. In B, checker 1 added three with 7 of its 20 looks, the merge API among them; walk13-claude has one more.
Fix: "A target only a tester names is a row after the plan's, weight 'added'."

**8. The fallback to `work.json::not_done` states falsehoods.** C's list has "500 on POST /api/cart from the page"; its report says checker 1 looked later, clean. In A, "two tabs, reload mid-add, admin UI" were also looked at later (`stale-tab-qty.png`, `reload-mid-add.png`, `c2-admin-card-add.png`).
Fix: drop the fallback; an old record says "not recorded; see the answer" with the answer's path.

**9. "Looked at by hand" is untrue and has no common scale with tests.** C's largest target is `POST /api/cart`, 10 looks, with evidence from API probes. A look is not a test case, so 55 looks beside 22 tests make a false shape.
Fix: drop the bar; the looks stand in "What was checked".

**10. A request with no plan is counted as one that did not test.** Onboarding leaves `onboard.json` and no `plan.json` (walk11-claude r-1657dc69); a cut or unreadable plan is unknown.
Fix: "The line counts apart: did not test (`tests_product` false), project onboarding, plan missing or unreadable."

**11. The tab markup cannot be used twice as it is.** `page.go`'s template hard-codes `name="rq"` and `id="rq-N"`: a second tabbed view shares the radio group, and its labels select Cost's tabs. `page.go::tab` holds one table; a request here needs five. `Page.Views` all go to Cost.
Fix: name these three changes in N1, ids prefixed by the view's id; `page_test.go`'s row "Cost checked" changes with them.

**12. Edges are listed without outcomes.** No rule answers: a plan with 0 targets; `looks` 1.5, "3", null; counts 0/0/0; a defect with no file or one outside the project; `save.json` `[]`; a duplicate key.
Fix, one line: "`looks` that `looked` refuses is '-'; 1.5 is shown as written; 0/0/0 is shown as zeros and draws nothing; a defect with no usable file is a row and counts by title; `[]` is 'cannot be read: not an object'; of a duplicate key the last wins, as `encoding/json` reads it; 0 targets says 'no targets recorded'."

**13. The shared reader: the list is short, and a copy would live between two nodes.** `blockAccount` calls `namedBlock` (also used for `learned` by T3 and `save.go`); `accountEntries` calls `obj`; matching needs `sameTarget`. Between N1 and N2 two parsers of one block exist, which RULES (One action, one way) calls a defect. A package already serves both sides: `journal.StageRows` is "the one reader ... for the free road and the dashboard".
Fix: "One commit moves `namedBlock`, `accountEntries`, `looked` and `sameTarget` into `tools/journal` and switches `free` to them. No new package, no copy."

**14. Order.** t-10897IMT (now commit 9f1ed945) changes `assignments.yaml`, `journal.go` and the briefs' test data, not `gates.go`. The story's removal writes `assignments.yaml` and `tools/free/free.go`; its card waits for L-612IMT and L-613IMT only.
Fix: "t-10897IMT merged -> the reader's move -> N1 and N2, side by side if wanted -> L-623IMT, whose condition gains N2. N2 also owns `rows/testdata/briefs/golden.json` and `amend-rows.txt`."

## Small

- State: a stopped request can also have a journal end. Take the last of `state.go::stateKinds`, not the last row, and add the word "stopped".
- `severity`: say "`not set` when the bug's file says so", the words of `craft/bug.md`.
- `origin` is undefined for a test added to an existing file. Say "new: a test written in this request".
- `dashboard.yaml` label `page` is "Free request cost"; it and `placeholder_testing` change with the first tab. Show `check:1` as "checker 1".

## Checked and right

- Looks 34, 13, 8 and found by 2 and 6 come out of C exactly.
- `targets`, weights, `not_looked`, `found_by`, `confirmed` and `questions_open` have the planned form in all 13 records.
- The closing block parses in every checker file of the 13; no plan target went unmatched.
- 1.1.0 records have none of the four fields.
- Severity can be filled with no new work: 8 of C's 8 recorded bugs and B's 6 carry a word in the bug's file.
- Level can be filled from B's run: API 12 passed; e2e 3 passed, 7 failed.
- `not_checked` needs no new look: `free_final` step 1 already names what stays unchecked.
- `free` imports `dashboard`, so `dashboard` cannot import `free`.
- `tests_product` false asks nothing new; no stub record sets it true.

## Size: what can go without loss

- Cards: the tests, verdicts and questions sums (5).
- Item 2: the "looked at by hand" bar (9). The donut only repeats the pyramid's three colours summed; keeping it for the old look is the Lead's call (W-558AMX).
- Item 3: the `not_done` fallback (8); the `not_looked` reason shown twice (keep the row, drop the title).
- Rules: grouping by ticket for bugs and questions (1).
- The package `tools/account` (13).
- N2: the checks on blank severity, `waits_for` and required lists (4).

My estimate, not verified: 60 to 80 of the 260 lines.

## Trail

Read: the spec, the recon, RULES.md; `free/gates.go`, `record.go`, parts of `run.go`, `state.go`, `save.go`; `dashboard/page.go` and `capture.go` in part, `end.go`; `assignments.yaml` (`free_final`, `part_final_again`, `part_scope`, `part_account`); the story removal spec; the diff of t-10897IMT. Run, read only: a script over every `plan.json`, `work.json`, `checks/<n>.md` and `save.json` under `mybooks-runs` (looks, unmatched targets, defects, live files), the journals' tickets, `gate_return` rows, runner output by file.
probe: none -- a plan gate, no code.
