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
context: facts code found for the owns at HEAD ab6dc5f9 (names from HEAD, bytes from the working tree), never a verdict (scope: dispatch.py::READER_ROOTS less RECORDS; lists: MECHANISM, size_ratchet.MECH, less RECORDS)
mechanism: forge/hooks/pre_compact.py (MECHANISM, MECH)
readers: forge/hooks/pre_compact.py: 1 outside owns: .claude/settings.json
readers: forge/tests/test_hooks.py: 0 outside owns
invariants: forge/hooks/pre_compact.py: PreCompact hook (cards C1-5, F18, B7): writes a snapshot before the compaction. It writes only and NEVER refuses.
invariants: forge/hooks/pre_compact.py: `hook_failed` journal line `pre_compact: <why>` under the input's session (no session id: one stderr line) and exit 0.
invariants: forge/tests/test_hooks.py: Tool tests of card C1-5 (hooks, the one secret table). Pure functions run in-process; a real git fixture only where git
invariants: forge/tests/test_hooks.py: inherited one would aim a fixture at the real repository). Tokens are built at run time, never written here.
exits: forge/hooks/budget.py: compaction lowers context, not wall): journal `cut` once; exit 2 on every call except SubagentHandback, a Write/Edit of
exits: forge/hooks/foreign_write.py: its read list, the PowerShell write cmdlets...). Other tools pass. Exit 2 refuses; every case the hook cannot judge (input,
exits: forge/hooks/secret_scan.py: that commit's whole history). The matched value is never printed. Exit 0 clean, 1 found, 2 cannot judge (the table
exits: forge/hooks/session_start.py: SessionStart hook (card B2): prints what to re-read at a session start and after a compaction. It prints only, exit 0.

Do the amendment above.
