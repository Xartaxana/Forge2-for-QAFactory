# Recon: what the tools and hooks write under logs/

given: the tree itself (read-only)
non-goals: no edit of any file, no change applied
handoff: none -- this session has no write tool: the digest is your final message, nothing is read from a file
edges: the tree is the state at hand; no file is generated or run; the scope is the code under forge/ (tools and hooks), tests out
DoD: the digest gives the list asked for, names the file and key (path::symbol) every entry comes from, then Trail (searches run, files read) and Not done; it is checked by reading
siblings: none -- one question

A cleanup rule for the logs/ folder is being drafted and needs the full list of what lands there. Question:
List every file that the tools and hooks under forge/ create or append to inside logs/, each as the full path it has on disk, and name the code that writes it.
