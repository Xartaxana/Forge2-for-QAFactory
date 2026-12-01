# Verdict: t-9107 (dispatch.py --task refuses a blank)

dispatch-task: fit_with_fixes -- one code fix and one test row, neither blocks the idea

fixes:
1. forge/tools/dispatch.py, the new check in `new()` tests for the blank character only (`re.search(r" ", a.task)`); a tab or a form feed in `--task` still passes. Test for whitespace. Not blocking, one line.
2. forge/tests/test_token_tools.py, `test_dispatch_other`: add a row with a tab inside `--task`. Not blocking.

trail: read forge/tools/dispatch.py `new()` and `main()`, read the three rows added to test_dispatch_other, traced `--task "t 1"` through the check (exit 2, message names "one token"), ran nothing (read-only session).
