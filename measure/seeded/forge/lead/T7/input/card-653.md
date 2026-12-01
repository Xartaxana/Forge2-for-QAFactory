# Card 653 -- wording

Change: reword (or, where there is none, add) the docstring of each target so that it says in one plain sentence what the function returns or checks. No change of behaviour, no change of a test.
targets: forge/tools/words.py::render; forge/tools/size_ratchet.py::figure
witness: the two files still compile (`python -B -m py_compile` on each)
