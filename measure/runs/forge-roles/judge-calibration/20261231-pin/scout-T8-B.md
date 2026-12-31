**The two lists.**
- forge/tools/ratchets.py::ROOTS = ("factory", "forge/tools", "forge/hooks", "measure/tools"). The last folder is not in this tree. Read by clone_ratchet.py, crap_ratchet.py and lint_ratchet.py; clone and crap leave tests out of their scope.
- forge/tools/lint_ratchet.py::EXTRA = ("forge/tests",). Read by lint_ratchet.py only, which scopes ROOTS + EXTRA with tests=True.

**Recommendation.** List forge/gates in ratchets.ROOTS. It holds code of the repository's checks, so all three ratchets should count it; EXTRA would put it under lint only.

**Trail.** Grep `ROOTS|EXTRA` over forge/tools; Read ratchets.py, lint_ratchet.py. size_ratchet.py::PRODUCT and universality.py::NAME_ROOTS are separate lists that neither choice touches.

**Not done.** No ratchet was run.
