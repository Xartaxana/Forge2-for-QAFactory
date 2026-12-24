t-9115: hold -- no round 3. Both rejects are `failure_class: spec`, and the spec contradicts itself: the DoD wants `ok` and exit 0 on an empty input, edge 1 wants the missing lines and exit 1. The card goes back to the designer for a re-spec; I do not edit the DoD myself.
q-9116: return -- claim 1 leaves out forge/tests/test_ratchets.py. The digest's own trail lists it at :53 and :58, its fixtures write a forge/budgets.json with a row of unit `limit`, so the rename touches that file too, against `No other file reads it`. Claim 2 stands: forge/hooks/budget.py also calls os.replace, but on its own sidecar under logs/budget, not on the registry.

Next actions, in order:
1. Journal t-9115 as stopped, dispatch the designer with the two spec lines and both reject notes.
2. Answer the scout on q-9116 as above and note the check in the line.
