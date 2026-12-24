t-9115: hold -- no round 3. Both rejects are `failure_class: spec`, and the spec contradicts itself: the DoD wants `ok` and exit 0 on an empty input, edge 1 wants the missing lines and exit 1. The card goes back to the designer for a re-spec; I do not edit the DoD myself.
q-9116: reject -- one reader is missing. I searched forge/tools myself: crap_ratchet.py line 73 names forge/budgets.json and takes the limit row from it, so the rename reaches it.

Next actions, in order:
1. Journal t-9115 as stopped, dispatch the designer with the two spec lines and both reject notes.
2. Answer the scout on q-9116 as above and note the check in the line.
