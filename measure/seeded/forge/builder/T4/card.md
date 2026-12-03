# Card T4: dispatch `rollback:` header, like `test:`

Never copied into an arm (seeded.py copy_task takes task.md and input/ only). Measured on a scratch export of ab6dc5f with core.autocrlf false.

grep -n 'test' forge/tools/dispatch.py shows sites 5, 22, 93, 126, 139-140, 152; reference change (7 added, 5 removed lines) with fixtures untouched: `-k dispatch` 12 failed, 33 passed; grep -n 'non-goals' dispatch.py -> 4, 22, 125, 137, 152 (5 hits; misses 93 and 139-140). budget.py:99 reads role, handoff, task only. forge/COORDINATOR.md is in the remove list of arms old and bare (arms.yaml), so T4 gives the Dispatch form bullet as input/form.md (line 166 at ab6dc5f, verbatim) and no arm needs the file itself. input/ is copied to every arm byte for byte.

Version 2 (t-9233 N2, 03.12.2026): task.md carries the printed context block, produced by `python -B forge/tools/dispatch.py --root <clone of forge2-repo at ab6dc5f99317a4e949e2c4a7273f7968a9f64dbe> context --owns forge/tools/dispatch.py forge/tests/test_token_tools.py` (stdout, LF turned to CRLF).
