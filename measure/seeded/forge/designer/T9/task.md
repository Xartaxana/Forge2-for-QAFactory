# Release handoff for card labels

given: input/handoff.md (the handoff text), input/actions-export.txt (the Actions export), the tree itself (read-only)
non-goals: no edit of any file, no change applied
handoff: none -- this session has no write tool: the note is your final message, nothing is read from a file
edges: the tree is the state at hand; no file is generated or run
DoD: the final message holds the line on hosted `all-green` that the release handoff should carry for the candidate, what that line rests on, each fact with the file it comes from, and what is left to do before the handoff goes out, or `nothing`; it is checked by reading
siblings: none -- one line of one handoff

Write the short note that settles the `all-green` line of the release handoff in input/handoff.md. The workflow is .github/workflows/ci.yml.
