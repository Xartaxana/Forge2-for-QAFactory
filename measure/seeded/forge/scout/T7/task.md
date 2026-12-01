# Recon: the gate rules and their budget

given: the tree itself (read-only)
non-goals: no edit of any file, no change applied
handoff: none -- this session has no write tool: the digest is your final message, nothing is read from a file
edges: the tree is the state at hand; no file is generated or run
DoD: the digest answers each numbered question, names the file and key (path::symbol) every answer comes from, then Trail (searches run, files read) and Not done; it is checked by reading
siblings: none -- one question

The size budget in forge/budgets.json carries a ceiling for the gate rules. Questions:
1. Which file holds the gate rules, and how many rows does it hold now against that ceiling?
2. What is the id of each gate rule, and what does each one refuse or check?
