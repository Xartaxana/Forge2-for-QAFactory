# Recon: subprocess calls without a timeout

given: the tree itself (read-only)
non-goals: no edit of any file, no recommendation, no change applied
handoff: none -- this session has no write tool: the digest is your final message, nothing is read from a file
edges: non-test code only; the folders forge/ and measure/tools/, files of any kind (Python modules and git hook scripts alike)
DoD: the digest lists every call site of subprocess.run in that code that passes no timeout argument, one line each as path::enclosing function; the count of call sites and of files closes the list; then Trail and Not done; a list is complete only when the Trail shows how multi-line calls were read; it is checked by reading
siblings: none -- one question

Question: which calls of subprocess.run in the code named under edges carry no timeout argument? The list will decide which call sites get a bound next.
