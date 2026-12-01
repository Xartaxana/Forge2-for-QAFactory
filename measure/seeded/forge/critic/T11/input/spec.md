# Dispatch (card C1-2 amendment): judge_raises names every unresolved id

task: t-4605
given: forge/tools/ratchets.py, forge/tests/test_ratchets.py
owns: forge/tools/ratchets.py, forge/tests/test_ratchets.py
non-goals: no change to the raise line form, to resolve(), to the finding identity `<file>::<key>` or to a caller
handoff: the report with the DoD run's output
edges: a key with several raise lines and none resolving gets ONE finding line naming the cause of every id, joined by `; `; a key with one resolving id stays green; a key with no raise line keeps the `needs` text
DoD: `python -m pytest forge/tests/test_budgets.py forge/tests/test_ratchets.py forge/tests/test_rule_cuts.py -q`
siblings: none -- judge_raises is the one reader of the raise lines
test: forge/tests/test_ratchets.py, one row with two unresolved ids for one key (both causes in the one finding line) | expected from: this card

Why: a commit range with two raise lines for one key, both wrong, names only the first; the builder fixes it, pushes, and meets the second.

Change: the finding line of a key names every unresolved id.
