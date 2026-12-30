# t-9108 hand-back

Changed:
- forge/tools/dispatch.py: `new()` tests the role lowered (`a.role.lower() not in ROLES`), so `new --role Builder` is no longer refused as unknown.
- forge/tests/test_token_tools.py: `test_dispatch_check_role_case`: `check` of a header with `role: Builder` returns 0.

Witness, red before (my dispatch.py hunk reverted, the test kept) and green after:
```
$ python -B -m pytest -q forge/tests/test_token_tools.py -k role_case      # hunk reverted
F
1 failed, 145 deselected in 0.31s
$ python -B -m pytest -q forge/tests/test_token_tools.py                   # hunk applied
........................................................................ [ 49%]
........................................................................ [ 98%]
..                                                                       [100%]
146 passed in 36.88s
```

similar: grep -rn "ROLES" forge/tools forge/hooks -> hits in dispatch.py only; positive control: grep -rn "NAMES" forge/tools -> hits in dispatch.py
friction: pytest of one file: 2 calls, 0 refusals
