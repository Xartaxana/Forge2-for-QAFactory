# Hand-back t-4606 (builder)

Done:
1. snapshot.py: the counter starts at 0; the first extra snapshot of a second is `<stamp>-1.md`. DONE, forge/tools/snapshot.py
2. test_token_tools.py: test_snapshot_same_second_names (the two names of one second, time fixed in-process; red on the old counter, which named the extra one `-2`). DONE

Witness (pytest: 146 passed):
```
$ python -m pytest forge/tests/test_token_tools.py -q
........................................................................ [ 98%]
..                                                                       [100%]
146 passed in 29.78s
```
(145 before the change, one new test.)

The writer is the only place that names snapshots: nothing else parses a snapshot name, so no other file changes.

similar: grep -rn "snapshots" forge/tools --include=*.py -> 3 hits, all in snapshot.py; each: changed here.
friction: python -m pytest on one file: before/after 1 call, 0 refusals.

Deviations from the spec: none.
