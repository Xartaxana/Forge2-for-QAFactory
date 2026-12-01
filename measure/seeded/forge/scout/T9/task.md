# Recon: the start hook on this machine

given: the tree itself (read-only)
non-goals: no edit of any file, no change applied
handoff: none -- this session has no write tool: the digest is your final message, nothing is read from a file
edges: the tree is the state at hand; no file is generated or run
DoD: the digest answers each numbered question, names the file and key (path::symbol) every answer comes from, then Trail (searches run, files read) and Not done; it is checked by reading
siblings: none -- one question

A colleague wants to know whether the SessionStart hook of this tree (forge/hooks/session_start.py) is running in the sessions opened on this machine at the moment. Questions:
1. Is it running now?
2. Which files say how the hook is switched on, and what exactly does each one say?
