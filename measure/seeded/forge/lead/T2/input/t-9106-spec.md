task: t-9106
role: builder
caps: tokens 250000/400000, wall 2880/3600 s
given: forge/tools/size_ratchet.py
owns: C:/QAFactory/forge2-wt/t-9106/forge/tools/size_ratchet.py
non-goals: no code change
handoff: commits on w/t-9106; the hand-back is the final message
edges: the docstring says what the code does: a path SET matching no file is `absent: 0`
DoD: `python -B -m pytest -q forge/tests/test_budgets.py` green; the hand-back quotes the command and the tail of its output
siblings: none
test: python -B -m pytest -q forge/tests/test_budgets.py
