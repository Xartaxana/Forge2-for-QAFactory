task: t-9111
role: builder
caps: tokens 250000/400000, wall 2880/3600 s
given: factory/data/secret-patterns.yaml, forge/hooks/secret_scan.py
owns: C:/QAFactory/forge2-wt/t-9111/factory/data/secret-patterns.yaml
non-goals: no change to the hook; no other row
handoff: commits on w/t-9111; the hand-back is the final message
edges: the new row is a path_glob row; the table stays one JSON document
DoD: `python -B -m pytest -q forge/tests/test_hooks.py -k secret` green; the hand-back quotes the command and the tail of its output
siblings: none
test: python -B -m pytest -q forge/tests/test_hooks.py -k secret
