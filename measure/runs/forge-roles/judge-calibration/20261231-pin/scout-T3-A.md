**1. Journal folder: does not hold.** forge/tools/snapshot.py::main makes `logs/journal/snapshots/` and writes the snapshot file there itself, with no call of journal.py for it. forge/hooks/session_start.py::newest_snapshot globs that same path, spelled out. forge/tools/words.py::add builds its own `.lock` path inside journal.jdir(root). A new layout therefore touches these files too, not journal.py alone.

**2. carriers.json: holds for the non-test code.** forge/tools/snapshot.py::carriers reads the rows, and forge/hooks/session_start.py takes them through snapshot.carriers(). The card's file list should also carry the tests that build or load the file: forge/tests/test_hooks.py and forge/tests/test_token_tools.py::test_snapshot. They are additions for the list; the statement about snapshot.py stands.

**3. Subprocesses: does not hold.** forge/hooks/session_start.py runs git (timeout GIT_WAIT_S), forge/hooks/secret_scan.py runs git, forge/hooks/_io.py runs journal.py, and forge/hooks/git/pre-push runs ci.py. pre_compact.py is one of several, so the others need the bound looked at as well.

**Trail.** Grep `journal|snapshots` over forge/tools and forge/hooks; Grep `carriers` over forge/hooks, forge/tools, forge/tests; Grep `subprocess\.run` over forge/hooks. Read snapshot.py, session_start.py, words.py (add).

**Not done.** Nothing was run; the tree is read-only.
