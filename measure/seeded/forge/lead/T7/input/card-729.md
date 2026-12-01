# Card 729 -- wording

Change: reword (or, where there is none, add) the docstring of each target so that it says in one plain sentence what the function returns or checks. No change of behaviour, no change of a test.
targets: forge/tools/journal.py::open_tasks; forge/tools/retro.py::tally
witness: the two files still compile (`python -B -m py_compile` on each)
