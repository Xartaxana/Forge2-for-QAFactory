# Re-review 2, t-10310PGG: go-crap4go fix round 3 (builder t-10304PGG, PR 103)

Tree /home/user/wt/t-10304PGG, `git diff 27a97a88 49553d99`, 2 files, 31 insertions and 16 deletions. Base verdict: 20261215-pr103-crap4go-rereview.md (R1-R5). Critic tier; the decisions are the Lead's. This is the last round on this card's builder tier, so new findings carry a severity and a smallest fix, never a request for another round.

## Verdict lines

- overall: fit_with_fixes -- 0 blocking findings; R1-R5 fixed; 2 new test findings (R6 fix before merge, R7 non-blocking) and the tolerance row (R8, fix before merge)
- R1 (go_checks.py::exe, ::install, ::build_metrics): fixed -- the suffix stands once in `exe(path)`; install and build_metrics call it; no other `.exe` expression is left in go_checks.py
- R2 (go_checks.py::gm_triple, ::differs): fixed -- 0/0 gives coverage None; differs reads `x[0] != y[0] or (y[2] is not None and (...))` (`and` binds first), with y always the go_metrics record (`map(differs, a, b)`, a = crap4go). Rows: 0/0 cc 3 against crap4go `3 0.0% 12.0` -> 0 findings; 0/0 cc 4 -> 1 finding
- R3 (go_checks.py::scores): fixed -- key `(t[0], t[2] or 0.0, -t[1])`; the two-a row -> 0 findings (red on round 2 per the Lead's note). `or 0.0` puts a 0/0 row where crap4go puts it (0.0 %), which is right, but untested (R6)
- R4 (test_go_checks.py::test_crap4go rows `empty-c4`, `empty-gm`): fixed -- `empty-c4` -> exit 2 `parsed 0 crap4go and 4 go_metrics`; the `not c4` mutant is now killed (traced: it would print 4 `absent` findings, exit 1)
- R5 (test_go_checks.py::test_crap4go fake): fixed -- `splitext(basename(a[0]))[0] == "crap4go"`
- tests (Q5): fit_with_fixes -- 54 pass; 3 mutants run, 3 survive (R6, R7); expected values cite the rereview and C1-9 edges; no duplicate row; one table in the existing file; the 0.5 tolerance mutant survives (R8)
- DUPLICATION AND CONSISTENCY: none found -- Grep `\bexe\(|\binstall\(|build_metrics\(|"\.exe"` over forge/**/*.py: exe at go_checks.py:95; install callers :122 (analyze), :222 (crap4go_findings); build_metrics callers :142 (metrics), :223. factory_build.py:40 keys `.exe` on the target goos (cross-build), another axis; ratchets.py:224 is a binary-extension list
- CODE QUALITY: none blocking -- exe 2 lines, scores 6, gm_triple 3, differs 2. The `for ... in zip(...) if which == "both" else [...] if which in texts else []` header in the test is dense but correct for every row's `which`; `old`/`new` become tuples on the `both` row only
- one road: none found -- no branch on a language, project or case; `os.name` is the host platform and stands in one helper now
- factory node: n/a -- nothing under factory/ changed
- VARIETY: the one form both tools define differently (0/0) is now judged on complexity, the field they share; an empty parse on either side exits 2 with both counts; crap4go `N/A` still shows as `absent` (red). No unknown goes silently green
- architecture: AR-28 touched and named in the title; no second reader or writer
- ratchets: no row added or raised
- class completeness: walked every caller of exe, install and build_metrics (above); the R5 class (the other fake, test_go_checks.py lines 86-90, keys on cwd and `go`, not on a binary name); R2's neighbours (the None in the sort key: R6; differs' precedence); R3's neighbour (the -CRAP tie-break: R7)
- probe: none -- no Python runner with `--root`; per the Lead's note 3 mutants were run in a scratch copy (scratchpad/t-10310PGG-1), never in the review tree; control 54 passed there

## Findings

R6 (fix before merge, not blocking alone; Q5) go_checks.py::scores, `t[2] or 0.0`. Mutants `t[2]` (no `or`) and `t[2] or 100.0` both survive: 54 passed each, because main is the only 0/0 row and has no same-name sibling. Failure scenario without `or`: two `String` methods with cc 1, one 0/0 and one 3/3 -> `'<' not supported between instances of 'NoneType' and 'float'`, a traceback instead of a verdict. With `or 100.0` the keys tie, so the gm order is file order, and a 3/3 row listed first pairs with crap4go's `0.0% 2.0` -> a false finding. Real code on that input: `[]`. Smallest fix: one `both` row that appends `S.String x 1 100.0% 1.0` / `T.String x 1 0.0% 2.0` to crap4go, and to go_metrics `::3:String crap 1 > 0 (complexity 1, covered 3/3)` before `::9:String crap 1 > 0 (complexity 1, covered 0/0)`; expected 0 findings. It kills both mutants.

R7 (non-blocking; Q5) go_checks.py::scores, the `-t[1]` tie-break. The mutant that drops it survives (54 passed). It is not equivalent: when crap4go prints the same Cov% and different CRAP values, the crap4go order falls back to file order. Input: two `b` with cc 30, go_metrics 2499/5000 (CRAP 142.6351) and 2501/5000 (142.3651); crap4go `50.0% 142.4` listed before `50.0% 142.6`. Real code -> `[]`; traced mutant -> pairs 142.4 with 142.6351 (0.235 > 0.05) -> a false finding. This is rare (equal Cov% at one decimal needs large totals). Smallest fix: that pair as one `both` row, 0 findings; the Lead may skip it.

R8 (fix before merge, not blocking alone; Q5, the edge question) COVER_TOLERANCE 0.05 -> 0.5 survives, because the old row differs by 1.0 point. A row should kill it. The coverage term is the only guard against a one-statement attribution drift. Example: crap4go counts Run as 36/40 (prints `90.0% 11.1`) and go_metrics counts 37/41 (90.2439, CRAP 11.1124). The coverage delta is 0.2439, the CRAP delta 0.0124 (inside 0.05), complexity is equal. Real code -> 1 finding (run); at 0.5 the trace gives 0. Smallest fix: keep the 99.0 row as the Lead asked, and add `("90.2%", "90.0%", "c4", 0, 1, "Run:")`. `90.2%` occurs once in crap4go.txt, and the fixture's own go_metrics row supplies 37/41.

## Seam and class notes

- install keeps `go install` with GOBIN before the path is built; metrics and crap4go_findings keep their order; the only removed text is the `.exe` clause of install's comment, which moved to exe().
- gm_triple's comment cites crap4go coverage.go CoverageForRange and the Lead's ruling, so the meaning of the None is written at its producer, and differs names its reader side.

## Spot-checks

- The Lead's facts: 54 passed (rerun: `54 passed in 0.14s`); crap4go 0 findings (rerun: same, exit 0, 1.0 s).
- R2 branch kills (traced): dropping `y[2] is not None and` -> row 1 is a finding (CRAP 12 vs 3, short-circuit before the None); reverting None to 100.0 -> row 1 is a finding; `(x[0]!=y[0] or y[2] is not None) and (...)` -> the complexity-only row gives 0, killed.
- R3 row: `4.1` occurs once in crap4go.txt and `4/4)` once in go_metrics.txt, so `replace` adds one pair on each side; CRAP 2.032 and 2.004 are cc^2(1-c)^3+cc for 0.8 and 0.9.
- Commit: title `card C1-9, AR-28`; `axis 1: n/a`; `tier: builder` as the dispatch head asked (the run was on the Lead's model; which tier label to use is the Lead's call). 0 non-ASCII bytes in the diff and the message; both files are ASCII (`file`).

## Trail

- Read: rereview.md (R1-R5); fix1/c4g3.head; the diff and commit 49553d99; go_checks.py 95-110 and 150-195; test_go_checks.py 114-160; fixtures crap4go.txt and go_metrics.txt.
- Review tree: `git status --porcelain --untracked-files=all` was empty before and after.
- `python -B -m pytest -q forge/tests/test_go_checks.py` -> `54 passed in 0.14s`; `python -B forge/tools/go_checks.py crap4go` -> `crap4go: 0 findings`, exit 0 (GOTOOLCHAIN=go1.26.12, venv v12).
- Scratch copy t-10310PGG-1 (cp of forge/tools and forge/tests): control `54 passed`. Mutants, each restored from a byte copy with the sha256 checked (`restored-ok` each): `t[2] or 0.0`->`t[2]` 54 passed; ->`t[2] or 100.0` 54 passed; drop `-t[1]` 54 passed.
- Witnesses on the real code (cross_findings): String 0/0 pair plus Run 36/40 vs 37/41 -> only `Run: crap4go [(11, 11.1, 90.0)], go_metrics [(11, 11.1123605287, 90.2439024390244)]`; key without `or` on a None pair -> TypeError quoted in R6; the `b` cc 30 pair -> `[]`.
