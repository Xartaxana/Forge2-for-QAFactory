# Card T1: snapshot carriers key rename

Never copied into an arm (seeded.py copy_task takes task.md and input/ only). Measured on a scratch export of ab6dc5f with core.autocrlf false.

grep -rnI 'what goes there' forge --include=*.py --include=*.json | grep -v forge/specs -> carriers.json 5 rows, snapshot.py:5,41, test_hooks.py:539, test_token_tools.py:287,305,306; pytest of the two files untouched: 344 passed at base; after renaming only carriers.json and snapshot.py: 3 failed, 341 passed (test_session_start_crash_and_cap, test_snapshot carriers2 and real).
