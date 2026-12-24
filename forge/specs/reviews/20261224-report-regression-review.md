# Review: regression section, bug mark, card width, known faults (t-10928IMT)

`git diff 1b08a0f1 be49c75e`, read in C:/QAFactory/forge2-wt/report-regression (clean tree).

verdict: blocker -- 3 blocking (1, 2, 3), 6 to fix before merge (4 to 9); failure_class: capability

regression section (report.md): fit_with_fixes -- both live runs wrote it, and both broke its "new tests ... not here" (4, 5, 6, 7)
project's own form (free_final brief): blocker -- the brief drops the page when the project sets a form (2)
`confirmed`: fit_with_fixes -- the split is whole, the middle word names nobody (8)
known faults (free_final, part_runs, sample): blocker -- a mark that no longer holds is read as the old bug (1)
six cards in one row (page.go): blocker -- one uncounted launch puts the sixth card on a second row (3)
old words: fit -- "evidence read" is gone from factory/; `repeated` stays by W-759IMT
tests: fit -- texts and one CSS line; golden.json follows the row; no new row is owed
DUPLICATION AND CONSISTENCY: fit_with_fixes -- the regression list has rules in two places of report.md (7)
CODE QUALITY: none found: read the page.go line and the size row (62614 bytes, equals the file)
VARIETY: fit_with_fixes -- "could not look" can become "no regression" (5)
one road: fit -- one row, one part and one page for all; test.fail and xfail are not named in the texts
factory node: not answered -- no spec with `project differs:`, `free agent:` and harness answers was handed to me; the Lead supplies them
class completeness: walked no change, no place, no test, own form, test already run, no report asked, regression run on request; for marks: fails as marked, passes against the mark, never started, no bug number, counts against launch lines
probe: none -- no new code behaviour; the texts were judged on two live runs, the CSS by measurement

## Findings

**1. BLOCKS. A known fault that no longer holds, or never ran, is counted as the standing bug.** `factory/data/assignments.yaml`, free_final, field `failed`: "every test red at its latest run or marked as a known fault". That takes every marked test. The paragraph below covers only one "that fails as marked".
- BUG-7 is fixed, the marked test passes, the runner prints red. The result is `failed`, and the only hint for `why` is "its bug", so the report says BUG-7 stands.
- A mark that stops the test from running is `failed` by the field and `not_run` by sense.
- In "Runs" the rule does not reach `again`. In live15 the last stage wrote `"ran": 19, "again": 19`, though 2 of the 19 are BUG-8 known faults that never passed. The checker's line for the same 19 tests says 17.

Replace in the field: `<n: every test red at its latest run, a known fault that ran included, one outside the request's topic too>`.

Replace the paragraph's sentence: "A test marked as a known fault (expected to fail) that ran is `failed`, whatever its runner prints, and the answer counts it so too. When it fails as marked, `why` is its bug. When it passes against its mark, `why` is \"the test's own fault: the mark of BUG-<n> is out of date\", and the answer says BUG-<n> did not show in that run, never that it is fixed. A mark that keeps the test from running makes it `not run`, with its bug in `why`."

Replace in part_runs: "A test marked as a known fault that ran has failed, whatever its runner prints: it counts in `ran`, never in `first_passed` or `again`. One that passes against its mark has failed too, and stands in `both` when it failed as marked earlier with nothing changed between."

Update golden.json and the size row with it.

**2. BLOCKS. With a project's own form the writer may never open the page that asks for the section.** free_final, step 2: "in the form of the sample at the end of `report.md` (read that page to its last line before you write), unless the request or the project sets a form". The reading hangs on the sample, so the "unless" removes both. A project with its own template can lose the section the owner wants in every report.

Replace: "When the request asks to test the product, read `%(task)s/pages/report.md` to its last line before you write. The answer is a report in the form of the sample at its end, or in the form the request or the project sets; that form too carries what the page asks of every form. What was checked has a row per target of the plan and per target a tester added."

**3. BLOCKS. The six cards do not always fit.** `factory/tools/dashboard/page.go:1354` fixes only the first card. When a launch line is not counted, a rate card's second line becomes "44 of 45 tests, 1 of 12 launches not counted" and the card grows. Measured in headless Edge, window 1240, row 1101 wide:
- as built: 172, 168, 171, 168, 168, 168, one row;
- with that one line: 172, 168, 246, 168, 168, and the sixth card on a second row;
- with the replacement: six cards of 172, one row.

Replace `.p-testing .card:first-child{width:172px}` with `.p-testing .card{width:172px}`.

**4. Fix. The writer lists the new tests as regression checks.** `factory/craft/report.md:46-47`. "The new tests are named under the tests, not here" stands a paragraph away from the place where checks are chosen. Live14 and live15 both put `tests/e2e/wishlist` (new) in the table and in the command. The section also omits what the writer cannot know without regression.md: a switched-off or unstable test is no coverage, and a bug's re-check is not regression. It asks for no tie to the change, so a guess passes as a place. It asks for a command even when no test exists. Where an impact analysis exists but does not cover a checker's bug, nobody looks.

Replace line 46: "- Every report of a testing request has this section, whether or not the product was changed. It names the places near what was tested that this change, or the fix of a bug found here, may break; re-checking the bug itself is not one of them. Each place says what ties it to the change or the bug and how a person would see it suffer; what checks it today; and what that needs of a stand. What checks it is an existing test by its path or a test case by its id, never one switched off or unstable; else \"nothing\", with how to check it by hand; where only tests written in this request guard it, \"only the new tests\". Gravest first; then, when the table names existing tests, one command for those alone. The places come from the work's own impact analysis; for a bug it does not cover, or where nobody made one, look now for who else reads or writes the same data, calls the same operation or shows the same value."

**5. Fix. "No regression" can hide a look nobody could make, and reads as a result.** `report.md:47`. A writer with no code access finds no reader of the data and writes "no regression". In the report of a regression run on request (regression.md sends that report to this page) the same words say the run found nothing.

Replace line 47: "- It is a list for later runs, not a result: a row of what was checked does not replace it, and a test that already ran here says so with its result. When the look found no place at risk, write \"no regression to run\" with the reason. When the look could not be made (no code, no access), say that and name the places the product itself shows."

In line 23 replace "the regression to run because of this task" with "in a testing request, the regression to run because of this task": today the line asks it of every report.

**6. Fix. The sample breaks the rules it teaches.**
- `report.md:139-140` puts the waiting list above a wrong charge that nothing checks; the text says gravest first. The invoice row gives no tie to the change. The command runs a folder, the row names one file.
- `report.md:120` shows a new test marked so that its runner prints green. `test-code.md:31` lets a known-failure mark serve only "when its run still reports the test failed", and bug.md asks for a command that shows the test red.

Replace the rows and the command:

```
| Monthly invoice | bills from the same bookings: a member may be charged for a booking they cancelled | nothing. By hand: cancel a booking, run the invoice job, look for its line | a stand with the invoice job |
| Waiting list | reads the same booking state: a freed slot may not be offered to the next in line | tests/waitlist/offer.spec.ts (ran here, passed) | any stand |

Run: `npx playwright test tests/waitlist/offer.spec.ts`.
```

Replace the two "Failed" lines:

```
Failed: "cancel removes the booking from the list" (new, e2e) -- BUG-1.
Failed: "a guest cannot open the list" (existing, api) -- the fault filed earlier as APP-17: the same redirect, seen without this change too. The project marks this test as a known fault, so its runner prints it green while the fault stands.
```

**7. Fix. One list, two homes.** `report.md:37` still holds "In the regression list, an item that cannot run elsewhere (a test written in this run, a path that does not exist, a command that needs your machine) is a defect: name it." The writer now makes that list, so the advice to name its defect misleads. Delete the sentence there and add to the end of line 46: "Every path exists, and the command runs on another machine."

**8. Fix. "by evidence only" does not say who saw the fault.** The owner asked what the mark means. The finder did see the fault on the product; the new word suggests nobody did. The split itself is whole:
- found by a checker, repeated by the last stage: `repeated`, since the last stage is not the finder;
- finder only, evidence shows it: the middle word;
- nobody showed it: `not confirmed`, left to be inferred.

Replace the middle value with `seen by its finder only`, and the sentence with: "`confirmed` is `repeated` when someone other than its finder, you included, made it happen on the product too; `seen by its finder only` when nobody else did and the evidence shows it; `not confirmed` when the evidence does not show it and nobody else made it happen." The word is the Lead's or the owner's to choose.

Sibling in the same row: `found_by` allows "executor or check:<checker number>", so a bug the last stage finds itself has no value. Replace with `executor, check:<checker number> or last stage`.

**9. Fix, the Lead decides. Counting known faults as failed moves the verdict.** `report.md:38`: "The middle one is never given while a failure or a product gap stands." Known faults filed long ago were "passed" and are now failures, so any project with one can never get "ready after your checks". Live13 got that verdict with the three cart faults counted as passed.

Replace the sentence: "The middle one is never given while a failure of what this request tests, or a product gap, stands; a fault filed earlier outside it is named beside the verdict."

## Seam and class notes

- Counts and rates agree in live15 apart from `again`: save.json has 39 passed and 6 failed; the launch lines have 17 + 22 first passes of 45.
- Two marked cart tests have no bug number. The writer said so in `why`, which is right.
- The page prints stored marks word for word, so records written before this change still show "evidence read". Rebuilding the page will not change them; the owner should be told.
- `measure/free-path/road/stages.py:265` keeps the old words. It is a measurement copy outside the package and nothing in factory/ reads it.
- No contradiction with impact-analysis.md. The section is a short form of regression.md, which this writer does not get, so the overlap is needed.
- Ratchets: none raised. The size row in forge/mechanisms.json goes from 62154 to 62614 bytes.
- CI: the branch is not on origin and has no pull request, so no CI result exists to read. It needs a draft pull request before merge.

## Spot-checks

- "evidence read" absent from factory/: `git grep` over factory and measure/free-path; positive control in the same call: "by evidence only" found 4 times, the old words once in measure.
- The verdict card holds two lines and six cards stand in one row on the live13 page: seen on the builder's picture and measured.
- Nothing in `free_plan`, `free_execute` or `free_check` texts mentions impact or regression (searched by script; "passed" was found by the same search). The writer's own look is therefore the usual road, which gives finding 4 its weight.

## Trail

- Read whole: report.md, regression.md, impact-analysis.md, bug.md, reg.diff and the full diff to be49c75e. In part: assignments.yaml (free_final, part_runs), RULES.md (searched lines), test-code.md:31, testing.go (cards, runRates, bugCells), page.go (styles), dashboard.yaml, craft-pages.yaml.
- Live records in C:/QAFactory/mybooks-runs/page2: live14 report.md and save.json; live15 report.md (sections), save.json, runs.jsonl; live12 and live13 runs.jsonl. Live15 was written while the wording was still "reproduced again".
- Picture n-live13-top.png and page n-live13.html; measured with m.py in scratchpad/t-10928IMT-1:

```
asis 172@725 168@725 171@725 168@725 168@725 168@725 in 1101
notcounted 172@725 168@725 246@725 168@725 168@725 168@856 in 1101
fixed 172@725 172@725 172@725 172@725 172@725 172@725 in 1101
```

- `go test ./tools/rows ./tools/pages_check`: `ok factory/tools/rows (cached)`, `ok factory/tools/pages_check 1.729s`.
