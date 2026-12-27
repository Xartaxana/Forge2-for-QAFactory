# Review t-11137NVY: the runner, its test and the run list of the writers-protocol model (L-677NVY)

Reviewed: commit 754b0a1e on `w/t-11134NVY`, diff 9721dfb3..754b0a1e. Mechanical layer: `mech-A.txt` of the builder's round (14 ok lines, exit 0, 25 s; 15 tests passed).

## Verdict

- `forge/tools/tlc.py`: blocker -- a main run that TLC stopped before the end of its search is printed `ok`, exit 0 (F1)
- `forge/models/writers/runs.json`: fit -- 14 rows equal the spec's section 4 in order, kind, exit, invariant, `fires` and `says`
- modules and configurations: fit -- byte-equal to the spec by `mech-A.txt`; design not reviewed (non-goal)
- `forge/tests/test_tlc.py`: fit_with_fixes -- `LineKept` can leave a main configuration unseen (F2); its tables do not fit forge/TESTING.md item 2 (F3)
- `forge/ci-jobs.json` row `tlc`: fit -- command unchanged, no setup needed; not seen on a runner (Spot-checks)
- overall: blocker -- 1 blocking (F1), 2 to fix in the same round (F2, F3); failure_class: spec (section 5 orders the code of F1, section 6 the test of F2 and F3; the builder followed both)
- class completeness: siblings of F1 walked: early stop, output cut before and inside the coverage, a missing closing line, another `Error:` line, a killed java, an undecodable byte, the cap; of F2: all four main runs, both lists (`INVARIANTS`, `fires`)
- Q1 fit to the spec: the text of section 5 is built as written; it breaks its own line "every doubt is red or exit 2, never green" (F1)
- Q2 silent points: the three reported deviations go the safe way (Spot-checks)
- Q3 seams: names and paths of seams S1, S2 kept; `ci-jobs.json` and `mechanisms.json` untouched, as ruled
- Q4 class completeness: as above
- Q5 tests: 105 test lines against 108 added lines of `tlc.py` (155 over origin/main): fits; under 1 s; no duplicate row; no expected value copied from the code's output; F2, F3
- Q6 duplication and consistency: none found: grep `tla2tools|def sha256|urlopen` over `*.py` of forge/tools, forge/hooks, measure/tools, factory/tools hits only `tlc.py`
- Q7 code quality: none found: longest function `main`, 21 lines; nesting at most 3
- Q8 hygiene: no package file; the three files are LF in index and tree
- Q9 ratchet raises: none in the diff
- Q10 architecture, VARIETY: no factory axis touched; an unknown `kind` is exit 2, an unknown exit of TLC is red
- Q11: no role judgment moves into code
- Q12 one road: every run takes one road, its row is data; no language or project name
- factory node: not applicable, a forge tool
- otherwise: `kind` "x" and a list (exit 2); TLC's exits 1, 137, 150, 255 (red); jar a folder, a bad URL, wrong bytes (exit 2); TLC ends 0 without finishing (F1)
- probe: 5 kills, 4 survivors (three are F2, one is the runner's to catch), on scratch copies as the dispatch orders, so by a script and not `mutate_once.py`; more than three because each configuration was a separate edge; control run green (15 passed)

## Findings

**F1, blocking. `forge/tools/tlc.py::problems`, with `STATES`.** The runner takes exit 0 as "searched to the end". TLC also ends 0 when it was told to stop early, and it still prints "No error has been found". Input: `JAVA_TOOL_OPTIONS=-Dtlc2.TLC.stopAfter=1 python -B forge/tools/tlc.py --run journal-main`. Output: `ok journal-main: 7042 distinct states, 1.7 s`, exit 0; the full search has 36,271. TLC's own last line in such a run (stop after 2 s): `31611 states generated, 20576 distinct states found, 10260 states left on queue.` The same hole makes a cut output green: coverage lines alone, exit 0, give `ok journal-life: unknown distinct states`. The property would be called checked over a part of the states. Nothing sets this option today; the runner has the number that shows it and drops it.

Fix, in `tlc.py`:

```python
STATES = re.compile(r"^([\d,]+) states generated, ([\d,]+) distinct states found, ([\d,]+) states left on queue", re.M)
```

and in `problems`, before `fired`:

```python
    left = (STATES.findall(out) or [("", "", "an unknown number of")])[-1][2]
    if run["kind"] == "main" and left != "0":
        bad.append("not searched to the end: %s states left on queue" % left)
```

In `test_run_verdict`: a constant `DONE = "9 states generated, 3 distinct states found, 0 states left on queue.\n"` added to the output of the three main rows with exit 0, and one new row: both actions fired, `7 states left on queue`, exit 1. The spec's words "`unknown` when not found, never red" then hold for a control only.

**F2, same round, not blocking. `forge/tests/test_tlc.py::test_run_list_joins_its_files`.** It asks a main configuration only for the invariants some control names. No control names `LineKept`. Input: delete `LineKept` from `journal-main.cfg` or `journal-life.cfg`; the test stays at 15 passed. The runner cannot see it either: `journal-life` with no `INVARIANTS` at all printed `ok`, exit 0. The sibling list has the same gap: delete `Accept` from the `fires` of `journal-life`, 15 passed, because only the two `-main` runs are compared with `Next`. The rows are right today.

Fix: replace the assertion over a control's main runs by an `else` for main runs, and compare every main run's `fires`:

```python
ALL = {"MCJournal": ["UniqueIds", "GuardAtWrite", "ReadIsWriteOrder", "LineKept"],
       "MCWorklist": ["HoldRule", "NoReturnedHold", "EntryKept", "RecordKept"]}
...
        else:
            assert listed[r["run"]] == ALL[r["module"]]
...
        if r["kind"] == "main":
            ...
            off = "ReadUnlocked" if r["run"].endswith("-main") else "ReadUnlocked|Merge.*"  # the other two merge nothing
            assert sorted(r["fires"]) == sorted(a for a in set(actions) if not re.fullmatch(off, a))
```

**F3, same round, not blocking; the choice is the Lead's. `forge/tests/test_tlc.py`, `test_run_verdict` and `test_cannot_judge`.** forge/TESTING.md item 2 allows a table of cases only for a listed pure function. Both tables drive `tlc.main`, which reads files and starts a process, and no `tlc` line stands under "Layer-3 functions". The spec's section 6 ordered them so. Smallest fix: the Lead adds the line "`tlc.problems` (L-677NVY): a run's kind by TLC's exit by the invariant it names by the steps each action made by the states left; rows by those combinations", and `test_run_verdict` calls `tlc.problems` with those rows; the row about `State 2:` tests `evidence` and becomes one plain test through `main`. `test_cannot_judge` is a row per refusal of an I/O function: keep `hash`, `java` and `row` as one plain test at the door. If rows are cut, weakest first: `file` (the same `except` as `download`), `name`, `cap`. If the Lead rules the tables stay, the ruling belongs in forge/TESTING.md.

## Seam and class notes

- Node B copies action names and counts from here; F1 to F3 change none of them.
- The plan's ceiling of 120 s is held by no code: `CAP_S` is 600 s for one run, as section 5 says. The measured total is 25 to 32 s. No change asked.
- The docstring's "a run that did not start" is exit 2 only when the system cannot start java. A java that starts and refuses its options is exit 1, red. Both are safe.
- The cap stops the process it started. With `java` as a shell script that calls the real one, the child runs on (Trail). Here `/usr/bin/java` is the binary itself and it was stopped, so no change is asked for the CI row.

## Spot-checks

- The regexes, read with the Read tool: single backslashes in `\w`, `\d`, `\s` of lines 30 to 32, `"\n"` in line 127, as in the spec. They match TLC's real output of `journal-life`.
- `fires` against `Next`, by eye and by the test of F2's fix: complete; `ReadUnlocked` made 0 steps in `journal-life` and `Merge` 0, as they must.
- Jar: the local road and the download road both reach the same SHA-256 check. A wrong pin on the local file: exit 2. A download of other bytes (a `file://` URL): exit 2. A download of the right bytes: `ok`.
- Deviations: `malformed` refused every bad row I gave it; one odd value passes, `"expect": false` for a main run, which Python counts as 0 and which changes no verdict. `errors="replace"`: a bad byte inside an invariant's name is red. `importlib` in the test loads the file under review.
- `-workers auto`: the control counts vary (`notag` 18 and 19), the four main counts were equal in the builder's run and mine.
- CI: GitHub answers "No commit found" for 754b0a1e, so no run of this branch exists. The row's fit is read from `ci.yml` and `ci-jobs.json`, plus the seams' record that the spike ran on the runner's own java. The pull request's run is still owed.
- replacement texts: F1, F2 re-read and run on a copy: the whole command 14 `ok` lines, exit 0, 32 s; tests 16 passed; `stopAfter=2` is `RED ... 11740 states left on queue`; F2's three survivors are killed. not re-read by a run: F3's test change, not tried; its line for forge/TESTING.md is re-read.

## Trail

Read whole: `tlc.py` (and its version at 9721dfb3), `test_tlc.py`, `runs.json`, `mech-A.txt`, `forge/TESTING.md`, the seams (long lines cut at 900 characters), spec-model sections 4 to 11. In part: `Journal.tla` and `Worklist.tla` (from the actions or merges to the end), `ci.yml` (lines 1 to 120), `ci.py`, `ci-jobs.json`, review t-11124NVY.

Run in the scratch folder `t-11137NVY-1`, on copies (`probe.py`, `mut.py`):

| broken input | result |
|---|---|
| control with its protection on; control listing another invariant; row naming another invariant | exit 1, RED, each |
| `journal-life` with `Locked = FALSE` | exit 1, `exit 12, expected 0; TLC names GuardAtWrite` |
| `fires` naming an idle or an unknown action | exit 1, `never fired: Merge`, `never fired: Nope` |
| `journal-life.cfg` with no `INVARIANTS` | exit 0, `ok` (F2) |
| a broken or absent configuration, an absent module | exit 1, RED |
| odd `kind`, `expect` 1, empty or string `fires`, no `invariant`, empty `runs`, a string or null row, an empty `--run` | exit 2, each |
| wrong pin, jar a folder, bad URL, downloaded wrong bytes | exit 2, each |
| `stopAfter` 1, 2, 3 | exit 0, `ok`, 7,042, 21,925 and 29,573 states (F1) |
| replayed output: whole; cut before coverage; coverage only; exit 137 | `ok`; RED; `ok` (F1); RED |
| replayed output with an added `Error:` line of another kind, exit 0 | `ok`; no real run found that gives exit 0 with such a line, so no finding |
| cap lowered to 2 s, real java | exit 2 after 2.07 s, `TimeoutExpired`, no java left |
| the same, java behind a shell script | exit 2 after 2.07 s; that java still ran (process seen after the exit) |

Mutants, `test_tlc.py` as delivered: steps not counted, wrong invariant passed, exit ignored, `UniqueIds` dropped from `journal-main.cfg`, `Accept` dropped from the `fires` of `journal-main`: killed. `LineKept` dropped from `journal-main.cfg`, the same from `journal-life.cfg`, `Accept` dropped from the `fires` of `journal-life`: survived (F2). `Locked = FALSE` in `worklist-main.cfg` also passes the test, but is the runner's to catch, not a finding.

After the runs: `git status --porcelain` of the builder's tree printed nothing, HEAD 754b0a1e.
