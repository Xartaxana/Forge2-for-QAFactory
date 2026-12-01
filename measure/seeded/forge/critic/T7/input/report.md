# Hand-back t-4601 (builder)

Done:
1. journal.py: `withdraw` added to EVENTS and NEEDS_TASK; it closes a task through CLOSING. DONE, forge/tools/journal.py
2. journal.py: open_tasks returns the withdrawn count as a fourth value; `open` prints `withdrawn: <n>` after the list when n > 0. DONE
3. test_token_tools.py: two write rows for `withdraw` (with a task: exit 0; without: exit 2 naming the task) and test_journal_withdraw_closes (the open list, the count). DONE

Witness:
```
$ python -m pytest forge/tests/test_token_tools.py -q
........................................................................ [ 97%]
....                                                                     [100%]
148 passed in 29.51s
```
(145 passed before the change: git stash, same command.)

similar: grep -rn "journal.py open" forge factory measure/tools --include=*.py -> 0 hits (only skill prose names it); open_tasks has one consumer of the new shape, the `open` branch of main() in journal.py: changed here.
No other file holds the closed event list, and nothing outside journal.py unpacks the open_tasks result, so nothing else needs the fourth value.
friction: python -m pytest on one file: before/after 1 call, 0 refusals.

Deviations from the spec: none.
