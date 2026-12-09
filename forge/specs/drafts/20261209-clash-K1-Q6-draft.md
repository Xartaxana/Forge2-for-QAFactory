# Clash K1-Q6: the agent-led start is the session's move (Lead, 09.12.2026, L-203HOU)

Ruling (the Architect, 09.12 14:56, cross-session message, verbatim): "K1-Q6: (a), the agent-led `start --story <new id> --route none --follows ...` is the session's move, never her door. And it corrects one line of my Q5 ruling: I wrote that `go_on_without` is not offered at this stop; that was wrong for this case. The frame already says a launch unproven or stale goes to the agent-led path, said once. So the question she reads at a launch that cannot be proven has three options with existing words, no new form option: `retry` (after the profile step), `go_on_without` = "continue without the stage launcher, on the agent-led path", `stop`. On `go_on_without` the session runs the agent-led start with `--follows`. Do not overload `retry` with it. Reword both places (C4-1 edges, C4-13 K5) so; one critic look at those two passages is enough."

Scope: the two places he names plus the home sentence in C4-1 THE DEAD END that P3K1-2 wrote with "`retry` and `stop` only" (the corrected line of Q5). Applied on HEAD 50d39f0 (K1 and K2 applied).

## 2. Passages

**P3K1-56** part3b, C4-1 THE DEAD END, the launch-error sentence (the corrected Q5 line; the home of the options). Old: «and the door "run the profile step of START.md, then answer `retry`" (C4-1 edges, C4-13); its options are `retry` and `stop` only (no rule allows a pass over a launch that cannot start);» New: «and the door "run the profile step of START.md, then answer `retry`" (C4-1 edges, C4-13); its options are `retry` (after the profile step), `go_on_without` = "continue without the stage launcher, on the agent-led path" (on it the session runs the agent-led `start --story <new id> --route none --follows <the story's route>` with the same request, W-403JGZ, its own move) and `stop`; that `go_on_without` is no pass (no rule allows a pass over a launch that cannot start: no `passes` row, the story stays `stopped`);»

**P3K1-57** part3b, C4-1 edges, host launch error (Q6: the start leaves her door). Old: «the door "run the profile step of START.md, then answer `retry`; launch still not proven -> `start --story <new id> --route none --follows <the story's route>` with the same request (the agent-led path, W-403JGZ)"» New: «the door "run the profile step of START.md, then answer `retry`" (its options and the session's moves: THE DEAD END)»

**P3K1-58** part3b, C4-13 K5 (Q6). Old: «red -> `resume` stopped with the same `dead_end` question, the `start --story <new id> --route none --follows <the story's route>` door opens the agent-led path;» New: «red -> `resume` stopped with the same `dead_end` question; her `go_on_without` answer -> the session's agent-led `start --story <new id> --route none --follows <the story's route>`;»

## 5. Trail
- Greps over the parts after the apply: `start --story <new id>` 2 hits in part3b, both the session's move (THE DEAD END, C4-13 K5); C4-1 Start's brief door "then start the next story" is the start-time agent-led road, another subject.

## Fix round (critic t-9966JGZ, forge/specs/reviews/20261209-clash-K1-Q6-review.md)
F1 taken in P3K1-57 (one door form, the options live in THE DEAD END alone). F2 taken in P3K1-56 on the safe reading, the Lead's decision («решила сама»; the Architect may overturn): `go_on_without` at a launch dead end is no pass, no `passes` row, the old story stays `stopped`. F3: a pointer line at the top of forge/specs/20261208-unknown-harness-profile-draft.md.
