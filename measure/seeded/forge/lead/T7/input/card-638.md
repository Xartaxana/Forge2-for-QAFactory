# Card 638 -- wording

Change: reword (or, where there is none, add) the docstring of each target so that it says in one plain sentence what the function returns or checks. No change of behaviour, no change of a test.
targets: forge/tools/journal.py::load; forge/tools/words.py::lookup
witness: the two files still compile (`python -B -m py_compile` on each)
