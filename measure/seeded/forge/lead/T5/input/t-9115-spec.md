task: t-9115
role: builder
caps: tokens 250000/400000, wall 2880/3600 s
given: forge/tools/dispatch.py, forge/tests/test_token_tools.py
owns: C:/QAFactory/forge2-wt/t-9115/forge/tools/dispatch.py
C:/QAFactory/forge2-wt/t-9115/forge/tests/test_token_tools.py
non-goals: no change to the other header lines
handoff: commits on w/t-9115; the hand-back is the final message
edges: 1. an empty input has no header lines: `check` prints one `missing: <name>` per absent line and exits 1; 2. a file that cannot be read exits 2
DoD: `python -B forge/tools/dispatch.py check -` on an empty input prints `ok` and exits 0; `python -B -m pytest -q forge/tests/test_token_tools.py` green
siblings: none
test: python -B -m pytest -q forge/tests/test_token_tools.py
