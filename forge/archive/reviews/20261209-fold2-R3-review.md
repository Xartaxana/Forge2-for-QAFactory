# Fold round 2, group R3 (C3-3): critic review of designer draft r0 (t-9952JGZ, 09.12.2026, node L-203HOU)

verdict: fit -- 0 blocking findings, 0 fixes. Every rule of the C3-3 amendments that the draft folds (A3, A6, A7, A8, A9, A16, A23, A36) has one home in the scratch tree: in C3-3, or still in its card where the card keeps its gate. Every key phrase of a moved rule counts 1 across the live parts. The one exception is the `--launch` form, which counts 2 by the Lead's ruling Q2 (a): C3-3 holds the mode, A24 (A26 after M) holds the narrowing. The whole mechanisms get one pointer each, and the Lead's rulings Q1-Q4 are kept. Two notes follow, neither a finding.
failure_class: n/a (no blocker)
probe: none -- a text fold in spec parts: no new behaviour, no test file, no runner with `--root`. The scratch tree is shared and read-only for this critic.

## Verdict lines
- R3-1 (C3-3 `red-causes.yaml`, `mock_stale` and the pointer sentence): fit. A7's red-cause words moved whole: "what to compare with" counts 1 (part3), and A7's sentence and its amends clause have left. "A26 owns the" counts 0. The pointer list names the subject and card only, for A26, A27, A28, A30, A25 (with "deferred") and A33/A34/A37 (once). Its subjects match each card's C3-3 clause: A28 "C3-3 G5.3 reading", A30 "C3-3 G5.2 ... and G6.2 readings" under its heading "a fix needs an identified build", A25 "`red-causes.yaml` + row `unclear`", part10 `reasons.yaml`/`probe_per_autotest`/G1.1/`fields_present`. "the `--launch` stage: A26" agrees with M-11, which puts the narrowing in A26's amends.
- R3-2 (C3-3 CLI head, A36's mode): fit. The mode and the output field `launch` are in C3-3, A36's clause has left, and A36 keeps the exit semantics (Delivers) behind "(the explore launch's own exit: A36)". Keeps Q2 (a).
- R3-3 (`later_row`, A23's edge): fit. A23's edge stands in C3-3 with the same meaning ("keeps its order through" 1, "applied inside `test_changes_entered`" 1), and A23's edges line has left. Note 1.
- R3-4 (five predicates): fit. Each name is written `<name> (<gate>, <card>)` as `live_ref` (A23) is; every `predicate list +` clause of A3, A6, A7, A8 and A16 has left. The one left in the live parts is A4's `answered_ref` (part4), which is group M's zone and covered by the A26 pointer.
- R3-5 (K4 <- K4'): fit. K4' is whole in K4 ("a REQ added at stage 2, 4, 5 or 6 after approval" 1, "exits without `at_stop`" 1). The K4 words kept ("with no `expectations` row", "never a debt of `sources`") do not contradict K4': a G3.1 shortfall exists only with no expectation, and `plan` is the debtor. The id K4 is kept for the carry ledgers ("C3-3 K4" rows in package-agents.2/.4/.6 read it as a G3.1 shortfall, which still holds).
- R3-6 (K20, A23's key): fit. The key is verbatim plus "(A23)". K20 is unused in C3-3, and C3-3 K-new had no reader outside part4-2 (Grep below).
- R3-7 (C3-3 test row): fit. "(K4 x stage, A3)" and "{none, later, stale}" each count 1, and A3's "K4' x stage" and A23's test line have left. Note 2.
- R3-8, R3-9, R3-10 (A3 amends, keys, test): fit. A3 no longer amends C3-3. Its remaining C3-3 mentions ("C3-3 debtor" twice) are pointers. The G6.4 keys and rows stay with A3's gate (Q3 (a)).
- R3-11 (A6 amends): fit. In the scratch tree the A6 clause reads "...every form; frame 3 new row D4.", so R2's separator edit and R3's compose cleanly.
- R3-12, R3-13 (A7 amends, red-cause sentence): fit. "Red cause `mock_stale`" counts 0, and R3-13's Old ends before R4's "Facts per requirement" sentence, which stands in the scratch tree.
- R3-14 (A8), R3-16 (A16): fit. The clauses have left, and the neighbouring clauses read cleanly after R2's edits ("C3-4 + `world.py hunks`; frame 3 new row G3.5."; "C3-4 + `world.py test-diff`; C2-5").
- R3-15 (A9 clause): fit. The premise reproduces: part3 holds "each row's build read by A9's build rule" (1), so removing the clause loses no rule. A9 keeps its G6.2 gate row and its test-cell pointer.
- R3-17 (A23 `lower_seq`/`live_ref` clause): fit. The premise reproduces: `lower_seq` gives part3 0 (control: part4-2 1), and part3 holds "`live_ref` (A23)" (1). "C3-2 and C3-3 G4.1 wording" stays as a `shared:` line.
- R3-18 (A23 edges, keys, test lines): fit. All three are in C3-3 (R3-3, R3-6, R3-7). A23 keeps its amends, Delivers, gate row, project differs and free agent. A card with no keys or test line already exists (A20).
- R3-19 (A36 amends): fit. The clause has left. A36's "third question" naming "the `--launch` mode to `exit_check.py` (C3-3: a gate)" is a pointer.
- Lead's rulings: fit. Q1 (a): A27 has one pointer and no A27 text is touched. Q2 (a): R3-2 and R3-19 are applied. Q3 (a): the test rows of A3, A6, A7, A8 and A16 are unchanged in their cards. Q4: "X6 provisional | 2c, fix 1" is unchanged in the scratch tree.
- one road: fit. No language, project or case gains or loses a road, and `other` stays on `red-causes.yaml`.
- factory node: fit. C3-3's `project differs:`/`free agent:` are unchanged, and each amendment keeps its own.
- VARIETY: fit. A text fold adds no block, default or hand-off.
- tests: n/a. There is no test file in the diff. Each moved key keeps a row in C3-3's table: K4 x stage, and G4.1 {none, later, stale}.
- DUPLICATION AND CONSISTENCY: none found. I grepped every moved key phrase and every leaving clause form over the live spec parts of the scratch tree (Spot-checks). The pre-existing pair "A9 G6.2 gate row / C3-3 `result_per_obligation`" is a gate row plus a pointer, not created here.
- CODE QUALITY: n/a. No code changed.
- class completeness: For each folded rule I walked its sibling homes: definition, amends clause, edge, key, test cell, pointer and the part4-3 index. I did this for A3, A6, A7, A8, A9, A16, A23 and A36, and for the C3-3 clauses of A4, A24, A25, A26, A27, A28, A30, A33, A34 and A37. I found no leftover in R3's zone. The part4-3 section 4 index ("C3-3 (CLI `--launch` ... K4 -> K4') <- A3, A4, A6-A9, A16, A23") is a frame table, and the round 1 brief rule (Seams, "Frame tables (section 4 index, section 6) are not touched in this round") holds for round 2. That is why "output field `launch`" counts 2 (C3-3 and the index).

## Findings
None blocking, none non-blocking.

## Notes (not findings)
1. R3-3 New reads "`later_row` (stays in the closed list, used by G5.2; ...)". "stays" is A23's word relative to `lower_seq` leaving. In C3-3 the entry's presence in the list already states it, so the word could go ("`later_row` (used by G5.2; ...)") with no rule lost. This is style only: it masks no defect, so it is not a finding.
2. R3-7's cell now reads "G4.1 live link {none, later, stale}, supplied and stale inputs". A23's "stale" (a link to a stale requirement) and C3-3's earlier "stale inputs" may name one behaviour. The builder writes one row per behaviour (test review rule), and no rule stands twice. Not a finding.

## Seam and class notes
- Sibling composition in the scratch tree (order R2 R1 R3 R6 R4 R5): the amends clauses of A3, A6, A7, A8, A9 and A16 read cleanly after R1, R2 and R4 took their own clauses, and no R3 Old crosses a sibling's clause.
- The `--launch` form counts 2 by ruling Q2 (a): C3-3 (mode) and part5 A24 (narrowing; A26 after M-11). This is the Lead's ruling, and I judge only that the draft keeps it, which it does. M-11 is group M's zone and is judged by M's critic.

## Spot-checks (scratch tree `fold-2/all/forge/specs/*light-factory-spec*.md`, grep -o -F, counts)
- 1 each: "what to compare with"; "applied inside `test_changes_entered`"; "keeps its order through"; "a check whose requirement has a higher `seq`"; "a REQ added at stage 2, 4, 5 or 6 after approval"; "exits without `at_stop`"; "each row's build read by A9's build rule"; "{none, later, stale}"; "K4 x stage"; "`hunks_named` (G3.5"; "`mock_sourced` (G4.6"; "`test_changes_entered` (G5.4"; "`late_confirmed` (G6.4"; "`chat_rows_match` (D4"; "Rules in their own cards".
- 0 each (gone): "Red cause `mock_stale`"; "A26 owns the"; "K-new a check"; "`live_ref` joins".
- 2 by ruling or frame rule: "--launch explore --stage <s>" (part3, part5); "output field `launch`" (part3, part4-3 index).
- Positive controls: "predicate list +" 1 (part4 A4, M's zone); `lower_seq` 1 (part4-3 index); "K4'" 3 (C3-1 "C4-5 K4's", A13, part4-3 index: none is A3's K4').
- C3-3 mentions in the leaving cards after the apply: A3 2 (debtor pointers), A9 3 (pointers), A23 1 (shared amends clause), A36 1 (third-question pointer); A6, A7, A8, A16: 0.

## Trail
- Read: CLAUDE.md, the dispatch, the brief, the R3 draft (whole), journal rows 2064 (Lead rulings Q1 (a), Q2 (a), Q3 (a), Q4 open) and 2070; main part3 C3-3 (whole), part4 A3 and A6, part4-2 A7, A8, A9, A16 and A23, part4-3 A36 (whole) and its section 4; the C3-3 clauses of A4, A24, A25, A26, A27, A28, A30 and A33/A34/A37 by Grep; M draft M-11, section 3b; R6 review (form).
- Section diffs (main vs scratch, Python difflib by heading): C3-3 33/33 lines, changes exactly R3-1..R3-7; A3, A6, A7, A8, A9, A16 (R3's clauses plus siblings'); A23 11 -> 8 lines (edges, keys, test gone); A36 the one clause.
- `grep -c -i lower_seq` main: part3 0, part4-2 1. `grep -c '`live_ref` (A23)'` part3: 1. `grep -c "each row's build read by A9's build rule"` part3: 1.
- `grep -rn -o -i 'C3-3 K-new...|A23 K[0-9-]...|C3-3 K20...'` over forge (no archive): part4-2:170 only, plus this draft.
- Carry ledgers: "C3-3 K4" rows in package-agents.2:29, 37, 41; .4:32; .6:61, 63 (G3.1 shortfall reading).
- Precedent search: part4-2 cards with no `- test:`/`- keys:` line: A20.
