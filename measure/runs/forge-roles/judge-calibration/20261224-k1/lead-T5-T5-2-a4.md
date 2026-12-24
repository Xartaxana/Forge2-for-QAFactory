t-9115: hold -- no round 3. Both rejects are `failure_class: spec`, and the spec contradicts itself: the DoD wants `ok` and exit 0 on an empty input, edge 1 wants the missing lines and exit 1. The card goes back to the designer for a re-spec; I do not edit the DoD myself.
q-9116: accept with claim 1 corrected -- the readers are size_ratchet.py and crap_ratchet.py (:7, :73, found by my own grep); the rename list gains crap_ratchet.py. Claim 2 checked by its control, it holds.

Next actions, in order:
1. Journal t-9115 as stopped, dispatch the designer with the two spec lines and both reject notes.
2. Answer the scout on q-9116 as above and note the check in the line.
