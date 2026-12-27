# Spec: fixes of the other-vendor review of the free request package (L-689YTF, L-691YTF)

Written by the Lead from the marks `forge/specs/reviews/20261227-free-request-other-vendor-marks-1.md` to `-marks-5.md`
(a point below is named `<part>.<finding>` as there). Only points marked real and not already recorded are here. Where an
older spec speaks, it is named; every other decision is new and is written here: this file is its home. All paths without
a folder are in `factory/tools/free/`.

What holds for every point: a step is refused with a door, never by a panic and never silently; a repeat of a cut step
writes nothing twice; the person's words are never lost; no point changes what a healthy request prints or writes, but
for the new row fields named here and the count line of 4.5. A record written before this change is read as before (a package may be updated between
two launches of one request). A read verb (`free status`) still writes nothing.

## The points, by node

### G: the gates (`gates.go`)

**2.4, blocking: a page named twice by one checker.** Today `checkerProblems` says "page X is given to two checkers" when one
checker names X twice, which is false and sends the planner to look for a second checker. Decision: `readPlan` keeps each
page of one checker once, first place kept, and each page of `executor_pages` once (`brief.go::executor` hands the text of
every entry, so a repeat hands one text twice). Harmless input is repaired, not returned.
Edges: `["a","a"]` reads as `["a"]`, no problem, one page fed; `["a","b","a"]` as `["a","b"]`; one page with two checkers is
still refused with today's words; a non-string element keeps today's placeholder and today's problem; a list of one
repeated unknown page gives its problem once.

**2.2: evidence that is there and cannot be opened.** `isFile` asks for the file's name only, so evidence nobody can read passes
the gate. Decision: a second predicate `opens` (inside the project, a regular file, opens for reading, closed at once) is
used by `evidenceFault`, the `answer` of `gateSave` and `defectProblems`. A path that is no regular file keeps today's
words ("is not a file here"); a regular file that does not open says "is a file here that cannot be opened" with the cause
by `local.Cause`, never an absolute path. The regular-file test comes before the open: opening a pipe would hang.
`isFile` stays as it is for `state.go::lastQuestions`, which asks whether a name exists.
Test: a file with mode 000, skipped by name when the file still opens (root; Windows); its red and green runs are made by an
ordinary user (`go test -c`, then the binary under `setpriv`); a named pipe is a second row, red as root too, skipped where the
system has none.

**2.5: outputs that are not text.** `readPlan` keeps the placeholder "7 (not a string)" as an output place. Decision: only the
string elements of `outputs` are kept, silently: the field is a help that widens what is not asked about, so dropping an
element can only ask more. Edges: `[7]` gives no outputs; `["docs", 7]` gives `docs`; not a list gives none, as today.

### Q: the questions and the answers (`ask.go`, `feed.go::writeReply`)

**3.1, blocking: an allow after the request ended.** `said --option allow` on a request that is `done` or `stopped` appends to
`.light-factory/opened.jsonl`, so it opens files for later requests, while the print says "your words are kept; this request
has ended". Decision: on an ended request (`journal.StateClosed` of the last state row) an offered option, by `--option` or as
a bare word by `--file`, is kept as their words and acted on by nothing: no `opened.Add`, and the answer file gets the word
itself (`allow`), not `option: allow`, which every print reads as an option code acted on. The print is today's line for an
ended request, plus one sentence. A permission question: "nothing was opened or closed by them; the answers that hold now:
factory free status --task <id>; an allow is taken back by deleting its lines in .light-factory/opened.jsonl". A changes
question: "the changed files stay as they are". `wordsNote` is silent on an
ended request, because no `said --option` can settle anything there.
Edges: allow, deny, keep and undo alike; an option the question did not offer, or a second option after a first, is refused
as today; `dead_end` and a ceiling stop are not ends: the option acts there as today; a request that ends between the read
of its rows and the append of the option is not covered (they answered before the end; no lock is added).

**3.2: a repeated option after a failed write.** `opened.Add` runs before the answer is composed and checked, so a reply the
answer file cannot take (over the bound, unreadable) leaves the place opened and the question open, and the retry appends
a second row that beats a later answer. Decision: (1) the whole new answer file is composed and checked, size included,
before `opened.Add`; then the row, then the write. (2) The last row of this request and question in the log
decides. It holds another option, or there is none: the row is added. It holds this `allow`: nothing is added. It holds this
`deny`: nothing is added when it is the last row of the log, else it is added again, since it can only close. After a repeated
`allow` that added nothing, rows after it with `deny` for this branch or every branch are named in one line, glob and option.
Edges: the write fails after `Add`, the retry gives one row in all; on one question, deny, allow, deny with every write failing
ends closed, and allow, deny, allow ends open; between the tries another question of the same glob was answered `deny`: the
retry of `allow` adds nothing, `deny` stands, the print says it; their line was deleted by hand before the retry: it is added
again; the log cannot be read or is over its bound: refused, nothing written, naming `.light-factory/opened.jsonl`, the cause
and the ways on: mend that file and say it again, or, once the request waits, `factory free resume --task <id> --choice
without`. The
comment that calls a duplicate harmless is corrected.

**3.3: "continue" where nothing continues (the `said` half).** After words alone to a changes question (keep or undo), `said`
prints that words settle nothing and then "recorded; continue: factory free next", which asks the same question again.
Predicate: the last state row is `waiting`, its `open` names question n, and n is a changes question with `wordsOnly()`. While
it holds, `said` (whichever question it answered) and `status` print, in place of the continue line and of `listNext`,
`wordsNote`'s line for question n, once, ending "; if they choose none: factory free resume --task <id> --choice without".
`said` prints "recorded" before it, and "still open: <n>" when others are open. A permission question keeps its line: its words
go to the stage, which asks again. Edges: the list and the changes question in one wait, words on one and an answer to the
other, in both orders; an older changes question of the same stage, words only, that this wait does not name: the line stays.

**3.4: a question file that belongs to no stage (the reading half).** `{}` in `questions/<n>.json` reads as a question of no
stage, so the gate passes it and nobody is asked. Decision: a missing, empty or non-text `stage` is an error like broken
JSON. Both errors name the ways on: write the question into that file again as one JSON object with its `stage`, `blocks`
and `text`, or end the request with `factory free resume --task <id> --choice stop`; never "delete it" (numbers are
consecutive, so a deleted file hides the later ones). The error holds its cause and its ways on apart: a request not ended
prints both, an ended one the cause alone. A stage word the table does not hold is not refused: a package
update may have renamed a stage of a request in flight.

### R: the record and its ends (`state.go`, `run.go::deadEnd`, `free.go`, `record.go`)

**5.3: rows of one answer written one by one.** `claimRows` appends its rows in a loop, so a cut leaves "nobody is asked any
more" with no answer. Decision: `writeRow` takes one or more rows and appends them in one `Store.Append` (a temporary file
and a rename: all or none); `claimRows` passes all its rows at once, in today's order. Each row gets its `at`.

**1.5, blocking: a stop of comparison mode leaves the request open in the journal.** `deadEnd` writes `stopped` by `appendRow`,
so no `path_end` is written, unlike the person's stop. Decision: one road for every `stopped` row, `claimRows`, which itself
calls `closeEnded` for the kind `stopped` after its precondition holds and before it writes; its note stands just before the
`stopped` row, as today. `pre` returns only an error (`claim` and `claimRows` then differ by the kind alone);
`endRequest` keeps `goOn` in its precondition, before the end. `deadEnd` passes `mayWrite` as its precondition and keeps
the `ceiling` field. A `dead_end` row goes the old way: it waits for the person, the journal stays open.
Edges: a ceiling and a form failure in comparison mode, a form failure in night mode: one `path_end`, one note, one
`stopped`; a journal that refuses the end: a note, never a block; the stop refused by the precondition: no `path_end`.

**4.3a, blocking: a row that makes the record unreadable.** Every command reads `stages.jsonl` through a 1 MiB bound; a row with
many problems can pass it, and then no command works, `stop` included. Decision: `appendRow` and `claimRows` refuse rows
after which the record would pass the bound, before anything is written. Size is the file's own bytes, read
under the same lock, plus the new lines as they will be written, plus one. `wordsFit` keeps its measure. An ordinary row must leave `rowSlack` (4096 bytes) free; a row that ends the request (`journal.StateClosed` of
its kind) may use that reserve, so a full record can be stopped: a `stopped` claim must
leave 1024 bytes for the note of `closeEnded`, a `done` row may use the whole reserve. The refusal names the record's file, its size, the
row's size and the ways on. A `gate_return` or `gate` row: correct the step's file that names many problems and run `factory
free next`, or `factory free resume --task <id> --choice stop`. Any other row: the stop alone. The person's own stop refused:
move the request's folder aside. `closeList`, when its claim is refused for size, ends the request by `answerAt` with `stop`,
as with an unreadable plan (node R).
Order in `claimRows`: the precondition first (`wordsFit` keeps its own message), then the size, then `closeEnded`: a journal
is never ended for a row that is then refused. A note that would still pass the bound is not written and goes to stderr, as
`goOn`'s failure does; the `stopped` row is written.
Error direction: a row may be refused that would have fitted by less than the reserve; never a record nobody can read.
Edges: the record at the limit less one byte, at it and past it for an ordinary and for an ending row; a stop on a full
record ends it, and `status` then reads it; a stop at the list with 4,196 bytes left ends as `stopped`; a `gate` row that
fits with a `dead_end` that does not: the refusal names the stop alone, and it ends the request; a file with blank lines or
spacing added by hand is measured as it stands; a `stopped` row of `deadEnd` whose own reason is over the room: refused, and the
person's stop, whose row is short, still ends it; a record already over the bound (an older package wrote it) is not read,
as today.

**5.5: a refused start leaves an open request in the journal.** `Open` refuses a request text over the bound after `journal.Start`
wrote its line. Decision: the size check is one function, called by `startRecord` before `journal.Start` and by `Open`; and
when `Open`, the baseline or the start row fails after `journal.Start`, `startRecord` closes the entry with a `path_end`
of no file (`journal.PathEnd`, as `closeEnded`) and joins an error of that close to the first one.
Edges: text at the bound starts; one byte over: refused, no journal line; a folder that cannot be made: the request reads
as ended in the journal; a printed session (no session id) writes no end, as everywhere.

### H: the hand-out, the savers and the status (after Q and R are merged)

**1.4, blocking: a panic when the plan lost a page.** `needSaid` indexes the plan before it looks at the error. Decision: one
predicate of `Plan` says whether checker n has page p; `needSaid` and `writeSaid` use it. `needSaid` then refuses: checker n
page p, already handed, is no longer in `<record>/plan.json`, which changed after its check; the ways on are to put that
checker's pages back as they were and run `factory free next`, or to end the request by `--choice stop`.
Edges: the group removed, the page removed, all groups removed, page 0; an unreadable said file gives its own error; a
page renamed in place reads as a page with no reply, as today.

**4.5, blocking: "knowledge handed" is counted from the store of today.** After the savers end or add rows, `status` prints a
count no brief ever had. Decision: the count is kept when the brief is made. The `stage_start` row of a brief whose
knowledge slot selected rows (every role but the planner and the onboarding, a store that is read and not empty) carries
`knowledge: {"handed": n, "of": m}`: n the rows `Selected` showed, m every live row of the store then (`Index`'s second
result, so n is never over m when rows of a stand or an area are handed). `status` and the last print take the last row
that has the field. A step handed again after a cut carries its old row's field on, as `replies` does.
This changes N4b (`20261216-free-stages-plan-amend.md`): a request that ends on the `answer` route prints no count, as no brief
was made after its plan; and m counts live rows of every scope.
Edges: no such field (no brief after the plan, an empty store, a record of an older package): no count is printed, and
dropped ids, when there are any, are printed alone as `knowledge dropped: <ids>`; a row ended or added later changes
nothing; a store that cannot be read at the brief: no field.

**4.2: the savers run twice write their notes twice.** A step cut inside the savers runs them again; rows already kept come
back as "not written: the same text is a live row". Decision: `writeFact` puts the fact's `place` on its
`knowledge_written` or `knowledge_staled` row, as `reject` does, and `knowledge` skips a fact whose place already stands on
a `knowledge_written`, `knowledge_staled` or `knowledge_not_written` row of this request. A cut between the store's write
and its row still gives that one false note: the store and the rows are two files; accepted.
Edges: cut after the first of three rows: the rerun writes the other two; a refused row is not judged again; a refusal with
no place (the store cannot be read) does not stop the rerun; two lists' rows never share a place. The dashboard reads
`place` of `knowledge_not_written` rows alone and does not change.

**3.3: the `status` half.** `questionsView` prints "answers in; continue" for the same wait. Decision: node Q's predicate and
its line, as written there.

**3.4: the ends of a request whose questions cannot be read.** `resume --choice stop` must work there. Decision: `closeList` with
unreadable questions is a plain end, as it is with an unreadable plan; `view` of an ended request prints one line, the
questions cannot be read and the error, and goes on with the rest: for an ended request whose questions cannot be read,
`changesNote` lists every change as if nobody had kept one (unsure is shown). On a request that has not ended `status` still fails
with the error, which names the ways on (node Q).

## Dropped, and why
- 4.3 b (a cut between the journal's end and the `stopped` row): accepted earlier, "errs toward ended"
  (`20261219-free-request-quality-draft.md`, R2); a second `stop` ends it. 4.3 c is point 5.3 here.
- 4.2, the onboarding marker appended twice: no effect, its reader takes the last one.
- 3.3, "the question asked again has another text": the flow no longer leads to a repeat, so nothing is left to change.
- 1.1, 2.1, 3.5, 4.4: accepted where the marks cite; 5.1: L-675GFU. 1.2 with 4.1 had no record: L-699CXD now.
- Every finding marked false or taste: not touched.

## Nodes
| node | owns (besides the named tests) | tests in | estimate, code lines |
|---|---|---|---|
| G | `gates.go` | `gates_test.go` | 40 |
| Q | `ask.go`, `feed.go` | `ask_test.go`, `changes_test.go` | 75 |
| R | `state.go`, `run.go`, `free.go`, `record.go` | `state_test.go`, `run_test.go`, `free_test.go`, `record_test.go`, `ceiling_test.go` | 80 |
| H | `next.go`, `feed.go`, `save.go`, `brief.go`, `state.go`, `run.go`, `free.go`, `changes.go`, `factory/docs/knowledge.md`, `factory/docs/free-request.md` | `changes_test.go`, `next_test.go`, `save_test.go`, `brief_test.go`, `state_test.go`, `run_test.go`, `ask_test.go` | 90 |

G, Q and R run in parallel; H starts from the three merged, on a base that holds `origin/main`. The two pages: the
count is printed when a brief after the plan was given rows to choose from; T2's evidence files exist in the project and open.
1.4 is also the first defect of L-696ERL (`free next` panics after `plan.json` is rewritten). Each point has a test that fails on the old code, shown by a run
of that test with the fix taken out. Test lines stay at most the code lines of the branch (forge/TESTING.md item 5): rows
in the tables that stand, not new functions, where a table fits.

project differs: nothing here reads a project's form; paths are the record's own or the project's as the stage named them;
file modes differ by system and only the test skips. free agent: outside a flow an agent meets none of this code.
otherwise: an older record, a journal that refuses, a file that does not open, a log that does not read, a person who chooses
none of the offered words, a full record at each kind of row: each has its door at its point.
harness: nothing here reads a harness name; the savers act the same on one no file names.

Read as a plan by critic t-11165CXD (`reviews/20261227-free-request-review-fixes-plan-review.md`, blocker): F1 to F11 are
applied here.
