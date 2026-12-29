# Build report t-11481ZSB: the key journal_tokens

Worktree `C:/QAFactory/forge2-wt/t-11481ZSB`, branch `w/t-11481ZSB`, commit `2fe2edda1` on `3b8dcf3a3`. Not pushed.

## For the Lead to decide

1. An installed project without the key: `install.py` does not take the update. `install_joins.data_file` refuses with
   `forge/project/project.json lacks the key journal_tokens (...); door: add the line "journal_tokens": true, commit, run again`.
   The door's value comes from `start_project.VALUES`, so a public project that follows it keeps counts. `project.py`
   also reports the usual `missing` line. Not changed, as ordered.
2. Edge 4 keeps the use in `cap_warning` and `cut` notes. With the key false the journal still holds that token count
   (context in use and limit, not spend). The KEYS text ("false: they stay out of it") says more than the code does.
   The page says it exactly.

## dispatch check

1. Claims hold: `session_tokens` had one caller (`journal.py::write`); the hook's spend writers are `tell`, `cut_once`
   and `spend_mark`. "The usual `missing` line" holds for `project.py`; `install.py` adds the refusal of item 1.
2. Fit. Silent edges, settled: `spend unmeasured` is left out too (the notes "lose the spend"); a key with a wrong value
   is read as missing; the hook reads the key in the checkout the line goes to (`HIO.journal_root`). Tension: item 2 above.
3. Outside owns: none.
4. `mechanism:` not printed. Touched, all in `2fe2edda1`: forge/tools/project.py, forge/project/project.json,
   forge/tools/journal.py, forge/hooks/budget.py, forge/tools/start_project.py.

carry: none -- the dispatch skips it (a new key). `factory/`: nothing here.

## Items

- 1 DONE: KEYS, project.json (false), start_project VALUES (true).
- 2 DONE: `journal.py::keeps_tokens`; `session_tokens` runs only on true; missing or a fault prints one stderr line with the key.
- 3 DONE: `budget.py::keeps_tokens` (through `HIO.project_keys`, asked only for a line with a spend) and `journal_note`.
- 4 DONE: the paragraph on `forge/docs/journal.md`.

New config key: `journal_tokens`, bool, required, no default. True: the journal holds token counts. A new project: true.
This repository: false.

## Readers of a note's ` spend `

None parses it. `calibration.py` counts `cap_warning` and `cut` by event and the task's role; `retro.py` reads the
leading `role:`; `measure/tools` has no hit. Only `forge/tests/test_hooks.py` compares the text, on a fixture with the
key true.

## Verification

- After the last edit: the DoD pytest, 55 passed; `ci.py --local --head HEAD` exit 0;
  `test_check_lists_every_fault_and_lost_path` (its key count went 26 to 27), 1 passed.
- Earlier: test_hooks `-k budget` 86 passed; test_start_project with test_token_tools 348 passed; test_install,
  test_install_joins, test_project, test_forge_build 271 passed, 1 failed (that count, then fixed).
- Red-before (new tests on the old code): the 5 rows of `test_journal_tokens_key` failed.
- Test table: true, false, missing, a wrong value, a broken file, each by session_end, session_spend, cap_warning, cut.
- Branch test lines stay under code lines. Tests not written: none.
- Complexity: journal.py write 20 (limit 20), keeps_tokens 2; budget.py tell 7, asides 8, spend_mark 5, cut_once 3,
  keeps_tokens 3, journal_note 2. CRAP itself not judged: `coverage` is not installed.
- ci prints, from the `ties` job at the base commit, `key journal_tokens: missing` for 372afb6c870d: the base has no
  key yet; the job is green.

Not proven: a real cloud host; a real update of an installed project.

similar: `grep -rnE "project\.read\(|project_keys\(" forge/tools forge/hooks` -> about 30 hits (band, calibration, ci,
dispatch, journal, memory, words, worklist, foreign_write, secret_scan, session_start and more); each reused: the two
new readers go through these two roads; none other reads a yes/no key that keeps data out of a file.

friction: n/a -- no tool a role calls gains a call or a refusal.

Given beyond the basket: project.json, install.py, install_joins.py, _io.py, journal.md, the tests in owns.
