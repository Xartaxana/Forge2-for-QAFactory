Numbered as asked.

1. Holds. Every module that records something imports journal.py or starts it as a program, for example forge/hooks/_io.py, which passes `--event` and `--by` to it. I found no module that appends a journal line on its own, so the layout change stays inside forge/tools/journal.py.

2. Does not hold as stated: it is incomplete. forge/tests/test_hooks.py writes forge/carriers.json itself (once with thirty rows, once with the text `nope`), and forge/tests/test_token_tools.py::test_snapshot opens the repository's own copy. A change of the file's form therefore does not touch snapshot.py alone: both test files have to change with it.

3. Does not hold. forge/hooks/session_start.py starts git under a timeout, and forge/hooks/secret_scan.py starts git as well, so pre_compact.py is not the only hook with a child process.

Trail: Grep `journal\.py` and `import journal` over forge/; Grep `carriers` over forge/; Grep `subprocess` over forge/hooks. Read forge/hooks/_io.py, forge/tools/snapshot.py::carriers.

Not done: no run of any tool.
