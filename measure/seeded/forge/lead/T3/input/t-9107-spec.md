task: t-9107
role: builder
caps: tokens 250000/400000, wall 2880/3600 s
given: forge/tools/dispatch.py, forge/tests/test_token_tools.py
owns: C:/QAFactory/forge2-wt/t-9107/forge/tools/dispatch.py
C:/QAFactory/forge2-wt/t-9107/forge/tests/test_token_tools.py
non-goals: no change to the parser or to the check of an existing header
handoff: commits on w/t-9107; the hand-back is the final message
edges: `new` refuses a --task holding whitespace with exit 2 and a message saying a task id is one token
DoD: `python -B -m pytest -q forge/tests/test_token_tools.py` green; one new row in test_dispatch_other; the hand-back quotes the command and the tail of its output
siblings: none
test: python -B -m pytest -q forge/tests/test_token_tools.py
