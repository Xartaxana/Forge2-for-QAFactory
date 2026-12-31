Statement 1 is wrong. forge/hooks/_io.py also gets lines into logs/journal/: it starts forge/tools/journal.py as a child process with `--event` and `--by`. So the folder has a second party writing to it besides journal.py's own command line, and the card should list _io.py.

Statement 2 holds, with one condition worth writing down: the conclusion "snapshot.py alone" stays true only while snapshot.carriers() keeps returning what it returns now, a list of `what -> carrier` strings and an error text. If the new form of the file changes that return, session_start.py, which consumes it, has to follow. Keep the return as it is and only snapshot.py changes.

Statement 3 is wrong: forge/hooks/session_start.py runs git through subprocess.run, so pre_compact.py is not the only hook that starts a subprocess.

Trail: Grep `journal` over forge/hooks; Grep `carriers` over forge/hooks and forge/tools; Grep `subprocess` over forge/hooks. Read _io.py, session_start.py, snapshot.py::carriers.

Not done: forge/tools was not searched for other writers of the folder.
