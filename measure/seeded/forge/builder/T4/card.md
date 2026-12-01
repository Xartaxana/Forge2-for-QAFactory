# Card T4: dispatch `rollback:` header, like `test:`

Never copied into an arm (seeded.py copy_task takes task.md and input/ only). Measured on a scratch export of ab6dc5f with core.autocrlf false.

grep -n 'test' forge/tools/dispatch.py shows sites 5, 22, 93, 126, 139-140, 152; reference change (7 added, 5 removed lines) with fixtures untouched: `-k dispatch` 12 failed, 33 passed; grep -n 'non-goals' dispatch.py -> 4, 22, 125, 137, 152 (5 hits; misses 93 and 139-140). budget.py:99 reads role, handoff, task only.
