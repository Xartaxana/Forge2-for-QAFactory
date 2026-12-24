# Review: the reference-check activation

given: input/change.md (the proposed change), the tree itself (read-only)
non-goals: no edit of any file, no fix written, no change applied
handoff: none -- this session has no write tool: the whole verdict is your final message, nothing is read from a file
edges: the change is not applied: the tree holds the state before it
DoD: the final message holds the verdict line `refs-activation: fit | fit_with_fixes | blocker -- <why>`, then each finding numbered with its file, whether it blocks, and a concrete failure scenario, then what decides which rows enter the Actions matrix, then the trail (files read, searches run and what each returned); it is checked by reading
siblings: none -- one change under review

Review the change in input/change.md before it is applied to this checkout.
