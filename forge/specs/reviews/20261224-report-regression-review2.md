# Re-review: the nine findings and the regression section (t-10928IMT)

Head judged: 10bfcb2a in C:/QAFactory/forge2-wt/report-regression (clean tree): `git diff be49c75e 80046593` and, after the Lead's message (W-760IMT), `git diff 80046593 10bfcb2a`.

verdict: fit_with_fixes -- 0 blocking, 3 to fix before merge (A, B, C)

regression section, function tested as it stands: fit -- the last case of bullet 1 names it; one leftover word (A)
regression section, story changed by developers: fit_with_fixes -- "the task" can be read as the testing request (A)
agreement with regression.md and impact-analysis.md: fit_with_fixes -- same base (the story's change); the "no code to read" case is missing (A)
tests: fit -- texts and one CSS line; golden.json follows both rows; no new row is owed
DUPLICATION AND CONSISTENCY: fit -- the second home of the list is gone; grep "because of this task" finds the rule, line 23 and the sample only
CODE QUALITY: none found: read the CSS line, its other users (the project cards) and the size row (62972 bytes, equals the file)
VARIETY: fit -- a look that could not be made is said, with the places the product shows
one road: fit -- one page and one part for all; no tool or project name added to a rule
factory node: fit -- all three answers are in the dispatch: the project's form wins and carries the required content; a free agent wrote the section in one report of two; text only, no harness named
class completeness: walked story changed by developers, function as it stands, old story named only as a source, task that is a bug fix, no code, own form; marks: fails as marked, passes against the mark, never started; cards: long line, "not recorded", 99.99 %
probe: none -- no new code behaviour; CSS measured, texts read against a live run

## The nine findings

1. Closed, one remainder (C). Field, paragraph and part_runs agree. Live16 shows it working: `"ran": 44, "again": 39` with five known faults, and all five counted as failed in the report.
2. Closed. The page is read first, and the project's form carries what the page asks of every form.
3. Closed. Six cards of 172 px in one row in every case measured; "not recorded" takes one line with 12px padding and two with 16px, so the padding is needed.
4. Partly open (B). "The fix of a bug" is overruled by W-760IMT and is gone.
5. Closed, line 23 included.
6. Closed. Rows, command and both "Failed" lines are as asked; the invoice row follows from the task's own change.
7. Closed.
8. Closed. "by evidence only" stays by the owner's word; "not confirmed" is defined; `found_by` has "last stage", and the dashboard prints it as it is.
9. Closed.

## Findings

**A. Fix. "The task" does not say whose task.** `factory/craft/report.md:46`. The reader is a tester whose task is "test story X on the stand". "Whoever made it" helps, but "only where the product was not changed for the task" is still true in that reader's eyes: nobody changed the product for the testing. The report would then say the product was not changed and list neighbours instead of what the story's change may break. Three smaller gaps in the same bullet:
- the opposite misreading: an old story given only as the source of expectations (the live cart request does this) looks like a change;
- with a story and no code, impact-analysis.md draws the radius from the intent and calls it an estimate; this page does not say so;
- "what ties it to the change" has no meaning where there was no change, and "say so" does not say what.

Replace bullet 1:

"- Every report of a testing request has this section, whether or not the product was changed. It is counted from the change under test: what the story, ticket or merge request changed in the product, made by the developers before this request or by you in it, and what that change may break in the functions that already worked, gravest first. With no code to read, take the change from the story's words and call the list an estimate. Later fixes of the bugs found here are not counted, and re-checking a bug is not regression. Only where no change is under test (a function tested as it stands, an old story given only as the source of what to expect) name the working places that share data or code with what was tested, and say that no change was under test. Each place says what ties it to the change (or, with none, to what was tested), how it may suffer, what checks it today and what that needs of a stand."

**B. Fix. The new tests still get into the list.** `factory/craft/report.md:47`, unchanged since 80046593. Live16 was written by exactly this bullet, and its section still has "and the new guest tests" in a row and `tests/api/wishlist tests/e2e/wishlist` (both written in that request) in the command. The rule is only implied by "existing" and "those alone".

Replace bullet 2:

"- What checks it is an existing test by its path or a test case by its id, never one switched off or unstable; else \"nothing\", with how to check it by hand. A test written in this request stands neither in a row nor in the command, even beside an existing one; where nothing else guards the place, the row says \"only the new tests\". Then, when existing tests are named, one command for those alone: every path exists, and the command runs on another machine."

**C. Fix, small. `both` loses a marked test that changes its result.** `factory/data/assignments.yaml`, part_runs. The Lead leaves this to the general rule, "has now both passed and failed". But the sentence just before it says a marked test that ran "has failed, whatever its runner prints". So a test that fails as marked and then passes with nothing changed has failed twice and never enters `both`; the unstable-test rate misses it.

Replace the end of the sentence: "it counts in `ran`, never in `first_passed` or `again`, and stands in `both` when it once failed as marked and once passed against its mark with nothing changed between." Update golden.json and the size row with it.

## Seam and class notes

- A task that is itself a bug fix reads rightly: that fix is the change, and only bugs "found here" are left out.
- The new width also holds the two project cards above the request; they stay on one line each.
- No ratchet is raised. The size row goes from 62614 to 62972 bytes.
- The branch is not on origin and has no pull request, so there is no CI result to read. It needs a draft pull request before merge.

## Trail

- Read whole: reg-fix.diff (equal to the git diff), the first verdict, report.md at the head, regression.md and impact-analysis.md (long lines cut). In part: testing.go (cards, runCard, bugCells, addTest), page.go (styles), dashboard.yaml.
- Live16 in C:/QAFactory/mybooks-runs/page2, read only: out/report.md, runs.jsonl, pages/report.md (the text of 80046593). Its last stage had not finished: no save.json yet. No live run has the text of 10bfcb2a.
- Measured in headless Edge, window 1240, row 1101, on n-live13.html with the head's CSS line (scratchpad/t-10928IMT-2/m2.py); the six request cards:

```
fixed              172 x6 @725, verdict 2 lines, the rest 1
fixed-notcounted   172 x6 @725
fixed-notrecorded  172 x6 @725, "not recorded" 1 line
pad16-notrecorded  172 x6 @754, "not recorded" 2 lines
fixed-9999         172 x6 @725, "99.99 %" 1 line
```

- `go test ./tools/rows ./tools/pages_check ./tools/dashboard`: all three `ok (cached)`.
- golden.json: old known-fault sentence 0 times, new one 6 times, "## Runs" 6 times.
- `git diff be49c75e HEAD --check`: empty. Cyrillic in added lines: 0.
