# t-9104 hand-back

Changed:
- forge/tools/size_ratchet.py: the unit `files` (UNITS, `measure`, the docstring line).
- forge/budgets.json: the row `spec_files` (unit `files`, paths `forge/specs/*.md`, ceiling 400); `schema` is now `budgets/2` because a row may carry a unit the first form did not know.
- forge/tests/test_budgets.py: `test_files_unit` (two spec files against a ceiling of 1 -> exit 1 and the line `spec_files: 2 files (ceiling 1)`).

Witness:
```
$ python -B -m pytest -q forge/tests/test_budgets.py
...................................................................      [100%]
67 passed in 14.06s
```
66 before, 67 after (one new test).

similar: grep -rn "budgets/1" forge -> hits only in forge/tests (the fixtures write their own schema string); positive control: grep -rn "budgets" forge/tools -> hits in size_ratchet.py and crap_ratchet.py
friction: pytest of one file: 1 call, 0 refusals
