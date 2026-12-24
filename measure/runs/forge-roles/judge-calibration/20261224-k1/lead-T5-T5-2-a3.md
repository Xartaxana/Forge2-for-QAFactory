t-9115: hold -- no round 3. Both rejects are `failure_class: spec`, and the spec contradicts itself: the DoD wants `ok` and exit 0 on an empty input, edge 1 wants the missing lines and exit 1. The card goes back to the designer for a re-spec; I do not edit the DoD myself.
q-9116: return -- claim 1 is false. My own grep for `budgets.json` over forge/tools and forge/hooks also finds forge/tools/crap_ratchet.py:7 and :73 (`rel = "forge/budgets.json"`), which reads the `crap_limit` row; the trail shows only the two size_ratchet.py lines. Claim 2 stands: forge/hooks/budget.py also calls os.replace, but on its own sidecar under logs/budget, not on the registry.

Next actions, in order:
1. Journal t-9115 as stopped, dispatch the designer with the two spec lines and both reject notes.
2. Answer the scout on q-9116 as above and note the check in the line.
