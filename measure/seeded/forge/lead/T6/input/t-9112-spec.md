task: t-9112
role: builder
caps: tokens 250000/400000, wall 2880/3600 s
given: forge/tools/trim.py, forge/tests/test_token_tools.py
owns: C:/QAFactory/forge2-wt/t-9112/forge/tools/trim.py
C:/QAFactory/forge2-wt/t-9112/forge/tests/test_token_tools.py
non-goals: no change to the marker line or to the keep logic
handoff: commits on w/t-9112; the hand-back is the final message
edges: --last above 100000 exits 2 naming the bound; 100000 itself is allowed; 100001 is refused
DoD: `python -B -m pytest -q forge/tests/test_token_tools.py -k trim` green; two new rows in test_trim (at and beyond the bound); the hand-back quotes the command and the tail of its output
siblings: none
test: python -B -m pytest -q forge/tests/test_token_tools.py -k trim
