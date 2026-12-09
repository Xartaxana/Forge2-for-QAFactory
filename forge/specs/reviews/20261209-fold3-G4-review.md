# Review: fold round 3, group G4 (C4-4) -- critic t-9960JGZ, 09.12.2026

Reviewed: forge/specs/drafts/20261209-fold3-G4-draft.md (r0, P3G4-1..P3G4-17, sections 0-5) against the round 3 brief (Rulings included: G4 Q1 (a), Q2 (a), Q3, Q4, Q5; G1 Q1 "A14 folded as drafted"; the seam line of 13:41), the round 1 and 2 briefs, part3b C4-4 and every card on its `amended by:` line at HEAD, carries 1 and 22.

## Verdict lines
- draft G4 (C4-4): fit_with_fixes -- every folded rule stands once in C4-4 over the live parts; 3 non-blocking fixes (F1-F3), no blocker
- P3G4-1: fit -- A14's run-side sentence and A1's journal clause moved verbatim in meaning; "a second timeout's move: A14" is a pointer (Q3 applies, seam S2)
- P3G4-2: fit -- A2's `test_files` clause moved whole; "owns unchanged" dropped rightly (C4-4 owns already hold `runner-forms.yaml`)
- P3G4-3: fit -- K2' joined to K2, no K15, A27's "K1-K5" holds
- P3G4-4: fit -- A1's cut edge, ruled Q2 (a); "cut with its launch" is A1's own 100 % sentence (process tree stopped), nothing new
- P3G4-5: fit_with_fixes -- the moved row drops one of its reasons (F1)
- P3G4-6: fit -- one pointer per stayed mechanism, C3-1's form, deferral word kept for A25; names subjects, restates no rule
- P3G4-7, P3G4-9: fit -- each Old is its own clause of a multi-group amends line, from the card id to the next `;`
- P3G4-8: fit -- ruled Q2 (a)
- P3G4-10, P3G4-11: fit -- restatements of the column in A2's Delivers and project differs removed (the round 2 class), A2's globs stay
- P3G4-12, P3G4-14, P3G4-17: fit -- A14 Delivers, edge and project-differs restatements removed; each piece of P3G4-14's edge stands elsewhere (spot-check 2)
- P3G4-13, P3G4-15, P3G4-16: fit on HEAD -- their Olds hold G1's anchor text and fail after G1 (seam S1, the Lead's note: not a finding)
- section 3 stays/leaves list: fit -- leaves A1, A2, A14 match P3G4-7..17 (no C4-4 left in them); stays A9, A25, A27, A29, A35, C4-11 untouched and pointed to (C4-11 by its deps entry)
- class completeness: fit_with_fixes -- axes walked: restatement in the amending cards' Delivers/edges/keys/test/project-differs lines (A1, A2, A14 all lines), in other cards on C4-4's line (A25, A27, A29: citations, the draft's 3b reader items), and in the parts' scope sections; two neighbours left: part4 section 1 axis 1 (F3) and A14's "run states" item (F2)
- tests (Q5): fit -- docs-only fold; the moved row is one behaviour (K2), not a duplicate of "timeout from the key" (K9) or of the build-command timeout rows (A9); no row lost
- one road: fit -- no language, project or case gains or loses a road; `test_files` stays data and help, never a condition (AR-1)
- factory node: fit -- C4-4 keeps `project differs:` (timeout -> `test_timeout_s` (practice or word) covers A14's removed item) and `free agent:`
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- C4-4 Delivers, K2 and test row state the timeout states alike; one second home left (F3); none found in the pointers: grepped the key phrases below over the 18 live parts
- CODE QUALITY: none found: no code in the diff (spec text only)
- VARIETY: fit -- none changed: an unknown runner still loses nothing (C4-4 "never a condition of a write"); no block, default or hand-off added
- ratchet rows: none touched
- probe: none -- docs-only fold draft, no code behaviour to mutate

## Findings
**F1** (P3G4-5; part3b C4-4 test, edge row; does not block, fix at apply). The moved `test_run_tests.py` row carries "A14 (plan v1.7)", but A14's test line gives "audit 3 (SKILL.md); plan v1.7; plan v1.10 F3", and the run-side rule's origin is audit 3: forge/specs/reports/20261125-forge2-ideas-audit.md row "Потолок ожидания фонового прогона, затем диагностика, а не вечное ожидание | `SKILL.md:11`". Failure: after G1 and G4 apply, A14's test line holds no row (G1 P3G1-37 takes the `test_run_stage.py` rows with "A14, plan v1.10 F3"), so its reasons go with the Lead's line removal (S1) and the audit source is lost from every row. Fix: P3G4-5 New ends «| AR-28, Л, К, A14 (audit 3 (SKILL.md); plan v1.7);».

**F2** (part4-2 A14 project differs; part3b C4-4 project differs; does not block). A14 keeps "run states -> n/a -- package-internal", but after the fold the run states (`status: timeout`, `cut`, results `not_reached`) stand in C4-4, and after G1 A14 defines no state at all (its Delivers points at C4-1's dead end). Section 3a's A14 walk says "the rest the move's" without naming what "run states" are. Failure: a project-differs answer for C4-4's run statuses lives in a card that no longer holds them, while C4-4's own n/a list names "result states" only (no run `status` word): two homes split across cards, the round 2 class. Fix (both Olds count 1 on HEAD with the draft applied): new passage part4-2 A14 project differs Old «; run states -> n/a -- package-internal» New «»; new passage part3b C4-4 project differs Old «`unrecorded/`, result states,» New «`unrecorded/`, result and run states,». Alternative: the draft's walk names which states "run states" are, with a premise, and why they stay A14's.

**F3** (part4 section 1, variety walk axis 1; owner the Lead -- A2's frame-axis text, outside every group's zone; does not block). "; a `runner-forms.yaml` row's `test_files` is a helper, never a condition;" restates the folded column rule in other words; the draft's walk of A2 (3a) lists A2's card lines only. Failure: the rule "help, never a condition" now has two homes (C4-4 row fields, part4 section 1); an edit to one leaves the other stale. Fix at apply (Old counts 1): New «; the `runner-forms.yaml` column `test_files` as C4-4 holds it;», or the Lead rules the variety walk a non-home and the draft's section 3 says so.

## Seam and class notes
- S1 (G1, measured): on HEAD bdb92d1, G1 then G4 applies 14 of 17: P3G4-13, -15, -16 count 0 (G1's P3G1-34, -36, -37 cut "; C4-1 ..." from the same lines), as the brief's seam line says. In the combined tree, re-cutting only those three Olds leaves an empty "- keys:" line and a "- test: | audit 3 ..." line in A14. Re-read texts: amends Old «C4-4 edges (timeout) and K2; » New «»; keys: the whole line «- keys: C4-4 K2' timeout -> tree stopped, `not_reached`.» removed; test: the whole line «- test: `f/tests/test_run_tests.py` row timeout | audit 3 (SKILL.md); plan v1.7; plan v1.10 F3.» removed (its reasons ride the moved rows, with F1).
- S2 (Q3): G1 Q1 is ruled "folded as drafted", so P3G4-1's "a second timeout's move: A14" reads "C4-1" at apply, as the Lead ruled.
- S3: G1..G6 in order on HEAD: G4's other 14 apply, refs green; G6 adds `test_run_start|end` (A1) to C4-6's journal kinds list -- a kind list beside C4-4's producer sentence, not two homes.
- S4: A2's Delivers sentence (P3G4-10) is also read by G5 (the C4-5 hook); G5 holds no Old there (G5 draft: `test_files` 0, "loses nothing" 0).
- S5: the Lead's scratch tree was built at 895e27a, before b8bc726 (the reader pass, which touched part4 and part4-2 outside G4's Olds); re-applied on bdb92d1: 17/17, refs green.
- Reader items already in the draft's 3b with the Lead as executor (non-goal here): A25 edges "a replay timeout -> A14 (status `timeout`, results `not_reached`; ...)", A29 (c) "(A14)", A1 MEASURES and edges "(A14)".

## Spot-checks
1. A1, A2, A14 name C4-4 nowhere after the apply: `grep -c C4-4` part4 = 0 (positive control `C4-5` = 5); A14's lines 0 (control `C4-1` = 4).
2. P3G4-14's removed edge stands in pieces elsewhere: part3 C3-6 row "| test_timeout_s | 1800 | default, printed | never | any (ruling К) |", C4-4 edges "timeout default key `test_timeout_s` (1800)", project differs "(practice or word)", Delivers "through `knowledge.load` (C3-6, ruling К)".
3. The draft's claim "A27's 'A14's move waits' names only the move": premise on HEAD, A14's amends separates "C4-4 edges (timeout) and K2" from "C4-1 moves", and A27's table puts "A14 move" in the waits column beside "K1-K5" in; holds.
4. The pointer form: part3 C3-1 "- Read with this schema, each in its own card: ..." beside its own `amended by:` line; P3G4-6 matches.
5. Key phrases over the 18 live parts, HEAD bdb92d1 + G4: "timed out: run one diagnostic" 1, "diagnostic step" 1, "journals `test_run_start" 1, "may read as help when it looks" 1, "never a condition of a write" 1, "status: cut" 1, "tree stopped and `not_reached` | AR-28" 1 (all part3b C4-4); "C4-4 K2'" 0, "row timeout" 0, "loses nothing" 0, "C4-4 edges (timeout)" 0 (each 1 on HEAD: positive control, the same grep, crit-2 tree). "test_files" 4: C4-4 1, part4-3 index 2 (the Lead's rewrite), part4 section 1 1 (F3).
6. Line endings: no CR in the three parts before or after; part3b 300 -> 301 lines (the pointer bullet).

## Trail
- Read: the dispatch; the round 3 brief whole (re-read after its on-disk change: Rulings G1, G2, G3, G5 and the seam line); the G4 draft whole; HEAD part3b C4-4; part4 section 1, A1, A2; part4-2 A9, A14; part7 A27 C4-4 sub-bullet and table row; part8 A29 amends, (c), WORLDS; part5 A25 amends and edges; part10 A35 C4-4 hits; part3b C4-11 amends; part3 C3-1 head and C3-6 `test_timeout_s` rows; carries 1 and 22; G1, G2, G3, G5, G6 drafts by grep; the ideas audit rows on SKILL.md; apply2.py head.
- Commands (outputs verbatim, trimmed):
  - `diff` HEAD vs the Lead's scratch: differs part3b, part4, part4-2 only.
  - crit-1 (archive of 895e27a) + G4: "passages 17 applied 17 bad []", "refs: green", `cmp` with the Lead's scratch: "same part3b / same part4 / same part4-2".
  - crit-4 (HEAD) G1 then G4: "passages 46 applied 46 bad []"; "passages 17 applied 14 bad [('P3G4-13', 'count 0 in ...part4-2.md'), ('P3G4-15', ...), ('P3G4-16', ...)]".
  - crit-5 (HEAD) G1..G6: G1 46/46, G2 22/22, G3 24/25 (P3G3-18), G4 14/17 (P3G4-13, -15, -16), G5 10/10, G6 24/24, "refs: green".
  - crit-6 (HEAD bdb92d1) + G4: "passages 17 applied 17 bad []", "refs: green", spot-check 5 counts.
  - A note on my own trail: two early runs piped apply2 into `head` and died before writing (crit-2, crit-3); their results are not used above except crit-2 as the plain-HEAD control.
- Scratch folders (mine): /tmp/claude-0/s/162320899550/scratchpad/t-9960JGZ-crit-1 .. crit-6.
