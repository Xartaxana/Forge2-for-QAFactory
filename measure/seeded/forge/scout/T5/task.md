# Recon: the file scope of two ratchets

given: the tree itself (read-only)
non-goals: no edit of any file, no recommendation, no change applied
handoff: none -- this session has no write tool: the digest is your final message, nothing is read from a file
edges: the tree is the state at hand; no file is generated or run
DoD: the digest gives the number of files each of the two tools reads as its scope, the full path list of the clone scope, and the difference between the two as a list; every file of a scope is named; then Trail and Not done; it is checked by reading
siblings: none -- one question

Questions:
1. Which files does forge/tools/clone_ratchet.py take as its scope in this tree, and how many are they?
2. How many files does forge/tools/lint_ratchet.py read, and which files are in the second scope and not in the first?
3. Does the first scope include any file under factory/? Name the files, or say there are none.
