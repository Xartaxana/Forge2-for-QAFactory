# Review t-10305PGG: go-crap4go cross-check (builder t-10304PGG, PR 103)

Tree /home/user/wt/t-10304PGG, `git diff 134d2a16 2676d149`, 6 files. Critic, tier critic; the decisions are the Lead's.

## Verdict lines

- overall: fit_with_fixes -- 0 blocking findings, 4 fix-before-merge (F1-F4), 2 non-blocking (F5, F6)
- forge/tools/go_checks.py: fit_with_fixes -- the join, the multiset and the exit paths behave as the spec says; the install/build lines are copies (F1); a budgets KeyError exits 1, not 2 (F2)
- forge/tests/test_go_checks.py + fixtures: fit_with_fixes -- 6 of 7 rows have killing power; row 4 is mislabelled and an empty go_metrics parse has no row (F3)
- forge/ci-jobs.json row go-crap4go: fit -- `state built, local false, card C1-9`, read by the matrix like every row (ci.yml `ci.py matrix`), Go set up by the shared matrix step
- forge/mechanisms.json row ci:go-crap4go: fit_with_fixes -- protects, origin, cost, pays, detector and skip are all present; the cost still has no CI time (F6)
- spec (dispatch edges, the Lead's): fit_with_fixes -- the compared numbers leave coverage out, so a coverage divergence is hidden (F4)
- tests (Q5): fit_with_fixes -- 8 of 10 traced mutants killed; the one load-bearing survivor is `not gm` (F3); expected values have a source (`# expected from:` C1-9 edges); no duplicate row; the 7 rows share one table in one existing file
- DUPLICATION AND CONSISTENCY: finding F1 -- go_checks.py:179-182 restate analyze go_checks.py:106-108 and metrics go_checks.py:126-128, and drop their `.exe` branch; grepped `"install"|"build", "-o"|\.exe` over forge/tools/*.py
- CODE QUALITY: finding F3 (a test row whose parameters are never applied); no function over 60 lines or 3 levels (crap4go_findings 22 lines, depth 2; cross_findings 12 lines)
- one road: none found -- the job reaches CI only through its forge/ci-jobs.json row; `crap4go` is a check name, not a language, project or case branch inside a shared mechanism
- factory node: n/a -- a forge CI job; nothing under factory/ changed (`git diff --stat` shows 6 files, none under factory/)
- VARIETY: if crap4go or go_metrics print a row in an unknown form (NaN, an exponent, a new column), the row is not parsed, the name shows up in one list only and the job goes red (1). With nothing parsed it exits 2. No case is silently green; the KeyError case is F2
- architecture: the diff touches AR-28 (unknown never green: the exit-2 paths) but the commit does not name it (F5); no second reader or writer of a store; budgets.json is only read and copied to a temp folder
- ratchets: no ratchet row added or raised (forge/budgets.json not in the diff)
- class completeness: walked the sibling axes the dispatch named (the go-crap row and its mechanisms entry are unchanged and consistent; the analyze install form, where F1 is the drift) and the neighbours in go_checks.py (cognitive_args, which catches the KeyError, is the sibling of F2; metrics' `.exe` is the sibling of F1)
- probe: none -- forge/tools/mutate_once.py takes only Go production source under factory/ (it refused go_checks.py, run quoted in the trail; 1 invalid of the 3-run cap); no Python runner with `--root` exists; the Lead's scratch-copy route needs a copy, edit and restore by hand, which this role does not do. The mutants below were traced against the fixtures, not run. Proposed node (id by the Lead): a mutant runner for Python targets with `--root`, sha256 restore and a control run, as mutate_once.py does for Go.

## Findings

F1 (fix before merge, does not block alone) DUPLICATION. go_checks.py:179 copies the install line of analyze (go_checks.py:106) and go_checks.py:180-181 copy the go_metrics build of metrics (go_checks.py:126-128). Both copies leave out the `.exe` suffix that both originals carry. Input: `go_checks.py crap4go` on Windows. Output: `go install` writes `crap4go.exe`, line 182 runs `<tmp>/crap4go`, execute raises `cannot run`, exit 2. The same happens to `metrics` on line 185. The job is local false and CI runs on ubuntu, so today nothing breaks, but the commit's `axis 1: covered -- ... reuses ... the go install pin form of analyze and the go_metrics build of crap; no second copy` is not true. The `similar:` claim does not match the diff. Smallest fix: one `install_tool(package, folder) -> path` helper (lines 106-108) and one `build_metrics(helper, folder) -> path` helper (lines 126-128), called by analyze, metrics and crap4go_findings.

F2 (fix before merge) Error direction. go_checks.py:172 does `rows["rows"][key]["ceiling"] = 0` with no guard. Input: a budgets.json without `crap_limit`. Output (run in the trail): `KeyError: 'crap_limit'`, a traceback and exit 1, which this tool's docstring defines as "finding". The spec wants 2 (cannot judge). Its neighbour cognitive_args (go_checks.py:77-84) catches `(KeyError, TypeError)` and raises Refuse. Smallest fix: do the same here.

F3 (fix before merge) Tests. (a) Row 4 (test_go_checks.py:124) declares a rename `main -> mainx` in crap4go output. The test body (test_go_checks.py:131) never applies it: it matches `old.startswith("main  ")` and empties the crap4go text. So the row is the empty-output row under a false label. The rename itself would give 2 findings (exit 1), not exit 2. (b) Traced mutant `if not c4 or not gm` -> `if not c4` (go_checks.py:156) survives every row, because no row empties the go_metrics output. With an unparsable go_metrics output the job would then print N `go_metrics absent` findings (exit 1) instead of exit 2. Smallest fix: replace row 4 with an explicit `empty` parameter for each side, giving two rows: crap4go empty -> 2 and go_metrics empty -> 2. Then drop the special case at line 131.

F4 (fix this round, finding against the spec, the Lead's) The cross-check compares complexity and CRAP but not coverage. C4_ROW reads crap4go's `Cov%` column (`[\d.]+%`) and throws it away, and GM_ROW skips `covered h/a`. For complexity 1, CRAP = 1 + u^3 (u = uncovered share), so up to u = 0.368 the CRAP difference stays within 0.05. For complexity 2, the limit is u = 0.232. Witness (trail): crap4go `f ... 1 75.0% 1.0` against go_metrics `f crap 1 (complexity 1, covered 4/4)` gives `[]`. So a go_metrics coverage-attribution bug on a small or fully covered function is invisible. In the K6 report, 11 of 31 factory functions are at 100.0% and 2 are at CC 1. The `protects` text is honest about what is compared, but coverage attribution (attribute() in go_metrics) is the part most likely to drift. Smallest fix: capture `covered (\d+)/(\d+)` in GM_ROW and the `Cov%` group in C4_ROW. Then compare `abs(100*h/a - cov) > 0.05 + 1e-9` (crap4go prints one decimal), plus one fixture row. Choosing that is the Lead's call: the dispatch named only complexity and CRAP.

F5 (non-blocking) The commit message names axis 1 and the tier but no AR-n. The diff touches AR-28 (no green on an unknown: exit 2 on install, run, parse and go_metrics failures), and the C1-9 DoD asks the commit to name AR-28. Fix: name AR-28 in the squash message (PR 103 is squash-merged per W-569PGG).

F6 (non-blocking, a fix after the first push) mechanisms.json ci:go-crap4go `cost` says "the CI job time is not yet measured". The sibling rows name a run id. 2676d149 is not pushed (REST: `No commit found for SHA`). Executor: the PR 103 fix round puts the first CI run id and job time into the cost after the push.

## Seam and class notes

- Join by bare name and the multiset (edge 1): `scores` keys on the part after the last `.`, and go_metrics prints a method as `LINE:name` (go_metrics/main.go: `name = fmt.Sprint(...Line) + ":" + name`). Two functions with the same name can hide a divergence only when their whole (complexity, CRAP) records are swapped, which is a mislabel and not a numeric drift. A drift in one record changes the multiset (traced on the fixture's two `render`s). The crap4go Package column is ignored. The K6 report lists 31 distinct names, so today there are no duplicates. No finding.
- Tolerance (edge 3): crap4go `%.1f` errs by at most 0.05, and the code tests `> 0.05 + 1e-9`. Sorting the pairs is monotone under rounding, so pairs of equal complexity cannot cross. F4 covers the coverage blind spot.
- Exit-2 paths (edge 2): install, build and run failures go through require_success/execute -> Refuse -> 2. A nonzero crap4go exit is line 183. An empty parse on either side is line 156. A go_metrics exit outside {0,1} is line 186 (go_metrics die() exits 2 with an empty stdout, so line 156 catches it too: the line-186 mutant is equivalent in practice). The exception is F2.
- No trace (edge 4): crap4go runs in `<tmp>/factory`, the binaries go to `<tmp>`, and go_metrics is built with `-o <tmp>/metrics`. After a real run, `git status --porcelain --untracked-files=all` printed nothing.
- Budgets copy (edge 5): only the two ceilings are set to 0. `go_coverage` (floor 85) stays, and a coverage-floor finding line has no `::` and is not parsed. No finding.
- Fake pins: `k["cwd"] != str(tmp_path / "factory")` and `GOBIN != factory` also pass for the repo root. They are weak, not wrong. No fix asked.

## Spot-checks

- 31 of 31 rows and no duplicate names: crap4go-report.txt of the K6 run has 31 rows, all names distinct. Control: the same file shows `pageChecker.checkFile`, so the receiver form exists.
- crap4go lists every function: in the K6 report, 31 crap4go rows against go_metrics `62 findings` (two lines per function). This matches the builder's claim.
- The real job is green here: `crap4go: 0 findings`, 1.7 s warm.
- Traced mutants against the 7 rows: dropping `len(a) != len(b)` -> row 6 (`extra` absent) kills it; dropping `x[0] != y[0]` -> row 2 (CRAP unchanged at 12) kills it; `if not c4` -> row 4 kills it; dropping the c4 returncode check -> row 7 kills it; removing `sorted` -> row 1 kills it (fixture order of the two `render`s differs); removing the `rsplit` -> row 1 kills it (`pageChecker.checkFile`); tolerance 0.05 -> 0.4 -> row 3 kills it; removing the ceiling zeroing -> the fake's json_ceilings assert kills it; `not gm` dropped -> survives (F3); the line-186 check dropped -> survives, equivalent (see above).
- Hygiene: LF on the base and on the head (`file`), ASCII. The commit has no Cyrillic.

## Trail

- Read: dispatch c4g.head; notes.md and crap4go-report.txt, go_metrics-limit0.txt of measure/runs/20261215-crap4go-k6-trial; owner-words W-566PGG and W-567PGG; the full diff; go_checks.py 1-260; ratchets.guarded; mutate_once.py; go_metrics/main.go (functions, score, judgeFile, die, main); budgets.json rows; ci.yml matrix; spec part 2 C1-9 rows.
- `python -B -m pytest -q forge/tests/test_go_checks.py` -> `47 passed in 16.21s` (control, GOTOOLCHAIN=go1.26.12, venv v12).
- `time python -B forge/tools/go_checks.py crap4go` -> `crap4go: 0 findings`, `real 0m1.700s`; then status printed nothing.
- `python -B forge/tools/mutate_once.py --root /home/user/wt/t-10304PGG --target forge/tools/go_checks.py ...` -> `probe: expected one Go package directory and one Go source file` / `outcome: invalid`, exit 2; status clean.
- F2 witness: root scratchpad/t-10305PGG-1/r with budgets that lack crap_limit -> `KeyError: 'crap_limit'`, exit 1.
- F4 witness: `cross_findings` on two synthetic rows -> `[]`; control with crap4go CRAP 1.2 -> `['f: crap4go [(1, 1.2)], go_metrics [(1, 1.0)] (complexity, CRAP)']`.
- `gh api repos/.../commits/2676d149/check-runs` -> `No commit found for SHA: 2676d149` (422): no CI run to read.
- `universality.py --base 134d2a16` -> `not judged here: python 3.13, basis 3.12` (CI's).
