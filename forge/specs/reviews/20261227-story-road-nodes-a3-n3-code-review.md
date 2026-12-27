# Code review: story road, nodes A3 and N3 (t-11193JHC, of t-11191JHC and t-11192JHC)

Diffs `03f1f1fe3..647ec0c07` (A3) and `03f1f1fe3..7070f08bb` (N3), read against part A sections 5, 9, 10, part B sections 3, 4, 6 to 11 (with the change of 7ec8faeff), part C sections 2 to 4, seams S8, S10, S11, S13. The nodes merge with no conflict, and their tests are green together. F1 and F2 block: apply both patches before the merge.

Patches, in `C:/Users/i_mas/AppData/Local/Temp/claude/s/236103067267/scratchpad/t-11193JHC-1/`. They go together, over the merge of the two nodes (`git apply fix-n3.diff fix-a3.diff`):

- `fix-n3.diff` (sha256 b24b439c...): F2 to F7, F12, points 1, 2, 3, 5.
- `fix-a3.diff` (sha256 97cea56d...): F1, F8 to F11, F13, points 4, 6.

## Verdict

node A3 (the stop): blocker -- `openStop` is over the cognitive bound, so CI is red (F1); consent, words, repeat and the modes work as written; fit with the patch
node N3 (the trace and the gate): blocker -- an old pass put right hides a later fail and the gate goes green (F2); three doors do not open (F3 to F5); fit with the patch
fit to the spec (Q1): blocker -- F2; also F3 to F6, F8
silent points (Q2): fit_with_fixes -- the builders' points, judged below
seams (Q3): fit_with_fixes -- additive; A2 needs one more file in its owns (F7)
class completeness: walked every ask's text against who can act on it, every reader of a question's text, options and last reply, every path field, every order of rows, every refusal both nodes borrow
tests (Q5): fit_with_fixes -- 3 mutants, 3 survived (F12)
duplication and consistency (Q6): fit_with_fixes -- the choice of a row's asks would stand twice (F7), "stage past its gate" stood once and was needed twice (F9), one package under two names (point 5); `go-clone` 0 findings
code quality (Q7): fit_with_fixes -- F1; the longest function is 42 lines
one road (Q12): fit -- no route, language or runner named in Go; both nodes are entered by a row's key
factory node: fit -- `project differs:` places from `delivery`, a person without stops by `without`; `free agent:` a free request has neither key; no harness is read
otherwise: fit_with_fixes -- tried a tracker as a delivery place (F3), a story with no targets (F4), a page for a past step (F5), an unknown section of `stop` (F8), consent to a carried stop (F10), an unknown ask (error), an unknown mode (link asked)
architecture (Q10): fit -- one writer of a question, one reader of the record; VARIETY: no unknown value stops a step once F3 and F4 are in
ratchets (Q9): one new row, `go-cognitive` 16 for `openStop`, unnamed by the builder: F1. Line ends LF (Q8)
replacement texts: the ask texts of F3 to F5, the refusal of point 1, the spec lines below re-read and run; not re-read: none

## Findings

**F1. `stop.go:49`: CI red. Blocks. failure_class: tooling.** `go_checks.py cognitive` on the merge: `new: go-cognitive::1 factory: 16 free (*runner).openStop`. The row is `local: false`, so `ci.py --local` does not show it. The patch moves the two heading lines into `stopShown`; 0 findings.

**F2. `trace.go:36`: an old pass put right outranks a later fail. Blocks. failure_class: spec.** Run: RES-1 passed, RES-2 failed on CHK-1.1; revise `why` of RES-1. Before: "CHK-1.1 failed and no reds row names it"; after: nothing is asked and the trace says passed. The ask `refs` itself sends the tester to revise old rows. Cheapest form, no more lines than before: walk the rows that replace nothing and read `Current` of each. Run both ways: a correction of the latest result, failed to passed and passed to failed, still counts as the latest.

**F3. `story_gate.go:251`: "say why there is none (delivery)" does not open. Fix before merge. failure_class: spec.** The report step adds a `delivery` row with `why`, as told; the row with the path still stands and the same line comes back (run). A place such as `https://tracker.example/QA` is taken at the write and held here, though the spec now lets a bug live in a tracker. New text, with the row's id: `DEL-2 (cases: none.md) holds no file here: write it, or revise the row: path null, and in why where it is kept or why there is none`.

**F4. `story_gate.go:103`: a checker is held by what he may not write. Fix before merge. failure_class: capability.** With no targets the second tester is told to "say so in a findings row of your own"; he does, and the line stays (run). It would spend his one return and leave a false debt. In the patch a checker with no targets is asked nothing: the planner and the tester were asked. The tester's door is "add the targets rows first".

**F5. `story_gate.go:188`: a page added for a step already handed out passes. Fix before merge. failure_class: spec.** `added_pages` for `story_plan` or `story_sources`: no problem, and nobody ever gets the page. One line: only later steps count.

**F6. `fields.go:23`, `:182`: a bug outside the project (point 1). Fix before merge. failure_class: spec.** Run: the row is accepted, then `defects` can name it only to be refused by T4. `bugs.file` leaves `outside`; the refusal says "copy it under the request's folder and name the copy". The wording stood nowhere else; `gates.go:571` already sends there.

**F7. `story_gate.go:316`: A2 would copy the choice of asks. Fix before merge. failure_class: spec.** `openAt` picks the row's or the checker's asks; `exitProblems` would have to do it again, and then `load --open` prints each line twice. In the patch `storyAsks(st, k)` picks them itself. Left for A2, owner its builder: when `exitProblems` calls `storyAsks`, the last two lines of `openAt` become a plain return. For that `free/story_gate.go` goes into A2's owns; the Lead adds it.

**F8. `stop.go:121`: an empty section prints a bare name. Fix before merge. failure_class: capability.** Part A section 9 orders "nothing recorded"; the person sees `assumptions` and nothing under it. Fixed. For a word the record does not know the patch says the same; "no such section" is better held by a line of `walk_check_test.go` in A6 (every word of `stop` is a section), as for the schema's steps.

**F9. `ask.go:250`: late words are "waiting for their stage" (point 4). Fix before merge. failure_class: capability.** The step has passed its gate and nobody waits. Now "their words, not taken in" until a brief carries them, by the one test `behind` that `said` uses too. A3's own test could not see it: its rows had no `replies` field, so every reply read as used.

**F10. `ask.go:993`: consent to a carried stop is refused with a permission's words. Fix before merge. failure_class: capability.** In comparison, or after `without`: "is answered already ... an allow is taken back by deleting its lines in opened.jsonl". At a stop any reply is now kept; the stop stays carried.

**F11. `ask.go:460`: the borrowed refusal (point 6). Fix before merge. failure_class: capability.** At a dead end the old text sent a live worker to start a new request, though `retry` is open. `refusal` has the right words for each state, so three lines go; no new text for the record.

**F12. Tests: three load-bearing places have no row. Fix before merge. failure_class: capability.** Survived: a shown source reworded after consent; a check that names a requirement since corrected (the ordinary course after a person's words: every story would be held falsely); one checker's row counted as the other's. Rows for all three are in the patch.

**F13. Part C, `part_stop`, line 0. Fix before C1. failure_class: spec.** When a step took the words in and changed nothing, the person reads "Changed since you last looked:" and then "The rest stands". Proposed: `Changed since you last looked (nothing stands here when nothing was changed):`. Owner: the Lead, text only.

## The builders' points

1. Agreed: F6. 2. Agreed: F2.
3. The last account row of a target, no sum: agreed, the gate asks only that one stands and the report reads the rows. `.` and an empty file as a delivery path: agreed, the person sees the place at the second stop, and the files of cases, tests and bugs are refused when empty. A second door for no targets: not as built, F4. `openAt`: F7.
4. `go_on` after words: agreed, the last reply decides. `Shown` with every live row: agreed and needed, or a change of a row shown at the first stop would pass unseen at the third; the spec's words follow. The empty section: F8. Late words: F9.
5. `story` in both files; the package `free` has a `record` in its tests. 6. F11.

Spec lines to change with the patch (owner: the Lead):

- Part A section 5: "`shown` (the ids of the rows its text showed)" becomes "(the ids of every live row of the stop's sections: consent holds for the whole)". Section 9: "<word>: no such section" goes, the check stands in A6.
- Part A sections 4 and 10, part B sections 7, 12: `storyAsks(asks, st, k)` becomes `storyAsks(st, k)`; A2's owns gain `free/story_gate.go`.
- Part B section 6: `Links()` becomes `ByExpected(section)`, `ObligationID` goes, `Expected()` gives id and check.
- Part B section 7: `added_pages`, "a step not of the route" becomes "no later step of the route"; `account`, "nothing is asked of a checker when no targets stand"; `six_results`, the text of F3.

## Size

Nonblank. A3: 147 code lines built, 152 with the patch; tests 167, then 160. N3: 452, then 451; tests 286, then 310. The merged nodes: 470 test lines to 603 of code; the branch before them 487 to 1,006. A3 alone stays 8 test lines over its code: 23 are the fixture of a flow table, which A7 uses again. If a line must go: "open" asked twice, then "the end of a row is said once". Least useful first:

| piece | lines | what it gives | without it | word |
|---|---|---|---|---|
| 1. `ObligationID`, `Expectation.Text` | 5 | a name for one join; a text nobody reads | nothing | cut |
| 2. `Links`, `Reds` as functions of their own | 4 | shorter calls | one function with the section's name | cut |
| 3. three refusals of `askingStage` | 3 | a wrong door at a dead end | `refusal` does it | cut |
| 4. pick of asks in `openAt` | 7 | `--open` for a checker | done in `storyAsks` for both callers | moved |
| 5. `askedAgain` | 12 | words to an old stop are refused | they go to a list that is gone, unread | keep |
| 6. ended rows named at a repeat | 5 | the person sees what left | "changed" with nothing under it | keep |
| 7. `askedAs` | 8 | later briefs without two whole stops | about 12,000 tokens a brief (spec's estimate) | keep |
| 8. `pageFault`, `askAddedPages` | 27 | a wrong page id is found at the plan | found when the next step starts, at a stop of the request | keep |
| 9. `delivered` | 17 | a folder counts only with a file in it | an empty folder reads as cases | keep |
| 10. `StoryOpen`, `openAt` | 41 | a gate return saved for one line | each slip costs a turn | keep |
| 11. `Dangling` | 16 | rows naming an ended one | the report cites a dropped requirement | keep |
| 12. `Account` | 22 | the free road's one checker of looks | a second checker | keep |
| 13. `stands`, `Shown` | 14 | consent to the version seen | a change after go_on goes unseen | keep |
| 14. the other asks, `named`, `unnamed`, `expected` | 60 | every gap at once, with its door | the critic finds it, for a whole return | keep |

`load --trace` (`Trace`, `ids`, 35 lines) is no candidate (D-153CWD).

## Edges

By run, on the merge and again with the patch, unless a line is named.

| edge | result |
|---|---|
| go_on, by option or by the word in a file | passes; no permission row |
| words; words then go_on; go_on then words | back to the step; passes, the words stay in `said`; back |
| stop beside a question, go_on first, answer first | one wait with both; the answer goes to the step; nothing changed: passed; changed: that row alone |
| a row replaced, ended, added; a source added; a source reworded | asked again; again, with the reason; again; nothing; again |
| `none`, then data, then the data ended | asked again each time |
| words to a replaced stop | refused, the new number named |
| comparison, night, `without` | carried in the same call, no print (`without` by reading `carriedRow`) |
| each ask of section 7 | red with its text, then green the way the text names, after F3 and F4 |
| `none` beside values in targets, delivery | passed by; the values are still asked |
| last result: chain, latest corrected both ways, ended | F2; counts; open again |
| delivery: folder, empty folder, outside, `a.md:12` | yes; no; yes when there; the file |
| `StepOf`: question open, parked, after the gate, dead end, end | the step; the step (a row written then reopens the stop); refused with `next`; `retry` or `stop`; ended |
| record unread | an error in both nodes |

## Spot-checks and probes

- Control green and `git status --porcelain` empty before and after each mutant; runner `mutate_once.py --root <clone>`. `stop.go`, `now.ID != id` dropped: survived. `story_gate.go`, `named` by the written id: survived. `askFilled` without the checker: survived. The cap of three is used, so the new rows are not mutated again.
- With the patch, in a clean clone: `./tools/record` ok; `./tools/free` over the stop, ask, said, gate and answer tests ok (47 s). `fmt`, `vet`, `cognitive`, `staticcheck`, `errcheck`, `clone`: 0 findings.
- The whole of `./tools/free`: one run, ok (162 s), with `record` and `rows` ok. It had the patch before `openStop` was split for F1; after the split only the tests of the line above were run.
- Eight files besides `ask.go` read questions; none reads a stop's text or option wrongly (grep of `questionsOf(` and `.Replies`; control: it finds `changes.go:77`).
- Neither branch has a pull request, so no CI run has judged them; go-crap was not run. The builders' `similar:` and `friction:` lines were not given, so not checked.

## Trail

Read whole: both diffs, seams, `forge/TESTING.md`, `record/{story,edit,fields}.go`, `ask.go`, `run.go`, the last review. In part: parts A, B, C, factory/RULES.md 1 to 60, `gates.go`, `free_stages.go`, `state.go`, `brief.go`. The probe file is kept as `zz_probe_test.go.txt` beside the patches.
