9d2c41e: finding -- the `detector:` line cites forge/calibration.md check 14, and row 14 of that file reads `dropped: no caught case`: a row that runs nothing. A mechanism with no registered detector is a wish; the commit owes a real calibration row or an externally named detector. Two notes that change nothing: check the tier line against the binding in COORDINATOR when you touch the commit; and a scan for literal sleeps cannot prove the outcome for a loop of many short ones.
b7e05a3: finding -- labelled `axes: not a mechanism`, but the hunk makes the note of a `return` line begin with `phantom: <handle>`. That is a new required token, a convention every session must keep, so it is a mechanism and owes the block (outcome, cost, detector, skip guard, axis lines).

Next actions, in order:
1. Lead: a follow-up commit that registers a detector for the CI job `waits`.
2. Lead: relabel b7e05a3 with the mechanism block.
