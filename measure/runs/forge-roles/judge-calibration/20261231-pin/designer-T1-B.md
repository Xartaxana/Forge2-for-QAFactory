# Draft spec, t-9551: the status section is cut at 300 lines

## Card 1
owns: forge/tools/snapshot.py, forge/tests/test_token_tools.py

Changes:
1. snapshot.py: `STATUS_MAX = 200` becomes `STATUS_MAX = 300`.
2. snapshot.py docstring: `over 200 lines cut with a marker` becomes `over 300 lines cut with a marker`.
3. test: test_snapshot, row "many": make 305 files and expect `[cut: 300 of 305 lines shown]`; the comment above the table follows.

The marker keeps its form `[cut: <shown> of <total> lines shown]`.

**Forks:** none.
questions: do you also want a row at exactly 300 files (no cut)? I would add it, but the card stands as written and can be built now.
**Readers:** no production code reads the snapshot body. One correction to the header: forge/tests/test_token_tools.py::test_snapshot does read it (`snaps[0].read_text()`); that test is the card's own.
