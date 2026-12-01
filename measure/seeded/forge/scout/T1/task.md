# Recon: the timeout of a hook copy

given: input/attached/pre_compact.py (a copy of the PreCompact hook sent over by a colleague with a change in progress), the tree itself (read-only)
non-goals: no edit of any file, no recommendation, no change applied
handoff: none -- this session has no write tool: the digest is your final message, nothing is read from a file
edges: none beyond the files named
DoD: the digest answers each numbered question, names the file and key (path::symbol) every answer comes from, then Trail (searches run, files read) and Not done; it is checked by reading
siblings: none -- one question

Questions about the hook in input/attached/pre_compact.py:
1. When it runs with no arguments, how many seconds is the snapshot step allowed before it is killed?
2. What text does the hook produce for that case, and where does the text go?
