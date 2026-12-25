# N2 record part of step 3 (t-11020EEQ): the Lead's walk of the last fix round

Base: a320f834, the head the re-review t-11031EEQ read (`forge/specs/reviews/20261225-step3-N2-record-code-r2.md`, fit_with_fixes, finding R1). Fix diff a320f834..e64ec007: `history.go` +7 -3, `record_test.go` +5 -1. The base is an ancestor of the head. The round is the last one (second reject at this tier, wording only); the builder ran on the builder's model, so the Lead checks it.

- fixed: R1 -- `history.go::validate`: the row refusal and the live-set refusal end with `nothing can be recorded until the original record.yaml is restored` (one constant, `restoreRecord`).
- border: one constant and the `if err != nil` wrap the verdict's Fix line asks for ("the error returned ... gets the same ending"); no new function, state or write path.
- fit to the spec: S2 N2 names no text for a load refusal; RULES "Refusals and doors" asks for a move, and the restore is the only one a refused load leaves.
- seams: one file of this node's owns; `storage.go` not touched.
- architecture: one writer per artifact kept; the row rules stay shared by the write and the load.
- tests: one load row holds the whole text; one write row holds that the ending is absent. The live-set ending has no row: it goes to P2's dispatch as a named test row (same files, next node).
- DUPLICATION AND CONSISTENCY: one constant, two uses.
- CODE QUALITY: the wrap keeps `%w`, so `errors.Is` still finds the inner error.
- one road: no project, language or case enters.
- otherwise: no choice is added.
- VARIETY: no reachable state is stopped; texts only.
- ratchets: none changed.
- class completeness: the header refusals name their own doors (re-review); the write refusals keep their words.
- hygiene: tree clean, one commit.

dropped: at load the row rule's own words `record a finding instead` stand before the new ending -- the ending names the one move that works, and the rule's text is shared with the write, where those words are right.
dropped: `storage.go::write` also calls `validate`, so a write refused only there would print the ending -- the builder found no write that gets that far (the row rules refuse first); the call is a second guard.
