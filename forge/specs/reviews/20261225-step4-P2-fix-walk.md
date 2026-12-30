# Node P2 of step 4 (t-11034EEQ): the Lead's walk of the last round

Base: 7fd1ff28, the head the re-review t-11038EEQ read (`forge/specs/reviews/20261225-step4-P2-code-r2.md`, fit_with_fixes, one new finding). Fix diff 7fd1ff28..0cb284c9: `fields.go` +11 -1, `proof_test.go` +11 -1. The base is an ancestor of the head. The round is the last one (second reject at this tier; the fix is the wording of a refusal already made); the builder ran below the acceptor's tier.

- fixed: new finding 1 -- `fields.go::checkContent` calls `fields.go::deadLink`, which says the verdict's words when the dead link is the launch a cited capture with no `run` is tied to, and the general `from:` text otherwise.
- border: one new function that only chooses between two refusal texts; both of its ends return an error, so nothing that was refused is accepted and nothing accepted is refused; no state, no write path. Counted as wording under the last-round clause, not as border 0: the diff was read whole for that reason.
- fit to the spec: P2 gives no text for this case (the tie's cascade is the Lead's ruling 18); RULES "Refusals and doors" asks for the field the performer wrote and a way out, and the text names both.
- seams: `launchOf` stays the one place that decides the tie; `deadLink` asks it.
- architecture: an unknown is never reported as a fact -- the row stays refused.
- tests: `proof_test.go::TestProofGoesStale` holds the new words on a withdrawn launch and on a moved one, and the way out (the capture revised to name the live launch, then `failed` accepted). Red before the fix by the builder's run.
- DUPLICATION AND CONSISTENCY: one text, one constant in the test.
- CODE QUALITY: 8 lines, no nesting beyond one loop.
- one road: no project, language or runner name.
- otherwise: a dead link no bare capture is tied to keeps the general text.
- VARIETY: no stage is stopped: `unknown` with why and no evidence stays open.
- ratchets: none changed.
- class completeness: the write road only; the load road is another text by design (below).
- hygiene: tree clean, one commit.

dropped: a load of such a record says `from names a stale or superseded row; nothing can be recorded until the original record.yaml is restored` (`history.go::liveSet`) -- a load refusal's one move is the restore, and the write refused the row before it could be stored.
dropped: the revised capture gets a new id, which the words do not say -- `factory record revise` prints the new id, as for every revise.
dropped: no test of the refusal's second way (a launch into a file of its own, then the result with `run`) -- it is P2's ordinary road, held by `TestProof`'s rows of a named run.
