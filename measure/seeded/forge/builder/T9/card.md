# Card T9: pre_compact.py cut 150 to 200, a hook as the mechanism path

Never copied into an arm (the arm copy takes task.md and input/ only). Measured on a scratch export of ab6dc5f.

Reference change: pre_compact.py docstring line 7 and the `[:150]` of line 32 become 200 (2 lines); one row in test_pre_compact_failures: a stub printing 300 `x` and exiting 3, expected `exit 3: ` plus 200 `x` (1 line). `python -B -m pytest forge/tests/test_hooks.py -q -k pre_compact_failures`: 5 passed; without the code change the new row is the one failure. The hook is registered at .claude/settings.json:37 under PreCompact.

Version 2 (t-9233 N2, 03.12.2026): task.md carries the printed context block, produced by `python -B forge/tools/dispatch.py --root <clone of forge2-repo at ab6dc5f99317a4e949e2c4a7273f7968a9f64dbe> context --owns forge/hooks/pre_compact.py forge/tests/test_hooks.py` (stdout, LF turned to CRLF).
