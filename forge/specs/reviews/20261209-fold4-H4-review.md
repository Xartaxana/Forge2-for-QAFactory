# Review: fold round 4, group H4 (critic t-9973JGZ, L-203HOU step 3)

Draft: forge/specs/drafts/20261209-fold4-H4-draft.md at 42e7ea4. Applied tree: /tmp/claude-0/s/162320899550/scratchpad/h4-lead-2 (P4H4-1..-8), compared with HEAD 42e7ea4.

## Verdict

- fold H4 (every rule of A25, A26, A27, A28, A31, A35 and of C4-11, A28, A33, A30, C4-9, A29, A37 once, nothing new): blocker -- A28 (d) HAND still restates A26's X4 points (1) and (4) after A28 leaves A26's `amended by:` line (F1). failure_class: capability.
- section 6 rulings (Q1 (a), Q2 (a), Q3 (a)): fit -- the tree carries P4H4-8 (Q2 (a)); part3b, part5 and part10 are byte-unchanged (Q1 (a), Q3 (a): no text change).
- carry 3: fit -- both `origin` values ("frame 3 X1; plan record 26.11 01:00", "frame 3 W1; t-1965 F12") stand unchanged in A27 (2) C3-3.
- P4H4-1: fit -- A1 Delivers (part4) holds `explore` 600 s, 100000 context tokens, 30-turn watchdog; A1's `run_stage.py` bullet holds 80 % `cap_warning` and 100 % cut. Nothing of the numbers is left in part6.
- class completeness: walked all 7 amenders that leave a line: C4-11 (A25), A28 (A26), A30 (A27), C4-9 (A27, A28, A35), A29 (A28), A37 (A31). Each was read for clauses naming the target, in amends, Delivers, keys, edges and deps. Also walked the part8 sections around the cut clauses (sections 1, 5, 6) and part7 sections 5 and 6. One leftover in an amender's text (F1), one in a part section (F2), and one restatement in a New (F3).
- probe: none -- a spec-text gate with no code behaviour.

## Findings

**F1 (blocks; part8, A28 Delivers (d), HAND TO `reds`).** P4H4-4 drops A28's amends clause on A26 X4 and says "the pointer stands once, in A28 (d) HAND". But the HAND sentence is more than a pointer. Its brackets restate A26's rules: "(`reds`' X4 reads live handed rows of any stage; an answer to one is no `reds` beyond row)" is A26 EXIT (3) and (4), and the C3-3 bullet "every live `handed` row of ANY stage has a live answer written at `reds`". "(unanswered after `reds`' refusal max or a cut -> report line `left open: handed, not answered`, no G6.3 debt)" is A26 EXIT (5). After the Lead takes A28 off A26's line, each of these rules stands twice. That breaks the round 3 lesson "a pointer restates no rule", and A28 is the card that leaves. Concrete failure: a later edit of A26 EXIT (5) (e.g. G6.3 starts counting) leaves A28 (d) saying the opposite, and neither line points at the other's change. Fix, a new passage on part8 (unique in HEAD and in the applied tree, count 1):
- P4H4-9 part8, A28 (d) HAND. Old: «Points (1) (`reds`' X4 reads live handed rows of any stage; an answer to one is no `reds` beyond row) and (4) (unanswered after `reds`' refusal max or a cut -> report line `left open: handed, not answered`, no G6.3 debt) are A26's X4 text (part 6, a sibling's file), by pointer.» New: «Points (1) and (4) of the link are A26's X4 text (part 6, a sibling's file), by pointer.»

**F2 (fix before apply, non-blocking for the rule count; part8 section 5).** Draft 3d says "drop both clauses" for section 5's "A26 X4 (...); A27 K8 (...)". No passage carries the drop, and the applied tree still has both. After P4H4-4 and P4H4-7, no part8 card changes A26 X4 or A27 K8. So the section now claims two amendments that no card holds, and it is the last text in part8 that names those targets as amended. That makes it a leftover clause, handed to the Lead as a note instead of a passage. Fix (count 1):
- P4H4-10 part8, section 5, last bullet. Old: «; C4-6 (`launch` + child pid); A26 X4 (points (1), (4) of the link, by pointer, a sibling's file); A27 K8 (by pointer, a sibling's file).» New: «; C4-6 (`launch` + child pid).»

**F3 (non-blocking; P4H4-5's New).** "written by its dispatch" is not in A29's folded clause ("A28's `causes` + `stand_busy` ..."). It restates A29 owns: "questions.yaml (C4-3, the two cause rows)". Draft 4b says that line stays, so the rows' producer would then stand in two places. "(A29)" is enough as the pointer. Fix in P4H4-5's New (the Old does not change). Old: «Stand rows (A29, written by its dispatch):» New: «Stand rows (A29):». After apply this Old counts 1 in part8.

## Seam and class notes

- A28 (d) G5.3 READING, "one exception, W-406JGZ: G5.3's look-around clause, read at `reds` over every live draft awaiting G5.P whoever wrote it, debtor `reds` ...": judged not a restatement. It bounds A28's own rule "never a row of an earlier stage". A26 holds the clause's doors and its debtor (C3-3 bullet), and its key K20 tests it. No fix.
- C4-11's sentence "so do A25 `evidence.py replay` (`hits` only: a match refused, nothing replaced, unchanged)", its Delivers "(A25 replaces nothing, it refuses on `hits`, unchanged)" and its edge's refuser list: these restate how A25 calls C4-11. Allowed by the exception (the designer keeps an applied clause, as in G5 F2), by the Lead's ruling Q1 (a), and by the seam rule (the sentence also names A9, C4-9 and C4-3). Not a finding.
- A37: L11 matches A31's intro word for word (read both). The carry table stays whole (Architect Q3, round 2 lesson), and Q3 (a) makes no text change. Not a finding.
- A30's "(one definition with A27)" (twice), (d) "A27's F129 bar" and deps "A27 (`wall_full_s`, the F129 bar)" are citations. P4H4-8 leaves the definition only in A30 (a). A30 is the later text, and its "minus human waits" agrees with A27's "comparison mode has no stop waits". part7 section 6 "Part 8 (sibling, A30): ... must read the union and the final checked report boundary" is a readers record, now met by A30 (a). It stays.
- C4-9: A27, A28, A35 appear only bare in the carrier list and in deps (citations, as ruled in round 3).
- A29 after P4H4-6: "(owner `environment` only; as in (b) ...)" in (c) is the condition of the option "go on without the stand", not the owner rule. deps "A28 (cause table, code-written `tried`)" and (c) "A28 (b)" are citations.
- Carry 3 residual: the designer names "`t-1965 F12` landing inside `factory/data/gate-rules.yaml`" as a residual "for C3-3's thin-node builder", but no spec text, node or carrier holds it. If the Lead keeps it, it needs a node with an owner (proposed: a C3-3 thin-node build note, owner the Lead). Otherwise drop it: an `origin` is free words, and the value is ASCII. The decision is the Lead's.

## Spot-checks

- All 8 passages are applied, and only part6, part7 and part8 differ (`diff -q` over the 18 live parts). The word-diff shows each New exactly as drafted. Joins are clean: "(b)); data rows", "C2-8 Delivers, keys.", "rules (`amend:A28`)." The tree has no CRLF.
- P4H4-1: a grep for `600 s|100000|30 turns|30-turn|80 %` over part6 returns 0. Positive control: the same search over part4 finds line 27 ("`explore` 600 s, 100000 context tokens and a 30-turn watchdog") and line 29 (80 %, 100 %).
- P4H4-2/-3: "`product` and `tests` only" and "only `product` and `tests` hand" (-i) occur in part8 only: A28 (d) (2), the home, and the section 1 checks row. Part6 has 0.
- P4H4-5/-6: owner words for `stand_busy` and `stand_unknown` appear once over the live parts and forge/specs (part8:44).
- P4H4-7: a search for "money" or "metric in forge" in part8 finds only B16's unrelated "money" example. Positive control: "spend" in part8 counts 13. The spend rule stands in A27 (2) and K8 (withdrawn, with its reason).
- P4H4-8: a search for "story clock", "story's clock" or "final checked report" finds the definition only in A30 (a) (part8:92). A27 points to it, and `dashboard.py` is named in A30's amends and (a).

## Trail

- Read: c7.hdr; round 4 brief (whole); round 1 brief "What a fold is" and "Seams"; round 3 brief lines on leaving ids, pointers and G5 F2; round 2 brief reader-pass lines; H4 draft (whole); RP draft R7-31/R7-47 (section 5 precedent).
- Applied tree, read: part6 A26 head, amends and Delivers through HANDED PLACES, plus edges; part8 A28 (whole), A29 (Grep of A28, stand_*, owner, dispatch), A30 (Grep of A27, `wall_full_s`), sections 5 and 6 head; part7 A27 (Grep of F129, A30, K8, W-432, origin, `wall_full_s`) and sections 5-6; part5 A25 (Grep of C4-11, hits); part3b C4-11 and C4-9 (Grep); part10 A31 head and A37 head and rows naming A31.
- Commands: `diff -rq forge <tree>/forge`; per-part `git diff --no-index --word-diff`; the Greps above; python counts of the F1/F2/F3 Olds over the applied part8 (1, 1, 1; no CRLF).
