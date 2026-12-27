# Code review: free request, the open defects (t-11182JHC, of t-11169JHC)

Diff `main...7e676f79`. Verdict: **blocker**, 7 findings block, one fix round. failure_class: capability for F1; spec for F2 to F7 (their requirements reached the builder after it had started). Paths are under `factory/tools/free/`.

A ready patch for every code fix is at `C:/Users/i_mas/AppData/Local/Temp/claude/s/236103067267/scratchpad/t-11182JHC-1/fix.diff` (sha256 f8fecd2a..., 175 lines in, 70 out, applies to 7e676f79). It holds no tests. The whole package ran on it with one red, `TestBanRefusalsAndKeepClosed`, which asserts the sentence F2 removes.

## The rows

rows 1, 3, 7, 8, 13, 14, 15: fit -- as the brief says; siblings of 3, 7 and 14 in F7, F10, F6
row 2: fit_with_fixes -- the journal ends, but before the size check (F3)
row 4: fit_with_fixes -- nothing opens; the print (F2) and `status` (F9) are untrue
row 5: blocker -- three states have no true door (F3)
row 6: fit -- no line on the `answer` route, as confirmed; the pages do not say so (F8)
row 9: blocker -- her last `deny` is refused and the place stays open (F1)
row 10: fit_with_fixes -- the predicate is the wait's own question, as asked; the third way is missing (F2)
row 11: blocker -- the end print loses the rest (F4); unknown stage word (F5)
row 12: fit -- places are unique, and the savers run once in a request

| later requirement | holds? |
|---|---|
| A1 order | no: F3 |
| A2 reserve | in part: `stopped` uses it, `done` does not, no room kept for the note: F3 |
| A3 unknown stage word | no: F5 |
| A4 failed start | no: F6 |
| A5 `executor_pages` | no: F7 |
| table, row 4 (F1) | no: F2 |
| table, row 9 (F2) | no: F1 |
| table, row 10 (F3) | predicate and mixed wait yes, `--choice without` no: F2 |
| table, row 11 (F4) | `stop` works; print and cause alone no: F4 |
| table, row 5 (F5, F6) | file's own bytes yes; the rest no: F3 |
| table, row 6 (F8, F9) | code yes, pages no: F8 |

The builder's two additions:

- **A stop at the list with an unreadable question ends without the savers: fit.** `owners` could not read the answers either, and `stop` must work. The page should say it (F8).
- **The print of an ended request goes on after a read error: not what the code does.** It prints the error and returns (F4).

## Findings

**F1, blocks. `ask.go:537` openPlace.** It looks for any row with this option, not for the last row of the question. With each answer write failing, `deny`, `allow`, `deny` gives "their later answer for src/** stands (allow ...)", and `src/b.go` is open (probe: `openPlace` called three times, as `said` calls it before a write that fails; no write was made to fail). The old code added the row and closed it, so this is a regression.
Fix: take the last row of this task and question. Another option or none: add. The same `deny`: add unless it is the log's last row. The same `allow`: as now. An unreadable log is refused with `.light-factory/opened.jsonl`, the cause and both ways on.
Test: in `TestBanRefusalsAndKeepClosed`, deny-allow-deny ends closed, allow-deny-allow ends open.

**F2, blocks. `ask.go:604` wordsNote.** On an ended request it prints "the next request asks again", untrue as the Architect's table says; a changes question prints nothing of its files.
Fix: the function takes the state word. Ended, permission: "nothing was opened or closed by these words; the answers that hold now: factory free status --task <id>; an allow is taken back by deleting its lines in .light-factory/opened.jsonl". Ended, changes: "the changed files stay as they are". Waiting, changes, words only: the note ends "; if they choose none: factory free resume --task <id> --choice without".
Test: the ended loop of `TestBanRefusalsAndKeepClosed` (replace its asserted sentence); the note in `TestExitQuestionKeepAndUndo`.

**F3, blocks. `state.go:129` writeRow, `:198` claimRows; `run.go:677` writeDeadEnd; `free.go:423` endRequest, `:343` closeList.** Probes:

- a comparison stop that does not fit: refused, and the journal is already ended (A1);
- a person's stop with 300 bytes left: the same, and the refusal names the command just refused;
- `stop` at the list with 4,196 bytes left: refused, naming itself, without end;
- a `done` row with 3,000 bytes left: refused, so finished work can only be stopped;
- a `gate` row's refusal does not name the file to correct.

Fix: `pre` only judges. For `stopped`, `claimRows` calls a new `writeStop`: room for the row plus 1024, then `goOn`, `closeEnded`, then note and row in one write; a note with no room goes to stderr. `done` may use the reserve. The ways on follow the last row's kind. `closeList` on the size refusal ends by `answerAt` with `stop`.
Tests: `TestRowsFileFullKeepsItsDoor`, filled until an ordinary row is refused, then `stop`; a stop refused for size leaves `journal.Ended` false; `stop` at a full list ends `stopped`.

**F4, blocks. `state.go:297` view, `:346` endedAnyway; `changes.go:110` exitChanges; `ask.go:82` readQuestion.** `stop` over an empty question file prints the state and the error, then nothing: the answer, debts, record path and changed files are lost, and the ended request is told to stop itself (probe).
Fix: the error keeps cause and ways on apart; an ended request prints "the questions are not shown: <cause>" and goes on; `exitChanges` lists every change when an ended request's questions cannot be read.
Test: the damaged-question world of `TestOpenListLaterAndClose` also wants `answer: out/answer.md` and `record:`, and no `--choice stop`.

**F5, blocks (A3). `ask.go:60` questionsOf.** An open question of stage `free_finals`: `status` says "recorded ... else: factory free next", and `next` asks the list anew as another question (probe).
Fix: an open question of a request that has not ended, whose stage the table does not hold, is the error of row 11 and names the table's stages. Answered, carried and ended ones read as today; `AnswerOf` passes no rows and is not touched.
Test: one more value in the torn-file loop of `TestAskAndSaidRefusals`, and one answered question with an unknown stage that still reads.

**F6, blocks (A4). `free.go:159` startRecord.** With one craft page missing, two starts leave two open journal lines (probe).
Fix: `Open`, the baseline and the start row go into `openRecord`; its failure closes the entry with `journal.PathEnd(s, "", "", req.ID)`, the errors joined.
Test: `TestStartRefusalsAndItsDoor`, a package with a page removed and a real `Session`; `journal.Ended` is true.

**F7, blocks (A5). `gates.go:192` readPlan.** `executor_pages` keeps `[forms forms]` (probe). Fix: through `groupPages`. Test: `TestReadPlanRepeatedPage` holds the repeat in both lists.

**F8, before merge. The pages (`knowledge.md:112`; `free-request.md:88, 93, 95, 118, 122`).** Sentences the fixes make false, with their new text:

- `factory/docs/knowledge.md`, "When a request with a plan ends and the project has rows, the program prints ...": "When the first step after the plan is handed out and the project has rows, the program notes how many of them that step was given. `factory free status` and the last print show it: `knowledge handed: <n> of <m> rows`, where `<m>` counts the rows of every scope at that moment. A request that ends with the plan's own answer prints no such line."
- `factory/docs/free-request.md`, before the gate table, "that fields are there and that what they name exists": "that fields are there, that what they name exists, and that a file named as evidence, answer or defect can be opened".
- T2, "each done item names evidence files that exist in the project": "each done item names evidence files that exist in the project and can be opened".
- T4, "the answer file exists (or the answer is the final message); each defect names an existing file": "the answer file exists and can be opened (or the answer is the final message); each defect names an existing file that can be opened".
- "Closing the list with `stop` ends the request with what was done kept", add after that paragraph: "If the plan or a question file cannot be read, or the request's log is full, `stop` still ends the request, but the program then saves nothing to the project knowledge."
- **Permission**, "An `allow` holds for the matching files ...", add at the paragraph's end: "An answer given after the request has ended opens and closes nothing."

**F9, before merge. `ask.go:624` saidWrite.** After `allow` on an ended request, `status` prints "reply used: option: allow", though it opened nothing (probe). Fix: on an ended request the permission word is kept as plain words; `status` then says "their words, not taken in". Test: a `status` line in the same ended loop.

**F10, before merge. `gates.go:531` fileFault.** `isFile` accepts a named pipe, and `os.Open` on one waits for a writer, so `next` would hang where the old code passed it (by reading; not run on Windows). Fix: only a regular file opens. Test: none owed here; a pipe row skipped on Windows if the budget allows.

**F11, before merge. Three mutants survive (probe line).** Rows owed: the reserve (F3's first test); page 1 said again quoting page 2's heading after page 2 has its reply is refused (`TestNextPagesAndSaid`); after words only on question 4 and `keep` on a later one, `status` says "answers in; continue" (`TestExitQuestionKeepAndUndo`).

**F12, before merge. The commits name no AR-n.** The diff touches AR-9 (a refusal's door), AR-25 (every state has a move), AR-28 (unreadable is never empty). Name them in the fix commit.

## Standing lines

Fit to the spec (Q1): blocker -- F1 to F7.
Silent points (Q2): fit_with_fixes -- F1; refusing an old `allow` is the safe way and names its door.
Seams (Q3): fit -- additive; `Open` keeps its size check for its other callers.
Tests (Q5): fit_with_fixes -- the six are red on dcb4e5b526bb for their own reason; F11. Expected values come from the brief. No duplicate row found. 163 added test lines against 287 of code (the builder's count).
DUPLICATION AND CONSISTENCY (Q6): fit -- none found: walked every caller of `appendRow`, `claimRows`, `closeEnded`, `isFile`, `Checks[`; `local.RegularFile` reads the whole file and refuses links, so `fileFault` is no copy of it.
CODE QUALITY (Q7): fit_with_fixes -- not needed of the 287: `endedAnyway` (9 lines, F4) and the repeat test in `writeSaid` (`slices.Contains(blocks, b)`, dead since row 3). The rest serves a row. The patch adds about 105 net lines, so the branch passes 340 and the audit falls due.
Hygiene (Q8): fit -- LF as in the repository.
Ratchets (Q9): not judged -- the diff changes no ratchet file; `gh run list` shows no CI run and no pull request for the branch: open a draft one. `crap` is with the Lead.
Architecture (Q10): fit_with_fixes -- F3 puts the writer and the readers of `stages.jsonl` on one bound; F12.
VARIETY: blocker -- F1, F3, F5.
Judgment in code (Q11): fit -- shape and presence only.
One road (Q12): fit -- no language, project or case name in the diff.
Factory node answers: fit_with_fixes -- the brief carries no `project differs:`, `free agent:` or harness line; the Lead adds them. By reading, nothing here reads a harness name.
otherwise: blocker -- tried: opposite answers with failing writes (F1), a person who picks neither word (F2), a stop in a full record (F3), a torn question at a stop (F4), a stage word of no table (F5), a package with a page missing (F6), a pipe (F10), a plan cut under a page (door holds).
similar / friction: not checked -- the builder's report was not attached.
class completeness: axes walked: one road for one action, unreadable against absent, magnitude, repeat, ended against open; siblings found: F5, F6, F7, F9; none left.
replacement texts: F1 to F10 re-read; not re-read: none. Traced by run: both answer orders, an unreadable log, an ended `allow` and `keep`, a torn question with and without git, a full list, stops with 100, 300 and 700 bytes left, a stop inside the reserve, `gate` and `done` rows, a failed start, an unknown stage. Not run: the note sent to stderr, a pipe, an answered question of an unknown stage.
probe: 3 of 3 survived, by `mutate_once.py --root <scratch clone>`, control green each time, tree clean before and after:
- `state.go::writeRow`, `room = 0` to `room = rowSlack`, `TestRowsFileFullKeepsItsDoor`: survived
- `feed.go::quotedPage`, `got && i < page-1` to `got`, `TestNextPagesAndSaid`: survived
- `ask.go::wordsHeld`, `holds(...)` dropped, `TestExitQuestionKeepAndUndo`: survived

## Trail

- Read: the brief, the decisions, the cloud plan review, the whole diff, the touched files with their callers. In part: the two pages (grep, then the passages), marks 1 to 5 (fix, test and siblings lines), `factory/RULES.md`, the frame spec's AR lines. Not opened: the cloud spec.
- Red runs: tests of 40ff66f6 on an export of dcb4e5b526bb. Row 1 `TestNextPagesAndSaid`: `index out of range [1] with length 1` in `needSaid`. Row 2 `TestCeilingModes`: `comparison: ... false <nil>`. Row 3 `TestReadPlanRepeatedPage`: `[forms forms]`. Row 4 `TestBanRefusalsAndKeepClosed`: three ended rows. Row 5 `TestRowsFileFullKeepsItsDoor`: `a row past the bound: <nil>`. Row 6 `TestEndPrintAndSaversRunOnce`: `a record from before the counts`. The tests of 7e676f79 do not build there (`testpkg.Symlink`).
- State probes on 7e676f79: `ok factory/tools/free 16.594s`; `zz_probe_test.go.txt` beside the patch. They print and assert nothing.
- Patch: `go vet ./tools/free` clean; whole package 289.987s, the one red named above.
