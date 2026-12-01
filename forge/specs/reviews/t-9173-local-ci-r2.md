ci-local-r2: fit_with_fixes -- N1 to N3 are fixed and nothing local runs the whole test set any more; the DATA form of N1 also takes crap's coverage-free complexity part out of pre-push (N4, fix before merge, non-blocking; the choice is the Lead's)

# Critic t-9173 round 2: re-review of the fix diff f3d14ea..2e595c2 (3a03439 fix round, 2e595c2 one-byte restore)

## Findings of round 1
- N1: fixed: forge/ci-jobs.json row `crap` now carries `"local": false`. Under FORGE_CI_LOCAL=1 ci.py prints `not run here: crap (local: false; Actions runs it)` (probe a). No other built row starts pytest over forge/tests (probe b), so no local road to the whole test set is left. The cost of the DATA form is N4.
- N2: fixed: forge/tools/ci.py module docstring, line after the usage block, word for word as round 1 gave it. forge/hooks/git/pre-push::run_ci docstring, last line: `The child gets FORGE_CI_LOCAL=1: a local-false row runs on Actions only (the owner's word of 01.12.2026).` Round 1 asked for `(W-282)` at the end. The builder wrote the date instead, and this dispatch's probe (e) forbids an owner-word id. That is not a finding.
- N3: fixed: the commit message of 3a03439, line `N3: AR-27: a local-false row under FORGE_CI_LOCAL=1 is named by its "not run here" line, neither green nor red; Actions judges it (W-282)`. That is round 1's text word for word after the `N3: ` label (probe f).
- border: no. The diff adds no function to the product, no branch, no state and no write path. It adds one data key, two docstring lines and one test function, test_ci_real_list_local_false_set, which reads data and asserts a set. 2e595c2 restores only the space in `ci = os.path.join` (run_ci now reads as at f3d14ea apart from the docstring line).

## New findings
N4 (fix before merge, non-blocking; the decision is the Lead's) -- forge/ci-jobs.json row `crap` (`"local": false`) together with forge/tools/crap_ratchet.py::scan.
- What the local run gave: crap's complexity part is judged always and needs no coverage (module docstring; scan: "the complexity part below never waits on the coverage part (exit 1 beats 3)"). A function with complexity c > 20 is red even at 100% coverage (CRAP >= c > limit 20), so crap exits 1. Before 3a03439, pre-push's ci.py printed `FAIL crap (exit 1)` and refused the push. That check took 3.4 s here (measured below).
- What happens now: under FORGE_CI_LOCAL=1 the row is skipped whole. A pushed head that adds a function of complexity 21 prints `not run here: crap` and the push goes through.
- When it is caught: only Actions catches it, and ci.yml runs `on: push`, so that is after the push has landed. On a direct push of w/<x> to main, the red lands on main.
- What is lost locally: only the coverage part was the whole test set. This part is lost with it, and no other row judges complexity (lint is pyflakes, clone is clones).
- Fix, in exact words (round 1's helper form, which keeps the complexity part local):
  - (1) forge/ci-jobs.json: drop `, "local": false` from the `crap` row.
  - (2) forge/tools/ci.py: add above run_all `def skipped_here(r):` and `    return r.get("local", True) is False and os.environ.get("FORGE_CI_LOCAL") == "1"`, and make run_all's condition `if skipped_here(r):`.
  - (3) forge/tools/crap_ratchet.py::tests_command: after the `cmd = ...` line add `if ci.skipped_here(row): raise NotJudged("tests row is local: false; Actions runs it")`.
  - (4) forge/tests/test_ratchets.py::test_ci_real_list_local_false_set: change the expected set to `{"tests"}` and the comment to `the one row that runs the test set (tests) is local false; crap reads it through ci.skipped_here`.
  - (5) forge/tests/test_ratchets.py::test_tests_command: add one row, a built pytest `tests` row with `"local": False` under `monkeypatch.setenv("FORGE_CI_LOCAL", "1")`, expected crap.NotJudged.
- If the Lead keeps the DATA form instead, the loss is to be named as an exclusion that stays, with its carrier (the owner's word, quoted).

## Other verdict lines
- one road (Q12): held. The only roads to the `tests` command are ci.py run_all and crap_ratchet default_road. Both are now closed locally by the one key `local` of the job list, and both stay open on Actions (probe c).
- VARIETY: unchanged from round 1. An unknown `local` value is refused with exit 2. An unknown FORGE_CI_LOCAL value runs every row.
- DUPLICATION AND CONSISTENCY: none found. I grepped `pytest`, `tests_command`, `crap_ratchet` and `ci-jobs` over the tools of every built row. Positive control: the same grep hits crap_ratchet.py and size_ratchet.py. The new test repeats `r.get("local", True) is False` from ci.py::run_all inside an assertion. It is not a reader on the run path. Under N4's fix it stays one form, through ci.skipped_here.
- CODE QUALITY: none found in the diff. One 3-line test function, no nesting.
- tests (Q5): fit.
  - test_ci_real_list_local_false_set is one row with no subprocess. Its expected value is sourced to this dispatch.
  - It pins a data invariant that the owner's word carries; it is not a pin on role text or script source.
  - No duplicate row: test_ci_local_false and test_ci_matrix_ignores_local use scratch lists, not the real list.
- ratchet rows: none added or raised.
- architecture: AR-27 is named in 3a03439 (N3). No producer is removed: the crap row's reader still runs on Actions.
- hygiene: CRLF is kept. `git ls-files --eol` shows i/lf w/crlf for all four files, as at the base.
- class completeness: I walked every built row of the list (probe b) and the two roads to the tests command. N4 is a neighbour in the same row: the complexity part shares the crap row with the coverage part.

## Probes
- (a) `FORGE_CI_LOCAL=1 python -B forge/tools/ci.py`, its own exit code `exit=0`. Job lines:
  ```
  not run here: tests (local: false; Actions runs it)
  ok   lint
  ok   clone
  not run here: crap (local: false; Actions runs it)
  ok   size
  ok   universality
  not judged here: secrets
  ok   words
  ok   rule-cuts
  not judged here: worklist
  ok   refs
  not judged here: rates
  not built: 2 (pages, w1)
  ```
- (b) the built rows, one line each:
  - tests: pytest over forge/tests (local false).
  - lint: lint_ratchet.py, pyflakes over the roots and forge/tests, read statically; it starts no pytest.
  - clone: clone_ratchet.py, a clone scan.
  - crap: crap_ratchet.py --list, complexity always, plus `coverage run -m pytest` of the tests row's args when coverage is importable (local false).
  - size: size_ratchet.py, which reads the ids of ci-jobs.json only.
  - universality: universality.py; `pytest` appears only as a flagged-name example in its docstring.
  - secrets: secret_scan.py --range.
  - words: words.py check, which imports journal (journal's `pytest` hit is a DoD-span regex).
  - rule-cuts: rule_cuts.py.
  - worklist: worklist.py check, which imports journal and words.
  - refs: refs.py check, which imports ratchets and words.
  - rates: measure/tools/price.py check, which imports journal and ratchets.

  `grep -rlni pytest forge/tools forge/hooks measure/tools --include=*.py` gives crap_ratchet.py, journal.py and universality.py only. That run is its own positive control: it hits the one real runner, crap_ratchet. `grep -nci pytest forge/tools/ratchets.py` gives 0. No row besides tests and crap starts pytest or calls the tests row's command.
- (c) with FORGE_CI_LOCAL unset, `python -B forge/tools/ci.py matrix` (no arguments) gives `exit=0`:
  ```
  {"count": 12, "include": [{"id": "tests"}, {"id": "lint"}, {"id": "clone"}, {"id": "crap"}, ...], "not_built": ["pages", "w1"]}
  ```
  tests and crap are listed. `.github/workflows/` holds ci.yml only. `grep -rni "FORGE_CI_LOCAL" .github/` returns rc=1 (nothing). Positive control of the same form: `grep -rni "GITHUB_OUTPUT" .github/` returns rc=0 and hits ci.yml:40. ci.yml:64 runs `ci.py --only "$JOB_ID"` with no variable, so run_all's skip is not taken.
- (d) by reading. The test calls `ci.load(os.path.join(ci.ROOT, "forge", "ci-jobs.json"))`, and ci.ROOT is the tree that holds ci.py, so it reads the real list. It asserts set equality with {"tests", "crap"}. A third local-false row makes the set hold three ids, so the assertion fails. Either row losing the key drops it from the set, so the assertion fails. It passed in the narrow run below.
- (e) ci.py docstring: it matches run_all (the `== "1"` test, the `not run here: <id> (...)` print, `continue` with no ok, FAIL or failed entry), and matrix and check do not read `local` (round 1 probe a). run_ci docstring: it matches `env=dict(HIO.genv(), FORGE_CI_LOCAL="1")`. No owner-word id: `sed -n 1,20p forge/tools/ci.py | grep -nE "W-[0-9]+|owner"` returns rc=1, and `sed -n 329,334p forge/hooks/git/pre-push | grep -nE "W-[0-9]+"` returns rc=1. Positive control of the same form: `grep -cE "W-[0-9]+"` on the round 1 verdict gives 4.
- (f) `git log -1 --format=%B 3a03439` holds `N3: AR-27: a local-false row under FORGE_CI_LOCAL=1 is named by its "not run here" line, neither green nor red; Actions judges it (W-282)`. That is round 1 N3's fix text word for word.
- N4 witness:
  - `python -c "import coverage"` gives ModuleNotFoundError.
  - `time python -B forge/tools/crap_ratchet.py --list` gives `real 0m3.393s` and exit 3, with line 1 `not judged: coverage not importable (...)` and complexity rows judged.
  - ci.py::run_all prints `FAIL` on exit 1 and `not judged here` only on exit 3.
- probe: none -- no mutation runner with --root exists in forge 2 (tool: none yet); killing power of the new test is shown by trace (d).

## Re-run of the narrow target
`python -B -m pytest forge/tests/test_ratchets.py -q -k "ci or local" -p no:cacheprovider`, tail:
```
.....................................................                    [100%]
53 passed, 118 deselected in 7.97s
exit=0
```

## Trail
- Read:
  - the dispatch d-rerev-9173.txt 1-16
  - the round 1 verdict forge/specs/reviews/t-9173-local-ci.md (whole)
  - `git diff f3d14ea 2e595c2` (whole)
  - the messages of 3a03439 and 2e595c2
  - forge/ci-jobs.json
  - forge/tools/ci.py 1-20 and 133-160
  - forge/hooks/git/pre-push 329-345
  - grep of forge/tools/crap_ratchet.py (defs, coverage, NotJudged)
  - .github/workflows/ci.yml 1-30 and the ci.py lines
  - the imports of every built row's tool
  - forge/tools/lint_ratchet.py (grep)
- Ran:
  - `git log --oneline -4`, `git status --porcelain` (empty), `git ls-files --eol`
  - probes (a) to (f) above
  - the crap timing
  - the narrow pytest target
  - `python -B forge/tools/refs.py check` after the commit
