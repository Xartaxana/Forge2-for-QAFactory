# Fold round 1: the phase 2 cards C2-1..C2-8 (Lead brief and seams, 09.12.2026, L-203HOU step 3)

Source: pass 3 rulings `forge/specs/20261209-slimming-pass-3-rulings.md` section 2 (c) and section 8 step 3. Order: build order. Phase 2's cards (part2b, C2-1..C2-8) come first, because C3-2 waits for C2-1 (L-7). A card is folded before its code node is dispatched.

## What a fold is (rulings 2 (c), restated for the drafts)
- Every rule that an amendment (an A-card, a B-card or a C-card named in the card's `amended by:` line) adds to or changes in this card is written into the card's own text, once. The amendment's text about this card then leaves the amendment.
- Nothing new: no rule appears that neither the card nor its amendments state. A contradiction between the card and an amendment is decided by the later text: the amendment wins. Where the order is unclear, return it as a fork.
- Not folded: a whole mechanism (A1, A22, A25, A28, A29, A30 "and the like", rulings 2 (c)) stays a card of its own with its id. The folded card keeps one pointer to it where its rule acts, e.g. "(A28)". The designer names any other amendment it judges to be a whole mechanism, as a fork with its reason. It does not decide.
- A cited W-id, D-id or P-id stays: it is the reason, not history.

## Seams (one writer per passage)
- Each designer writes passages only in its own cards' text (heading to the next `###`) and in the amendment sentences that concern ONLY its own cards.
- An amendment sentence that names cards of two groups stays as it is. The designer lists it in its hand-back (`shared: <amendment> "<first 8 words>" -- <cards>`). The Lead moves it after every group's fold is applied.
- `- amended by:` lines of cards are edited by no designer; the Lead rewrites them after each apply. An amendment's `- amends:` line is edited only where a clause names only this group's card and holds a rule (a page rule, a key): that clause may move into the card like any sentence (correction 09.12 after designer F3: A24, A26, A28, A29 hold page rules there); a clause naming cards of two groups is `shared:`. The draft lists, per folded card, which ids leave its `amended by:` line.
- Frame tables (section 4 index, section 6) are not touched in this round.

## Groups (four designers in parallel)
| group | cards | amended by (from the card headers, 09.12) |
|---|---|---|
| F1 | C2-1, C2-2 | C2-1: A21, A26, A32, A33, A34; C2-2: A10, A21, A31, A35, A37 |
| F2 | C2-3 | A4, A7, A8, A15, A25, A26, A29, A31, A32, A33 |
| F3 | C2-4, C2-5 | C2-4: A4, A7, A24, A25, A26, A28, A29, A32, A33, A35; C2-5: A16, A25, A26, A28, A31, A33, A35 |
| F4 | C2-6, C2-7, C2-8 | C2-6: A26, A27, A29, A37, B4; C2-7: A30, B4; C2-8: A30, B4 |

Pass 3 carries that land in these cards: `forge/specs/20261209-pass3-carries.md` item 15 (part10 A32 L23, the case author's self-check, gets a pointer to `check-selection`: group F2 writes the pointer in C2-3 and leaves A32 L23's own text to the A32 side, a shared sentence if it names C2-4); item 20 (C2-5 bug origin, already in the card); item 21 (W-438JGZ is A25's owner word; A25 is a whole mechanism and is not folded). L-205JGZ (direct-request road) is not this round.

## Draft form
- The file is `forge/specs/drafts/20261209-fold1-<group>-draft.md`, at most 40,000 bytes. Over that: hand back `decomposable:` with the split by card.
- Passages: **F1-<n>** (F2-, F3-, F4- for the other groups) `<part>, <card or amendment, section>`. Old: «...» New: «...». One Old per passage, quoted byte-exact from the live part, unique in that part. Format of `forge/archive/pass3-drafts/20261209-p3b-7-draft.md` section 2.
- Section 1 names the variety walk (expected: none), the factory/RULES.md headings touched (expected: none) and the checks altered (expected: none, text only).
- Section 3 (per card): the ids that leave its `amended by:` line and the ids that stay with the reason (whole mechanism, or a shared sentence still in the amendment).
- Section 4: `shared:` lines, forks, and the readers list of each touched file (a case-insensitive Grep of the card id over forge/, factory/, .claude/, CLAUDE.md, with hit counts).

## Open (09.12)
- Designer F3's forks Q1-Q4, answered by the Architect (cross-session message, 09.12.2026 12:11), verbatim: "The test for "a whole mechanism": the section has its own subject (a stage's own work, a gate, a tool or data of its own) and can be read without the card it amends. Then it is a card; what only changes a sentence of another card is folded into that card. Q1: (a), with one condition: the C2 card holds one pointer per mechanism, not per A-number. A4, A24 and A26 are one subject (the look beyond the requirements: headings of A4 and A24 say so, A26 is its launch) -> ONE card at their own fold round, the later text winning, not three. A7 (mocks) and A16 (the stage-5 gate on a test's expectation) are cards. Q2: (a). A26 is not split into C2 cards; it merges with A4/A24 as above, in the round that owns them, not in round 1. Q3: (a). The A31/A32/A33/A35 carry tables are a store read by B15, like the recon carry ledgers: they stay as tables, keys unchanged, no new B15 rule. A text move must not cost a tool change. Q4: (a). Your amends-line fix stands. [...] round 1 folds little and the C2 cards point; do not force motion there. The gain of 2 (c) is in C3/C4 and in merging A-sections of one subject into one card. If a round shows the fold would only rename headings, say so and skip it for that card."
- Carry for a later round: A4, A24, A26 merge into one card (the look beyond the requirements), the later text winning.
- Group F3 skipped at first (r0 gave one pointer per A-number), then redone as r1 (t-9948JGZ): one pointer per mechanism on C2-4 and C2-5, nothing folded, no id leaves `amended by:`; applied by the Lead with no critic (two pointer sentences, no rule moved).
- The `shared:` step after round 1 (decided by the Lead): nothing moves. Every `shared:` line left names a whole card (A26, the carry tables) or part10's common KEYS section; each stays where it is until its own round.
