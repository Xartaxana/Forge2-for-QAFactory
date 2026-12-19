# Re-review t-10565LOQ: fix diff 3dbb9495..fd8718f1 (w/t-10556LOQ) against F1-F5 of t-10561LOQ and ruling R2'

critic: t-10565LOQ. Dispatch: c69.brief.md. Builder hand-back: b68.handback.md. Scope: the fix diff only (5 files, +54 -4), judged against review `forge/specs/reviews/20261219-t-10556LOQ-ending-before-savers-review.md` F1-F5 and R2' at the top of `forge/specs/20261219-free-request-quality-draft.md`.

## Verdict lines

- fd8718f1 (fix round): fit_with_fixes -- F1-F5 are fixed and 0 findings block. Two notes do not block (N1, N2).
- F1 (R2'): fixed at journal.go 406-413 `EndedWithFile` and save.go 338-340 `endedFirst`. The work-route rerun row is save_test.go 251-256. Probe 2 killed it.
- F2: fixed at run_test.go 770-779, row (5b): a file-bearing PathEnd, then stop, gives 0 save_note. The duplicate second-stop sub-row is gone. Its behaviour is still checked at run_test.go:1319 (TestStopAtEveryState, "has ended (stopped)"). Probe 1, the mutant that survived last round, is now killed.
- F3: fixed at run_test.go 766. The rows are re-read with `readRows` after the file-bearing PathEnd. The line asserts `journal.Ended` true and save_note == 1. `journalEnds == 2` stays at line 763.
- F4: fixed in the hand-back. It now states that both rows run on `launched` and gives the reason (answerAt's switch sends a stop on led and solo into the same ending).
- F5: fixed in the commit message of fd8718f1: "Touches AR-14 (one writer of stages.jsonl) through claimRows".
- EndedWithFile, one reader beside Ended: fit. It goes through the same `read(s)` as `Ended` (journal.go:75), so there is no second parse path. No earlier exported reader of `PathFile` exists (grep below).
- Tests (Q5): fit. Killing power is 2 killed of 2 valid. Expected values cite R2' and F2 in the row heads. TestEndedWithFile has 4 rows in one table and one world per row, and no row duplicates another.
- No new logic beyond the fixes: fit. The only product change is +3 lines in endedFirst and +9 lines in journal.go.
- DUPLICATION AND CONSISTENCY: fit. Searched `PathFile` in non-test factory Go: 7 hits, and none is an exported reader. Searched `e.Kind == "path_end" && e.Request` in journal: 2 hits. EndedWithFile's predicate is `ended`'s predicate with one more field check. Widening `ended` instead would change PathEnd's and Ended's readers, so a separate predicate is the right choice.
- CODE QUALITY: fit_with_fixes, not blocking (N2). The new functions are 6 and 3 lines long, with nesting of 1 or less.
- ONE ROAD: fit. The diff adds no branch on a language, project or case.
- FACTORY NODE: fit. Nothing changes since the last review (package-internal).
- VARIETY: fit. If the journal cannot be read, EndedWithFile returns its error. endedFirst then falls through to the rows check and writes the note, which errs toward ended as R2 asks. Under a printed session `Ended` reads false, so endedFirst is never reached.
- Architecture: fit. AR-14 is named (F5). The diff adds no producer: EndedWithFile only reads the `path_file` that PathEnd already writes.
- Ratchets: none touched. Hygiene: all 5 files are LF (`git ls-files --eol`). The diff and the commit message contain 0 Cyrillic code points; the positive control found 1 of 1 on a Cyrillic word.
- class completeness: walked the readers of the journal end (Ended: save.go:307, run_test.go 766 and 1464; EndedWithFile: save.go:338 and journal_test.go) and both savers' reruns (the work route now notes nothing, the same as the answer route's F5 rule). I also walked the any-end versus first-end reading of EndedWithFile (Spot-checks). Leftovers: none.
- probe: 2 runs through mutate_once.py with --root. Both killed and both valid (see Trail).

## Findings

N1 (does not block, spec letter) -- journal.go:408. R2' says the journal gains a reader "that returns the end's path file". `EndedWithFile` returns a bool instead. The only consumer (save.go:338) needs only the yes or no, so R2's purpose holds. The hand-back describes the bool but does not flag it as a deviation. Fix: the merge message names the deviation, or the Lead accepts the bool. No code change is owed.

N2 (does not block, code quality: a head comment that claims more than the body) -- save.go:334-336. endedFirst's head still lists "a takeover" as a case of the window "journal ended, rows not" that "the rows say so". After R2', a takeover whose end carries a file writes no note. Only the inline comment at save.go:339 says so. Fix: change "a takeover" at save.go:335 to "a takeover after an end with no file".

## Seam and class notes

- The edits to run_test.go, save_test.go and journal_test.go only add or replace sub-rows inside their own tests, and nothing is reordered. TestEndingBeforeTheSavers now builds 4 worlds (2 in the loop, (5b), and the unwritable journal). It was 3 before. Each sub-row needs a fresh journal.
- Takeover versus the real window: closeAnswer's end and a stop's end carry no file, so they still give the R2 note. TestSaversCloseAcrossSessions (run_test.go:797) guards that case, and it stayed green.

## Spot-checks

- Hand-back DoD claim: reproduced by my control run (below).
- The builder's red-before for F1 ('&& false' -> save_test.go:255) was checked independently by probe 2, which used a different mutant and failed at the same line. The red-before for F2 (run_test.go:778) was reproduced exactly by probe 1.
- The removed sub-row is still covered. `grep -n "has ended (stopped)" run_test.go` gives 1 hit, at line 1319.
- Any end versus the first end: PathEnd never writes a second end without a file (journal.go 382-384), but a file-bearing end is always written. So "any end of the request carries a file" can differ from "the first end does" only when a file was written after a stop's end. In that case the stop's note is already in the rows, and a path file exists. Either way nothing is noted falsely.

## Trail

- Read: c69.brief.md and b68.handback.md in full; the t-10561LOQ review in full; the draft head (R1-R10, R2'); the full diff 3dbb9495..fd8718f1 and the commit message; save.go 170-200 and 300-350; journal.go 355-420; run_test.go 725-800; save_test.go 225-265; forge/tools/mutate_once.py usage.
- Greps (factory Go): `already ended the request|EndedWithFile|journal.Ended(` -> 7 hits (listed in class completeness). `PathFile` non-test -> 7 hits, all in journal.go. `func .*(s local.Store, request string)` in journal -> Spend, Ended and EndedWithFile. `has ended (stopped)` in run_test.go -> 1 hit.
- `git status --porcelain` in the worktree printed nothing before probe 1, before probe 2 and after probe 2. HEAD is fd8718f1bc82.
- Control: `go -C factory test ./tools/free ./tools/journal -count=1` -> `ok factory/tools/free 50.483s`, `ok factory/tools/journal 2.907s`. `go vet` printed nothing and `gofmt -l` printed nothing.
- Probes (`python -B forge/tools/mutate_once.py --root /home/user/wt/t-10556LOQ --package tools/free ...`). Each one ran its control first.
  - 1: save.go `case id != "":` -> `case id != "" || err == nil:`, TestEndingBeforeTheSavers -> `run_test.go:778: a stop after the saver's own end: <nil>`, `outcome: killed`.
  - 2: journal.go `e.Request == request && e.PathFile != ""` -> `... e.PathFile == ""`, TestWorkLearnedAndAnswerRoute -> `save_test.go:255: the work route rerun wrote 1 save_note rows more`, `outcome: killed`.
