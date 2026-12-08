# Review t-9659: apply of spec-walk phases 2-4, builders A, B, F and the Lead's integration (critic, 08.12.2026)

Object: `git diff e7a8a65 04ede00` over the frame, part2b, part3, part3b, part10, `factory/RULES.md`, the A37 draft, `forge/board/check_coverage.py`, and the collector and secret-parser drafts. Read against the apply brief (rules 1-6, the group rows), seams U1-U33, and the drafts p2a1-p4 and A37 at 04ede00. HEAD is now 2a8955a, and none of these files changed after 04ede00 (`git diff --name-only 04ede00 2a8955a`).

## Verdict lines

- frame: fit -- every passage addressed to the frame is present once: p2a1 F-2a.1, p2a2 P2A-3, p2b P8 and P16, p2c PL6-PL8, FK2, the section 4 rows and Order, p2d F-p1, A37 D, and U27 (the P13 line, axis 9, 2a `at_stop`). It holds 0 U/T/draft pointers.
- part3: blocker -- F2 (A37 text C: four `amended by:` edits not applied); F3 does not block. failure_class: capability.
- part3b: fit_with_fixes -- F3, F4; neither blocks.
- part10: blocker -- F1 (the A37 card has no two-question lines); F5, F6, F8 do not block. failure_class: spec.
- part2b: fit -- A37 text B is applied (C2-2 and C2-6 gain A37). F2 is the mismatch against part3, fixed there.
- factory/RULES.md: fit_with_fixes -- PL16-PL19, the ban line and the p4 Q5 line are present verbatim. Cyrillic count is 0 (positive control: the p2c draft gives 40 lines). LF kept. F7 does not block.
- A37 draft: fit_with_fixes -- the heading is demoted, and U24 N1, N2 and N4 are written. F9 is cosmetic.
- check_coverage.py: fit -- the hard-coded `A37`, `C4-9`, `C4-10`, `C4-11` are dropped. The ids now come from `^### ` headings in part3b and part10, so the check is the same.
- collector and secret-parser drafts: fit -- the headings are demoted to `####` with "(home moved ...)", so refs' `^### (id) ` matches only part3b.
- card headings, one home each: fit -- `C4-9`, `C4-10` and `C4-11` are in part3b only, and `A37` is in part10 only (grep below).
- refs.py and check_coverage: fit -- both green (trail).
- tests (Q5): none -- no test file is in the diff. The one code edit is a checker, and its own run is the DoD.
- DUPLICATION AND CONSISTENCY: F2 (part2b and part3 disagree on A37), F3 (two "listed" sites). For the rest, none found. I grepped `stops_waived`, `listed`, `Factory defects`, `retro`, `no_stale`, `load. and .hits`, `rerun_per_agent_run` and `C4-11 K2` across the spec files at the head.
- CODE QUALITY: none found -- check_coverage.py changes one line, a simplification. No new function, branch or dead code.
- one road: fit -- the apply adds no exclusion, non-goal or `unchanged` for any language, project or case.
- factory node: blocker -- F1 (A37). Every other card in part3, part3b and part10 carries `- project differs:` and `- free agent:` exactly once (per-card count, trail).
- VARIETY: fit -- no landed text blocks a stage on an unknown value or defaults silently. An unknown kind goes to `other`, and an unread secret row is gated by the table alone with a door.
- architecture: the drafts name the invariants they touch (AR-15, AR-13/14, AR-9, AR-10, W-235). Producer/reader twins checked: the `factory_findings` writers are one per kind (C3-1 list ↔ C4-1, C4-9, A35 left_incomplete), and `secret_patterns` row ↔ C4-11 `load` ↔ C4-4, C4-5, A9, A25 readers. No second reader or writer was added.
- class completeness: the U27 "listed" axis was walked over the frame, part3, part3b and part10, with 2 residues (F3). The draft-pointer axis (U, T, О, `p1x-p4x`, P2A, fork, S) was walked base vs head per file: 1 new `p1b` (F4), and S-ids cut in part10 only (F6). The A37 texts were walked A-D: text C's amended-by edits are missing (F2). The `amended by:` neighbours in part3 were checked against part3b, which gained C4-9 and C4-11.
- probe: none -- this is a docs-only apply gate. The single code line has no `--root` runner in forge 2 (tool: none yet), and its behaviour is witnessed by the DoD run.

## Findings

F1 (blocks) part10, card A37. The card has no `- project differs:` and no `- free agent:` line (count 0/0; A31-A35 have 1/1 each). The answers stand only in the A37 draft section 1, which stays behind as history. RULES "Every factory node ... answers two questions in its own text". Failure: a C2-2 or C3-x builder reading A37 at its only home finds no road for a project's own route, outcome words or copy policy. Fix: add the draft section 1 `project differs:` and `free agent:` sentences to the card as two `- ` lines, with pointers cut. failure_class: spec -- the A37 text put the answers outside the card that moves.

F2 (blocks) part3, the `- amended by:` lines of C3-1, C3-2, C3-3 and C3-5. A37 text C asks for four edits ("A28, A34, A35, A37 (cards", and so on), and none is applied. The brief defers only p2c F1 (d)'s map to phase 5. Part2b's text B was applied, so the two files now disagree about A37, and A37's `amends:` names all four cards. Failure: C3-2's builder reads C3-2 plus its amended-by cards. A37 is not listed there, and only A37 adds the optional `sources` leaves of `product`, `plan`, `tests`, `reds` and `report` to `stages.yaml`. So the leaves are not built, the `amend:A37` line (printed only "when the stage row holds an optional `sources` leave") prints at no stage, and the late-source road (U4) is dead. Fix: apply text C's four edits as written. failure_class: capability (builder B; the passage is addressed to part3 by rule 1). If B returned it as a question, the fix is the Lead's answer.

F3 (fix this round, does not block) U27 class residues: part3 card C3-2 test row "waiver answer/found, G6.P listed, `critical`", and part3b card C4-1 K9 "G6.P listed: asked, W-374 line". `stops_waived` is now a map. Fix: "G6.P with a `waived` row" in both places.

F4 (does not block) part3b card C4-6 Delivers: "(its items include `knowledge:<id>` per entry delivered, p1b)". This is a new draft-name pointer of U24's class; part3b had 0 at the base. Fix: drop ", p1b".

F5 (does not block) part10 section 1 EDGES, E2. With "a page over its size limit" dropped (the Q5 (a) reading is sensible, because the literal replacement would double the phrase), the same sentence still returns a row as `note: page over limit`. That label belongs to the cut clause and has its only spec hit there. Fix: a label of the kept clause (e.g. `note: context over ceiling`), or the Lead keeps it as a B15 token with a why.

F6 (does not block) part10: builder F cut the seam ids S10 (P23, P27's insert, P43) and S7 (P52) from New text. Rule 3 does not list `S<n>`. S-ids are landed spec vocabulary (frame 3 hits, part3 40 at the base), and builder B kept 11 new ones in part3b. The text is not as written, and the two builders differ. Fix: restore them, or the Lead rules `S<n>` into rule 3's class (then part3b gets the same cut).

F7 (does not block) commit 7cf4862 edits `factory/RULES.md` with "axes: not a mechanism (spec text)" and names no RULES line touched. RULES "Changing the factory" asks the commit or report to name them. Fix: the hand-back or the merge note names the lines touched: Refusals and doors (the factory-reason line, the ban line), Text shown to a person, Delivery and reporting (two lines), and Writing factory code (the per-file cap line). This is closed if the hand-back already does it.

F8 (does not block) part10 A37 `amends:` reads "X7 and G3.1 joining it is a node the Lead routes". The residual names no node id (the draft said "Q7's node"). Fix: the Lead opens the node and the card cites its id.

F9 (does not block, cosmetic) The A37 draft section 7 U4-vs-A10 line repeats "the line is package text printed at entry, like the tool command lines" twice. Fix: drop the second copy.

## Seam and class notes

- The A37 draft still holds the full card body as an accepted record, and its text C differs from what landed in part3 C3-2: the draft adds "a question goes to the next stop (A37 L1)", while part3 has "(no second stop)". Part3 is the home that `context.py`'s bytes follow, so this is not a finding.
- The Lead's stops_waived revocation edit in the C3-6 note now reads the same as C4-1 ("its row `asked`") and C4-3.
- U33's p2f C4-4 node line landed in part7 (other critic).

## Spot-checks

- B's notes. C4-4 deps gain C4-11 with "`stand.py` reads ... only through its `load` and `hits`". The test row "a `stand` secret value of 8 characters found through `load` and `hits`, one of 7 not | C4-11 K2" is a faithful reading of F1 (c), and A9 (part4-2) uses the same K2 form. The C3-6 `stops_waived` row names no list, and the note is a map (P2A-5): correct.
- F's notes. A37 is in part10 after A35. The diff of draft card vs part10 shows only pointer cuts (U4, U19, Q6-Q8, F4, F9, P4), the dropped "home after apply" line and amendment texts, and an added P/I resolution line. E2 is as F5 says.
- A's note. p2f Q3 (a) is "apply with phase 5 -- rec", and U12 agreed to it.
- Lead rows: U15 note, U27 (×6 sites), U6 `no_unresolved`, p2c F3 `publish_commands` row (verbatim), F1 (b) `secret_patterns` row (verbatim), C3-2/C3-6/C4-4 deps C4-11, p3c F2's three inserts (each count 1), C4-9..C4-11 bodies with p2c's replacements, U33 N1 (P17 plus two analogs in C4-1 and C4-2), N2, U24 N1/N2/N4, and U31 A34 `rerun_per_agent_run`: all present.
- Hand-worded passages (meaning kept): "Kinds as C3-1's kinds file lists them" (C4-1), "(kinds in C3-1's kinds file)" (A35 P48), "applied outside this card" (C4-9 amends).
- Negative checks, each with a positive control: added `<file>:<n>` tokens = [] (control `refs.py:12` found); `Factory defects` 0 (control: RULES "factory defect" 1); Old still present and not inside its New: 0 of 133 parsed passages (the three hits are New-prefix anchors, read by hand); CR count 0 at both base and head for every file.

## Per-passage sample (files of this review)

| draft | to these files | measured | result |
|---|---|---|---|
| p2a1 | 24 (part3b 19, part3 4, frame 1) | 24 by script; 7 under 0.9 read by hand | applied; gaps are pointer cuts (О1, О3, T5, fork P2A-1) and U33 N1 |
| p2a2 | 19 part3b | 19; 2 read | applied; C4-2.4, C4-3.6 pointer cuts |
| p2b | 18 (part3b 7, part3 9, frame 2) | 18; P1, P2, P6, P7 read whole | applied; P13 О2/О4 cut, P17 with N1 |
| p2c | 40 (part3 7, part3b 21, frame 7, RULES 5) | 22 by script plus 18 read | applied; F4 |
| p2d | 1 frame | 1 | applied |
| p2e | 3 part3 | 3 | applied |
| p4 | 52 part10 | 45 by script plus 5 inserts, P7, P51 read | applied; F6 |
| A37 | A 4, B 2, C 8, D 2, card | all | C: 4 of 8 (F2); card F1 |

## Trail

- Read: the apply brief and seams whole; RULES whole; p2c sections 2-3 and forks; p2b P1-P18; p2a1, p2a2 passages and P2A-5; p4 P7, P23, P32, P43, P48, P51, P52, Q5; p2e section 3b; p2f forks; A37 sections 1, 2, 5, 7 and its diff; part3b C4-4, C4-5, C4-9..C4-11; part10 A37; and the frame word diff.
- Script: `/tmp/claude-0/s/162320899550/scratchpad/t-9659-1/check_apply.py`. It finds each Old's target at e7a8a65, takes 6-word-shingle coverage of New at 04ede00 with pointers cut, and reports Old-left. Its output is `out.txt` (163 rows, 133 in these files), and `gaps.py` prints the missing spans.
- `python -B forge/tools/refs.py check && python -B forge/board/check_coverage.py` at 2a8955a: `refs: green`, `301 cards, 149 worklist records, 97 canonical specs, 17 phases, 244 decision records with open fields`, exit 0.
- Cyrillic in RULES: `LC_ALL=C.UTF-8 grep -c -P "[\x{0400}-\x{04FF}]" factory/RULES.md` -> 0 (p2c draft control -> 40). Without LC_ALL the brief's grep errors ("code point value ... too large").
- Headings: `git grep -E '^#{2,4} (C4-9|C4-10|C4-11|A37)\b'` -> `###` only in part3b and part10; `####` in the L-15 drafts.
- Per-card two questions: A37 [0, 0]; every other card in part3, part3b and part10 [1, 1].
