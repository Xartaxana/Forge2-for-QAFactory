# Re-review t-10316PGG: crap4go default clauses, fix round 2 (builder t-10313PGG)

Tree /home/user/wt/t-10313PGG, `git diff 6931a691 78913c7f`, 5 files; round 1 verdict 20261215-crap4go-defaults-review.md. Critic tier; every decision here is the Lead's.

## Verdict lines

- overall: fit_with_fixes -- 0 blocking findings; F1-F4 fixed; new F5, F6 fix before merge, neither blocks
- F1: fixed -- forge/tests/test_go_checks.py::test_crap4go agree row now `crap 4.125 > 0 (complexity 3, covered 2/4) defaults 0` -> `crap 2.5 > 0 (complexity 2, covered 2/4) defaults 1` with crap4go-crap 4.125 = score(3,2,4); traced mutant `float(m[2])` gives (3, 2.5, 50) vs (3, 4.1, 50), so the row kills it alone; neighbour forge/tests/fixtures/crap4go/go_metrics.txt: the 5 cyclomatic lines carry ` defaults 0`, as the real run prints (T3)
- F2: fixed -- forge/tools/go_metrics/main.go::crapSuffix prints ` crap4go-crap <score(c+n,hit,all)>` using score(); forge/tools/go_checks.py::gm_triple reads group 7; shifted_crap is gone (grep, trail)
- F3: fixed -- forge/tools/go_metrics/main.go::complexity returns (n, defaults) from one ast.Inspect; defaultClauses is gone
- F4: fixed -- commit 78913c7f names `AR-28` for the exit-2 path; the gm_triple comment names it too
- edge flag off keeps every byte: fit -- T3 re-run: base and new binaries, zeroed and real budgets, sha256 equal both times and equal to round 1
- edge one CRAP formula: fit -- go_metrics has score() only; go_checks has none. crap_ratchet.py:114 is the Python-code CRAP of another ratchet, already there before this diff and outside it
- edge missing defaults or crap4go-crap refuses exit 2: fit -- gm_triple refuses on `m[6] is None or m[7] is None`; rows ` defaults 0` -> `` and ` crap4go-crap 4.125` -> `` both expect 2
- edge complexity's count unchanged: fit -- the diff adds only `else { defaults++ }` arms; the n path is unchanged; the off output is byte-equal over 485 lines (T3); TestComplexity is green
- siblings (callers of complexity()): one, functions() main.go:211 (`c, d := complexity(fn.Body)`); the grep also hits the definition at :136 (positive control)
- Q1 fit to spec: fit -- every Lead ruling of the round 2 dispatch is met as written
- Q3 seams: fit -- GM_ROW gains one optional group at the end; one reader (cross_findings); go-crap and go-cyclomatic run without the flag (T3)
- Q4 class completeness: producer crapSuffix and reader GM_ROW walked both ways; the fixture crap lines and every test row moved to the token; the flag's usage text was missed (F6)
- Q5 tests: fit_with_fixes -- F5; 1 row added to the existing table, and 1 Go test that builds its world once; no duplicate row; the expected 4.125 comes from score(3,2,4) and crap4go's c+n
- Q6 DUPLICATION AND CONSISTENCY: none found -- grepped `\*\* *3|shifted_crap|crap4go-crap` over forge/tools, forge/tests *.py and `complexity(|defaultClauses` over go_metrics; crapSuffix reuses defaultsSuffix and score()
- Q7 CODE QUALITY: F6; complexity() is 27 lines at the same depth as before; no dead branch
- Q8 ratchets: no row added or raised; the branch is not pushed, so there is no CI run to read
- Q9 claims verified: "bytes unchanged" and the 3 n=1 values reproduce (T3); crap4go-crap = score(c+n) on all 242 crap lines and = crap on the 239 lines with n=0 (T5)
- Q10 architecture / VARIETY: AR-28 touched and named; AR-20 kept (T3). VARIETY: a missing or garbled token does not match and is refused; nothing defaults silently
- Q11 judgment into code: none. Q12 one road: none found -- the flag is a data input of one check. factory node: n/a
- class completeness: walked as in Q4; leftovers F5 and F6 are this round's fixes
- probe: none -- the only runner with `--root`, forge/tools/mutate_once.py (not in this diff), refuses targets outside factory/ (round 1 T4); mutants traced by hand (Spot-checks)

## Findings

F5 (fix before merge; does not block) Tests. The crap4go-crap token is checked only at crapSuffix, an internal function (main_test.go::TestCrapSuffixAtDefault). The door row TestDefaultsFlag strips it with `crapToken` before comparing. Mutant: in judgeFile at main.go:352, `crapSuffix(fn, hit, all)` -> `defaultsSuffix(fn)`. The run then prints no token, yet both Go tests stay green (traced). The Python rows read only the fixtures. Only the live crap4go check catches it, and it fails loudly (exit 2), not silently. Smallest fix: in TestDefaultsFlag, assert the literal suffix on the crap line, ` defaults <n> crap4go-crap <c+n>`. That world is at 1/1 coverage, so the score is c+n: 3 for the switch case (measured, T6), 2 for the nested-literal case.

F6 (fix before merge; does not block) CODE QUALITY, a text that claims less than the code does. main.go:406 gives the -defaults usage as "append the default-clause count to each function's finding line". The flag now also appends crap4go's CRAP on crap lines. Smallest fix: "append the default-clause count, and crap4go's CRAP at c+n on crap lines, to each finding line".

## Seam and class notes

GM_ROW has one reader (cross_findings). Group 7 must follow group 6: a line with the CRAP token but no count is refused, which is correct. The complement invariant of round 1 now lives inside one walk.

## Spot-checks

- Traced mutants: drop `+ int(m[6])` is killed by the agree row (c 2 vs 3). Dropping `or m[7] is None` makes float(None) raise TypeError instead of exit 2, so the missing-token row kills it. `score(fn.complexity, ...)` in crapSuffix is killed by TestCrapSuffixAtDefault (2.5 vs 4.125). Dropping the CommClause `defaults++` is killed by the select row. The judgeFile call-site mutant survives (F5).
- Commit Cyrillic: `grep -nP '[^\x00-\x7F]'` on the message gives no hit, rc 1; positive control: the same grep on `é` hits.

## Trail

- Read: round 1 verdict; dispatch c4d2.head; `git diff 6931a691 78913c7f` in full; commit 78913c7f message; go_checks.py 106-150, 218-245; main.go 40-50, 266-290, 380-415; main_test.go 170-230.
- `git status --porcelain`: empty before T3, after T3 and after T4.
- T3: built 78913c7f main.go into scratchpad/t-10316PGG-1/gm_new (go.mod identical); the base binary is round 1's gm_base, whose source sha256 0c96da3a… = `git show 50163870:…main.go`. Ran both in factory/ on round 1's cover.out (factory/ is unchanged 50163870..78913c7f): base.txt = off.txt `0efbcea2536bf771`, base_real.txt = off_real.txt `0ca106a5470aa91d`, the same as round 1. on.txt with the suffix stripped: `0efbcea2536bf771`. 485 lines; 242 crap lines carry crap4go-crap; `defaults [1-9]`: CheckArgs crap4go-crap 11, runCommand 9.01977539062, compileRow 5.
- T4: `go test -count=1 ./...` gives `ok forge-go-metrics 0.010s`; `pytest -q forge/tests/test_go_checks.py` gives `61 passed in 0.18s`; `go_checks.py crap4go` gives `crap4go: 0 findings`, rc=0.
- T5: a python check of on.txt against score(c+n) prints `bad 0 n0 239`.
- T6: TestDefaultsFlag's world in scratchpad/t-10316PGG-1/world, gm_new with -defaults: `main.go::f crap 2 > 0 (complexity 2, covered 1/1) defaults 1 crap4go-crap 3`.
