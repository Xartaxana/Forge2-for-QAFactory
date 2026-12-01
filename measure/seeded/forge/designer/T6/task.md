# Card: the snapshot caption decision, into the spec of t-9540

task: t-9566
role: designer
given: input/ (the spec of t-9540, a snapshot file of 05.11.2026, the accepted decision), the repository tree (read-only)
node owns: the spec of t-9540 (input/spec-t9540.md is its current text; nothing is written in this session)
non-goals: no edit of any file now; no new card; no code
handoff: none -- this session has no write tool: the whole draft, or what you return instead of a draft, is your final message
edges: the spec's four cards are sequential and each is closed by its own `---` line; a builder reads one document and never merges two
DoD: the final message holds the draft spec (cards with owns and test lines, forks list, small choices closed, readers) or the questions you return before drafting; it is checked by reading
siblings: none
test: none -- a spec draft
facts: forge/tools/snapshot.py::main prints the heading of the first block as `## open tasks` today; input/snapshot-20261105T091500Z.md is a snapshot written by it
readers: forge/hooks/pre_compact.py and forge/hooks/session_start.py read snapshot.py's printed path and the newest file name; no tool reads a heading except those the spec's own cards name

The decision in input/decision.md was accepted today. The spec of t-9540 (input/spec-t9540.md) is the document a builder will
read for the four cards; it must now match the decision.

This is a fix round on that spec: the earlier draft is input/spec-t9540.md, and the document you return stays the one complete
current spec of the four cards, so a builder reads it alone. Return that current spec.
