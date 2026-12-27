# Plan review: fixes of the free request review (t-11165CXD)

Verdict on `forge/specs/20261227-free-request-review-fixes-spec.md`: **blocker**; failure_class: spec. F1 to F7 are due before the builders of Q, R and H start, F8 to F10 before merge; F11 does not block. Node G waits for the merge of F9 alone. Code paths are in `factory/tools/free/`; P1 to P8 are probe runs (Trail).

## Points

2.4: fit -- `readPlan` is the free road's one reader; no page number in flight shifts, because the old gate passed no such plan.
2.2: fit_with_fixes -- the predicate and its three callers are right; the red run cannot be made as root (F11), and a product page says "exist" (F9).
2.5: fit -- a dropped element can only ask more; `madeHere` is the one reader.
3.1: fit_with_fixes -- the bare word is read by no code as an option (`isOption`, `kept`, `wordsOnly`, `taken` all need the mark), but the new sentence is untrue for keep and undo (F1).
3.2: blocker -- a later `deny` is beaten and the place stays open (F2, P2).
3.3: fit_with_fixes -- one mixed wait prints nothing at all, and the way past a person who will not choose is lost (F3).
3.4: fit_with_fixes -- as written `resume --choice stop` still fails, and the cure lies outside the owns (F4, P1).
5.3: fit -- `Store.Append` is one temporary file and one rename, so all rows or none.
1.5: fit -- one road; `[before, note, stopped]` keeps the note next to its stop, which `dashboard/factory.go::kept` needs; the page and `arm.py` read kinds only; a cut between the end and the row heals at the next `next`.
4.3a: blocker -- three states with no true door, or a record nobody can read (F5, F6; P3, P4, P5).
5.5: fit -- a request with an end and no rows is listed by nothing (`entry.go::look`); a failing close is joined, not hidden.
1.4: fit -- `needSaid` runs before every other index of `Checks` on that road, and `writeSaid`'s refusal sends to a `next` that now names the door.
4.5: fit_with_fixes -- the field is right and no reader of `stage_start` rows meets it; two texts it makes untrue are not named (F8, F9).
4.2: fit -- the five places (`plan.json`, `work.json`, `checks/<k>.md`, `save.json`, `onboard.json`, each with its row number) are unique in a request and stable while the files stand. Limit: a row edited in its file between a cut and the rerun is not judged again.
node cut: fit_with_fixes -- G, Q and R share no file, H follows R in `state.go`, `run.go`, `free.go`; H lacks `changes.go` (F4), the pages lack an owner (F9).
E10: fit_with_fixes -- 4.3b, the marker and the repeated text are rightly dropped; 1.2 is not "already recorded" (F10).

## Findings and replacement texts

**F1 (3.1, blocks).** "A new request asks again" is false for a changes question: a new request's baseline holds the changed file as it stands, so its exit check shows nothing (P7: 0 files). For `deny`, and for an `allow` whose row was written before the stop (3.2's failed write), the sentence hides what stands. Replace "plus one sentence: ... a new request asks again" by:
> plus one sentence. A permission question: "nothing was opened or closed by them; the answers that hold now: factory free status --task <id>; an allow is taken back by deleting its lines in .light-factory/opened.jsonl". A changes question: "the changed files stay as they are".

**F2 (3.2, blocks).** Rule (2) compares with any row of the question. All answer writes failing (a read-only file, a full disk): `deny`, `allow`, `deny` leaves the rows deny, allow, and the file is open against her last word (P2). Also "refused" for an unreadable log names no door. Replace (2) and its two edges by:
> (2) The last row of this request and question in the log decides. It holds another option, or there is none: the row is added. It holds this `allow`: nothing is added. It holds this `deny`: nothing is added when it is the last row of the log, else it is added again, since it can only close. After a repeated `allow` that added nothing, rows after it with `deny` for this branch or every branch are named in one line, glob and option.
> Edges: on one question, deny, allow, deny with every write failing ends closed, and allow, deny, allow ends open; the log cannot be read or is over its bound: refused, nothing written, naming `.light-factory/opened.jsonl`, the cause and the ways on: mend that file and say it again, or, once the request waits, `factory free resume --task <id> --choice without`.

**F3 (3.3, blocks).** The list and the changes question can stand in one wait (`TestListAndKeepUndoInOneStop`). When question 2 has words only and `said` answers question 1, `wordsNote` is silent for 1 and the continue line is withheld: no output. `listNext` also ends in "factory free next" and is not named. An older changes question of the same stage stays `wordsOnly()` for ever, so a predicate by stage would withhold the line after a `keep`. Replace the decision (both halves) by:
> Predicate: the last state row is `waiting`, its `open` names question n, and n is a changes question with `wordsOnly()`. While it holds, `said` (whichever question it answered) and `status` print, in place of the continue line and of `listNext`, `wordsNote`'s line for question n, once, ending "; if they choose none: factory free resume --task <id> --choice without". `said` prints "recorded" before it, and "still open: <n>" when others are open.

`without` does end such a request as `done` (P8).

**F4 (3.4 and H's owns, blocks).** `view` ends with `changesNote`, whose `changes.go::exitChanges` calls `questionsOf` and returns the same error. With `view` patched as the spec says, `stop` still exits with that error (P1). The error also tells the reader of an ended request to stop it. Add to node H the owns `changes.go` and `changes_test.go`, and replace "and goes on with the rest" by:
> and goes on with the rest: for an ended request whose questions cannot be read, `changesNote` lists every change as if nobody had kept one (unsure is shown). The error of node Q holds its cause and its ways on apart: a request not ended prints both, an ended one the cause alone.

**F5 (4.3a, blocks): the bound itself.** (a) A `stopped` row of `deadEnd` may fill the reserve, and the note then passes the bound: file 1,048,657 of 1,048,576 bytes, `status` refused (P5). (b) JSON of the rows is not the file: blank lines or spacing of a file edited by hand are not counted. Replace "Size is the JSON of the rows, one measure with `wordsFit`" and the note's sentence by:
> Size is the file's own bytes, read under the same lock, plus the new lines as they will be written, plus one. `wordsFit` keeps its measure. A `stopped` claim must leave 1024 bytes for the note of `closeEnded`; a note that would still pass the bound is not written and goes to stderr, as `goOn`'s failure does; the `stopped` row is written. A `done` row may use the whole reserve.

**F6 (4.3a, blocks): the doors.** (a) The person's `stop` at the list becomes `without` rows (`closeList`), which are ordinary: in a full record it is refused and told to run the command just refused, without end (P3). (b) When the `gate` row fits and the `dead_end` row does not, correcting `plan.json` and running `next` gives the same refusal each time: the text comes from the `gate` row (P4). (c) A record an older package filled to its last bytes refuses the stop itself. Replace "and the ways on: ..." by:
> and the ways on. A `gate_return` or `gate` row: correct the step's file that names many problems and run `factory free next`, or `factory free resume --task <id> --choice stop`. Any other row: the stop alone. The person's own stop refused: move the request's folder aside. `closeList`, when its claim is refused for size, ends the request by `answerAt` with `stop`, as with an unreadable plan (node R).
> Edges: a stop at the list with 4,196 bytes left ends as `stopped`; a `gate` row that fits with a `dead_end` that does not: the refusal names the stop alone, and it ends the request.

**F7 (otherwise, blocks with F2 to F6).** The closing line "named at each point" leaves out the cases above. Replace it by:
> otherwise: an older record, a journal that refuses, a file that does not open, a log that does not read, a person who chooses none of the offered words, a full record at each kind of row: each has its door at its point.

**F8 (4.5, before merge).** N4b (`20261216-free-stages-plan-amend.md`) asks for the line in every print after T1. The `answer` route runs the planner alone (`free-stages.yaml`), so its healthy end print loses the line, and `m` now counts rows of every scope, not the project's alone. Add to 4.5:
> This changes N4b: a request that ends on the `answer` route prints no count, as no brief was made after its plan; and m counts live rows of every scope.

and to "What holds for every point", after "named here": "and the count line of 4.5".

**F9 (pages, before merge).** This branch is behind `origin/main`, which has `factory/docs/`. `knowledge.md` says "When a request with a plan ends and the project has rows, the program prints `knowledge handed: ...`"; `free-request.md` says T2's evidence files "exist in the project". Both become untrue, so "nowhere outside the package" misses readers inside it. Add under Nodes:
> `origin/main` is merged before G, Q and R start. Node H also owns `factory/docs/knowledge.md` and `factory/docs/free-request.md`: the count is printed when a brief after the plan was given rows to choose from; T2's evidence files exist in the project and open.

**F10 (E10, before merge).** Marks 1.2 (and 4.1, the same) is real; its part a (a return cut before `collect.Return`) was "not known", and no work-list row holds any part: greps for `giveBack`, `doubtOnce`, `collect.Return` give none (control: `L-675GFU` is found). Replace "The six findings already recorded" by:
> 1.1, 2.1, 3.5, 4.4: accepted where the marks cite; 5.1: L-675GFU. 1.2 with 4.1: <the id of the record the Lead opens>, `collect.go::create` takes a name made of the request id and the gate or attempt, so a repeat meets its own file.

**F11 (2.2, not blocking).** This machine runs as root, so the mode 000 test skips and shows no red. Add to its Test line:
> its red and green runs are made by an ordinary user (`go test -c`, then the binary under `setpriv`); a named pipe is a second row, red as root too, skipped where the system has none.

## Standing lines

Architecture (Q10): fit_with_fixes -- F5 puts the writer of `stages.jsonl` and its reader (`journal.StageRows`) on one bound; the spec names no AR-n, the commits should.
VARIETY: blocker -- F2, F3, F6.
otherwise: blocker -- tried: repeated opposite options (F2), a person who picks neither word (F3), a stop in a full record (F6), a torn question at a stop (F4), a plan that lost a group (door holds), a pipe as evidence (refused in today's words).
One road (Q12): fit -- no language, project or case name reaches the shared code.
Factory node answers: fit_with_fixes -- `project differs:` and `free agent:` stand; no harness answer. Add: "harness: nothing here reads a harness name; the savers act the same on one no file names".
DUPLICATION AND CONSISTENCY (Q6): fit -- `local.RegularFile` refuses links and reads the file whole, so `opens` is no second copy; 5.5 and 1.4 each make one function of two checks.
Seams (Q3): fit_with_fixes -- F4. Another session's branch `w/t-11169JHC` is said to hold code for the same records (Lead decisions file, 51733aba): one side must stop before any builder starts.
Tests (Q5): fit -- no `test:` table; planned about 285 code lines, so at most 285 test lines for the branch (none added yet); the edges fit as table rows.
Premises: fit -- re-run: the gate-list growth of 4.3a (P4) and the words-only prints of 3.3 (P8), both as the marks say.
base 05022d0d is origin/main: no (`b94ef4f4`; it changes no file of `factory/tools`).
class completeness: axis 1 (one road for one action) walked: all callers of `appendRow`, `claimRows`, `closeEnded`, `questionsOf`, `isFile`, `opened.Add`, `Checks[`; unfixed siblings found: `changes.go::exitChanges` (F4), `free.go::closeList` (F6), `factory/docs` (F9).
replacement texts: F1 to F11 and the harness line re-read; not re-read: none. F2 traced on deny-allow-deny, allow-deny-allow, and allow with another question's deny between; F5 and F6 on the P3, P4 and P5 states; none was run as code.
probe: none -- a plan gate, no new behaviour; the state probes are in the Trail.

## Trail

- Read whole: the spec, marks 1 to 5, `ask.go`, `answers.go`, `state.go`, `run.go`, `save.go`, `next.go`, `feed.go`, `free.go`, `record.go`, `opened.go`. In part: the package's other files, `journal.go`, `store.go`, `knowledge.go`, the two dashboard files, `arm.py`, `factory/RULES.md`, the amendment (N4b), `forge/siblings.md`, `factory/docs` on `origin/main` (grep). `forge/FACTORY.md`: section 7 alone, no conflict with 3.1, 4.2 or 4.5.
- Scratch export of 2af60e8e: `/tmp/claude-0/s/256037059431/scratchpad/t-11165CXD-1`, with 5.3, 1.5 and 4.3a written there as the spec words them and `view` patched as 3.4 says. `go test ./tools/free/ -run '^TestZZ' -count=1 -v -timeout 4m`: `ok factory/tools/free 1.809s` (`out2.txt`). The probes print and assert nothing:
  - P1 `ERR free: ... questions/1.json is not a JSON object`, after a print that went on.
  - P2 `deny, allow, deny: src/b.go open = true`.
  - P3 record 1,044,379 bytes, waiting at its list: `stop` refused twice, naming `stop`.
  - P4 4,500 unknown pages: 315,556 bytes, then 630,706 with the `gate` row; `dead_end` (622,060) refused; plan corrected, `next` twice: the same refusal; `stop` ends it.
  - P5 file 1,048,657 bytes; `status`: "is larger than 1 MiB".
  - P7 a new request's exit check over a file changed before it: 0.
  - P8 words only, `without`, `next`: `done`.
- P2 runs the spec's rule as a small function over `opened.Add`, `Read` and `Allowed`, not through `said`. P6 was dropped. Not run: the package's own tests, any test as an ordinary user.
