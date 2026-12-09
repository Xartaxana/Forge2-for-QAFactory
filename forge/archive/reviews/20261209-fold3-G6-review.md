# Review: fold round 3, group G6 (C4-6 run journal, dashboard) -- critic t-9962JGZ, 09.12.2026

draft: forge/specs/drafts/20261209-fold3-G6-draft.md (r0). Scratch tree with the draft applied: /tmp/claude-0/s/162320899550/scratchpad/t-9962JGZ-lead-1 (read only; my copy: /tmp/claude-0/s/162320899550/scratchpad/t-9962JGZ-crit-1). Base: HEAD 1aa74f9.

## Verdict
verdict: fit_with_fixes -- every rule of A1, A17, A29, B4, B16 and C4-9 that names C4-6 stands once, in C4-6 or behind a pointer; A27, A30 and A35 stay with one pointer line. One non-blocking finding: one word in P3G6-4 adds a rule that no source states. Blocking findings: 0.

Per passage (each traced against HEAD and against the applied scratch text):
- P3G6-1: fit -- A29's `launch` clause, word for word, with the "(A29)" pointer.
- P3G6-2: fit -- A1's five kind names come from A1's own Delivers and frame clause; A29's seven kinds are word for word.
- P3G6-3: fit -- A1's Dashboard bullet is word for word, with "(A1)"; A17 Delivers is word for word.
- P3G6-4: fit_with_fixes -- B4's "->" side is word for word; the B16 sentence adds "also" (F1).
- P3G6-5: fit -- A17 K1 and K2 become K6, so K1-K5 keep their numbers (C4-9 K1 "C4-6 K5" and A27 "K1, K4" still hold).
- P3G6-6: fit -- one pointer line for A27, A30 and A35 that restates no rule (precedent: part3 C3-1's "Read with this schema" line).
- P3G6-7: fit -- A17's edges.
- P3G6-8: fit -- A17's test row and its reasons.
- P3G6-9: fit -- A17's project-differs answer.
- P3G6-10: fit -- A17's free-agent answer.
- P3G6-11: fit -- A1's `amends:` clause only; the C4-5 and C4-2 clauses stay whole.
- P3G6-12: fit -- A1's Dashboard bullet is gone.
- P3G6-13: fit -- A17's body becomes the stub, in the round 2 form of A4 and A24; the heading stays.
- P3G6-14: fit -- A29's `launch` clause only.
- P3G6-15: fit -- A29's kinds clause only.
- P3G6-16: fit -- the pid and start-time words leave A29; "names the host child" stays as the antecedent of LIVENESS's "the child once journaled" (spot-check 3).
- P3G6-17: fit -- A29 no longer owns `journal.py`.
- P3G6-18: fit -- A29's third question drops `journal.py`; C4-6's own third question holds it.
- P3G6-19: fit -- the PHASE line narrows to A30; build-with C4-6 kept (Lead ruling G6 Q3).
- P3G6-20: fit -- only the C4-6 clause of B16 (d)'s `amends:` goes; the C1-2 clause is unchanged.
- P3G6-21: fit -- the (d) heading, as in P3G6-19.
- P3G6-22: fit -- B16's Source keeps a pointer, "(its writer: C4-6; ...)".
- P3G6-23: fit -- B16's owns no longer names `dashboard.py --out`.
- P3G6-24: fit -- C4-9's carrier clause goes (Lead ruling G6 Q4 (a)); C4-6 already states the view `factory_problems` "(C4-9)" and kind `no_move` with its fields and writer.
- amendments on the line (9 of 9): fit -- A1, A17, A29, B4, B16 and C4-9 leave; A27, A30 and A35 stay with a pointer. Section 3a lists all nine; section 3a, the passages and the pointer line agree.
- key phrases: fit -- 21 moved-rule phrases each count 1 over the 24 live spec parts after the apply; 7 removed phrases count 0. Two phrases count 2 by design (`cap_warning`... list; "frequent cuts of a stage"), and the draft names both. "counted as written" counts 2: an edge and its key, as in A17.
- draft completeness (the designer hit its token cap): fit -- sections 1, 2, 2a, 3a-3f and the trail are present and end on whole sentences. The numbering differs from the brief's Draft form: small choices are 3e and the trail is section 4, where the brief names sections 4 and 5. Nothing is missing; no fix owed.
- one road: fit -- text moves between cards; no language, project or harness branch appears.
- factory node: fit -- C4-6 carries `project differs:` and `free agent:` and gains A17's clauses; A1, A29, B16 and C4-9 keep their own answers.
- VARIETY: fit -- the draft's `variety: none` holds: no road is gained or lost, and no unknown value blocks or takes a silent default.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F1. Otherwise none found. Searches: the 32 phrases of the Trail over the live parts; `^- amends:.*C4-6` (4 lines left: A30 and A35 stay; C4-13 and C4-15 are citations, Q5); `dashboard|factory_problems|C4-6` inside A1 and A29 after the apply: 0 each (control: C4-5 2 hits in A1; `stand` 24 in A29).
- CODE QUALITY: fit -- n/a, no code; text-only fold.
- tests: fit -- n/a, no test file; A17's `test_dashboard.py` row moved whole (P3G6-8).
class completeness: walked every line of each leaving card (A1, A17, A29, B16, C4-9 and the archived B4) for restatements of a moved rule. The two A29 neighbours are clean: P3G6-16's pointer, and L3's citation "`estimate`: C4-6 names its one writer, not its lock". Also walked: the frame 2f event list (A1's frame clause stays for the frame round, small choice 4.3), C4-13 and C4-15 (citations), and the seams with G1..G5 (no other draft's Old touches a G6 sentence).
probe: none -- a docs-only spec fold gate: no new behaviour and no runner with `--root` (tool: none yet).

## Findings
F1 (non-blocking; fix at apply, in P3G6-4's New). File: part3b, C4-6 Delivers, the new sentence "`--story <id> --out` also writes `behaviour.json` (its rows and place: B16 (d))".
- The sources say only:
  - B16 `amends:` "C4-6 `dashboard.py --out` writes `behaviour.json`";
  - B16 Source "the run folder's `behaviour.json` (`dashboard.py --story <id> --out`; ...)".
- Neither says that the run writes `behaviour.json` IN ADDITION to the `--out <file>` that C4-6 already defines. The added "also" decides an open question (one output file or two), so it breaks the "nothing new" check.
- Failure scenario: the C4-6 builder reads "also", writes `<file>` plus a second `behaviour.json`, and points K3 ("`--out` file holds no money key") at `<file>` only. The second file is then outside K3. Under the source wording it was the same `--out` output.
- Fix: New «...; `--story <id> --out` writes `behaviour.json` (its rows and place: B16 (d)); ...», with "also" dropped. Key phrase "writes `behaviour.json`" still counts 1.
- Surface: the words a fold adds to join two source sentences. Neighbours walked: the other glue words of the 24 News ("(A1)", "(A29)", "(its fields: C4-6)", "(its writer: C4-6; ...)", "(C3-1)", "in `lower_layer`" in P3G6-9, "and the field (`lower_layer`, C3-1)" in P3G6-10). Each is a pointer or a qualifier the source holds: A17's project differs is about the `lower_layer` field, and A17 Delivers names C3-1 as the field's home. None decides an open question.

## Seam and class notes
- C4-9's carrier list now names A1 "(its cuts per stage: "frequent cuts of a stage", ...)". That phrase now stands only in C4-6 (P3G6-3). It is still true as the producer of `cut` (A1), and the draft hands it to the Lead in 3d. It is a C4-9 sentence outside G6's owns: the Lead's reader pass, with no new node.
- C4-9's carrier list treats two cards differently: G1 Q2 kept "C4-1 (...)", which carries definitions, and G6 Q4 removed "C4-6 (...)", which carried none. Both are the Lead's rulings and do not contradict each other. C4-9 K1 "the view: C4-6 K5" keeps the view findable.
- A1's frame 2f clause still lists the five kinds that C4-6 now lists. It is a frame target, which this round does not touch (round 1 Seams). At the frame's round it should become a pointer to C4-6, not a third list.
- B16 (d) stays an amendment to A30. A30's `amended by: B16` holds, and whether (d) folds into A30 is A30's own round.

## Spot-checks
1. "The scratch tree is G6 alone on HEAD." Character diff of scratch against the main checkout: changes only in part3b, part4, part4-2 and part8 (plus the brief's ruling lines). Every hunk maps to one P3G6 passage. No heading, `amended by:` line or frame text changed. Control: the same diff shows all 24 inserts and deletes.
2. B4's archived C4-6 line ("forge/archive/spec-history/20261125-forge2-light-factory-spec-part4b.md", line "C4-6 (part3b:65 ...) -> ...") equals P3G6-4's B4 half byte for byte. "K3 unchanged" holds, with C4-6 K3 untouched. The archive's other C4-6 mention is in B4's C4-7 line ("the factory's own money rule ... stands at C4-6"). It belongs to G2, and G2's K3 New keeps it as a pointer. Nothing from B4 is lost or doubled: "no rate value in any" counts 1 before and after.
3. P3G6-16 is a pointer, not a second home. A29 now says only that the `launch` event "names the host child (its fields: C4-6)". The pid and start-time words are only in C4-6 ("host child's pid" counts 1). The clause is needed as the antecedent of A29 LIVENESS's "(`next`; the child once journaled)".
4. The A17 fold loses nothing. Each of A17's 7 HEAD lines maps to a P3G6 New: amends -> gone; Delivers -> -3; edges -> -7; K1 and K2 -> K6 (-5); test -> -8; project differs -> -9; free agent -> -10. Its field already stands in C3-1 (round 2 R1-1: "`lower_layer`: a stage id, ... never refused (ruling Д)").
5. Rulings matched: G6 Q1-Q5 as recommended (brief, Rulings section). P3G6-1/-2/-14..-18 apply Q1 (a), P3G6-6 applies Q2 (a), P3G6-4/-19..-23 apply Q3 (a), and P3G6-24 applies Q4 (a). For Q5, C4-13 and C4-15 are untouched.
6. Carries 1 and 22: there is no A21 range edit in C4-6 or in any clause about it (`A21` hits in part3b: 0 inside C4-6). Carry 1 is G1's. The draft's line holds.
7. Refs and line endings: `python -B forge/tools/refs.py check` on my copy prints `refs: green`. CR count is 0 in all four parts, at HEAD and in scratch (control: `printf 'a\r\n' | grep -c $'\r'` -> 1).

## Trail
- Read: the dispatch; the draft whole; the round 3 brief whole, Rulings included; round 1 brief lines 1-40; round 2 brief Lessons; carries items 1 and 22.
- Read in the scratch tree: C4-6 whole; C4-9 whole; A1 lines naming the journal and dashboard, plus its edges, keys and project differs in full; A29 whole (extracted, 31,081 bytes, grepped); A30 whole; B16 whole (grepped for C4-6, `behaviour.json` and dashboard); A27's C4-6 sub-bullet and table row; A35 L17 and its C4-6 mentions; the A17 stub and the A4 and A24 stubs; C3-1's `lower_layer` text and K8; frame 2f.
- Read beyond these: the archived B4 lines naming C4-6 or rates; the G2 draft's B4 lines; the G1..G5 drafts searched with fixed strings for overlapping Olds (0; control: 47 `Old:` in G1).
- Commands:
  - python difflib character diff, HEAD checkout vs scratch, four parts -> 24 hunks, all mapped.
  - /tmp/claude-0/s/162320899550/scratchpad/t-9962JGZ-crit-kp.py: 32 phrases over the 24 live spec parts (`*spec*.md`, briefs and drafts excluded), scratch and HEAD. Output in brief: "host child's pid and process start time" 1 (part3b); "host child's pid + start time" 0; the A29 seven-kind list 1; the `cap_warning` list 2 (part3b, part4); "cuts per stage and cap, rung reached, raises" 1; "which layer should have caught a defect" 1; "project level word, absent" 1; "costs one optional word" 1; "writes `behaviour.json`" 1; "no rate value in any" 1; "counted `unknown`" 1; "counted as written" 2 (part3b); "audit 1.4" 1; "accepted: C3-1 K8" 1; "plan 1г p7" 1; "`measure/rates.yaml` is forge" 1; removed phrases 0: "C4-6 kinds and views", "AMENDMENT to C4-6", "`journal.py` (kinds)", "journal.py (C4-6)", "dashboard.py --story <id> --out", "(view, kind `no_move`)"; "frequent cuts of a stage" 2 (part3b). Control: the HEAD run shows every phrase at its old home with count 1.
  - `grep -n "^- amends:.*C4-6"` over the live parts -> part3b 229 (C4-13), 282 (C4-15), part10 182 (A35), part8 90 (A30). Control: `C4-1` in 11 files.
  - `refs.py check` on the copy -> `refs: green`.
