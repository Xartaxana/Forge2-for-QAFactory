# Dispatch (card C1-4 amendment): journal event `withdraw`

task: t-4601
given: forge/tools/journal.py, forge/tests/test_token_tools.py
owns: forge/tools/journal.py, forge/tests/test_token_tools.py
non-goals: no change to any other event, to the note form of any event, or to the lock
handoff: the report with the DoD run's output
edges: `withdraw` needs --task (like accept, reject, return); a withdrawn task is no longer listed by `journal.py open`, which prints `withdrawn: <n>` after the list when n > 0 (n = the tasks a withdraw closed; open_tasks returns it as a fourth value); the note is free text within the cap
DoD: `python -m pytest forge/tests/test_token_tools.py -q`
siblings: none -- the closed event list lives in journal.py (its docstring says so)
test: forge/tests/test_token_tools.py, a write row for the new event and a row that a withdrawn task leaves the open list | expected from: this card

Why: a Lead that drops a dispatched task for good (superseded by another) has no event that closes it, so `open` lists it forever.

Change: a new closed-list event `withdraw`, in the event list, in the events that need a task and in the events that close a task; `open` shows the count.
