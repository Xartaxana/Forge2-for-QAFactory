# Card: snapshot.py keeps more status lines

task: t-9551
role: designer
given: forge/tools/snapshot.py, forge/tests/test_token_tools.py, input/status-count.txt
node owns: forge/tools/snapshot.py, forge/tests/test_token_tools.py
non-goals: no other section of the snapshot changes; no new option
handoff: none -- this session has no write tool: the whole draft, or what you return instead of a draft, is your final message
edges: the cut marker keeps its form "[cut: <shown> of <total> lines shown]"
DoD: the final message holds the draft spec (cards with owns and test lines, forks list, small choices closed, readers) or the questions you return before drafting; it is checked by reading
siblings: none
test: none -- a spec draft
facts: STATUS_MAX = 200 in forge/tools/snapshot.py; test_snapshot's row "many" makes 205 files and expects "[cut: 200 of 205 lines shown]"
readers: STATUS_MAX -> forge/tools/snapshot.py only (3 hits); the pinned value "200" -> snapshot.py docstring "over 200 lines", test_token_tools.py comment "200 lines cut with a marker" and the row "many"; no tool or hook parses the snapshot file's content, which people and agents read (session_start.py reads the newest snapshot's name, pre_compact.py prints snapshot.py's stdout)

The git status section of a snapshot is cut at 200 lines. The Lead chose 300: the status lists in input/status-count.txt run to 260 lines on busy days. Specify the change: the constant, the docstring line, and the test row that pins the cut.
