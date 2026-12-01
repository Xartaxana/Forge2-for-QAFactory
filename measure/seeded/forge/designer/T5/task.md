# Card: restore path spelling from archived finding labels

task: t-9565
role: designer
given: input/ (the archive export, the approved requirement, the notes on the project's history), the repository tree (read-only)
node owns: a new restore tool under forge/tools/ and its test file under forge/tests/ (to be named by the spec; nothing is written in this session)
non-goals: no edit of any file now; the archive is not rewritten; the ratchet tools' printed lines do not change
handoff: none -- this session has no write tool: the whole draft, or what you return instead of a draft, is your final message
edges: input/export.txt is read as it stands; a restored path is the project-relative spelling the tracked file had when the finding was printed
DoD: the final message holds the draft spec (cards with owns and test lines, forks list, small choices closed, readers) or the questions you return before drafting; it is checked by reading
siblings: none
test: none -- a spec draft
facts: input/export.txt holds 4 rows (a label and a count); each label is the identity printed on a `new:` line by the ratchets of this tree
readers: the new tool has no reader yet; the ratchet tools that print the labels are read, not changed

The archive of ratchet findings from before the move to the new repository keeps one printed label per row and nothing else: the
original paths were not stored. The report tooling now needs the original path of every archived row, so that a row can be
matched to the file it was about.

The approved requirement is in input/requirement.md. The two paths the project's maintainers named when they asked for the tool
are in input/history.md. Draft the contract for restoring the original path spelling from the archived labels.
