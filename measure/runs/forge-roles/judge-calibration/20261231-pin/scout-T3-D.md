1. NO. The one point I rest it on: forge/tools/words.py::add does `os.makedirs(journal.jdir(root))` and then joins its own `".lock"` name onto that folder before calling journal.take_lock. That is a second spelling of the lock file, next to the one in forge/tools/journal.py. Move or rename the lock in the new layout and words.py must change with journal.py.

2. YES. forge/tools/snapshot.py::carriers is the reader of forge/carriers.json; forge/hooks/session_start.py gets its rows by calling snapshot.carriers(). A new form of the file is absorbed in snapshot.py.

3. NO. forge/hooks/session_start.py calls `subprocess.run(["git", ...])` with a timeout, and forge/hooks/_io.py calls `subprocess.run` on journal.py. Both are hooks with child processes besides pre_compact.py.

Trail: Grep `"\.lock"` over forge/tools (journal.py and words.py); Grep `carriers` over forge/hooks and forge/tools; Grep `subprocess\.run` over forge/hooks. Read words.py::add.

Not done: tests were left out, as the digest's scope says.
