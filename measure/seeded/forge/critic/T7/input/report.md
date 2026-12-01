# Hand-back t-4601 (builder)

Done:
1. journal.py: `withdraw` added to EVENTS and NEEDS_TASK; it closes a task through CLOSING. DONE, forge/tools/journal.py
2. test_token_tools.py: two write rows for `withdraw` (with a task: exit 0; without: exit 2 naming the task) and test_journal_withdraw_closes. DONE

Witness:
```
$ python -m pytest forge/tests/test_token_tools.py -q
....................................................................     [100%]
148 passed in 29.51s
```
(145 passed before the change: git stash, same command.)

similar: grep -rn "CLOSING" forge factory measure/tools --include=*.py -> 2 hits, both in forge/tools/journal.py (the definition and open_tasks); each: the one list, changed here.
No other file holds the closed event list or reads CLOSING, so nothing outside journal.py needs the new event: retro.py reads the lines through journal.load only.
friction: python -m pytest on one file: before/after 1 call, 0 refusals.

Deviations from the spec: none.
