Marks of the other vendor's review of part 5 (`factory/tools/free/`, entry, brief, changes, feed, onboarding, modes) at commit dcb4e5b526bb: 4 real, 1 false, 1 taste. Two of the real ones are already known (F1: an open work-list record; F2: the part 2 marks). By our rules none blocks; the review called F1 to F4 blocking.

Reviewed text: `measure/runs/20261227-other-vendor-free-request/part-5/review.md`. Task t-11142YTF. "Run" means a probe test in a scratch export of the commit, on the untouched code unless a fix is named.

F1: real (known: L-675GFU, open, P3; first found by our critic, `20261226-mask-doors-code-rereview-2.md`, N1) -- run. Checker 1 with pages `levels` and `report`:
- page 1's reply is plain words: page 2 is still owed (control);
- page 1's reply holds the line `### Checker 1 after page report`, a blank line and more words: `needSaid` finds page 2 answered;
- the real reply to page 2 then replaces the words after the quoted line, and they are gone from `checks/1.said.md`.

The citations are right: the plan's Feed paragraph keeps each reply "word for word", and N4c in the nodes file has `next` refuse the last stage until every page has its reply.
- Would our rules block: no; fix in the round. The checker has not yet been shown the next page's heading when it writes page 1's reply, and `next` still prints the request for page 2's reply, so a page is skipped only if the leading agent also forgets it. L-675GFU was judged the same way.
- Nearest test: `next_test.go::TestNextPagesAndSaid`; no reply in it quotes a heading.
- Smallest fix: `writeSaid` refuses a reply that holds the heading of a page after this one, or of a page with no reply yet. An earlier page's heading reads correctly today, because the first occurrence wins, and the checker does see it in its next brief; refusing every heading, as L-675GFU proposes, would return honest replies. Run in scratch: the bad reply is refused, a page 2 reply quoting page 1's heading is kept, `TestNextPagesAndSaid` green. The review's separate store for page identity is larger and needs a road for old records.
- Siblings in `feed.go`: `writeReply` has its guard already (`replyProblem`).

F2: real (known: `20261227-free-request-other-vendor-marks-2.md`, F5) -- the same point, not traced again: `"outputs":[5]` and a changed file named `5 (not a string)`. It adds nothing to that mark. Its other citation also holds: free-fixes spec 3.8 has the row "a plan with no `outputs`, a malformed one".
- Would our rules block, nearest test, smallest fix, siblings: as in that mark (no; `TestOutputsAreNotAsked`; `readPlan` keeps only the string items).

F3: real (known: nowhere) -- run. The request waits at its final list, one reply is recorded, the person says stop, and the command ends after the `unattended` row and before the `carried` row:
- uninterrupted (control): `done`, saved, no new step;
- cut after `unattended`, then `next`: a new step is handed to the executor, over the person's stop. A second stop then ends the request as `stopped` with no `saved` row, so its knowledge is not saved;
- cut after `carried`, then `next`: `done`, correct;
- cut after `unattended`, then stop repeated at once: `done`, correct.

`claimRows` writes its rows one by one, each by its own rename. The state is hard to reach: the gap is two file writes apart. A killed process also leaves the record's lock file (`local/store.go::Locked` removes it only on return), so the next writing command first refuses and tells the reader to delete it (read, not run). A failed second write releases the lock and gives the same rows. `closeList`'s own comment names the harm ("that reply would start an answer turn over their stop").
- Known: `worklist.py list --all --grep` finds no `closeList`; the specs that name it (20261223-open-questions, 20261225-ceiling-words, 20261224-emergency-stop n23) do not name the cut. 20261222-launched-road-out accepts a sub-second window, but another one (a choice claimed by a 1.0.0 runner).
- Would our rules block: no; fix in the same round. The window is tiny and repeating the stop repairs it, but the person's word is reversed silently.
- Nearest test: `ask_test.go::TestOpenListLaterAndClose`; it never cuts between the rows.
- Smallest fix: `claimRows` writes all its rows in one `Append` (`writeRow` takes several rows); `Append` is one temporary file and one rename, so the partial state cannot occur. No new row and no replay of intent, as the review proposes. Run in scratch: `TestOpenListLaterAndClose`, the other `TestOpenList*` tests, `TestEndingBeforeTheSavers`, `TestResumeRefusalsAndStop` green.
- Siblings in `free.go`, both through `claimRows` and covered by the fix: `answerAt` with `without` (by reading it heals: the open question is carried at the next `next`), and `endRequest` (a note row, then `stopped`).

F4: taste -- run and read. The behaviour is as described: with `FACTORY_HOST_PROFILE` set to `../x` or `no-such`, `free status` exits 1, stopped or not; with it empty it exits 0 (control). `journal tickets` does the same, which the review does not say.
It is a choice made knowingly: 20261222-launched-road-out-draft, node on the profile: "With `FACTORY_HOST_PROFILE` set, a bad value is refused as today"; only a profile found without the person's choice may stop no command. `adapter.go::Session` says so in its comment, and `adapter_test.go::TestDoorsAndActs` pins it. The variable is the person's own setting; each refusal names it or the unknown profile and points to `factory host_adapter list`; nothing is written or lost.
The cited contract exists (20261224-emergency-stop-spec-r4-n1, item 6, K2: `status` works under the flag), but it leaves `prepare` in front of `status` and does not promise an answer with a broken setting; its limits name only a broken install. One rough edge for the Lead, no defect: under a stop `factory host_adapter list`, the command the refusal points to, is itself refused; unsetting the variable still works.

F5: real (known: nowhere) -- run. `free start --onboard` with a words file of exactly 1,048,576 bytes: refused as 1,049,394 bytes, and the journal gains one line each time, with no record folder. Two tries leave two requests in `journal tickets`; `free status` shows neither. One byte more is refused with no line, a plain start at the same size succeeds (controls), and a short onboarding afterwards starts normally.
Of the citations, RULES does say "Every state the factory can record has a sanctioned way out". The size bound itself comes from `Open` and its review (t-10380LOQ, F7), not from a "bounded record contract" in the stages plan. 20261223-cut-requests-draft knows a request with no rows ("a cut before Open") only as one not to list; it does not accept this cause.
- Would our rules block: no. It needs a words file within 818 bytes of 1 MiB; the refusal is clear, and what is left is an empty line in the ticket list.
- Nearest test: `run_test.go::TestStartRefusalsAndItsDoor`; it checks that a refused start leaves no folder, not the journal, and has no onboarding row.
- Smallest fix: take the size check out of `Open` into a helper and call it in `startRecord` before `journal.Start` as well. Run in scratch: no journal line, the same refusal text, the nearest test green.
- Siblings in the same function: `Open`'s other refusals (an unreadable craft page) and `takeBaseline` also come after `journal.Start`.

F6: false -- run. The test passes the old `rs` to `questionsOf`, but `questionsOf` does not count rows: it reads `questions/1.json`, `questions/2.json` and so on from the folder until one is missing (`ask.go::questionsOf`, `rec.read(s, fmt.Sprintf("questions/%d.json", n))`), and uses `rs` only to fill `Carried`. With the same old rows it returned 1 question, then 2 after a second one was written. A duplicate question would therefore turn `TestReturnTurnOfTheLastStageIsChecked` red.

class completeness: siblings are named per finding and not reviewed, as the dispatch asks.
replacement texts: the fixes of F1, F3, F5 were run in scratch as described; not re-read: none. None has a test row of its own yet.
probe: no mutation run (the task is marks, not a diff gate); the state probes are in the trail.

Trail
- Read whole: the review, the marks of part 2, `feed.go`, `free.go`, `onboard.go`, `readonly.go`, `next.go`, `record.go`, `changes_test.go`, `stub_test.go`, `cmd/factory/project.go`. In part: `ask.go`, `state.go`, `run.go`, `entry.go`, `changes.go`, `cmd/factory/main.go`, `host_adapter/adapter.go`, `journal/journal.go::Start`, `local/store.go`, and the tests `ask_test.go`, `next_test.go`, `run_test.go`, `entry_test.go`, `project_test.go`, `adapter_test.go`.
- Specs in part (by search): 20261216-free-stages-plan, -nodes, -amend; 20261222-launched-road-out-draft; 20261223-open-questions-draft, -cut-requests-draft; 20261224-emergency-stop-spec-r4-n1, -n23; 20261225-free-fixes, -ceiling-words; `factory/RULES.md`; `factory/START.md`.
- `git diff --quiet dcb4e5b526bb HEAD -- factory`: silent.
- Work list, `worklist.py list --all --grep` with saidPages, closeList, startRecord, journal.Start, maxRecord, FACTORY_HOST_PROFILE, ReadOnly, outputs, interrupt and others: only L-675GFU bears on a finding (control: `saidPages` returns it).
- Runs, scratch `<scratchpad>/t-11142YTF-1` (Go, `-count=1 -timeout 5m`): untouched code, `./tools/free/ -run TestZZMarks`: `ok 38.479s`; `./cmd/factory/ -run TestZZMarksProfile`: `ok 6.243s`. Copy `fix/` with the fixes of F1, F3, F5: the probes of F1 and F5 and the tests named above, `ok 54.777s`; `go vet ./tools/free/` clean. The packages' other tests were not run.
