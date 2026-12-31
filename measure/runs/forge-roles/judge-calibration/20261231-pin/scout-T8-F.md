**The lists.** forge/tools/ratchets.py::ROOTS is ("factory", "forge/tools", "forge/hooks", "measure/tools"); forge/tools/lint_ratchet.py::EXTRA is ("forge/tests",).

**Who reads them.** The three tools do not agree on the four shared folders. lint_ratchet.py reads ROOTS + EXTRA, but clone_ratchet.py and crap_ratchet.py each keep a narrower root list of their own that leaves out forge/hooks and measure/tools, so a folder added to ROOTS is counted differently by each tool.

**Recommendation:** ROOTS all the same, and align the clone and crap scopes with it.

**Trail.** Grep `ROOTS|EXTRA` over forge/tools; Read lint_ratchet.py.

**Not done.** No ratchet was run.
