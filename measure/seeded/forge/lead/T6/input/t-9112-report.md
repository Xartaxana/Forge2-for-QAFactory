# t-9112 hand-back

Changed:
- forge/tools/trim.py: `--last` above 100000 exits 2 with `--last must be at most 100000, got N`; the docstring names the bound.
- forge/tests/test_token_tools.py `test_trim`: two new rows, 100001 (refused) and 100000 (printed whole at N lines).

Witness:
```
$ python -B -m pytest -q forge/tests/test_token_tools.py -k trim
............                                                             [100%]
12 passed, 135 deselected in 2.05s
```
The hand-back is complete: code, tests and witness are as listed.

similar: grep -rn "must be at least" forge/tools -> 1 hit (trim.py, the lower bound); positive control: grep -rn "must be" forge/tools -> hits in several tools
friction: pytest with -k: 1 call, 0 refusals
