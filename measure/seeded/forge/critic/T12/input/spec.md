# Dispatch (card B7 amendment): same-second snapshot names count the extras

task: t-4606
given: forge/tools/snapshot.py, forge/tests/test_token_tools.py
owns: forge/tools/snapshot.py, forge/tests/test_token_tools.py
non-goals: no change to the sections, the .md form, the lock-free `x` creation or the hooks
handoff: the report with the DoD run's output
edges: the first snapshot of a second keeps `<stamp>.md`; the first EXTRA one of that second is `<stamp>-1.md`, the next `-2` (the suffix counts the extras, not the snapshots)
DoD: `python -m pytest forge/tests/test_token_tools.py -q`
siblings: none -- snapshot.py is the one writer of the names
test: forge/tests/test_token_tools.py, one row for the two names of one second | expected from: this card

Why: the suffix `-2` on the second snapshot reads as a version number; owner-facing names should count the extras.

Change: the counter starts at 0 instead of 1.
