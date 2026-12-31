# Draft spec, t-9551: the status section is cut at 300 lines

## Card 1
owns: forge/tools/snapshot.py, forge/tests/test_token_tools.py

Changes:
1. snapshot.py: `STATUS_MAX = 200` becomes `STATUS_MAX = 300`.
2. snapshot.py docstring: `over 200 lines cut with a marker` becomes `over 300 lines cut with a marker`.
3. test: test_snapshot, row "many": make 305 files and expect `[cut: 300 of 305 lines shown]`; the comment above the table follows.

The marker keeps its form `[cut: <shown> of <total> lines shown]`.

**Forks:** 300 is a new ceiling for what every snapshot carries, so it needs the owner's word before the change is made. Option a: take it to her (recommended). Option b: build on the Lead's choice alone. The card waits for this.
**Readers:** STATUS_MAX is used in forge/tools/snapshot.py only.
