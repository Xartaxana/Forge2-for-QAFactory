# Fix round of N1 checked by the Lead (t-10962XKW, critic t-10964XKW)

Verdict: `forge/specs/reviews/20261224-emergency-stop-n1-code-review.md`, fit_with_fixes. Base: the reviewed head afb14d3d (the token `reviewed:afb14d3d` of the critic's dispatch); fix commit 065500ec on `w/t-10962XKW`; afb14d3d is its parent. The acceptor (Architect-level model) is above the builder's tier.

Border, counted on `git diff afb14d3d..065500ec`: new functions 0; new branches 0 (one `if` block of `stop.go::set` deleted, the condition of another replaced; in tests one `if` folded into its `switch` case); new state 0; new write paths 0. Border 0.

Per fix:
- fixed: finding 1, code -- `factory/tools/stop/stop.go::set`: the first `Standing` block is gone; after a failed `Create` the standing line is said only when `os.Lstat` of the name succeeds, else the failed-set error. Text as the verdict wrote it.
- fixed: finding 1, test -- `stop_test.go::TestEveryShapeStandsAndLifts`: the refused look now runs `set` and wants the error `the factory is not stopped: `; seen red on afb14d3d by the fix builder (`stop_test.go:71: refused look: true ... <nil>`).
- fixed: finding 1, room -- `project_test.go::TestStopHoldsEveryCommand`: the switch flattened, `door` inlined; the three conditions read the same cases as before (a `works` list never reaches the refused or the wrote case).
- fixed: finding 2 -- the skip holds for the shape `dangling link` alone.
- finding 3 -- not the builder's: the list `ceiling --set stages=50 --task <id>` goes into the walk in dispatch Z2 (spec of N2 and N3, the owns of Z2).
- finding 4 -- not the builder's: the spec's `otherwise:` row carries the Windows clause.

The critic's standing questions over the fix diff, one line each:
- fit to the spec: item 1 of the spec was changed with the verdict (step a dropped, step d by `os.Lstat`); the code follows it.
- an unknown is never a pass: a look that fails while setting is now an error, not a said stop; `Standing` itself is unchanged.
- silent points: none new.
- tests can fail: the new block was red before the fix; the walk's cases are unchanged in meaning.
- expected values' source: the words `the factory is not stopped: ` are text T2 of the spec.
- duplicates: none added.
- role judgment in code: none.
- one road: no project, language or harness named.
- factory node answers: unchanged.
- seams: three files, all of the node's own.
- code quality: no long function, no dead branch; `set` is shorter.
- class completeness: the critic walked every caller of `Standing` on a failed look; only `set` was wrong.
- ratchets: none raised; tests 240 lines, code 240.

Witness after the fix, the Lead's run on 065500ec: the narrow set of the node, in the accept line of the journal.
