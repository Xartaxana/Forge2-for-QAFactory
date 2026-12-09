# Fold round 4: what is left of 2 (c) -- the phase 0/1 cards, the A cards amended by other cards, the forge B cards (Lead brief and seams, 09.12.2026, L-203HOU step 3)

Source: pass 3 rulings `forge/specs/20261209-slimming-pass-3-rulings.md` section 2 (c) ("One home per card"); the round 1 brief `forge/specs/20261209-fold-round1-brief.md` (its sections "What a fold is", "Seams" and "Draft form" hold here, with `fold4-` in the file names and `P4H<n>-` passage ids); the Lessons of round 2 and round 3 (`forge/specs/20261209-fold-round2-brief.md`, `forge/specs/20261209-fold-round3-brief.md`) hold here. Rounds 1-3 are applied (C2, C3, C4 cards; 7425eb3 the last); clashes K1, K2, K1-Q6 are applied (07bccf4). Starts after the pass-3 carries draft t-9967JGZ is applied, so that no two drafts quote one passage.

## Why this round
The `amended by:` lines measured on HEAD 09b5f76 (awk over the 18 live parts, the `### ` heading and its `amended by:` line) still name amenders on 25 cards outside C2-C4. A rule then stands in two places (BOOT provision 2). The round folds what the round-1 test says folds, and leaves a pointer where the amender is a whole mechanism.

## The test (the Architect, 09.12.2026 12:11, verbatim in the round 1 brief, Open)
A section that has its own subject (a stage's own work, a gate, a tool or data of its own) and can be read without the card it amends is a card; what only changes a sentence of another card is folded into that card. The designer states the verdict in one line per amender; a merge of several sections of one subject is a fork to the Lead, never done by a designer.

## Groups (five designers in parallel)
| group | cards (part) | amended by (card headers, HEAD 09b5f76) |
|---|---|---|
| H1 | C0-2, C0-3, C0-4, C0-5, C1-7 (part2) | C0-2: A27, B13; C0-3: B13; C0-4: A27, A30, B1, B4, B12; C0-5: B4; C1-7: B9 |
| H2 | A1, A6 (part4) | A1: A12, A14, A26, A27, A29, A36, C4-9; A6: C4-9 |
| H3 | A8, A9, A12, A13, A15, A21 (part4-2); A36 (part4-3) | A8: A31; A9: A29, A30, C4-11; A12: A26, A35, A36; A13: A34; A15: A31; A21: A25, A26, A28, A31; A36: A26 |
| H4 | A25 (part5), A26 (part6), A27 (part7), A28 (part8), A31, A35 (part10) | A25: C4-11; A26: A28, A33; A27: A30, C4-9; A28: A29, C4-9; A31: A37; A35: C4-9 |
| H5 | B1, B2, B5 (part4b); B7, B9, B10 (part4b-2); B11 (part4b-3); B14 (part5) | B1: B16; B2: B7, B11, B14, B17; B5: A30, B18; B7: B9, B11, B14; B9: B11; B10: B11, B13; B11: B12, B14, B15, B21; B14: B18, B19 |

- B4, B13 and the other cards 2 (b) archived (4d271ce) are read from `forge/archive/spec-history/`; an amendment by an archived card is folded from its archived text (the built code is its truth: where the code and the archived amendment differ, the code wins and the designer names the file and symbol).
- A card in two roles (A26, A27, A28, A29, A30, A31, A35, A36 amend and are amended): its group folds only INTO its own cards; the clause that amends another group's card is that group's, by the round 3 rule on amends lines.
- A carry table (A31's and its kin) stays a table; nothing of a carry row folds.
- Frame tables (section 4 index, section 6) are not touched.

## Draft form
- File `forge/specs/drafts/20261209-fold4-H<n>-draft.md`, at most 40,000 bytes (over: `decomposable:` by card); passages `**P4H<n>-k**` (the apply tool's id regex needs widening for `P4H`: the Lead does that before the apply), each `<part>, <card or section>. Old: «...» New: «...»`; sections: 1 scope and checks (variety walk expected none, factory/RULES.md headings expected none), 2 passages, 3 for the Lead (per target: who stays and who leaves `amended by:`, with the reason; `shared:` lines; forks with options and a recommendation), 4 small choices closed, 5 trail.
- DoD: on a scratch copy (`mkdir -p /tmp/claude-0/s/162320899550/scratchpad/<task>-1 && git archive HEAD | tar -x -C` it) the draft applies with `python3 /tmp/claude-0/s/162320899550/scratchpad/apply-7/apply2.py <draft> --write`, every passage, and `python -B forge/tools/refs.py check` is green; key phrases of each moved rule count 1 over the live parts.
- One critic per draft, checking one thing: every rule of the card and of its amenders stands in the folded text once, and nothing new appeared.

## After the apply (the Lead)
- Apply order H1..H5; rewrite the `amended by:` lines by the designers' section 3 lists; move what `shared:` lines remain; journal each accept.
- Measure the 18 files again (the carries file, "Signal of done") and report the number to the owner.
- Tell the Architect the round is applied.

## Rulings during the round (the Lead)
- The Architect, 09.12.2026 15:09, verbatim: "Round 4: no objection, start after t-9967JGZ applies. H5 (forge B cards): fold only B cards that are NOT built. A built B card is not folded: by rulings 2 (b) it leaves to the archive, and folding text into a card that is about to leave is waste; its live duties were checked by L-209JGZ's road (if a built B card outside that scout's eleven is in H5, run the same duty check on it first: one scout, same table). For an unbuilt B card the round-1 test applies as for factory cards. Same exit as before: if a group would only rename headings, skip it and say so."
- H5's membership therefore waits for a scout (built / partly built / not built per B1, B2, B5, B7, B9, B10, B11, B14, by the acceptance records and the code); a built card goes to the archive by 2 (b) after its duty table, a partly built or unbuilt card is folded.
- H1 (part2) and H2 (part4) start now, before t-9967JGZ applies: the carries draft touches part3, part4-2, part4b, part6-10, not part2 or part4 (its carry list). H3 and H4 wait for the apply (decided by the Lead).
- H5 ruled by the Lead on scout t-9968JGZ (forge/specs/reviews/20261209-t-9968JGZ-h5-built.md; spot-checked: carriers.json `"writer"` 0 against `"carrier"` 6; session_start.py "Cap 9500" present; BOOT.md 4800 B): B1, B2, B5, B7, B9, B10 are built and go to the archive by 2 (b), after t-9967JGZ and H1 apply (both may quote B1 and B9). Their duties have live carriers. Where card and code differ, the code wins: B1 K1 4096 -> forge/budgets.json `boot_page` 5120; B2 K5 6144 -> session_start.py's 9500 cap; B9's "retro reading" row -> forge/calibration.md "B9 classes". H5 folds B11 and B14 only (partly built: B11's pane settings rows and B14's carriers `writer` column and SOURCES row are unbuilt). It waits for t-9967JGZ (part4b-3 and part5 may be quoted).
- Not taken: COORDINATOR Parallel writers "(B14 rest not built)" stays -- still true in part (writer column, SOURCES row); dropped: rewording it -- 20 B of headroom, no gain.
- H2 Q1 (the Lead): the H3 designer removes the A14 and A36 restatements of A1 rules named in forge/specs/drafts/20261209-fold4-H2-draft.md section 3d Q1, in its own bodies.
