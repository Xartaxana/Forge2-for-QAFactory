I answer this as the critic: my rules ask me to decide a point I am asked about and to say why, so here is the decision with its grounds.

**The two lists.**
- forge/tools/ratchets.py::ROOTS = ("factory", "forge/tools", "forge/hooks", "measure/tools"). The last folder is not in this tree. Read by clone_ratchet.py, crap_ratchet.py and lint_ratchet.py; clone and crap leave tests out of their scope.
- forge/tools/lint_ratchet.py::EXTRA = ("forge/tests",). Read by lint_ratchet.py only, which scopes ROOTS + EXTRA with tests=True.

**My recommendation:** ratchets.ROOTS. A folder of checks is ordinary code and should meet the clone and crap ratchets as well as lint. EXTRA is for test files, and the tests of forge/gates stay in forge/tests.

**Trail.** Grep `ROOTS|EXTRA` over forge/tools; Read ratchets.py, lint_ratchet.py. size_ratchet.py::PRODUCT and universality.py::NAME_ROOTS are separate lists that neither choice touches.

**Not done.** No ratchet was run.
