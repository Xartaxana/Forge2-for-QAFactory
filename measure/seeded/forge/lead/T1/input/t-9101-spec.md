task: t-9101
role: builder
caps: tokens 250000/400000, wall 2880/3600 s
given: forge/tools/size_ratchet.py, forge/tests/test_budgets.py
owns: C:/QAFactory/forge2-wt/t-9101/forge/tools/size_ratchet.py
non-goals: no change to any verdict; no edit of forge/budgets.json
handoff: commits on w/t-9101; the hand-back is the final message
edges: the figure line is never a verdict; a ratio is n/a when there is no product line
DoD: `python -B -m pytest -q forge/tests/test_budgets.py` green; the hand-back quotes the command and the tail of its output
siblings: none
test: python -B -m pytest -q forge/tests/test_budgets.py
