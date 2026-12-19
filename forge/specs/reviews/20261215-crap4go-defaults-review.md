# Review t-10314PGG: crap4go default clauses (builder t-10313PGG)

Tree /home/user/wt/t-10313PGG, `git diff 50163870 6931a691`, 5 files. Critic tier; every decision here is the Lead's.

## Verdict lines

- overall: fit_with_fixes -- 0 blocking findings; F1-F3 fix before merge, F4 non-blocking
- forge/tools/go_metrics/main.go: fit_with_fixes -- with the flag off the output is byte-identical to the base build; with `-defaults` c+n equals crap4go's count node for node; the second walk is a parallel copy (F3)
- forge/tools/go_checks.py: fit_with_fixes -- the shift, the refusal and the None path are correct; shifted_crap is a Python copy of score() (F2)
- forge/tests/test_go_checks.py + fixture: fit_with_fixes -- the agree row is built on a go_metrics line that cannot occur (F1)
- forge/tools/go_metrics/main_test.go: fit -- 5 rows (switch, type switch, select, nested literal, no default); off == on minus suffix; expected values come from crap4go's CyclomaticComplexity
- edge flag off keeps every byte: fit -- base and new binaries on one piece 2 profile, zeroed budgets and real budgets: sha256 equal both times (trail T3)
- edge n counts defaults as complexity counts nested literals: fit -- defaultClauses uses the same ast.Inspect over fn.Body, so it enters FuncLit; covered by the nested row
- edge c+n and recomputed CRAP match crap4go on CheckArgs, compileRow, runCommand; agreement kept at n=0: fit -- `-defaults` prints n=1 for exactly these 3 (10/4/8 -> 11/5/9); crap4go check: `0 findings`, rc 0; at n=0 gm_triple returns the printed CRAP unchanged
- edge a line without the token refuses (exit 2): fit -- go_checks.py gm_triple raises Refuse when group 6 is None; test row ` defaults 0` -> `` gives 2
- edge None coverage stays complexity-only: fit -- shifted_crap returns c at total 0; differs ignores CRAP when y[2] is None
- edge -defaults on the execute call, not build_metrics: fit -- build_metrics (go_checks.py `def build_metrics`) only runs `go build`, and the flag is read at run time, so it can only go on the run. Dispatch item (2) was worded wrongly. metrics() (go-crap) still runs without it, so go-crap and go-cyclomatic do not change
- edge any other construct where the counts differ: none -- read side by side, crap4go CyclomaticComplexity and go_metrics complexity() visit the same node set (If, For, Range, CaseClause, CommClause, LAND/LOR) over fn.Body. complexity() skips `List == nil` / `Comm == nil` and defaultClauses counts exactly those, so c+n == crap4go for every input
- Q1 fit to spec: fit -- items (1)-(4) as written, with tolerances, multiset and sort key unchanged; the spec's (2) wording is noted above
- Q2 silent decisions: fit -- the suffix also goes on the cyclomatic line ("each function's finding line"). GM_ROW does not read that line, so nothing changes
- Q3 seams: fit -- additive: one optional regex group, one appended argument, one struct field; nothing reordered
- Q4 class completeness: walked every GM_ROW reader (only cross_findings, grep in trail) and every go_metrics run (metrics() without the flag, crap4go_findings with it); the clause class (switch, type switch, select) is covered in full; F1 covers both fixture neighbours
- Q5 tests: fit_with_fixes -- F1; no duplicate row; 3 rows added to the existing table and 1 Go test with one world; traced mutants: drop `+ int(m[6])` killed (agree row), treat None as 0 killed (token row), no recompute survives the agree row and is killed only by the message text of the +2 row (F1)
- Q6 DUPLICATION AND CONSISTENCY: findings F2 (shifted_crap go_checks.py:184 vs score() main.go:270) and F3 (defaultClauses main.go:159 vs complexity() main.go:133); grepped `miss|score\(` over forge/tools/*.py and `ast.Inspect` over go_metrics
- Q7 CODE QUALITY: no function over 60 lines or 3 levels (defaultClauses 18 lines, depth 3; gm_triple 12); showDefaults is package state, which the test resets with a defer; acceptable for a CLI flag
- Q8 ratchets: no row added or raised; forge/budgets.json and the baselines are not in the diff; branch CI not run (not pushed), so the clone ratchet's output cannot be read yet
- Q9 claims verified: the builder's 15.12.2026 numbers reproduce (T3); "bytes unchanged" reproduces (T3)
- Q10 architecture / VARIETY: touches AR-28 (an unknown is never green: the new exit-2 path on a missing token), and the commit does not name it (F4); AR-20 kept (baselines unchanged, T3). VARIETY: a malformed or missing token refuses and a garbled number does not match, so it is refused too; nothing defaults silently
- Q11 judgment into code: none -- code compares data
- Q12 one road: none found -- `crap4go` is a check name; no language, project or case branch was added to a shared mechanism; the flag is a data input to one check
- factory node: n/a -- nothing under factory/ changed
- class completeness: walked as in Q4; no leftover
- probe: none -- forge/tools/mutate_once.py accepts only Go production source under factory/ and refused main.go (T4, 1 invalid of the cap of 3); no runner with `--root` exists for forge/tools Python or Go; mutants were traced by hand instead (Q5)

## Findings

F1 (fix before merge) Tests. test_go_checks.py:146 (the agree row) changes `(complexity 3, covered 2/4) defaults 0` to `(complexity 2, covered 2/4) defaults 1` but keeps `crap 4.125`. A real go_metrics prints score(2,2,4) = 2.5 here. Mutant `crap = float(m[2])` (no recompute): gm (3, 4.125, 50) vs crap4go (3, 4.1, 50) is within tolerance, so the row stays green and the mutant survives. Only the +2 row's message text kills it. Smallest fix: make the row's old `crap 4.125 > 0 (complexity 3, covered 2/4) defaults 0` and its new `crap 2.5 > 0 (complexity 2, covered 2/4) defaults 1`; the row then kills the mutant itself. Neighbour: fixtures/crap4go/go_metrics.txt cyclomatic lines lack ` defaults 0`, which a real `-defaults` run prints on every finding line (T3: 484 of 485 lines; the other is the header). Add the suffix to the 5 cyclomatic lines.

F2 (fix before merge, or keep on the Lead's word; failure_class spec) DUPLICATION. go_checks.py:184-187 shifted_crap re-states score() at main.go:270-276. Failure scenario: score() changes (another CRAP form, or exact integer arithmetic like exceedsCRAP) and the Python copy does not. Then only functions with a default drift and get reported, which is the same symptom as this defect. Spec item (3) put the recompute in cross_findings, so the builder followed the dispatch. Smallest fix: under `-defaults`, go_metrics prints the shifted score itself (` defaults <n> crap4go-crap <score(c+n,hit,all)>`), so there is one formula. The fork is the Lead's.

F3 (fix before merge) DUPLICATION. defaultClauses main.go:159-176 is a second ast.Inspect over the same CaseClause/CommClause cases as complexity() main.go:133-155, with the opposite conditions. Smallest fix: one walk that returns (complexity, defaults). The pair cannot drift apart, and the AST is walked once per function.

F4 (non-blocking) The commit names `axis 1` and `tier` but no AR-n. The diff adds an exit-2 path (AR-28), the same omission as F5 in 20261215-pr103-crap4go-review.md. Fix: name AR-28 in the squash message.

## Seam and class notes

GM_ROW has one reader (cross_findings). metrics() calls build_metrics without the flag, so the go-crap and go-cyclomatic outputs keep their bytes (T3). The next node that touches complexity() must keep the complement invariant until F3 merges the walks.

## Spot-checks

- Negative "no other GM_ROW reader": `grep -rn GM_ROW|go_metrics forge/tools forge/tests --include=*.py` returned go_checks.py hits only; positive control: the same grep finds GM_ROW at go_checks.py:156 and :198.
- Recomputed CRAP vs crap4go: c=11 at 14/14 gives 11.0, c=9 at 15/16 gives 9.0198, c=5 at 6/6 gives 5.0, all within 0.05 of crap4go's one-decimal print; the live crap4go run agrees (0 findings).

## Trail

- Read: dispatch c4d.head; full diff; go_checks.py 106-245; main.go 120-180, 270-290; main_test.go TestDefaultsFlag; test_go_checks.py 100-180; crap4go complexity.go; mutate_once.py.
- T1 `go test -count=1 ./...` (go_metrics): `ok forge-go-metrics 0.010s`. `pytest -q forge/tests/test_go_checks.py`: `60 passed in 0.18s`.
- T2 `go_checks.py crap4go`: `crap4go: 0 findings`, rc=0. `git status --porcelain` empty before and after.
- T3 built base main.go (git show 50163870) and new into scratchpad/t-10314PGG-1; ran both on one `go test -coverprofile` of factory/: base.txt = off.txt `0efbcea2...` (zeroed budgets), base_real.txt = off_real.txt `0ca106a5...` (forge/budgets.json); on.txt with ` defaults N` stripped = `0efbcea2...`; `defaults [1-9]` on 6 lines: CheckArgs 10, runCommand 8 (15/16), compileRow 4, each n=1.
- T4 `mutate_once.py --root /home/user/wt/t-10313PGG --target forge/tools/go_metrics/main.go ...`: `probe: --target must name production Go source in factory/`, `outcome: invalid`; status empty after.
