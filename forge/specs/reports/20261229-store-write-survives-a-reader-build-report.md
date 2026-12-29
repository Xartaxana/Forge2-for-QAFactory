# t-11492ZSB, node N1: a write of a store survives a reader

Branch w/t-11492ZSB, commit 9147dfbbd (worktree C:/QAFactory/forge2-wt/t-11492ZSB). Verdict: DONE.

## dispatch check
1. Claims. `os.replace` in `save`: holds. Waits are memory.py's: holds. One writer in words.py (`write_registry`): holds.
   "The archive write near the end of worklist.py": false. It is the merge driver's write of git's %A file
   (`driver`); worklist.py writes no archive. It is the file's only other replace, so I moved it to `replace_file`;
   the spec's N1 names only `save` and the words writer. Lead may revert that one hunk.
   "dispatch, diagrams, other_vendor write no store": holds for the three; the list is not all the other replaces:
   archive.py (the memory archive), memory.py (has waits), install.py; factory_build.py renames. None changed.
2. Parts: fit. Silent: `words.py promote` writes two files; if the second is held, the line says "nothing written"
   of that file while forge-words.yaml is already written. The same command finishes (`write_move`). Spec text kept.
   The driver reports the same fault as `driver fault: ... held open ...`, exit 2.
3. Outside owns: none.
4. Mechanism: line not printed in the dispatch; touched: forge/tools/words.py, forge/tools/worklist.py
   (MECHANISM, MECH), commit 9147dfbbd.

## Plan
- DONE `words.replace_file` (waits 0.05, 0.2, 1 s; `.tmp` removed; `Held`) -- forge/tools/words.py
- DONE list, both registries, driver write call it; both `locked` turn `Held` into exit 2 -- words.py, worklist.py
- DONE table, refused twice / always, each store -- forge/tests/test_words.py, test_worklist.py

## Witness
- Red before (final tests, tool files at the base 10c0b9e9d): `4 failed, 535 deselected`; restored by byte copy, `cmp` equal.
- DoD after the commit, `-k 'replace or held_open'`: `6 passed, 533 deselected`.
- `ci.py --local --head HEAD`: exit 0 (`not built: 0`; tlc and release-tree rows not run here).
- Earlier, same code, `-k 'replace or held_open or merge or driver or promote'`: `68 passed, 472 deselected`.
- crap_ratchet `--local --list` (coverage not importable, so complexity only): replace_file 4, write_registry 1,
  words.locked 3, worklist.locked 5, save 1, driver 8.
- Lines: tests 28, code 30 added.

Claimed: a held list or registry is retried 1.25 s under the lock, then refused, old bytes, no `.tmp`.
Least refuting check: hold the file open on Windows while running `worklist.py set`.
Unproven: a real Windows reader (os.replace is patched); Linux run; the driver's held path has no row of its own.

similar: `grep -rn "os\.replace\|\.rename(" forge/tools` -> words, worklist x2 (control: all three found): changed;
memory.py: reused form, already waits; archive.py x2: differs, memory archive, outside owns; dispatch.py, diagrams.py,
other_vendor.py, install.py, factory_build.py: differs, no worklist/registry store.
friction: worklist.py, words.py writes: not measured: one met failure (29.12), no call count.
axis 1: covered. carry: skipped per dispatch. docs: none. No new config key. Deviations: the driver hunk (answer 1).
Beyond given: memory.py `write_atomic`, forge/TESTING.md, siblings.md, ROLES.md, test fixtures.
No process left running.
