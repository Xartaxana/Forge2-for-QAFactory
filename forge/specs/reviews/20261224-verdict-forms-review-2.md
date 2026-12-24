# Re-review: verdict by rule, lost checks, the project's own documents (t-10935IMT)

Reviewed: c8c26b42..a2bda97d of `w/verdict-forms`, against F1-F19 of `20261224-verdict-forms-review.md`. A = `factory/data/assignments.yaml`. During this review an uncommitted edit of onboarding.md appeared in the tree (not mine, not judged; see F13).

verdict: blocker -- 1 blocking (F4), 8 to fix before merge (F2, F11, F13, F16, F17, N1-N3)
failure_class: spec (the wording of one line; the code works)

- delivery word: blocker -- F4; N1 and N2 are smaller holes
- lost check: fit
- project's documents: fit_with_fixes -- F11, F13, N3
- RULES.md marks: fit_with_fixes -- F16
- the two choices made on purpose: fit -- an ordinary part beside the word is clear at report.md:43; one permission for the documents' folder follows W-711IMT, and the code already holds it for any pattern
- class completeness: the texts that repeat a changed line were searched in factory/ and PRINCIPLES.md; left over: N3 and P21 (waits for the owner)
- probe: none -- a re-review of text, `test: none` in the dispatch, and the tree became dirty

## F1-F19

| No | State | Text of the fix, or what is left |
|---|---|---|
| F1 | closed | report.md:38 "the step of the common scale ... a blocker or a P1 is critical" |
| F2 | in part | :39-43 give one word on the old records. "The main ones are those the plan weighs `main`" was left out, so a part a tester added has no weight. Fix in N1 |
| F3 | closed | :43 "A promised thing that is not there is a bug with its own severity; a main part missing is at least major" |
| F4 | **not closed, blocks** | see below |
| F5 | closed | the section is deleted, the header of state.go:566 and its test are restored, `-- lost:` still goes to the chat |
| F6 | closed | RULES.md:44 "four words, one rule that gives them (the lines of the delivery word in `craft/report.md`) and one reader" |
| F7 | closed | "(a bug: with its severity)" in both rows; the sample says "a medium bug" |
| F8 | closed | `how`: "why, and what makes its check now"; `lost`: "the check still needed that nothing makes any more, and how to make it by hand; else null" |
| F9 | closed | "switched off" in both definitions and both `action` fields |
| F10 | closed | "(a template, a past one, or the row above with their words)" |
| F11 | in part | the route half is in. Nothing says the final report is the last stage's, so a planned report is still written by the executor and again at the end. Add to A free_plan: "The final report is the last stage's: name only its form in `sources`, not an action." |
| F12 | closed | "where the form allows, else stands in your account"; report.md:94 "never its best one for 'not decided' or for checks left, with the word of this page beside it" |
| F13 | in part | the merged question saves one and the new permission adds one: 7 topics + 2 test patterns + 1 documents folder + 1 split = 11. ask.go refuses the ask that passes ten, and the permissions come last, so they are what is lost. Add: "Leave room in the 10 for the permission asks; what does not fit is the split first, then a second test pattern." The uncommitted edit makes it 12 |
| F14 | closed | "so is one observation asked for as such" |
| F15 | closed | RULES.md:3 "marks a duty a tool could hold and none does ... an unmarked line says nothing of who holds it" |
| F16 | in part | the lines are merged and the null-outcome table is gone. `TestNextReturnsOnceThenDeadEndsDebtsAndDrops` was put on line 13; it was meant for line 17 (`dead_end`), which it tests. Move the mark to 17, give 13 back `(discipline)` |
| F17 | open | the commit names AR-27 and AR-28; no pull request exists yet. Its text owes the walk of the RULES.md headings and the `project differs:`, `free agent:` and harness answers |
| F18 | closed | the double rule on `verdict` is gone. Not taken, and free to stay: "as in work.json" for the final row's `how` and `lost` |
| F19 | closed | "(the plan's `sources` name it)" |

**F4, what is wrong. report.md:44.** "An item about testing goes before the lines above: ... not known 'once you finish the checks'." My text said an item *replaces the line on the same thing*; the new text puts it before every line.
- Record: a critical bug stands, and the item "coverage 80%" is not known. By :44 the word is "ready once you finish the checks"; by :39 it is "not ready". The softer word hides a critical bug.
- Record: the project allows up to two major bugs, one stands, the item is met. By :39 "not ready"; by the project's own rule, not. "Met" gets no word at all.

Fix, replace the second and third sentences of :44:

> An item about testing takes the place of the line above on the same thing (how many bugs are allowed, how much must be checked), and the other lines stand. One not met gives "not ready"; one not known gives "once you finish the checks", unless "not ready" already fits. An item outside testing is listed and moves nothing.

## New findings on the changed lines

**N1. Before merge. report.md:38, :41.** "A requirement was not checked" does not say which. A story has twelve requirements and the request is to test one; or the person agreed to skip one (:33). One tester says "after your checks", another "ready". RULES.md:44 says a chosen skip does not block. Fix:
- end of :38: "The parts are the plan's targets and those a tester added; the main ones are those the plan weighs `main`, an added one is ordinary."
- :41: "a main part, or a requirement this request covers, was not checked, whole or in part, and the person did not agree to skip it; or ..."

**N2. Before merge. report.md:39, :41, :43.** A critical bug elsewhere, confirmed, where nobody knows whether the change caused it, fits no line: :39 needs "through the change", :43 needs "did not cause". So it reads "ready". Fix, add to :41 after "a failure nobody explained": "a critical or major bug elsewhere that may come from the change under test".

**N3. Before merge. Texts that repeat a changed line.**
- A `part_ask` (line 162) goes to every stage and says the pattern "covers test files only", while the onboarding page now asks for a documents folder by the same command. Fix: "test files, or the documents the project wants" there, in "answered so far about changing test files", and in "ask again only when this request's own words ask for tests there".
- A `part_onboard_request` (line 152): "the permission to change test files" -> add "or to write the project's documents".
- The printed "test files you answered about" (free.go:277) and the `--glob` refusal (ask.go:731): "files", not "test files".
- questions-to-person.md:37 lists the story's outcomes without "not decided".

## The edges asked

- The ten records of the first table: one word each, except the exit criteria record (F4).
- A regression elsewhere: "not ready" when the change caused it; not known is N2.
- A traffic light: "after your checks" is never green. "Not decided" may read yellow or red, and the page's own word beside it settles it.
- A documents folder that also holds rules: no permission is asked for it, it is left to first need. Safe.

## Trail

- Read: the diff c8c26b42..a2bda97d (golden.json by its stat only); report.md whole; onboarding.md:15-34; A lines 7, 12, 17, 27, 152, 162, 177, 293; RULES.md marked lines; ask.go:228-275, 720-775; match.go:75-121; the bodies of the tests RULES.md:13, 32 and 90 name; W-649LOQ, W-711IMT, W-761IMT, L-636IMT.
- Rerun, with the uncommitted onboarding.md edit in the tree: `go test ./tools/free -run 'TestExistingNotes|TestVerdictIsOwed'` -> `ok factory/tools/free 14.982s`; `go test ./tools/rows` -> `ok (cached)`.
- No pull request: `gh pr list --head w/verdict-forms --state all` printed nothing; the same command without `--head` lists #162 to #158.
- mechanisms.json: "64615 bytes" equals `wc -c` of A at a2bda97d.
