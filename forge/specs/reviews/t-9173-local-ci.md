ci-local: blocker -- ci.py, pre-push and the tests row hold the spec, but the crap row runs the `tests` command under coverage without reading `local` (N1), so the whole test set can still run before a push

# Critic t-9173: review of d4df1e6 (base 35de7bd), FORGE_CI_LOCAL and the `local` row key

failure_class: spec -- the dispatch gave ci.py's run path as the only road to the `tests` command; forge/tools/crap_ratchet.py::tests_command is a second reader of that row, and it sits outside the builder's owns.

## Edges 1 to 10 of the spec
- edge 1 (a `local` that is not a boolean is refused with exit 2, naming the row and `local`): held -- probe (c); test_ci_local_not_boolean_refused
- edge 2 (a value other than `1` runs every row): held -- probe (d) with `0`, ``, `true`, `1 `; rows None and "0" of test_ci_local_false
- edge 3 (`--only` of a local-false row prints the skip line and exits 0): held -- row 4 of test_ci_local_false; trace of run_all: `only` passes the built-id check, the skip `continue` comes before the job, and the not_built line is printed only when `only` is None
- edge 4 (matrix and check ignore the key and the variable): held -- probe (a): byte-identical stdout and $GITHUB_OUTPUT; `matrix()` and `check()` never read `local`
- edge 5 (every row local false with the variable set prints only skip lines and exits 0): held -- row 5 of test_ci_local_false
- edge 6 (the skip line is printed with the job lines; a not_built row never prints it): held -- probe (f); row 6; the `state != "built"` `continue` comes before the skip check
- edge 7 (the variable goes into the child's environment only): held -- probe (e); test_pre_push_run_ci_sets_local_flag asserts both the child value and an untouched os.environ
- edge 8 (tests): held -- see note S1 on the three new tests in place of rows in the existing tables
- edge 9 (at most 14 net nonblank lines): held -- 5 net nonblank lines under forge/tools and forge/hooks (8 added, 3 removed)
- edge 10 (text with a backslash is written with Edit or Write): held -- the `\n` escapes in the hook stub and in the row helpers reached the diff as literal escapes (no real newline inside a string)
- one road (Q12): finding N1 -- the crap row reaches the `tests` command without going through the `local` key
- VARIETY: held -- an unknown `local` value is refused like any other malformed field (the spec's choice, exit 2, naming the row); an unknown variable value takes the safe way (every row runs)
- DUPLICATION AND CONSISTENCY: none found: I grepped `ci-jobs`, `ci.load`, `parse_rows` and `FORGE_CI_LOCAL` over forge/tools, forge/hooks, forge/tests and .github. The N1 fix must reuse one predicate, not copy it (see N1)
- CODE QUALITY: finding N2 (the docstrings of ci.py and run_ci do not mention the new behaviour); no new function, no nesting over 3 levels, no dead branch
- tests (Q5): fit -- one row per input class, every expected value sourced to this dispatch, no duplicate row; red-before established by tracing the base code (S2)
- ratchet rows: none added or raised
- architecture: N3 (the commit names no AR-n; AR-27 is touched)
- class completeness: I walked the readers of forge/ci-jobs.json (ci.py, crap_ratchet.py, size_ratchet.py, ci.yml, test_budgets.py) and the roads to the `tests` command (ci.py run_all, crap_ratchet default_road). crap_ratchet is the one sibling left open: N1

## Findings
N1 (blocks the merge) -- forge/tools/crap_ratchet.py::tests_command (and default_road). The `crap` row of forge/ci-jobs.json (`crap_ratchet.py --list`) is local true, so it still runs under pre-push. When coverage is importable and any function's complexity puts it above the limit (c <= 20 < c^2 + c, true for any c >= 5), default_road runs `coverage run -m pytest forge/tests -q -p no:cacheprovider`. That is the whole test set under coverage, taken from the `tests` row, and the row's `local: false` is never read. Witness: with FORGE_CI_LOCAL=1, `crap_ratchet.tests_command('.')` returns `'forge/tests -q -p no:cacheprovider'` (probe N1 below). On this machine the road is closed today only because coverage is not installed (`check_coverage -> coverage not importable`). One `pip install -r forge/ci-requirements.txt` (coverage==7.17.5 is listed there) brings back the slow push of L-93, now under coverage. This breaks the owner's W-282 statement "locally before a push the whole test set does not run".
Fix, in exact words:
- (1) forge/tools/ci.py: add above run_all `def skipped_here(r):` followed by `    return r.get("local", True) is False and os.environ.get("FORGE_CI_LOCAL") == "1"`, and make run_all's condition `if skipped_here(r):`.
- (2) forge/tools/crap_ratchet.py::tests_command: after the `cmd = ...` line add `if ci.skipped_here(row): raise NotJudged("tests row is local: false; Actions runs it")`. The crap row then prints `not judged: ...` and exits 3, which reads `not judged here: crap` locally and is never green, while Actions (no variable) still measures coverage.
- (3) forge/tests/test_ratchets.py::test_tests_command: add one row, a built pytest `tests` row with `"local": False`, expected crap.NotJudged under `monkeypatch.setenv("FORGE_CI_LOCAL", "1")` (the table takes a `local_env` column or a separate row-level setenv).
The fix needs forge/tools/crap_ratchet.py added to the owns. The net line count stays inside edge 9: about 9 of 14.

N2 (fix before merge, non-blocking) -- forge/tools/ci.py module docstring (the usage block) and forge/hooks/git/pre-push::run_ci docstring. Neither says that a `local: false` row is skipped under FORGE_CI_LOCAL=1, or that run_ci sets the variable. Someone reading `ci.py -h` sees "run built rows" while `tests` is silently not among them before a push. Fix: add to ci.py's docstring after the usage lines the line `A row with "local": false is not run when FORGE_CI_LOCAL is exactly 1 (pre-push sets it): one "not run here: <id>" line, no verdict; matrix and check ignore both.`. In run_ci's docstring add `The child gets FORGE_CI_LOCAL=1: a local-false row runs on Actions only (W-282).`. That is one more nonblank line under forge/tools.

N3 (fix before merge, non-blocking) -- the commit message of d4df1e6 names no AR-n invariant. The skip line touches AR-27 (an unknown never passes and is reported by name; three outcomes): a skipped row is neither green nor red, and it is named. Fix: the fix-round commit message carries `AR-27: a local-false row under FORGE_CI_LOCAL=1 is named by its "not run here" line, neither green nor red; Actions judges it (W-282)`.

## Seam and class notes
- S1 (edge 8, existing tables): the builder added three tests rather than rows in test_ci_run_all, test_ci_matrix and test_ci_rows_refused. Each is justified, so this is not a finding:
  - test_ci_run_all has no environment column, and adding one would change every existing row, which the spec forbids.
  - test_ci_matrix is fixed on the OLD list.
  - test_ci_rows_refused asserts only the path, and edge 1 also requires `row a` and `local` in the message.
- S2 (red-before): the hand-back I was given has no red-before line (a request to the Lead: attach it). By tracing the base code at 35de7bd, every new row is red:
  - parse_rows refuses any row with a `local` key (exit 2), which fails the LOCAL rows, the matrix test and the not_built row.
  - The base refusal text `row 0 must hold exactly ...` holds neither `row a` nor `local`.
  - Base run_ci passes no variable, so the stub exits 1 and run_ci returns non-None.
- S3: job_env copies os.environ, so FORGE_CI_LOCAL=1 reaches every job's subprocess. That is what makes the N1 fix (2) work through ci.py's own run path.
- S4 (exclusion that stays): the `tests` row is local false, carried by the owner's word W-282 (01.12.2026), quoted in the ci.py comment as "owner 01.12.2026". Actions runs it: probes (a) and (b).

## Spot-checks
- The builder says "test_budgets.py has no ci.py run-path table". Verified: its only hits are size-ratchet fixtures that write `[{"id": ...}]` (test_budgets.py rows near `ci row with no id`). Positive control: the same grep finds the run-path tables in test_ratchets.py.
- The negative claim "no other reader refuses the new key" (probe g) was checked with the same grep shape; it found ci.py, crap_ratchet.py and size_ratchet.py as positive hits.
- Mutation probe: `probe: none -- no mutation runner with --root exists in forge 2 (tool: none yet)`. Killing power by trace:
  - The predicate `== "1"` turned into `!= "0"` is killed by row 2 (env None expects FAIL).
  - The default `True` turned into `False` is killed by row 1 (expects `ok   a`).
  - `is False` turned into `not ...` is an equivalent mutant: any non-boolean is refused in parse_rows.

## Probes (a) to (g)
The script is scratchpad/t-9173-c1/probe.py. It makes direct calls of ci.main; job runs are replaced or use scratch lists, so no real job is started.
- (a) matrix on the real list with the workflow's arguments (`--github-output F --base-fallback origin/main`):
  ```
  var=None code=0 tests_in_ids=True count=12
  var='1' code=0 tests_in_ids=True count=12
  stdout byte-identical: True | github-output byte-identical: True
  {"count": 12, "include": [{"id": "tests"}, {"id": "lint"}, ... {"id": "rates"}], "not_built": ["pages", "w1"]}
  ```
- (b) `--only tests` with the variable unset, subprocess.run replaced: `code=0 out='ok   tests\n' started=['python -B -m pytest forge/tests -q -p no:cacheprovider']`. The workflow path still starts the tests command, and run_all's read agrees: the skip needs both `local is False` and the variable equal to `1`.
- (c) `local` = "false", 0, None, "true", 1: each gives `code=2` and `cannot judge: ...c.json: row a local must be a JSON boolean`.
- (d) a local-false row (exit 1) under the variable set to `0`, ``, `true` or `1 `: each gives `code=1 out='FAIL t (exit 1)\nnot built: 0\nfailed: t'`. The control, `1`, gives `code=0 out='not run here: t (local: false; Actions runs it)\nnot built: 0'`.
- (e) read pre-push::run_ci: `env=dict(HIO.genv(), FORGE_CI_LOCAL="1")`, a new dict over forge/hooks/_io.py::genv, which drops every `GIT_*` key. os.environ is not written, and the test asserts `"FORGE_CI_LOCAL" not in os.environ`. Held.
- (f) a not_built row with `local: false` and the variable set to 1: `code=0 out='not built: 1 (t)'`, with no skip line and no green. With `--only t`: `code=2 cannot judge: --only t: not a built row of the list`.
- (g) readers of forge/ci-jobs.json:
  - ci.py::parse_rows: the only closed key set; it now allows `local`.
  - crap_ratchet.py::tests_command: through ci.load, so it accepts the key, but it ignores `local` (N1).
  - size_ratchet.py::ids: reads `id` only.
  - ci.yml: reads matrix output only.
  - test_budgets.py: size fixtures.
  Nothing refuses the new key.
- probe N1: `FORGE_CI_LOCAL= 1 | tests_command -> 'forge/tests -q -p no:cacheprovider'` and `check_coverage -> coverage not importable (python -m pip install -r forge/ci-requirements.txt)`.

## Re-run of the narrow target
`python -B -m pytest forge/tests/test_ratchets.py forge/tests/test_hooks.py -q -k "ci or pre_push" -p no:cacheprovider`, tail:
```
.................                                                        [100%]
89 passed, 378 deselected in 102.82s (0:01:42)
exit 0
```
The builder reported 92 passed because their run also included test_budgets.py. This run left that file out, as the dispatch's test line does.

## Trail
- Read:
  - the dispatch d-crit-9173.txt 1-17 and the spec d-local-ci.txt 1-23
  - `git diff 35de7bd d4df1e6` (whole)
  - forge/tools/ci.py (whole)
  - forge/tests/test_ratchets.py 352-370 and 380-550
  - forge/tools/crap_ratchet.py 1-30 and 150-249
  - forge/hooks/git/pre-push 325-345
  - forge/hooks/_io.py::genv
  - .github/workflows/ci.yml 25-80
  - forge/tools/size_ratchet.py::ids
  - forge/ci-jobs.json
  - forge/ci-requirements.txt
  - the frame spec 20261125-forge2-light-factory-spec.md, the AR lines
- Ran:
  - `git status --porcelain` (empty), `git log`, `git diff --numstat`, `git ls-files --eol` (index lf, unchanged)
  - greps for `FORGE_CI_LOCAL`, `ci-jobs`, `ci.load` and `import ci`
  - `python -c "import coverage"` (ModuleNotFoundError)
  - the probe script
  - the crap tests_command probe
  - the narrow pytest target above
  - `python -B forge/tools/refs.py check` after the commit
