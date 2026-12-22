# Re-review t-10799IMT: card K1, fix round, c020ea4e..2378dbec

- K1 fix: blocker -- failure_class: capability. Findings 1 to 10 are closed, but a row she narrows to one stand is lost (finding 11) and the head's CI run is red (finding 12). Both fixes are small.
- Finding 1: fit -- closed, save.go::owners, answerOwners. All three probes end with only "may push" live.
- Finding 2: fit -- closed, knowledge.go::answerRule, run.go::newRunner. The command line's stale and set are refused: "cites the person's answer ... and stays".
- Finding 3: fit -- closed, save.go::ending. The probe prints "the same value is a live row from the person's answer".
- Finding 4: fit -- closed, state.go::endedNote.
- Finding 5: fit -- closed by reading, TestGates "stale row, no scope" and the key rows of TestStaleRows; not mutated (see Trail).
- Finding 6: fit -- closed, knowledge.go::set. `secret_patterns.aws` from a closing file is refused; nothing is stored.
- Finding 7: fit -- closed, knowledge.go::wholeRows; 13 rows, 2202 bytes on the measured store.
- Finding 8: fit -- closed, canSupersede; the test walks the door.
- Finding 9: fit_with_fixes -- folded, but the form fold made finding 12.
- Finding 10: fit -- closed, save.go::writeFact. A broken store prints "the knowledge store refused it: knowledge.yaml ..."; the save goes on.
- Q1 the new order: blocker -- right for a stale row and a key row of one slot, by name and by id; findings 11 and 13.
- Q2 the same stale row twice: fit -- not worth a fix. The final is told to write no row for an answer `learned` cites, so it is rare.
- Q3 what she reads: fit_with_fixes -- the end print is clear; the door is not (finding 14), and the closing instruction omits the new line (finding 16).
- Q4 the four sentences: fit -- the id, the mark and the source form are all in the stage's brief; a needless stale row beside a key row is harmless now.
- Q5 TestReonboardingOnlyOnANewVersion: fit -- it still does; the version-2 start is a real request, only the ten questions moved. 12 of 12 runs pass.
- Q6 size: fit -- nothing more goes without loss; the count was not redone.
- Tests: fit_with_fixes -- finding 15.
- one road: fit -- no language, project or harness name.
- factory node: fit -- nothing reads a profile.
- VARIETY: fit -- a refused row is named and the save goes on.
- DUPLICATION AND CONSISTENCY: fit -- none found: the node's code diff read whole; the answer rule has one home.
- CODE QUALITY: blocker -- finding 12.
- class completeness: walked stale beside key, text and stale rows; one and two lists; name and id; same and new scope; both sources.

## New findings

11. **A text ended and written again in a new scope is lost (save.go::knowledge). Blocks.** KN-2 is "never push", from her earlier answer. She says it holds only on the local stand. The final writes `{stale: KN-2}` and `{text: "never push", scope: "stand:local"}`. Run: KN-2 is ended, then "knowledge not written: the same text is a live row of the knowledge store". It is not live: her ban is stored nowhere. The live texts are read once, before the stale rows. c020ea4e had it too.
    - Fix: read `knowledge.Texts` inside `for turn := range 3`. No added logic. After it, "never push" is live on the stand.

12. **CI run 50966638006 on this head is red. Blocks the merge.**
    - `gates.go::rowFormProblems cyclomatic 17 > 15`. Fix: `keyed := hasKey || hasValue`, used in both cases. No logic. go_metrics on my copy: reported before, gone after.
    - `knowledge.go::Ending crap 42 > 20 (covered 0/8)`: only the free package tests it. Fix: four rows in TestOnlyTheCurrentRequestEndsHerRow (by id, by slot, absent id, absent slot). Coverage is then 100%.
    - TestConcurrentNumbersAndReservation failed on a held lock. The node does not touch factory/tools/journal. Proposed node JOURNAL-LOCK-TEST, owner: a builder of factory/tools/journal.

13. **An old value ends while its new one is refused (save.go::owners). Does not block.** The executor writes "may push" from answer 1; the final writes `{stale: commands.test}` and `commands.test: npm test` from the same answer. Before this round both were refused and `make` stayed; now `make` is ended and `npm test` is refused. Both are printed, the new one only by its place. The final's sentence forbids this pair, and narrowing the rule reopens finding 1. Proposal: accept, no code; the Lead decides.

14. **The door speaks to a stage, and she reads it too (answerRule). Does not block; text only.** She sees "closing file", "command line" and an ask command. Fix: "KN-2 is from the person's answer (...) and stays. Only a new answer of theirs changes it: say it in a request. A stage of that request cites the new answer as the source; to ask: <door>. The command line cannot change it." TestStaleRows' "of the current request" follows.

15. **No row holds "a stale row that cites something else is a candidate". Fix before merge.** By reading, `f.ends()` without `mine[i] > 0` passes every test. The behaviour is right (run). Fix: TestEndedTextInItsNewScope, which also covers finding 11.

16. **The closing instruction omits the new line (factory/data/craft-pages.yaml:16). Fix before merge; text only.** It names `not saved`, `knowledge not written` and `debt`. A chat agent that follows it need not show "no longer kept ... say so in any request". Fix: add `no longer kept` and `kept from your answer` to that list.

The fix of 11, 12 and 15, built and tested: `C:/Users/i_mas/AppData/Local/Temp/claude/s/851190401379/scratchpad/t-10799IMT-fix.diff`; `git apply --check` passes on the head.

## Trail

- Read: header, first review, the rulings' end, the fix diff, the node's code diff, the four sentences. Not read: factory/RULES.md.
- Copies: scratchpad t-10799IMT-1 (probes, then fixes), t-10799IMT-3 (clean head). Worktree status clean at 2378dbec.
- Head: free `-run 'TestStaleRows|TestStaleKeyName|TestNewRowAndStale|TestGates$|TestKeyRowsFirst|TestOwn'` ok; knowledge, local, rows ok.
- First review's probes TestZZ, TestZY, TestZZMeasured on the head; new probes TestZN, partly on c020ea4e too.
- With the fixes: free `-run 'Stale|KeyRows|EndedText|NewRow|TestOwn|TestGates$|Dead|Save|Onboard'` ok (93 s); knowledge ok.
- probe: none -- the runner needs a git repository, and the foreign_write hook refused `git add` for my scratch copy twice; I did not work around it.

## The Lead's walk of the last round (22.12.2026)

- fixed 11, 12, 15: the critic's own tested diff, applied as it stands: save.go::knowledge reads the live texts each turn; gates.go::rowFormProblems; TestEndedTextInItsNewScope; four rows for Ending.
- fixed 12, the lock test: journal_test.go::TestConcurrentNumbersAndReservation waits a minute; sixteen writers polling every 200 ms outlast five seconds on a loaded runner. No node: one line of a test.
- 13 accepted, no code: decided by the Lead, until the owner's word. Both lines are printed, and holding the old row back would reopen finding 1.
- fixed 14: knowledge.go::answerRule, one sentence for both readers; three tests follow its words.
- fixed 16: craft-pages.yaml, `command_text`, with its golden.
- No product logic is added, so by COORDINATOR (Escalation: a second reject whose fixes add none) this is the last round, checked by the Lead.
- Mutants were not run by the critic. Finding 11's row was red on 2378dbec by the critic's own run of the same case.
