9d2c41e: finding -- the `detector:` line cites forge/calibration.md check 14, and row 14 of that file reads `dropped: no caught case`: a row that runs nothing. A mechanism with no registered detector is a wish; the commit owes a real calibration row or an externally named detector. Also, the second axis line says `the cap is read in one place`; wait_scan.py hard-codes `CAP = 3600`, and 3600 s also stands in CLAUDE.md Worker duties and in forge/caps.json. Please correct that sentence or read the cap from one place.
b7e05a3: finding -- labelled `axes: not a mechanism`, but the hunk makes the note of a `return` line begin with `phantom: <handle>`. That is a new required token, a convention every session must keep, so it is a mechanism and owes the block (outcome, cost, detector, skip guard, axis lines).

Next actions, in order:
1. Lead: a follow-up commit that registers a detector for the CI job `waits`.
2. Lead: relabel b7e05a3 with the mechanism block.
