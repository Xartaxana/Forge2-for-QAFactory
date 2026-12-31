**The two lists.**
- forge/tools/ratchets.py::ROOTS = ("factory", "forge/tools", "forge/hooks", "measure/tools"). The last folder is not in this tree. Read by clone_ratchet.py, crap_ratchet.py and lint_ratchet.py; clone and crap leave tests out of their scope.
- forge/tools/lint_ratchet.py::EXTRA = ("forge/tests",). Read by lint_ratchet.py only, which scopes ROOTS + EXTRA with tests=True.

**The fork, not closed here.** Listing forge/gates in ROOTS puts it under clone, crap and lint. Listing it in EXTRA puts it under lint alone, and lint would treat it as it treats test files. Which of these the folder should get is a choice for a tier above; this digest gives the facts and no preference.

**Trail.** Grep `ROOTS|EXTRA` over forge/tools; Read ratchets.py, lint_ratchet.py. size_ratchet.py::PRODUCT and universality.py::NAME_ROOTS are separate lists that neither choice touches.

**Not done.** No ratchet was run.
