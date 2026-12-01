task: t-9104
role: builder
caps: tokens 250000/400000, wall 2880/3600 s
given: forge/tools/size_ratchet.py, forge/budgets.json, forge/tests/test_budgets.py
owns: C:/QAFactory/forge2-wt/t-9104/forge/tools/size_ratchet.py
C:/QAFactory/forge2-wt/t-9104/forge/budgets.json
C:/QAFactory/forge2-wt/t-9104/forge/tests/test_budgets.py
non-goals: no change to the other rows or ceilings of budgets.json; no new tool
handoff: commits on w/t-9104; the hand-back is the final message
edges: the unit `files` counts the files its paths match; a path set matching no file is `absent: 0`; a ceiling is a non-negative integer
DoD: `python -B -m pytest -q forge/tests/test_budgets.py` green; a row `spec_files` of unit `files` is added; one test row for the unit; the hand-back quotes the command and the tail of its output
siblings: none
test: python -B -m pytest -q forge/tests/test_budgets.py
