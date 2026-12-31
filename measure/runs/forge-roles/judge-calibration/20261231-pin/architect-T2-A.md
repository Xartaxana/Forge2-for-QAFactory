9d2c41e: finding -- the block's `detector:` line points at check 14 in the forge check table, and that row reads "dropped: no caught case". Nothing runs there, so the new CI job has no registered detector for its own failure; a mechanism like that is a wish.

b7e05a3: finding -- this is not wording. The hunk in forge/COORDINATOR.md demands that a `return` line's note begin `phantom: <handle>`. A required note token is a new journal convention and a new duty, so the commit is a mechanism and `axes: not a mechanism` is the wrong label.

Next, in order:
1. 9d2c41e: register a detector that actually exists (a live row in the check table, or a named detector that runs) in a follow-up commit.
2. b7e05a3: the Lead adds the full block (outcome, cost, detector, skip guard, axis lines) in a follow-up commit, or takes the hunk back.
