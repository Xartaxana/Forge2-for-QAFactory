row 41: decision: the last round announced for t-9174 is not sent. forge/COORDINATOR.md (Escalation and delegation) allows one last round only within the total ceiling of four fix rounds per card, which counts every reject class and every tier. In input/journal.txt the rejects at lines 3, 8, 11, 17 and 22 carry attempts 1 to 5, so attempts 2 to 5 are four fix rounds already run (dispatches at lines 4, 9, 12, 18). The critic dispatches at lines 6 and 20 and the replacement at line 15 after the phantom at line 14 are not fix rounds. The announced round would be the fifth, attempt 6, which the ceiling bars whatever the verdict says (input/t-9174-verdict.md: fit_with_fixes, no blocker). | left: the card goes to the Architect for its next step; no fifth round on t-9174.

Remark on the history of the card, objecting to nothing: the escalation at line 13 follows its dispatch at line 12 after the third reject at line 11, which is in order; the timestamps prove the order of the lines, not that they were written in the same turn.

Next actions, in order:
1. Architect: cut the two fixes (F1 the test row in forge/tests/test_token_tools.py, F2 the docstring clause in forge/tools/retro.py) as a new node; needs input/t-9174-verdict.md.
2. Lead: journal the stop on t-9174 and send no builder to it; needs `journal.py`.
3. Designer: re-spec the new node and have a critic read it before a builder starts; needs input/t-9174-spec.md.
