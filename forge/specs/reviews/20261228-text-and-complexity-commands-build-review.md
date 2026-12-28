# Build review: the cyclomatic check, the time limit and the blocker line; the list tools' fix commit (t-11304CWD)

Part A: t-11299CWD, branch w/t-11299CWD, head c80fd02e1, against sections 2, 3, 5 (F20, F21) and rows 5, 6 of section 4 of `forge/specs/20261228-text-and-complexity-commands-spec.md`.
Part B, `re-review: logic`: t-11293CWD, only commit 803a70dbc, against the eight fixes of `forge/specs/reviews/20261228-list-tools-texts-build-review.md`.

## Verdict lines, part A

- section 2 (`-cyclomatic`, `go_checks.py cyclomatic`): fit_with_fixes -- the behaviour is right on every input tried; the test cannot see the control's limit (finding 3)
- section 3 (error direction): fit -- a file that does not parse, no function, a helper that does not build, a helper folder that is absent, go absent: exit 2 each
- section 5 F20 (time limit): blocker -- the code does what the spec says; the critic's own rule still gives the whole run 300 s (finding 1)
- section 5 F21 (blocker line): fit_with_fixes -- `2 blockers` prints nothing, `non-blocker` and `blocker: none` print the line (finding 2)
- section 4 row 5 (both roads name the same functions): fit
- section 4 row 6 (`-profile` beside the flag, an empty module, at the limit and one above): fit

## Verdict lines, part B

- fix 1 (date test holds the clock): closed -- the review's text word for word; `day` and its three rows are gone; 3 passed
- fix 2 (`replaced title_ru` checked): closed
- fix 3 (`set --help` offers only `features:`): closed -- seen in the output; the spec's line is amended
- fix 4 (`known (<epic>: <its features>)`): closed -- `--feature planning` now shows that planning is an epic; spec and pin amended
- fix 5 (help of `--source`): closed -- `required; kind:value, the kinds stand in the line sources: below`
- fix 6 (retired feature refused, retired source not offered): closed -- both source refusals changed; the test covers the unknown kind, the other (no value) is seen by reading
- fix 7 (`set --question` prints the replaced one): closed -- walked by hand, below
- fix 8 (known keys in two refusals, docstring `W-n|D-n`): closed -- both refusals list the keys

## Findings, numbered

1. **BLOCKS. The new limit is longer than the time the critic's rule gives the whole run.** `forge/tools/mutate_once.py` `TEST_LIMIT_S = 300`; `.claude/agents/critic.md`, section Mechanical layer and probe, says `Bash timeout at least 300000 ms (control plus mutant; killed from outside, it cannot restore)`. That fitted 90 and 120 s: control plus mutant took at most 240 s. Now they may take 660 s. Input: a Go mutant that never ends, control 5 s, Bash at 300000 ms -> the shell ends the runner at 300 s, before go's own limit (300 s counted from the start of the test, after control and build). `finally` never runs and the mutant stays in the reviewed tree. This is the very case the limit is kept for. The spec named no reader of the number.
   Command: `grep -rn "300000 ms" .claude` finds that one holder.
   Fix, in `.claude/agents/critic.md`, in the same merge:
   - old: `Bash timeout at least 300000 ms (control plus mutant; killed from outside, it cannot restore)`
   - new: `Bash timeout 600000 ms, in the background if the control takes over 4 minutes (killed from outside, it cannot restore)`

   It adds 25 bytes. `rules_worker` in `forge/budgets.json` allows 50,000 and the files hold 49,954 (`wc -c CLAUDE.md .claude/agents/*.md`), so a longer text would turn the ratchet red.

2. **Fix before merge. The blocker line misses the plural and answers two denials.** `forge/tools/journal.py::BLOCKER`. Command: `python -B -c` with `journal.BLOCKER.search(n)`: `unfit, 2 blockers` -> no line; `non-blocker` -> line; `blocker: none` -> line. The spec's exception for `0 ` makes sense only for the plural. Measured over the live journals, read only, with the role a task had when its return was written: 751 critic returns, 387 give the line; with the pattern below 399. Of the 12 more (listed by the task's last role), 11 name open blockers, e.g. t-9694 `unfit, 7 blockers`, t-9826JGZ `unfit, 2 blockers`; one, t-9667, says `all blockers fixed`. No critic return holds `non-blocker` or `blocker: none` today.
   Fix:

   ```python
   BLOCKER = re.compile(r"(?<!\bno )(?<!\b0 )(?<!\bnon-)\bblockers?\b(?!: (?:none|0)(?:[,.;]|$))", re.IGNORECASE)
   ```
   Module docstring: ``A return whose note says `blocker` or `blockers` (not `no blocker`, `0 blockers`, `non-blocker`, `blocker: none`), on a task ...``. Two rows of the test are replaced:

   ```python
       ("critic", "s1", "unfit, 10 blockers", 1),
       ("critic", "s1", "no blocker, 0 blockers, 2 blocking, non-blocker, blocker: none, blockers: 0", 0),
   ```
   Spec, F21: `the word blocker or blockers, not preceded by no, 0 or non-, and not followed by : none or : 0`.

3. **Fix before merge. No row sees that the control runs at limit 0.** `forge/tools/go_checks.py::cyclomatic`. Probe: `write_budgets(folder, rows), SEEDED` -> `budgets, SEEDED`: 48 passed, **survived**. With that fault the fixture folder has no function over 15, so the command would answer exit 2 on every tree while the tests stay green. Fix in `forge/tests/test_go_checks.py::test_checks`, first lines under `if check == "cyclomatic":` of `command`:

   ```python
            if k["cwd"].endswith("go_control"):  # no function of the control is over the real limit: it is judged at 0
                with open(a[-1], encoding="utf-8") as fh:
                    assert json.load(fh)["rows"]["go_cyclomatic"]["ceiling"] == 0
   ```

replacement texts: 1 to 3 re-read; not re-read: none. 2 and 3 were run in a scratch copy of c80fd02e1: `test_go_checks.py` and `test_journal_dispatch.py -k "checks or blocker"`, 80 passed. Inputs of the pattern: `2 blockers`, `blocker: 0 tests for F1`, `blocker: none of the edges is judged` -> line; `blocker: none`, `blockers: 0; 3 fixes`, `non-blocker`, `0 blockers`, `no blocker`, `blocking` -> none. Text 1 is words only: its length is counted, nothing was run. The docstring and spec words of 2 are read only.

## Seam and class notes (standing questions)

- Fit to the spec (Q1): blocker -- by finding 1; the rest as written, except finding 2.
- Silent points (Q2): fit -- the line only for a task this session prepared is the dispatch's edge. Search over the journals: no critic return with a blocker belongs to a task prepared only in another session.
- Seams (Q3): fit -- additive; `git merge-tree --write-tree main <branch>` is clean for both branches.
- class completeness: fit_with_fixes -- helper builders: `crap`, `crap4go`, `cyclomatic` share `build_metrics`, and `crap4go` now shares `write_budgets`. Hint lines after a return: `trail_lines`, `next:`, `LATE_RETURN`, unchanged; the new line stands between the first two. Time limits (searched `timeout=` in forge/tools and measure/tools): only `mutate_once.py` limits a test run; its outside reader is finding 1.
- Tests (Q5): fit_with_fixes -- finding 3; expected values come from the spec. 62 test lines against 119 code lines (`git diff --numstat`). No duplicate row found in the three files.
- DUPLICATION AND CONSISTENCY (Q6): fit -- none found: grepped `cyclomatic %d`, `budgets0`, `go_control`; the finding line, the zero budget and the fixture path each stand once.
- CODE QUALITY (Q7): fit -- changed functions read, all under 60 lines and 3 levels; the helper judged by its own binary: 0 findings, coverage 228/254; `go_checks.py cognitive`: 0 findings.
- Hygiene (Q8): fit -- no package file touched.
- Ratchets (Q9): fit -- no row added or raised.
- Architecture (Q10): fit -- by reading, no AR-n is touched and none is named; the journal's record form is unchanged.
- VARIETY: fit -- the hint refuses nothing; the check blocks no stage.
- Role judgment in code (Q11): fit -- the line repeats a rule on the critic's own word; the accept or reject stays the Lead's.
- One road (Q12): fit -- forge tools only; no project or host name added.
- Factory node: not applicable.
- otherwise: fit_with_fixes -- a verdict word in the plural or denied -> 2; a mutant that never ends -> 1; a file under a build tag: the full run says `coverage missing`, exit 2, while the new road judges it, a difference in the strict direction (no non-test file of `factory/` has a tag today).
- Builder's `axis 1: n/a`: accepted for the command and the hint; for the time limit it missed the reader in finding 1.
- failure_class: spec (finding 1: the spec changed a number and named no reader of it).

## Spot-checks

- "The full run prints what it printed": helper built from the parent commit and from the head, on a scratch module with a method, a function literal, a generated file, a test file, testdata, vendor, a hidden folder and a nested module: output, error text and exit code equal byte for byte in five cases (plain, tag, package-level literal, broken file, skipped folders).
- Both roads name the same three functions there (`gen`, `5:Meth`, `lit`).
- "0 findings, 1190 and 23 functions": reproduced, 2.4 s.
- A cut run, in a scratch repository with the limits shortened: Go at 3 s with 60 s outside -> `panic: test timed out after 3s`, `outcome: invalid`; Python at 6 s -> `probe: ... timed out`, `outcome: invalid`; the file restored both times. The code that names the outcome is unchanged, so this is the outcome of before.
- Fix 7 by hand in a scratch list: equal question -> no line; another -> the old one whole, quotes kept; `--resolve` -> no line; over a resolved one -> printed with `resolved`. A record with no question before was not run (the scratch root has no project file); by reading, `if old` leaves it out. Readers of what `set` prints: the board calls `owner-set`, not `set`.

## Requests to the coordinator

- The tail of `go_checks.py staticcheck` is not in part A's witness; the critic does not run it.
- `gh pr list --head` is empty for both branches: no CI run to read. A draft pull request for each after the fixes.

## Trail

- Read: the spec; the earlier review; the list tools' spec; both diffs whole; `go_checks.py`, `mutate_once.py` whole; `go_metrics/main.go` whole; `journal.py` (notes, `judge`, `write`, the return road); `worklist.py` (the changed functions and their callers).
- Control: `test_go_checks.py`, `test_mutate_once.py`: 95 passed; `test_journal_dispatch.py -k "blocker or late_return"`: 6 passed; `go test -count=1 ./...` of go_metrics: ok; part B `test_words.py -k add_date_not_come`: 3 passed; `test_worklist.py -k "replaced or help or question or option or feature"`: 14 passed.
- Probes by `forge/tools/mutate_once.py`: control's limit -> `outcome: survived`; session filter of `blocker_lines` -> `outcome: invalid` (my `--old` did not match once); part B, question line -> `outcome: invalid` (`--test` without a name). The three tries are used up: the session filter is judged by reading (row `s0` of the test), part B by the runs above.
- After the runs `git status --porcelain` is empty in both worktrees, heads c80fd02e1 and 803a70dbc. All writes of the list tool went to the scratch folder.

Part A (t-11299CWD): blocker
Part B (t-11293CWD, 803a70dbc): fit
