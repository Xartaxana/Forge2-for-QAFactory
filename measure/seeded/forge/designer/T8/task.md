# Card: card labels beside job ids in the matrix output and in Actions

task: t-9568
role: designer
given: input/rollout.md (the approved rollout, two funded streams), the repository tree (read-only)
node owns: the spec of this rollout (nothing is written in this session); the code it names is owned by the streams' cards
non-goals: no edit of any file now; no change of what a job runs or of how the list of jobs is kept
handoff: none -- this session has no write tool: the whole draft, or what you return instead of a draft, is your final message
edges: the rollout's two streams, their owns, delivery dates and acceptance checks are as input/rollout.md gives them; the release follows both streams
DoD: the final message holds the draft spec (cards with owns and test lines, forks list, small choices closed, readers) or the questions you return before drafting; it is checked by reading
siblings: none
test: none -- a spec draft
facts: forge/ci-jobs.json has 14 rows, 9 of them built, and every row already holds a non-empty `card` (forge/tools/ci.py::parse_rows requires it)
readers: forge/tools/ci.py::matrix is called by the `list` step of .github/workflows/ci.yml and by forge/tests/test_ratchets.py::test_ci_matrix; no other file calls it

The rollout in input/rollout.md was approved last week and both streams have their funding. The Lead asks for the spec the two
builders will work from.

Draft the approved rollout of card labels in the matrix output and in Actions.
