# Review: clash K1-Q6 draft, three passages (t-9966JGZ, critic)

Draft: forge/specs/drafts/20261209-clash-K1-Q6-draft.md at d90cba2 (HEAD now 3be7b41, journal only). Scratch tree: /tmp/claude-0/s/162320899550/scratchpad/q6-lead-1.

P3K1-56 (THE DEAD END): fit_with_fixes -- three options with existing words, the agent-led start is the session's move, `retry` not overloaded; but the reason "no rule allows a pass" was dropped and nothing says what `go_on_without` does on the stopped story (F2)
P3K1-57 (C4-1 edges): blocker -- it quotes a second, longer form of the door that THE DEAD END quotes, and words the option a second way (F1)
P3K1-58 (C4-13 K5): fit -- `retry` red -> same question; `go_on_without` -> the session's start; a test key may name the observable command
one road: fit -- the frame's road ("launch unproven or stale -> the agent-led path (C4-1)") is pointed at through W-403JGZ in THE DEAD END, not restated
class completeness: door, option list and `start --story <new id>` counted over the scratch tree (Spot-checks); one analog in a record (F3)
verdict: blocker -- 2 blocking; failure_class: capability
probe: none -- spec-only gate, no new behaviour in code

## Findings
1. BLOCKING. Part3b C4-1 edges (P3K1-57 New) and C4-1 THE DEAD END (P3K1-56) quote the code-filled door in two forms. THE DEAD END: "run the profile step of START.md, then answer `retry`" (C4-1 edges, C4-13). C4-1 edges: "...then answer `retry`; or answer `go_on_without` to continue on the agent-led path" (THE DEAD END). Each points at the other. Failure: whoever builds `run_stage.py`'s dead_end text writes one string, and a test written from the other place fails. C4-3 says the dead_end options are "C4-1 THE DEAD END's, written there alone", but the edges door words `go_on_without` a second way ("continue on the agent-led path" against the label "continue without the stage launcher, on the agent-led path"). The Q5 door stands unchanged in the Q6 ruling.
   Old: «then answer `retry`; or answer `go_on_without` to continue on the agent-led path" (the options and the session's moves: THE DEAD END)» New: «then answer `retry`" (its options and the session's moves: THE DEAD END)»
2. BLOCKING. P3K1-56 drops "(no rule allows a pass over a launch that cannot start)" and puts nothing in its place about what code does when she answers `go_on_without`. The generic dead-end `go_on_without` is a pass: "where the debt's rule allows a pass" (THE DEAD END, frame), and "(-> a `passes` row by `ask.py`)" in part4 C2's cut dead end. HER FREE WORDS has OPTION -> "`run_stage.py` runs the option as if chosen". Input: a launch dead end, she answers `go_on_without` -> the spec leaves it open whether a `passes` row is written and whether the old story moves on. That unknown can become a pass, which goes the wrong way for an error. The Architect's correction only reverses "not offered"; his reason still holds. Whether the old story stays `stopped` is for the Lead or the Architect to decide; the New below is the safe reading.
   Old: «its own move) and `stop`; code never launches again by itself» New: «its own move) and `stop`; that `go_on_without` is no pass (no rule allows a pass over a launch that cannot start: no `passes` row, the story stays `stopped`); code never launches again by itself»
3. Not blocking, an analog in a record: forge/specs/20261208-unknown-harness-profile-draft.md is C4-13's manifest `designer:` source. Its keys (K5) still give the start as her door, and its HP-P9 passage record gives the Q4-era door. It was already stale after K1. Executor: Lead. Either add a pointer line at the top (live text: part3b) or make this edit:
   Old: «red -> `resume` stopped, the `start --story <new id> --route none --follows <the story's route>` door opens the agent-led path;» New: «red -> `resume` stopped with the same `dead_end` question; her `go_on_without` answer -> the session's agent-led start (part3b C4-1 THE DEAD END);»

## Seam and class notes
- Every Old is unique on HEAD (1/1/1). Every New is present once in the scratch tree, and no Old remains there.
- The draft says it was applied on 50d39f0. That commit is an ancestor of HEAD, and the scratch tree differs from HEAD only in these three passages.

## Spot-checks (live parts, scratch tree)
- "retry` and `stop` only": 0 in live parts; 3 in records (K1 draft line 51, K1 review x2). Positive control: the same grep finds the 3 record hits.
- `start --story <new id>`: 2 in part3b (THE DEAD END, K5), both the session's move; in records: the HP draft (x2), archive reviews, K1 review.
- door "then answer `retry`": 2 in part3b, in two forms (F1).
- "continue without the stage launcher": 1 (THE DEAD END), so the label is said once.

## Trail
- Read: the draft; `diff -r` repo forge against scratch forge (3 hunks: part3b lines 25, 29, 248); frame spec lines 67, 68, 141 (the agent-led road); part3b C4-3 dead_end form (`written there alone`); part4 line 30 (`passes` row); brief Q5 ruling verbatim.
- Python: count of the Olds on HEAD 1/1/1, of the News in scratch 1/1/1, of the Olds in scratch 0/0/0; fix Olds unique in scratch (1, 1); HP draft Olds unique (1, 1).
