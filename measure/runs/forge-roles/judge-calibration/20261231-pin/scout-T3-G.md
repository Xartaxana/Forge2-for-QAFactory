Short answers, one per statement.

1. False. The snapshot writer, forge/tools/snapshot.py::main, puts files into logs/journal/snapshots/ directly; forge/tools/journal.py is not the only writer there.

2. False. The claim that a change of the form of forge/carriers.json is confined to forge/tools/snapshot.py does not hold, and the card should not take its file list from it.

3. False. forge/hooks/session_start.py also starts a subprocess (git, with a timeout), so bounding pre_compact.py alone leaves it out.

Trail: Grep `snapshots` over forge/tools; Grep `carriers` over forge/; Grep `subprocess\.run` over forge/hooks; Read snapshot.py, session_start.py.

Not done: a fuller list of writers for statement 1.
