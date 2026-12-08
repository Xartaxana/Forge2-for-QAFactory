# Review t-9622: spec walk drafts p2c and p2f at 0a0e410 (critic, 08.12.2026)

Object: `forge/specs/20261208-spec-walk-p2c-draft.md` (C4-5, C4-6, C4-7, L-15 cards C4-9, C4-10, C4-11) and `forge/specs/20261208-spec-walk-p2f-draft.md` (A36, A27). I checked them against the brief `20261208-spec-walk-p2-4-brief.md` (sections 1-4), the base worktree at cd2b6e0 and the sibling drafts at seams T1-T7.

## Verdict lines

- p2c: blocker -- 1 blocking finding (N1); failure_class: capability (the draft's own owns line and kinds file contradict its C3-1 passage). N2-N6 are fix before apply; N7-N9 do not block.
- p2f: fit_with_fixes -- it depends on N1: the conditional in A27-6 (p2f, A27-6). Its forks Q1-Q3 are agreed.
- Old quotes: fit -- p2c has 57 quotes (53 `Old:` plus 4 `line holding` anchors) and p2f has 52. Each occurs exactly once in its file at cd2b6e0. I counted every quote by script with `str.count` in the file of its section. The 5 L-15 span anchors (C4-9, C4-10, C4-11 headings, the `amends` and `owns` line starts) also occur once each (`grep -F -c`).
- headings: fit -- 0 headings start with a card id in either draft (`grep -n -E "^#+ +(C[0-9]|A[0-9]|B[0-9])"`).
- line-number references: fit -- `refs.py check` gives 0 findings in p2c or p2f. All 6 red findings are in p2e (not in scope).
- sizes: fit -- p2c 37989 and p2f 39211 bytes (`wc -c`).
- gate rows: fit -- neither draft adds a row. The frame holds 40 (`grep -c` of the gate-row pattern at base), and the `gate_rules` ceiling is 45 (`forge/budgets.json`). p2f's thin file gains X7, an existing frame row.
- light questions (plan section 1е): fit_with_fixes. Both drafts give `project differs:` and `free agent:` for all 8 cards. The third question is answered for every tool, except that C4-7 has no third-question line (N7). Forms are defaults, practice is adopted, and nothing in either draft fixes a template or a size ceiling.
- one road: fit_with_fixes -- project secret formats reach every reader through C4-11 `load`. N6: three readers named by the accepted C4-11 are not routed.
- VARIETY: fit_with_fixes -- an unread pattern row is refused with no named scope (N5).
- DUPLICATION AND CONSISTENCY: blocker -- N1 (two landing cards for one behaviour) and N2 (two writers for `left_incomplete`). Grepped: kind names over all 10 sibling drafts; `C4-11`, `C4-9` over p2a, p2b, p2e, p3a; Old strings of p2c over the sibling drafts.
- CODE QUALITY: none found: spec text only.
- tests: fit_with_fixes -- N4 (C4-5 K4 can only be met by a later card).
- seams T1-T7: T1 blocker (N1, N2); T2 n/a; T3 fit; T4 fit_with_fixes (N8); T5, T6 n/a; T7 fit.
- forks: p2c F1 agree (i), widened by N6; F2 (a) agree for `floor_unproven`, counter-proposal for `left_incomplete` (N2); F3 agree (a), see N9; F4 agree (a). p2f Q1 (a), Q2 (a), Q3 (a) agree. No owner fork is touched.
- class completeness: on the T1 axis I walked every kind (11) to its writer card and sibling draft. On the landing axis I walked every file in C4-9's owns against the cards p2c and p2a now write directly. On the readers axis I walked `factory_findings`, `host-probe.json` and the kinds file. On the `load` axis I walked every reader the accepted C4-11 names.
- probe: none -- spec-draft gate, no code, no runner with `--root`.

## Findings

**N1 (blocking).** C4-9 is written as the landing card for changes that p2c also writes into their target cards, and the kinds file has a reader built before its producer.
- p2c's C3-1 passage writes the typed fields into C3-1 itself, with `enum_from: factory/data/factory-problem-kinds.yaml` (phase 3).
- The same draft puts that file in C4-9's owns and in C4-9's section-4 row (phase 4).
- C4-9's owns still lists "as their revisions" `record-schema.yaml`, `docs_build.py`, `templates/test_report.md`, `journal.py`, `dashboard.*`, `conductor.md` and `run_stage.py`. p2c's own passages (C3-1, C3-5 PL9-PL11, C4-6) and p2a's C4-1 now write those changes into the cards' bodies.
- p2f A27-6 reads it a third way: the row is written "once C3-1's typed fields are in (the L-15 collector card)".

Failure scenario: in the thin pass, C3-1 is whole and C4-9 is not built. `run_stage.py start` meets the absent `factory-problem-kinds.yaml` and prints `not built: ... (C4-9)`. It then writes a `kind: not_built` row whose `enum_from` is that same missing file. By frame section 6 ("`rows.py` refuses the launch by name") the launch is refused, or at best the row is. This violates the Continuity line: a field is read before its producer exists.

Smallest fix:
- C3-1 owns the kinds file: the C3-1 passage, plus the frame section-4 C3-1 row written by p2c, which already writes section-4 rows. C4-9's row and owns drop the file.
- C4-9's revisions are narrowed to what no target card's text carries: the `floor_unproven` row in `run_stage.py`, and the test rows.
- p2f A27-6 says "through C3-1's typed fields (T1)".

**N2 (fix before apply).** `left_incomplete` has two writers.
- p2c names "the A35 mover that finds no round left" in its C3-1 passage, and F2 (a) recommends `run_stage.py`.
- p4 Q2 (a) recommends the `report` performer through `record.py` and says "p2c names the same writer". That claim does not reproduce.

`rows.py walk` W1 checks one writer per kind. Counter-proposal: p4 (a). The row's `what` must name the gap in story words, and only the performer knows that (P27). The write still goes through the record's single writer. The choice is the Lead's. Smallest fix: p2c's C3-1 entry and F2 name the Lead's pick in one clause.

**N3 (fix before apply).** The readers lists are incomplete.
- The C3-1 passage names only `dashboard.py` as reader. But PL9 c makes `docs_build.py facts` read `floor_unproven` rows for the Checked less item.
- In the same artifact, `host-probe.json` gains the reader `run_stage.py start` (C4-9 amends, C4-5 K4). No Readers line names it: at base no spec names any reader (`grep host-probe` over the spec parts finds only the producer, in part 3b).

Fix: add "`docs_build.py facts` (kind `floor_unproven`, Checked less)" to C3-1, and add `host-probe.json -- run_stage.py start` to C4-9's Readers.

**N4 (fix before apply).** C4-5 K4 now reads "one `factory_findings` row ... written by `run_stage.py start` (C4-9)". The Order line puts C4-9 after C4-5, so C4-5's DoD cannot meet K4 at C4-5's build. Fix: K4 keeps the UNPROVEN mark in `host-probe.json` (C4-5's own output), and the row moves to a C4-9 key. C4-9's `test_run_stage.py` row already exists.

**N5 (fix before apply).** The scope of the refusal for an unreadable project secret row is not named.
- p2c's C4-11 text says: "a project row kept as a `.bin` (S11) is not compiled and refused the same way". C4-5 F21 says: "a malformed project secret row -> C4-11's refusal".
- `load` fails closed, so `secrets.py` would refuse every gated write because of the encoding of one row of the person's content (brief rule 6, ruling Л). The C4-5 free-agent line says "inside the roots allows everything".

Fix: one clause. Either "the factory table and the other project rows keep gating, the unread row is a gap line plus the question, and outward exits are refused until it is fixed (Л)", or keep fail-closed with its error-direction reason in one line. The Lead's choice.

**N6 (fix before apply).** F1 is incomplete. The accepted C4-11 amends line routes `stand.py` (C4-4 with A9), A9 masking and A25 `evidence.py replay` through `load`. F1 (c) names only C4-4 deps. p2b, p2e and p3a each hold 0 hits of `C4-11` (positive control, same shape: p2a holds 17 hits of `C4-9`).

Separately, C4-5's new deps read `secret_patterns`, which has no C3-6 key row at base (0 hits in part 3; control: p2c holds 9). F1 (b) therefore has to land in the same apply as p2c.

Fix: F1 lists A9 (p2e) and A25 (p3a) with their K2 rows, and states "(b) with p2c's apply".

**N7.** C4-7 has no third-question line (dispatch edge). Add: "third question: none -- C4-7 owns no factory tool (a forge measuring run)."

**N8.** T4 is not cited for C4-9. Add one line in section 5: "T4: C4-9 delivers nothing outward. The person sends the archive herself (Q27), so there is no `delivery` row."

**N9.** F3 sets `publish_commands` to `source_must_be: any`, while F4 keeps `secret_patterns` as `person`. Both keys only add refusals. Fix: state the reason for the asymmetry in one line (F4 rests on the accepted 01.12 record), or align them.

## Seam and class notes

- T1: 10 of the 11 kinds have one writer, the same in p2c and the sibling drafts: `conductor_fallback` and `person_words` (p2a C4-1), `template_missing` (p2a C4-3, p2d A6-p4), `factory_cause_passed` (p3c P10), `unprotected` (p3c P20), `not_built` (p2f A27-6), and `pass_over_data_rule` (frame 2a `ask.py`, at base). `left_incomplete` is N2. `floor_unproven` is carried only by C4-9's amends: p2a's C4-1 has 0 hits. This is acceptable once N1 narrows C4-9 to exactly that line.
- p4 Q3 (rename the facts list "Factory findings") is overtaken by p2c PL9 b/c, which removes the list. The Lead closes Q3 as taken by p2c.
- Both p2c (B3) and p2f rule the t-9213 rows "A27 amends C4-5". The rulings agree. The rulings file (plan decision 6) takes p2f's.
- no_move: p2a's C4-1 line and p2c's C4-6 kind have the same fields (`stage`, `group`, `error`).
- Section 4: p2b edits the C4-8 row and p2c anchors on the C4-7 row. The two Olds do not overlap.

## Spot-checks

- F1 premise: `secret_patterns` gives 0 hits in parts 2, 3 and 3b at base, and `secret_rows` 0 in part 2. Control: 9 hits in p2c. The premise reproduces.
- B5 (PL21 dropped): the applied C3-5 has the performer write in `doc_language` (part 3 line "Language -> only the person's word"). This holds.
- `--about knowledge:<key>` is the applied C3-6 door (part 3), so p2c's C4-11 door reuses it.
- Key `caps` exists as an A1 amending row of C3-6 (part 3), so p2f A36-7 has its carrier.
- `knowledge_outcome` is the applied C3-3 predicate for X7 (part 3), as p2f A27-9 uses it.
- `export-bugs.md` stays a C3-5 default form (frame section 4, part 3), as p2f A27-10 uses it.
- Inventory rows: t-9212 holds C4-5 9, C4-6 4, C4-7 3, A36 6 rows, and t-9213 holds A27 15 rows (`grep -c` by card). Both ruling tables match these counts.
- p2f's DoD list of passages whose New keeps the Old (A36-9, A27-12, A27-32, A27-37, plus A27-3 by reference) matches my script's check.
- Base: cd2b6e0 is an ancestor of 0a0e410 (`git merge-base --is-ancestor`).

## Trail

- Read: the brief whole; both drafts whole; plan sections "Идея", "Что меняется", "Решила сама", "Развилки"; the accepted C4-11 body and C4-9 amends line (L-15 files); frame gate rows, section 6 data row and the 2a passes line; part 3 C3-1 Delivers, C3-3 predicates, C3-6 keys; part 3b C4-5 K4, test and edges; sibling lines p2a C4-1/C4-3, p2b section 4, p2d A6-p4/p7, p3c P10/P20, p4 P9/Q2/Q3; the model review's shape.
- Commands: `scratchpad/t-9622-1/olds.py p2c|p2f` (109 lines, every count 1); `grep -F -c` of the 5 span anchors (1 each); `grep -c` gate rows -> 40; `refs.py check` -> red, 6 findings, all p2e, 0 in p2c/p2f; kind-name grep over the 10 sibling drafts; `wc -c` (DoD run below).
