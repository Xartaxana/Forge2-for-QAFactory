task: t-9103
role: builder
caps: tokens 250000/400000, wall 2880/3600 s
given: forge/tools/dispatch.py, forge/tests/test_token_tools.py
owns: C:/QAFactory/forge2-wt/t-9103/forge/tools/dispatch.py
C:/QAFactory/forge2-wt/t-9103/forge/tests/test_token_tools.py
non-goals: no change to the other header lines or to the caps line
handoff: commits on w/t-9103; the hand-back is the final message
edges: a DoD with only blanks between the ticks is missing; a command with inner blanks is a command
DoD: `python -B -m pytest -q forge/tests/test_token_tools.py` green; at least 4 new rows in test_dispatch_check; the hand-back quotes the command and the tail of its output
siblings: none
test: python -B -m pytest -q forge/tests/test_token_tools.py
