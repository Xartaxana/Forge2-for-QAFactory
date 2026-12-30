# Re-review t-11130HXU: team factory, design v2, plan v5, store map (critic, 26.12.2026)

Read at 3ce0b9a0. Nothing under review was changed.

## Verdict

- design: blocker -- one defect, N1: a shared stand left in an unknown state looks clean to the next colleague. The rest of v2 is sound, with small fixes
- plan: fit_with_fixes -- four lines still carry the old text (N5); success item 6 cannot be judged yet (F12)
- store map: fit_with_fixes -- one new personal record is missing (N9)
- failure_class: capability

"Blocks" means: before a phase spec is drafted from section 9. No release 2.0.0 work is held.

## F1 to F12

- F1: closed -- design 12, 14. Neighbour left open: N7
- F2: closed with a new defect -- a lone tester is asked again (N4). Design 13
- F3: not closed -- (a) `free` closed, `walks:<n>` lost (N2); (b) closed for a takeover, open for a torn run and a release (N1); (c), (d) closed in design 9, but (d) is still denied in the plan (N5)
- F4: closed with a new defect -- a dropped release (N3). Design 9, probe 4
- F5: closed -- design 4, 7, 9; one false reason (N6)
- F6: closed -- design 8, table in 7
- F7: closed -- design 5, 6; two clauses unclear (N8)
- F8: closed with a new defect -- a copied folder carries permissions (N4). Design 3
- F9: closed -- design 2, 13
- F10: not closed -- five of six rows agree; night still contradicts inside the plan (N5)
- F11: not closed -- design labels are right (2, 5, 6, 11 to 13); the plan still rests shared trends on W-764IMT (N5)
- F12: not closed -- every item names a run and a phase (plan, success). Missing in item 6: a margin (model runs vary, so "not more than today" fails by chance), and a run after phase 2, where the exchange and the colleague line first appear. The plan's results section names runs after phases 2 and 5 only; item 4 needs one after phase 3

## New defects, ranked

**N1. Blocks. The unknown state of a shared stand does not reach colleagues.** Design 9.
- The claim holds holder, number, last signal and term, and it vanishes on release. The unknown state is kept only for a stand taken over from a lost holder.
- A29 (b), (c) mark a stand unknown after any torn run and keep that mark after the holder is gone. By default the mark lies in the work root's own lease file, which colleagues do not see.
- Failure: A's run is cut half-way; A's factory marks the stand unknown locally and removes the claim. B looks, sees nothing, claims, and reads its results as clean. My run: `B sees: []`, then `B claims 0`. The same follows when B takes over, fails to reset, and releases.
- A `free` shared stand is worse: no claim exists at all, while A29 still demands one sole holder on an unknown `free` stand until reset.
- Smallest fix: the record on the ref carries the state as well. A release from an unknown stand leaves "no holder, unknown" instead of removing the record. A `free` stand needs no claim while known, but its state is read and written there. Only a reset or a person's word clears it. My run shows the conditional replace carries this.

**N2. Fix, not blocking. A stand for several walks becomes a queue.** Design 9.
- One record says "who holds", so with `walks:3` a second colleague's walk is refused, although A29 allows it.
- Fix: the record lists holders, and A29's sharing rule decides; two holders in one record passed in my run.

**N3. Fix, not blocking. "Not sent, so thrown away" is wrong for a release.** Design 9.
- The place is unreachable when A finishes: the release fails and is dropped, and A stays the holder. Colleagues then need a person; at night their work waits for nobody. My run: release exit 128, record still there; the same conditional release later, exit 0.
- Fix: only taking and prolonging are thrown away. A release is repeated at the next exchange, which is safe because it is conditional on my own number. A claim with my own mark found at start is recognised as mine.
- Also unsaid: what a holder does when the look before a step cannot reach the place. A29's way fits: go on, name it, since only a person can have taken the stand.

**N4. Fix, not blocking. Whose permissions these are, on two edges.** Design 13, 3.
- A lone tester whose project tracks the factory folder is asked for his permissions again. Design 15 says a loner gets no new question; plan phase 1 and its principles paragraph say the move asks nothing.
- The mirror case: a folder handed to a colleague as a copy gets a new mark, but the permissions inside stay valid on the colleague's computer. This is F2 without git.
- Fix: say the tracked case is the one exception, in the design and in the plan. For a copy that arrives on another computer or account, permissions become hints too; the same person's second copy keeps them.

**N5. Fix, not blocking. Old text left in the plan.**

| Plan place | Says | Design says |
|---|---|---|
| "Что затронуто", principles paragraph | at night nothing is written to the shared part | 4, 10: written, sent later; the plan's own item 6 agrees with the design |
| "Что меняется", item 8; axis 7 | for an own stand occupancy is not kept | 9: the local lease stays in every case |
| table row "Статистика"; facts row on trends; mismatch 6 | trends over the project are W-764IMT | 11: that word was about one person's page; the carrier is W-845HXU |
| "Мировая практика", SpannerCG row | the claim takes self-stop by missed signals | 9: a look before each step |

**N6. Fix, not blocking. "Until a shared place is named there is nobody to share a stand with" is false.** Design 9; plan, "Решила сама".
- Design 7 has the row "a colleague already works, no place yet", and "nowhere" is an allowed answer. Two people then share a stand, neither is guarded, and nothing says so.
- Fix: with a known colleague and no place, the report says that occupancy between people is not visible.
- Neighbour: the service branch is looked for only at onboarding, so an already onboarded loner never learns that a colleague has published one. Fix: look at the start of a work too.

**N7. Fix, not blocking. A colleague's command is a third way for foreign text to act.** Design 14 says there are two.
- `commands` and `stand.reset` are project knowledge, accepted from any source (`factory/data/knowledge-keys.yaml`). A colleague's row is a command my agent runs.
- Fix: say that such a command runs only within what my person has allowed on this computer, and a changed one is shown like a changed page.

**N8. Fix, not blocking. Two clauses in design 5.**
- A shared ceiling "may lower mine without a question", while my person's word stands first in the order. Say whether it lowers a number I named myself, and that the report names a lowered ceiling.
- Person-only keys are personal by default. Today these are `areas` and `secret_patterns`, both facts of the project. Without a data row marking them shared, the second tester is asked about areas again, against success item 1. Name both as shared.

**N9. Fix, not blocking. Consent to a page version has no owner.** Design 12 needs "which version I agreed to" and the last agreed copy. Neither the table in design 2 nor the map's new personal records lists them.

**N10. Fix, not blocking. Two undecided cases of the claim.** Design 9.
- Comparison: the folder is untouched and nothing is exchanged, yet a shared stand needs a claim. Say which: send it, or stop that part by name, as A29 does.
- A server that refuses such refs: the probe is planned, the way out is not. Name a fallback, such as a small branch per stand.

## Section 9 against card A29

- Unit: agrees (`<name>/<variant>`).
- Sharing: `one` and a known `free` agree; `walks:<n>` does not (N2).
- Unknown state: does not agree (N1).
- Foreign holder: agrees; only a person removes it, and expiry prompts the question. Two points to state: whether A29's own question after 1800 s of waiting stays while the term runs, and that `lease_place` on a network folder is no second road between people.

The claim on its own ref and F4:
- (a) closed: refusal without conflict
- (b) closed: unrelated records do not touch it
- (c) closed for taking; releases are N3
- (d) closed for night; comparison is N10
- (e) closed: the term exceeds the longest step, the holder looks before each step, and takeover needs a person

## Do the documents still contradict each other

Yes: the four rows of N5, and the "no questions" claim of N4. Design and map agree, except the omission in N9.

## Standing questions

- Owner's words: fit -- no fix contradicts them; the plan's W-764IMT label is N5.
- One road (Q12): fit -- no language, project or harness named; one lease, one exchange step.
- Architecture (Q10): blocker -- A29's invariant "a stand left by a torn run is never reported known" breaks between people (N1). Design 16 names the frame invariants.
- VARIETY: fit_with_fixes -- N10.
- otherwise: fit_with_fixes -- tried: torn run then release (N1), several walks (N2), release offline (N3), copied folder (N4), colleague without a place (N6), refused refs (N10).
- Duplication (Q4, Q6): fit -- the second lease is gone.
- Code quality, tests, CRLF, ratchets, a factory node: n/a -- no code, no node.
- class completeness: walked: stand life cycle (take, prolong, release, torn, takeover, offline, night, comparison), foreign text as a right (pages, permissions, commands, ceilings, keys), loner and joiner.
- replacement texts: none (fixes are described).
- probe: none -- a plan gate, no new code behaviour.

## Trail

- Whole: first review, design v2, plan v5, map, probe README, `claim-ref.sh`, card A29, `factory/data/knowledge-keys.yaml`.
- `words.py show`: W-851HXU, W-845HXU, W-848CWD, W-561AMX, W-652LOQ, W-817CWD, W-664LOQ, W-855HXU, W-764IMT.
- `claim-ref.sh` re-run: every result line equals the README's.
- The diff command was run, but its output was cut; I read the new files whole instead.
- My script `C:/Users/i_mas/AppData/Local/Temp/claude/s/927394557484/scratchpad/t-11130HXU-1/state.sh`, git only, verbatim:

```
1. A's run is torn on the stand, A releases as section 9 says; B looks
 A claims 0
 A releases 0
 B sees: []
 B claims 0
 record: {"holder":"B","number":1}
2. release while the place is unreachable, then dropped
 B releases 128
 still there: {"holder":"B","number":1}
 same conditional release later 0
3. release that leaves a state record; two holders in one record
 A leaves state 0
 B claims over it 0
 A joins as a second walk 0
 record: {"holders":["B","A"],"state":"known"}
```
