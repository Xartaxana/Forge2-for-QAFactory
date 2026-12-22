# Re-review of node G's fix round (critic t-10787IMT): 95a0a3fd..28c34eec of w/t-10784IMT

- G fix round: fit_with_fixes -- all seven findings are fixed; one non-blocking message fix (the failed rename of a fresh install), no logic added; 0 blocking
- tests: fit -- the new row bites on both mutants of G1; the receipt table no longer reports SKIP as a whole
- duplication and consistency: none found: `approvedStore` 0 hits, `regular(` 0 hits in install; control: `openStore(` 14 hits
- code quality: fit -- 44 lines in, 43 out; no new function, branch, state or write path in non-test code
- class completeness: walked the four failing returns of swap and the refusals after the receipt's removal; one leftover, finding 1

## Findings

1. swap.go::swap, `if !had` return (does not block). A failed rename of a fresh install prints only `install swap: renameat factory.incoming/package factory: <system error>`. By RULES (Refusals and doors, "never leaves it without a move") and AR-9 this names no move, and the commit's line "the failed swap now names the rerun" is not true for it. It does not block: nothing is lost, the lock folder leaves, and the same command is the move.
   Fix: put one text in swap.go::lockedInstall, in place of `install swap: %w`: `install swap failed and no receipt stands; unless this line names another move, rerun the install: %w`. Then delete the const `rerun` with its comment and return plain `err` at its two uses. The text is true at all four failing returns, and a failed recovery keeps its own two doors. No logic added (3 lines in, 5 out). Tried in my copy: vet clean, the install tests pass; no test, tool or doc reads the old text.

## Answers

1. The seven findings:
   - 1: fixed: cmd/factory/project.go::openStore (approvedStore gone, 12 calls renamed, the comment moved).
   - 2: fixed: install_test.go::TestInstallRecovery. Removal skipped: the swap goes through, then the receipt's rename onto the folder fails with "receipt not written", so `refused(..., "remove the old receipt")` is red. Removal after the swap: the refusal text is the same, but START.md reads "second", so the last check is red. Not re-run.
   - 3: fixed: swap.go::swap, on both returns where the old copy stands. Finding 1 covers the fresh install.
   - 4: fixed: install_test.go::TestApprovedReadsReceipt (`link` is a subtest; the parent test reports PASS here).
   - 5: fixed: install_test.go::updateLifecycle (the dead line is gone).
   - 6: fixed: state.go::receiptTree (regular is gone; `found` is read).
   - 7: fixed in the fix commit's text (AR-9, AR-14, AR-28); the merge commit must name them too.
2. The deviation is right: the text I proposed in the first round would have sent a failed recovery to a plain rerun, which the lock folder refuses. "Rerun the install" is true at both returns: each returns keepIncoming=false, so the lock folder is removed.
   - Without stories the rerun installs ("replaced").
   - With stories, which reach the swap only on a rerun of the same release, the next run is held by G2 and names its own door: move the stories aside, install, move them back. Measured on the first return with an open file in the installed copy: the refusal, no lock folder, the hold, then a good install.
3. receiptTree through local.RegularFile, measured. Each ends in "no valid installation receipt in .light-factory (<reason>); install with factory install --project <folder> --trust-sha256 <digest>":
   - absent: nil, found=false, no error; reason "absent".
   - link: ErrNotRegular from Lstat. Measured with a junction; a symlink takes the same `IsRegular` branch by reading, as this machine refuses to create one.
   - directory: ErrNotRegular, "install.json: expected a regular file".
   - oversize: ErrReadLimit, "work file exceeds read limit".
   - control: a valid receipt returns its tree.
4. Beyond the seven: the table rows as subtests (asked for by the dispatch), and one comment in tools/paths/paths.go::WorkRel that named approvedStore, which finding 1 makes necessary. Nothing else.

Batteries: the record-file rows stand as in the first review; no row to add.

## Trail
- Read: h35.txt; the first review; the whole fix diff; the fix commit's text; swap.go, state.go, install.go whole; package_data.go::RegularFile; tree.go::node; the install tests the diff touches; rulings G1-G7; RULES.md Refusals and doors; AR-9; the builder's mutant script.
- The worktree's HEAD is now b676986e (origin/main merged in); the install files I read there are identical to 28c34eec. Status clean; nothing was written there.
- Copy: `git archive 28c34eec` into scratchpad/t-10787IMT-1, plus a scratch test, zz_probe_test.go (receipt forms; the failing returns of swap except the failed recovery).
- `go vet ./tools/install/ ./cmd/factory/`: clean. `gofmt -l`: empty. `go test -count=1 -v ./tools/install/`: ok; skipped: TestInstallProhibitsLinks and the `link` subtest. `go test ./cmd/factory/ -run <the tests the diff touches>`: ok.
- probe: none -- re-review; the builder's three mutants were read from its script and the dispatch, and reading left no doubt.

## The Lead's walk of the last fix (22.12.2026)

fixed: factory/tools/install/swap.go::lockedInstall holds the one text of finding 1; the const `rerun` left and swap returns plain `err` at its two uses. 1 line in, 5 out: no function, branch, state or write path. Border 0. The merge commit names AR-9, AR-14 and AR-28.
