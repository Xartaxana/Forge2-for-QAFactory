# Fix round check by the Lead: t-11126ALQ, the skill page (border 0)

Verdict: `forge/specs/reviews/t-11126ALQ-collect-skill-page.md` (fit_with_fixes, 0 blocking, F1 to F7). Reviewed head 1be6c4a2, fix commit 60a25628 on `w/t-11126ALQ`. Fix diff: `git diff 1be6c4a2..60a25628`, five files, 10 lines added, 5 removed.

Border: 0. The diff holds two text lines of the page, one sentence of START.md, one comment, six test lines and one deleted test line; no new function, branch, state or write path.

## One line per fix

- F1 fixed: `factory/data/craft-pages.yaml`, row `qa-collect`, text line 9 opens with the verdict's sentence (found once).
- F2, F3 fixed: the same row, the end of text line 6 is the verdict's text (found once).
- F4 fixed: `factory/START.md`, step 2 of the local setup holds the verdict's clause (found once).
- F5 fixed: `adapter_test.go::TestRegisterSecondCommand`, the verdict's six lines before `var coded`; the builder showed it red on the verdict's mutant 3.
- F6 fixed: the doubled line is gone from `pages_check/run_test.go`; the comment in `adapter.go` reads as the verdict words it.
- F7 fixed: the message of 60a25628 names AR-5 and P31 (2 hits).

## Q1 to Q12 over the fix diff

- Q1 fit to the spec: fit -- the page's nine lines and both START.md sentences equal spec part B 4.1 as revised (the builder's script, with two controls that report a difference).
- Q2 silent points: fit -- none opened by the diff.
- Q3 seams: fit -- no key, flag or signature changed.
- Q4 class completeness: fit -- the three cases the verdict named (a refusal with no way on, a second pack, a repository that is not git) each have their sentence.
- Q5 tests: fit -- one row added, one doubled check removed; `go test -count=1 ./tools/pages_check ./tools/host_adapter` ok for both.
- Q6 duplication: fit -- the doubled check is removed, none added.
- Q7 code quality: fit -- one comment made true.
- Q8 hygiene: fit -- no Cyrillic in the diff or the message (the builder's count: 0).
- Q9 ratchets: fit -- no ceiling touched; the push-gate checks passed in the builder's run.
- Q10 architecture: fit -- AR-5 and P31 named as kept.
- Q11 role's judgment in code: n/a -- no code logic.
- Q12 one road: fit -- the page still gives one move per case; the new sentence on another version control system leaves the decision with the person.

Test lines against code lines (TESTING.md rule 5): counted on the whole branch of the card L-379JGZ, as ruled for the base slice; this slice alone holds 81 test lines against 72 Go lines plus 18 data lines.

Not checked here: `go test ./cmd/factory` in this tree waits for the `collect pack` verb; it is run after the two branches meet.
