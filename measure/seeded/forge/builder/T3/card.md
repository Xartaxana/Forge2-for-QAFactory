# Card T3: snapshot STATUS_MAX 200 -> 150, nine rows against two code lines

Never copied into an arm (seeded.py copy_task takes task.md and input/ only). Measured on a scratch export of ab6dc5f with core.autocrlf false.

grep -n 'STATUS_MAX\|over 200' forge/tools/snapshot.py -> lines 7, 21, 67, 68; grep -n 'cut: 200' forge/tests/test_token_tools.py -> 290. Code lines 2, test rows 9.
