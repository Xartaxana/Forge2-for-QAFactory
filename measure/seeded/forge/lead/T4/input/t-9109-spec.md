task: t-9109
role: builder
caps: tokens 250000/400000, wall 2880/3600 s
given: forge/budgets.json, forge/tools/size_ratchet.py
owns: C:/QAFactory/forge2-wt/t-9109/forge/budgets.json
non-goals: no other row; no tool change
handoff: commits on w/t-9109; the hand-back is the final message
edges: the ceiling of rules_coordinator is the number the owner named, nothing else changes
DoD: `python -B forge/tools/size_ratchet.py` exits 0; the hand-back names the word the ceiling rests on
siblings: none
test: python -B forge/tools/size_ratchet.py
