# Review: fold round 3, group G2 (C4-2, C4-7, C4-8) -- critic t-9958JGZ, 09.12.2026

subject: forge/specs/drafts/20261209-fold3-G2-draft.md (P3G2-1..P3G2-22) at 88d4ebe. I judged it in two trees. The first is the Lead's scratch tree /tmp/claude-0/s/162320899550/scratchpad/t-9958JGZ-lead-1 (G2, then G3, G4, G5 applied). The second is my own copy /tmp/claude-0/s/162320899550/scratchpad/t-9958JGZ-crit-1 (`git archive HEAD`, G2 alone applied with apply2.py: "passages 22 applied 22 bad []"). Lead's rulings (brief, Rulings): Q1, Q2 and Q4 as drafted; Q3 is the Lead's removal after all groups apply; Q5 keeps A13 a card.

## Verdict lines
- P3G2-1 (C4-2 probe line -> "A22's ladder"): fit. The pointer restates no rule. "never product code" stands in A22 (heading, edges invariant).
- P3G2-2 (C4-2 pointer bullet): fit. One pointer each for A7, A16, A34 and A25. A25 keeps "deferred". The bullet names subjects only, and each card id appears once in C4-2 apart from the `amended by:` line (Grep in the lead tree: A7 1, A16 1, A34 1, A25 1).
- P3G2-3, P3G2-13, P3G2-14 (A13 K4' -> C4-2 K4): fit. K4' was a replacement of C4-2's key, and it now stands once. "round count read from the row" counts 1 and "C4-2 K4'" counts 0. The rule "rounds from `fix_rounds_max`" stays once, in A13 Delivers. A13 keeps "C4-2 Delivers".
- P3G2-4, P3G2-15 (A22 edge substitution folded; A22 clause trimmed): fit. "broken product never stays broken silently" went from 2 to 0, and "broken test or mock file never stays broken silently" counts 1.
- P3G2-5, P3G2-11, P3G2-12 (A1's critic-cut edge -> C4-2): fit. The A1 edge is copied word for word, and "restores from the byte copies before any move" counts 1. A1 keeps the pointer "-> C4-2 edges". After G2, A1 names C4-2 nowhere else (Grep of A1 in the crit tree: 1 hit, that pointer).
- P3G2-6, P3G2-22 (A34's edge substitution -> C4-2): blocker. The `open` qualifier folds correctly, but "a note makes none" adds a second home to a rule A34 keeps (F1).
- P3G2-7, P3G2-10 (B4's two C4-7 lines): fit. I compared both word for word with the archive (part4b B4 `amends:` C4-7 bullet). The K3 trailing `;` is kept. B4's amended-by B12 names no C4-7 line. Nothing of B4 is lost or doubled (Spot-check 3).
- P3G2-8 (A30 (d) pointer, Q2 (a)): fit. A30 (d) "THE BARS AND THE VARIANTS" holds both C4-7 rules (part8 A30 line: "C4-7 runs them only by her word", "C2-7 and C4-7 rows on it"). The pointer names subjects only.
- P3G2-9, P3G2-19, P3G2-20, P3G2-21 (A27's C4-7 wait -> C4-7 deps): fit_with_fixes. The wait stands once: "A27's last portion closed" 1, "after the last portion" 0, "C4-7 runs after" 0. But the moved gloss restates A27 (4)'s A25 sentence (F2, does not block).
- P3G2-16, P3G2-17, P3G2-18 (A25's "C4-8's" citations, Q1 (a)): fit. "C4-8's" went from 3 to 0. "export_md.py leaves (decision 3)" stands in C4-8 Delivers and third question and in A25's third question, so nothing is lost. The deferral word is kept. P3G2-17 edits inside A25's C3-5 clause. C3-5 is no round-3 group's card, the Lead ruled Q1 (a), and no other draft touches it.
- C4-2 free agent (no passage): fit_with_fixes. The wording A22 replaced on the probe line survives here (F3, does not block).
- Section 3 stays/leaves lists: fit. They match the passages: C4-2 loses A1; C4-7 loses A27 and B4; C4-8 loses A25. A7, A13, A16, A22, A25 and A34 stay on C4-2.
- Lead's rulings kept: fit. Q1 (P3G2-16..-18), Q2 (P3G2-8), Q4 (A34 whole; only its edge folds), Q5 (A13 whole). For Q3, A25's A21 clause is still present in both trees (part5, count 1), so the Lead can remove it.
- one road: fit. Rules move between cards; no language, project or harness gains a branch or an exclusion.
- factory node: fit. The `project differs:` and `free agent:` answers of C4-2, C4-7 and C4-8 stand, and each amendment keeps its own.
- VARIETY: none. No handling of unknown values changes; nothing blocks, defaults or hands off.
- DUPLICATION AND CONSISTENCY: F1 and F2 (a rule worded twice across two cards).
- CODE QUALITY: none found. The draft is text only, with no code.
- tests: none touched. The `test:` lines of C4-2 and C4-7 are unchanged. C4-2's "round count" row already covers the new K4.
- architecture: none touched. No producer, reader or key id changes (C4-2 K4 and C4-7 K3 keep their ids).
- class completeness: I walked every line of A1, A13, A22, A25, A27 and A34 that names C4-2, C4-7 or C4-8: amends, Delivers, edges, keys, test and project differs (Trail). A34 adds the F1 sibling: "makes no shortfall" stands in its C4-2 Delivers clause, its edges and L3. A22 keys "C4-2 K-new" stay as the whole mechanism's own keys, by the R5 precedent. Reader items outside G2's owns are under Seam notes.
- probe: none. This is a draft gate: text passages only, with no new behaviour to mutate.
- verdict: blocker (1 blocking finding: F1); failure_class: spec. The Q4 (a) ruling accepted the "known second wording" that the round 2 lesson forbids. The fix keeps Q4 (a) itself, and the decision is the Lead's.

## Findings
F1 (blocks the apply). part3b C4-2 edges, the New of P3G2-6: "an `open` finding about a row of an exited stage -> shortfall to that stage; a note makes none."
- After the apply, "a note makes no shortfall" stands in C4-2 edges ("a note makes none") and in A34 three more times: the `amends:` C4-2 Delivers clause ("a NOTE: it opens no fix round and makes no shortfall"), the edges ("a note about a row of an exited stage -> no shortfall") and L3 ("no fix round, no shortfall"). A34's own L3 calls itself the rule's HOME.
- This is the round 2 class: a moved rule restated in the amending card's edges and Delivers lines. Here it is two homes in other wording across two cards. A34 is a carry table kept whole, so the A34 side cannot be edited.
- Failure scenario: L3 is revised later (for example, a note about an exited stage's row raises a shortfall when it names a `critical` row). C4-2's edge then still says "none", and a C4-2 builder follows the stale sentence. The pointer bullet already sends the reader to A34 for "notes".
- Fix: P3G2-6 New becomes «an `open` finding about a row of an exited stage -> shortfall to that stage.» The rule that only `open` findings make a shortfall folds into C4-2, and the note rule stays in A34 alone. P3G2-22 is unchanged. Expected count after the fix: "a note makes none" 0. "an `open` finding about a row of an exited stage" stays at 1.

F2 (does not block). part3b C4-7 deps, the New of P3G2-9: "(the last of the nine portiones of A27 (4); A25's portion of the last phase is not among them, so C4-7 never waits for A25)".
- "A25's portion of the last phase is not among them" restates A27 (4) ("A25 is in none of these nine: it lands in the plan's LAST phase as its own measured portion (`portion:replay`...)").
- At HEAD both wordings sat inside A27 (the amends gloss and (4)). The fold carries the second wording into C4-7.
- The gloss does real work: it rules out reading "last portion" as `portion:replay`. So the C4-7 rule "never waits for A25" must stay.
- Failure scenario: A27 (4)'s list is renumbered or A25 joins it, and C4-7 deps then states a stale premise.
- Fix (optional): «A27's last portion closed (the last of the nine portiones of A27 (4), never `portion:replay`: C4-7 never waits for A25)». This names the portion by its id instead of restating where A25 lands. Or keep it as drafted if the Lead reads the gloss as C4-7's own wait rule.

F3 (does not block). part3b C4-2 free agent: "the product's code is never touched: a probe changes a stub or a substituted value, restored and compared by hash".
- This is the wording A22 replaced on the probe line (designer 3f saw it and left it). It is a neighbour of P3G2-1 in the same card.
- A22's ladder also has the mock-answer change and inversion, which "a stub or a substituted value" does not cover.
- Failure scenario: a reader of C4-2 takes this answer as the probe scope and judges an inversion probe out of scope.
- Fix: one more passage, New «the product's code is never touched (A22's ladder), restored and compared by hash». It is a pointer and restates no rule.

## Seam and class notes
- Shared lines: each Old quotes only G2's clause.
  - part4 A1 `- amends:` P3G2-11 «; C4-2 edges (...).» -> «.». G6's P3G6-11 «; C4-6 kinds and views» still matches after it. In the lead tree the line ends "C4-6 kinds and views." with G4/G5 applied.
  - A1 edges P3G2-12 stops before G4's P3G4-8. The lead tree reads "-> C4-2 edges; a cut relaunch keeps...".
  - part4-2 A13 `- amends:` P3G2-13, G5 `model_rank` and G1's P3G1-33 (`; C4-1 `fix_round`.`) are disjoint. The lead tree reads "C4-2 Delivers; C4-1 `fix_round`.".
  - part10 A34 `- amends:` P3G2-22 and G1's P3G1-45 (the C4-1 `in_critic` clause, later on the line) are disjoint.
  - All 22 G2 News are present in the lead tree after G3..G5 (script count: each 1; P3G2-13's "C4-2 Delivers" counts 2, the other hit being A34's "C4-2 Delivers:").
- G1 seam: P3G1-6 puts "no `open` critic findings -> after_critic rules" into C4-1, while C4-2 edges keep "zero findings -> after_critic rules directly". These are consistent: a notes-only round is covered by C4-1. Nothing to change in G2.
- Reader items for the Lead's after-apply pass (not G2's owns):
  - part7 A27 (4) "`portion:replay`, with its amendments of C3-1, C3-3, C3-5, C4-2, C4-3, C4-4, C4-8, ..." still says A25 amends C4-8 after A25 leaves C4-8's line. The draft's 3c does not list this.
  - part5 section 5 C4-8 line (listed in the draft).
  - part7 section 5 "(... C2-6, C4-7)" (listed in the draft).
  - part4b section 1 row "B4 (C4-6, C4-7)" and part4b-2 section 5 (listed in the draft).
  - part4-3 index "Unchanged: ... C4-7, C4-8".

## Spot-checks
1. Key phrases over the live spec parts (`*light-factory-spec*.md`), counted HEAD / G2 only / lead tree:
   - "a note makes none" 1/1/1
   - "broken test or mock file never stays broken silently" 1/1/1
   - "broken product never stays broken silently" 2/0/0
   - "restores from the byte copies before any move" 1/1/1
   - "round count read from the row" 1/1/1
   - "round 3 never launched" 1/0/0
   - "the last of the nine portiones" 2/1/1
   - "never waits for A25" 1/1/1
   - "after the last portion" 1/0/0
   - "price per run, per agent" 0/1/1
   - "no KEY matching" 0/1/1
   - "no money key (`arm.py` strips)" 1/0/0
   - "C4-8's" 3/0/0
   - "C4-2 K4'" 1/0/0
   - "a note about a row of an exited stage" 1/1/1 (F1's second home)

   The design's section 2a matches, except that it lists the A34 second wording as kept.
2. "money grep" went from 4 to 3. The 3 left are C0-5 K3 (part2) and C4-9 K8 plus its line (part3b), none of them C4-7 (positive control: these hits were found by the same Grep).
3. B4: the archive card's C4-7 bullet has two arrows, the Delivers one and the K3 one. Both are applied verbatim. B4's other C4-7 mentions belong to the built card itself and stay in the archive: the Sides `phase4.md` price row, and the edge "a factory copy carrying a money key -> C4-7 K3 red".
4. Readers of the changed keys: Grep `C4-2 K4|C4-7 K3|round 3 never` over forge, factory, measure and .claude (outside archive, drafts, reviews and carry) found only the two lines being edited. Positive control: the same Grep found "C4-2 K4'" in part4-2.
5. A27's table rows for cards off the line (C3-4, C4-2) set the precedent that a table row is not an amends clause: C3-4's line is "A8, A16", and C4-2's line lacks A27. So A27 leaving C4-7 with its table row "its deps line (F128)" is consistent.
6. `refs.py check`: green in both trees.

## Trail
- Read:
  - the dispatch;
  - the brief whole (Rulings included) and the round 2 brief (Lessons);
  - the G2 draft whole;
  - HEAD part3b C4-2, C4-7 and C4-8 whole;
  - part4 A1 whole;
  - part4-2 A7, A13, A16 and A22 whole;
  - part5 A25 (STATUS, amends, Delivers head, third question) and section 5;
  - part7 A27 amends, the table, (4) and (5), and sections 5 and 6 (Grep);
  - part8 A30 (d) (Grep);
  - part10 A34 amends, edges, keys, L3, L4, L9, L11 and L13;
  - archive part4b B4 whole;
  - part4b-4 B12 amends;
  - pass3-carries items 1 and 22;
  - the G1 and G6 drafts' Olds on shared lines (Grep);
  - the round 2 R1, R3, R4 and R5 reviews (A34 and the form, Grep).
- Commands:
  - `git archive HEAD | tar -x -C .../t-9958JGZ-crit-1`, then apply2.py with `--write` -> "passages 22 applied 22 bad []";
  - key-phrase counts with `grep -o -i -F` over the three trees (table above);
  - `diff` crit vs lead -> G3..G5 touch part3b 52-93, part4 26-91, part4-2 62/73/82-87, part7 40 and part9 35 (no G2 line overlaps except the shared lines named above);
  - the News script (scratchpad/t-9958JGZ-crit-1-news.py);
  - `python -B forge/tools/refs.py check` in both trees -> "refs: green".

## Re-review r1 (926ebba; fix diff scratchpad/fix-G2.diff, the draft's "Lead r1" block)
- F1: fixed. The P3G2-6 New now ends "shortfall to that stage." Counts over the live parts, in my G2-only copy and in fold-3-seq3: "a note makes none" 0; "an `open` finding about a row of an exited stage" 1. The note rule is in A34 alone ("a note about a row of an exited stage" 1).
- F2: fixed. P3G2-9 now reads "(the last of the nine portiones of A27 (4), never `portion:replay`: C4-7 never waits for A25)". Counts: "A25's portion of the last phase" 0; "never `portion:replay`" 1; "never waits for A25" 1; "A25 is in none of these nine" 1 (A27 (4) alone).
- F3: fixed. P3G2-23 is applied. "a stub or a substituted value" 0; "never touched (A22's ladder)" 1.
- P3G2-23 (check 2): fit_with_fixes. It is a pointer only: no rule is added and there is no second home (A22 holds the ladder; C4-2 names it twice, on the probe line and in this answer, both as pointers). One wording defect comes from my own prescribed text and does not block (F4).
- F4 (does not block; part3b C4-2 free agent, P3G2-23 New). The line reads "the product's code is never touched (A22's ladder), restored and compared by hash". "restored" has lost its subject (the probe), so a reader can take it as the product code being restored, which contradicts "never touched". Fix: New «the product's code is never touched (A22's ladder); a probed file is restored and compared by hash». The Lead may make this change at apply.
- Sequence (check 3): fit. G2 r1 applies alone on `git archive 926ebba` (apply2.py "passages 23 applied 23 bad []"). In fold-3-seq3 (G1..G6), every G2 New is present (script count 1 each; P3G2-13's "C4-2 Delivers" counts 2, the second being A34's "C4-2 Delivers:"). C4-2's edges read "... zero findings -> after_critic rules directly; an `open` finding about a row of an exited stage -> shortfall to that stage.", consistent with G1's `in_critic`. `refs.py check` is green in both trees.
- probe: none -- draft gate, text only.
- verdict r1: fit_with_fixes (0 blocking findings; F4 is optional at apply).
- Trail r1: read fix-G2.diff whole and `git diff 88d4ebe 926ebba` of the draft (6 changed lines, matching the diff). I made the copy `git archive 926ebba | tar -x -C scratchpad/t-9958JGZ-crit-2` and applied G2 with `--write`. I counted phrases with `grep -o -F` over `*light-factory-spec*.md` in crit-2 and in fold-3-seq3 (figures above), ran the News-count script (scratchpad/t-9958JGZ-crit-1-news.py) against fold-3-seq3, read the C4-2 free-agent, edges and C4-7 deps lines in fold-3-seq3, and ran `python -B forge/tools/refs.py check` in both trees ("refs: green").
