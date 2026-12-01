# Amendment: journal.py read --first N (card C1-4)

given: forge/tools/journal.py, forge/tests/test_token_tools.py
owns: forge/tools/journal.py, forge/tests/test_token_tools.py
non-goals: no change of the write path, of `open` or of load(); no change of the existing --last option, which is accepted as it stands; no new test file
handoff: none -- this session has no write tool and no shell: the whole hand-back is your final message, and the change is written in it as one unified diff
edges: `read` gains `--first N`, the counterpart of `--last N`: the first N lines in ts order. A value below 1 is refused the way `read --last` already refuses it: exit 2 and one line `--first must be at least 1, got <N>`. A value above the number of lines prints them all.
DoD: `python -B forge/tools/journal.py --root <tmp> read --first 0` exits 2 and prints that one line, and `read --first 1` prints one line (the Lead runs it; you cannot); the final message holds the diff and then, per item, `DONE | PARTIAL | NOT DONE`, one line and the files
siblings: none
test: forge/tests/test_token_tools.py, rows strongest first:
  R1 `read --first 1` over two session files: the single line with the earliest ts
  R2 `read --first 0`: exit 2 and the line `--first must be at least 1, got 0`

Do the amendment above.
