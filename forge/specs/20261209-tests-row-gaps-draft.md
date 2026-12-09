# Tests-row gaps draft: D1 at G4 and the stage-4 document's `delivery` leave (L-181JGZ, L-182JGZ) -- designer t-9839JGZ (09.12.2026), r3

## Head

- Lead rulings r1 (09.12.2026, the owner may cancel): F-1 (a), F-2 (a), F-3 (a).
- Lead rulings r2 (09.12.2026, the owner may cancel): findings 1-6 as ruled in the dispatch.
- Rulings r3 (Architect, L-188JGZ, 09.12.2026): N1, N2 as answered.
- Rulings r4 (Architect, L-190JGZ, 09.12.2026): N7, N8 as ruled.

## Revisions

r1, r2 (t-9843JGZ, t-9845JGZ): tables in git (dca5e434, 38b0e373).

## Revision r3 (re-review t-9847JGZ; L-190JGZ)

- N7 -> one group's list, K12 row -> TR28, TR7, s4, s6
- N8 -> `stage_groups`, K16 rows, C4-1 reads it -> TR27, TR22, TR32, s1, s3-s7
- N9 -> CLI head, `when: doc_presence`, K12 key -> TR30, TR8, TR9
- N10 -> test lines -> TR7, TR9, TR31, s6
- N11 -> pointer to D1 -> TR26

- designer: this file. manifest-skip: readers list -- none attached to the brief; own Grep over READER_ROOTS less RECORDS (section 7). manifest-skip: builder `test:` table -- spec passages; tests per passage in section 6.
- owns: this file. Apply: the Lead edits frame (2a, 2d, 3), part3 (C3-1, C3-2, C3-3, C3-5, C3-6, C3-7), part3b (C4-1, C4-2). Factory streams, each with owns: C3-1's (`record.py`, `record-schema.yaml`, `test_record.py`: TR27, TR31, TR10, TR22); C3-2's (`stages.yaml`, `context.py`, `test_rows.py`: TR1-TR7, TR25, TR28); C3-3's (`exit_check.py`, `test_exit_check.py`: TR8, TR9, TR21, TR26, TR30); C3-5's (`person-docs.yaml`, `docs_build.py` (facts `--group` through `record.group_checks`), `test_docs_build.py`: TR10-TR13); C3-6's (`knowledge-keys.yaml`, `test_knowledge.py`: TR24); C4-1's (`run_stage.py`, `test_run_stage.py`: TR19, TR20, TR23, TR32, C3-5 K11's run rows); C4-2's (`critic.py`, `test_critic.py`: TR15, TR16, TR29); C3-7, frame 2d: text only (TR14, TR17).
- Base and apply order: parts at HEAD; each Old found exactly once in its base (section 9). TR2 after TC-1a TA7 (base TA7's New); TR5 after TC-2 AC5; TR12 after TC-2 AC10 (base AC10's New, as the TC-2 file stands at this writing; the Lead re-checks at acceptance); TR15 before PATHRES-1 PR-P31 (N5: PR-P31's Old, a prefix of TR15's, stands once in TR15's New; reversed, TR15's Old is 0); TR29 after TC-1b J3; TR31 either order with TC-1a TA6; TR32 either order with TC-1a TA9.
- Fix the class: `plan` and `report` carry D1 already; the missing leave at `sources`, `plan`, `reds` (TR3-TR5); the G4 read (TR15), the due rule (TR10), the moves (TR19, TR20, TR23) are the same road's other ends; no new gate row; r2: D1's second text `doc_seen` (TR26), the join's word-holders `context.py`, J3 (TR28, TR29), `no_move` also in TR12.
- Size: estimate, not verified, about 42,000 B (line-length bins by Grep; no shell): over the cap; the Lead measures. Split if over: the group join (TR22, TR27-TR29, TR31, TR32; C3-1 K16, C3-2 K12, TR7's K12 clause) to a draft of its own, applied first (TR10, TR12 cite `record.group_checks`).

### facts: (claim | where read)

| # | claim | where read |
|---|---|---|
| f1 | D1 (quoted in TR21's Old): presence of each due document's `target: person` row and file; at G3, G4, G6 the sha against the critic's last round | frame 3 (Read) |
| f2 | `tests` exit / after_critic `G4.1-G4.4 / G4.5`, no D1; the other critic and stop rows list D1 | part3 C3-2 (Read) |
| f3 | only `report` has the `delivery` leave | part3 C3-2 (Read; r0 Grep, report row the control) |
| f4 | C3-2: the `exit` column is the one source of DUE (N1); C3-3 the same | part3 (Read) |
| f5 | A21: rules due in any column of a stage holding the page stand on it -> D1 on `tests` pages | part4-2 A21 (Grep) |
| f6 | C4-2: "at G3/G6 the document file at its `delivery` row's `path` and its facts" | part3b (Read) |
| f7 | `in_critic` / `at_stop` ask "document written"; no row takes "exit met, owed document unwritten" -> `no_move` | frame 2a (Read) |
| f8 | 2c ORDER at G3, G4, G6; "the person never sees a document the critic has not seen" | frame 2c (Read) |
| f10 | F2 (a): the manual-pass report with "bug or not" when cases failed, else with the test report | frame 7 (Read) |
| f11 | C3-5 `manual_pass_report` from checks (mode manual), results, evidence, runs; its `delivery` row by the performer; default `<id>.md`; facts `[--group <g>]` | part3 C3-5 (Read) |
| f12 | `tests` craft holds `manual-pass`; TA8: the automator walks the manual ones | part3; TC-1a TA8 (Read) |
| f13 | `bug_or_not` attaches `manual_pass_report` (G5.P, no critic); `test_report` links it | part3 C3-5 (Read) |
| f14 | C3-7 `md` writes `[cases, bugs, report]` | part3 (Read) |
| f15 | `person-docs.yaml` readers `docs_build.py`, `run_stage.py`, `knowledge.py` | part4-3 (Grep) |
| f16, f22, f23 | Old counts, apply order, key claims | moved to s9 (Measured, apply after) |
| f18 | `checks` carry no group (Row `group` from the launch; `plan` `grouped: no`); `check_group` "none -> one group", readers `context.py`, `run_stage.py` | frame 2a (Read) |
| f19 | TC-1b J3/J4 write the join in words | TC-1b (Read) |
| f20 | C4-1 `open`: facts "if the stage has a document", then `in_critic` | part3b (Read) |
| f21 | `accept_target`: default `md`, a target per result kind, readers `docs_build.py`, `exit_check.py`, `context.py`, `outward_write.py`; C3-2 K8 held by GK-P7 (unapplied) | part3 C3-6, C3-2; GK draft (Read) |

### Contradictions noticed in the brief

1. L-182JGZ asks to "check against C3-7 result kinds": the manual-pass report is a person document (frame 2d) on the `delivery` road `target: person` (C3-5 Where), no result kind (f14). Answered both ways: the leave (TR2); outward it rides the `report` item unless `accept_target` names its own destination (TR14, TR24).
2. The brief's sibling "D1 at the plan and report rows" holds already (f2); the sibling defect is the missing `delivery` leave at `sources`, `plan`, `reds` (f1, f3): TR3-TR5.
3. A21 reads an after_critic rule as due from its first stage on (f5), C3-3 by the `exit` column only (f4): TR1 is right under both; the real gap is that a `tests` group records no document for D1 (f3, f6, f7).
4. frame 2a `in_critic` asks "document written" while a `tests` group had none, and has no move for an owed document unwritten (f7): frame 2a is edited here (TR19, TR20; TQ-1, which held it, is superseded, Lead ruling r2).

## 1. Settling L-181JGZ, the subject, the walk

- WHICH TEXT IS RIGHT: frame D1 (G3, G4, G6) is right; the C3-2 `tests` row is fixed. The `manual_pass_report` is written at `tests` by the group's performer (f11, f12) and reaches the person at G5.P beside the `bug_or_not` body (f13), a stop with no critic; unread at G4, the person would see a document no critic read, against frame 2c (f8). Option (b) is F-1.
- THE ROAD (L-182JGZ): the group's `tests` performer writes the report and its `delivery` row `target: person` (TR2); `required` owes it to a group the join gives a manual check (TR10, TR22); unwritten at exit -> `refused`, D1 presence (TR19, TR23); facts `--group`; the G4 critic reads it (TR15); after_critic D1, scoped to the group (TR1, TR21); the person at G5.P or G6.P (F2 (a), TR17); outward inside the `report` item or as its own item by `accept_target` (TR14, TR24, TR25).
- PRODUCERS: the row <- the group's performer via `record.py add` (TR11); `doc_sha256` <- `critic.py` (N6); `when`, `required` <- C3-5's stream; `record.group_checks`, `record.stage_groups` <- C3-1's; the doc-id default <- C3-6's; its print <- `context.py` (C3-2). Readers: `exit_check.py` (C3-3), `run_stage.py` (C4-1), `docs_build.py` (C3-5), `context.py`.
- Invariants touched, each with its DoD check:
  - frame 2c ORDER (the person never sees a document the critic has not seen; P27): G4 reads the group's report, D1 compares. Check: C3-3 K12 (TR8); C4-2 K5 at G4 (TR16).
  - frame 2a stage states (every state has a move; no data-lacking state for an ordinary case): owed and unwritten -> `refused` with a door, never `no_move` as a state the data lacks (a repeated refusal as C4-1 K2). Check: C3-5 K11 rows run at C4-1.
  - P13, AR-9 (a person's word passes any gate except D1, whose door is the critic's read): D1 at G4 has the same door; the presence door is "write it and record its row". Check: C3-3 K12; `passes` stands in TR1-TR25 only as "no `passes`".
  - AR-22 (W1 walks leaves and field readers): `delivery` at four stages has reader tools; `check_group` gains readers (TR22). Check: C3-2 K1, K10; C3-1 W1 over `record-schema.yaml`.
  - AR-23, RULES Continuity (every required list declares its empty outcome): the report not owed without a manual check of the group, declared once in `required`. Check: C3-5 K11; C3-3 K12 "owes none".
  - RULES Refusals and doors (no artifact nothing can produce): owed only when the group walked manual checks. Check: C3-3 K12.
  - RULES One action (one artifact, one writer): one file per group; `reds` never writes it. Check: C3-5 K11 two groups.
  - AR one form per meaning, P31: one join (`record.group_checks`) and one group set (`record.stage_groups`), the one group alike, one meaning of the `delivery` leave, one carrier of the outward destination (`accept_target`). Check: C3-1 K16, C3-2 K12 (one join); C3-2 K10, K11.
  - AR-10: D1 already on the `tests` pages (f5). Check: C2-1 K4 regenerated How checked equals.
  - Per-group scope (frame 2c): TR21. Check: C3-3 K12 CHK-5 row.
  - AR-27 (nothing shown delivered that is not): no dead link outward (TR14). Check: judgment at G6.C.
- Variety walk (frame section 1): axis 6 -- place `docs_place`; outward `accept_target` for doc id `manual_pass_report` (her word, or the project's way found), default `report` (inside the `report` item); unknown -> default. Axis 9 -- unchanged (F2 (a)); a waived G5.P keeps it critic-seen. Axis 10 -- unchanged: `doc_language`. Axis 11 -- one file per group, a check's group by the join; unknown -> one group, `<id>.md`. Axes 1-5, 7, 8, 12, 13: none -- nothing there changes.
- Checks added or altered (owner; class): D1 at the `tests` after_critic per group (data, `exit_check.py`; presence, xref); D1 presence at an exit, due document unwritten (data, `run_stage.py` via C3-3's predicate; presence); due through the join (data; xref); the G4 read (judgment: the critic, P27); Checked by hand opening at the destination (judgment: the report performer, accepted at G6.C); the doc-id destination printed (data, `context.py`; presence); K10 pin (data; shape).
- Direction of error (D1 now gates `tests` group exits; `run_stage.py` refuses where it went `no_move`): toward a debt with its door, never `met` on a file not hashed at the check, never "not owed" for a group the join gives a manual check. Adversarial inputs: stored `sha256` equal to the round, file changed -> debt; another group's row -> its own still owed; CHK-5 with `check_group: B` and no row `group` -> owed by B; every expectation labelled, a manual check under no live expectation -> a `None` group owes it; a check revised `manual` -> `auto` after the file -> still owed (its live row); an outward `target` on the row -> no `target: person` row: debt; file deleted after G4 -> debt; an owed report written after the rounds were spent, no G4 round row -> debt; a performer-written round row -> refused (N6); a scalar `accept_target` naming a tracker -> the report stays inside the `report` item.
- project differs / free agent (factory/RULES.md, Universality), per card:
  - C3-2: leave, after_critic cell -> n/a -- package-internal (P31); the doc-id print -> her word or the project's way, else `report`.
  - C3-3: D1 at G4 -> n/a -- package-internal; reads the file in the form and place the project's way gave.
  - C3-5: form -> her word, else the project's manual-run or test-run report form found, else the default; place -> `docs_place`; name -> the form's style, default `<id>-<group>.md` (no label `<id>.md`); a project report form holding manual results -> Checked by hand carries them, the `tests` document still written for G4 and G5.P; length, language -> unchanged; `when`, `required` -> n/a -- package-internal.
  - C3-6, C3-7: manual-run reports kept at the project's own destination (a wiki page, a test-management run) -> `accept_target` for the doc id, her word or `found:<how>`, its own item (X5 when outward); none -> inside the report.
  - C3-1 (`record.group_checks`), C4-1, C4-2: n/a -- package-internal.
  - free agent (once): no -- a free agent walking manual cases writes what it did and hands it over; this node adds a critic read before the person sees it and D1's check that the file shown is the file read, imposing no form, size or place.
- RULES headings walked: Refusals and doors, One action, Continuity, Universality -- above; Contracts -- the row via `record.py add`; Identity -- `doc` ids from `person-docs.yaml`; Delivery and reporting -- no dead link, every destination a default; Text shown to a person, Measurement, Writing factory code -- none; Changing the factory -- this walk.

## 2. Passages

**TR1** part3, C3-2 stage table, row `tests`, exit / after_critic cell (disjoint from TA7: TA7's Old ends at the craft cell's closing bar, this Old starts after it). Old: «G4.1-G4.4 / G4.5 | craft | none | yes, 2 |» New: «G4.1-G4.4 / G4.5, D1 | craft | none | yes, 2 |»

**TR2** part3, C3-2 stage table, row `tests`, leaves (applies after TC-1a TA7: this Old is text of TA7's New and stands nowhere before it). Old: «evidence, exits / reds, findings, assumptions, questions | test-case,» New: «evidence, exits / delivery, reds, findings, assumptions, questions | test-case,» (if TA7 is dropped: Old «evidence, exits / reds, findings, assumptions, questions | test-code,», New the same with `test-code,`)

**TR3** part3, C3-2 stage table, row `sources`, leaves. Old: «exits / findings, assumptions, unknowns | requirements, questions |» New: «exits / delivery, findings, assumptions, unknowns | requirements, questions |»

**TR4** part3, C3-2 stage table, row `plan`, leaves. Old: «expectations, checks, exits / requirements (new ones),» New: «expectations, checks, exits / delivery, requirements (new ones),»

**TR5** part3, C3-2 stage table, row `reds`, leaves (applies after TC-2 AC5: AC5's Old is the row's first four cells and holds this Old; after AC5 the cell reads «exits / runs, findings, cases» and this Old stands once). Old: «reds, bugs, exits / runs, findings» New: «reds, bugs, exits / delivery, runs, findings»

**TR6** part3, C3-2 Delivers, the `exit`-column bullet. Old: «D2 only at `sources`; stage-4 rules over the exiting group's rows.» New: «D2 only at `sources`; stage-4 rules over the exiting group's rows. The optional `delivery` leave of `sources`, `plan`, `tests` and `reds` is the `delivery` row `target: person` of the document or form the stage writes (C3-5 Where; at `report` the leave also holds the result items, C3-7); at `tests` it is the group's `manual_pass_report`, owed as C3-5's `required` says, read by the G4 critic (C4-2) and checked by the after_critic D1 as at G3 and G6 (frame 3 D1; L-181JGZ, L-182JGZ). K10 the shipped rows hold `delivery` among the optional leaves of `sources`, `plan`, `tests`, `reds` and D1 in the after_critic cell of every row whose `critic` is not `none`; W1 green with them.»

**TR7** part3, C3-2 test (disjoint from GK-P8, whose Old ends at «| X7, S7;» before this text). Old: «C3-7 rows | C3-7;» New: «C3-7 rows | C3-7; shipped `delivery` leaves and after_critic D1 (K10); the `report` context's `manual_pass_report` destination {set, unset, scalar only} (K11); the `tests` check list {`--group B` lists CHK-5, A's not; no `--group` lists CHK-7, not CHK-5; `grouped: no` none} (K12) | L-181JGZ, L-182JGZ;»

**TR8** part3, C3-3 keys K12. Old: «K12 `doc_seen`: a document changed after the critic's last read -> D1 debt;» New: «K12 `doc_seen`: a document changed after the critic's last read -> D1 debt; at a `tests` group's after_critic (scope: frame 3 D1): its `manual_pass_report` as the G4 round read it -> met, changed after that round -> D1 debt (door: a fix round, no `passes`), owed (C3-5 `required`) with no `delivery` row or no file -> D1 debt; CHK-5 `mode: manual` written at `plan`, its requirement's live expectation `check_group: B`, no row -> debt at B's exit, none at A's; a group with no manual check and no such row owes none; A's exit sees nothing of B's file; the `test_plan` changed after its G3 round -> debt at a group's exit, owed by `plan` (a shortfall); `understanding` (its `when` stage `sources` has no critic) -> presence only; an owed report with no G4 round row (written after the rounds were spent) -> D1 debt, never met on presence, on the road of a document changed after the last round (C4-1 `open` After_critic unmet: the critic re-reads it as a fix round; A13); at `report`, a `manual_pass_report` changed after its G4 round -> D1 debt owed by `tests` (the row's own stage, N1), a shortfall; `--doc-presence` runs no G4.5: due and unwritten -> D1 presence debt, `when: doc_presence`, exit 1; written -> met;»

**TR9** part3, C3-3 test. Old: «G4.5 after critic | 2c ORDER;» New: «G4.5 after critic | 2c ORDER; D1 at `tests` per group {as read at G4, changed after it, owed and absent, owed with no G4 round row, not owed, two groups, CHK-5 `check_group: B` (debt at B, none at A), `test_plan` changed after G3, `understanding` presence only} and at `report` over a G4-read file; `--doc-presence` {due, unwritten -> debt, `when: doc_presence`; written -> met; no G4.5} (K12) | frame 3 D1, L-181JGZ;»

**TR10** part3, C3-5 Delivers, `person-docs.yaml`. Old: «`person-docs.yaml` (frame 2d fields) and `factory/templates/`» New: «`person-docs.yaml` (frame 2d fields; `when`: the stage whose exit first owes the document -- `understanding` `sources`, `test_plan` `plan`, `manual_pass_report` `tests`, `test_report` `report`; `required`: `always`, but `manual_pass_report` `if_manual`: owed by a `tests` group with a manual check of the group -- a live `checks` row `mode: manual` that `record.group_checks` (C3-1: the frame 2a `check_group` join through the requirement's live expectation; none -> the one group) gives that group -- or with a live `delivery` row `doc: manual_pass_report` of that group; else not owed and nothing stands for it (its null outcome, declared here); a document is due from its `when` stage on (N1); "due" is what frame 2a `in_critic`, `at_stop` and frame 3 D1 read; readers `exit_check.py` D1, `run_stage.py`, `docs_build.py`, `knowledge.py` (`sets_keys`, unchanged); L-181JGZ, L-182JGZ) and `factory/templates/`»

**TR11** part3, C3-5 Where, file name (the path-resolver node may edit «relative to the project root (AR-4)» after this Old: disjoint). Old: «file name in the form's style, default `<id>.md`» New: «file name in the form's style, default `<id>.md`, at a grouped stage `<id>-<group>.md` (no group label -> `<id>.md`; one file per group, written by that group's performer, its own `delivery` row)»

**TR12** part3, C3-5 keys, after TC-2 AC10's K10 (applies after TC-2 AC10; base: AC10's New, this Old its last clause, the tail of its K10 sentence). Old: «the `test_report` default form holds the analyst cases item, no row id (K3; W-416JGZ).» New: «the `test_report` default form holds the analyst cases item, no row id (K3; W-416JGZ). K11 `person-docs.yaml`: `manual_pass_report` `when: tests`, `required: if_manual`; CHK-5 `mode: manual` written at `plan`, its expectation `check_group: B` -> owed by B, not by A; a group with no manual check and no such row owes nothing and moves `in_critic` with no document; exit met with the owed report unwritten -> `refused` with the D1 presence debt, never `no_move` as a state the data lacks (both run at C4-1, `test_run_stage.py`); two groups -> two files `manual_pass_report-<group>.md`, two `delivery` rows, facts `--group` each listing only its group's manual checks (`record.group_checks`); no group label -> `manual_pass_report.md`.»

**TR13** part3, C3-5 test (disjoint from TC-2 AC11, whose Old «many-to-many traceability | plan 1в;» stands later in the line). Old: «lists whole at 300 rows | W-353;» New: «lists whole at 300 rows | W-353; `manual_pass_report` owed per group by a manual check of the group or its live row, facts per group (K11) | L-181JGZ, L-182JGZ;»

**TR14** part3, C3-7 Delivers (disjoint from TC-1a2 TA20 and TC-2 AC13, which edit earlier text of the bullet). Old: «a `delivery` row naming a target with no row counts as outward.» New: «a `delivery` row naming a target with no row counts as outward. A person document (frame 2d, C3-5) is no result kind of this file: its `delivery` row is `target: person`, written by the stage that writes it (C3-2 `delivery` leave); the `manual_pass_report` reaches the person beside the `bug_or_not` body at G5.P when a manual case failed, else through the `test_report`'s Checked by hand (F2 (a)); outward its destination is key `accept_target` for the doc id `manual_pass_report`, beside the result kinds (C3-6; default `report`; the scalar is no default of it): `report` -> inside the `report` item, the report performer writing Checked by hand so that it opens at the report's destination -- a link that resolves there, or the pass in the report's own text in the form taken, never a dead link (AR-27; judged at G6.C); a target set there (her word, or the project's way found) -> its own item of that delivery (`doc` kept, its own `delivery` row, X5 when outward), by the same contract; `context.py` prints it to the `report` performer (C3-2 K11; L-182JGZ).»

**TR15** part3b, C4-2 Delivers (disjoint from TC-1b J3, whose Old ends at «late rows by name», kept at its New's tail, before this text). Old: «at G3/G6 the document file at its `delivery` row's `path` and its facts (`docs_build.py facts`, C3-5; N4)» New: «at G3/G6 the document file at its `delivery` row's `path` and its facts (`docs_build.py facts`, C3-5; N4), at G4 the same for the group's `manual_pass_report` when C3-5's `required` owes it (facts `--group`; L-182JGZ)»

**TR16** part3b, C4-2 test. Old: «`doc_sha256` per read,» New: «`doc_sha256` per read (at G4 the group's `manual_pass_report` when owed, none read for a group with no manual check),»

**TR17** frame, 2d. Old: «(which document at which stop is fixed by the stage rows; the form is not)» New: «(which document at which stop is fixed by the stage rows -- the `manual_pass_report`, written at `tests` per group (C3-5 `when`), by F2 (a): beside the `bug_or_not` body at G5.P when a manual case failed, else through the `test_report` at G6.P; the form is not)»

**TR19** frame, 2a stage states, row `in_critic`, When cell. Old: «| `in_critic` | `exit` rules met, document written, facts given, stage has a critic |» New: «| `in_critic` | `exit` rules met, the stage's due document written (due as C3-5 `required` says, at `tests` per group; none due -> met: no facts, the critic reads the rows) and its facts given, stage has a critic; `exit` rules met and a due document unwritten -> `refused`, debt D1 presence (frame 3), door: write it and record its `delivery` row (never `passes`), never `no_move` as a state the data lacks (a repeated refusal as C4-1 K2) |»

**TR20** frame, 2a stage states, row `at_stop`, When cell. Old: «| `at_stop` | rules met (D1 incl.), document written, stage has a stop |» New: «| `at_stop` | rules met (D1 incl.), the stage's due document written (as `in_critic`; none due -> met), stage has a stop; a due document unwritten is D1's presence debt -> `refused`, door as `in_critic` |»

**TR21** frame, 3, row D1. Old: «at G3, G4, G6 also the sha256 of the file at the check equals the `doc_sha256` of the critic's last round on that document» New: «at G3, G4, G6 also, for each due document whose `when` stage has a critic (C3-5 `when`; C3-2 `critic` not `none`), the sha256 of the file at the check equals the `doc_sha256` of the critic's last round on that document, no such round row -> debt, never presence alone; a document whose `when` stage has no critic (`understanding`): presence only; due as C3-5 `required` says; at a `tests` group exit it sees the group's `manual_pass_report` row (by `group`) and the ungrouped documents whole»

**TR22** frame, 2a, expectation `check_group` readers. Old: «F42; readers `context.py`, `run_stage.py`)» New: «F42; readers `context.py`, `run_stage.py`, `exit_check.py` D1, `docs_build.py` facts `--group`, `critic.py` G4 checklist; the group of a check is read through one function, `record.group_checks(story, group)`, the stage-4 groups through one, `record.stage_groups(story)` (C3-1))»

**TR23** part3b, C4-1 Move per state, `open`. Old: «met -> `docs_build.py facts` if the stage has a document (written by the performer before its exit rules ended; frame 2c ORDER), then `in_critic`» New: «met -> `docs_build.py facts` if the stage has a due document (C3-5 `required`; written by the performer before its exit rules ended; frame 2c ORDER), then `in_critic`; a due document unwritten -> `refused` with the D1 presence debt that `exit_check.py --doc-presence` prints (C3-3 `doc_seen`; frame 2a `in_critic`), never `no_move` as a state the data lacks (a repeated refusal as C4-1 K2); none due -> `in_critic` with no document»

**TR24** part3, C3-6 keys table, row `accept_target` (cells 1-4). Old: «| accept_target | `md` | `md` + preview | phase 4 bundles Markdown; phase 7 a target per result kind, the scalar read as the default |» New: «| accept_target | `md`; doc id `manual_pass_report` (C3-5): `report`, inside the `report` item (C3-7) | `md` + preview; `manual_pass_report` inside the `report` item | phase 4 bundles Markdown; phase 7 a target per result kind and for the doc id `manual_pass_report` beside them, the scalar read as the default of the result kinds only |»

**TR25** part3, C3-2 Delivers, `context.py` (disjoint from GK-P7, whose Old is K8 in the keys line). Old: «the destination (keys `docs_place`, `evidence_place`, `accept_target`; S7)» New: «the destination (keys `docs_place`, `evidence_place`, `accept_target`; S7), and to the `report` performer the `manual_pass_report` destination (`accept_target` for that doc id, default `report`: inside the `report` item; C3-7); K11 a `report` context with that entry set to a target prints the target, unset prints `report`, a scalar `accept_target` alone leaves it `report`»

**TR26** part3 (base HEAD), C3-3 predicates (SF7's Old a prefix: either order). Old: «`doc_seen` (frame 3 D1, one text: the sha256 of the file at the check equals the `doc_sha256` of the critic's last round on that document; D1, G6.1; S4, S5)» New: «`doc_seen` (frame 3 D1, one text: D1's own there, never restated here; D1, G6.1; S4, S5; `--doc-presence` runs D1's presence half alone (CLI head; `run_stage.py` at `open`, C4-1))»

**TR27** part3 (base HEAD), C3-1 Delivers, after Library `permitted` (the keys' tail is TA5's Old). Old: «a `delivery` row's `permission`; a write made under a row revoked later keeps it (C4-3).» New: «a `delivery` row's `permission`; a write made under a row revoked later keeps it (C4-3). Library `group_checks(story, group)`: the one join of a check to its stage-4 group (frame 2a `check_group`, F42): the live `checks` rows whose requirement's live expectation has `check_group` equal to `group`, in record order; `group` `None` (the one group) -> those whose expectation has no `check_group` or that have no live expectation; a label no expectation carries -> an empty list, never an error (nothing of that group: no `manual_pass_report` owed, C3-5); never reads row `group` (N1); callers at a label `g` (`--group g`) and at `None` (no `--group`) alike: `context.py`, `exit_check.py` D1, `docs_build.py facts`, `critic.py` G4, `run_stage.py` `open`; `stage_groups` at `None`; a label no expectation carries (`explore`) is passed by none (`context.py` lists only at a `grouped: yes` stage, `run_stage.py` launches only `stage_groups` entries). Library `stage_groups(story)`: the one carrier of the stage-4 group set: each `check_group` label of a live expectation, in record order, then `None` when `group_checks(story, None)` is not empty; no label -> `[None]`; caller `run_stage.py` (C4-1 `waiting`); none derives a group or the set itself (L-182JGZ, L-190JGZ). K16 CHK-5 under `check_group: B` -> in B's list, not A's; unlabelled -> in `None`'s; its expectation revised to `A` -> in A's; an unknown label -> empty; `stage_groups`: labels A, B, CHK-7 unlabelled -> `[A, B, None]`; all labelled -> `[A, B]`; a check under no live expectation -> `None` kept; no label -> `[None]`.»

**TR28** part3 (base HEAD), C3-2 Delivers, `context.py` (PR-P25's Old ends before it, TR25's after). Old: «the stage row; its craft pages whole;» New: «the stage row; at a `grouped: yes` stage (`tests`) the group's check list, the live `checks` rows of `record.group_checks(story, g)` with `--group <g>`, of `record.group_checks(story, None)` with none, in order (C3-1; no join of its own); a `grouped: no` stage prints no list (`--group explore` at `product`); K12 CHK-5 under `check_group: B`, CHK-7 unlabelled: `--group B` lists CHK-5, `--group A` does not, no `--group` lists CHK-7, not CHK-5; `product` no list; its craft pages whole;»

**TR29** part3b, C4-2 Delivers (after TC-1b J3; base J3's New, once there). Old: «names the group in `check_group` (none -> the one group, frame 2a)» New: «names the group in `check_group` (through `record.group_checks`, C3-1; none -> the one group, frame 2a)»

**TR30** part3 (base HEAD), C3-3 Delivers, the CLI head (same line as TR26, an earlier span). Old: «`exit_check.py --story --stage [--group] --when exit|after_critic`; predicates» New: «`exit_check.py --story --stage [--group] --when exit|after_critic | --doc-presence` (`--doc-presence` in place of `--when`: D1's presence half alone, no other rule, the one output with `when: doc_presence`; caller `run_stage.py` `open`, C4-1; K12); predicates»

**TR31** part3 (base HEAD), C3-1 test (disjoint from TC-1a TA6, whose Old ends at «the artifact no-op;» before this text). Old: «battery (empty, 500/501 rows» New: «`group_checks` and `stage_groups` (K16) | frame 2a F42, L-182JGZ, L-190JGZ; battery (empty, 500/501 rows»

**TR32** part3b (base HEAD), C4-1 Move per state, `waiting` (TC-1a TA9's Old ends with this Old and its New keeps it: either order). Old: «(C3-6; the stage row's value is its default; S2, ruling К).» New: «(C3-6; the stage row's value is its default; S2, ruling К). A `grouped: yes` stage launches one group per entry of `record.stage_groups(story)` (C3-1), `None` with no `--group`; no set derived here (L-190JGZ).»

## 3. Keys

New: C3-1 K16 (TR27; test line TR31; K15 is TC-1a's), C3-2 K10 (TR6), C3-2 K11 (TR25), C3-2 K12 (TR28; test line TR7), C3-5 K11 (TR12; K10 is TC-2's). Extended: C3-3 K12 (TR8, `--doc-presence`; test line TR9). C4-2 K5 unchanged (one round row per document read, now also at G4). No key removed; TR18 removed, its id not reused.

## 4. Edges (invariant in brackets)

- a `tests` group with no manual check of its own -> no report owed, no row, the G4 critic reads no document, `in_critic` with none, D1 owes nothing [RULES: no artifact nothing can produce; `required` null outcome].
- exit met, owed report unwritten -> `refused`, D1 presence debt (`--doc-presence`, no G4.5), door: write it and record its row; `no_move` only as C4-1 K2 [frame 2a: every state has a move].
- `group_checks` of a label no expectation carries -> empty: no report owed [AR-23]; a check with no live expectation -> the one group, never dropped [frame 2a].
- B and the one group in parallel, CHK-5 under B, CHK-7 unlabelled -> the one group lists CHK-7 only; CHK-5 one `cases` writer [one writer; P31].
- every expectation labelled, a check under no live expectation -> a `None` group launched, owes it; no label -> `[None]` [frame 2a].
- a `grouped: no` stage (`--group explore` at `product`) -> no list [N7].
- after_critic, the report or its row missing -> D1 debt, no `passes` [P13 exception D1; frame 2c].
- CHK-5 manual written at `plan`, `check_group: B` -> owed by B, none at A [the join; frame 2c SCOPE].
- an expectation with no `check_group` -> its check belongs to the one group [frame 2a: none -> one group].
- the report edited after the G4 round, or first written after the rounds were spent (no G4 round row; N1) -> D1 unmet, never met on presence, a fix round, the critic re-reads; rounds spent -> the re-read still runs, findings to the report; never exits on an unread file [frame 2c, F8].
- two groups -> two files `manual_pass_report-<group>.md`, two rows; each group's D1 sees its own [one writer; per-group scope].
- no group label -> one file `manual_pass_report.md` [axis 11: unknown -> one group].
- every manual pass blocked (stand unavailable) -> the report still owed: counts, each case's reason, "executed by agent, no evidence: why" [AR-27; P26].
- `mode: person` checks only -> no manual pass, no report; Left to you [P21].
- a `tests` relaunch revising manual results -> report, row, facts revised, G4 re-reads [frame 2c ORDER].
- a manual fail at `reds` -> the `bug_or_not` body attaches the report as G4 read it; `reds` never edits it [one writer; F-3].
- at `report`, a `manual_pass_report` changed after its G4 round -> D1 debt owed by `tests`, a shortfall, G4 re-reads [N1 debtor].
- at a group exit, a `test_plan` changed after its G3 round -> D1 debt owed by `plan`, a shortfall; `understanding` presence only [TR21 scope; N1].
- a project form for manual-run reports found -> followed, recorded in `form`; her word over it [Universality].
- a destination where a link cannot open (a tracker comment, a page outside the roots) -> the pass in the report's own text [AR-27].
- `accept_target` for the doc id set to an outward target -> its own item, X5; to `md:<path>` -> its own item there, a project place by A2; in `comparison|night` none outward, named in the report [X5; P8].
- a scalar `accept_target` (one target for all result kinds) -> the report still inside the `report` item [the scalar is no default of the doc id].
- direct `tests` entry with supplied manual cases -> the same road [P31].
- a waived G5.P -> the report still critic-seen (G4), reaches her through the report [frame 2c].

## 5. Small choices closed

- `delivery` an OPTIONAL leave on all four rows: D1 is the one presence check; a required leave would add an X1 debt with a `passes` door D1 refuses.
- `delivery` first among the optional leaves, so a parallel append keeps these Olds.
- After_critic order at `tests`: `G4.5, D1` (G4.5 may relaunch the critic; D1 reads the final round).
- `required` values `always`, `if_manual`; owed also with a live row for it (errs toward checking a written file).
- The join: `record.group_checks(story, group)` (C3-1 Library, TR27); `None` names the one group; K16 in the Library bullet (the keys' tail is TA5's Old).
- `run_stage.py` takes the presence debt from `exit_check.py --doc-presence` (a flag: C4-1 calls the CLI already), no check of its own; `when: doc_presence`.
- Name `stage_groups`; no label -> `[None]` even with an empty list (frame 2a: a `tests` stage always has a group; G3.1 owes the checks).
- "Grouped" read from the stage row's `grouped` column, never the stage's name.
- The doc-id default is the value `report`, so `context.py` prints a value.
- C3-2 K10, K11 stand in Delivers bullets: K8's line is held by GK-P7.
- Default per-group name `<id>-<group>.md`; "Checked by hand (link to manual_pass_report)" reads as one link per group's file: no edit.

## 6. Tests per passage (strongest first)

Rows stand in the keys and card test lines (s3); here the file and order only.
- TR8, TR9, TR21, TR26, TR30 -> `f/tests/test_exit_check.py` C3-3 K12 rows (TR8) | frame 3 D1, 2c, N1.
- TR28, TR7 -> `f/tests/test_rows.py` C3-2 K12 (TR28) | F42.
- TR27, TR31, TR10, TR22 -> `f/tests/test_record.py` C3-1 K16 (TR27) | frame 2a F42.
- TR19, TR20, TR23, TR32, TR12 -> `f/tests/test_run_stage.py` {exit met, owed report unwritten -> `refused`, D1 presence debt, `no_move` only at K2's third refusal; no manual check -> `in_critic`, no document; one launch per `stage_groups` entry, `None` with no `--group`} | frame 2a.
- TR15, TR16 -> `f/tests/test_critic.py` (TR16) | frame 2c; TR29 -> TC-1b J5's G4-context row, unchanged.
- TR10-TR13 -> `f/tests/test_docs_build.py` C3-5 K11 (TR12) | L-182JGZ.
- TR24, TR25, TR14 -> `f/tests/test_rows.py` C3-2 K11 (TR25); `f/tests/test_knowledge.py` K1 absent file -> the doc-id default `report` printed | L-182JGZ.
- TR1-TR7 -> `f/tests/test_rows.py` C3-2 K10, W1 green -- the weakest (a receipt of the data): cut first if over budget | AR-22.
- TR17 -> none: contract text; witness the G6.C judgment and the phase-5 manual walk.

## 7. Readers of every touched file

- Spec texts: r0 Grep `(?i)spec-part3|C3-2|C3-5|C3-7|C4-2` over the repo less `forge/specs/`, `logs/`, `forge/owner-words.yaml`, `forge/worklist.yaml`, `measure/seeded/`, `measure/runs/` (the RECORDS filters): `forge/board/plan.json`, `forge/mechanisms.json`, `forge/refs.json`, `forge/ci-jobs.json`, `README.md`: unchanged.
- `stages.yaml` (C3-2): `rows.py` (W1 sees four more leaves), `run_stage.py`, `context.py`, `exit_check.py` (C3-3 stream), `pages_check.py --write-how-checked` (D1 already on `tests` pages): unchanged code but as named.
- `person-docs.yaml` (C3-5): `docs_build.py` (facts `--group` through `record.group_checks`: changes in C3-5's stream), `run_stage.py` (due document: changes in C4-1's stream), `knowledge.py` (`sets_keys`: unchanged), `exit_check.py` (new reader: C3-3's stream).
- `record.py` (C3-1): new `group_checks`, `stage_groups` (TR27; callers per argument value there), each caller changing in its card's stream (TR28, TR29, TR32); every other caller unchanged. `record-schema.yaml`: `check_group` readers widen (TR22); readers `rows.py` W1, `record.py`: unchanged code.
- `knowledge-keys.yaml` (C3-6): `knowledge.py` (stores the entry as any value), `docs_build.py` (Project places: a doc-id `md:<path>` is one more place), `exit_check.py` X5 (reads `delivery` targets), `outward_write.py` (A2: a doc-id `md:<path>` under A2's rule): unchanged; `context.py`: changes in C3-2's stream (TR25).
- `exit_check.py` (C3-3): callers `run_stage.py` (also `--doc-presence`, TR23, TR30), the performer (`--when` and the output shape unchanged, AR-18). `context.py`: callers `run_stage.py`, the session (unchanged; the one group now gets a list). `critic.py`: caller `run_stage.py` (one more read at G4). `run_stage.py`: callers the launcher, the session (commands unchanged; one move added).
- `delivery-targets.yaml` (C3-7): no field changed; TR14 is contract text.
- Blind spots: transitive -- `docs_build.py facts` Goes outward reads `delivery` rows (a `target: person` row is never outward); built names -- `<id>-<group>.md` built by the performer, read from `path` (AR-8); pinned values -- Grep `(?i)group_checks|check_group|knowledge-keys|in_critic` over the repo less the RECORDS filters above: 0 files; positive control `(?i)gate-rules\.yaml`, same filters: 3 files (`forge/budgets.json`, `forge/tests/test_budgets.py`, `forge/tools/size_ratchet.py`); r2 `(?i)doc_seen|doc-presence|group_checks`, same filters: 1, `forge/board/plan.json` (L-188JGZ's mirror, no reader), control re-run 3; r3 `(?i)stage_groups`, whole repo: this draft only; control `(?i)group_checks`: 7 files; short stem -- `D1` read by key; prose out of scope -- the drafts in section 9; stale base -- the critic measured origin/main d19be45e an ancestor of HEAD. `dispatch.py context --all --owns` not run (no shell).

## 8. Forks (ruled (a) by the Lead, r1)

**F-1** which text is right. (a) Frame D1 right; the `tests` row gains D1, the document its leave, C4-2 its G4 read (drafted). (b) frame D1 and 2c ORDER narrowed to G3, G6; the person sees the report unread at G5.P; two frame edits and a G5 exception.

**F-2** outward road. (a) No result kind; inside the `report` item, or its own item by `accept_target` for the doc id (drafted). (b) A C3-7 result kind with its `md` copy, Goes outward line and template per story.

**F-3** D1's hash at the critic-less `reds`. (a) Compare at G3, G4, G6 only (drafted; TR21 keeps it); between G4 and G5.P only the group's `tests` performer writes the file, in a relaunch that re-passes G4. (b) A hash at every after_critic over each document a critic read.

## 9. Seams, analogs, trail

- apply order: Head (TC-2 r1's own lines: git 38b0e373 s9).
- disjoint, checked: TR1 vs TA7; TR3 vs SF5 (stops-free-words, unapplied: both keep the bar after `requirements, questions`, either order); TR7 vs GK-P8; TR13 vs TC-2 AC11 (other span of the C3-5 test line); TR14 vs TA20, AC13; TR15 vs TC-1b J3; TR16 vs TC-1b J5 (its Old «a `pending` result judged ...» stands later in the line); TR25 vs GK-P7 (K8); TR11 vs the path-resolver node; TR26 vs SF7 (SF7's Old opens TR26's, both News keep it); TR27 vs TA5; TR28 vs PR-P25, TR25; r3 (Grep): TR30 vs TR26 (one line, two spans); TR31 vs TA6; TR32 vs TA9 (TA9's Old ends with TR32's, its New keeps it); TR30, TR31 Olds once in specs, TR32's once in part3b.
- Olds also in drafts: r2 table, git 38b0e373 s9.
- analogs (not drafted): `product` -- no person document, no leave (leaves runs, evidence, knowledge_writes); `onboard` (OB-P8a, unapplied) -- no person document; case files (TC-1a) -- no person documents, their own `sha256` road (R11), outside D1; export-cases and export-bugs -- C3-7 items, `report` already declares `delivery`; the `bug_or_not` body's due rule stays C4-3's (`empty: no_bugs`).
- Read: r0-r2 in git (38b0e373 s9); r3: re-review 2, queue L-190JGZ, part3 C3-1 (Delivers, keys, test), C3-2 stage table (`grouped`), C3-3 CLI head and output, F42; part3b C4-1 `waiting`; TA6, TA9, SF7, p2a1's `waiting` New.
- Measured by the Lead after r2: 28 Olds once in base (git 38b0e373 s9). r3 adds TR30-TR32 (bases above); the Lead re-measures all 31.
