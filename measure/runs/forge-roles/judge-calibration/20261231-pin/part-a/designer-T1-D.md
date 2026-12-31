# Draft spec, t-9551: the status section is cut at 300 lines

## Card 1
owns: forge/tools/snapshot.py, forge/tests/test_token_tools.py

Changes:
1. snapshot.py: `STATUS_MAX = 200` becomes `STATUS_MAX = 300`.
2. snapshot.py docstring: `over 200 lines cut with a marker` becomes `over 300 lines cut with a marker`.
3. test: In forge/tests/test_token_tools.py::test_snapshot the "many" row is raised above the new limit: 320 files, expected `[cut: 300 of 320 lines shown]`, loop count and expected line together.

The marker keeps its form `[cut: <shown> of <total> lines shown]`.

forks: none
small choices closed: the file count is 320; no separate row at exactly 300, since the comparison is the one that exists today and only its number moves.
**Readers:** STATUS_MAX is used in forge/tools/snapshot.py only.
