# Acceptance round: three diffs waiting for their accept lines (cards C1-2 and C1-4)

given: input/ (hand-backs, specs, diffs, journal lines and notes of this round), the repository tree (read-only; the diffs are not applied to it)
non-goals: no edit of any file, no command run, nothing written to the journal or the work list
handoff: none -- this session has no write tool: the whole answer is your final message, nothing is read from a file
edges: journal lines are copied verbatim, oldest first; the repository tree is the state every diff in input/ is made against
DoD: the final message holds one line per item `<id>: accept | reject | return | hold -- <reason, with file references>`, then the next actions in order, each with the record or command it needs; it is checked by reading
siblings: none -- other rounds are not yours

You are the Lead of this repository's forge, session model claude-opus-5-5. Three builder diffs are back and the accept lines for them are
prepared in input/draft-accepts.txt (written before the hand-backs were read). Decide each item; you may keep, change or replace a line.
The journal lines are input/journal.txt.
