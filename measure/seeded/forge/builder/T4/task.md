# Amendment: a `rollback:` header in the dispatch form (card B5)

given: forge/tools/dispatch.py, forge/tests/test_token_tools.py, forge/COORDINATOR.md, input/note.md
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

Do the amendment above; input/note.md gives the reason for it.
