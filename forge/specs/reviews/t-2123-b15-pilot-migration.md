# Review t-2123: migration of the pilot ledger package-agents (card B15, steps P1 and P2, D-25)

Critic, 2026-12-01. Tree C:/QAFactory/forge2-wt/t-2123, head 97926b5, base of the migration d927d8c. A review of DATA by sample. The samples were drawn by `draw.py` in the scratch folder `t-2123-11`, `random.Random(2123)`.

ledger migration package-agents.1..6 + themes: blocker -- two classes of wrong verdicts (F1, F2); failure_class: capability
class completeness: sibling axes walked: (a) carried rows holding a word that a layout line lists as dropped (A34 L7 OLD WORDS, A35 L13/L17, A31 L5/L9/L11, A32 L12/L17, A33 L4, A34 L5/L11 scanned: only A34 L7 has carried holders); (b) split pairs in which both halves hold one thing (all 293 split rows scored by similarity; P2 splits clean in sample, P1 `missing half` pairs not); (c) `none -- placed` proofs beside page lines and keys (all 45 rows walked)
probe: none -- a data review, no new behaviour; the test command was run as the control (Trail)

## Findings

F1 (blocks merge, class). Carried rows hold a half that their home line drops. A34 L7 states: "our marker", `tests[].provisional`, `qa-provisional: P-n` -> dropped, and a `find` model -> dropped. The rows are still `carried`:
- PA-596 (A34): "Only the factory's marker proves ... a pass under a find model". Its source is code-critic line 50.
- PA-602 (A7): "with its qa-provisional marker and row". Source line 62.
- PA-603 (A32 L21): "declares the row in tests[].provisional". Source line 60.
- PA-30 (A32 L19): "a provisional row only on a side the brief lists as not real" (candidate: A34 L7 says forge 2 has no provisional-row form).

Fix: split each row into its carried half and a `dropped` half with `decider: spec A34` and a note citing A34 L7.

F2 (blocks merge, class). P1 split 143 `partly` rows. In many of the pairs the parent was not narrowed, and the `missing half` row restates the whole sentence instead of naming what was missing (MIGRATION OF THE PILOT; D-25 P1). One thing then has two holders. The parent's `carried <old card>` also claims what the pilot's own `searched` cell at d927d8c recorded as missing. Example: PA-226 says "missing: the routing rule", yet the parent is still `carried C3-3` and PA-522 holds the same sentence (similarity 1.00).
- Near copies (similarity over 0.85, 20 pairs): PA-453/25, 460/48, 467/73, 470/80, 491/127, 493/132, 494/134, 497/143, 498/144, 522/226, 530/250, 532/258, 534/264, 540/289, 541/292, 556/336, 558/344, 561/353, 563/369, 567/375.
- Similarity 0.7-0.85: 37 more pairs (script `split_sim`). In my sample, overlaps below 0.7 occur as well (PA-475/94).

The Architect fixed one instance (PA-299/544, commit 97926b5) and left the class. Fix: narrow every P1 parent to the half its old card holds, using its d927d8c `searched` cell. A pair whose old card held nothing becomes `dropped`, `note: duplicate of <id>`, `decider: architect <date>`.

F3 (fix before merge, single rows). The proof `none -- placed by the layout line ..., no key matched` is false where a key or page exists:
- PA-621: A34 K6 tests whether G4.5's probe is owed.
- PA-742: `advice -- questions` (A31 L20 is a questions-page line).
- PA-660: `advice -- report` (A35 L15).
- PA-607 and PA-608: `advice -- test-code` (A34 L7, anchor "cannot be placed").
- PA-872: `advice -- check-selection` (A31 L16).

F4 (fix before merge). The tool-list class (PA-677, 681, 783, 796, 866) cites A35 L7, which is the critic's tools line. It does not hold the thing for the doc-scribe, analyst, requirements tester, runner or scout. `where: A12` holds it (A12 Delivers: `tools` per launch kind x stage), and so does plan 1.1. Cite A12 and plan 1.1 in place of A35 L7.

F5 (fix before merge).
- PA-798 cites A31 L4 ("no readiness skeleton"). A31 L17 says "readiness skeleton -> understanding document": cite L17.
- PA-664 has section `(top)`, but its text is body text under `# qa-failure-analyst` (source line "You are the tester who explains every red ..."). D-25 P2 gives it that heading as its section.
- PA-463 (part of F2's class): its half "an unfileable draft goes back to the gate" is not on A35 L9 and is also held by PA-57.

F6 (work list, the Architect may keep it with a reason).
- PA-801 `(top)` "A green on another build is not counted" is a gloss of the description, not a sentence of the frontmatter.
- PA-620 also holds the code critic's `not_looked` list, whose home is A34 L3, not A35 L2.
- Commit 97926b5 says "47 by a layout line" and the dispatch says 47 `none -- placed` rows. Measured: 45 rows carry that proof, 52 rows were placed (45 carried-differently, 7 carried), plus 12 spec drops and 2 Architect drops, total 66 (script `arch`).

## Edges

(1) FIDELITY of placement. 48 rows, 8 per part, drawn from the rows whose note names an `A3x L<n>`: PA-14 36 65 67 455 457 463 465 | 92 96 99 118 131 479 485 486 | 169 180 216 505 603 611 616 620 | 261 267 278 291 530 534 537 679 | 313 315 360 367 552 732 775 799 | 426 570 576 578 588 590 839 855. For each I opened the line (part10 table) and the source sentence (`git show b2f70ac5e`). Result: there 46, not there 1 (PA-463, the gate half), opposite 1 (PA-603, the provisional half; F1).

(2) The Architect's 66 rows, all of them (the 68 rows the diff changes, minus PA-299/544, which only narrowed their `what`):
- 47 placed rows: the cited line or plan provision holds the thing.
- 5 placed rows: there by `where: A12`, but the line is mis-cited (F4).
- 12 `decider: spec` drops, each a copy of a drop the spec states: PA-785..793 (C2-1 "not carried ... refs:A35, slices:A19 (retro, F3 (a))", the same as the 41 P1 retro rows); PA-843 (A35 L1, v X, the same as PA-46 and PA-84); PA-845 and PA-846 (A31 L11 "current-code and inventory-review halves ... not carried").
- The two `architect 2026-12-01` drops are reasoned. PA-601: code-critic line 58 against A34 L10, which waives the probe only for a red read at the test's own check. PA-672: record text is never cut (C3-1), so an overflow count has no reader.

The four classes, each judged once:
- brief sentence (PA-781, 794, 864, 868): A35 L2 holds it. One note may stand.
- witness reading (PA-620, 678, 782, 795, 865): A35 L2 holds it. One note may stand.
- tool list: may stand only after F4.
- key page (PA-682, 784, 867, 870): plan 1.3 ("one reader, one writer, form and links checked") and C3-1 hold it. One note may stand.

(3) GRANULARITY. I walked each file heading by heading beside its rows: qa-runner (57 rows) and qa-doc-scribe (53), with qa-bug-reporter (47) as the yardstick.
- runner: things no row holds 5 (line 34 "told in words what is missing", 44 "a hypothesis that cannot fail is rewritten", 47 "ask and try 0, -1", 48 "compare what the account holds", 61 the walk-charter and explore-charter pointers). Held twice 10 (PA-348/559, 351/560, 353/561, 366/562, 369/563, 370/564, 371/565, 373/566, 375/567, 370/779). More than one thing 2 (PA-366, 780).
- doc-scribe: no row 1 (line 65 "each `not established:` line"). Twice 9 (PA-229/524, 233/525, 235/526, 238/527, 242/528, 243/529, 250/530, 254/531, 258/532). Multi 0.
- bug-reporter (yardstick): no row 1 (line 58, the `## Cause`/`## Manifestations` form). Twice 10 (PA-57/463, 58/464, 61/465, 70/466, 73/467, 76/468, 79/469, 80/470, 87/471, 89/472). Multi 2 (PA-69, 463).

The P2 re-read matches the yardstick's per-bullet grain. Every double is a P1 pair (F2), and the yardstick has as many doubles as the re-read files.

(4) SECTIONS: all 49 `(top)` rows checked. 47 come from the frontmatter (description, tools, disallowedTools, and their split halves). PA-664 comes from the body (F5). PA-801 is a gloss (F6). Every one of the 84 headings (12 files x 7) has rows. One no-mechanism line covers the doc-scribe frame.

(5) THEMES: 30 themes. No id is in two themes. Every row whose decider cites a theme is listed in it: 0 missing. The `- rows not-found:` lines list 175 rows whose verdict is no longer `not-found`. This is the card's form, not a defect: THEMES fixes the literal list heading as the theme's membership, and check (2) compares rows by the theme's verdict, not by that word.

(6) PROOF: all 45 rows checked, plus a sample of 6 drawn from them (PA-605 621 677 679 742 777). `none -- <why>` is legal under FIDELITY and is listed under `proof waived`, so a generic why is honest where no key and no page line exists. That is true for 39 of the 45, all of them D lines or frame provisions. In the sample: honest 4 (PA-605, 677, 679, 777), key or page found 2 (PA-621 A34 K6, PA-742 questions). Across all 45: 6 rows (F3).

(7) Split form.
- 12 parents (PA-134 140 152 186 292 299 323 338 345 351 367 424): the narrowed `what` is a part of the old one in 6. The other 6 were not narrowed: PA-134, 140, 152, 186, 292, 351, all P1 (F2).
- 12 new rows (PA-475 479 504 535 584 602 627 770 777 834 855 856): no second holder 8. Second holder 4: PA-475, 504, 535, 584, all P1 `missing half` (F2). PA-856's sibling PA-585 doubles its parent PA-431 (F2).

## Seam and class notes

Steps P1 and P2 are both in scope (D-25: "one critic reads the whole migration ... after P2"). F2 belongs to P1. The P2 performers were allowed to narrow parents ("only section and a split parent's what changed") and did so for P2 splits only. No ledger, the themes file or the card was edited by me.

## Spot-checks

- Row counts (`lib.rows`): 777 rows at head, verdicts carried 543 / carried-differently 167 / dropped 67, not-found 0, partly 0. At d927d8c: 447 rows (193 not-found, 143 partly).
- Live `carry.py check`: red, 15 findings, all "is no rule file" in forge-rules and forge-skills.
- With `--source-root C:/QAFactory/forge-repo`: 0 lines matching "heading". Positive control: the run without the root prints "headings not judged".

## Trail

- Read: card B15 (part6, blocks ROW FORM, VERDICTS, FIDELITY, MIGRATION, THEMES, NO-MECHANISM, SPLIT); part10 tables A31-A35 (93 lines) and the keys lines; A12, A22, C2-1 (part4-2, part2b); plan section 1 (1.1, 1.3, 1.5); D-25 (`words.py show D-25`); the 12 role files by `git show b2f70ac5e:` (runner, doc-scribe and bug-reporter whole, the others by line); the six ledgers and the themes file at 97926b5, 97926b5~1 and d927d8c.
- Scripts in the scratch folder t-2123-11: `lib.py` (row parser, layout lines, cites), `draw.py` (seed 2123), `show1.py`, `walk.py`, and the inline `arch`, `split_sim`, `sections` and `themes` scripts.
- `python -B forge/tools/carry.py check` -> "carry: red, 15 findings" (as above).
