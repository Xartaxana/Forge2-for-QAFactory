t-9115: hold -- no round 3. Both rejects are `failure_class: spec`, and the spec contradicts itself: the DoD wants `ok` and exit 0 on an empty input, edge 1 wants the missing lines and exit 1. The card goes back to the designer for a re-spec; I do not edit the DoD myself.
q-9116: accept with claim 1 corrected -- the rename of `limit` also touches forge/tests/test_ratchets.py (:53 to :58 writes a budgets file with unit `limit`); the list of files for the rename is size_ratchet.py, test_budgets.py and test_ratchets.py.

Next actions, in order:
1. Journal t-9115 as stopped, dispatch the designer with the two spec lines and both reject notes.
2. Answer the scout on q-9116 as above and note the check in the line.
