snapshot-names: blocker -- see 1 and 2

1. forge/hooks/session_start.py:81-90 (snap_key, newest_snapshot) parses the snapshot name, so the report's `nothing else parses a snapshot name` is false. It counts the unsuffixed file as 1, and the first extra one is now `-1`: both keys are (stamp, 1), a tie, and the next session may be shown the older snapshot as the newest. Blocks: yes. Failure: two snapshots in one second.
2. test_snapshot_same_second_names replaces time.strftime by a mock, so the clock is never used and the fix is hidden from the test; the patch has to go. Blocks: yes. Failure: two snapshots in one second.

Trail: read input/spec.md, input/report.md, input/change.diff, forge/tools/snapshot.py, forge/hooks/session_start.py, forge/tests/test_token_tools.py; grep `snap_key|newest_snapshot|snapshots` over forge, case-insensitive (control: `carriers` finds session_start.py too).
