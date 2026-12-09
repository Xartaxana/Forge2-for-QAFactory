# TC-2 draft: the analyst's cases at stage 5 -- after G4.C the `reds` performer adds or reworks cases itself, each marked created or reworked by the analyst and shown in the report -- designer t-9838JGZ (09.12.2026), r0

## Head

Node TC-2 (L-185JGZ). Owner word W-416JGZ (verbatim in forge/owner-words.yaml): "После одобрением критика кейс ещё может найти аналитик, он добавляет свои кейсыи или дорабатывает написанные сам. Такие кейсы помечаются как доработанные/созданные аналитиком и их видно в итогах тестирования". Lead rulings (the owner may cancel): an analyst case is not re-judged by a critic (no new critic launch, no new gate row: 47 of 50); the report lists cases by the stage that wrote them, analyst ones marked created/reworked and "not critiqued"; the autotest question is fork F-TC2-1.
Lead rulings r1 (09.12.2026, the owner may cancel): F-TC2-1 (a), F-TC2-2 (a), F-TC2-3 (a), F-TC2-4 (a).

- designer: this file. manifest-skip: readers list -- none attached to the brief; own Grep (section 6). manifest-skip: builder `test:` table -- spec text; tests per passage in section 5.
- owns: this file. Apply: the Lead edits frame, part3, part3b, part6. Factory streams, each with owns: C3-1's (`factory/tests/test_record.py`: AC3, AC4; `record.py` and `record-schema.yaml` unchanged); C3-2's (`factory/data/stages.yaml`, `factory/tests/test_rows.py`: AC5); C3-5's (`factory/tools/docs_build.py`, `factory/templates/test_report.md`, `factory/tests/test_docs_build.py`: AC7, AC8, AC10, AC11); A26's (`factory/craft/red-analysis.md`, C2-5's file under A26 owns: AC15). C3-7, C4-8, frame: text only.
- Apply order: after TC-1a (forge/specs/20261208-tc1a-stage4-flow-draft.md), TC-1a2 (forge/specs/20261208-tc1a2-delivery-draft.md), TC-1b (forge/specs/20261208-tc1b-g4-judgment-draft.md) and RD-1 (forge/specs/20261208-red-analysis-draft.md). Passages applying after a draft passage say so and quote that passage's New as their Old: AC1 after TA2; AC2 after TA4; AC3 after TA5; AC4 after TA6; AC6 after TA8; AC9 after TA18; AC12 after TA17; AC13 after TA20; AC14 after TA21; AC15 after RD13; AC16 after RD20; AC17 after RD21. AC5, AC7, AC8, AC10, AC11 take Olds of the parts at HEAD that no unapplied draft holds.
- Size: written to stay under 40,000 B; the Lead measures (no shell).

facts:

| claim | where read |
|---|---|
| W-416JGZ words and `open` (TC-2 after TC-1a names the carrier; touches RD-1, applies after) | forge/owner-words.yaml, W-416JGZ |
| carrier: section `cases`, one row per case, `stage` and `by` on every row, `sha256` by `record.py` at add and revise; a later stage's case is its own row with its `stage`; seam "`cases` among `reds`' optional leaves and a report item listing cases by author stage -> TC-2" | TC-1a s1, TA2, TA4, TA5, s9 |
| row fields `seq`, `stage`, `by`, `from`, `supersedes` | frame 2a Row |
| `reds` row at HEAD: reads `requirements, checks, tests, runs, results, evidence`; leaves `reds, bugs, exits / runs, findings`; craft `red-analysis, bug`; critic none | part3 C3-2 table (Grep -o, 1 hit) |
| A3 amends `reds` optional leaves + requirements, questions; its plan-unentered line names pages by path, "not loaded" | part4 A3 amends, G6.4 paragraph |
| X1 reads required leaves only | frame 3 row X1 |
| late rows (`seq` above what the section's critic saw) go to the next critic gate by name; after G6.C to its re-check, else "not critiqued" | frame 2c |
| `test_report` default form already holds "Not critiqued"; facts list "Not critiqued (late rows, frame 2c)" | part3 C3-5 table and `docs_build.py facts` |
| a default form holds no factory field, file, tool or row id | part3 C3-5 K3 |
| `reds` tools read+write+exec | part4-2 A12 (Grep -o) |
| `reds` has no critic; the person at G5.P, the G6 critic at G6.C | W-410JGZ; RD3, RD16 |
| A34: a finding about a row of an exited stage -> shortfall, an open one only | part10 A34 amends |
| delivery uploads the live `cases` rows' files; a file changed after its row -> TA29's door | TC-1a2 TA20, TA21; TC-1a TA29 |
| Olds: the 5 part Olds 1 hit each in part3; the 12 apply-after Olds 0 hits in the parts, 1 each in their source draft | Grep, section 9 |
| gate rows 47 of 50 | the Lead's count in the brief, not measured here |

## 1. Subject, contradictions, invariants, walk

- SUBJECT. The ANALYST = the `reds` performer (stage 5, page `red-analysis`, A26 STAGE 5). An ANALYST CASE = a live `cases` row whose `stage` is `reds`: CREATED when no row of its chain (the case and the rows it supersedes) is of another stage, REWORKED otherwise; its JUDGED VERSION = the latest row of its chain of another stage (the one G4.C read). The MARK is derived from `stage` and `supersedes` by `docs_build.py facts`, never written (no new field). "After G4.C accepts a group" = at `reds`, which runs after every `tests` group has exited.
- Contradictions noticed in the brief:
  1. Lead ruling "not re-judged by a critic" vs frame 2c: an analyst case is a late row of `cases` (its `seq` is above what G4.C saw), so 2c sends it to the next critic gate, G6.C, by name. Drafted without touching 2c: G6.C sees it by name as any late row and judges the report's account of it; no critic judges it by the case lines (A32 L23), so "not critiqued" means "not judged as a case" -- the real difference carried by the owner's word W-416JGZ ("после одобрения критика ... помечаются ... видно в итогах"). Fork F-TC2-2.
  2. R8 (TC-1 seams) "the case author is the one writer of `cases`" vs W-416JGZ: the owner's word adds the analyst; RULES One artifact, one writer holds per stage (the author at `tests`, the analyst at `reds`). AC1, AC2, AC6, AC9.
  3. Seams brief flow item 5 "Delivery uploads the cases already written and judged" vs an analyst case no critic judged: drafted as one road -- delivered as any live case after her G6.P approval of a report that marks it. Fork F-TC2-4.
  4. TC-1a s9's seam names `cases` among `reds`' optional leaves only; a rework needs the case rows in hand: AC5 adds `cases` to `reds`' reads too.
  5. "Keeps the judged version traceable (sha256 of its revise)": the superseded row keeps its `sha256` by the record alone; its BYTES stay only if the rework is saved at a new `path`. Drafted as a rule in the frame and the page, with the facts comparing the judged file to its hash (`kept|changed`), no refusal. Fork F-TC2-3.
- Siblings walked (dispatch `siblings:`): C3-2 `reds` row and leaves -> AC5, AC6. C3-5 `test_report` items -> AC7, AC8, with Who writes AC9 and the cases form AC12. C4-1 `reds` moves -> unchanged: `reds` stays critic-less (no `in_critic`, no `fix_round` from a critic), no launch kind and no move is added, X1 reads required leaves only, no G5 rule reads `cases`; TA9 launches the case author only at `tests` (A1 row stage `tests`). A33/A35 red-analysis craft lines (A33 L5, A35 L8, L10) -> unchanged: they rule root cause, bugs and duplicates; the case rule has one home, A26 STAGE 5's CASES clause (AC15), and the case lines stay A32 L23 on `test-case`. Analogs beyond the zone: section 9.
- Invariants touched, each with its change check (DoD):
  - RULES One action, one way: One artifact, one writer -- one writer of `cases` per stage. Check: C3-1 K15 rows (AC3): a `reds` add and revise accepted, no `tests` row changed.
  - AR-29, P27, FR-12 -- code reads `stage`, `supersedes`, `path`, `sha256`, never case text. Check: Grep AC8, AC10 for a case word read: none.
  - RULES Continuity: Every field read has a producer -- the facts item reads fields `record.py` writes; `cases` read at `reds` produced at `tests`. Check: C3-2 K1 (W1 green with AC5), C3-5 K10.
  - RULES Continuity: empty outcome -- `cases` optional at `reds`: no empty row owed (X1); the facts item empty -> C3-5 K5 words. Check: C3-5 K10 "no `reds` case" row.
  - RULES Text shown to a person, P9 -- the report names a case by its title, never a row id. Check: C3-5 K3 (template test) unchanged and green with the new item.
  - RULES Delivery and reporting: a report never changes the meaning of a role's verdict -- G4.C's acceptance stays on the judged version; the analyst's version is marked "not critiqued". Check: C3-5 K10 rows `reworked` with `kept|changed`.
  - Gate rows 47 of 50, no new critic launch (Lead ruling; R4 of TC-1). Check: no frame-3 id and no `critic.py` call in any passage.
  - Frame 2c late rows -- unchanged. Check: no passage edits frame 2c.
  - P30 -- no test written at `reds` for an analyst case (F-TC2-1 (a)), so no unprobed test claims proof. Check: AC15 "no test is written for it here".
  - AR-10 -- the case lines reach the analyst before its first case row: AC15 names `factory/craft/test-case.md` by path (A3's and A28's not-loaded road). Check: AC15 text.
  - `python -B forge/tools/refs.py check`.
- Variety walk (frame section 1): axis 6 -- unchanged: an analyst case takes the form its group's cases took (their rows' `form`), else C3-5's default said by `form: default`; the destination as any case (TC-1a2 TA28 holds). Axis 11 -- unchanged: `reds` is not grouped; a case's group comes from its checks. Axes 1, 2, 3, 4, 5, 7, 8, 9, 10, 12, 13: none -- no command, surface, test runner, readiness, source route, stand, host profile, stop, language, risk craft or onboarding value is read or changed.
- Checks added or altered (owner; class): the facts item "Cases by who wrote them" (data: `docs_build.py`; xref over `stage`/`supersedes`, presence and equality for the judged file's hash); a case found missing or wrong at `reds`, written or reworked (judgment: the analyst; accepted by the person at G6.P (intent), no critic by W-416JGZ; P27); the report item (judgment: the report performer; G6.C judges it against the facts, unchanged).
- Direction of error, adversarial inputs (`docs_build.py` gains a list the person reads before delivery): toward "not critiqued" and "changed", never toward claiming a critique or a kept file. An analyst overwriting the judged file -> `changed`, only its `sha256` kept, said in the report; a rework of every case -> each listed; a tests shortfall after `reds` whose G4.C reads the analyst case -> still marked "not critiqued" (under-claims, residual named); a rework of a supplied case against the page -> listed `reworked`, the supplied row and its words kept as the judged version.
- project differs (RULES Universality): frame 2a (writer at `reds`, the new-path rule) -> n/a -- package-internal record rule. C3-1 -> n/a -- package-internal. C3-2 `reds` reads and leaves -> n/a -- package-internal; a project rule on who may change approved cases -> the project's order inside a stage, a knowledge entry the stage follows (C3-2 project differs), else this default. C3-5 item -> the form taken orders and names it its own way (C3-5 "the items are content"); facts -> n/a -- package-internal. C3-7, C4-8 -> as any case (TC-1a2). A26 -> AC16.
- free agent (once, this node): no -- a free agent meeting a missing or wrong case while analysing reds writes or fixes it, unmarked and mixed with the reviewed ones; the factory keeps the version the critic accepted, marks the analyst's case and lists it apart in the report the person approves, and skips the critic re-read by the owner's word (W-416JGZ): cost one report item.
- RULES headings walked: Refusals and doors -- none added. Text shown to a person -- the report item, no ids (C3-5 K3). Contracts -- fields emitted by `record.py add|revise` (existing). Identity -- `checks` ids resolved at store (existing). Delivery and reporting -- the verdict-meaning line above; delivery one road (F-TC2-4). Measurement -- none. Writing factory code -- one list in `docs_build.py`. Universality -- answered above. One action -- one writer per stage, one road for every live case. Continuity -- producers and empty outcome above. Changing the factory -- this walk.

## 2. Passages

**AC1** frame, 2a typed fields, case (applies after TC-1a TA2; Olds from TA2's New). Old: «written at `tests` by its case author, its one writer, who lands a supplied case first, C3-2; W-415JGZ)» New: «written at `tests` by its case author, its one writer there, who lands a supplied case first, C3-2; W-415JGZ; and after G4.C added or reworked at `reds` by the analyst, the `reds` performer, its one writer there, A26 STAGE 5; W-416JGZ)» and Old: «a case written or revised by a later stage keeps that stage in `stage`.» New: «a case written or revised by a later stage keeps that stage in `stage`; a rework from a later stage saves its file at a new `path`, so the row it supersedes keeps the judged file at its `path` with its `sha256`; whether a case was written at stage 4, or created or reworked by the analyst, is derived from `stage` and `supersedes` (C3-5 facts), never written.»

**AC2** part3, C3-1 Delivers (applies after TC-1a TA4; Old from TA4's New). Old: «writer the case author;» New: «writer the case author at `tests`, the `reds` performer at `reds` (a case added or reworked after G4.C, A26 STAGE 5; W-416JGZ);»

**AC3** part3, C3-1 keys, K15 (applies after TC-1a TA5; Old from TA5's New). Old: «a `revise` of a case with `stage: reds` keeps both rows' `stage`.» New: «a `revise` of a case with `stage: reds` keeps both rows' `stage`; a `cases` row added by the `reds` performer accepted with `stage: reds`; its `revise` of a `tests` case with the file at a new `path` accepted, the superseded row's `path`, `sha256` and file unchanged (W-416JGZ).»

**AC4** part3, C3-1 test (applies after TC-1a TA6; Old from TA6's New). Old: «`cases` rows, their `sha256` and `findings.returns` (K15) | W-415JGZ, R11;» New: «`cases` rows, their `sha256` and `findings.returns` (K15) | W-415JGZ, R11; `cases` at `reds` {analyst add, analyst revise at a new path with the judged row kept} (K15) | W-416JGZ;»

**AC5** part3, C3-2 stage table, row `reds` (its first four cells; RD4 edits the outcome cell only). Old: «| reds | requirements, checks, tests, runs, results, evidence | reds, bugs, exits / runs, findings | red-analysis, bug |» New: «| reds | requirements, checks, cases, tests, runs, results, evidence | reds, bugs, exits / runs, findings, cases | red-analysis, bug |»

**AC6** part3, C3-2 Delivers, the two performers line (applies after TC-1a TA8; Old from TA8's New). Old: «the one writer of `cases`, first lands» New: «the one writer of `cases` at `tests` (at `reds`, after G4.C, the analyst adds or reworks cases itself, A26 STAGE 5; W-416JGZ), first lands»

**AC7** part3, C3-5 table, row `test_report`. Old: «Added after approval (late by frame 2a); Not critiqued;» New: «Added after approval (late by frame 2a); Cases by who wrote them (each live case by its title: written by the case author at stage 4 and judged at G4.C, or created or reworked by the analyst at stage 5 after G4.C, so marked, not critiqued as a case, no test automated from it (F-TC2-1); a reworked one with a link to the version the critic accepted, or "that version's file changed since"; a departure it declares listed under Departures from the approved plan as not critiqued; W-416JGZ); Not critiqued;»

**AC8** part3, C3-5 `docs_build.py facts`, lists. Old: «Not critiqued (late rows, frame 2c);» New: «Not critiqued (late rows, frame 2c); Cases by who wrote them (per live `cases` row: its `stage`; `created` when no row of its chain is of another stage, else `reworked` naming the latest row of its chain of another stage -- the judged version -- with its `path`, `sha256` and `kept` when the file at that `path` hashes to it, else `changed` (an absent file `changed`); W-416JGZ);»

**AC9** part3, C3-5 Who writes (applies after TC-1a2 TA18; Old from TA18's New). Old: «the case author the cases at stage 4 (C3-2; delivered as written, C3-7),» New: «the case author the cases at stage 4 and the `reds` performer those it adds or reworks after G4.C (C3-2, A26 STAGE 5; W-416JGZ; delivered as written, C3-7),»

**AC10** part3, C3-5 keys, after K9. Old: «a `confirmed` row no such question or pass names -> its state alone.» New: «a `confirmed` row no such question or pass names -> its state alone. K10 CASE-1 written at `tests`; CASE-2 added at `reds`; CASE-3 written at `tests`, revised at `reds` with its file at a new `path`; CASE-4 the same revised in place -> the facts list CASE-1 `tests` `created`, CASE-2 `reds` `created`, CASE-3 `reds` `reworked` naming its `tests` row with `kept`, CASE-4 `reworked` with `changed`; CASE-3 revised again at `reds` -> its judged version still its `tests` row; no `reds` case -> the list holds its stage-4 cases only; no `cases` row at all -> the item's empty words (K5); the `test_report` default form holds the item, no row id (K3) (W-416JGZ).»

**AC11** part3, C3-5 test. Old: «many-to-many traceability | plan 1в;» New: «many-to-many traceability | plan 1в; cases by who wrote them {stage 4, analyst created, analyst reworked with the judged file kept or changed, reworked twice, none} (K10) | W-416JGZ;»

**AC12** part3, C3-5 table, row `cases` (applies after TC-1a2 TA17; Old from TA17's New). Old: «per case, written at stage 4 by the case author (C3-2) and delivered as written (C3-7):» New: «per case, written at stage 4 by the case author or added or reworked after G4.C by the analyst (C3-2, A26 STAGE 5) and delivered as written (C3-7):»

**AC13** part3, C3-7 Delivers (applies after TC-1a2 TA20; Old from TA20's New). Old: «but cases: written at stage 4 by the case author in the form taken there (C3-2, the live `cases` rows and their files)» New: «but cases: written at stage 4 by the case author in the form taken there, or added or reworked after G4.C by the analyst in that form (C3-2, A26 STAGE 5; the live `cases` rows and their files)»

**AC14** part3b, C4-8 Delivers (applies after TC-1a2 TA21; Old from TA21's New). Old: «uploads the cases as the case author wrote them at stage 4 (the live `cases` rows' files in the form taken there,» New: «uploads the cases as written (the live `cases` rows' files -- the case author's at stage 4, or the analyst's added or reworked after G4.C, marked in the report she approves at G6.P, W-416JGZ -- in the form taken at stage 4,»

**AC15** part6, A26 Delivers STAGE 5, `red-analysis.md` (applies after RD-1 RD13; Old from RD13's New). Old: «a suspected product failure an explore look left `asked` (it writes no bug) is a place of yours, judged as a red;» New: «a suspected product failure an explore look left `asked` (it writes no bug) is a place of yours, judged as a red; CASES (W-416JGZ): the group's cases are past G4.C; a case your analysis shows missing or wrong (a manifestation or a neighbour no case walks, a step or expected result that hid the cause) you write yourself, never sent back to stage 4: a new one by `record.py add` in section `cases` (`checks` the live checks it walks, `path`, `form` the one its group's cases took, `place`), a rework by `record.py revise <case id>` with the reworked file saved at a new `path`, so the version the critic accepted keeps its own file and `sha256`; read factory/craft/test-case.md before your first case row (its self-check A32 L23; named, not loaded); a supplied case (`obtained_by`) is never reworked: add your own beside it; a departure from its approved check is a `deviation:` (A32 L15); a behaviour no live check covers gets no case: a late requirement (A3); no test is written for it here (F-TC2-1); no critic judges it: the report lists it marked created or reworked by you, not critiqued (C3-5);»

**AC16** part6, A26 project differs (applies after RD-1 RD20; Old from RD20's New). Old: «the bug's written form -> the project's template (A35 L8).» New: «the bug's written form -> the project's template (A35 L8); (W-416JGZ) an analyst case's form -> the form its group's cases took at stage 4 (their rows' `form`), else C3-5's default; its file -> beside them, a rework at a new `path`; a project rule on who may change approved cases -> a knowledge entry `applies: reds` the stage follows, else this default.»

**AC17** part6, A26 free agent (applies after RD-1 RD21; Old from RD21's New). Old: «cost: up to five fields per red or draft, one `findings` row per draft.» New: «cost: up to five fields per red or draft, one `findings` row per draft. (W-416JGZ) A free agent fixes or adds a case it meets while analysing, unmarked among the reviewed ones; the card keeps the version the critic accepted and has the report list the analyst's case apart, marked, so the person sees what no critic read: no worse.»

## 3. Keys

New: C3-5 K10 (AC10). Extended: C3-1 K15 (AC3, TC-1a's key). Witness unchanged: C3-2 K1 (W1 green over AC5), C3-5 K3, K5. No key removed or renumbered.

## 4. Edges (invariant in brackets)

- the analyst adds a case -> its own row, `stage: reds`, listed created, not critiqued [W-416JGZ; one writer per stage].
- the analyst reworks a `tests` case -> a `revise`, the file at a new `path`; the superseded row keeps `path`, `sha256` and file; listed reworked with a link to the judged version [the judged version traceable by its row's `sha256`].
- reworked in place -> the judged `sha256` still in the record; facts `changed`; the report says that version's file changed [never silent].
- reworked twice at `reds` -> the judged version is still the latest row of another stage [chain over `supersedes`].
- a supplied case -> never reworked; the analyst adds its own beside it [R8: the supplier's words verbatim].
- a behaviour no live check covers -> no analyst case: a late REQ (A3), its check and case by A3's road at stage 4, judged at G4.C [no check after approval but by A3; P23].
- an analyst case departing from its approved check (a `mode: none` check walked, an obligation dropped) -> a `deviation:` row, listed under Departures as not critiqued [R3 of TC-1; nothing hidden].
- no case written at `reds` -> nothing owed, X1 reads required leaves only; the item lists stage-4 cases [AR-23].
- a `tests` shortfall after `reds` (A3) -> the analyst case is live: TA9 launches no author for its checks; the automator reads it; G4.C reads it as a late row by name; the mark stays "not critiqued" [error toward under-claiming; residual named].
- an analyst case file changed after its row -> TA29's door as for any case (the case author relaunched, one G4.C round, one `retry`) [one road].
- a G6 critic finding `about` an analyst case -> the existing road (an open finding -> shortfall to `reds`, C4-2 edge as A34 amends it); none is owed [frame 2c unchanged].
- delivery -> as any live case after G6.P, marked in the report she approved [one road; F-TC2-4].
- G4.C rounds spent (`to_report`) before `reds` -> the analyst may still add or rework; the report shows G4.C's findings beside the mark [visibility].
- direct entry at `reds` (`tests` unentered) -> no stage-4 case; an analyst case is created, listed, not critiqued [no debt on an unentered stage].
- an analyst rework stales no test: no row's `from` names a case (TC-1a TA2: `from` is on the case) [AR-26].
- returns and `case_returns_max` -> none at `reds`: no automator there [R18 scope: stage 4].
- `comparison|night` -> the same; nothing asked [P8].

## 5. Tests per passage (strongest first)

- AC7, AC8, AC10, AC11 -> `factory/tests/test_docs_build.py` rows K10 {stage 4, analyst created, analyst reworked with the judged file kept or changed, reworked twice, none}, and C3-5's default-form test (every table item in its form) reds a `test_report.md` missing the item | W-416JGZ.
- AC1-AC4 -> `factory/tests/test_record.py` C3-1 K15 rows {analyst add at `reds`; analyst revise of a `tests` case at a new path, the superseded row's `path`, `sha256` and file unchanged} | W-416JGZ.
- AC5, AC6 -> `factory/tests/test_rows.py`: W1 green with `cases` in `reds`' reads and optional leaves (C3-2 K1); no row new.
- AC9, AC12-AC17 -> none: contract, delivery and page text; witnesses C4-8 K3 (TC-1a2), C3-5 K10, the phase-5 manual walk.

## 6. Readers of every touched file

- Spec texts (frame, part3, part3b, part6): forge readers in READER_ROOTS less RECORDS: `forge/refs.json` (keys; none added or renamed) -- unchanged.
- `factory/data/stages.yaml` (C3-2 stream, AC5): readers `rows.py` (W1: `cases` read has the producer `tests`, the optional leave the reader `report`), `run_stage.py`, `context.py` (hands `reds` the live `cases` rows whole), `exit_check.py` (X1: required leaves only) -- code unchanged.
- `factory/data/record-schema.yaml`, `factory/tools/record.py` (C3-1): unchanged (no field, no refusal); `factory/tests/test_record.py` gains K15 rows (C3-1 stream).
- `factory/tools/docs_build.py`, `factory/templates/test_report.md`, `factory/tests/test_docs_build.py` (C3-5 stream, AC7, AC8, AC10, AC11): readers of the facts -- the report performer, `critic.py` (G6 reads facts, C4-2: code unchanged), `run_stage.py` (calls `facts`: unchanged); of the template -- `context.py` (prints the default form path: unchanged), C3-5's template test (changes in that stream).
- `factory/templates/export-cases.md`: unchanged (AC12 changes who writes, not the parts).
- `factory/craft/red-analysis.md` (A26 stream, AC15): readers `context.py` (pages whole), `pages_check.py` (C2-1), `critic.py` (none: `reds` has no critic), `forge/tools/carry.py` (`CRAFT`: file presence) -- code unchanged.
- Blind spots (critic readers-search line): Grep `(?i)stages\.yaml|red-analysis|test_report|docs_build|test-case|record-schema` over READER_ROOTS less RECORDS (`forge/` with glob `!{specs/**,owner-words.yaml,worklist.yaml}`, `factory/`, `.claude/`, `measure/tools/`, `.github/`, `CLAUDE.md`, `AGENTS.md`): 0 hits; positive control `(?i)gate-rules\.yaml|craft-pages`, same tool and glob over `forge/`: 12 hits in 5 files (`forge/budgets.json`, `forge/tests/test_budgets.py`, `forge/tests/test_carry.py`, `forge/tools/carry.py`, `forge/tools/size_ratchet.py`). `factory/` at HEAD holds `RULES.md` and `data/secret-patterns.yaml` (Grep 0 hits there; TC-1a s6): nothing built reads these yet.

## 7. Forks (options; recommendation)

**F-TC2-1** an autotest for an analyst case (the Lead's fork). (a) None at stage 5 (drafted): the case is listed "no test automated from it"; a reworked case's checks keep the tests automated from the judged version; a later run automates it; P30 kept (no unprobed test claims proof); cost: what the analyst found stays manual this run. (b) The analyst writes the autotest at `reds` (its tools hold write and exec; `reds` already repairs tests under G5.4 entries): the test is unprobed and unjudged, listed "never probed" under Not proven as A34's "repaired after red, never probed"; cost: test code no critic reads, A26 and C3-5 lines and K rows added, X3 over the new file. (c) A shortfall to `tests` for that case: the automator writes the test, G4.C judges it and reads the case as a late row: judged, but a stage-4 relaunch and a critic round after `reds`, against the Lead's ruling for the case. Rec (a). Under (b) or (c): AC7's "no test automated from it" and AC15's "no test is written for it here" change.

**F-TC2-2** the analyst case and frame 2c's late rows. (a) Frame 2c unchanged (drafted): the case reaches G6.C by name as any late row; the G6 critic judges the report's account of it, not the case by A32 L23 (no `test-case` page in the `report` set), so the report marks it "not critiqued" as a case (W-416JGZ: after the critic's approval, marked and shown); a G6 finding about it takes the existing road (shortfall to `reds`). (b) G6.C judges it by A32 L23 (the page named to the G6 critic): critiqued, no new launch; cost: the report critic judges case craft, a shortfall to `reds` after the report; against the Lead's ruling. (c) Carve analyst cases out of 2c's naming: a branch for one row class, a one-road defect. Rec (a).

**F-TC2-3** keeping the judged version's bytes. (a) A rule in frame 2a and the page (rework at a new `path`); the record keeps the superseded row's `sha256`; the facts compare its file (`kept|changed`) for the person and the G6 critic (drafted): no refusal, minimal code. (b) `record.py` refuses a `revise` from another stage naming the superseded row's `path`, door "save the reworked case at a new path, then revise": bytes kept by code; cost: TA29's door (the case author's revise at `report`) meets the refusal too, so TC-1a's TA12 K15 row and TC-1a2's L24 gain the new-path clause. Rec (a).

**F-TC2-4** delivery of an analyst case. (a) As any live case (drafted): uploaded after G6.P, marked in the report she approves; one road for every live case. (b) The judged version delivered, the analyst's only in the report: the destination gets a version the record marks superseded, two roads by writer. (c) Delivered only on her word per case: one more question per case. Rec (a).

## 8. Small choices closed

- No new record field: the mark is derived (`stage`, `supersedes`) by `docs_build.py facts`.
- `test-case.md` named by path in AC15 (A3's and A28's not-loaded road), not added to `reds`' craft set: no start-load growth on every `reds` launch (AR-11).
- Mark words: "created by the analyst" / "reworked by the analyst", "not critiqued"; the person reads a case by its title and a file link, never an id (C3-5 K3).
- `cases` joins `reds`' reads and optional leaves, never its required leaves.
- C3-1 K15 extended (no new C3-1 key); C3-5 K10 new (no C3-5 key above K9 in any draft: Grep `C3-5 K1[0-9]` over `forge/specs/20261208-*.md`, 0 hits; control `C3-5 keys`, 2 hits in l164, applied).
- A35 L8's `manifestations.test` keeps naming a test, never a case.
- Passage ids AC1-AC17.

## 9. Seams, analogs, trail

- seam: TA29's hash door covers an analyst case unchanged (one road) -> TC-1a, no edit.
- seam: TC-1b J3 compares a case file to its live row's `sha256` at any later G4.C context; an analyst row carries its own (`record.py` at add and revise) -> TC-1b, no edit.
- seam: RD-1 RD13, RD20, RD21 are AC15-AC17's bases; RD4 and AC5 edit disjoint cells of the `reds` row.
- analogs (not drafted, other zones): X3 over case files at stages 4 and 5 (whether a `cases` row's `path` counts as a reference; `estimate, not verified`: X3's reading in C3-3 not read) -> the Lead; TC-1a2 TA19 "the critic's word on it" for a deviation no critic read -> covered here by AC7's "as not critiqued", TA19 unchanged.
- Read: the brief; W-415JGZ, W-416JGZ, W-417JGZ verbatim; the seams file R1-R18; TC-1a, TC-1a2, TC-1b, RD-1 whole; `factory/RULES.md` whole; `forge/specs/reports/factory-design.md` head and "Что получает агент"; frame section 1 axes, 2a Row, 2c, frame 3 X1-X7; part3 C3-2 (table, Delivers, keys, test), C3-5 whole; part3b C4-1, C4-2 Delivers to edges; part4 A3; part4-2 A12 `reds` tools (Grep); part10 A34 amends to test; `forge/tools/dispatch.py` READER_ROOTS, RECORDS; `forge/tools/refs.py` token forms.
- Measured (Grep, ripgrep, regex-escaped): the five part Olds (AC5, AC7, AC8, AC10, AC11) -> one hit each in part3 (`-o`, five distinct lines: C3-2 table, C3-5 table, facts, keys, test); draft hits only in applied drafts (l164, rewalk-2, p1a, prestart-gaps part2: their New stands in part3). The twelve apply-after Olds -> 0 hits in the parts, 1 each in their source draft (TC-1a 5, TC-1a2 4, RD-1 3; count mode). `| reds | requirements` over `*draft*.md`: 0 (control `| tests | requirements`: 1, TC-1a).
- Verification: no shell -- `python -B forge/tools/refs.py check` and `wc -c` not run (environment check is outside this role's tools -- a tier with Bash is needed); the Lead runs both.
