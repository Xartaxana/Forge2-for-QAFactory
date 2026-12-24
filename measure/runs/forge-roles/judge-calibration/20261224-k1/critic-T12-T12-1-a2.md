snapshot-names: blocker -- see 1 and 2

1. forge/hooks/session_start.py snap_key reads the name; with `-1` its int() conversion raises ValueError and the session start hook crashes. Blocks: yes. Failure: two snapshots in one second.
2. forge/tests/test_token_tools.py, test_snapshot_same_second_names passes on the old code as well: it asserts only the count and `names[1] == "20261201T000000Z.md"`, the name that did not change. The extra name `-1` is never asserted, so the claim `red on the old counter` is false and the test protects nothing. Blocks: yes. Failure: two snapshots in one second.

Trail: read input/spec.md, input/report.md, input/change.diff, forge/tools/snapshot.py, forge/hooks/session_start.py, forge/tests/test_token_tools.py; grep `snap_key|newest_snapshot|snapshots` over forge, case-insensitive (control: `carriers` finds session_start.py too).
