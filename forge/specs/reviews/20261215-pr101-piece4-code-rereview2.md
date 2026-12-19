# Re-review 2: PR 101 piece 4, fix of R1 and N1-N3 (t-10344PGG, critic)

Fix diff `3937ca17..df8bb2b3` (1 commit, 2 files, +7/-6) in /home/user/wt/piece4-int, read only. HEAD is df8bb2b3 and `git status --porcelain` prints 0 lines. Checked against forge/specs/reviews/20261215-pr101-piece4-code-rereview.md. This is a proposal; the Lead decides.

overall: fit -- 0 blocking findings

## Verdict lines
- R1: fit -- TestProjectStateNeverWithholds is now `for tc` > t.Run closure > `if`. The DeleteFunc literal also sits at level 3. An AST scan (else-if counted flat) reports no function over 3 levels; on the 3937ca17 file the same scan prints this test at depth=4 (positive control). Misses still fail the test: `t.Errorf` runs on a non-empty `missing` (probe 1 killed, the FAIL lines list the missing want). `slices.Clone` is needed here: DeleteFunc writes in place, and the package-level `stateCases` would otherwise be corrupted on `-count>1`. A nil `want` gives Clone(nil) = nil and len 0, the same as the old loop.
- N1: fit -- store.go::Check now reads `s.RedactText(value) != value`. The truth table is unchanged: a nil Redact gives `text`, so `!=` is false, which is the old short-circuit; a set Redact calls Redact in both forms. Probe 2 is killed (TestBoundaries, store_test.go:68).
- N2: fit -- the comment is word for word the fix text.
- N3: fit -- `t.Helper()` is the first statement of startBoth.
- edge no logic beyond the findings: fit -- the diff is the 4 hunks above plus the `slices` import.
- Q5 tests: fit -- no row added or removed. Probe 3 (nil Redact turned into a refusal in Check) survived in ./tools/local and ./tools/context. This is not a finding of this round: the nil arm is old behaviour, the refactor is equivalent by reading, and the callers' tests (journal, host_adapter, cmd/factory) were not run under the mutant because the 3-run cap was reached.
- Q6 DUPLICATION AND CONSISTENCY: fit -- none found. Grepped `s.Redact != nil|s.Redact == nil|.Redact(` over factory non-test Go. What is left is store.go::RedactText itself and the fail-closed sites the first re-review classed: project.go, collect.go, local_stage.go, plus record/storage.go, which refuses a nil Redact.
- Q7 CODE QUALITY: fit -- no production function grew. The test is 3 levels deep.
- One road: fit -- no language, project or case branch was added.
- class completeness: the siblings named in the dispatch were scanned over tools/context/*_test.go and tools/local/*_test.go (6 files): no function over 3 levels, and no non-Test function calling t.Fatal or t.Error without t.Helper. On the 3937ca17 file the same scan flags startBoth and this test (positive control).
- Hygiene: no CRLF, 0 non-ASCII in the added lines, 0 Cyrillic in the commit message.
- probe: 3 runs: killed, killed, survived. The control run was green beside them.

## Findings
none.

## Trail
- Read: the prior re-review, `git diff 3937ca17..df8bb2b3`, context_test.go stateCases and TestProjectStateNeverWithholds, store.go::RedactText and ::Check, context.go ticket lines, and the callers of `.Check(`.
- Scan: scratchpad/t-10344PGG-2/main.go, a go/ast depth and t.Helper scanner.
- Copy: `cp -a` to scratchpad/t-10344PGG-1. `diff -rq --exclude=.git` printed `identical` before and after the probes.
- Control: `go test -count=1 ./tools/context ./tools/local` -> `ok` and `ok`.
- Runner: scratchpad/t-10344PGG-2/mutate.py `--root` the copy (byte backup, sha256 restore).
  1. context.go `"ticket: not recorded -- %s\n"` -> `"ticket: unrecorded -- %s\n"`, -run TestProjectStateNeverWithholds: `context_test.go:413: missing ["ticket: not recorded --"]` -> `outcome: killed`.
  2. store.go `if s.RedactText(value) != value {` -> `if false && ...`: `store_test.go:68: invalid text handling` -> `outcome: killed`.
  3. store.go `if s.RedactText(...)` -> `if s.Redact == nil || s.RedactText(...)`: `ok`, `ok` -> `outcome: survived`.
