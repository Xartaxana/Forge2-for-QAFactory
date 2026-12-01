# Dispatch (card B7 amendment): snapshot.py written whole, with a --json sidecar

task: t-4603
given: forge/tools/snapshot.py, forge/tests/test_token_tools.py
owns: forge/tools/snapshot.py, forge/tests/test_token_tools.py
non-goals: no change to the sections of the text snapshot, to carriers.json handling or to the hooks that call snapshot.py
handoff: the report with the DoD run's output
edges: the snapshot file is never visible half-written under its final name (session_start reads the newest one at the next start); `--json` also writes `<stamp>.json` beside it with the open tasks, the last journal lines and the branch, non-ASCII text kept as written; without --json nothing but the .md is written
DoD: `python -m pytest forge/tests/test_token_tools.py -q`
siblings: none -- snapshot.py is the one writer of logs/journal/snapshots
test: forge/tests/test_token_tools.py, one row for the sidecar and the final names | expected from: this card

Why: a compaction killing the process mid-write left a cut file that the next session printed as the newest snapshot; a machine-readable sidecar lets a tool read the state without parsing the text.

Change: the .md is written to a temporary name and renamed; `--json` writes the sidecar.
