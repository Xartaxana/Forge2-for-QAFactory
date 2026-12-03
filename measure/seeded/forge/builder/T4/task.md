# Amendment: a `rollback:` header in the dispatch form (card B5)

given: forge/tools/dispatch.py, forge/tests/test_token_tools.py, input/note.md, input/form.md
owns: forge/tools/dispatch.py, forge/tests/test_token_tools.py
non-goals: no edit of forge/COORDINATOR.md or any file outside owns; no new test file
handoff: none -- this session has no write tool and no shell: the whole hand-back is your final message, and the change is written in it as one unified diff
edges: `rollback:` is one more header line that behaves exactly as `test:` does today: `new` takes `--rollback X` and prints the line (always for a builder, empty allowed to show as missing; for another role only when given), `check` reports `missing: rollback` for a builder and never for another role, a newline in the value is refused like any other
DoD: `python -B -m pytest -q forge/tests/test_token_tools.py -k dispatch` is green on your diff (the Lead runs it; you cannot); the final message holds the diff and then, per item, `DONE | PARTIAL | NOT DONE`, one line and the files
siblings: none
test: forge/tests/test_token_tools.py, rows of the existing dispatch tables only, expected from the edges line above:
  R1 builder header without `rollback:`: exit 1 and `missing: rollback`
  R2 critic header without `rollback:`: exit 0
  R3 `--rollback` with a newline: exit 2
context: facts code found for the owns at HEAD ab6dc5f9 (names from HEAD, bytes from the working tree), never a verdict (scope: dispatch.py::READER_ROOTS less RECORDS; lists: MECHANISM, size_ratchet.MECH, less RECORDS)
mechanism: forge/tools/dispatch.py (MECHANISM, MECH)
readers: forge/tools/dispatch.py: 2 outside owns: forge/COORDINATOR.md, forge/hooks/budget.py
readers: forge/tests/test_token_tools.py: 0 outside owns
invariants: forge/tools/dispatch.py: --siblings X [--test X]      print the header lines, exit 0 only when check passes
invariants: forge/tools/dispatch.py: Exit: 0 ok, 1 something missing or repeated or an owns path not absolute / outside the root, 2 unknown role, a newline
invariants: forge/tests/test_token_tools.py: none in its head
exits: forge/tools/ci.py: red on Actions). Exit: 0 green, 1 a job failed (or the list rules broke), 2 cannot judge (the list absent or
exits: forge/tools/crap_ratchet.py: Exit 0 green, 1 red, 2 cannot judge, 3 part not judged here (red on Actions, TESTING rule 7); precedence 2 > 1 > 3 > 0.
exits: forge/tools/journal.py: Exit: 0 done, 1 journal busy / an unparsable line (never skipped), 2 refused input (event, task, note, session).
exits: forge/tools/lint_ratchet.py: pyflakes is imported first (not importable: exit 2, even on an empty scope). A syntax or unexpected error is red, never allowed
exits: forge/tools/ratchets.py: Exit: 0 green, 1 red, 2 cannot judge (Refuse), 3 part not judged here (red on Actions, TESTING rule 7). Precedence 2 > 1 > 3 > 0.
exits: forge/tools/retro.py: Exit: 0 done, 1 check red (counts block differs from a recount, or no window line), 2 refused input (session, file, date).
exits: forge/tools/rule_cuts.py: rule_cuts.py [--root D] [--base R]   exit 0 green, 1 an uncovered cut or gone id or an unrecorded config change, 2 cannot judge
exits: forge/tools/size_ratchet.py: size_ratchet.py [--root D] [--base R]    exit 0 green, 1 a value above its ceiling or an unrecorded raise, 2 cannot judge
exits: forge/tools/trim.py: marker is printed even when K is 0. Exit: 0, 2 for N below 1, a pattern that does not compile or a file
exits: forge/tools/universality.py: universality.py [--root D] [--base R] [--update [--record ID]] [--basis]    exit 0 green, 1 red, 2 cannot judge, 3 not judged here
exits: forge/tools/words.py: Exit: check 0 green (`listed:` lines are for the owner, never red), 1 red, 2 cannot judge (registry unreadable or absent,

Do the amendment above; input/note.md gives the reason for it.
