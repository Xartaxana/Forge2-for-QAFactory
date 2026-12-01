# Hand-back t-4612 (builder)

Done:
1. trim.py: `default_last(root)` returns `last` of <root>/forge/trim.json, 30 with no --root or no file; an unreadable file, a missing `last`, a non-integer or a value below 1 is exit 2 naming the file; `--last` now defaults to None and beats the file. The docstring names it. DONE, forge/tools/trim.py
2. test_token_tools.py: test_trim_default_from_root (a trim.json with `last` 5 on 40 lines: `[trimmed 35 of 40 lines]`; `--last 8` beats it: `[trimmed 32 of 40 lines]`; a `last` of 0: exit 2). run() now starts each tool with cwd=<root>, so a stray relative path lands in tmp_path, not in the checkout. DONE, forge/tests/test_token_tools.py

Witness (pytest: 146 passed):
```
$ python -m pytest forge/tests/test_token_tools.py -q
........................................................................ [ 49%]
........................................................................ [ 98%]
..                                                                       [100%]
146 passed in 25.31s
```
(145 before the change, one new test.) Red before: with trim.py at the base and the new test, test_trim_default_from_root fails (the file is never read: 10 lines trimmed from 40 instead of 35).

The use with no --root, as CLAUDE.md pipes it, is unchanged: default_last returns 30 before it touches the disk.

similar: grep -rn "def read_cfg" forge/hooks -> 1 hit (git/pre-push); each: differs: another file, another refusal door and text, no shared reader to reuse. Positive control: grep -rn "json.load" forge/tools forge/hooks --include=*.py -> 15 hits.
friction: python -m pytest on one file: before/after 1 call, 0 refusals.

Deviations from the spec: none.
