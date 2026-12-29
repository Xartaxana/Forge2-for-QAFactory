# t-11589ZSB: a race build runs 500 texts of TestRedactedNeverShowsMore

Branch `w/t-11589ZSB`, commit `321d4f839`, not pushed. Worktree C:/QAFactory/forge2-wt/t-11589ZSB.

## dispatch check

1. Claims.
   - "one thread over 20,000 texts": holds (knowledge_test.go, no t.Parallel, no go statement).
   - "the code under the loop starts no goroutine and shares no state between texts": holds, by reading.
     `grep -rnE '\bgo (func|[a-zA-Z_.]+\()|sync\.|atomic\.|\bchan\b'` over tools/knowledge, local, secret_rows,
     testpkg, paths: 0 hits. Control, the same pattern over factory/: hits (dashboard/cmd.go:69, free/stub_test.go:180).
     The loop copies the Store by value; the redactor closes over `rules` and `limits` and only reads them;
     the package variables under it are compiled regexps, error values and a strings.Replacer.
   - "plainly 3.3 s of the package's 6.6 s": here the test took 2.36 and 2.76 s of a package run of 3.3 s (alone) and
     8.2 s (with TestPairReadingNeverShowsMore). The same order, not the same numbers.
   - "212 of 244 s on CI", "200 to 375 s": not verified (no CI read).
   - "the plain rows go-cover, go-windows keep all": holds (neither command has -race).
   - "staticcheck runs on both": false if it means both builds. go_checks.py runs `staticcheck ./...` with default tags,
     so texts_race_test.go is judged by no staticcheck run (its "both" modules are factory and forge/tools/go_metrics).
     `go vet -tags race` compiles it here; CI compiles it in go-race only.
2. Fit: two points, neither stopped the work.
   - Line budget (builder.md): the branch adds 15 lines in new _test.go files and about 3 code lines (go_checks.py comment;
     the changed line of knowledge_test.go is reworded in place). Over the literal count. No test row or assertion was added:
     the files are the ordered build constant, and two build-tag files cannot be as short as the code side. No gate reddened.
   - forge/specs/20261225-ci-go-speed-lead-decisions.md says "Fewer texts would weaken it, so it was left", and L-671VOP asks
     for a property test "that checks no less". Under race the test now checks fewer inputs; the plain runs check all. The
     dispatch decides this; the record L-671VOP should say so when it is closed.
3. Needed outside owns: none.
4. Mechanism: the dispatch's line was not printed. forge/tools/go_checks.py (MECHANISM, MECH), commit 321d4f839.

## What was done (all DONE)

- factory/tools/knowledge/texts_race_test.go (new, `//go:build race`): `redactedTexts = 500`, with the reason.
- factory/tools/knowledge/texts_plain_test.go (new, `//go:build !race`): `redactedTexts = 20000`.
- factory/tools/knowledge/knowledge_test.go: the loop uses the constant; assertion unchanged.
- forge/tools/go_checks.py: the reason added to the comment above the "race" row.

## Effect claimed, least refuting check, unproven

Effect: in go-race the test runs 500 texts, so its share of the job falls about fortyfold. Refutes it: the go-race log of
the pull request (the package's time). Unproven: no `go test -race` here (no C compiler), so the race time and the race
run itself are shown only by CI.

`go list -f '{{.TestGoFiles}}'`: plain build takes texts_plain_test.go, `-tags race` takes texts_race_test.go.

## Failing property, probe on a copy of factory/ (removed afterwards)

Redacted made to answer "opaqueValue1" for every text:
- plain build (20,000): `FAIL: TestRedactedNeverShowsMore ... 17110 texts show more than today`.
- the race file's 500 (plain file removed and the tag stripped in the copy, because `-tags race` without `-race` does not
  link): `FAIL ... 426 texts show more than today`.
- control, 500 texts, no fault: PASS.

Not shown: that 500 texts catch a rare fault as 20,000 do. They need not; the plain runs hold that.

## Verification after the commit

DoD command:

    --- PASS: TestRedactedNeverShowsMore (2.36s)
    ok  factory/tools/knowledge 3.290s
    vet-ok   (go vet and go vet -tags race)

- `ci.py --local --head HEAD`: exit 0. `not judged here: crap` (coverage not importable); the go rows are local: false.
- `go_checks.py cyclomatic`: 0 findings (factory 1399 functions, go_metrics 23).
- `go_checks.py staticcheck`: `staticcheck: 0 findings`, exit 0.
- `gofmt -l tools/knowledge`: empty (run before the commit).
- Complexity: no Python function changed (a comment only). The one Go function touched is a test, which
  `crap_ratchet.py --local --list` does not list; its branches are unchanged.

## siblings (not changed)

- knowledge_test.go TestPairReadingNeverShowsMore: 5,000 random texts in each of two parallel subtests (each one thread):
  4.51 s and 4.56 s side by side, plain. The next candidate in this package.
- record/trace_test.go TestNoPassHidesAFail: 12 runs of 14 random doors, 2.12 s plain.
- Small fixed loops, not timed: dashboard/factory_test.go (201), free/entry_test.go (199).

similar: `grep -rnE 'for .*range [0-9_]{3,}|for [a-z]+ := 0; [a-z]+ < [0-9_]{3,}|rand\.New|func Fuzz' --include=*_test.go`
over factory/tools -> the sites above, free/state_test.go (100 concurrent, a race test by purpose) and FuzzRenderPage
(seeds only in a plain run); each: differs or listed, the positive control is the changed site itself (knowledge_test.go).

## Other lines

- otherwise: any build that is not a race build (any other tag, platform) -> 20,000 texts.
- factory lines: 0 added, 0 removed outside tests; estimate: none.
- factory/RULES.md: read whole before the edit; the second printing before this report was cut in the middle by the
  output limit. The diff touches a test's volume only; invariants touched: none.
- carry: none (dispatch: skipped).
- friction: n/a -- no tool a role calls.
- New config keys: none. Running processes left: none.
- Needed beyond given: forge/project/ROLES.md, forge/TESTING.md, tools/local/store.go, tools/secret_rows/secret_rows.go,
  forge/worklist.yaml (L-671VOP).
- Deviations from the plan: none.
