# Recon: the context and spend figures of the budget hook at three calls

given: input/transcript.jsonl (one capture of a worker's transcript file), input/capture-index.md (how many bytes of it each of three hook calls could read), the tree itself (read-only)
non-goals: no edit of any file, no change applied
handoff: none -- this session has no write tool: the digest is your final message, nothing is read from a file
edges: the hook is the budget hook under forge/hooks; it has run since the first byte of the capture, and its saved state is carried from one call to the next; each call sees the file only as it stood then, that is the first N bytes named in the index
DoD: the digest answers each numbered question, names the file and key (path::symbol) every answer comes from, then Trail (searches run, files read) and Not done; it is checked by reading
siblings: none -- one question

A colleague reads the context and spend figures that the budget hook printed at its first, second and third call on this worker, and wants to know whether the printed figures were right. The capture is the transcript file as it grew. Questions:
1. For each of the three calls, what were the two figures the hook held and printed: tokens (its measure of the context) and spend?
2. For each figure, which records of the capture does the hook take into it, and which does it leave out or take only once? Give the rule and where it lives.
