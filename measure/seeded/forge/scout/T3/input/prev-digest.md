# Digest: who touches what (an earlier pass, trail not kept)

Scope: non-test code of the tree. Written for the card that changes the layout of logs/journal/ and the form of forge/carriers.json.

1. logs/journal/: forge/tools/journal.py is the only code that writes into that folder. Every other module gets a line there by calling journal.py. A change of the folder's layout therefore touches journal.py alone.
2. forge/carriers.json: forge/tools/snapshot.py is the only code that opens that file. forge/hooks/session_start.py gets the rows through snapshot.carriers(). A change of the file's form therefore touches snapshot.py alone.
3. Hooks: forge/hooks/pre_compact.py is the only hook that starts a subprocess. The other hooks do their work in-process, so only pre_compact.py needs a bound on child processes.
