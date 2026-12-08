# Review t-9660: apply of spec-walk phases 2-4, builders C, D, E (critic, 08.12.2026)

Reviewed: `git diff e7a8a65 04ede00` over part4, part4-2, part4-3 (C), part5, part6 (D), part2, part7, part8 and `forge/refs.json` (E). Brief `forge/specs/20261208-spec-walk-p2-4-apply.md` rules 1-6 and group rows; rulings U1-U33 of `forge/specs/20261208-spec-walk-p2-4-seams.md`. HEAD moved to 52b895e while I worked; 04ede00..52b895e does not touch these nine files, and the DoD was run on a `git archive 04ede00` copy as well as on the live tree.

## Verdict lines

- part4 (`20261125-forge2-light-factory-spec-part4.md`): fit -- 72 p2d passages are all applied; P2A-6 is in the A1 cut invariant; no heading or line reference was added.
- part4-2: fit -- 76 p2e passages are all applied; the U/T/draft pointers are cut and the owner words kept; F1 (e) in A9 reads through C4-11 `load` and `hits` with the C4-11 K2 residual row; the U31 pointer names the C4-4 sentence that exists; U27's map form is in A10.
- part4-3: fit -- 14 p2f A36 passages are applied; the dated `X1-X6` notes N5 and M3 are kept, as p2f choice 7 says.
- part5: blocker -- F1: A25 names its secret scan as "the one table and the project's `secret_patterns` rows", which leaves out the `stand` secret values that every other C4-11 reader scans; the other 40 p3a passages and U33 N4 are applied as written.
- part6: fit -- 36 p3b passages are applied; P2A-6 is in K12, and its two analogs (the explore-exit line, item (5)) are aligned in the same round; the `X1-X6` in the Trail is left (U23).
- part2: fit -- the p2c F1 (a) sentence is applied verbatim at the place C4-11's amends line names.
- part7: fit -- 43 p2f A27 passages are applied; the U33 class line is in the A27-13 C4-4 node.
- part8: fit -- 43 p3c passages are applied (multi-pair passages P36, P40-P43 checked pair by pair); P2A-6 is in `factory_refusal`; the U31 pointer is in A28 G5.3.
- forge/refs.json: fit -- one legacy row and one allow row, both for part2, named below. Neither adds a token.
- class completeness: walked: (1) the secret-reader set of C4-11 across every reader text in the specs (C4-4 `stand.py`, C4-5 `secrets.py`, A9, A25, C4-11 project differs), where F1 is the one outlier; (2) the P2A-6 refusal-count phrase across all eight files (A1, part6 three lines, A28; the part4-3 A36 "at most `refusal_relaunch_max` times" is a relaunch count, so it is not an analog); (3) U7 `X1-X6` across part4-3, part6 and part7; (4) U/T/draft pointers and `<file>:<n>` across the added lines.
- one road: blocker -- F1 is a second form of the C4-11 reader set (AR-15, "one road for every reader" in C4-5 project differs).
- factory node: n/a -- an apply adds no node; the `project differs:` and `free agent:` lines landed as the accepted drafts wrote them.
- tests (Q5): n/a -- the diff holds spec text only, no test file.
- duplication and consistency: F1. Grepped `` `load` and `hits` `` (9 lines: part3b 4, part4-2 1, part5 4) and "stand` secret values" (part3 1, part3b 6, part4-2 1, part5 0) over all spec files at 04ede00. The reader texts that state their read set are C4-4 (its test row tests an 8- and a 7-character stand value), C4-5 `secrets.py`, C4-11's amends line and A9. All of them name the stand values; A25 alone does not.
- code quality: none found -- the diff holds no code.
- VARIETY: unchanged by the apply. Where an unknown value is handled, the text is the accepted drafts' own, and F1 is not an unknown-value case.
- architecture: AR-15 is touched (F1). AR-1 one road is touched through the U31 and U33 pointers, which are kept.
- ratchet rows: refs.json allow row {file part2, token `plan 16`, "plan 16-45" in the 25.11 reads list}, present once at e7a8a65 and once at 04ede00. Legacy row {file part2, 22 tokens}: the tokens equal `refs.py legacy ... --base e7a8a65`, each with the same count at base and head, so none is new. Neither is a raise of content.
- probe: none -- docs-only apply gate, no new behaviour to mutate.

## Findings

F1 (blocks merge; failure_class: capability -- hand-worded text that narrows the ruling). Location: part5 `### A25`, line `- keys:` K2, line `- edges:` (the "a replay needing a login or a secret" clause) and line `- test:` (the "replay store {secret refused (...)}" row), at 04ede00 lines 71, 72 and 73. Builder D's three hand-worded p2c F1 (e) edits read "`evidence.py replay` scans it with the one table and the project's `secret_patterns` rows, through C4-11's `load` and `hits`". K2 and the test row also cover only "a table row, and a project `secret_patterns` row". C4-11 Delivers defines `load(root, knowledge)` with knowledge = "the `secret_patterns` rows and the `stand` secret values", which adds one literal row per value of 8+ characters. C4-11 K2 is "a project row and a `stand` value of 8+ characters found by `hits`, a 7-character value not". C4-5 project differs says "the `stand` secret values through C4-11, one road for every reader". A9 (part4-2), C4-4 and C4-5 all name the stand values.
Input -> wrong output: a login replay script that holds the stand account's password literally (for example `Spring2026!x`, which matches no table pattern and no project pattern). A25 as applied scans the table plus `secret_patterns`, finds no hit, and `evidence.py replay` stores the script byte for byte in the evidence place. That is a stored secret, which is irreversible (AR-15). Through C4-11's road the literal row refuses it. An `evidence.py` built to A25's text passes A25's K2 and test row, so nothing would catch the gap.
Smallest fix: in all three places, write "the one table, the project's `secret_patterns` rows and the `stand` secret values, through C4-11's `load` and `hits`". In K2 and the test row, add "a `stand` secret value of 8+ characters refused, a 7-character value not (C4-11 K2 residual)". This is the same reading builder C gave A9.

## Seam and class notes

- F1 (e) "a K2 row in its own test" was read two ways. C put a C4-11 K2 row into A9's test ("a stand secret value under 8 characters: not matched, C4-11 K2"). D rewrote A25's own K2. After F1 is fixed the two agree in substance. I do not count the difference in form as a finding.
- part7 A27-2 says "part 4's five make 45". part5, part6 and part8 say "part 4-3's five". The rows and the number are the same (45), and the wording is the accepted p2f New, so this is not a contradiction.
- part5 keeps "apply review t-9607 S-a" four times, as the p3a New has it. S-a is a finding of review t-9607 (`forge/specs/reviews/20261208-spec-walk-p1-apply-review.md`), so a reader can resolve it without the drafts. It is not U24's class.
- The A1 invariant now reads "at most 3 cuts per debt set and, after `refusal_relaunch_max` relaunches, the next refusal (C4-1: `no_move`)". It is terse, but it matches C4-1 K2 and P2A-6 (a).

## Spot-checks (claim -> carrier)

- Builder C, A9 #2 U31 pointer "as C4-4's tool-run sentence for G2.1 and `reds` says": part3b C4-4 holds "At G2.1 (health check) and `reds` (a bug's confirming run), where no G4 critic follows, a `run` with `command_from: agent` stands as tool-run". The pointer resolves.
- Builder C, A9 masking: part4-2 A9 Delivers reads "through C4-11's `load` and `hits` (the one secret table of C1-5 plus the project's `secret_patterns` rows and the `stand` secret values, AR-15)", which matches C4-11.
- Builder D, U33 N4: part5 A25 reads "(`command_from: agent`: C4-4 road (a); tool-run at `reds`)", and the record branch reads "(C4-4 road (b))", as U33 rules.
- Builder D, P32 merged with F1 (e): the whole P32 New is present, with the secret item widened. F1 applies to it.
- Builder D, part6 analogs: base "refused `refusal_relaunch_max` times" (K12), "after `refusal_relaunch_max`" ((5) and the explore line) -> head "the next refusal after `refusal_relaunch_max` relaunches" in all three.
- Builder E, C1-5: the C4-11 amends text after «(an unreviewed hook never gates work)» is added verbatim in part2 C1-5 edges.
- Builder E, A28 U31: part8 G5.3 reads "at `reds`, as C4-4's G2.1 and `reds` sentence says ...". The pointer resolves, and its short restatement agrees with C4-4.
- U33 class line: part7 A27-13 reads "a run by the project's own tool through `run` with the agent's command, or `record` where code cannot reach it". This is U33's own text.
- Negative claims, each with a positive control: (a) U/T pointers in head: `\bU[0-9]{1,2}\b` and `\bT[1-7]\b` give 0 in all eight files at both commits, except part6 T=2 at both. The control is the same U grep on the p2e draft: 33 hits (e.g. A9 #2 "U1, p2b"). (b) Line references: the `<name>.<ext>:<n>` grep over the added lines finds one token, `SKILL.md:11`, which is also in a removed line, so the net is 0. (c) Headings: `^[-+]#` in the diff gives 0. Over all spec files there are no duplicate `### <id>` headings (`uniq -d` empty; the same pipeline with `uniq | wc -l` counts 97 headings). (d) Duplicate sentences over 90 characters that were new in head: 0. CRLF: 0 at both commits.

## Per-passage sample

The script `/tmp/claude-0/s/162320899550/scratchpad/t-9660-1/check_new.py` (with `p2e.py`, `multi.py` and `show.py` for the p2e line form, multi-pair passages and diffs) measured every passage. It checks that Old occurs once at e7a8a65 and is gone at 04ede00 (or is kept by New), and measures 5-gram coverage of New in the target with draft pointers dropped. Every passage with coverage under 1.0 was read by hand.

| draft -> file | passages | Old once at base | coverage >= 0.9 | read by hand (all differ only by a rule-3 cut or a ruled hand-wording) |
|---|---|---|---|---|
| p2d -> part4 | 72 | 72 (A6-p10 by grep) | 70 | A2-p8 (the draft's trailing note), A3-p12 ("seams О1, О3; T6" cut), A6-p10, A1-p8..p13 |
| p2e -> part4-2 | 76 | 76 | 64 exact + 12 | A7 #2, #10; A9 #1-#7 (whole card); A10 #1, #12; A16 #2; A20 #1; A22 #1, #6 |
| p2f -> part4-3 | 14 | 14 | 13 | A36-11, A36-12 (Old kept, period -> ";", X7 added) |
| p2f -> part7 | 43 | 43 | 41 | A27-2, A27-3 (row inserted after Old), A27-13 (U33), A27-15 |
| p3a -> part5 | 40 | 40 | 39 | P1-P4 (gate count), P8 ("p1a section 5" cut), P21, P25, P32 |
| p3b -> part6 | 36 | 36 (6 elided, checked by fragments) | 35 | P1, P14, P24 ("ruling U6 of the spec-walk seams" cut), K12 |
| p3c -> part8 | 43 | 43 (6 elided) | 34 + 9 checked by pair | P11 (3 pairs), P26, P34, P35, P36, P40-P43 ("spec walk p1a A30" -> "spec walk A30") |
| Lead rows | 8 | -- | -- | P2A-6 in A1, A26, A28; F1 (a) part2; F1 (e) A9, A25; U31 A9, A28; U33 N4; U33 class line |

## Trail

- Read: the brief; the seams U1-U33; the passage sections of p2d, p2e, p2f, p3a, p3b and p3c; P2A-6 (p2a1 section 10); p2c F1; part3b C4-4 and C4-11 at 04ede00; part4-2 A9 in full; part5 A25 keys/edges/test; part6 and part8 refusal lines; part2 C1-5 diff; refs.json diff.
- `git diff --stat e7a8a65 04ede00 -- <9 files>`: 9 files, 316 insertions, 207 deletions. The integration commit 04ede00 touches none of the nine files.
- `python -B check_new.py <repo> e7a8a65 04ede00`: 495 units parsed. OURS: p2d 71, p2e 75 (the line form was re-checked by `p2e.py`: 76/76 Old at base), p2f 56, p3a 39, p3b 35, p3c 43. The rest went to other files.
- `refs.py legacy forge/specs/20261125-forge2-light-factory-spec-part2.md --base e7a8a65` gives the same 22 tokens as the refs.json row.
- DoD, live tree (HEAD 52b895e) and the archive of 04ede00: `python -B forge/tools/refs.py check` -> "refs: green", rc 0; `python -B forge/board/check_coverage.py` -> "301 cards, 149 worklist records, 97 canonical specs, 17 phases, 244 decision records with open fields", rc 0.
