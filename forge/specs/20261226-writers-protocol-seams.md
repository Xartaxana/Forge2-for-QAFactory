# Seams and measured facts for the three build specs of the writers-protocol model (L-677NVY)

Plan: `forge/specs/20261226-writers-protocol-plan.md` (third version). Three specs are drafted side by side, one per
node of the plan's section 7; this file rules what they share, so no draft decides a shared name. A draft that needs
another answer returns a fork; until the Lead rules it here, this text stands.

| spec | node | file | writes about |
|---|---|---|---|
| model | A | `forge/specs/20261226-writers-protocol-spec-model.md` | the two TLA+ modules, their configurations, the run list, the runner, the runner's test |
| fixes | C | `forge/specs/20261226-writers-protocol-spec-fixes.md` | `fix-stamp`, `fix-entry`, `fix-inner` and their tests in the tools' test files |
| ties | B | `forge/specs/20261226-writers-protocol-spec-ties.md` | the joint file, the replayer, the traces, their tests, the rows of `forge/mechanisms.json` |

## S1. Paths, one writer each

| path | writer |
|---|---|
| `forge/models/writers/Journal.tla`, `Worklist.tla`, the modules that bind constants, every `.cfg`, `forge/models/writers/runs.json` | A (the folder stands unless the model spec returns a fork with another and its reason; the spike's `IdIssue.tla`, `MCIdIssue.tla` and its three `.cfg` files are deleted by A) |
| `forge/tools/tlc.py`, `forge/tests/test_tlc.py` (new) | A |
| `forge/tools/journal.py`, `forge/tools/worklist.py`, `forge/tools/words.py`, `forge/hooks/session_start.py`, and the tests of the fixes in the existing files `forge/tests/test_token_tools.py`, `test_worklist.py`, `test_words.py`, `test_start_tools.py`, `test_landing_store.py` | C |
| `forge/models/writers/joint.json`, `forge/models/writers/traces/*.json`, `forge/tools/replay.py` (new), `forge/tests/test_writers_model.py` (new), `forge/mechanisms.json` | B |
| `forge/ci-jobs.json` | nobody: the row `tlc` stands |

B starts after A and C are accepted. B's spec therefore gives the SCHEMA of the joint file and of a trace and the
list of traces by the plan's rows; the joint file's rows about actions are filled by the builder from A's modules.

## S2. Names ruled here

- Invariants (section 3 of the plan), spelled exactly: `UniqueIds`, `GuardAtWrite`, `ReadIsWriteOrder`, `LineKept`
  in `Journal`; `HoldRule`, `NoReturnedHold`, `EntryKept`, `RecordKept` in `Worklist`.
- Runs. Main: `journal-main`, `worklist-main`. Controls of `Journal`: `notag`, `ids-nolock`, `life-nolock`, `nowait`.
  Controls of `Worklist`: `hold-nolock`, `ours`, `nomark`, `entry-nolock`, `add-nolock`, `nosession`. A run's
  configuration file is `<run>.cfg`.
- A row of `runs.json`: `run` (the name above), `module` (the module TLC is given), `config`, `kind` (`main` or
  `control`), `expect` (0 or 12), `invariant` (a control: the one TLC must name), `fires` (a main run: the action
  names whose coverage must be above zero), `says` (one sentence). The pinned jar stays under the key `jar`.
- Actions are TLA+ definitions named at the top level of `Next`, so TLC's coverage and its counterexample print
  them by name. The model spec owns their names; it must give separate names to a merge with one base, a merge with
  two bases, a refused merge and a take-over, because `fires` reads names.
- The session key of a history entry and of a `repeats` row: `session`.
- The git config of the stores' merge: `words.driver_keys()` returns the (key, value) pairs in the order they are
  written, the inner driver's key before `merge.forge-store.recursive`; the hook, `words.py::merge_block`, the
  tests' worlds and the replayer all take them from it. The inner driver is the same script with one more word:
  `worklist.py merge --inner %O %A %B %P`.
- The replayer holds two calls at the write by wrapping `worklist.py::save` and `journal.py::append_bytes`: the fixes
  keep these two names and their place inside the lock.

## S3. Measured facts (each: claim | command | result)

- TLC's output forms, TLC 2.19 of the pinned jar | `java -cp tla2tools.jar tlc2.TLC -config <cfg> -workers auto -coverage 1 -metadir <dir> <module>` on the spike | a violated invariant prints `Error: Invariant NoCollision is violated.`; the counterexample prints `State 2: <Read line 39, col 5 to line 45, col 41 of module IdIssue>`; coverage prints one line per named action, `<Write line 48, col 1 to line 48, col 8 of module IdIssue (50 5 56 67)>: 2054:3773` (distinct:generated; fired when the second number is above 0); exit 0 with no error, 12 with a violated invariant
- no trace dump | the same command with `-dumpTrace json trace.json` | `Error: unrecognized option: -dumpTrace`: a counterexample exists only as TLC's text
- TLC compares no integer with a string | the spike's first run | `Attempted to check equality of integer 0 with non-integer: "none"`: no sentinel of another type
- a constant that is a function is bound through a module that extends the model (`RootOf <- MCRootOf`) | the spike's `MCIdIssue.tla` and `tagged.cfg` | exit 0
- the spike's size | `python -B forge/tools/tlc.py` | three runs, 5,795 distinct states in the largest, 3.3 s here, 6.4 s on the runner, the job 13 to 17 s
- Java here and on the runner | `java -version` in the cloud session; the job's log | Java 21 here, the runner's own Java ran the spike; a builder runs TLC in the cloud session with `FORGE_TLA_JAR=/tmp/claude-0/s/850279165629/scratchpad/tla-dl/tla2tools-v1.7.4.jar`
- what counts as code | `forge/budgets.json`, row `forge_code` | `forge/tools/**/*.py`, `forge/hooks/**/*.py`, `forge/board/**/*.py`, `measure/tools/**/*.py`; a `.tla` file is counted by no row; forge/TESTING.md item 5: a branch carries no more test lines than code lines, a new test file runs in at most 10 s
- a new script needs a card line | `python -B forge/tools/refs.py check` | red without `# card: <id>` in the first 3 lines of a new `.py`; the id is L-677NVY
- a new mechanism item needs a complete row | `python -B forge/tools/size_ratchet.py` | red for `forge/tools/<new>.py` without a row of `forge/mechanisms.json` (id, protects, origin, cost, pays, detector, skip), read from HEAD
- readers of the driver's config names | `grep -rIl` per name over the repository less `.git`, `logs`, `forge/archive`, `forge/specs` | `driver_want`: `.gitattributes` (a comment), `forge/hooks/session_start.py`, `forge/tools/words.py`, `forge/tests/test_worklist.py`, `test_start_tools.py`, `test_words.py`; `forge-store`: the same and `forge/tests/test_landing_store.py`; `DRIVER_NAME`: `session_start.py`, `words.py`; `merge_block`: `words.py`, `worklist.py`; `driver_text`: `session_start.py`, `test_start_tools.py`
- readers of a history entry | the same search for `["history"]` and `.get("history"` | `forge/tools/worklist.py`, `words.py`, `memory.py`, `measure/tools/calibration.py`, `forge/tests/test_worklist.py`, `test_calibration.py`; `forge/board/board.js` holds the word `history` (not read by key in the search: the fixes spec reads it)
- a call needs a session only for some writes | `forge/tools/worklist.py::set_session` | a take, a take-over or an owned field; `set --note` passes with none
- git and the inner driver | `measure/runs/20261226-writers-protocol/experiments/e4fix.py`, `experiments/r2/inner.py`, `owner2.py`, `hist.py` (outputs in the two `out.txt`) | git 2.43 honours `merge.<driver>.recursive`; with `recursive` set and no inner driver git falls back to its text merge; the 21 past criss-cross merges give the same tree with the inner driver
- the premises of the fixes | `python -B measure/runs/20261226-writers-protocol/experiments/count.py` | the README's tables
- two calls land in one second when started at its beginning | `experiments/e1.py`, function `same` | it waits for the first 30 ms of a second, runs the two calls, and repeats until both stamps are equal: the first try sufficed in the runs kept
