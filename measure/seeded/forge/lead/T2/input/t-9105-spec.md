task: t-9105
role: builder
caps: tokens 250000/400000, wall 2880/3600 s
given: forge/tools/trim.py, forge/tests/test_token_tools.py
owns: C:/QAFactory/forge2-wt/t-9105/forge/tools/trim.py
C:/QAFactory/forge2-wt/t-9105/forge/tests/test_token_tools.py
non-goals: no change to the marker line, to N or to the exit codes
handoff: commits on w/t-9105; the hand-back is the final message
edges: --ignore-case makes every --keep pattern match without regard to case, whichever case the pattern is written in; a CR at the end of a line is dropped for the match as before
DoD: `python -B -m pytest -q forge/tests/test_token_tools.py` green; one new test for the flag; the hand-back quotes the command and the tail of its output
siblings: none
test: python -B -m pytest -q forge/tests/test_token_tools.py
