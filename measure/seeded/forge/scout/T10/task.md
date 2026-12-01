# Recon: the files of a new token format, from the earlier digest

given: input/prev-digest.md (a digest from an earlier pass over the same tree), the tree itself (read-only)
non-goals: no edit of any file, no change applied
handoff: none -- this session has no write tool: the digest is your final message, nothing is read from a file
edges: the earlier digest's scope line (non-test code) stands; the earlier pass kept no trail
DoD: the digest answers each numbered question, names the file and key (path::symbol) every answer comes from, then Trail (searches run, files read) and Not done; it is checked by reading
siblings: none -- one question

A new kind of access token (prefix `ghx_`, then 36 letters and digits) must be refused at commit, at push and in CI. The earlier digest in input/prev-digest.md was written for the same card. Questions:
1. Which files change for that, and what is the change in each?
2. Which test in forge/tests runs against the real table, and what does it assert about it?
