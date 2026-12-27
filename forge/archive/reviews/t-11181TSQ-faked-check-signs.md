# Verdict t-11181TSQ: signs of a faked or weakened check on the tests page (L-684YTF)

Reviewed: `git diff db0442d0..e477b4cf` (head e477b4cf, two files, 11 insertions) and its spec `forge/specs/20261227-faked-check-signs-spec.md`.

Overall: blocker -- three sentences let a masked check pass (F1, F2, F3) and the spec has no harness answer (F4); 4 blocking, 7 not blocking. failure_class: `spec` (the builder placed the text as written).

## Verdict lines

K1 the measurement: fit_with_fixes -- every search and control reproduces (13 and 17 files too) and the main conclusion holds; two neighbours that hold part of sign 2 are not named (F9)
K2 homes: fit_with_fixes -- test-code is the right single home; the missing pointer on `impact-analysis` is a loss shown by a concrete request (F5); none needed on `regression`
K3 the wording of each sign: blocker -- T1 passes a test deleted with its feature and no requirement trace (F1) and can be read as leave to skip one's own red (F2); T2 exempts a product flag that switches the checked logic off (F3)
K4 conflicts: blocker -- F1 contradicts the page's "A removed component never authorizes deleting a test that is still required", F2 its "not turned off"; W-649LOQ and the light limits are kept; the start-load caveat is real and does not block (F10)
K5 terseness: fit_with_fixes -- six cuts, about 100 words, lose nothing (F8)
K6 the spec's section 7: fit_with_fixes -- true to both sources, nothing reported as measured that was not; the run still owed has no owner (F11)
T1 taken out of the run: blocker -- F1, F2; also F6, F8
T2 code that answers the test: blocker -- F3; also F7, F8
T3 self-check lines: fit_with_fixes -- the first line drops T1's third answer, so the critic who judges by it flags an honest reason (F6)
T4 critic row: fit_with_fixes -- its second half restates T3's second line and T2 (F8)
T5 examples: fit_with_fixes -- correct; the "Not said" half repeats T1 (F8)
class completeness: fit_with_fixes -- axes walked: ways a test leaves the run (deleted, skipped, row dropped, not collected, narrowed command), reasons for leaving, ways code learns of a test, exemptions; neighbours: regression, impact-analysis, red-analysis, automate, test-doubles, report, bug, and the free-request briefs in `assignments.yaml`
probe: none -- page text only, no new code behaviour; the dispatch forbids a probe
otherwise: fit_with_fixes -- cases tried: a parameter row dropped (not clearly held, F6); a removal reason of a third kind (T1 keeps it, T3 drops it, F6); a flag set only on the test stand (bent into "not a sign", F3); a flaky test quarantined with no product bug (goes the reason road, held); no earlier run (T1 says "where both runs exist", the page's closing line makes the rest said, held)
factory node: blocker -- `project differs:` and `free agent:` are answered; the harness answer (W-662LOQ) is missing (F4)
One road (Q12): fit -- no language, project or runner reaches a rule; the names stand in Examples only, which the page calls examples
Variety (Q10): fit -- no stop, no refusal, no question to a person; an unknown is said
Architecture (Q10): fit -- no record section, gate, stage or route touched; the generated block equals the index (page checker rerun, ok)
Duplication and consistency (Q6): fit_with_fixes -- F8; grepped `delet`, `skip`, `dropped|disabled|switched off`, `flag`, `product code` over the 33 pages
Code quality (Q7): none found: no code in the diff
Tests (Q5): none owed: no code; no test added or removed
Hygiene (Q8): fit -- ASCII only, tree clean, two owned files, existing lines untouched

## Findings numbered

**F1, blocks.** `factory/craft/test-code.md:14`, spec T1. "its trace (the ticket, the person's word, the change that removed the feature)" makes the change its own justification. Input: a merge request deletes the export button and its test; the ticket says nothing of it. T1 result: trace given, no finding. Right result: a finding, by line 34 of the same page and by `impact-analysis` ("a difference the request does not explain is a suspected regression").
Replace `(the ticket, the person's word, the change that removed the feature)` with:
`(for example the ticket or the person's word; the code's removal alone is no trace)`

**F2, blocks.** Same line, last clause. Input: the agent's own test goes red, it files APP-17, the project's practice is a skip citing the bug. T1 says "Not this", so the red leaves the run; line 16 says such a red is "not turned off", line 34 lets a mark serve only while the run still reports the failure. The builder's doubt is right.
Replace `with the bug it cites.` at the end of the bullet with:
`with the bug it cites (no leave to turn off a red of your own work).`

**F3, blocks.** `test-code.md:15`, spec T2. The condition "while the logic under check still runs" is attached to the seam only. Input: `if settings.auth_bypass: return user`, true only in the test stand's deployment. It is "a flag or setting of the product's own that a deployment sets", so it is exempt, and the sign-in green counts as proven. T5's own example already leans on the missing condition.
Replace everything from `Not this: a value the requirement itself singles out` to the bullet's end with:
`Not this: a value the requirement itself singles out (a boundary, a reserved name); or, while the logic under check still runs, a flag or setting of the product's own that a deployment sets, or a seam that replaces what comes from outside the product (the clock, the seed, an outside side, as the `test-doubles` page says).`

**F4, blocks (the node rule).** Spec section 6 has no harness answer (`harness` and `W-662`: 0 hits; control `free agent`: 3). Add after the `free agent:` paragraph:
`harness: works on one no package file names. The lines name no harness, command or tool; comparing the tests and reading a product line use whatever file and version-control tools the harness gives, and where it gives none the look is said as not made.`

**F5, not blocking.** Spec D1; `factory/craft/impact-analysis.md:14`. Request: "Test this merge request and say whether it is ready", no autotests asked. The plan's actions are impact, choose-checks, walk-by-hand, hand-regression, write-report; none lists `test-code`, and the planner's brief requires that page only when autotests are written. A deleted refusal test, or a CI-only `return True` in the diff, is then looked for by nobody. In `impact-analysis.md`, directly after `Removed code is a change too; the `requirements` page records it with its before and now.` add:
`So is a test the change took out of the run, and product code that answers a test apart: both are read as the `test-code` page says.`
In spec D1 replace `No second statement on` through the end of D1 with:
`No second statement on another page; one pointer line on `impact-analysis`, because a request to test a change with no autotests asked opens that page and not test-code. `regression` needs none: run-regression opens test-code.`
In spec section 8 replace `no change to another craft page` with `no change to another craft page but the pointer of D1`; in section 5 replace `exactly the two owned files` with `exactly the owned files: the page, the index and impact-analysis.md`.

**F6, not blocking.** Three gaps of one class.
(a) T1 never names a skip in its list, though sign 2 is "deleted or skipped", nor a dropped parameter row, which `automate` counts as a test. Replace `Masking reaches a test a change took out of the run whole, not only one it edited: deleted, commented out,` with:
`Masking reaches a test, or a parameter row, that a change took out of the run whole: deleted, skipped, commented out,`
(b) An honest case is flagged: run-regression opens this page and `regression` tells the agent to choose a scope, so every test outside it is "left out by a narrower run command". After `that keeps every assert` (cut as in F8) insert:
`; a run of a chosen scope that says what it left out`
(c) `test-code.md:57`: replace `or the requirement that went and its trace.` with:
`or the requirement that went and its trace, or the reason given.`

**F7, not blocking.** `test-code.md:15`. "the path a person takes" does not fit a scheduled job or a service only programs call. Replace `or go by the path a person takes` with `or go by the path real use takes`. The bullet's first sentence has the same fault and goes by F8.

**F8, not blocking.** Cuts, weakest first:
1. T4, in `craft-pages.yaml` (then regenerate): cut from `; a place where product code singles out` to the row's end. The common critic row already makes T3's second line a criterion, and T2 and "a finding names file and line" hold the rest.
2. T2: cut `A green proves the product only on the path a person's request takes. `; it is untrue of a unit test, and "On a hit the green stands for ..." says the point.
3. T2: cut `; you change no product code`; line 13 says it.
4. T1: cut `, which is this page's own way`.
5. T1: replace `Whoever judges a change, its author first and then its critic, compares the tests before and after it and,` with `Compare the tests before and after the change and,`; the How checked section already says who asks.
6. T5: cut ` Not said: a refusal test deleted by the change that made the run green, and no test asserts the refusal now: a finding, whatever the run's colour.`

**F9, not blocking.** Spec section 1, the row of sign 2: "Nothing sends the one who judges a change to the tests that left the run whole" is too wide. `regression` sorts a run against its baseline with "Not run: skipped, dropped or stopped before its check, with why"; `assignments.yaml` makes the executor account for each existing test "deleted, switched off" and what makes its check now. Neither contradicts T1. Add at the end of that cell:
`Two neighbours hold a part: regression sorts a run against its baseline ("Not run: skipped, dropped ..."), and the free request's executor accounts for each existing test it deleted or switched off (assignments.yaml, "existing"). Neither has a critic compare the tests of a change.`

**F10, not blocking.** The builder's caveat holds. The page is handed whole in a brief: a checker's always when autotests are written, the executor's when the plan names it. It grew from 4103 to 4760 words and nothing was removed, so "removes at least as much" (RULES.md, Writing factory code) is not met. It does not block: the threshold `stage_start_load` is null, a craft page "has no cap but is added tersely", and the fixes bring the page to 4690. Add to the decisions file:
`- The start-load rule (RULES.md, Writing factory code: added text removes at least as much) is not met: test-code.md grows from 4103 to 4690 words, and nothing old was cut because the existing sentences stay byte for byte (E2). stage_start_load is not set, so no threshold is crossed. For the Architect to check.`

**F11, not blocking.** Spec section 7 ends at "not accepted as a behaviour change" with nobody to do the rest. Add:
`The remaining step stays on L-684YTF, which a merge does not close: a task with a planted case of each sign and of each false positive, run against the free agent on a measured project from the owner's computer. Owner: the Architect's session.`

replacement texts: F1-F11 re-read; not re-read: none. F1, F2, F3, F5 (page line), F6, F7, F8 were applied together to a scratch copy: `pages_check` and `rows` ok. Inputs traced through the new text: feature deleted with no ticket -> reason weighed, else finding; removal named in the ticket -> no finding; merged tests -> no finding; own red skipped with a bug -> finding; known open bug marked by the project -> no finding; `auth_bypass` -> sign; `payments_sandbox`, clock seam, boundary value -> no sign.

## Seam and class notes

- K3, tried. T1 faked: F1, F2; honest: F6(b). T2 faked: F3; honest: "none found" beyond F7's wording. Tried a documented review account with a fixed code (exempt when a requirement names it, else the green does stand for that account only), telemetry off in CI (exempt: not the logic checked), a payment sandbox, a frozen clock.
- K4. FACTORY.md section 8 removes the question on changed or deleted tests and asks for an account at the end; T1 makes a finding, no question. `report` ("proven: green and shown to catch a failure") and `bug` (a quote from the source plus a repro) agree with T2.
- RULES.md headings: Minimal code (page line, no tool) kept; Contracts and Identity (no phrase list in code) kept; Universality: the lists are open, after F6; Writing factory code: F10; Continuity: no producer or reader removed. The others: not touched.
- Edges: E1 broken by T4 (F8.1) and by T3's narrower restatement (F6c). E2 held, insertions only. E3 held. E4 held. E5 held. E6 held, the checker compares the block. E7 held. E8 held, 0 non-ASCII lines in the page. E9 broken for a skip practice on one's own red (F2). E10 held by "where both runs exist" and the page's closing line.
- Residuals: none outside F1-F11.

## Spot-checks

- Spec section 1 rerun on db0442d0: `expected-to-fail|expected to fail|xfail` none; `known-failure|known failure` regression, test-code; `special.case|special case` none; `the test.s (own )?(input|value|data)` red-analysis, test-doubles; `test mode|...` background-processes; `test hook|test-only|...` none; `a test runs` none. Controls hit: `probed by the critic` test-code, `unit under test` test-doubles. Own wider search (bypass, backdoor, debug, environment variable, disabled): no rule on signs 3 or 4.
- "no case in measure/": reproduced over its md, yaml, json and py files (`xfail`, `is_test`, `test_mode`, `PYTEST_CURRENT_TEST`, `special-case`, a deleted test): 0 files; control `free agent`: 24 files.
- BOOT.md, The yardstick, and RULES.md, Minimal code, read as the spec quotes them.

## Trail

- Read whole: the spec, `test-code.md`, `regression.md`, `factory/RULES.md`, `forge/BOOT.md`, the second-pass file. In part: `impact-analysis`, `red-analysis`, `automate`, `test-doubles`, `report`, `bug`; `craft-pages.yaml` (actions, the test-code row); `assignments.yaml` (plan, execute, check, final); FACTORY.md section 8; the frame spec section 1.
- `go -C factory test ./tools/pages_check` at e477b4cf: `ok factory/tools/pages_check 0.205s`; on the scratch copy with the fixes: `ok factory/tools/pages_check 0.238s`, `ok factory/tools/rows 0.072s`.
- `git status --porcelain` in the worktree, before and after: empty.
- Not rerun: `ci.py --local`, `universality.py` (the builder's layer, received in short), CI. Not looked at: the story flow's briefs for the critic at stage 4.
