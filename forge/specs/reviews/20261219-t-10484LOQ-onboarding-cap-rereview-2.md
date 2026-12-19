# Re-review t-10494LOQ of t-10484LOQ fix round 3 (f2688a47..abb60c8b on w/t-10484LOQ)

Judged against: re-review t-10492LOQ (forge/specs/reviews/20261219-t-10484LOQ-onboarding-cap-rereview.md) R1 and R2, the dispatch edges (one builder of the sentence, two wordings, no behaviour change beyond the wording, the R1 row fails on probe 1), and W-654LOQ. Non-goal: anything outside the fix diff.

## Verdict lines
- diff f2688a47..abb60c8b: fit_with_fixes -- 0 blocking; R1 and R2 are fixed; F1 (three doc comments still say every unread record is "an onboarding that did not happen") is to be fixed before merge
- R1 (a test row for unreadable rows): fit -- the new row is ask_test.go::TestOnboardingUnreadableRowsPassAndAreNamed. In one world it writes `{torn` into an earlier onboarding's stages.jsonl, then asserts that the next ask passes, that the output names the id with the unknown-kind sentence, and that it does not say "did not happen". Probe 1 is round 2's surviving mutant (`err != nil && id == cur`). Run against this row, it is killed: the output loses the line.
- R2 (one builder, two wordings): fit -- onboard.go::unreadLine is the only place that builds the sentence. The rows branch passes `false` and gets "request <id> could not be read (whether it was an onboarding is unknown): counts 0". The questions branch passes `true` and keeps W-654LOQ's "counted as an onboarding that did not happen". Both sites take the built line: ask.go::ask prints each line, and ask.go::unreadNote joins them with "; " onto the cap refusal. The wording appears nowhere else (grep below). Probes 2 and 3 swap the flag in each branch, and both are killed, so the two wordings are each pinned to their own branch.
- no behaviour change beyond the wording: fit -- `asked.unread` changes from ids to sentences. Its readers are only onboardingAsked -> questionCap -> ask and unreadNote (grep below). Counts, `here`, the errors and ifCur are unchanged. unreadLine returns "" for the current request exactly where the old `id != cur` returned false. The current request's damage is still an error, so its line is never used. The cap refusal's tail changes from "; could not be read: counted as an onboarding that did not happen: A, B" to "; request A could not be read ...; request B could not be read ...". That is a wording change. TestOnboardingAsksOnceAnyStage (ask_test.go:412, the cap refusal) checks only the refusal's head, and it stays green.
- tests (Q5): fit -- one new row. It builds its world once and duplicates no row: ask_test.go:466 covers the questions branch, and the new row covers the rows branch. Its expected values come from W-654LOQ and R2, as its comment says. Probes: 3 killed, 0 survived. The refusal's unread tail has no row. R2 did not ask for one, and the tail is the same unreadLine output that the two rows pin, so no row is owed.
- one road: fit -- no stage, language or project name in the + lines outside the test. The test's `free_plan`/`free_onboard` are fixture stages.
- factory node (project differs / free agent): fit -- unchanged since round 2. The node's answers stand. The diff is a test row and an output sentence, as the commit's `axes:` line says.
- VARIETY: fit -- the unknown kind of a damaged record is now said as unknown. It is not blocked, not defaulted silently into an onboarding, and not handed to the person.
- DUPLICATION AND CONSISTENCY: fit -- this diff removes the duplication flagged in round 2 (the sentence was built twice, at ask.go:198 and ask.go:258). `grep -rn "could not be read" factory/tools --include=*.go` (non-test) finds only onboard.go:239/241 and entry.go:54/58. entry.go's `open("could not be read")` is the start-time state note, which round 2 already named as the wording this follows. No second builder.
- CODE QUALITY: fit_with_fixes -- unreadLine is 9 lines at depth 1, and requestAsked is 22 lines at depth 2. The lying comments and name are F1.
- architecture: fit -- no invariant touched beyond the earlier rounds' list. Producer/reader twin: requestAsked produces `unread` (now a sentence), and ask and unreadNote read it. Both were walked. Positive control: the two rows above stay green.
- class completeness: the surface is "the sentence that names another request's damaged record". Walked: rows unreadable (unknown kind, R1 row), questions unreadable (onboarding that did not happen, ask_test.go:466), current request damaged (error, no line), the cap refusal tail (same builder), and the doc comments that describe the sentence (F1: three of the five are stale; the `asked` type comment at onboard.go:178-179 and unreadLine's own comment were updated). The leftover from round 2's seam note 4 (an unreadable marker record that reads version 1) stays with the Lead, as before. It is outside this diff.
- probe: 3 runs via forge/tools/mutate_once.py --root /home/user/wt/t-10484LOQ, each with its own unmutated control run: 3 killed, 0 survived

## Findings
F1 (fix before merge, not blocking). Three doc texts still say every unread record is "an onboarding that did not happen". Since R2 these describe only the questions branch, so the comments claim more than the code does.
- onboard.go:186-189 (the onboardingAsked comment): "A damaged record of another request means an onboarding that did not happen ...: it counts 0 and is named in `unread`".
- ask.go:221-222 (the questionCap comment): "It returns the requests it could not read, each counted as an onboarding that did not happen".
- ask.go:253-254 (unreadNote): the comment says it "names the requests", and the parameter is called `ids`. Since this diff it receives whole sentences.

Scenario: a reader trusts the questionCap comment and adds a caller that formats `unread` as ids ("request %s ..."). That caller prints "request request r-... could not be read ..." and brings back the onboarding claim that R2 removed.

Fix: say "one sentence per other request whose record could not be read (unreadLine: unknown kind for rows, an onboarding that did not happen for questions)" in both doc comments, and rename `ids` to `lines` in unreadNote.

## Seam and class notes
1. The new code comment at onboard.go:233 cites "(the owner's word, t-10484LOQ)" and not the key W-654LOQ. That matches the two older comments it sits beside, so it is not a finding. Citing W-654LOQ there would resolve directly; the builder may take it with F1.
2. The seam 4 leftover (an unreadable marker record that reads version 1 silently) is unchanged. Its executor is the Lead: open a node or drop it with a reason.

## Spot-checks
- The `similar:`/`friction:` lines are not in the commit. The commit gives `axes: not a mechanism` and `tier: builder`, which fits a test row plus a sentence.
- CRLF: 0 CR bytes in the 3 files at base and head. Cyrillic: 0 in the + lines and 0 in the commit message (python `[\u0400-\u04ff]` count; control "знак": 4).
- `git -C /home/user/wt/t-10484LOQ status --porcelain`: empty before the first probe and after the last.

## Trail
- Read: the brief c5, re-review t-10492LOQ, `git diff f2688a47..abb60c8b` (3 files, +36/-11), the abb60c8b commit message, ask.go:150-260 (ask, numbersIn, questionCap, unreadNote), onboard.go:178-245.
- `grep -n "unread\|unreadNote\|did not happen\|could not be read" factory/tools/free/*.go` (non-test): readers of `unread` are only onboard.go:183-202, ask.go:184/197/248/250/254. Positive control: the same grep finds the new lines onboard.go:239/241.
- DoD control: `cd factory && go test ./tools/free/ -run 'Onboard|Ask' .` -> `ok factory/tools/free 0.552s`. Narrow: `-run 'TestOnboardingUnreadableRowsPassAndAreNamed|TestOnboardingDamagedRecordCountsNoneAndIsNamed' -v` -> both PASS.
- Probe 1: onboard.go `if err = errors.Join(perr, rerr); err != nil {` -> `... err != nil && id == cur {`, test TestOnboardingUnreadableRowsPassAndAreNamed. Control `ok 0.050s`. Mutant FAIL ask_test.go:489 with output "question 1 recorded; ...\n" (no line). outcome: killed.
- Probe 2: onboard.go `return unreadLine(id, cur, false), ...` -> `unreadLine(id, cur, true)`, same test. Control `ok 0.046s`. Mutant FAIL: "request r-016b0fd8 could not be read: counted as an onboarding that did not happen". outcome: killed.
- Probe 3: onboard.go `return unreadLine(id, cur, true), ...` -> `unreadLine(id, cur, false)`, test TestOnboardingDamagedRecordCountsNoneAndIsNamed. Control `ok 0.061s`. Mutant FAIL ask_test.go:467: "... (whether it was an onboarding is unknown): counts 0". outcome: killed.
- Not done: the mechanical layer (the builder's DoD tails) is not attached to this dispatch. There is no CI run to read: the branch is not pushed.
