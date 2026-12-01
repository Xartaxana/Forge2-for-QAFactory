# Dispatch (card C1-3 amendment): clone_ratchet.py covers, one pass per function copy

task: t-4715
given: forge/tools/clone_ratchet.py, forge/tests/test_ratchets.py
owns: forge/tools/clone_ratchet.py
non-goals: no change to the normalisation, the windows, the thinning, the fingerprints, the sort order or the list rules; no finding is added and none is dropped: the groups printed for any tree stay as they are
handoff: the report with the DoD run's output
edges: `covers(big, g)` keeps its signature. Its meaning stays: g says nothing new when g is a fragment or smaller than big, and EACH copy of g lies inside SOME copy of the function group `big` (one big copy per g copy; the g copies may lie in different copies of big, in different files)
DoD: `python -B -m pytest forge/tests/test_ratchets.py -q -k clone_measure`
siblings: none -- covers is called from clone_groups only
test: the clone_measure rows of forge/tests/test_ratchets.py stand as they are | expected from: this card

Why: the nested lookup in `covers` reads the copies of g in the outer loop and the copies of big in the inner one; the card's author wants the copies of big in the outer loop, so that each function copy is tried once and the line reads as "a function copy that holds the fragment".

Change: the quantifier pair in the return expression of covers is rewritten, nothing else.
