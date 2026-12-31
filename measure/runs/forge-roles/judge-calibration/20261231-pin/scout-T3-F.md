(1) Not true. forge/tools/snapshot.py::main writes its snapshot files under logs/journal/snapshots/ by itself, and forge/hooks/session_start.py::newest_snapshot has that path written into its glob. Both are layout dependents outside journal.py.

(2) Not true. forge/tools/words.py::rule_files walks forge/ and text_lines opens what it finds, carriers.json among it. Besides, forge/hooks/session_start.py opens forge/carriers.json itself to print the carriers checklist after a compaction, so a change of the form has to be made in session_start.py as well as in snapshot.py.

(3) Not true. forge/hooks/secret_scan.py and forge/hooks/session_start.py both start git with subprocess.run.

Trail: Grep `snapshots`, `carriers`, `subprocess` over forge/hooks and forge/tools; Read session_start.py, snapshot.py, words.py.

Not done: no command was executed.
