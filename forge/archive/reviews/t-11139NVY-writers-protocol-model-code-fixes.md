# Re-review t-11139NVY: the fixes of review t-11137NVY (L-677NVY, node A)

Reviewed: `git diff 754b0a1e..436c80d8` on `w/t-11134NVY` (byte-equal to `fix-A.diff`), and sections 5 and 6 of the spec as the
Lead edited them. What the first verdict called fit was not reviewed again.

## Verdict

- F1: fixed -- `forge/tools/tlc.py`, `STATES` and `problems`; the early stop is RED, exit 1; the full run is 14 `ok`, exit 0
- F2: fixed -- `forge/tests/test_tlc.py::test_run_list_joins_its_files`, the `else` branch and `ALL`; all named deletions turn it red
- F3: fixed -- `test_run_verdict` calls `tlc.problems`, listed in forge/TESTING.md; the two tests through `tlc.main` are plain
- `forge/tools/tlc.py`: fit_with_fixes -- N2, a docstring line, not blocking
- `forge/tests/test_tlc.py`: fit -- 11 passed; the eight rows equal section 6 in order and value
- spec sections 5 and 6: fit_with_fixes -- they say what the verdict's fixes say; one sentence credits a trail with more than it holds (N1), not blocking
- overall: fit_with_fixes -- 0 blocking, 2 small text fixes (N1, N2)
- beyond the fixes: no new function, state or write path in `tlc.py`; its one new branch is the one F1 ordered. In the test, `BOTH` and the changed form of `cov` serve the ordered rows
- class completeness: F1 walked over early stop, no closing line, a closing line cut inside, a progress line only, `1,000` left, a control with 7 left and with none; F2 over both lists and over the Worklist module
- Q1, Q2: the unknown count is red for a main run, never green
- Q5 tests: 105 test lines against 158 code lines over origin/main; no duplicate row. The dropped refusals (download, absent jar file, unknown run, cap) are named in section 6 as having no row; each still gives exit 2 and one line (Trail)
- Q6: none found: the fix extends `STATES`, no second reader of TLC's output
- Q7: none found: `problems` is 13 lines, nesting 1
- Q9: none in the diff
- Q10 VARIETY, Q12, factory node: not touched, a forge tool; one road for every row
- otherwise: a main run whose closing line has another form reads as "an unknown number of states left", red
- probe: 7 mutants, 7 killed, control green before and after; by a script on a scratch copy as the dispatch orders, not `mutate_once.py`
- replacement texts: N1, N2 re-read; not re-read: none

## Findings

**N1, not blocking, the Lead's file. `forge/specs/20261226-writers-protocol-spec-model.md`, section 6, end of the paragraph on
`test_a_doubt_is_exit_2_and_one_line`.** It says review t-11137NVY drove each of the four refusals without a row by hand
"(its Trail)". That Trail holds a bad URL and the cap; it has no `--jar` naming an absent file (only a folder) and no unknown run
name (only an empty one). I drove those two here. Replace the clause with: `reviews t-11137NVY and t-11139NVY drove them by hand
(their Trails).`

**N2, not blocking. `forge/tools/tlc.py:6`.** The edit left one docstring line of 194 characters among lines of about 120. Reflow:

```
end (TLC's closing line with 0 states left on queue) and each action of its `fires` list made at least one step. A
`control` run must end with exit 12 (TLC's exit for a broken invariant) and TLC naming the row's `invariant` and no other.
```

These two lines replace lines 6 and 7; the words do not change.

## Spot-checks

- Spec against code: the lines of `STATES` and `problems` in section 5 equal the file's.
- The one table is for a listed function: forge/TESTING.md has the `tlc.problems` line in the main checkout. The worktree's copy
  is older and lacks it; the merge brings the two together.
- `test_a_doubt_is_exit_2_and_one_line` loops over three calls. That is what the first verdict and section 6 ask, so no finding.
- Not checked: the pull request's CI run, which the first verdict already names as owed.

## Trail

Read: the diff, review t-11137NVY, `tlc.py` and `test_tlc.py` whole; the spec's sections 5 to 12 and its diff to the worktree's
copy; forge/TESTING.md. Copies and scripts: scratch folder `t-11139NVY-1` (`c/`, `mut.py`).

F1, `python -B forge/tools/tlc.py --run journal-main` with `JAVA_TOOL_OPTIONS=-Dtlc2.TLC.stopAfter=<n>`:

```
n=1  RED journal-main: 7841 distinct states, 1.7 s -- not searched to the end: 6091 states left on queue     exit 1
n=2  RED journal-main: 23995 distinct states, 2.8 s -- not searched to the end: 13833 states left on queue   exit 1
```

The full command: 14 `ok` lines, exit 0 (`journal-main` 36271, `journal-life` 34323, `worklist-main` 58504, `worklist-lock` 13322
distinct states). `tlc.problems` called directly:

```
main, no closing line / cut inside it / progress line only -> not searched to the end: an unknown number of states left on queue
main, 1,000 left                                           -> not searched to the end: 1,000 states left on queue
control, 7 left / no closing line                          -> []
```

F2 and F3, `python -B -m pytest -q forge/tests/test_tlc.py` on the copy; control `11 passed`, before and after:

| mutant | result |
|---|---|
| `LineKept` out of `journal-main.cfg`; out of `journal-life.cfg` | 1 failed, each: `Right contains one more item: 'LineKept'` |
| `RecordKept` out of `worklist-lock.cfg` | 1 failed |
| `Accept` out of the `fires` of `journal-life` | 1 failed: `['Dispatch', ...] == ['Accept', ...]` |
| the queue check off | 2 failed, the two new rows |
| a missing closing line read as 0 | 1 failed, the row of no closing line |
| a control judged by the queue too | 1 failed, the last row |

Refusals with no row, driven by hand:

```
--jar <absent file>    tlc: cannot judge: no jar: [Errno 2] No such file or directory: ...   exit 2
--run nope             tlc: cannot judge: no run nope in runs.json                           exit 2
cap lowered to 1 s     tlc: cannot judge: journal-main: TimeoutExpired                       exit 2
download refused       tlc: cannot judge: no jar: <urlopen error refused>                    exit 2
```

After the runs the copy equalled the worktree's files; the worktree: `git status --porcelain` empty, HEAD 436c80d8.
