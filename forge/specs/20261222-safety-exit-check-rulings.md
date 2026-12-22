# Rulings on the draft forge/specs/20261222-safety-exit-check-draft.md (the Architect, 22.12.2026)

The draft of designer t-10764IMT returned seven forks. All seven are technical; none narrows what the owner asked (W-688IMT, W-689IMT, W-690IMT, decision D-87IMT). Each is decided by the Architect, until the owner's word. The builders of R1, R2 and N3 follow this file where it differs from the draft.

- Q1, her uncommitted work at the request's start: (a) each such file is hashed. A further change to it is shown; untouched it is never shown.
- Q2, where the check runs: (a) at every stage's gate and once at a stop. This is the "at stage exit" of D-87IMT.
- Q3, the flow road: no node now and no code now. The stage exit of the story flow is not built and its code is idle (forge/specs/20261222-factory-code-review.md, item 3). The rule that the same check stands at every stage exit on any road is written into forge/FACTORY.md by the Architect in the Q6 edit, so the flow's design meets it there. dropped: a work-list node for the flow road -- the flow has no stage runner to carry it.
- Q4, a harness's own worktree elsewhere: (a) named as a limit in START.md, no code.
- Q5, another version control system or other repositories: (a) git only, said once in plain words. dropped: reading the `repositories` knowledge key -- no measured project keeps its tests in a second repository; it returns as a finding of a run, not as a guess.
- Q6, texts outside the builders' owns that still describe the hook line: (a) the Architect edits them when R1 is accepted: the frame spec's axis 8, forge/FACTORY.md road 1, and the work-list records the removal map names, each closed or re-worded with D-87IMT.
- Q7, where `keep` is recorded: (a) in the request's own question file with each path's hash. A kept change opens nothing for later requests.

Two more rulings the forks did not ask for:
- Less code is the test (W-688IMT). N3's card is 145 code lines against the Architect's first estimate of 60 to 100, and its expected built size is about 250. The critic of this plan names every part of N3 that can leave with no loss in what the person is shown, and the builder of N3 does not add a case the card does not name.
- The package digest checked before every command (`FACTORY_TRUST_SHA256`, `install.Verify`) leaves by the owner's word W-691IMT (decision D-88IMT), in its own node after these three (draft of designer t-10771IMT). R1 and R2 leave it as it stands; that node edits START.md's install step 2 again.

The four contradictions the draft found in the brief are accepted as the draft states them: no hook rows in forge/universality-names.json on main; the free road has no outward step in code, so the last check is the last stage's gate; `exit_check` is the flow road's check and is not the place; the grant is its own file and is untouched.

Sizes: the draft file was 45,212 bytes at hand-back, over the 40,000 cap; its sections 7 and 8 were moved whole to forge/specs/20261222-safety-exit-check-draft-readers.md (39,027 and 6,551 bytes after the move, `os.path.getsize`).

## Rulings on the plan review (forge/specs/reviews/20261222-t-10764IMT-exit-check-plan-review.md)

The critic's verdict: R1 and R2 fit with fixes, N3 blocker on three decisions the card states wrongly. Every finding is taken; none changes the architecture, so the cards stand as amended here and no redraft is made. The builders read the review's findings F1 to F13 as part of their card.

R1:
- F9: the four adapter tests the card did not name (TestInvalidTrustedProfilesAndReceipt, TestBindingAndSessionIntegrity, TestHostileOutputCannotLeak, TestOldReceiptRefused) and the receipt with its marker file in free/stub_test.go are in the card. One row is added: Confirmed is false for a receipt of another package digest, of another selected profile, or with a doubled profile key.
- F10: one form for an old receipt. It is refused with the probe door, as the card says, and the field `OldCost` goes too: no release has shipped a receipt, so there is none to carry. A test fixture that holds a `cost` key loses it.

R2:
- F11: the parameter `safe_copy` of install_smoke.clean_env is renamed `home` with its callers.

N3:
- F1: the check is called after the give-back block of run.go::gate, just before the gate row is written, never first. Test row 1 gets the variant: a return turn of the last stage writes a file and it is shown.
- F2: there is no question without options. "Cannot list" is a changes question with a present, empty `changes` object and the options keep (go on, this exit is not checked) and undo (look again at the next exit). The reader tells an absent `changes` from an empty one.
- F3: every inherited environment key that begins with `GIT_` is dropped before the two the card sets; every call after rev-parse runs at the repository's top; diff carries `--no-relative --no-ext-diff --no-color`. The row "an inherited GIT_LITERAL_PATHSPECS or a repository diff.relative config" joins the git-child battery of forge/batteries.json (the Architect adds it at acceptance).
- F4: the baseline is capped by its encoded size, the record bound, and read by the strict decoder.
- F5: only a regular file is hashed; a link by its target text; anything else is unknown.
- F6: the hash is streamed, there is no size cap; a keep of an unknown path holds while it stays unknown.
- F7, F8: the test rows of the review are rows of the card; the three rows that cannot be built on Windows are skipped there with the reason.
- F12: the card's Limits and START.md's "Not guarded" sentence say it in plain words: a stage that writes the factory's own records under the work root can pass its own changes, the harness's permission questions guard them; a push, a new branch, a tag or a stash is not shown. No code.
- F13: the dead-end print runs the same filter and stop line as a stop.
- Less code, items 1 to 5 of the review: all taken. One question per exit with the first 20 paths and the count of the rest; one path for a missing baseline; no optionless kind; no size cap; no prefix arithmetic. The card is about 115 code lines.

## Rulings on the first build of N3 (the Lead, 22.12.2026; branch w/t-10783IMT, commit 3856d75e)

The build works as the card says but is not whole: six tests of free/run_test.go are red, the dead-end print is not there and five test rows are not written, all but the last because the dispatch's owns left out free/state.go and free/run_test.go (the dispatcher's miss). It holds about 290 nonblank non-comment Go lines against the card's 115. What was read and is right stays; the second round finishes it and cuts it:

- L1, one git call: `exec.CommandContext` with a timeout and WaitDelay, `cmd.Output()`, the first line of `ExitError.Stderr`. The type `capped`, the timer and the atomic flag leave. The 8 MiB cap on git's answer leaves with them: the answer is a list of paths of her own repository, the baseline is bounded by the record bound, and the question shows 20 paths and a count, so a long list is better shown than refused.
- L2, one slot filler: `withSlots` leaves; the row's lines are filled by rows.RenderBrief, which never scans a filled value again (a path holding `%(undo)s` stays a path).
- L3, one print for the stop and the dead end: free/state.go::view calls changesNote for both words; the second reading of the assignments and the call in free.go::endRequest leave.
- L4, free/changes.go::exitChanges is over the CI bound of go-cognitive (24 against 15): the places she opened are gathered by one helper.
- L5, a run or a `next` repeated while a changes question waits for her answer writes no second question (the card's step 7: paths not already in an open changes question). A test row pins it.
- L6, the test worlds that open a request without `start` take their baseline in a real git project, by one helper; no existing assertion on row kinds is loosened.
- L7, the rows not written are written: a path she opened on this branch and on another (row 4), the agent-led road (row 10), the return turn of the last stage that writes a file (F1), `--option keep --option undo` and `--option ""` refused.

## Rulings on the code review of N3 (the Lead, 22.12.2026; review forge/specs/reviews/20261222-t-10783IMT-n3-code-review.md, critic t-10790IMT, blocker; reviewed head ae495507)

- F1, F2, F4, F5, F6, F7, F10: taken as the review words them.
- F3, taken in the review's first form: one question per exit covers every file left. The question's `changes` holds all of them, the text shows the first 20 and the count of the rest, one keep covers the list. A list too large to be read back goes the existing cannot road with the reason that names the count. This replaces the words "with the next 20 at the next pass" of the plan review's item 3: a person who pulled 400 files is asked once, not twenty times. Decided by the Lead, until the owner's word.
- F8 (a file name that is not UTF-8, Linux only): not built; it is one limit in START.md with those of F9. No case is known, and `without` or a stop is the way on.
- F9: taken at the merge, in START.md, by the Lead.
- C1, taken: after the question is written `changes` returns r.asked; the debt row after a carried question leaves (this withdraws row 6 of the card's table: the end print already shows the question with its paths and that nobody was asked). The test reads the end print.
- C2 to C5, taken.
- The size after this round, about 337 added lines by the review's count, is accepted: every function left stands on a named ruling (the review's question 6 names what a person loses without each).
