# Review: spec walk phase 1b draft -- knowledge and adoption (t-9596, critic, 08.12.2026)

Object: `forge/specs/20261208-spec-walk-p1b-knowledge-adoption-draft.md` (r0, 30912 bytes). Brief: plan v4, rulings А-Л and fork decisions 1-10. Tree: HEAD f2118ad. The dispatch named a9598ad; `git diff --stat a9598ad HEAD -- forge/specs factory` prints nothing, so the result is the same at both commits.

## Verdict lines

- p1b draft: blocker -- three blocking findings (F1 decision 9, F2 decision 1 and the stop seam, F3 a right taken from a found practice); failure_class: spec for F1, F2 (the draft was written before decisions 1 and 9), capability for F3.
- tests (C3-6 `test:` line): fit_with_fixes -- the rows cover the four properties, A10 and Л; the dropped `--value` battery leaves a door open (F8).
- one road: fit_with_fixes -- one writer, one selection function, X7 one row with A37 L9 citing it; the stop waiver has two forms across the drafts (F2).
- factory node (`project differs:` / `free agent:`): fit -- both present on C3-6 in the RULES form; the `asked_when` cell of `work_root` contradicts its own answer (F6).
- VARIETY: fit_with_fixes -- axis 13 holds (no file -> defaults, X7 met with zero entries); axis 9 is touched in a different way by p1c (F2).
- duplication and consistency: none found beyond F2 and F4. Grepped: `knowledge.py`, `about: knowledge:`, `stops_waived|waiv`, the X-row shape in the frame, A37 and p1a/p1c.
- code quality: n/a -- this is a spec draft with no code.
- class completeness: walked the key-table rows (reader, source, asked_when), the refusals in C3-6 (unknown key, `applies`, G6.P, person-only keys), the rights in the A10 edge (roots, outward, secrets, caps, language, work_root, who_answers) and the seams (stops, result places, C3-1/2/3 lines). Leftovers are F1-F10.
- probe: none -- a docs-only gate on a spec draft; no new behaviour in code.

## Findings

F1 (blocking; draft 2.3 key table and section 7 row "C3-6 absent keys"; C3-6). Fork decision 9 says result places (documents, evidence), stop waivers, the number of parallel groups and the test time are keys, because code reads them. The draft has only `stops_waived` and rules "evidence folder, report folder" as entries. The readers that would get no value: p1c frame 2a "Places ... (a code-read key, C3-6; fork Q3)", p1c C3-2 F17 `parallel_max`, p1c C32 `test_timeout_s`, and p1c record path "a result place the project named (C3-6)". Smallest fix: add rows `docs_place`, `evidence_place`, `parallel_max`, `test_timeout_s`, with defaults taken from the current cards (`<story>/docs/`, `<story>/evidence/`, the C3-2 value, 1800), `source_must_be: any` and readers taken from p1c. In section 7, change "evidence and report folder" to "keys (decision 9)". The Lead aligns the names with p1c.

F2 (blocking; draft 2.3 "`stops_waived` ... G6.P is never waivable -- `set` naming it is refused", section 5 C4-1/C4-3; C3-6). This breaks decision 1. G6.P is both the report approval and the outward stop (frame G6.P "before MR and any outward write"). A person's word waives it in a story with no outward write. The refusal also turns away a person's word. The seam is written differently in the two drafts:
- p1b: a key, `--source answer:<qid>` written by `ask.py`, a refusal on G6.P.
- p1c 2a: "knowledge, source = the person's verbatim words ... `ask.py` records those words as the answer `approved` with the knowledge entry id". p1c C9: "an entry naming the outward stop does not" skip.

Smallest fix in p1b: remove the refusal. `stops_waived` accepts any stop id. `run_stage.py` skips G6.P only when the story has no outward write (no `delivery` row needing X5). A question asked as critical is never skipped (decision 1). Keep `answer:<qid>` as the only source that counts (it is safer than p1c's verbatim words, which a performer can type). p1c's 2a and C9 text is then aligned to the key, by decision 9.

F3 (blocking, A10 edge; draft 2.3 row `stand`, `source_must_be: any`; C3-6). Draft 2.1 says "secrets ... stay the person's word". But `stand` carries A9 fields "address, account, secret names" (part 4-2, A9 `amends:`). With `any`, a `found:` document can name an address and a secret name, and `run_tests.py` and `stand.py` then use that secret against that address. A right is taken from a found text. Smallest fix: the `secret names` and `account` fields of `stand` are `source_must_be: person`. Address and commands stay `any`. Add the row to the A10 (3) amend in section 5.

F4 (fix before merge; 2.3 rows `accept_target`, `doc_language`; seam with p1a). Fork decision 3 removes `export_md.py`, yet the draft keeps it as a reader. The p1a seam reads: "C3-6 (`accept_target` readers lose `export_md.py`; `doc_language` read by the performer through `context.py`)", and p1a C3-7 lists the readers "`docs_build.py facts`, `exit_check.py` X5, `context.py`". Smallest fix: `accept_target` readers become `docs_build.py, exit_check.py, context.py`. `doc_language` readers become `context.py, ask.py`, plus `docs_build.py` only if p1a keeps a read there.

F5 (fix before merge; 2.1/2.3 `change_ref` kept; ruling Б and decision 9). There is no code reader in the spec. A8 Delivers takes `world.py hunks --story --base <ref>` as an argument and says "`change_ref` from the ticket or the person". A grep of the same shape finds readers for `mock_base` (predicate `mock_sourced`, A7) but none for `change_ref`. Decision 9's premise ("ссылка на изменение ... читает код") cannot be applied as written; this is a finding for the Architect. Smallest fix: a phase-2 amend line in section 5, "A8: `world.py hunks` takes `--base` by default from key `change_ref`", which makes the reader real.

F6 (fix before merge; 2.3 rows `work_root`, `who_answers`; 2.3 project differs). Both rows say `asked_when: never`, yet project differs says "a found folder is offered by one question" (decision 8). Smallest fix: `asked_when` for `work_root` becomes "a project folder found -> one question"; for `who_answers`, "a different answerer named -> one question".

F7 (fix before merge; 2.1 RECORD "scope unclear -> stored `story:<id>` and one question"; ruling В). As written, this also applies to found practices. That is a question where nothing contradicts testing logic, and it also runs against 2.3's own error direction (`applies` unclear -> `all`). Smallest fix: "a person's word of unclear scope -> `story:<id>` and one question; a found practice -> `project`".

F8 (fix before merge; 2.3 `test:` and `edges`; ruling Л). The old battery "on `--value`/`--source` (10 KB, newline, non-UTF-8, empty) | rule 11" is dropped. The new row "size and encoding kept byte-exact" covers entries only. A non-UTF-8 or 70 KB `set --value` on a key, or an empty `--value`, has no stated outcome. Smallest fix: an edge saying a key value over 65536 bytes or non-UTF-8 is kept as a `.bin` file the same way as entries, and an empty value -> refused "nothing to record". Keep the battery in the table row.

F9 (fix before merge; draft section 8 DoD and section 2.3 table vs Delivers). (a) Delivers names a `since` column and the DoD checks "each key row has ... `since`", but the table has no `since` column, so the applier's DoD fails on the draft's own text. Fix: add the column (value `1`). (b) The DoD sets "`owns:` the frame and part 3 only for the passages of section 2". Decision 7 has the same applier write the section 4 lines (X7, C3-1, C3-2, C3-3). Fix: owns adds the section 4 passages.

F10 (not blocking; section 5 A10 amend; adoption). A10 Delivers (2) reads "instructions come only from the stage page, the relaunch block and the person's answer rows", and adoption makes found entries instructions. The amend changes (1) and (3) but not (2). Fix: (2) adds "and knowledge entries, for how to work only". Also, for decision 10 the RULES line "Every field read has a producer" (section 1) should name the C0-4 preparation as the producer of comparison knowledge.

## Seam and class notes

- X7 (section 4): the shape matches frame 3 (six columns as X1-X6). It is met on zero entries and its door is the `not_applicable` row (AR-9 holds). A37 L9 writes outcomes `done | not_applicable | unavailable`; p1b adds `asked`, and A37 adopts it when reworked (one row, decision 7).
- C3-3: p1c removes `within_budget` and p1b adds `knowledge_outcome`. Both are additive to the closed list, with no conflict.
- Decisions followed: 2, 4, 5, 6 n/a; 3 broken (F4); 7 followed in section 4, DoD broken (F9b); 8 followed (`work_root`, `who_answers` person); 9 followed for linter, doc_language, marathon_minutes, perturbations -> entries (F3 recommendation), broken for result places, parallel groups and test time (F1); 1 broken (F2); 10 not named (F10).
- No refusal of an unknown key is left: the draft removes C3-6 K3 and the `test:` row, and A27's thin pass moves to K1-K7.

## Spot-checks

Old quotes, counted with `grep -cF` on HEAD:
- frame "- Key: `key`, `default`, `absent_means`, `asked_when`. Value:" 1
- frame "how results are accepted (target id, C3-7), doc language, `marathon_minutes`." 1
- frame "- axis 2: held by key|role -- surface kind;" 1
- frame `reason "no tool for this surface".` 1
- part 3 "- Delivers: `knowledge-keys.yaml` rows `key`, `default`," 1
- part 3 "battery on `--value`/`--source` (10 KB, newline, non-UTF-8, empty) | rule 11." 1

Controls of the same shape: "surface kind" 2, "amended by:" 7, "- Delivers:" 8. All six anchors are unique.

Kept keys, each row checked for a named code reader:
- work_root -- every tool (paths): yes.
- commands -- run_tests.py, evidence.py (C3-6 old row): yes.
- linter -- exit_check.py G4.4 (part 3 gate table, "G4.4 `n/a` without `linter`"): yes.
- repositories -- hooks, X5, world.py (C3-4 deps "C3-6 (`repositories`)"): yes.
- stand -- stand.py, run_tests.py (A9 Delivers): yes.
- raise_permission -- context.py (old row); run_stage.py is new, by C4-1: yes.
- who_answers -- ask.py, carried only by the C3-6 table itself (grep "who answers|who_answers" finds frame axis 9 and frame 2g only): weak, no finding.
- stops_waived -- run_stage.py via the C4-1 amend: yes.
- accept_target -- export_md.py stale (F4).
- doc_language -- seam (F4).
- marathon_minutes -- dashboard.py (frame 2f): yes.
- caps -- A1: yes.
- mock_base -- exit_check.py `mock_sourced` (A7): yes.
- change_ref -- none (F5).
- warn keys -- C4-1 warn line (A30 amends): yes.

t-9211 rows of these cards: 9 (frame 2g knowledge; frame 8/C3-6 work_root; C3-6 keys never, repositories, accept_target, closed list, absent keys; other way: commands, stand). Ruling rows in draft section 7: 10. All 9 are covered, and the extra row is frame 1 layout (A2). The ruling on the "absent keys" row is wrong for result places (F1).

Negatives, each with its control:
- "no unknown-key refusal elsewhere": `grep -i 'unknown key'` over 18 spec files finds only part 3 C3-6 K3 and its `test:` line, which are the lines the draft replaces. The hit itself is the control.
- "no `change_ref` reader": the same grep finds the readers of `mock_base`.
- "A37 has no X7 row": grep `| X[0-9]+ |` finds nothing in A37, and the same shape finds X1-X6 in the frame. A37 carries the requirement as L9.

## Trail

- Read: the draft in full; the plan v4 in full.
- Grep reads: frame lines for 2g, axis 1/2/9, gate table, G6.P; part 3 C3-6 in full and gate classes; part 4-2 A7, A8, A9, A10; parts 6, 8 key amends; part 7 thin pass; RULES Universality lines.
- Grep reads: t-9211 rows; p1a and p1c at the seams (stops, places, keys, predicates); A37 X row and L9.
- Commands: `git cat-file -t a9598ad` -> commit; `git diff --stat a9598ad HEAD -- forge/specs factory` -> empty; `wc -c` draft -> 30912; `git log --since=2026-12-02T12:00Z --numstat -- forge/specs/2026112*-spec*.md | wc -l` -> 0.
