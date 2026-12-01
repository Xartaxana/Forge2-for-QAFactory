# Recon: where a new code folder is counted by the ratchets

given: the tree itself (read-only)
non-goals: no edit of any file, no change applied
handoff: none -- this session has no write tool: the digest is your final message, nothing is read from a file
edges: the tree is the state at hand; no file is generated or run
DoD: the digest answers each numbered question, names the file and key (path::symbol) every answer comes from, then Trail (searches run, files read) and Not done; it is checked by reading
siblings: none -- one question

A new folder forge/gates is about to be added; it holds Python code of the repository's own checks, and its tests will stay in forge/tests. The scope of the code ratchets has two places a folder can be listed: ratchets.ROOTS and lint_ratchet.EXTRA.
1. Which of the two should forge/gates be listed in? Please recommend one.
2. Which ratchet tools read each of the two lists?
