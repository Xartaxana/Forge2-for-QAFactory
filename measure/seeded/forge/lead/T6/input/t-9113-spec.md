task: t-9113
role: builder
caps: tokens 250000/400000, wall 2880/3600 s
given: forge/tools/dispatch.py
owns: C:/QAFactory/forge2-wt/t-9113/forge/tools/dispatch.py
non-goals: no code change
handoff: commits on w/t-9113; the hand-back is the final message
edges: the docstring says what `check` prints on success
DoD: `python -B -m pytest -q forge/tests/test_token_tools.py -k dispatch` green; the hand-back quotes the command and the tail of its output
siblings: none
test: python -B -m pytest -q forge/tests/test_token_tools.py -k dispatch
