# Free request: the open defects closed before the story is built (27.12.2026)

Part D of `forge/specs/20261227-story-road-seams.md`. Cards L-689YTF (six blocking), L-691YTF (eight not blocking) and L-675GFU (the same file). Every point was reread at its source by our critic with a probe; the marks files `forge/specs/reviews/20261227-free-request-other-vendor-marks-1.md` to `-5.md` hold the probe, the nearest test and the smallest fix. This brief is the Lead's choice among the fixes; where it differs from a mark, it stands. Paths are under `factory/tools/free/`.

The invariant of all of them: the person's last word holds, an unknown never becomes a pass, and every refusal names a door the refused party can take (`factory/RULES.md`, Refusals and doors; Continuity between stages).

| # | point (marks file, id) | what the code does after the fix |
|---|---|---|
| 1 | 1 F4, `next.go::needSaid`, `feed.go::saidPages` | A checker or a page the plan no longer holds is found by one bounds check before any indexing, shared with `writeSaid`. The refusal names the checker, the page number, the brief file in flight and what `plan.json` must hold again for the request to go on, and the other door, `factory free resume --choice stop` in the form the code uses today. No panic, no loop between `next` and `said`. |
| 2 | 1 F5, `run.go::deadEnd` | A request the factory stops by itself (comparison, night) is closed in the journal by the one ending path (`save.go::closeEnded`), in the order that path keeps (before the savers would run); the stop row keeps its ceiling fields. A failure of the journal is a note row, as there. |
| 3 | 2 F4, `gates.go::checkerProblems` | A page named twice in one checker's group is read once (the plan's reader drops the repeat); "given to two checkers" is said only of two checkers. |
| 4 | 3 F1, `ask.go::saidQuestion`, `wordsNote` | On an ended request a permission option opens nothing: the words are kept, no row goes to the permission log, the print says the place was not opened because the request has ended and that the next request asks again. The same for the bare word given by `--file`. `wordsNote` prints no command to give the option on an ended request. |
| 5 | 4 F3 a, `state.go::appendRow`, `claimRows` | A row that would take the rows file past the bound its readers hold is refused with the door to end the request; room for the ending rows is always kept, so `stop` and `status` work. The fix tried in the mark. |
| 6 | 4 F5, `state.go::handed` | Both counts of the knowledge line are written at the hand-out on the first `stage_start` row after the plan's gate and printed from there; a record without them prints no line. |
| 7 | 2 F2 | A helper that opens the file, used by `evidenceFault`, `gateSave` (the answer) and `defectProblems`; `isFile` stays as it is, `lastQuestions` needs it so. |
| 8 | 2 F5 | `readPlan` keeps only the string items of `outputs`. |
| 9 | 3 F2 | The answer's size is checked before the permission row is written, and an `allow` sent again never adds a row over a later answer for the same place: the later answer is named and stands. |
| 10 | 3 F3 | While a keep-or-undo question holds words and no option, neither `said` nor `status` says "answers in; continue"; the note ends with the way on. |
| 11 | 3 F4 | A question file with no `stage`, empty or cut short is an error that names the file and the way on (write the question into that file again, or stop); never "delete it". |
| 12 | 4 F2, `save.go` | Knowledge rows carry their place, and a second run of the savers skips a place that already has its row. |
| 13 | 5 F3, `state.go::claimRows` | All rows of one claim are written by one append. |
| 14 | 5 F5, `free.go::startRecord`, `record.go::Open` | The size check stands in a helper called before `journal.Start` too: a refused start leaves no line in the journal. |
| 15 | 5 F1, `feed.go::writeSaid` (L-675GFU) | A reply that holds the heading of a later page, or of a page with no reply yet, is refused with the words to change; an earlier page's heading is taken. |

Edges to hold: 5 and 13 both change how rows are written, so the size check judges the whole claim before any of it is written. 2 must not run the savers twice on a request ended by the person. 6: an older record in flight prints no line, never a wrong one. 1: a plan put back goes on with nothing lost.

Tests: extend the nearest test each mark names, one row a point where a row can show it; no new file unless none fits. Two points one row can show share it. The tests of 1, 2, 4 and 5 come first.

Estimate: 170 nonblank lines of code, not measured.

## Added after the builder's start (27.12.2026, 14:30Z)

The Architect's decisions `forge/specs/20261227-free-request-fixes-architect-decisions.md`, points A1 to A7, are part of this brief. They reached the builder after its first commits, so what its branch does not do yet goes into the fix round after the critic, not to the running builder. The critic judges the branch against both.

- A1 (row 2): the size check comes before the journal is ended, and a `dead_end` row leaves the journal open.
- A2 (row 5): the reserve is `rowSlack`; an ordinary row leaves it free, a row that ends the request may use it.
- A3 (row 11): an open question whose stage word the table does not hold is the same error with the same ways on; written last, and returned as `tests not written` when it does not fit.
- A4 (row 14): a start that fails after `journal.Start` closes its entry.
- A5 (row 3): a page repeated in `executor_pages` is kept once too.
- A6, an accepted residual (row 12): a cut between the store's write and its knowledge row leaves one false note at the next run. A later review reads it as known.
- A7, dropped knowingly: the second half of part 4 F3, the onboarding marker appended twice, "the question asked again has another text".
