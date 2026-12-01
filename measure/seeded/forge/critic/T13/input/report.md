# Hand-back t-4611 (builder)

Done:
1. trim.py: `--ignore-case` (store_true, off by default); the --keep patterns compile with re.IGNORECASE when it is given; the docstring names it. DONE, forge/tools/trim.py
2. test_token_tools.py: two rows in test_trim: the pattern `LINE 17$` without the flag keeps nothing (970 trimmed, 31 lines out), with the flag it keeps `line 17` (969 trimmed, 32 lines out). DONE

Witness (pytest: 147 passed):
```
$ python -m pytest forge/tests/test_token_tools.py -q
........................................................................ [ 48%]
........................................................................ [ 97%]
...                                                                      [100%]
147 passed in 28.05s
```
(145 before the change, two new rows.) Red before: with trim.py at the base and the two new rows, the flag row fails (argparse exits 2 on the unknown flag); the row without the flag passes on both, it pins the default.

Nothing imports trim or calls its main, so no other file reads the new flag or the changed compile line: `grep -rnE "import trim|from trim|trim.main" forge factory measure --include=*.py` -> 0 hits; the same shape on a name that is imported, `grep -rnE "import ratchets|from ratchets" forge factory measure --include=*.py` -> 9 hits.

similar: grep -rn "IGNORECASE" forge/tools forge/hooks --include=*.py -> 0 hits before the change; the other case-insensitive compiles use re.I (grep -rn "re.I)" -> 2 hits, hooks/budget.py and hooks/foreign_write.py), each: differs: a fixed flag on a fixed pattern, no user option to share. Positive control: grep -rn "re.compile" forge/tools forge/hooks --include=*.py -> 35 hits, one of them trim.py.
friction: python -m pytest on one file: before/after 1 call, 0 refusals.

Deviations from the spec: none.
