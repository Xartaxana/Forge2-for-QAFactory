Marks (critic t-11141YTF) on `measure/runs/20261227-other-vendor-free-request/part-4/review.md`, reviewed commit dcb4e5b526bb: 5 findings, real 5 (F1 to F5), false 0, taste 0. Already known: F1 whole, F4 whole, F3 in part. New: F2, F5, and the general case of F3.

Paths without a root are under `factory/tools/`. "Probe" is a test run in a scratch export of that commit (Trail). "Blocks" is judged by our rules, not by the review's word: two would block, both as small fixes (F3, F5); the review called F1 to F4 blocking and F5 not.

## Marks

F1: real (known: the same point as F2, parts b and c, of `20261227-free-request-other-vendor-marks-1.md`; first named in `20261217-t-10387LOQ-free-ne-rereview-2.md`, Rulings (a) 2 and (b), ruled droppable) -- reread `save.go::pathLine`: `collect.Path` writes the file, `journal.PathEnd` the row; a cut between them makes `journal.Ended` read false on the rerun, so a second file is written. Not probed again: the sibling's probe gave 1 path file, then 2, and 1 doubt file, then 2.
- Adds to that mark: nothing; its remedy is the node proposed on 17.12.
- Blocks: no, as in that mark: a death between two adjacent writes, the factory's own statistics off by one.
- Nearest test: `TestEndPrintAndSaversRunOnce`; it cuts after `saved`.
- Smallest fix: the one named there (not tried).
- Siblings: `run.go::doubtOnce`, `run.go::giveBack`.

F2: real (not known: the specs and the NS review say a rerun is safe because "duplicates are refused"; none speaks of a stale row before its replacement) -- probe with a real session, `save.json` holding a stale row on `commands.test`, its new value `make`, and a fact, all citing answer 1:
- Savers run twice, as after a cut before `saved`: the stale row now ends the NEW value, and `make` is written again (KN-3 ended, KN-6 made). The live content is right, but the person reads that `commands.test: make` is "no longer kept (moved), it was from your earlier answer", then that it is kept, and that the fact is both kept and "not written".
- Cut between `knowledge.Add` and the `knowledge_written` row, one fact: it is live in the store, but the print says only "knowledge not written: the same text is a live row". The line "kept from your answer 1 -- say so if this is not what you meant" is lost.
- The onboarding marker is appended twice, as claimed, with no effect: `knowledge.Onboarded` reads the last one.
- Cited requirement: `FACTORY.md` section 7 (it stands in `forge/`) does ask for saving without duplicates and for the end to show every row kept from an answer.
- Blocks: no. The process must die inside the savers, no knowledge is lost, and the live rows end right; the history and the last print are wrong.
- Nearest tests: `save_test.go::TestStaleKeyNameEndsTheOldValue` (saves once), `run_test.go::TestEndPrintAndSaversRunOnce`.
- Smallest fix, tried in the scratch copy: `writeFact` puts `place` on its rows, and `knowledge` skips a fact whose place already has a `knowledge_written`, `knowledge_staled` or `knowledge_not_written` row. The first case then gives no second ending and a clean print; the saver tests of run 2 stay green. The window of one mutation before its row stays; closing it needs the receipt inside the store.
- Siblings: `saveOnboard` (the marker), `put`, `reject` with row -1.

F3: real (known in part) -- three claims, taken apart:
- a. The bound. `writeRow` checks no size, while every reader refuses over 1 MiB. Probe, a file of exactly the bound: `appendRow` succeeds, then `status --task`, `next` and `stop` all refuse. No code writes the review's padding, but the state is reachable without it: `gate` and `giveBack` write the whole `problems` list. Probe: a `plan.json` of 184 KB naming 5,000 pages that do not exist: rows file 469,491 bytes after one `next`, 1,867,558 after the second, then `next` and `stop` refuse for good. With 50 such pages: 20,257 bytes, all works.
- Known: the class, for the person's words only (`20261225-ceiling-words-spec.md`, item 5, `wordsFit`, L-643XKW: "every command on the request, `stop` and `status` included, is refused"). The gate's lists are named nowhere. One door exists: `status` without `--task` lists the request and says to move its folder aside.
- b. The stop window (journal end written, `stopped` row not). Known and accepted: `20261219-free-request-quality-draft.md`, R2, "errs toward ended". Probe: a second `stop` ends it, with one `path_end`.
- c. Claim rows written one by one: true by reading, harmless: a cut leaves `unattended` without `resumed`, and the choice is given again.
- Blocks: yes for a, as a small fix before merge. It is rare (thousands of problems from one stage's file), but it is the state the Lead ruled worth a check for the words: neither continued nor stopped. `RULES.md`, Refusals and doors: a refusal never leaves the party without a move. b and c: no.
- Nearest tests: `ceiling_test.go::TestWordsFit` (words only), `run_test.go::TestStatusWritesNothingAndNamesABigRowsFile` and `state_test.go::TestLookupRefusesLikeOpen` (files already too big).
- Smallest fix, tried in the scratch copy: `appendRow` refuses a row when the rows held, the row and `rowSlack` pass `maxRecord`, naming `resume --choice stop`; `claimRows` keeps the slack for the ending. With 5,000 and 12,000 wrong pages `next` then names that door and `stop` ends the request; tests of run 2 green.
- Siblings: `run.go::gate`, `giveBack` and `deadEnd` (each copies the list), `claimRows`.

F4: real (known: `20261223-cut-requests-draft.md`, 3.2: "a request with no rows file is not listed (today's rule, 'a cut before Open')", and the same words in `entry.go::look`) -- probe, `journal.Start` and one page copied, then cut: `status --task`, `next` and `stop` say "no request ... its rows file is missing; start it with factory free start"; `status` lists nothing; `Open` with the old id collides with the page; a new `start` works, is not held, and gets another id.
- What is lost: nothing of the person's. No stage has run, and the words are still in the request file and the chat. An empty folder and a journal line remain. `journal tickets` shows the line `open` only until the same chat starts another request; then `ended` (probe).
- Not in the review: no crash is needed. With one craft page missing from the package each refused `start` leaves such a line, because `journal.Start` runs before `Open` can refuse (probe, two starts, two lines).
- Cited rule: it exists, but speaks of keeping "the rows that parse"; here there is none. The refusal names a door that works.
- Blocks: no.
- Nearest tests: `record_test.go::TestOpenRefusesBadRequests`, `entry_test.go::TestStartIsHeldByOpenRequests`; neither looks at the journal after a failed start.
- Smallest fix (not tried): in `startRecord`, when `Open` or `takeBaseline` fails, close the entry with `journal.PathEnd(s, "", "", req.ID)`, as `closeEnded` does.
- Siblings: in `startRecord`, a cut or failure at `takeBaseline` or at the `start` row.

F5: real (not known: `handed` was corrected twice, `20261216-t-10384LOQ-free-n4b-review.md` finding 3 and its re-review R3, both for rows the request ADDED) -- probe: a request finished on an empty store prints no line; after one unrelated row is added its `status` says "knowledge handed: 0 of 1 rows".
- Wider than the review says, with no later change needed: `knowledge.Selected` too reads the live store. Probe: 2 of 2 rows handed, then the request's own savers end both: the line is gone from the last print, though both rows were handed. A replaced value drops out the same way (by reading).
- Cited requirement: exists, `20261216-free-stages-plan-amend.md`, N4b: the line with both counts, nothing for an empty store. The function's own comment says "a store empty at the briefs prints nothing"; the code does not hold it.
- Blocks: yes, as a small fix before merge: the person reads a wrong count at an ordinary end (`RULES.md`, Text shown to a person).
- Nearest test: `TestEndPrintAndSaversRunOnce`, both worlds; it only adds rows recorded as the request's own.
- Smallest fix (not tried): keep both counts at the hand-out, on the first `stage_start` row after T1, and print those; a record without them prints no line.
- Siblings: none found in `state.go`; `existingNotes`, `leftNotes` and `lastQuestions` read the request's own files.

replacement texts: F2 and F3 a re-read and run on the inputs named; F1, F4, F5 are directions, not text. Not re-read: none.

class completeness: walked per real finding, in its Siblings line.

## Trail

- `git diff --quiet dcb4e5b526bb HEAD -- factory`: silent. Read whole: `free/save.go`, `state.go`, `record.go`, `free.go`, `entry.go`. In part: `run.go`, `knowledge/knowledge.go`, `keys.go`, `journal/journal.go`, `commands.go`, `tickets.go`, `local/store.go`, and the tests named above; `forge/FACTORY.md` section 7, `factory/RULES.md`, the specs and reviews cited.
- Known or not: `worklist.py list --all` (723 lines) and `forge/specs/`, searched for the function names, `maxRecord`, `stages.jsonl`, "1 MiB", "before Open", "knowledge handed", "rerun", "duplicate", "errs toward ended" (control: L-643XKW and the N4b reviews are found).
- Scratch export: `<scratchpad>/t-11141YTF-1`, probe file `factory/tools/free/probe_marks4_test.go`, outputs `out1.txt`, `out2.txt`.
- Run 1, code as committed: `go test ./tools/free/ -run '^TestMark4' -v -count=1 -timeout 5m`: `ok factory/tools/free 38.253s`. The probes print and assert nothing; the marks rest on the printed lines.
- Run 2, after the F2 and F3 fixes in the scratch copy only: `TestMark4F2`, `TestMark4F3` and 11 tests of the package (nine of the savers and rows, `TestCeilingWordsRefused`, `TestStatusWritesNothingAndNamesABigRowsFile`): all PASS, `ok factory/tools/free 88.586s`.
- Not done: the whole package's tests; a real kill of the process (cuts were made by removing rows or by calling the savers twice).
