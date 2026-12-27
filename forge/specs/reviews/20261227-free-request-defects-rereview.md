# Re-review: free request, the fix round (t-11187JHC, of t-11169JHC)

Fix diff `7e676f79..162f9210`. Verdict: **fit_with_fixes**. F1 to F12 are closed. Five new findings, none blocks, all due before the merge. failure_class: none (no blocker); R1 and R2 come from texts the first review handed over, not from the builder.

A ready patch for R1 to R5, tests included: `C:/Users/i_mas/AppData/Local/Temp/claude/s/236103067267/scratchpad/t-11187JHC-1/fix.diff` (sha256 c0674cd2..., 25 lines in, 15 out, applies to 660acee8). Paths below are under `factory/tools/free/`.

## F1 to F12

F1: closed -- `ask.go::openPlace` takes the question's last row. Run: deny-allow-deny ends closed, allow-deny-allow ends open, the same word twice adds one row; an unreadable log is refused with its file, the cause and two ways on
F2: closed -- `ask.go::wordsNote`. Run: an ended permission, an ended changes question, a wait with words only; `resume --choice without` after words goes on and does not ask again
F3: closed -- `state.go::fitted`, `writeStop`. Run at the exact byte: an ordinary row, `done` and `stopped` each fit at their last byte and are refused one past it; a stop refused for size leaves the journal open; an unwritable journal still gives a `stopped` row with its note. The gate row's text is untrue: R2
F4: closed -- run: stop over a torn question prints the cause alone, answer, record, cost and the changed files
F5: closed -- run: `status`, `next` and `said` refuse the unknown stage and name the table's five; an answered question beside it can still be cited; `stop` works
F6: closed -- run by the builder's test. With no session id the journal line stays open, as at every other end (`journal.go::Ended` says so); not new
F7: closed -- `executor_pages` goes through `groupPages`
F8: closed as the first review worded it; one sentence of that wording is false: R1
F9: closed for a permission; its sibling is R3
F10: closed by reading -- only a regular file opens. Run: a folder, a missing file, `NUL`, a path outside are refused; a file of 3 MiB passes. A link was not run here (no privilege)
F11: closed -- three rows added; the builder's three mutants are killed
F12: closed -- the commit names AR-9, AR-25, AR-28

## Findings

**R1, before merge. `next.go:242` knowledgeCounts; `factory/docs/knowledge.md:112`.** The page says `<m>` "counts the rows of every scope". The code counts row lines of the index, which lists the project's rows and gives any other scope one line. Probe: 2 project rows and 2 rows of `stand:qa`, the plan names that scope: "2 of 2 rows", while 4 are live. With one project row named too it would print "3 of 2" (by reading). The sentence is the first review's; the cloud side's plan review (F8) also asks for every scope.
Fix: count the ids `knowledge.Index` returns, which are every live row. The page then holds, and the code is one line shorter.
Test: a `stand:qa` row in the second world of `TestEndPrintAndSaversRunOnce` gives "0 of 3 rows".

**R2, before merge. `state.go:167` fitted.** A `gate` row refused for size says the step's file "names too many problems", also when it names none. Probe: `stop` at the list with 4,426 or 4,486 bytes left. The list's rows fit, the gate row does not, and the person who said `stop` is told to correct a file and call `next`, which would be refused the same way. The second `stop` ends the request.
Fix: "when this step's file in <record> names many problems, correct it, then factory free next --task <id>; else end the request: ...". No code for that window of about 240 bytes: the stop named there works.

**R3, before merge. `ask.go:668` saidWrite.** The sibling of F9. `undo` said after the end is kept as `option: undo`, and `status` prints "reply used: option: undo" above a list that still holds the file (probe).
Fix: drop `&& q.Glob != ""`, so on an ended request every option is kept as plain words. `status` then says "their words, not taken in". A `keep` said before the end still reads as used (run); one said after the end no longer hides its file from the list (run).
Test: none owed; the permission row walks the same line.

**R4, before merge. `ask.go:88` torn, reached from `answers.go:22`.** This is the builder's own remark, and it is a defect. A knowledge row that cites a request which has ended, with a torn question, is told to end it with `--choice stop`; that command answers "the request has ended" (probe). On `main` this message named no door, so the branch brought it.
Fix: with no rows given, the cause stands alone. Only `AnswerOf` passes none, and `lookup` has already refused a request with no rows file.
Test: one check in the torn-question world of `TestOpenListLaterAndClose`.

**R5, before merge. `ask.go:579`; comments at `state.go:209` and `:215`.** The branch that writes a repeated `deny` over a later `allow` of another question has no row: its mutant survives. The two comments are stale: no precondition adds rows any more, and `before` rows are written only for a `resumed` claim.
Fix: "deny other deny" in the loop of `TestBanRefusalsAndKeepClosed`; both comments.

## Size (W-625LOQ)

391 nonblank added code lines, as the builder counts, against an estimate of 170; 227 of tests. 45 of the 391 are comments and 81 hold a brace alone. The estimate was made for the 15 rows, before A1 to A5 and F1 to F12.

I walked every added function and branch. Nothing can go without changing a decided requirement: each serves a row, an A-decision or an F-finding. Two places are held by a decision and not by a case of their own:

- `oversize` with its early call (`record.go:60`, `free.go:162`): 12 lines. Since F6 a failed start closes its journal line, so `Open`'s own check would be enough. The price is a closed line in the journal where row 14 of the brief and A4 want none.
- the note sent to stderr (`state.go:247` to `:250`, the `os` import): 5 lines. Its case is a note over 1,024 bytes; the notes in my runs were about 300 bytes, and I found no input that makes one. The Architect's table (row 5) asks for it.

My advice: keep both. 17 lines are no reason to reopen two decisions; that choice is the Lead's or the Architect's. No test row is a duplicate. The patch leaves 392 code and 239 test lines.

## Verdict lines

Fit to the spec (Q1): fit_with_fixes -- R1
Silent points (Q2): fit -- a repeated `deny` closes, the safe way
Seams (Q3): fit -- `AnswerOf` keeps its signature; `goOn` now also runs at the factory's own stop, and it writes nothing when the chat is already marked
Class completeness (Q4): fit_with_fixes -- R3, R4
Tests (Q5): fit_with_fixes -- R5; 227 test lines against 391; expected values come from the review and the Architect's table
DUPLICATION AND CONSISTENCY (Q6): fit -- none found: walked the callers of `questionsOf`, `appendRow`, `claimRows`, `fileFault`, `isFile`, `wordsNote`; one size check remains, `fitted`
CODE QUALITY (Q7): fit_with_fixes -- the comments of R5; no new function over 60 lines or 3 levels
Hygiene (Q8): fit -- LF, as `.gitattributes` asks
Ratchets (Q9): fit -- no ratchet file in the diff; CI of pull request 334 on 660acee8 is green, `all-green` included
Architecture (Q10): fit -- AR-9, AR-25, AR-28 named; writers and readers of `stages.jsonl` share one bound
VARIETY: fit -- an unknown stage word is refused with its ways on; an answered one still reads
Judgment in code (Q11): fit -- shape and presence only
One road (Q12): fit -- no language, project or case name
Factory node answers: not checked -- the brief's `project differs:`, `free agent:` and harness lines were the Lead's to add after the first review; the diff itself names no harness
otherwise: fit_with_fixes -- tried: a full record with nothing to correct (R2), `undo` after the end (R3), a citation of an ended request (R4), rows of another scope (R1), no session id, an unwritable journal
similar / friction: not checked -- the builder's report was not attached, only the dispatch's summary; its claims there hold, and its remark on `AnswerOf` is R4
class completeness: axes walked: ended against open for every reader of questions and permissions; every row that ends a request (`done`, the person's stop, the factory's stop); magnitude at the byte; every changed refusal against the two pages. Siblings found: R1, R3, R4; none left
replacement texts: R1 to R5 re-read; not re-read: none. Run on the patch: options after the end and a `keep` before it, a torn citation, a full gate row, an unknown stage, the byte limits, the new counts
probe: 2 of 3 killed, by `mutate_once.py --root <scratch clone>`, control green each time, tree clean before and after:
- `changes.go::exitChanges`, the ended branch off, `TestOpenListLaterAndClose`: killed
- `ask.go::openPlace`, the repeated `deny` branch dropped, `TestBanRefusalsAndKeepClosed`: survived (R5)
- `state.go::writeStop`, `noteSlack` to 0, `TestRowsFileFullKeepsItsDoor`: killed

## Trail

- Read: the first review, the decisions, the whole card diff, the touched functions with their callers, `answers.go`, `knowledge.Index` and `Selected`, `journal.PathEnd` and `GoOn`. In part: `factory/RULES.md`, `forge/TESTING.md` and the frame spec's AR lines (grep). The worktree was only read.
- State probes on 660acee8: `ok factory/tools/free 22.130s` and `36.008s`; output in `probe.txt` and `probe2.txt` beside the patch. They print and assert nothing.
- Patch: `go vet` clean, gofmt clean. Whole package `ok 314.840s`, before the edit of `run_test.go`; after it the five touched tests `ok 74.576s`.
- Two git commands on my scratch clones were refused by the `foreign_write` hook, which read them as the main checkout's; neither was needed, and nothing in the main checkout changed.
