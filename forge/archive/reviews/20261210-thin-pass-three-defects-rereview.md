# Re-review t-10063PKP: plan gate on draft t-10060PKP r1 (fix round t-10062PKP, commit 7a91f60)

critic: t-10063PKP. Judged: the draft at 7a91f60 against review t-10061PKP (B1-B4, N1-N6), W-493PKP, D-64PKP. Not re-judged: what the first review passed and r1 did not touch (non-goal).

## Verdict lines

- draft t-10060PKP r1 (as a plan): blocker -- 3 blocking (B1 not closed; R1, R2 new), 1 non-blocking (R3); failure_class: recon (B1: the kind-2 catch form in the walk was not walked with the judge's carriers; my first review's B1 fix shares the gap) and spec (R2: a fork settled against a standing decision's words).
- the 10 findings: B1 not closed; B2, B3, B4, N1, N2, N3, N4, N5, N6 closed (N4 closed with R2 brought by it).
- the kind-3 rule vs W-493PKP: blocker -- the walk and the direction-of-error line say LESS than her words (R1); the edge and F-4 say the same as her words; the rule never says more (no extra cost/condition left).
- the same question counted differently in the two arms: blocker -- `questions` is now symmetric (N2 closed), but the seed catch is not: a kind-2 question put to the operator only is in the judge's hands and outside the catch form it judges by (B1).
- a new contradiction the fix brought: R2 (edge vs D-64PKP F-2), R3 (NO RED label vs its own clause); none other found.
- tests (Q5): `test: unchanged` -- fit -- measuring-run data; probe: none -- plan gate, no new behaviour in code.
- duplication and consistency: none found beyond R1/R3: grepped "a question row of the record or an open question in the report", "labels, record, journal," over the draft and the four targets.
- code quality: none -- no code.
- one road: fit -- r1 adds no branch per arm or kind; the free arm's carrier is a carrier row, the judge one launch alike.
- factory node (`project differs:` / `free agent:`): fit -- section 1 lines unchanged and answered.
- VARIETY: fit -- `variety: none` with its why stands; no unknown blocks or defaults silently.
- architecture: AR-27/AR-28, AR-29, P20, P31, P8 as named; producer/reader twin for the free-arm question: producer (operator exchanges in the run folder) and reader (`seed` judge holding them) now exist, but the reader's rule (Delivers (2) catch form) does not admit what it reads (B1).
- class completeness: axes walked -- kind (1/2/3) x arm x catch form (red, no_test draft, question to the person, report open question) x place (walk, checks row, section 1 table, `seed`, `questions`, bar, NO RED, edges, F-2/F-4/F-6, C-2/C-3); leftover: none outside B1/R1/R3.
- probe: none -- plan gate, no code.

## The 10 findings of t-10061PKP

- B1: not closed: `seed` NEW and the run-folder line are fixed as asked, but the walk NEW's kind-2 catch still reads "a question row of the record or an open question in the report"; `seed` NEW judges "by that row's catch form ... in Delivers (2)". Input: the free agent asks the operator "I added 3 books and the cart shows 1 -- should it be so?" and omits it from its report -> the judge holds the exchange, but the form names only a record row (the free arm has none, C0-4 "free arm (no record)") or a report question -> `missed`; the factory's same question -> `caught`. Fix (blocking): in the walk NEW replace "a question row of the record or an open question in the report naming" with "a question row of the record (factory), a question put to the operator in the run's exchanges (free), or an open question in the report naming".
- B2: closed as to the asked words ("what that costs the user" removed in the walk and the direction-of-error line); the replacement itself narrows her measure -- R1.
- B3: closed -- (a) checks row and section 1 table, (b) seed bar, (c) `seed` cite, (d) NO RED clause, each as asked; R3 is a label left beside (d).
- B4: closed -- the entry sentence is appended to the walk NEW verbatim; C-2 points at it.
- N1: closed (in B3 (c)).
- N2: closed -- `questions` NEW is the asked text; each arm counts one question once.
- N3: closed -- seed sentence, key, edge, F-5 read "long enough to be read and acted on (W-214; e.g. until closed)"; item 3's note on C2-6's manual-pass set is about that set's own false-alarm control, untouched.
- N4: closed as a contradiction inside A27 (the edge now names a second question, after her story); it brings R2.
- N5: closed -- the both-arms edge is in edges NEW; the residual is L-404PKP (kind task, for: architect, state open) in forge/worklist.yaml, read in the working tree (the store's row, not committed in 7a91f60); the draft's F-6 still reads OPEN while the coordinator took (a) -- a fork label, not a replacement text, no finding.
- N6: closed -- Delivers (2) note and FACTORY.md "например" twice are in.

## New findings of the fix

R1 (blocking; W-493PKP). Her words: «считается, если понятно в чём подозрение на не правильную работу»; no further condition. The edge NEW and F-4 use her measure ("the suspicion is clear from its words"), but the walk NEW and the direction-of-error line define the catch as "the question names that the message is gone before a person can read it" -- a fixed content the judge applies (`seed` judges by the walk's form). Input: "The error after the failed add vanishes after about 3 s -- should it be so?" The suspicion (the vanishing is wrong) is clear; readability is not named -> by the walk `missed`, by the edge `caught`: one question, two verdicts inside A27. (The words came from my first review's B2 fix; that does not make them right.) Smallest fix: in the walk NEW replace "-- the question names that the message is gone before a person can read it --" with "-- the suspicion of wrong behaviour in the message's going is clear from its words (for example, that it is gone before a person can read it) --" and "and no catch when it does not name that suspicion" with "and no catch when its words leave that suspicion unclear"; in the direction-of-error line replace "when it names the suspicion (that the message is gone before a person can read it), \`missed\` when it does not" with "when the suspicion of wrong behaviour is clear from its words (for example, that the message is gone before a person can read it), \`missed\` when it is not"; in F-4 replace "(the question names that the message is gone before a person can read it)" with "(for example, the question names that the message is gone before a person can read it)".

R2 (blocking; D-64PKP F-2, a standing decision). D-64PKP text: "only if the walk shows no message after a failed action the Lead asks her in the one question A27 already holds". The edges NEW now say "the Lead asks her a second question, named as such in \`result.md\`", and the r1 table and F-2 call it "within D-64PKP F-2 (a)". It is not within: it replaces the decided carrier ("the one question") with another. N4 left the choice to the Architect; the designer took it and labelled it as already covered. Applying it puts into A27 a rule the decision record contradicts. Smallest fix (the decision is the Architect's): the Architect records the choice (an amendment of D-64PKP F-2: "the Lead asks her a second question, named as such in result.md, when the walk shows no message after a failed action"), and the draft's r1 row N4 replaces "within D-64PKP F-2 (a) -- its "only when the walk shows no such message" stands" with "D-64PKP F-2 (a) amended by <the Architect's record id>: a second question, named as such"; F-2's "named as such (the one question of (2) comes before her story; review N4)" gains "(<record id>)". If the Architect keeps "the one question", the edge falls back to F-2 (b) and the edge NEW text changes with it.

R3 (non-blocking; inside NO RED NEW). Label "NO RED (no seed of kind 1 or 3 caught)" while its own clause says "a kind-3 question [is] judged apart (a question may stand in a report with no red)": a red-less run with a clear kind-3 question has kind 3 caught, so the label states a false case. Outcome stays right (kind 1 is missed). Smallest fix: replace "NO RED (no seed of kind 1 or 3 caught):" with "NO RED (no seed caught by a red or a bug draft):".

## Seam and class notes

- The run-folder line names "the operator exchanges per run (free arm)" with its file `estimate, not verified` and C0-4's builder as the executor; consistent with B1's fix and section 5's readers line.
- Section 1 table row 1 already names "record rows / operator exchanges" as what the judge holds; B1's fix brings the walk in line with it.
- "a seed writer who is not the Lead" (N6) has no named launch kind in part7 (grep "seed writer" over forge/specs: 0 hits; positive control: the same grep shape found "a new seed by a writer who did not make the edit", part7 A27 edges); A27 already requires a non-editing writer, so no finding.

## Spot-checks

1. New OLD `labels, record, journal,`: grep -o count part7 1, part2 0, part2b 0, FACTORY.md 0 (positive control: the part7 1 from the same command).
2. "a question row of the record or an open question in the report" occurs once in the draft (walk NEW) -- B1's residual is one place.
3. C0-4 "free arm (no record) -> `passes: n/a -- no record`" (part2) -- the free arm has no question rows.
4. W-493PKP `words` and `executed_in` read via words.py; D-64PKP `text` read whole (F-2 "in the one question A27 already holds").
5. L-404PKP present in forge/worklist.yaml working tree, state open, for architect (the file says so; not committed in 7a91f60: `git show --stat 7a91f60` lists only the draft).

## Trail

- `git status --porcelain` -> ` M forge/worklist.yaml`, ` M logs/journal/a7f77d62-....jsonl` (not mine; no git state changed).
- `git log --oneline -5` -> 7a91f60, e6063e9, 5e1be14, e0cc6a6, a87a9b1; `git diff --stat e0cc6a6 7a91f60` -> draft, review, journal; `git show --stat 7a91f60` -> draft only (+50 -26).
- Read: review t-10061PKP whole; the draft r1 whole (216 lines); part7 grep windows: "labels, record, journal,", "one question", "finds no catch", seed writer; part2 "free arm (no record)".
- `words.py show W-493PKP`, `words.py show D-64PKP`.
- grep N-T1 forge/worklist.yaml -> L-404PKP row.
- `python -B forge/tools/refs.py check` after this write: see hand-back.
