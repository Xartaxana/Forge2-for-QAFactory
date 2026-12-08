# Re-review t-9667: apply fix round t-9666 (critic, 08.12.2026)

Object: `git -C /home/user/wt/t-9666 diff 1d54757~1 1d54757`, branch w/t-9666, head 1d547578c12c, one commit on base eb6b3c2. Five files: part3, part3b, part5, part10, and the A37 draft. Read against the verdicts t-9659 (F1-F9, `20261208-spec-walk-p2-4-apply-1-review.md`) and t-9660 (F1, `20261208-spec-walk-p2-4-apply-2-review.md`), the Lead rulings in the dispatch (F5 label, F6 restore, F7 accept note, F8 L-150), and the residue list in `forge/specs/recon/20261208-spec-walk-rulings.md`.

## Verdict lines

- overall: fit_with_fixes -- every blocker is fixed (t-9659 F1, F2; t-9660 F1). N1 does not block, and F7 waits on the Lead's accept note, as ruled.
- t-9659 F1: fixed: part10 card A37 now has `- project differs:` and `- free agent:`, one each, after `- test:` and before the L table, in the same place as A35. Both sentences are word for word the A37 draft section 1 `**project differs:**` and `**free agent:**` text. They hold no U, Q or F pointer. The tokens they keep (frame 2b, 2g; W-359, W-360, W-305, W-353; C3-5; L4, the card's own row; C2-7; "S0 routes, TP2-2553", which are legacy-report keys of `forge/specs/reports/20261203-requirements-completeness-legacy.md`) are landed vocabulary or keys of the card, and refs is green.
- t-9659 F2: fixed: in part3, `- amended by:` of C3-1 (`A35, A37`), C3-2 (`A33, A37, B16`), C3-3 (`A34, A37`) and C3-5 (`A35, A37`) are text C's four edits as written. Every card that A37's `amends:` line names, and that has an amended-by line, now lists A37 (part2b C2-2 and C2-6, part3 C3-1, C3-2, C3-3 and C3-5: 6 lines).
- t-9659 F3: fixed: part3 C3-2's test row and part3b C4-1 K9 now read "G6.P with a `waived` row". The specs hold 0 hits of "G6.P listed" (the p1c and p2a1 drafts keep it as history). The control grep "G6.P with a .waived. row" finds both sites.
- t-9659 F4: fixed: in part3b C4-6 Delivers, ", p1b" is dropped. Draft-name pointers in part3b go from 1 to 0.
- t-9659 F5: fixed: part10 section 1 EDGES, E2 now reads `note: over the start-load ceiling` (the Lead's label; read with the Read tool, one space after `note:`). It names the same ceiling the sentence cites (C1-2 `stage_start_load`). "page over limit" has 0 hits across the spec parts, the frame and factory/. The control in the same grep finds the new label in part10.
- t-9659 F6: fixed: part10 has S10 at P23, at P27's insert (A32 project differs) and at P43, and S7 at P52 (`context.py` ... "C3-2, S7"). That is 4 of 4. The p4 draft's New texts hold exactly these four S-ids. Its other S-ids (S1, S12) are draft metadata. Counts at base/head: S10 0/3, S7 0/1. Part3b keeps its S-ids, as the restore ruling needs.
- t-9659 F7: not fixed -- this stays open on purpose. The Lead ruled it is closed in the accept note. No journal row up to 2f9312d names the RULES lines: the accept rows of t-9652, t-9654 and t-9656 do not, and t-9657, the RULES commit's builder (7cf4862 "apply F"), is rejected. A grep for "Refusals and doors|Text shown to a person|per-file cap" over logs/journal gives 0 hits; the same grep over the reviews finds the t-9659 F7 line. To close it, the accept note names: Refusals and doors (the factory-reason line, the ban line), Text shown to a person, Delivery and reporting (two lines), and Writing factory code (the per-file cap line). This does not block.
- t-9659 F8: fixed: part10 A37 `amends:` reads "X7 and G3.1 joining it is node L-150". L-150 is on the board in the main checkout at 2f9312d, and check_coverage is green there (trail).
- t-9659 F9: fixed: the A37 draft section 7, U4 vs A10 line, now has "the line is package text printed at entry, like the tool command lines" once.
- t-9660 F1: fixed: all three places in part5 A25 now read the stand secret values. (1) K2: "a token of the one table (`secret-patterns.yaml`), of a project `secret_patterns` row or a stand secret value, read through C4-11's `load` and `hits` -> refused ...; a stand secret value of 8+ characters refused, a 7-character value not (C4-11 K2 residual)". (2) The edges clause: "scans it with the one table, the project's `secret_patterns` rows and the stand secret values, through C4-11's `load` and `hits`". (3) The test row: "(a table row, a project `secret_patterns` row and a stand secret value, through C4-11 `load` and `hits`: K2; a stand secret value of 8+ characters refused, a 7-character value not (C4-11 K2 residual))". Its parentheses balance. This matches C4-11 Delivers (`load` adds one literal row per value of 8+ characters) and C4-11 K2. The builder's note says K2 and the test row put the three sources in their own words. The meaning is the same, so that is not a finding.
- extra fix (rulings residue): fixed: part3 "Small choices closed" no longer has "language fallback to the English template (C3-5);". The residue's second item (part3b "p1b") is F4, also fixed. Its third item is a recon practice and needs no text edit. I found no other spec part with a language-fallback claim: "fallback" near "templ|lang" has 0 hits; the control "fallback" has hits in 7 parts.
- no logic beyond the fixes: fit -- the diff adds no field, key, rule or card. A37's two lines are F1's text. A25's residual clause is t-9660's own fix text. L-150 replaces a nameless node.
- no `<file>:<n>` added: fit -- the added lines have 0 such tokens (control: the same regex finds `refs.py:12` in the t-9659 review).
- tests (Q5): n/a -- spec text only, no test file.
- DUPLICATION AND CONSISTENCY: none found -- I grepped "G6.P listed", "page over limit", "fallback", the draft-name pointer `p[1-4][a-f]`, and S10/S7 across the touched files. A seam note on `stand` backticks is below.
- CODE QUALITY: none found -- the diff holds no code.
- one road: fit -- t-9660 F1 is fixed, so A25 now scans the same reader set as C4-4, C4-5, A9 and C4-11, one road through `load`.
- factory node: fit -- A37 now answers both questions in its own card, as F1 asked.
- VARIETY: unchanged -- the fixes add no handling of an unknown value.
- architecture: AR-15 is touched (A25 secret scan), and the reader set agrees with its producer (C4-11 `load`). The commit does not name AR-15: N1.
- class completeness: I walked these axes: amended-by against A37 `amends:` (6 lines, all have A37); "G6.P listed" across the specs; draft-name pointers in the four spec files at base vs head (part3b 1->0, part3 3->3, part10 0, part5 0; part3's 3 were already there at e7a8a65, before the apply, so they are outside this round); S-ids of p4 New against part10; and stand values in A25's three places.
- probe: none -- this is a docs-only fix gate with no new behaviour to mutate.

## Findings

N1 (does not block) The commit message of commit 1d54757 (branch w/t-9666) says "axes: not a mechanism" and names no AR-n. The t-9660 F1 fix touches AR-15: it widens A25's secret-scan reader set. No reader is starved, because the fix restores the reader. Fix: the builder's hand-back or the merge note names AR-15. This is closed if the t-9666 hand-back already does. I could not see that hand-back.

## Seam and class notes

- The A25 sites write "stand secret value(s)" without backticks. C4-11, C4-4 and A9 write "`stand` secret values". This is not a finding: the meaning is the same, and A25 itself names key `stand` in its door. But a consistency grep shaped like t-9660's ("stand` secret values") no longer finds A25, so a later class walk should grep both forms.
- The siblings note says t-9661 drafts L-14 against part2b and part3b. This diff changes part3b only at C4-1 K9 and C4-6 Delivers, inside single lines, so nothing moves under the draft's anchors.

## Spot-checks

- The A37 card lines match the draft section 1 sentences. I compared the extracted text by eye: same words, and the bold labels became `- ` lines.
- part3: I mapped the amended-by line of each changed hunk to its card heading with awk (C3-1, C3-2, C3-3, C3-5).
- The rulings residue line ("part 3 section 'Small choices closed' still says ...") exists in the main checkout and in the worktree. Both copies are 3246 bytes.
- Pointer tokens on changed lines: U4 (A37 draft section 7) and F7 (part3 Small choices, "Money only on stdout ... (F7)") were already on those lines. Base/head counts: draft U4 13/13, part3 F7 2/2. Net new: 0.
- Commit message: Cyrillic count 0; CR count in the diff 0.

## Trail

- Read: both verdicts in full; the A37 draft sections 1, 2 (text C) and 7; the part10 A37 card, its line map and amends; part10 E2 (Read tool); the part5 A25 keys, edges and test lines; part3b C4-11 Delivers and K2; the p4 draft S-id lines; the rulings residue section; the fb678c3 journal rows (10, every note printed).
- `git log --oneline eb6b3c2..1d54757` -> 1 commit. `git diff --stat` -> 5 files, 20 insertions(+), 18 deletions(-).
- DoD in /home/user/wt/t-9666: `refs.py check` -> `refs: green`, rc 0. `check_coverage.py` -> `AssertionError: Missing or duplicated source keys: ['L-150']`, rc 1. This red is only L-150, as the dispatch foresaw.
- DoD in the main checkout (HEAD 2f9312d, which holds the board row but not the fix): `refs: green`. `302 cards, 150 worklist records, 97 canonical specs, 17 phases, 244 decision records with open fields`, rc 0.
- DoD in a combined tree (`git archive 1d54757` plus `forge/board/plan.json` from 2f9312d, in scratchpad/t-9667-1): `refs: green`, and the same coverage line, rc 0. That is the fix and the board row together.
