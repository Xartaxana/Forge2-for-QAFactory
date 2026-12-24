# Fix round of the count of N3 checked by the Lead (t-10968XKW, critic t-10969XKW)

Verdict: `forge/specs/reviews/20261224-emergency-stop-n3a-code-review.md`, fit_with_fixes. Base: the reviewed head 6777e623 (the token `reviewed:6777e623` of the critic's dispatch); fix commit 3276eab4 on `w/t-10968XKW`; 6777e623 is its parent. The acceptor (Architect-level model) is above the builder's tier.

Border, counted on `git diff 6777e623..3276eab4`: new functions 0 (`workSeconds`, `worked`, `gap` keep their names, one test function deleted); new branches 0 (three `if` gone: the error of the second `linesRow`, the tail after the loop, `limit > 0`, which `cmp.Or` now holds as a value; one condition turned round); new state 0 (`timed` was the named result already); new write paths 0. Border 0.

Per fix:
- fixed: finding 1 -- `free/ceiling.go::worked`, `::gap`, `::workSeconds`: the sum is a `time.Duration`, `now` is the last row of the walk, the cap stands inside the loop, a limit of 0 means the largest number. Text as the verdict wrote it. Red before on the row `start@0 p@0.2 p@0.9 p@1` (`0 "", want 1 ""`), the fix builder's run.
- fixed: finding 2 -- `ceiling_test.go::TestCeilingCount`: the row that holds the portion of `work_seconds`; the fix builder saw it red under the mutant (`130 "", want 30 ""`), restored by a byte copy.
- fixed: finding 3 -- `ceiling_test.go::TestCeilingStatus`: a project word and an unreadable line, so whose number it is and the note are held.
- fixed: finding 4 -- `counted.lines` in place of `items`; `tallies` passes `text.Lines`; the spec's N3 item 1 says so.
- fixed: finding 5 -- the repeated row and `TestCeilingShippedCounters` deleted; the spec's N2 test 1 names the row that holds it.
- finding 6 -- not this diff's: the clause of `free ceiling --task` goes to dispatch Z2b, written into the spec's section Dispatches.

The critic's standing questions over the fix diff, one line each:
- fit to the spec: item 3's last line and item 1's type were changed with the verdict; the code follows them.
- an unknown is never a pass: no time in any row still gives the reason line, never a number.
- silent points: none new; a limit of 0 is said in the function's comment.
- tests can fail: both new rows were seen red, one on the old code, one under a mutant.
- expected values' source: 1 second and 30 seconds follow from the rows' own times.
- duplicates: the second read of the text row is gone.
- role judgment in code: none.
- one road: no project, language or harness named.
- factory node answers: unchanged.
- seams: two files of the node; the names Z2b calls keep their signatures (`tallies`, `counterLine`, `portionStart`).
- code quality: `worked` at cognitive 11 by the critic's run of the same text.
- class completeness: the float sum had one home; `state.go::timing` prints a rounded wait and compares nothing.
- ratchets: none raised; tests 98 lines, code 133.

Witness after the fix, the Lead's run on 3276eab4: in the accept line of the journal.
