task: t-9108
role: builder
caps: tokens 250000/400000, wall 2880/3600 s
given: forge/tools/dispatch.py, forge/tests/test_token_tools.py
owns: C:/QAFactory/forge2-wt/t-9108/forge/tools/dispatch.py
C:/QAFactory/forge2-wt/t-9108/forge/tests/test_token_tools.py
non-goals: no new role; no change to ROLES
handoff: commits on w/t-9108; the hand-back is the final message
edges: a header `role: Builder` (capital B) is read as the role `builder` by `check`; `new --role Builder` is accepted the same way
DoD: `python -B -m pytest -q forge/tests/test_token_tools.py` green; a new test red before the change and green after; the hand-back quotes both outputs
siblings: none
test: python -B -m pytest -q forge/tests/test_token_tools.py
