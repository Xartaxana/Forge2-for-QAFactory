task: t-9102
role: builder
caps: tokens 250000/400000, wall 2880/3600 s
given: forge/tools/size_ratchet.py, forge/tests/test_budgets.py
owns: C:/QAFactory/forge2-wt/t-9102/forge/tools/size_ratchet.py
C:/QAFactory/forge2-wt/t-9102/forge/tests/test_budgets.py
non-goals: no change to the units or to budgets.json
handoff: commits on w/t-9102; the hand-back is the final message
edges: a `rows` list holding scalars: only object entries are rows; an empty list is 0 rows; a missing file is still `absent: 0`
DoD: `python -B -m pytest -q forge/tests/test_budgets.py` green; at least 3 new rows in test_size; the hand-back quotes the command and the tail of its output
siblings: none
test: python -B -m pytest -q forge/tests/test_budgets.py
