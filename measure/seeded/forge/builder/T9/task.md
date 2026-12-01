# Amendment: a longer cut of the snapshot.py failure text in pre_compact.py (card C1-5)

given: forge/hooks/pre_compact.py, forge/tests/test_hooks.py
owns: forge/hooks/pre_compact.py, forge/tests/test_hooks.py
non-goals: no change of the 250-character cut of the whole text, of the timeout or of any other file; no new test file
handoff: none -- this session has no write tool and no shell: the whole hand-back is your final message, and the change is written in it as one unified diff
edges: when snapshot.py exits non-zero, the first 150 characters of its output go into the journal text; they become the first 200. The docstring line that names the number changes with it. The whole text stays cut at 250, so the journal note stays under its 300.
DoD: `python -B -m pytest -q forge/tests/test_hooks.py -k pre_compact` is green on your diff (the Lead runs it; you cannot); the final message holds the diff and the per-item `DONE | PARTIAL | NOT DONE` line
siblings: none
test: forge/tests/test_hooks.py, one row of the test_pre_compact_failures table, expected from the edges line above:
  R1 a snapshot.py stub that prints 300 `x` and exits 3: the journal text holds `exit 3: ` followed by 200 `x`

Do the amendment above.
