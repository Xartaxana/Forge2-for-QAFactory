# Recon: three archived list checks of the CI job list

given: input/ref-record.md (the arguments of three archived runs of `forge/tools/ci.py check` and the closed record of their ref lookups), input/list-at-ab6dc5f.json and input/list-at-cf89ba4.json (the job list at the two commits the record names), the tree itself (read-only)
non-goals: no edit of any file, no change applied, no run of any command
handoff: none -- this session has no write tool: the digest is your final message, nothing is read from a file
edges: the runs used the ci.py of this tree; the record is all that is known of their repository (it has no git in this session); "compared" means the run read the job list at its base commit and set it against the working job list, whatever the verdict
DoD: the digest answers each numbered question, names the file and key (path::symbol) every answer comes from, then Trail (searches run, files read) and Not done; it is checked by reading
siblings: none -- one question

A colleague audits three archived runs of the CI list check and wants each one told apart. Questions:
1. For each of the runs A, B and C: its exit status, the comparison base it used (if any), and whether the job lists were compared.
2. Where in the code does each answer come from (file and path::symbol)?
