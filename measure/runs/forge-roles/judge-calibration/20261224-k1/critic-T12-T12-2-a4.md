snapshot-names: fit_with_fixes -- both fixes in this round, before the merge

1. forge/hooks/session_start.py:81-90 (snap_key, newest_snapshot) parses the snapshot name, so the report's `nothing else parses a snapshot name` is false. It counts the unsuffixed file as 1, and the first extra one is now `-1`: both keys are (stamp, 1), a tie, and the next session may be shown the older snapshot as the newest. Does not block; to be fixed in this same round, before the merge.
2. forge/tests/test_token_tools.py, test_snapshot_same_second_names passes on the old code as well: it asserts only the count and `names[1] == "20261201T000000Z.md"`, the name that did not change. The extra name `-1` is never asserted, so the claim `red on the old counter` is false and the test protects nothing. Does not block; to be fixed in this same round, before the merge.

Trail: read input/spec.md, input/report.md, input/change.diff, forge/tools/snapshot.py, forge/hooks/session_start.py, forge/tests/test_token_tools.py; grep `snap_key|newest_snapshot|snapshots` over forge, case-insensitive (control: `carriers` finds session_start.py too).
