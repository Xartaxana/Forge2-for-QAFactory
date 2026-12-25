# Plan review: the forge suite runs once a CI run (t-11040BVV, L-561LOQ)

critic, plan gate, 25.12.2026. Reviewed: forge/specs/20261225-ci-tests-once-draft.md with its section 11. No code exists yet.

**plan N1: fit_with_fixes** -- the road works as written when its real command strings are run on small tests; five fixes to the draft, F1 to F3 before the builder starts. Blocking findings: 0.

## Findings

F1. **T3 checks only the green side of the real `run` string.** Draft line 215 (T3), against line 141. Severity: fix before dispatch.
The draft names "tests green though the suite failed" as its second worst error, and its guard is "`run` is one command, no `&&`, `;` or pipe". No row checks that guard. T1 row 2 uses a fake feed; T3 runs the real string on a passing test only. Probe: the drafted string on a failing test exits 1; the same string with ` ; true` added exits 0. T1, T2 and T3 would all stay green while `tests` could never be red again. Fix: replacement text R1, part (b).

F2. **The feed repeats the steps of `crap_ratchet.py::run_coverage` (lines 203-210), and nothing notices when the two drift.** Draft line 215. Severity: fix before dispatch.
Ruling Q1 a accepts the second place; this does not reopen it. T3 only asserts that one file's line list is not empty, which a partly wrong copy also passes. The two roads can be compared directly: on one small test my probe got 49 files from each and equal data. Fix: R1, part (a).

F3. **A revert of N1 cannot go green, and the draft's door does not open it.** Draft line 134. Severity: fix before dispatch (one edge row; no code).
`ci.py check` parses the BASE list with the tree's own ci.py. After N1 is on `main`, a pull request that reverts it runs the old ci.py against a base list holding `feed`: `Refuse`, exit 2, the `list` job is red, so all-green is red. The door the draft gives, "merge main in", brings N1 back. Reproduced on today's ci.py: `row 3 must hold exactly card, command, id, state (and optionally local, runner, group, setup)`. Fix: add R2 to section 4, and the same sentence to the pull request text.

F4. **The measuring step has an old expectation and a moving run A.** Draft lines 236 and 243. Severity: fix before the measurement.
The expected saving (140 to 155 s) comes from run 50703182770. Run 51711926961 (main 10403a39) has tests 202 s and crap 318 s; their ci.py steps take 182 s and 295 s. If the fed entry costs about what crap costs today, `suite` is about 318 s and the saving about 200 runner-seconds (estimate, not verified). "Newest green on main" has also moved, to 51716238373 (1a9a0474). Fix: name run 51711926961 as run A, as the dispatch does, and replace the expected numbers. If N1's branch merges a newer `main` first, use the green run of that merged commit and write down its id.

F5. **Three statements to correct.** Severity: fix in the same edit.
- Lines 75-76: "if there is one data file, `combine` fails" is false. With a test that starts no child there was one data file, and `after` exited 0 with a json. `combine` fails when there is NO data file (suite killed by signal 9: `run` 137, `after` 1, "No data to combine"). The direction stays safe. Replace with R3.
- Line 99: "after each row that RAN" does not say what the receiver does when the source did not run because a token had no value (`fill` returned None, exit 3). Say: "a source whose command is None never ran: `close_feed` is not called and the receiver keeps its own command". No row of today's list meets this.
- Line 175: live protection can be read. `gh api repos/<owner>/<repo>/branches/main` shows `contexts: ["all-green"]`; rulesets are empty. Replace the "not measured" text with this.

Note for step 4 of N1 (not a finding on the design): the `cost` cell of `forge/ci-jobs.json` in forge/mechanisms.json, which N1 edits, says "35 today: 34 built, 1 not_built". The list holds 33 rows, all built. Correct the count in the same edit.

## Replacement texts

R1 (T3, from "Then, in cwd ci.ROOT" to the end of the item):
> Then, in cwd ci.ROOT: (a) a tmp test that starts one child, `forge/tools/ci.py matrix`; with `{share}` = one folder of tmp_path and `{module}` = `pytest <that file> -q -p no:cacheprovider`, `before`, `run` and `after` each exit 0, and `crap.read_cov(<share>/cov.json, ci.ROOT)` equals `crap.read_cov(crap.run_coverage(ci.ROOT, "<that file> -q -p no:cacheprovider", <a second existing folder of tmp_path>), ci.ROOT)`, with `["forge/tools/ci.py"][0]` not empty; (b) a tmp test that fails, in a third folder: after `before`, `run` exits 1.

R2 (a row of section 4):
> | N1 is reverted later | the old ci.py's `check` reads the base list, refuses `feed`, exit 2: the pull request stays red, and merging main in does not help. Door: one pull request removes only the `feed` key from the list (ci.py stays; `crap` then runs its own command); the code of ci.py may go in a later one | the pull request text |

R3 (lines 75-76):
> `combine` is unconditional here: it also succeeds on one data file. It fails when the run left none (a killed suite); then no json appears and `crap` is red (loud, never green).

replacement texts: R1, R2, R3 re-read; not re-read: none

## Edges of section 4, each judged

- suite red never gives a green crap: correct. Pytest exits 1, 2 and 5 pass through and crap exits 3 with `not judged: tests exit N`; exit 3 is red on Actions (ci.py line 289).
- pytest's own exit through the shell prefix and `coverage run`: correct. Plain and instrumented exits are equal: 0, 1, 2 (collection error), 5 (no tests), 137 (killed).
- json absent, empty, malformed, `{}`: correct, exit 2 with either tests exit. `{"files": {}}` with tests exit 0: exit 3, red on Actions.
- `after` fails: correct. tests keeps its verdict; crap has no command, exit 3, red.
- children's coverage reaches the json: correct. The child ci.py has 124 executed lines; the data equal those of run_coverage.
- T3 inside the instrumented suite: safe. Nested under an outer coverage run, both inner and outer keep the child's 124 lines.
- `before` fails: correct. tests runs plain; crap's own road calls the same two functions, so a coverage fault is red there too and no lasting silent double run follows.
- `--only crap`, `--only tests`: correct by design (both rows must be in `todo`), T1 rows 5 and 6.
- `--local`, FORGE_CI_LOCAL=1, pre-push: correct. `open_feeds` returns empty when `here` is true; pre-push sets the variable.
- `ci.py check` against a base with no `feed`: correct, the key is optional and no row is deleted. The opposite direction is F3.
- ci.py names no job: correct. The Grep of the DoD gives 0 hits today, and the planned constants add none.
- ci.yml needs no edit: correct. With `group` on both rows, `matrix` gives one entry `suite` with go and pip true, and `--only suite` expands to tests and crap. ci.yml holds no word `suite`. The one required check is `all-green`, so the vanished names `tests` and `crap` hold nothing up.
- five keys: each is needed. `before` joined to `run` would make a coverage fault the tests verdict; `after` joined to `run` would hide pytest's exit; `row` and `command` are the link and the receiver's options. No smaller object keeps I1.

## Verdict lines

- fit to the spec (L-561LOQ, dispatch): fit
- readers: fit -- ci.load and ci.expand readers (crap_ratchet, dispatch) use only id, command, state, local and entry_of; the pinned group set in test_ci_real_list_setup is in N1
- tests: fit_with_fixes -- F1, F2; T1's exits 5 and 6 do tell the two roads apart, and T1 row 2 catches an `{exit}` fixed at 0; no duplicate row; volume within the 50 to 60 code lines, estimate
- premises: fit_with_fixes -- F4, F5
- forks: fit -- Q1 a, Q2 a, Q3 b agree with the evidence; go-cover is 127 s in the named run
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F2; no other second implementation (Grep `coverage` in forge/tools/ci.py: 0; in crap_ratchet.py: many)
- CODE QUALITY: fit -- run_all is 14 of 20 today, measured; new branches go to helpers
- one road: fit -- forge CI layout; the key names no language or project
- factory node: not applicable -- nothing under factory/
- architecture: fit -- AR-9 and AR-20 named; F3 is a missing door; no ratchet row is raised
- VARIETY: fit -- a failed preparation falls back to each row's own command and prints it
- otherwise: fit -- tried: `before` fails (own commands), `after` fails (red), suite killed (red), a misspelt token such as `{shar}` (the path does not exist, the command fails, red), a list reverted (F3)
- class completeness: axes walked: exit codes (0, 1, 2, 5, 137, -9), json states (absent, empty, malformed, no files, zero files), data files (none, one, two), run modes, direction of version skew (new code on an old list, old code on a new list); neighbours: the go-test and go-crap pair, dropped by ruling Q3
- probe: none -- plan gate, no new behaviour in the tree

## Premises the draft leaves as estimates

1. coverage passes pytest's exit through: holds. 2. `combine -q` and `json -q` exist in 7.17.5: hold. 3. run_all complexity 14: holds. 4. Draft size: 26,525 bytes, under the cap. 5. Code 50 to 60 lines: not checkable before the build. 6. Seconds of `suite`: only the CI run shows it (F4). 7. Base: HEAD 37662680, origin/main 1a9a0474; the files N1 owns, crap_ratchet.py and .github do not differ between them.

## Trail

Read whole: the draft, forge/tools/ci.py, forge/ci-jobs.json, forge/tools/crap_ratchet.py, .github/workflows/ci.yml. In part: forge/tests/test_ratchets.py (1-75, 136-164, 375-789), forge/TESTING.md rule 6, five rows of forge/mechanisms.json. Not run: the whole suite, any CI run.

Probe scripts: /tmp/claude-0/s/784289618776/scratchpad/t-11040BVV-1 (`probe.py`, `lists.py`), the draft's four strings verbatim, cwd the repository root, coverage 7.17.5:

```
green   plain 0   before 0  run 0    after 0  crap 1    ci.py lines 124   datafiles 2
red     plain 1   before 0  run 1    after 0  crap 3    not judged: tests exit 1
nochild plain 0   before 0  run 0    after 0  crap 1    datafiles 1
notests plain 5   before 0  run 5    after 0  crap 3    not judged: tests exit 5
syntax  plain 2   before 0  run 2    after 0  crap 3    not judged: tests exit 2
kill    plain 137 before 0  run 137  after 1  No data to combine; crap 2 absent or unreadable
```
(crap 1 on the green rows is expected: one small test covers almost nothing.)

```
absent|empty|bad|nofiles, tests exit 0 and 1 -> 2 cannot judge: coverage JSON ...
zero exit=0 -> 3 not measured ...; zero exit=1 -> 3 not judged: tests exit 1
as drafted, red test: 1      edited '; true', red test: 0
nested: in 124, outer 124    both roads: files 49 49 equal True
[{'id': 'suite', 'go': True, 'pip': True}] (['tests', 'crap'], [])
branches/main: "contexts":["all-green"]   rulesets: []
run 51711926961: tests 202, crap 318, go-cover 127, go-windows 329
```

Control: `python -B -m pytest -q -p no:cacheprovider forge/tests/test_ratchets.py -k "ci_ or coverage or tests_command"` -> `109 passed, 118 deselected in 3.35s`.
