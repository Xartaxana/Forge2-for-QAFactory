# Draft: the forge suite runs once a CI run, under coverage, and feeds crap (t-11040BVV, record L-561LOQ)

designer: forge/specs/20261225-ci-tests-once-draft.md (waits for Lead acceptance and a plan critic before any dispatch)
manifest-skip: carry -- forge CI layout card, no old-forge carry row
manifest-skip: factory invariants (factory/RULES.md) -- no node writes under factory/
status: drafted; forks Q1-Q3 in section 9, each with a recommendation; the draft is written on the recommended options

## 1. Goal, scope, invariants

Goal: on Actions the `tests` and `crap` rows share one matrix entry. The suite runs once there, under coverage: its exit is the
`tests` verdict, its json feeds `crap_ratchet.py --coverage-json F --tests-exit N`. Everywhere else each row runs its own command.

The road, in one paragraph. A row may carry a new optional key `feed`. It sits on the row that RECEIVES (here `crap`) and names
the row it is fed from (here `tests`) and the commands of the fed run. When one ci.py run on Actions holds both rows, ci.py makes
a temporary folder, runs the feed's instrumented command in place of the source row's command, runs a second command that turns
the data into the file, and runs the receiver with the folder's path and the source's exit code. The file travels inside one
ci.py process and one runner: no artifact, no new job, no edit of `.github/workflows/ci.yml`.

Non-goals (brief): no new CI job or gate; no change of what `tests` or `crap` judge; no edit of crap_ratchet.py; no change of the
grouping of other rows; no path filter.

variety: none -- forge CI layout; no factory project, language or harness passes through it. The key is read by name, never by
a language or tool name; the Go pair can carry the same key later (section 8).
project differs / free agent / otherwise-table of a factory node: not applicable, no factory node.

Invariants, each with its check in the builder's DoD (section 6):
- I1 the `tests` verdict is pytest's exit, never the exit of a coverage step. Check: T1 rows 2 and 3.
- I2 `crap` is never green from a red suite or from an absent, empty or malformed json. Check: T1 rows 2 and 3, and the existing
  `test_coverage_input` rows (exit 2 on such a file).
- I3 the feed is taken only on Actions, not under --local or FORGE_CI_LOCAL=1, and only when both rows are in the run. In every
  other case each row runs its own `command`, as today. Check: T1 rows 5 to 8.
- I4 ci.py names no job id and no job command (TESTING.md rule 6) and imports the standard library only (test_hooks.py::_push68
  copies it alone). Check: DoD Grep.
- I5 one verdict line per row, `failed: ...`, exits 0, 1 and 2, and the rule "exit 3 is red on Actions" are unchanged. Check: the
  existing `test_ci_run_all` table, unedited and green.
- I6 the `command` of `tests` and of `crap` is byte-unchanged: crap_ratchet.py::tests_command reads the first and requires its
  `python -B -m pytest ` prefix. Check: DoD git diff.
- I7 `ci.py check` is unchanged; the first comparison with a base list that has no `feed` key passes.
AR touched: AR-9 (each new refusal names the row and the allowed form); AR-20 (no ratchet raised: `crap_limit` stays 20).

Checks this spec adds, their owner and class: the `feed` shape refusal: data (code), shape. The `feed.row` refusal: data (code),
xref. T3 (the real row's commands work): data (code), xref. Nothing else is judged anew.

## 2. The row fields (forge/ci-jobs.json)

`feed`: an object with exactly these five keys, each a non-empty string.

| key | meaning | run when |
|---|---|---|
| `row` | id of the source row | -- |
| `before` | prepares the folder; non-zero exit: the feed is not taken | first, before any row |
| `run` | runs in place of the source row's `command`; its exit is the source row's verdict | at the source row's turn |
| `after` | makes the file from the data; its exit is never the source's verdict | right after `run`, red or green |
| `command` | runs in place of the receiver's own `command` | at the receiver's turn |

Tokens, beside today's {base}, {head}, {range}:
- `{share}`: the feed's temporary folder, new in every run (all four commands);
- `{module}`: the source row's `command` after its leading `python -B -m ` (`run` only), so pytest's arguments stand once;
- `{exit}`: the source row's exit code (`command` only).

The two rows after the change (`tests` gains only `group`; `crap` gains `group` and `feed`):

```json
{"id": "tests", "command": "python -B -m pytest forge/tests -q -p no:cacheprovider", "card": "C1-6", "state": "built", "local": false, "group": "suite"},
{"id": "crap", "command": "python -B forge/tools/crap_ratchet.py --list", "card": "C1-3", "state": "built", "group": "suite",
 "feed": {"row": "tests",
  "before": "python -B -c \"import sys; sys.path.insert(0, 'forge/tools'); import crap_ratchet as c; c.check_coverage(); c.write_rc('.', sys.argv[1])\" {share}",
  "run": "COVERAGE_CORE=sysmon python -B -m coverage run --rcfile={share}/rc -m {module}",
  "after": "python -B -m coverage combine -q --rcfile={share}/rc && python -B -m coverage json -q --rcfile={share}/rc -o {share}/cov.json",
  "command": "python -B forge/tools/crap_ratchet.py --list --coverage-json {share}/cov.json --tests-exit={exit}"}},
```

Why these commands: they are the steps of crap_ratchet.py::run_coverage, in its order. `before` calls the two existing functions
`check_coverage` and `write_rc`, so the coverage config keeps ONE home. `sysmon` is the core `step` sets. `combine` is unconditional here: it also succeeds on one data file. It fails when the run left none (a killed suite); then no json appears and `crap` is red (loud, never green). `--tests-exit=` is joined with `=` because an exit can be
negative. Neither row has a `setup` key, so the entry keeps both go and pip, as today. The rest of the list is untouched. The
`crap` row may stand on one line, as the file's other rows do.

## 3. forge/tools/ci.py

- `OPTIONAL` gains `"feed"`; the text of `check_fields` reads "(and optionally local, runner, group, setup, feed)".
- Constants: `FEED = {"row", "before", "run", "after", "command"}` and `MODULE = "python -B -m "`.
- `check_feeds(rows, where)`, called by `parse_rows` right after `check_groups`. It raises `Refuse` (exit 2) in two cases:
  - `"%s: row %s feed must hold exactly %s, each a non-empty string"`: `feed` is no object, has another key set, or holds a
    value that is not a non-blank string. `"feed": null` is refused too (test `"feed" in r`, not `r.get("feed")`).
  - `"%s: row %s feed row %s must be a built row above it in the same group, fed to one row only"`: the source is unknown, is not
    built, stands at or below the receiver, is in another entry (`entry_of`), or already feeds an earlier row. The same refusal,
    with the ending `, its command starting with %r` (MODULE), when `run` holds `{module}` and the source's command lacks it.
  Split the source test into a helper if the function's complexity goes above 10. A not_built receiver is checked the same way.
- `put(text, share, **more)`: replaces `{share}` and each `{name}` of `more`. `fill` stays as it is and is applied after `put`.
- `shell(cmd, base, here)`: the one `subprocess.run(cmd, shell=True, cwd=ROOT, env=job_env(base, here)).returncode`; run_all's
  inline call moves here.
- `open_feeds(todo, top, base, here)` returns `{source id: (receiver row, folder)}`:
  - empty when `not on_actions()` or `here` is true;
  - for each row of `todo` with a `feed` whose `row` is also in `todo`: make the folder `<top>/<receiver id>` and run `before`;
    exit 0 takes the feed; any other exit prints
    `feed not taken: <source> -> <receiver> (before exit <n>): each row runs its own command`, and the feed is left out.
- `close_feed(r, code, feeds, cmds, base, head, here)`, called after each row that RAN (a source whose command is None never ran: `close_feed` is not called and the receiver keeps its own command): when `r["id"]` is in `feeds`, run
  `after`, print `feed <source> -> <receiver>: after exit <n>  <s.s> s`, then set `cmds[receiver id]`:
  - `after` exit 0: `fill(put(feed["command"], share, exit=str(code)), base, head)`;
  - any other exit: `None`. The existing rule "no command is exit 3" then prints `FAIL <receiver> (exit 3)` on Actions, the exit
    crap has today when its own coverage report fails.
- `run_all`: inside `with tempfile.TemporaryDirectory(prefix="ci-feed-", ignore_cleanup_errors=True) as top:` build
  `feeds = open_feeds(...)` and `cmds = {row id: filled command}` (a source row of `feeds` gets `fill(put(feed["run"], share,
  module=...), base, head)`, every other row `fill(r["command"], base, head)`); the loop reads `cmds[r["id"]]`. After the
  verdict lines of a row it calls `close_feed`. The `skipped_here` branch, the verdict lines, `tree_note` and the exits stay.
  `ignore_cleanup_errors`: a leftover file must not turn a green run red. run_all is about 14 of the limit 20 (counted by
  reading, estimate): put new branches in the helpers, not in it.
- Module docstring: one sentence on `feed` ("on Actions, a row with a `feed` is fed by its source row's one run; elsewhere each
  runs its own command") and the three tokens. `import tempfile`.
- Unchanged: `entries`, `expand`, `selected`, `matrix`, `check`, `resolve_base`, `default_base`, `job_env`.

Code estimate: 50 to 60 nonblank lines.

## 4. Edges

| edge | what happens | held by |
|---|---|---|
| suite red | `FAIL tests (exit N)` with pytest's whole output in the log; `after` still runs; crap gets `--tests-exit=N`, judges complexity, prints `not judged: tests exit N`, exit 3, red on Actions (as today) | T1 row 2; `test_crap` row "tests exit 1" |
| `after` fails, json absent | tests keeps its verdict; crap is not started, `FAIL crap (exit 3)` | T1 row 3 |
| json empty or malformed after `after` exit 0 | crap exit 2 `cannot judge: coverage JSON ...`, red | existing `test_coverage_input` |
| stale json of another run | impossible: a new folder in every run | section 3 |
| coverage not installed or the config not written | `feed not taken`; tests runs plain and gets its true verdict; crap runs its own command (exit 3, red on Actions, as today) | T1 row 4 |
| `--only crap` | its own command, its own coverage run, as today | T1 row 5 |
| `--only tests` | the plain command, no coverage | T1 row 6 |
| `--only tests,crap`, `--only suite`, no `--only`, on Actions | the feed is taken | T1 row 1 |
| run off Actions with no local flag | both rows run their own commands, as today | T1 row 7 |
| `--local`, FORGE_CI_LOCAL=1, pre-push | tests: `not run here`; crap: its own command, `not judged here` when a function needs coverage; no feed even with GITHUB_ACTIONS=true | T1 row 8, `test_ci_local_false` |
| the matrix | both rows are in the entry `suite`, one runner, one ci.py process; the json never leaves it | `test_ci_every_built_row_in_one_entry` |
| exit precedence | run_all still returns 1 when any row failed, 2 only before any row runs | I5 |
| `ci.py check` | the base list has no `feed`; no row is deleted, so no `retire-job` line is owed | I7, DoD |
| pre-push's ci.py call | no `--only`, FORGE_CI_LOCAL=1: no feed. The pushed tree's own ci.py reads its own list | I3 |
| an old ci.py reading a new list | exit 2 "must hold exactly". ci.py and the list land in ONE commit. A branch behind main that runs `check` against new main sees it; the door is known: merge main in | N1 is one commit |
| `crap` removed from the list later | `tests` has no key about it and runs plain | the key sits on the receiver |
| N1 is reverted later | the old ci.py's `check` reads the base list, refuses `feed`, exit 2: the pull request stays red, and merging main in does not help. Door: one pull request removes only the `feed` key from the list (ci.py stays; `crap` then runs its own command); the code of ci.py may go in a later one | the pull request text |

Direction of error. The `tests` verdict now comes from an instrumented run and crap's input from another row, both more
consequential than before.
- Worst: crap green on data of a red or partial suite. Guard: the exit is passed by ci.py from the process it ran, never read
  from a file, and `after` failing leaves no command to run.
- Second: tests green though the suite failed. Guard: `run` is one command, with no `&&`, `;` or pipe after pytest.
- Accepted: a test that passes only under coverage, or fails only under it, is judged under coverage alone. Today a failure
  under coverage already turns crap red, so the red side is no stricter. The green side loses the plain run on Actions; a plain
  run stays available by `--only tests`. The goal of L-561LOQ chooses this.
- Cost: the `tests` verdict appears in the log later than today (record L-561LOQ measured about 140 s), and a re-run of a red
  crap repeats the suite, as crap's own run does today.

Adversarial inputs (rows of T1 and T2): a feed naming itself, a row below, a row of another group, an unknown row, a not_built
row; two receivers of one source; an extra key; an empty string; `null`; `{module}` with a source that is no `python -B -m`.

## 5. Readers

The Lead's brief gave no readers list beyond its `given:`. Searched by Grep over READER_ROOTS less RECORDS and forge/archive,
pattern `ci\.py|ci-jobs|crap_ratchet|coverage-json|tests-exit|ci:tests|ci:crap|ci-only`; and `ci\.(load|parse_rows|run_all|
check_fields|OPTIONAL|entries|expand)\b|OPTIONAL` over tools, hooks and tests (14 lines, positive control: ci.py's own two).

Changed names: the key `feed`; the group `suite`; the matrix entry names `tests` and `crap` (gone, replaced by `suite`).
- .github/workflows/ci.yml: reads the entry id, runner and flags -> unchanged. It must not name a group: Grep `\bsuite\b` over
  .github/workflows: 0 (control `matrix\.id`: 2).
- crap_ratchet.py::tests_command (`ci.load`, the `tests` row's `command`, `state`, `local`) -> unchanged (I6). Its functions
  `check_coverage` and `write_rc` gain a caller in the list's data; T3 fails if either is renamed.
- dispatch.py ci_lines, with_ci_run, ci_only_lines (`ci.load`; `id`, `command`, `state`, `local`) -> unchanged; ci_named goes
  through `ci.expand`, so `--only suite` names both rows.
- size_ratchet.py::ids reads row ids -> unchanged: a group owes no mechanism row.
- ratchets.py, refs.py, landing.py, factory_build.py, forge/hooks/_io.py: base resolution or comments only -> unchanged.
- forge/hooks/git/pre-push::run_ci -> unchanged (section 4).
- forge/tests/test_ratchets.py::test_ci_real_list_setup pins the set of real groups -> N1 adds ("suite", "ubuntu-latest").
  test_ci_setup_steps_in_workflow and test_ci_every_built_row_in_one_entry read the real list and stay green unedited;
  test_ci_real_list_local_false_set too (`local` untouched).
- forge/tests/test_quality_ratchets.py, test_hooks.py, test_dispatch_*.py, test_budgets.py: own fixtures -> unchanged.
- forge/TESTING.md rule 6 -> N1, one sentence. Rule 8 and rule 7 -> unchanged (the row keeps its id and `local`).
- forge/mechanisms.json rows ci:tests, ci:crap, forge/ci-jobs.json, forge/tools/ci.py -> N1 (section 6). The rows that mention
  "the CI `tests` job" (two detectors) -> unchanged: the row id still names it.
- forge/calibration.md check 40, CLAUDE.md (`local` key), forge/COORDINATOR.md -> unchanged.
- all-green and branch protection: all-green is the one required check by forge/TESTING.md; live protection was 403 at the
  group change -> environment check is outside this role's tools -- a tier with Bash is needed. If it named `tests` or `crap`,
  a pull request would wait for a check that never reports.

Blind spots: transitive -- modules importing ci are the ones above. Built path -- `ci.LIST_REL` (ci.py, dispatch, crap_ratchet),
literal in size_ratchet. Pinned value -- the group set (one test, N1). Short stem -- `tests`, `crap`, `suite` owe nothing. Prose
out of scope -- forge/specs, archive, logs. Stale base -- `base: unknown -- no shell in this role`; the Lead states it at dispatch.

## 6. Builder card

### N1 -- one suite run feeds two rows (owns: forge/tools/ci.py, forge/ci-jobs.json, forge/tests/test_ratchets.py, forge/TESTING.md, forge/mechanisms.json)

Do, in one commit:
1. ci.py: section 3.
2. ci-jobs.json: section 2, the `tests` and `crap` rows only.
3. TESTING.md rule 6, after the `group` and `setup` sentence: "A row may carry `feed` (on Actions its source row of the same
   group runs once, by the feed's command, and hands its file and exit to this row; elsewhere each row runs its own command)."
4. mechanisms.json, `cost` values: ci:tests "one matrix job per run, ..." -> "one row of the `suite` matrix entry per run
   (forge/ci-jobs.json::tests group), run there under coverage by the crap row's `feed`; ...", the rest kept; ci:crap "one
   matrix job per run, ..." -> "one row of the `suite` matrix entry per run (forge/ci-jobs.json::crap group), fed by the tests
   row's run; ...", the rest kept; forge/ci-jobs.json "optional `group` and `setup` keys" -> "optional `group`, `setup` and
   `feed` keys"; forge/tools/ci.py: the new nonblank count in place of 319, by the command that row names.
5. test_ratchets.py: the rows below, and the group set of `test_ci_real_list_setup`.

test: (strongest first, written top-down; stop when the test lines reach the code lines)
- T1 `test_ci_feed`, one table through `go(...)`, `expected from:` this draft's section 4. Rows a (source) and b (receiver) in
  group g. a's own command exits 5 and b's own exits 6, so the printed exit tells which road ran. The feed: `before` exits 0;
  `run` writes `x` into `{share}` and exits 0; `after` renames `x` to `y`; b's fed command exits 0 when `y` exists and `{exit}`
  is `0`, else 4. No `{module}`. Helper scripts are small .py files under tmp_path. Rows:
  1. Actions, `--only g` -> exit 0, `ok   a`, `feed a -> b: after exit 0`, `ok   b`;
  2. `run` writes `x` and exits 1 -> exit 1, `FAIL a (exit 1)`, `FAIL b (exit 4)`;
  3. `after` exits 2 -> exit 1, `ok   a`, `FAIL b (exit 3)`;
  4. `before` exits 1 -> `feed not taken: a -> b (before exit 1)`, `FAIL a (exit 5)`, `FAIL b (exit 6)`;
  5. `--only b` -> `FAIL b (exit 6)`, no `feed`;
  6. `--only a` -> `FAIL a (exit 5)`, no `feed`;
  7. GITHUB_ACTIONS unset, no `--only` -> `FAIL a (exit 5)`, `FAIL b (exit 6)`, no `feed`;
  8. Actions with `--local`, a `local: false` -> `not run here: a`, `FAIL b (exit 6)`, no `feed`.
- T2 rows added to `test_ci_group_refused`, each exit 2 and `row b`: an extra key; an empty `after`; `null`; `row` = b itself,
  `zz`, a row below, a row of another group, a not_built row; `{module}` in `run` with a source command that is no
  `python -B -m`. Two receivers b and c of one source: exit 2, `row c`. Accepted: the valid pair, exit 0.
- T3 `test_ci_real_feed` (skipped on Windows: `run` sets a variable the POSIX way; `importorskip("coverage")`): the real list's
  `crap` row. Assert its fed command starts with its own `command` and holds `--tests-exit={exit}`. Then, in cwd ci.ROOT: (a) a tmp test that starts one child, `forge/tools/ci.py matrix`; with `{share}` = one folder of tmp_path and `{module}` = `pytest <that file> -q -p no:cacheprovider`, `before`, `run` and `after` each exit 0, and `crap.read_cov(<share>/cov.json, ci.ROOT)` equals `crap.read_cov(crap.run_coverage(ci.ROOT, "<that file> -q -p no:cacheprovider", <a second existing folder of tmp_path>), ci.ROOT)`, with `["forge/tools/ci.py"][0]` not empty; (b) a tmp test that fails, in a third folder: after `before`, `run` exits 1. (Plan review R1: part (a) catches a drift between the feed's strings and `run_coverage`, part (b) a `run` string that hides the suite's exit.) This is the one witness that the data strings work before the first CI run.

DoD:
- `python -B -m pytest -q -p no:cacheprovider forge/tests/test_ratchets.py -k "ci_ or coverage or tests_command"` green, tail
  pasted, T3 shown as passed and not skipped.
- `python -B -m pytest -q -p no:cacheprovider forge/tests/test_hooks.py -k "pre_push_ci or pre_push_run_ci or dirty_main"` green.
- `python -B forge/tools/ci.py matrix` pasted: one entry `suite` with go and pip true, no entry `tests` or `crap`.
- `python -B forge/tools/ci.py check --base origin/main --head HEAD` after the commit: exit 0, pasted.
- `python -B forge/tools/ci.py --local --head HEAD` after the commit: exit 0, `not run here: tests`; crap `ok` or `not judged here`.
- `python -B forge/tools/crap_ratchet.py --local --list`: the complexity of each touched function reported, none above 20.
- I4: Grep `crap|pytest|coverage|suite` in forge/tools/ci.py -> 0 hits (control: Grep `feed` -> hits).
- I6: `git diff origin/main -- forge/ci-jobs.json` pasted: two rows changed, both `command` values equal.

## 7. The measuring step (Lead, after the build; the builder never starts CI)

Unknown of the brief: runner-seconds of the two entries. Nothing in N1 rests on the number; it decides only whether the saving
is as claimed.
- Run A: run 51711926961 on main 10403a39 (tests 202 s, crap 318 s; plan review F4). If N1's branch merges a newer `main`
  first, run A is the green `ci` run of that merged main commit, its id written down.
- Run B: the first green `ci` run of N1's pull request, its id written down.
- Seconds per job, both runs: `gh api 'repos/<owner>/<repo>/actions/runs/<id>/jobs?per_page=100' --jq
  '.jobs[]|[.name,((.completed_at|fromdate)-(.started_at|fromdate))]'`.
- Compared: A `tests` + A `crap` against B `suite`. The difference is the saving. Runner speed varies, so also write one
  untouched pair, `go-race` in A and in B, beside it. The run's wall is the longest job of each.
- Expected (estimate, not verified): if the fed entry costs about what crap costs today, `suite` is about 318 s and the saving
  about 200 runner-seconds; no wall saving.
- Same verdict: B's log shows `feed tests -> crap: after exit 0`, `ok   tests` and `ok   crap`; the `complexity ... crap ...`
  lines of crap's `--list` are the same in A and B, apart from functions changed between the two commits. A lower coverage
  percent on an unchanged function means the fed run lost child data: stop and return the card.
- The two numbers and both ids go into the pull request text and into the closing note of L-561LOQ.
- If B shows `feed not taken`, the suite ran twice: the card is not done, though the run may be green.

## 8. Siblings: go-test and go-crap (reported, not widened)

The ci.py road serves them: they share the group `go-cover`, `feed` names no language, and `{module}` is optional. The Go side is
missing. go_checks.py `test` runs `go test -cover ./...` and prints findings; `crap` runs its own `go test -coverprofile` in two
modules (go_checks.py::judge) and has no option to take a profile and an exit. It would need both options, one profile per
module, and a `run` command that keeps go-test's verdict. That is a change of go_checks.py, outside this card's owns. What it
would save is unmeasured (the pair already shares one runner's build cache). See Q3.

## 9. Forks

Q1. Where do the commands of the instrumented run live?
- a) as data in the `feed` of forge/ci-jobs.json, `before` calling crap_ratchet's own functions by a `python -c` line. No edit
  of crap_ratchet.py. Cost: one long line of data that repeats the order of run_coverage's steps; T3 guards it.
- b) a new mode of crap_ratchet.py that runs the tests row with live output, writes the json and exits with pytest's exit; `run`
  becomes one short command. Cleaner to read, but edits a judge's file, and the `tests` verdict then passes through crap's code.
- c) a committed coverage config file. A second home for what `write_rc` holds.
Recommendation: a. The brief allows b only when a cannot be built, and a can.

Q2. The brief names ci.py, ci-jobs.json and their tests. The change makes a sentence of forge/TESTING.md incomplete and four
`cost` values of forge/mechanisms.json untrue.
- a) N1 owns both files as well. b) the Lead edits them in the records branch; main then holds untrue rows until it lands.
Recommendation: a. If another open pull request of this round edits forge/mechanisms.json, the later one merges main in.

Q3. The Go pair (section 8).
- a) a new work-list record: measure first what the second Go test run costs inside `go-cover`, then decide. b) nothing.
Recommendation: a, low priority.

No fork on ci.yml: it needs no edit.

Small choices closed by the designer (no design weight):
- the key sits on the receiver, so removing `crap` leaves `tests` whole; the group name is `suite`;
- the feed is Actions-only, so no local or Windows run changes and `COVERAGE_CORE=...` may stand as a POSIX prefix;
- `after` runs after a red suite too, so crap still shows its complexity findings, as today;
- a failed `after` does not fall back to crap's own run: it is red, as a failed coverage report is today;
- one source feeds one receiver; a chain (a receiver that is itself a source) is not refused and not tested, no row needs it.

## 10. Reading trail and facts

Read whole: forge/tools/ci.py, forge/ci-jobs.json, forge/tools/crap_ratchet.py, .github/workflows/ci.yml, forge/TESTING.md,
forge/budgets.json, forge/hooks/git/pre-push, forge/specs/20261220-ci-groups-draft.md, forge/specs/recon/20261220-ci-job-seconds.md,
the record L-561LOQ. In part: forge/tests/test_ratchets.py (the helpers and every ci test), forge/tools/dispatch.py (the CI
readers), forge/tools/go_checks.py (metrics, judge), forge/tools/ratchets.py (ROOTS, root rules), forge/mechanisms.json (the
`cost` values of the five rows). forge/tests/test_quality_ratchets.py by Grep only: it sets GITHUB_ACTIONS, names no ci.py.

Facts by reading, not run:
- the coverage options exist and read the json before `--tests-exit` (crap_ratchet.py::check_args), so an absent file is exit 2
  even after a red suite;
- run_coverage combines only when there is more than one data file, and calls pytest with the `tests` row's arguments;
- the clean_env fixture of test_ratchets.py drops COVERAGE_*, so a coverage run inside T3 does not mix with an outer one;
- seconds: runs 50703182770 (158 and 213) in the recon file; 135 and 275 (commit 3abd2987) in the record's note.
Estimates, not verified, each with its command: `coverage run -m pytest` passes pytest's exit through and `combine -q`, `json -q`
exist in coverage 7.17.5 (T3 shows the green side; `python -B -m coverage combine --help`); run_all's complexity
(`python -B forge/tools/crap_ratchet.py --local --list`); this draft's bytes (`wc -c forge/specs/20261225-ci-tests-once-draft.md`).
Not measured here: any CI run, live branch protection.

## 11. Rulings of the coordinator (25.12.2026; an Architect session; decided by the Lead, until the owner's word)

- Q1: a. The commands live as data in the `feed` of forge/ci-jobs.json; crap_ratchet.py is not edited.
- Q2: a. N1 owns forge/TESTING.md and forge/mechanisms.json as well (only the sentences and `cost` values this change makes untrue).
- Q3: b, dropped knowingly, no record. The whole `go-cover` entry took 127 s on run 51711926961 of main 10403a39 (gh api .../actions/runs/51711926961/jobs); the second Go test run inside it shares the build cache, so its saving is a part of 127 s and does not pay a change of go_checks.py now.
- Plan review forge/specs/reviews/20261225-t-11040BVV-plan-review.md (fit_with_fixes, 0 blocking), fixes applied by the coordinator in this file: R1 in T3 (the drift comparison and the failing test), R2 as a row of section 4 (the revert door), R3 on `combine`, F4 in section 7 (run A is 51711926961), F5 in section 3 (`close_feed` and a source that never ran). Two more for the builder: live branch protection was read by the critic (`gh api repos/<owner>/<repo>/branches/main`: required contexts `["all-green"]`, no rulesets), so the "not measured" words of sections 5 and 10 are superseded; and in step 4 of N1 the `cost` cell of the `forge/ci-jobs.json` row of forge/mechanisms.json says "35 today: 34 built, 1 not_built" while the list holds 33 rows, all built: correct the count in the same edit (count it by the command that cell names).
- Q2 amended at the dispatch: `dispatch.py new` refused forge/mechanisms.json (`held: forge/mechanisms.json by t-11038JHC (open)`, another session's task). N1 does NOT own or edit forge/mechanisms.json: step 4 of N1 is left out, and the `cost` cells it names (ci:tests, ci:crap, forge/ci-jobs.json with its row count, forge/tools/ci.py's line count) go as one work-list record for the Lead, a held path (COORDINATOR, No tails). forge/TESTING.md stays in N1.
