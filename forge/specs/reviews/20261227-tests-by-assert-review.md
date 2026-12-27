# Review: tests judged by the expected results their asserts prove (L-697CWD)

Task t-11165JHC. Reviewed: `git show 724dce83` only, against W-863CWD. Acceptance is the Lead's.

## Verdict lines

- commit 724dce83: blocker -- F1: the definition calls needed edge rows extra; F2 to F7 do not block. failure_class: capability
- E1: fit_with_fixes -- F3, F4, F5
- E2: blocker -- one of two edges is lost, and so can a second path be (F1)
- E3: fit_with_fixes -- both legal in automate.md:19; two tests proving parts of one result fall under "extra" (F1)
- E4: fit_with_fixes -- "fold what it adds" names no exception for a red; F1's text does
- E5: fit_with_fixes -- helper, snapshot and no stated results are not covered (F2); a manual-only request is fit: no test, no question
- E6: blocker -- two verdicts on one test (F1); a third in an older line (F7)
- Q1 fit to W-863CWD: fit_with_fixes -- many to many holds; judged by expected results: F1; no test per check: F3 to F5; the checker's mapping: F2
- Q2 silent points: fit_with_fixes -- F2, F6
- Q3 seams: fit -- replaced in place
- Q4 class completeness: fit_with_fixes -- `bug.md` teaches three tests for one action (F4)
- Q5 tests: fit -- no new test; golden briefs match the source
- Q6 DUPLICATION AND CONSISTENCY: fit_with_fixes -- one rule in five places with three scopes (F1)
- Q7 CODE QUALITY: fit -- none found: text only
- Q8 hygiene: fit -- 0 carriage returns in the commit
- Q9 ratchets: fit -- no row in the diff; no CI run of the branch
- Q10 architecture: fit -- no field, reader or writer changes; no AR-n touched
- VARIETY: fit -- nothing stops a stage
- Q11 role's judgment in code: fit -- all judgment stays with roles
- Q12 one road: fit -- no language, project or harness branch
- factory node: fit -- the three answers stand in the cause file and still hold
- otherwise: fit_with_fixes -- cases tried: helper, snapshot, a check the tool makes itself, no stated results (F2); a number of tests set by the project (F6)
- class completeness: axes: number of tests, edge, path, part of a result, red with green, place of the assert; every craft page and brief by search
- probe: none -- text only
- replacement texts: F1 to F7 re-read, applied together on a scratch copy with both go tests ok (the cause file's line only read); not re-read: none

## Findings

**F1. Blocks. The definition calls a needed row extra.** automate.md:20: "It is extra when every expected result it asserts is already asserted, for the same path and the same class of value, by another test ...: then no wrong change turns this one red and leaves the others green." False on the example at test-code.md:86-89. The rows of 40 and of 1 letter share the result ("accepted"), the path and the class (test-design.md: values share a class when the same Then holds). One is extra, yet a limit coded 39 turns only the 40 row red, a lower limit coded 2 only the 1 row.

The short lines drop even "path" and "class": an end-to-end test of a payment's return is extra once a unit test asserts the same status. Of two tests that prove one refusal, by the answer and by the stored record, either is extra.

In automate.md:20 replace from "It is extra when" to "by hand only." with:

> It is extra when other tests, at the same or a lower level, assert all it asserts and you find no wrong change that turns it red and leaves them all green. The same expected result is not enough to call it extra: another edge of the same range, a path or a role the product treats apart, or another place the result shows (the answer and the stored record) can break alone, and you name how. Drop an extra one. One that is not extra but shares its setup and action with another may join it, as a row or as further asserts; a case expected red joins no row or test body of another case. Say in your account what is then looked at by hand only.

automate.md:41, up to "and does one cause":

> Does each test, a parameter row counted as one, assert something the others at the same or a lower level do not, so that some wrong change turns it red and leaves them green,

automate.md:55 and its source craft-pages.yaml:369:

> a test, a parameter row counted as one, is a finding when other tests at the same or a lower level assert all it asserts and no wrong change turns it red alone, and so is a second red of one cause with no reason to stay: name the tests that already assert it

test-code.md:54:

> Is there a test, a parameter row counted as one, that adds nothing: others at the same or a lower level assert all it asserts, and no wrong change turns it red alone? Is there a second red of one cause with no reason to stay? Name the tests that already catch it.

Cause file, "What was changed", from "it is extra" to "asserts them all;":

> it is extra when other tests at the same or a lower level assert all it asserts and no wrong change turns it red alone;

**F2. Fix before merge, does not block. The question about asserts flags required asserts, and its answer has no place.** test-code.md:53: "Which assert (file and line) proves each expected result ...? ... so is an assert that proves none of them."

- The example's line 93 proves no expected result, yet line 27 demands it; so do counts and controls.
- An assert in a helper gives one line for ten tests; a snapshot's line hides which part shows the result.
- The order to say it stands in the planner's brief, not the checker's, whose "A look that found nothing is one line" leaves a clean list unwritten.

Replace test-code.md:53 with:

> Which asserts prove each expected result the tests were written or changed for? Read the asserts and write it as a list where you keep your results, a line per expected result: the result and its source, then each test and the place of its assert (file and line; for a helper, the line that calls it and what the helper asserts; for a stored snapshot, the part that shows the result; for a check the tool makes itself, the line that sets it). Where the request states no expected results, start from the asserts and name the source of each. A result with no assert is named, and so is an assert that serves none of them, not even as a base, a control or a guard.

Brief `free_plan` (assignments.yaml, golden.json), "that checker reads ...":

> that checker reads the tests the executor wrote or changed and writes down which asserts prove which expected result.

Brief `free_check` (same two files), "A look that found nothing ...":

> A look that found nothing is one line naming what was tried, with the list under it where the page asks for one.

**F3. Fix before merge, does not block. A row per case.** A row counts as a test, and automate.md:19 says "each parameter names its case", test-code.md:23 "whose parameter id names the case". Input: two cases, an empty name is refused, an empty name leaves the stored one unchanged: one row, by these words two. Replace with:

> and each row names the case or cases it proves.

> whose parameter id names the case or cases the row proves

**F4. Outside the diff, fix in this round, does not block. `bug.md` teaches a test per manifestation.** Line 48 "its own test"; the example at 124 shows three tests for one setup and action. In line 48 replace "and its own test (or, where" by:

> and the test, or the row of a test, that shows it (or, where

Lines 124-125:

> Manifestations: Guests = 0 (test_guests_refused[zero]); Guests = -1 (test_guests_refused[negative], stays: a fix that refuses only 0 leaves it broken); Guests = abc (test_guests_refused[text], stays: a fix that only compares numbers leaves it broken)

> Red test: tests/test_booking.py::test_guests_refused -- pytest tests/test_booking.py::test_guests_refused

red-analysis.md:125 and 135 use the same example: `test_guests_zero` becomes `test_guests_refused[zero]`.

**F5. Outside the diff, does not block. A test per answer.** questions-to-person.md:51: "'it is a bug' a bug draft and a test pinning it". Replace "a bug draft and a test pinning it;" with:

> a bug draft and an assert that pins it, in a new test or an existing one as the `automate` page says;

**F6. Fix, does not block. "Never" forbids what the person may order.** check-selection.md:81: "never for one test per check"; automate.md:20 lets the person or the project set "a test for each case". Replace "does the plan ask for ... page)" with:

> does the plan name the expected results and leave the number of tests open, unless the person or the project sets it (how many tests carry them is on the `automate` page)

**F7. Outside the diff, does not block. A third verdict.** test-code.md:67 and craft-pages.yaml:445: a test that "sees what a lower test sees, is a finding". An end-to-end test that sees that and the path too is one here, and none by line 50. Replace with:

> a test that cannot fail, or sees only what a lower test sees, is a finding

## Seam and class notes

- Read and left: the "one case per ..." lines of test-case.md and four other pages count cases, not tests; levels.md:13 merges checks; regression.md:16 sends the writing to `automate`.

## Spot-checks

- Edge rows 40, 41, empty, 1 by a short script: right limits, no red; upper limit 39, only 40 red; lower limit 2, only 1 red.
- F1's text on inputs: two edges stay; an exact copy goes; a test whose asserts two others hold goes; answer and stored record may join; a red case stays apart; a separate path stays.
- Every replaced text stands once in its file; in golden.json the `free_plan` one three times, the `free_check` one twice.

## Trail

- Read whole: the diff, automate.md, test-code.md, check-selection.md, levels.md, the cause file, W-863CWD, briefs `free_execute` and `free_check`; by search: the other briefs and pages.
- Run: `go test ./tools/rows ./tools/pages_check` in the tree and on the scratch copy: `ok`; `refs.py check`: `refs: green`; `git show 724dce83 | grep -c <CR>`: 0; `gh run list --branch w/tests-by-practice`: printed nothing.
- Not looked at: a live run, earlier commits, the story branch. F1 is read from the words.
