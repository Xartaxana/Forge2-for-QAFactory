# Re-review t-10308PGG: go-crap4go fix round 2 (builder t-10304PGG, PR 103)

Tree /home/user/wt/t-10304PGG, `git diff 2676d149 27a97a88`, 2 files. Verdict t-10305PGG is the base. Critic tier; the decisions are the Lead's.

## Verdict lines

- overall: fit_with_fixes -- 0 blocking findings; F1, F2, F4, F5 fixed; F3 fixed with a residual (R4); 4 new fix-before-merge findings (R1-R4) and 1 non-blocking (R5)
- F1 (go_checks.py::install, ::build_metrics): fixed -- analyze calls install(); metrics calls build_metrics(); crap4go_findings calls both; no copied install or build line is left. analyze's refusal now names `<tool>.exe` on Windows (`name = basename(executable)`), and that is its only reader. Residual: the `.exe` expression still stands twice (R1)
- F2 (go_checks.py::zeroed_budgets): fixed -- a missing key, a non-dict and a non-int ceiling all exit 2 with `forge/budgets.json: rows.<key>.ceiling must be an integer`, in the same form as cognitive_args
- F3 (test_go_checks.py::test_crap4go): fixed with a residual -- row 4 now applies `main -> mainx` (2 findings, exit 1), and the new `empty` row kills the `not gm` mutant. The crap4go-empty row of the first verdict's smallest fix was not written, so dropping `not c4` now survives (R4)
- F4 (go_checks.py::C4_ROW, GM_ROW, gm_triple, differs): fixed as dispatched -- the multiset of (complexity, CRAP, coverage %) is compared; the tolerance is 0.05 + 1e-9 points; 0/0 maps to 100.0; the coverage-only row (100.0 -> 99.0) gives 1 finding and the equal row 0. New defects: R2 (0/0 disagrees with crap4go) and R3 (sort order)
- F5 (commit 27a97a88): fixed -- the title names AR-28 (`card C1-9, AR-28`); `axis 1: n/a ...` and `tier: builder` are present
- F6: not reviewed -- the Lead's, after the push (non-goal)
- tests (Q5): fit_with_fixes -- 50 rows pass. Traced mutants: 6 killed, 3 survive (R4, R5, and the 0/0 branch under R2). Expected values cite `# expected from:` C1-9 edges. No duplicate row; one table in one existing file
- DUPLICATION AND CONSISTENCY: finding R1. Grepped `"install"|"build", "-o"|\.exe` over forge/tools/*.py: one install site (go_checks.py::install) and one build site (::build_metrics); `.exe` at go_checks.py::install and ::build_metrics. factory_build.py's `.exe` keys on the target goos (cross-build), a different axis
- CODE QUALITY: no new function over 60 lines or 3 levels (zeroed_budgets 12 lines, depth 3 at most: for/try; gm_triple 4; differs 2). `gm_triple` returns a name plus the triple, so the name is loose; nothing breaks
- one road: none found -- no branch on a language, project or case; the job still reaches CI only through its ci-jobs.json row
- factory node: n/a -- nothing under factory/ changed (2 files under forge/)
- VARIETY: a crap4go `N/A` Cov% (a file with no profile segments, crap4go coverage.go::CoverageForRange returns nil) is not parsed, so the name shows in go_metrics only: red. A go_metrics row without `covered h/a` is not parsed: red. Nothing parsed on either side: exit 2. A budgets shape error: exit 2. No unknown goes silently green. The one known form that both tools define differently (0 statements) goes red falsely (R2)
- architecture: AR-28 touched and named; the budget exit-2 path is added. No second reader or writer of a store; budgets.json is read and copied to the temp folder only
- ratchets: no ratchet row added or raised
- class completeness: walked the F1 siblings (the analyze and metrics callers, the `.exe` in the test fake: R5), the F2 sibling (cognitive_args, same form) and the F4 neighbours (the sorting in `scores`: R3; the 0/0 branch: R2; crap4go's N/A form)
- probe: none -- forge/tools/mutate_once.py takes Go sources only (the Lead's note) and no Python runner with `--root` exists; the mutants below were traced by hand against the fixtures, not run

## Findings

R1 (fix before merge, does not block alone) DUPLICATION. `".exe" if os.name == "nt"` stands at go_checks.py::install and again at ::build_metrics. The dispatch edge asks for the suffix in one place, and the commit's `.exe suffix once` is not true. Smallest fix: one `exe(path)` helper or an `EXE` constant used by both.

R2 (fix before merge, failure_class spec, the Lead's call) The 0/0 edge. go_checks.py::gm_triple maps `covered 0/0` to 100.0, as go_metrics score() does. crap4go does the opposite: coverage.go::CoverageForRange returns 0.0 when total == 0, and its CRAP is then cc^2+cc. Measured on a scratch module with `func (T) marker() {}`: crap4go `T.marker 1 0.0% 2.0`, go_metrics `marker crap 1 > 0 (complexity 1, covered 0/0)`, cross_findings -> `['marker: crap4go [(1, 2.0, 0.0)], go_metrics [(1, 1.0, 100.0)] ...']`. So any empty-bodied method (a common Go marker or no-op) turns the job red forever, and this is a definitional difference, not go_metrics drift. The CRAP half already existed in round 1, but the edge's premise that 0/0 at 100 matches crap4go does not hold. Today the factory has no such function (the real run printed 0 findings). Smallest fix: in gm_triple, map total == 0 to crap4go's convention, `(cc, float(cc*cc+cc), 0.0)`, with a comment citing CoverageForRange. Add one fixture row: `covered 4/4` -> `covered 0/0` paired with crap4go `0.0% 6.0` (cc 2) -> 0 findings. That row also kills the untested 0/0 branch.

R3 (fix before merge) Sort order in go_checks.py::scores. Same-name functions are sorted by the whole tuple, so CRAP that is equal on the crap4go side (one decimal) falls through to coverage, while go_metrics' exact CRAP sorts in the reverse coverage order. Input: two `a` with cc 2, covered 8/10 and 9/10 (CRAP 2.032 and 2.004, both printed 2.0). Output: `a: crap4go [(2, 2.0, 80.0), (2, 2.0, 90.0)], go_metrics [(2, 2.004, 90.0), (2, 2.032, 80.0)]`, a false finding. Control: the same rows under distinct names -> `[]`. This is realistic for `String`/`Error` methods on several receivers. Smallest fix: `sorted(rows, key=lambda t: (t[0], t[2], -t[1]))` (CRAP falls as coverage rises for a fixed cc), plus that pair as one fixture row -> 0 findings.

R4 (fix before merge) Tests. The old row 4 was the only crap4go-empty input. Now it renames, so the traced mutant `if not c4 or not gm` -> `if not gm` survives every row: an empty crap4go parse would print N `crap4go absent` findings (exit 1), not exit 2. Smallest fix: let `empty` name its side (`empty-c4`, `empty-gm`) and add the crap4go row (`parsed 0 crap4go and 4 go_metrics`).

R5 (non-blocking, the F1 class in the test) test_go_checks.py::test_crap4go's fake matches `os.path.basename(a[0]) == "crap4go"`. Since F1, Windows runs `crap4go.exe`, so on a local Windows run the call falls into the go_metrics branch and `a.index("-budgets")` raises. CI runs forge/tests on ubuntu only (ci-jobs.json row `tests`), so nothing breaks today. Smallest fix: compare `os.path.splitext(os.path.basename(a[0]))[0]`.

Also in Q5: traced mutant COVER_TOLERANCE 0.05 -> 0.5 survives, because the coverage row differs by 1.0 point. Smallest fix (folded into R4's round): the row's new text `99.9%` (a 0.1 difference; CRAP stays 2.0) kills any tolerance of 0.1 or more.

## Seam and class notes

- metrics keeps its order: `go test .`, then build, then cover. analyze keeps control before the folders. The install comment moved into install(). Nothing else that callers follow was reordered.
- The tolerance lower edge holds: Run 37/41 = 90.2439 against 90.2 (0.0439), checkFile 25/28 = 89.2857 against 89.3. Mutants with the tolerance at 0 or 0.04 are killed by the equal row.

## Spot-checks

- The builder's claim "Cov% and covered/total agree on 31 of 31": the real job, which now compares coverage, printed `crap4go: 0 findings`. Control: the coverage-only fixture row is red (1 finding).
- Traced mutants: drop the coverage term in differs -> row 2 kills it; swap C4_ROW groups 3/4 -> row 1 kills it; drop the raise in zeroed_budgets -> UnboundLocalError on row `budget`, killed; the wrong key in the message -> row `budget` kills it; drop `not gm` -> row `empty` kills it; `rsplit` of `@` in install -> the fake's `@v` assert kills it. Survivors: `not c4` (R4), the tolerance at 0.5 (Q5 note), 0/0 -> 0.0 (R2's row).
- The type check in zeroed_budgets refusing a non-int ceiling survives every row. It is equivalent for the judged numbers, because the value is overwritten with 0; no row asked.
- Hygiene: both files are ASCII with LF (`file`); the commit (message and diff) has 0 non-ASCII bytes.

## Trail

- Read: the first verdict 20261215-pr103-crap4go-review.md; c4g2.head; the full diff and the commit message; go_checks.py 60-135 and 215-240; test_go_checks.py 111-175; fixtures crap4go.txt and go_metrics.txt; go_metrics/main.go score(); crap4go internal/coverage/coverage.go CoverageForRange and crap.go N/A; ci.yml runs-on; ci-jobs.json rows `tests` and `go-windows`.
- `git status --porcelain` -> empty before and after.
- `python -B -m pytest -q forge/tests/test_go_checks.py` -> `50 passed in 0.15s` (GOTOOLCHAIN=go1.26.12, venv v12).
- `time python -B forge/tools/go_checks.py crap4go` -> `crap4go: 0 findings`, exit 0, `real 0m1.013s`; then `--untracked-files=all` status printed nothing.
- R2 witness: scratchpad/t-10308PGG-1/m (crap4go pinned and go_metrics built from the tree) -> the outputs quoted in R2.
- R3 witness and control: cross_findings on synthetic rows -> quoted in R3; empty crap4go -> `Refuse crap4go cross-check parsed 0 crap4go and 1 go_metrics functions` (the function is right; only the row is missing).
