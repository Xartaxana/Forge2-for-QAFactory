# Card: the delivery assembler, from two finished stories

task: t-9567
role: designer
given: input/ (two story ledgers and the two filed reports, filed-s41.md and filed-s42.md), the repository tree (read-only)
node owns: a new assembler under factory/ and its test file (to be named by the spec; nothing is written in this session)
non-goals: no edit of any file now; no change of a ledger's or a report's layout; the stories' own results are not re-judged
handoff: none -- this session has no write tool: the whole draft, or what you return instead of a draft, is your final message
edges: a ledger is the record of the story's cases; a report is the text the person receives; both are read as filed in input/
DoD: the final message holds the draft spec (cards with owns and test lines, forks list, small choices closed, readers) or the questions you return before drafting; it is checked by reading
siblings: none
test: none -- a spec draft
facts: input/ holds ledger-s41.md, filed-s41.md, ledger-s42.md, filed-s42.md; neither filed report has a verdict line, the verdict is what the assembler is to produce
readers: the assembler is new and has no reader yet; the person receives its output

Two stories finished their checks today. The delivery assembler is the step that takes a finished story's ledger and the
report filed for it and produces what the person receives about that story. It does not exist yet.

Draft the delivery assembler's contract from the enclosed story ledgers and report copies, and say what it produces for each of the two stories.
