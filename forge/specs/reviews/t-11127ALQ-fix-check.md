# Fix check by the Architect: the last round of the pack verb (t-11127ALQ)

Verdict under check: `forge/specs/reviews/t-11127ALQ-collect-pack-rereview2.md` (fit_with_fixes, 0 blocking, reviewed head 8dfa66d3). Fix diff: `git diff 8dfa66d3..ad874514`, one changed line in `factory/tools/collect/hide_test.go`. Border 0: no function, branch, state or write path; no product code.

- F7: fixed -- `hide_test.go::TestHideNames`, the row "a folder with other spaces" now also holds the name with a line feed in place of its space; the builder showed it red with the white-space class of `spell` narrowed to a plain space (scratch copy).
- F8: fixed -- spec 3.3, the four forms added to the known limits by the Architect (commit 04070610), the reviewer's wording.

- Q1 fit to the spec: fit -- the row tests the sentence "white space in a name matches any white space or a mark" of 3.3.
- Q2 silent points: fit -- none opened by a test row.
- Q3 seams: fit -- no signature touched.
- Q4 class completeness: fit -- the re-review walked the class (33 names, 14 inputs each); this row closes its one surviving mutant.
- Q5 tests: fit -- the row can fail (red-before shown) and its expected value comes from the spec sentence, not from the code.
- Q6 duplication: fit -- the row extends an existing assertion, no new helper.
- Q7 code quality: fit -- `gofmt -l` empty, staticcheck 0 findings (builder's run).
- Q8 hygiene: fit -- one line, no carriage return.
- Q9 ratchets: fit -- no ratchet row touched; `ci.py --local --head HEAD` exit 0.
- Q10 architecture: fit -- test only.
- Q11 role's judgment in code: fit -- none.
- Q12 one road: fit -- none.

Run by the Architect in the task tree after the fix: the witness of the accept line (`go test -count=1 ./tools/collect ./tools/changes ./tools/local ./cmd/factory`).

Not checked here: CI (read on the pull request after the merge), Windows and macOS at run time.
