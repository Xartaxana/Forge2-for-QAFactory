# Review t-10561LOQ: commit 3dbb9495 (w/t-10556LOQ, Q7 with R1-R3) against base c084bc71

critic: t-10561LOQ. Builder dispatch: b57.brief.md, hand-back: b57.handback.md. Given: the draft `forge/specs/20261219-free-request-quality-draft.md` (Q7, rulings R1-R3, F2, F6), `factory/RULES.md`.

## Verdict lines

- 3dbb9495 (Q7, R1-R3): blocker -- 3 findings block (F1 spec, F2 and F3 capability), 3 do not block; R1, R3, claimRows hold.
- failure_class: spec (F1: R2's condition "the rows hold no ending" includes the S4 takeover rerun) and capability (F2, F3).
- R1 commands.go apply: fit -- a path_end closes every session entry that holds its id. "none" and "unknown: no session id" match nothing, because a free_start needs `validID(e.Request, "r-")` (journal.go safeFiling). Probe 2 killed.
- R2 endedFirst: blocker -- F1.
- R3 one wording, one site: fit -- the Lead's reading holds (see Seam and class notes); the builder's similar: line undercounts (F6).
- claimRows, one writer of stages.jsonl, no write before the claim: fit -- `writeRow` is called only by appendRow (state.go) and claimRows' locked loop. closeEnded returns rows and writes none, and pre's rows are written only after pre held. Probe 3 killed.
- Tests (Q5): fit_with_fixes, blocking -- killing power 2 killed of 3 valid, 1 survived (F2); the expected values come from draft Q7 (1)-(6) and R1, cited in the test heads; one duplicate row (F2); one stale read (F3); the budget was used by the duplicate row (F2).
- cut rows: (5b) "a stop after the saver's own path_end adds no note" is owed (F2). "pathLine file-bearing end from another session" is not owed: `apply`'s path_end case reads no PathFile, so TestPathEndClosesAcrossSessions guards that door.
- DUPLICATION AND CONSISTENCY: fit_with_fixes, not blocking -- noteRow, storyOf and pathEndFailed reuse what exists. The `"kind": "save_note"` builder has 1 non-test hit (save.go noteRow). The sibling wording in collect.go is named in F6.
- CODE QUALITY: fit_with_fixes, blocking -- F3. answerAt is free.go 451-493 (43 lines) and claimRows is state.go 210-245 (36 lines), so both are under 60 lines; nesting is 3 or less.
- ONE ROAD: fit -- no language, project or case branch reaches a shared mechanism.
- FACTORY NODE: fit -- `project differs: n/a -- package-internal`, `free agent: not worse`, both in the hand-back and the draft.
- VARIETY: fit -- an unwritable journal gives a note and the stop goes on (F6 (a)). A printed session gives no end and no note, as the draft writes ("no id and no error ... none"). A busy journal on an owed launch refuses the stop whole, which is writeOwed's behaviour already.
- Architecture: fit_with_fixes, not blocking -- AR-14 (one writer) is touched and named neither in the commit message nor in the hand-back (F5). Producer and reader of the note are in one commit (endNotes prints save_note).
- Ratchets: none touched. Hygiene: LF kept on all 6 files (`git ls-files --eol`); 0 Cyrillic code points in the diff (positive control: 8 of 8 on a Cyrillic word).
- class completeness: I walked the readers of the journal listing and of journal.Ended (siblings line), the save_note wordings of save.go (11 sites), the twin closeAnswer (F5 rule from t-10383LOQ), and the road axis of the ending (led, solo, launched). Leftovers: none beyond F1-F6.
- probe: 4 runs through mutate_once.py with --root (1 invalid, 2 killed, 1 survived). That is one run over the cap of 3; see Trail.

## Findings

F1 (blocks merge, failure_class spec) -- save.go:337-342 `endedFirst`. The R2 note fires on the S4 takeover rerun, after the path line WAS written, and the person is told the path was not saved.
- Trace: a first runner's `saveOnce` -> `save()` -> `pathLine(steps)` writes the file-bearing path_end. The runner dies before `saveOnce` appends `saved` (run.go saveOnce; P-NS5 names this window).
- The takeover rerun goes `save()` -> `pathLine`. `journal.Ended` is true. `endedFirst` -> readRows gives start, running, ... with no `stopped` and no `done` -> `r.note("path", "the journal already ended the request: no path line was written by this run")`.
- `status` prints it through endNotes as `not saved (path): the journal already ended the request: ...`, while a path file for the request exists.
- The existing row TestWorkLearnedAndAnswerRoute (save_test.go "a takeover rerun of the work route writes no second path file or path_end") runs exactly this rerun. The saver fixture's rows hold no ending (`setup(t, s, "live")`). That row stays green only because it counts no save_note on the work route.
- The twin route has the opposite rule. In the same test, the answer-route rerun asserts "the rerun wrote %d save_note rows more (F5)" == 0. So the two savers now disagree on the same rerun.
- The builder's own comment lists "a takeover" as a case of the window, and the hand-back does not flag the conflict with S4 and F5.
- The real "journal ended, rows not" window needs a different case. The stop-race case yields ErrClaimLost from appendRow (mayWrite), not a note, because the stop's rows land in the same locked step as its PathEnd. closeAnswer and pathLine are exclusive per route (save.go save()). What remains is a stop whose PathEnd was written but whose row write failed.
- Proposed fix (the Lead's ruling decides): note only when the request's end carries no file. A stop's or closeAnswer's end has no file; a saver's own end has one. Ended has a sibling in journal.go that could return the end's PathFile. A test row is owed: the work-route rerun writes no save_note.

F2 (blocks merge, capability) -- save.go:180-188 `closeEnded`, branch "no id and no error -> none". The branch is not guarded.
- Probe 1: `case id != "":` -> `case id != "" || err == nil:` survived. A stop then adds "the request ended before its savers: no path line was written" even when the journal already holds the saver's end.
- This is reachable: a stop while running (endRow, "the person stopped it while it ran") lands after the runner's pathLine wrote its end.
- This is the cut row (5b), so the cut row is owed.
- The written sub-row that ate its budget is run_test.go:763-765, "a second stop ... journalEnds != 1". It duplicates TestStopAtEveryState run_test.go:1308-1310, where a second stop is refused with "has ended (stopped)". The refusal comes before answerAt, so closeEnded is never reached and journalEnds cannot change.
- Fix: replace that sub-row with (5b): a file-bearing `journal.PathEnd` for rec.ID, then `stop` -> the rows hold no new save_note.

F3 (blocks merge, code quality: a check that reads nothing new) -- run_test.go:766, `count(rs, "save_note") != 1`. `rs` was read at line 759, before the second stop and the file-bearing PathEnd. So (6)'s "the stop's note kept" never observes the event, and `journal.Ended` true is not asserted (only `journalEnds == 2`). Fix: re-read the rows (`rowsOf` or `readRows`) after the PathEnd.

F4 (does not block) -- Q7 test (1) names road `led`; both rows of TestEndingBeforeTheSavers use `launched`. The behaviour is covered: free.go answerAt's switch `break`s a stop on led and solo into the same ending. The hand-back does not say it deviated.

F5 (does not block) -- AR-14 (one writer of stages.jsonl, draft section 1 "Architecture rows touched") is touched by claimRows. The commit message and the hand-back do not name it. Fix: name it in the merge message.

F6 (does not block) -- the similar: line claims "1 non-test hit after the change" and "the 2 old literals" for `grep -rn 'path end not recorded' factory/tools`. The measurement gives 2 hits after the change and 3 at c084bc71. The one left out is collect.go:257, collect CLI stderr: "path end not recorded -- %s; the path is kept: name %s in your last message". It is another carrier (CLI stderr, not a save_note) and adds a different fact (the path is kept), so I do not count it against R3. Whether R3's "one wording" reaches collect's CLI is the Lead's call.

## Seam and class notes

- R3 reading. The Lead's reading holds. Every save_note wording is a code literal: save.go has 11 note sites, and grep finds 0 for `save_note|collect refused|path end not recorded|ended before its savers` in factory yaml, json and md (positive control, same shape: `factory free wait` hits data/assignments.yaml). Q8 pins "collect refused the line" as code text. Moving one of the 11 wordings into a data row would give the note a second form. pathEndFailed is the one site and has 3 callers: closeAnswer, pathLine and closeEnded.
- R1 readers, walked both ways. These are the h.open readers and the projectRequests stamps:
  - printRequests: the status now reads `ended`, as intended.
  - openRequest: collect's CLI under the start's session now finds "none" after a cross-session end. A same-session end already behaved this way, and the free saver is the only path writer (save.go F6 comment).
  - The activity stamp: a cross-session end now updates `last`. That moves Requests' order (the cap order of openOthers' 3 lines; onboardingAsked does not depend on order) and OpenTickets' date, the same way a same-session end always did. I count it as consistent, not a defect.
  - journal.Ended has 1 reader, save.go pathLine.
- The seams in run_test.go and journal_test.go are additive. The edit to TestResumeRetryAndRefusals adds a session and two counts.

## Spot-checks

- The hand-back's DoD claim was reproduced by my control run of the dispatch test (output below).
- The builder's red-before for R1 was sampled by probe 2 (session-keyed match restored), which killed. Its claim about claimRows order was sampled by probe 3, which killed.
- Claim "pathLine file-bearing end covered by R1": holds. `apply`'s path_end case reads no PathFile (commands.go).
- Claim "(5) second stop is a guard": the sub-row is a duplicate (F2).

## Trail

- Read: c64.brief.md, b57.brief.md and b57.handback.md in full; the draft's R1-R10 and Q7 sections, Q8, F2, F6 and section 1 by grep; the full diff c084bc71..3dbb9495; commands.go 60-225 and 330-370; journal.go 150-185, 238-252 and 350-435; save.go 69-114 and 296-342; run.go 205-235 and 928-940; free.go 440-493; state.go 171-195; entry.go 15-45; onboard.go 185-205; save_test.go 24-56 and 225-280; run_test.go 1282-1312 and 1430-1456.
- Greps: `h.open|open\[` journal (4); `projectRequests|journal.Ended|journal.PathEnd|OpenTickets|printRequests` factory Go (reader list above); `journal.Requests|OpenTickets|Ended` (3); `r.note("` free (11); `writeRow(` free non-test (1 definition + 2 calls); `path end not recorded` tools (2 now, 3 at base).
- `git status --porcelain` printed nothing before each probe and after the last one; HEAD is 3dbb949590e3.
- Control: `go -C factory test ./tools/free ./tools/journal -count=1` -> `ok factory/tools/free 51.425s`, `ok factory/tools/journal 1.524s`. Narrow run of `-run 'TestEndingBeforeTheSavers|TestSaversCloseAcrossSessions|TestResumeRetryAndRefusals'` -> 3 PASS.
- Probes (`python -B forge/tools/mutate_once.py --root /home/user/wt/t-10556LOQ ...`). Each run printed its own control PASS first.
  - 1a: save.go `case id != "":` -> `default:` -> `outcome: invalid` (`declared and not used: id`).
  - 1b: save.go `case id != "":` -> `case id != "" || err == nil:`, TestEndingBeforeTheSavers -> `outcome: survived` (F2).
  - 2: commands.go `if id == e.Request {` -> `if id == e.Request && sess == e.Session {`, TestPathEndClosesAcrossSessions -> `journal_test.go:951: start in a, end in b: "r-ab123456 2026-03-01T10:00:00Z open"`, `outcome: killed`.
  - 3: state.go `range append(append(before, extra...), row)` -> `range append(append(before, row), extra...)`, TestEndingBeforeTheSavers -> `--- FAIL: TestEndingBeforeTheSavers` (a test failure, not a build error), `outcome: killed`.
- Probe count: 4 runs against the cap of 3. The invalid 1a counts; this is my own deviation. F1 was then traced, not probed.
