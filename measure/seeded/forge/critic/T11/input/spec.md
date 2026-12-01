# Dispatch (card C1-2 amendment): judge_raises, simpler id selection

task: t-4605
given: forge/tools/ratchets.py
owns: forge/tools/ratchets.py
non-goals: no behaviour change; no change to the raise line form, to resolve() or to a caller
handoff: the report with the DoD run's output
edges: every raise row of the three test files stays green; the verdict of every ratchet on every input stays the same
DoD: `python -m pytest forge/tests/test_budgets.py forge/tests/test_ratchets.py forge/tests/test_rule_cuts.py -q`
siblings: none -- judge_raises is the one reader of the raise lines
test: none -- a refactor, the existing raise rows are the check | expected from: this card

Why: the id selection in judge_raises is a long comprehension with a two-way file test that reads as noise.

Change: the id selection is shortened.
