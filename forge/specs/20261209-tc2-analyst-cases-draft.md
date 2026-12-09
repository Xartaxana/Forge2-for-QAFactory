# TC-2 draft: the analyst's cases at stage 5 -- after G4.C the `reds` performer adds or reworks cases itself, each marked created or reworked by the analyst and shown in the report -- designer t-9838JGZ (09.12.2026), r1

## Revision r1

Fix round r1 by the verdict forge/specs/reviews/20261209-tc2-review.md (critic t-9842JGZ). Section 1 is touched (SUBJECT, axis 6), so the file is rewritten whole; every passage below is the complete current text.

| finding | change | passage / section |
|---|---|---|
| F1 | the analyst mark tied to stage values: a live row with `stage: reds` is the analyst's, `created` when its chain holds no `tests` row, else `reworked`; judged version = the chain's latest `tests` row; a live row of any other stage listed by its stage, no mark; K10 row CASE-5 (tests -> reds -> tests) and {mixed chain} | s1 SUBJECT, AC1, AC8, AC10, AC11, s4 edges (shortfall, TA29), s1 direction of error |
| F2 | ruling reversed (09.12.2026): TC-2 keeps C3-5 K10 and applies before TR12; AC10's Old unchanged; AC10's New ends on a sentence unique in part3 (TR12 anchors its K11 on it) | Head apply order, AC10, s8, s9 |
| F3 | one road for the form: the analyst takes it on stage 4's road (her word -> the project's form found -> `export-cases.md`); the group's cases' `form`, when they exist, is that road's result; AC14 widened; TA28 New-on-New | AC13, AC14, AC15, AC16, AC18 (new), s1 axis 6 |
| F4 | a reworked case names its checks' tests as automated from the version G4.C judged; facts field `tests_from_judged` | AC7, AC8, AC10, AC11 |
| F5 | "the version G4.C judged" (not "accepted"); its open G4.C findings named | AC7, s4 edge `to_report` |
| F6 | "AC5 before TR5" in the apply order; s9 names TR5 beside RD4 | Head apply order, s9 |
| F7 | the owner's words quoted only in the head, whole; contradiction 1 paraphrases with no quotation marks | s1 contradiction 1 |

## Head

Node TC-2 (L-185JGZ). Owner word W-416JGZ (verbatim in forge/owner-words.yaml): "После одобрением критика кейс ещё может найти аналитик, он добавляет свои кейсыи или дорабатывает написанные сам. Такие кейсы помечаются как доработанные/созданные аналитиком и их видно в итогах тестирования". Lead rulings (the owner may cancel): an analyst case is not re-judged by a critic (no new critic launch, no new gate row: 47 of 50); the report lists cases by the stage that wrote them, analyst ones marked created/reworked and "not critiqued"; the autotest question is fork F-TC2-1.
Lead rulings r1 (09.12.2026, the owner may cancel): F-TC2-1 (a), F-TC2-2 (a), F-TC2-3 (a), F-TC2-4 (a).
Lead rulings r2 (09.12.2026, the owner may cancel): F1, F2, F3 as ruled in the dispatch; F2 (reversed 09.12.2026): TC-2 keeps K10, applies before TR12.

- designer: this file (fix round r1 of t-9838JGZ). manifest-skip: readers list -- none attached to the brief; own Grep (section 6). manifest-skip: builder `test:` table -- spec text; tests per passage in section 5.
- owns: this file. Apply: the Lead edits frame, part3, part3b, part6. Factory streams, each with owns: C3-1's (`factory/tests/test_record.py`: AC3, AC4; `record.py` and `record-schema.yaml` unchanged); C3-2's (`factory/data/stages.yaml`, `factory/tests/test_rows.py`: AC5); C3-5's (`factory/tools/docs_build.py`, `factory/templates/test_report.md`, `factory/tests/test_docs_build.py`: AC7, AC8, AC10, AC11); A26's (`factory/craft/red-analysis.md`, C2-5's file under A26 owns: AC15). C3-7, C4-8, frame: text only.
- Apply order: after TC-1a (forge/specs/20261208-tc1a-stage4-flow-draft.md), TC-1a2 (forge/specs/20261208-tc1a2-delivery-draft.md), TC-1b (forge/specs/20261208-tc1b-g4-judgment-draft.md) and RD-1 (forge/specs/20261208-red-analysis-draft.md); BEFORE the tests-row draft (forge/specs/20261209-tests-row-gaps-draft.md): AC5 before TR5, AC10 before TR12. Passages applying after a draft passage say so and quote that passage's New as their Old: AC1 after TA2; AC2 after TA4; AC3 after TA5; AC4 after TA6; AC6 after TA8; AC9 after TA18; AC12 after TA17; AC13 after TA20; AC14 after TA21; AC18 after TA28; AC15 after RD13; AC16 after RD20; AC17 after RD21. AC5, AC7, AC8, AC10, AC11 take Olds of the parts at HEAD that no unapplied draft holds.
- Size: written to stay under 40,000 B; the Lead measures (no shell).

facts:

| claim | where read |
|---|---|
| W-416JGZ words and `open` (TC-2 after TC-1a names the carrier; touches RD-1, applies after) | forge/owner-words.yaml, W-416JGZ |
| carrier: section `cases`, one row per case, `stage` and `by` on every row, `sha256` by `record.py` at add and revise; a later stage's case is its own row with its `stage`; seam "`cases` among `reds`' optional leaves and a report item listing cases by author stage -> TC-2" | TC-1a s1, TA2, TA4, TA5, s9 |
| stage 4's form road: her word -> the project's form found -> `export-cases.md`, recorded in each row's `form` (`form: default` when unknown) | TC-1a s1 variety walk; TC-1a2 TA28, A32 L24 (TA24) |
| row fields `seq`, `stage`, `by`, `from`, `supersedes` | frame 2a Row |
| `reds` row at HEAD: reads `requirements, checks, tests, runs, results, evidence`; leaves `reds, bugs, exits / runs, findings`; craft `red-analysis, bug`; critic none | part3 C3-2 table (Grep -o, 1 hit) |
| `report` reads all live sections (so the G4.C `findings` rows) | part3 C3-2 table, row `report` (Grep) |
| A3 amends `reds` optional leaves + requirements, questions; its plan-unentered line names pages by path, "not loaded" | part4 A3 amends, G6.4 paragraph |
| X1 reads required leaves only | frame 3 row X1 |
| late rows (`seq` above what the section's critic saw) go to the next critic gate by name; after G6.C to its re-check, else "not critiqued" | frame 2c |
| a G4.C finding about a case relaunches the case author | seams R7 (S3) (Grep `relaunch\w* the case author`, line of R7) |
| `test_report` default form already holds "Not critiqued"; facts list "Not critiqued (late rows, frame 2c)" | part3 C3-5 table and `docs_build.py facts` |
| a default form holds no factory field, file, tool or row id | part3 C3-5 K3 |
| `reds` tools read+write+exec | part4-2 A12 (Grep -o) |
| `reds` has no critic; the person at G5.P, the G6 critic at G6.C | W-410JGZ; RD3, RD16 |
| A34: a finding about a row of an exited stage -> shortfall, an open one only | part10 A34 amends |
| delivery uploads the live `cases` rows' files; a file changed after its row -> TA29's door | TC-1a2 TA20, TA21; TC-1a TA29 |
| no C3-5 key above K9 at HEAD; K10 claimed by AC10 and TR12 only; TR12's Old «no such question or pass names -> its state alone.» nests in AC10's Old; TR5's Old «reds, bugs, exits / runs, findings» nests in AC5's | Grep `C3-5 K1[0-9]` over `forge/specs/2026120[89]-*.md` (count): this draft 6, tests-row draft 5, reviews 3; TR5, TR12 read |
| Olds: the 5 part Olds 1 hit each in part3; the 13 apply-after Olds 0 hits in the parts, 1 each in their source draft | Grep, section 9 |
| gate rows 47 of 50 | the Lead's count in the brief, not measured here |

## 1. Subject, contradictions, invariants, walk

- SUBJECT. The ANALYST = the `reds` performer (stage 5, page `red-analysis`, A26 STAGE 5). An ANALYST CASE = a live `cases` row with `stage: reds`: CREATED when its chain (the row and the rows it supersedes) holds no `tests` row, REWORKED otherwise; its JUDGED VERSION = the chain's latest row with `stage: tests` (the one G4.C judged). A live row of any other stage (`tests`, or a TA29 revise at a later stage) is listed by its stage with no analyst mark, whatever its chain holds. The MARK is derived from `stage` and `supersedes` by `docs_build.py facts`, never written (no new field). "After G4.C accepts a group" = at `reds`, which runs after every `tests` group has exited.
- Contradictions noticed in the brief:
  1. Lead ruling "not re-judged by a critic" vs frame 2c: an analyst case is a late row of `cases` (its `seq` is above what G4.C saw), so 2c sends it to the next critic gate, G6.C, by name. Drafted without touching 2c: G6.C sees it by name as any late row and judges the report's account of it; no critic judges it by the case lines (A32 L23), so "not critiqued" means "not judged as a case" -- the real difference carried by the owner's word W-416JGZ (quoted whole in the head: after the critic's approval the analyst's cases are marked and shown in the results). Fork F-TC2-2.
  2. R8 (TC-1 seams) "the case author is the one writer of `cases`" vs W-416JGZ: the owner's word adds the analyst; RULES One artifact, one writer holds per stage (the author at `tests`, the analyst at `reds`). AC1, AC2, AC6, AC9.
  3. Seams brief flow item 5 "Delivery uploads the cases already written and judged" vs an analyst case no critic judged: drafted as one road -- delivered as any live case after her G6.P approval of a report that marks it. Fork F-TC2-4.
  4. TC-1a s9's seam names `cases` among `reds`' optional leaves only; a rework needs the case rows in hand: AC5 adds `cases` to `reds`' reads too.
  5. "Keeps the judged version traceable (sha256 of its revise)": the superseded row keeps its `sha256` by the record alone; its BYTES stay only if the rework is saved at a new `path`. Drafted as a rule in the frame and the page, with the facts comparing the judged file to its hash (`kept|changed`), no refusal. Fork F-TC2-3.
  6. TC-1a2 TA28 "the form is taken at stage 4 by the case author" vs an analyst case written at stage 5: one road -- the analyst takes the form on stage 4's road; AC18 widens TA28.
  7. The tests-row critic t-9843JGZ (via the Lead) and the earlier F2 ruling disagreed on the K10 key; the Lead's reversal stands: TC-2 K10, applied before TR12, which takes K11 anchored on AC10's last sentence.
- Siblings walked (dispatch `siblings:`): C3-2 `reds` row and leaves -> AC5, AC6. C3-5 `test_report` items -> AC7, AC8, with Who writes AC9 and the cases form AC12. C4-1 `reds` moves -> unchanged: `reds` stays critic-less (no `in_critic`, no `fix_round` from a critic), no launch kind and no move is added, X1 reads required leaves only, no G5 rule reads `cases`; TA9 launches the case author only at `tests` (A1 row stage `tests`). A33/A35 red-analysis craft lines (A33 L5, A35 L8, L10) -> unchanged: they rule root cause, bugs and duplicates; the case rule has one home, A26 STAGE 5's CASES clause (AC15), and the case lines stay A32 L23 on `test-case`. TA28 (axis 6) -> AC18; TA21 -> AC14; the TC-1a s1 variety walk -> the axis-6 line below; tests-row TR5 -> AC5 before it; TR12 -> AC10 before it. Analogs beyond the zone: section 9.
- Invariants touched, each with its change check (DoD):
  - RULES One action, one way: One artifact, one writer -- one writer of `cases` per stage. Check: C3-1 K15 rows (AC3): a `reds` add and revise accepted, no `tests` row changed.
  - AR-29, P27, FR-12 -- code reads `stage`, `supersedes`, `path`, `sha256`, `checks`, `links`, never case text. Check: Grep AC8, AC10 for a case word read: none.
  - RULES Continuity: Every field read has a producer -- the facts item reads fields `record.py` writes and `links` (produced at `tests`); `cases` read at `reds` produced at `tests`. Check: C3-2 K1 (W1 green with AC5), C3-5 K10.
  - RULES Continuity: empty outcome -- `cases` optional at `reds`: no empty row owed (X1); the facts item empty -> C3-5 K5 words. Check: C3-5 K10 "no `reds` case" row.
  - RULES Text shown to a person, P9 -- the report names a case by its title, never a row id. Check: C3-5 K3 (template test) unchanged and green with the new item.
  - RULES Delivery and reporting: a report never changes the meaning of a role's own verdict -- G4.C's verdict stays on the judged version (accepted, or findings open at `to_report`); the analyst's version is marked "not critiqued"; a row G4.C judged after the analyst (a `tests` revise) carries no analyst mark. Check: C3-5 K10 rows `reworked` with `kept|changed`, CASE-5.
  - RULES Every form of the factory is a default; one road (P31) -- the analyst case's form comes from stage 4's road, no second chain. Check: AC15, AC16, AC18 name her word, the project's form found and `export-cases.md` in that order.
  - Gate rows 47 of 50, no new critic launch (Lead ruling; R4 of TC-1). Check: no frame-3 id and no `critic.py` call in any passage.
  - Frame 2c late rows -- unchanged. Check: no passage edits frame 2c.
  - P30 -- no test written at `reds` for an analyst case (F-TC2-1 (a)); a reworked case's checks name the tests automated from the judged version. Check: AC15 "no test is written for it here"; K10 `tests_from_judged`.
  - AR-10 -- the case lines reach the analyst before its first case row: AC15 names `factory/craft/test-case.md` by path (A3's and A28's not-loaded road). Check: AC15 text.
  - `python -B forge/tools/refs.py check`.
- Variety walk (frame section 1): axis 6 -- widens, no new value (TA28 walked, AC18): an analyst case's form is taken on stage 4's road (her word -> the project's form found -> `export-cases.md`), recorded in `form` as at stage 4 (`form: default` when unknown); when its group's cases exist, their rows' `form` is that road's result and is taken; on direct entry at `reds` the analyst walks the road itself; a form word given after stage 4 is met at delivery by re-laying, as for every case (C3-7); the destination as any case. Axis 11 -- unchanged: `reds` is not grouped; a case's group comes from its checks. Axes 1, 2, 3, 4, 5, 7, 8, 9, 10, 12, 13: none -- no command, surface, test runner, readiness, source route, stand, host profile, stop, language, risk craft or onboarding value is read or changed.
- Checks added or altered (owner; class): the facts item "Cases by who wrote them" (data: `docs_build.py`; xref over `stage`/`supersedes`/`links`, presence and equality for the judged file's hash); a case found missing or wrong at `reds`, written or reworked (judgment: the analyst; accepted by the person at G6.P (intent), no critic by W-416JGZ; P27); the report item (judgment: the report performer; G6.C judges it against the facts, unchanged).
- Direction of error, adversarial inputs (`docs_build.py` gains a list the person reads before delivery): toward "not critiqued" and "changed", never toward claiming a critique or a kept file. An analyst overwriting the judged file -> `changed`, only its `sha256` kept, said in the report; a rework of every case -> each listed; a `tests` shortfall after `reds` whose G4.C finding relaunches the case author -> the live row is `tests`, listed by its stage, no analyst mark (G4.C judged it); with no finding the live row stays `reds`, marked "not critiqued" (under-claims, residual named); a TA29 revise at a later stage -> listed by that stage, no analyst mark; a rework under G4.C findings left open (`to_report`) -> "the version G4.C judged" with those findings named, never "accepted"; a rework of a supplied case against the page -> listed `reworked`, the supplied row and its words kept as the judged version.
- project differs (RULES Universality): frame 2a (writer at `reds`, the new-path rule) -> n/a -- package-internal record rule. C3-1 -> n/a -- package-internal. C3-2 `reds` reads and leaves -> n/a -- package-internal; a project rule on who may change approved cases -> the project's order inside a stage, a knowledge entry the stage follows (C3-2 project differs), else this default. C3-5 item -> the form taken orders and names it its own way (C3-5 "the items are content"); facts -> n/a -- package-internal. C3-7, C4-8 -> as any case (TC-1a2). A26 -> AC16 (the form by stage 4's road).
- free agent (once, this node): no -- a free agent meeting a missing or wrong case while analysing reds writes or fixes it, unmarked and mixed with the reviewed ones, in whatever form is at hand; the factory takes the project's form by stage 4's road, keeps the version G4.C judged, marks the analyst's case and lists it apart in the report the person approves, and skips the critic re-read by the owner's word (W-416JGZ): cost one report item.
- RULES headings walked: Refusals and doors -- none added. Text shown to a person -- the report item, no ids (C3-5 K3). Contracts -- fields emitted by `record.py add|revise` (existing). Identity -- `checks` ids resolved at store (existing). Delivery and reporting -- the verdict-meaning line above; delivery one road (F-TC2-4). Measurement -- none. Writing factory code -- one list in `docs_build.py`. Universality -- answered above; the form a default by stage 4's road. One action -- one writer per stage, one road for every live case and for its form. Continuity -- producers and empty outcome above. Changing the factory -- this walk.

## 2. Passages

**AC1** frame, 2a typed fields, case (applies after TC-1a TA2; Olds from TA2's New). Old: «written at `tests` by its case author, its one writer, who lands a supplied case first, C3-2; W-415JGZ)» New: «written at `tests` by its case author, its one writer there, who lands a supplied case first, C3-2; W-415JGZ; and after G4.C added or reworked at `reds` by the analyst, the `reds` performer, its one writer there, A26 STAGE 5; W-416JGZ)» and Old: «a case written or revised by a later stage keeps that stage in `stage`.» New: «a case written or revised by a later stage keeps that stage in `stage`; a rework from a later stage saves its file at a new `path`, so the row it supersedes keeps the judged file at its `path` with its `sha256`; the mark is derived from `stage` and `supersedes` (C3-5 facts), never written: a live row with `stage: reds` is the analyst's, created when its chain holds no `tests` row, else reworked, its judged version the chain's latest `tests` row; a live row of any other stage is listed by its stage, no analyst mark.»

**AC2** part3, C3-1 Delivers (applies after TC-1a TA4; Old from TA4's New). Old: «writer the case author;» New: «writer the case author at `tests`, the `reds` performer at `reds` (a case added or reworked after G4.C, A26 STAGE 5; W-416JGZ);»

**AC3** part3, C3-1 keys, K15 (applies after TC-1a TA5; Old from TA5's New). Old: «a `revise` of a case with `stage: reds` keeps both rows' `stage`.» New: «a `revise` of a case with `stage: reds` keeps both rows' `stage`; a `cases` row added by the `reds` performer accepted with `stage: reds`; its `revise` of a `tests` case with the file at a new `path` accepted, the superseded row's `path`, `sha256` and file unchanged (W-416JGZ).»

**AC4** part3, C3-1 test (applies after TC-1a TA6; Old from TA6's New). Old: «`cases` rows, their `sha256` and `findings.returns` (K15) | W-415JGZ, R11;» New: «`cases` rows, their `sha256` and `findings.returns` (K15) | W-415JGZ, R11; `cases` at `reds` {analyst add, analyst revise at a new path with the judged row kept} (K15) | W-416JGZ;»

**AC5** part3, C3-2 stage table, row `reds` (its first four cells; RD4 edits the outcome cell only; applies before the tests-row TR5, whose Old then matches inside this New). Old: «| reds | requirements, checks, tests, runs, results, evidence | reds, bugs, exits / runs, findings | red-analysis, bug |» New: «| reds | requirements, checks, cases, tests, runs, results, evidence | reds, bugs, exits / runs, findings, cases | red-analysis, bug |»

**AC6** part3, C3-2 Delivers, the two performers line (applies after TC-1a TA8; Old from TA8's New). Old: «the one writer of `cases`, first lands» New: «the one writer of `cases` at `tests` (at `reds`, after G4.C, the analyst adds or reworks cases itself, A26 STAGE 5; W-416JGZ), first lands»

**AC7** part3, C3-5 table, row `test_report`. Old: «Added after approval (late by frame 2a); Not critiqued;» New: «Added after approval (late by frame 2a); Cases by who wrote them (each live case by its title: written by the case author at stage 4 and judged at G4.C, or created or reworked by the analyst at stage 5 after G4.C, so marked, not critiqued as a case; a created one: no test automated from it (F-TC2-1); a reworked one: a link to the version G4.C judged, or "that version's file changed since", that version's open G4.C findings named, and its checks' tests named as automated from that version, not from this rework; a departure it declares listed under Departures from the approved plan as not critiqued; W-416JGZ); Not critiqued;»

**AC8** part3, C3-5 `docs_build.py facts`, lists. Old: «Not critiqued (late rows, frame 2c);» New: «Not critiqued (late rows, frame 2c); Cases by who wrote them (per live `cases` row: its `stage`; a row with `stage: reds` is the analyst's: `created` when its chain -- the row and the rows it supersedes -- holds no `tests` row, else `reworked` naming the chain's latest `tests` row -- the judged version -- with its `path`, `sha256`, `kept` when the file at that `path` hashes to it, else `changed` (an absent file `changed`), and `tests_from_judged`: the live tests its `checks` link to (`links`), automated from that version; a live row of any other stage: its stage, no analyst mark; W-416JGZ);»

**AC9** part3, C3-5 Who writes (applies after TC-1a2 TA18; Old from TA18's New). Old: «the case author the cases at stage 4 (C3-2; delivered as written, C3-7),» New: «the case author the cases at stage 4 and the `reds` performer those it adds or reworks after G4.C (C3-2, A26 STAGE 5; W-416JGZ; delivered as written, C3-7),»

**AC10** part3, C3-5 keys, after K9 (applies before the tests-row TR12, which anchors its K11 on this New's last sentence, the K10 key; its tail «no row id (K3; W-416JGZ).» stands nowhere else in part3 nor in any other New of this draft). Old: «a `confirmed` row no such question or pass names -> its state alone.» New: «a `confirmed` row no such question or pass names -> its state alone. K10 CASE-1 written at `tests`; CASE-2 added at `reds`; CASE-3 written at `tests`, revised at `reds` with its file at a new `path`; CASE-4 the same revised in place; CASE-5 written at `tests`, revised at `reds`, revised again at `tests` -> the facts list CASE-1 `tests`, no analyst mark; CASE-2 `reds` `created`; CASE-3 `reds` `reworked` naming its `tests` row with `kept` and `tests_from_judged` the tests its checks link to; CASE-4 `reworked` with `changed`; CASE-5 `tests`, no analyst mark; CASE-3 revised again at `reds` -> its judged version still its `tests` row; no `reds` case -> the list holds its stage-4 cases only; no `cases` row at all -> the item's empty words (K5); the `test_report` default form holds the analyst cases item, no row id (K3; W-416JGZ).»

**AC11** part3, C3-5 test. Old: «many-to-many traceability | plan 1в;» New: «many-to-many traceability | plan 1в; cases by who wrote them {stage 4, analyst created, analyst reworked with the judged file kept or changed and its checks' tests named, reworked twice, mixed chain tests-reds-tests, none} (K10) | W-416JGZ;»

**AC12** part3, C3-5 table, row `cases` (applies after TC-1a2 TA17; Old from TA17's New). Old: «per case, written at stage 4 by the case author (C3-2) and delivered as written (C3-7):» New: «per case, written at stage 4 by the case author or added or reworked after G4.C by the analyst (C3-2, A26 STAGE 5) and delivered as written (C3-7):»

**AC13** part3, C3-7 Delivers (applies after TC-1a2 TA20; Old from TA20's New). Old: «but cases: written at stage 4 by the case author in the form taken there (C3-2, the live `cases` rows and their files)» New: «but cases: written at stage 4 by the case author in the form taken there, or added or reworked after G4.C by the analyst in the form taken on the same road (C3-2, A26 STAGE 5; the live `cases` rows and their files)»

**AC14** part3b, C4-8 Delivers (applies after TC-1a2 TA21; Old from TA21's New). Old: «uploads the cases as the case author wrote them at stage 4 (the live `cases` rows' files in the form taken there,» New: «uploads the cases as written (the live `cases` rows' files -- the case author's at stage 4, or the analyst's added or reworked after G4.C, marked in the report she approves at G6.P, W-416JGZ -- in the form taken, at stage 4 or by the analyst on the same road,»

**AC15** part6, A26 Delivers STAGE 5, `red-analysis.md` (applies after RD-1 RD13; Old from RD13's New). Old: «a suspected product failure an explore look left `asked` (it writes no bug) is a place of yours, judged as a red;» New: «a suspected product failure an explore look left `asked` (it writes no bug) is a place of yours, judged as a red; CASES (W-416JGZ): the group's cases are past G4.C; a case your analysis shows missing or wrong (a manifestation or a neighbour no case walks, a step or expected result that hid the cause) you write yourself, never sent back to stage 4: a new one by `record.py add` in section `cases` (`checks` the live checks it walks, `path`, `form`, `place`), a rework by `record.py revise <case id>` with the reworked file saved at a new `path`, so the version G4.C judged keeps its own file and `sha256`; its form taken on stage 4's road (her word, else the project's form found, C3-6, else C3-5 `export-cases.md`; A32 L24), recorded in `form` the same way -- when its group's cases exist, their `form` is that road's result: take it; a form word given after stage 4 is re-laid at delivery for every case (C3-7); read factory/craft/test-case.md before your first case row (its self-check A32 L23; named, not loaded); a supplied case (`obtained_by`) is never reworked: add your own beside it; a departure from its approved check is a `deviation:` (A32 L15); a behaviour no live check covers gets no case: a late requirement (A3); no test is written for it here (F-TC2-1); no critic judges it: the report lists it marked created or reworked by you, not critiqued (C3-5);»

**AC16** part6, A26 project differs (applies after RD-1 RD20; Old from RD20's New). Old: «the bug's written form -> the project's template (A35 L8).» New: «the bug's written form -> the project's template (A35 L8); (W-416JGZ) an analyst case's form -> stage 4's road: her word, else the project's form found (C3-6), else C3-5's `export-cases.md` (A32 L24); its group's cases' `form`, when they exist, being that road's result; its file -> beside them, a rework at a new `path`; a project rule on who may change approved cases -> a knowledge entry `applies: reds` the stage follows, else this default.»

**AC17** part6, A26 free agent (applies after RD-1 RD21; Old from RD21's New). Old: «cost: up to five fields per red or draft, one `findings` row per draft.» New: «cost: up to five fields per red or draft, one `findings` row per draft. (W-416JGZ) A free agent fixes or adds a case it meets while analysing, unmarked among the reviewed ones; the card takes the case form on stage 4's road, keeps the version G4.C judged and has the report list the analyst's case apart, marked, so the person sees what no critic read: no worse.»

**AC18** frame, variety walk, axis 6 (applies after TC-1a2 TA28; Old from TA28's New). Old: «the form is taken at stage 4 by the case author (C3-2, each `cases` row's `form`)» New: «the form is taken at stage 4 by the case author, or at stage 5 by the analyst on the same road (her word -> the project's form found -> `export-cases.md`; the group's cases' `form`, when they exist, is that road's result; A26 STAGE 5, W-416JGZ) (C3-2, each `cases` row's `form`)»

## 3. Keys

New: C3-5 K10 (AC10; TR12's key becomes K11, anchored on AC10's last sentence). Extended: C3-1 K15 (AC3, TC-1a's key). Witness unchanged: C3-2 K1 (W1 green over AC5), C3-5 K3, K5. No key removed or renumbered.

## 4. Edges (invariant in brackets)

- the analyst adds a case -> its own row, `stage: reds`, listed created, not critiqued [W-416JGZ; one writer per stage].
- the analyst reworks a `tests` case -> a `revise`, the file at a new `path`; the superseded row keeps `path`, `sha256` and file; listed reworked with a link to the version G4.C judged and its checks' tests named as automated from that version [the judged version traceable by its row's `sha256`; P30].
- reworked in place -> the judged `sha256` still in the record; facts `changed`; the report says that version's file changed [never silent].
- reworked twice at `reds` -> the judged version is still the chain's latest `tests` row [chain over `supersedes`].
- a supplied case -> never reworked; the analyst adds its own beside it [R8: the supplier's words verbatim].
- a behaviour no live check covers -> no analyst case: a late REQ (A3), its check and case by A3's road at stage 4, judged at G4.C [no check after approval but by A3; P23].
- an analyst case departing from its approved check (a `mode: none` check walked, an obligation dropped) -> a `deviation:` row, listed under Departures as not critiqued [R3 of TC-1; nothing hidden].
- no case written at `reds` -> nothing owed, X1 reads required leaves only; the item lists stage-4 cases [AR-23].
- a `tests` shortfall after `reds` (A3) -> the analyst case is live: TA9 launches no author for its checks; the automator reads it; G4.C reads it as a late row by name; a G4.C finding about it relaunches the case author (R7 S3), whose revise at `tests` is listed by its stage, no analyst mark (CASE-5); no finding -> the `reds` row stays marked "not critiqued" [error toward under-claiming; F1].
- an analyst case file changed after its row -> TA29's door as for any case (the case author relaunched, one G4.C round, one `retry`); the revise row is listed by its own stage, no analyst mark [one road; F1].
- a G6 critic finding `about` an analyst case -> the existing road (an open finding -> shortfall to `reds`, C4-2 edge as A34 amends it); none is owed [frame 2c unchanged].
- delivery -> as any live case after G6.P, marked in the report she approved [one road; F-TC2-4].
- G4.C rounds spent (`to_report`) before `reds` -> the analyst may still add or rework; the report says "the version G4.C judged", never accepted, with its open G4.C findings named (AC7) [visibility; a report never changes a verdict's meaning].
- direct entry at `reds` (`tests` unentered) -> no stage-4 case; the analyst takes the form on stage 4's road itself (her word, the project's form found, the default); the case is created, listed, not critiqued [one road for the form; no debt on an unentered stage].
- a form word given after stage 4 -> the analyst still takes its group's `form`; delivery re-lays every case alike (C3-7) [one road].
- an analyst rework stales no test: no row's `from` names a case (TC-1a TA2: `from` is on the case) [AR-26].
- returns and `case_returns_max` -> none at `reds`: no automator there [R18 scope: stage 4].
- `comparison|night` -> the same; nothing asked [P8].

## 5. Tests per passage (strongest first)

- AC7, AC8, AC10, AC11 -> `factory/tests/test_docs_build.py` rows K10 {stage 4, analyst created, analyst reworked with the judged file kept or changed and `tests_from_judged`, reworked twice, mixed chain tests-reds-tests (CASE-5), none}, and C3-5's default-form test (every table item in its form) reds a `test_report.md` missing the item | W-416JGZ.
- AC1-AC4 -> `factory/tests/test_record.py` C3-1 K15 rows {analyst add at `reds`; analyst revise of a `tests` case at a new path, the superseded row's `path`, `sha256` and file unchanged} | W-416JGZ.
- AC5, AC6 -> `factory/tests/test_rows.py`: W1 green with `cases` in `reds`' reads and optional leaves (C3-2 K1); no row new.
- AC9, AC12-AC18 -> none: contract, delivery, page and frame text; witnesses C4-8 K3 (TC-1a2), C3-5 K10, the phase-5 manual walk; the form is seen by the person at G6.P.

## 6. Readers of every touched file

- Spec texts (frame, part3, part3b, part6): forge readers in READER_ROOTS less RECORDS: `forge/refs.json` (keys; none added or renamed) -- unchanged. The tests-row draft reads AC5's and AC10's News as TR5's and TR12's bases -- changes in that draft (its stream).
- `factory/data/stages.yaml` (C3-2 stream, AC5): readers `rows.py` (W1: `cases` read has the producer `tests`, the optional leave the reader `report`), `run_stage.py`, `context.py` (hands `reds` the live `cases` rows whole), `exit_check.py` (X1: required leaves only) -- code unchanged.
- `factory/data/record-schema.yaml`, `factory/tools/record.py` (C3-1): unchanged (no field, no refusal); `factory/tests/test_record.py` gains K15 rows (C3-1 stream).
- `factory/tools/docs_build.py`, `factory/templates/test_report.md`, `factory/tests/test_docs_build.py` (C3-5 stream, AC7, AC8, AC10, AC11): readers of the facts -- the report performer, `critic.py` (G6 reads facts, C4-2: code unchanged), `run_stage.py` (calls `facts`: unchanged); of the template -- `context.py` (prints the default form path: unchanged), C3-5's template test (changes in that stream).
- `factory/templates/export-cases.md`: unchanged (AC12 changes who writes, not the parts; AC15 reaches it by stage 4's road).
- `factory/craft/red-analysis.md` (A26 stream, AC15): readers `context.py` (pages whole), `pages_check.py` (C2-1), `critic.py` (none: `reds` has no critic), `forge/tools/carry.py` (`CRAFT`: file presence) -- code unchanged.
- Blind spots (critic readers-search line): Grep `(?i)stages\.yaml|red-analysis|test_report|docs_build|test-case|record-schema` over READER_ROOTS less RECORDS (`forge/` with glob `!{specs/**,owner-words.yaml,worklist.yaml}`, `factory/`, `.claude/`, `measure/tools/`, `.github/`, `CLAUDE.md`, `AGENTS.md`): 0 hits; positive control `(?i)gate-rules\.yaml|craft-pages`, same tool and glob over `forge/`: 12 hits in 5 files (`forge/budgets.json`, `forge/tests/test_budgets.py`, `forge/tests/test_carry.py`, `forge/tools/carry.py`, `forge/tools/size_ratchet.py`); reproduced by critic t-9842JGZ (spot-check 2). `factory/` at HEAD holds `RULES.md` and `data/secret-patterns.yaml` (Grep 0 hits there; TC-1a s6): nothing built reads these yet.

## 7. Forks (options; recommendation)

All four ruled (a) by the Lead (r1); kept for the record.

**F-TC2-1** an autotest for an analyst case (the Lead's fork). (a) None at stage 5 (drafted): a created case is listed "no test automated from it"; a reworked case's checks keep the tests automated from the judged version, named so in the report (F4); a later run automates it; P30 kept (no unprobed test claims proof); cost: what the analyst found stays manual this run. (b) The analyst writes the autotest at `reds` (its tools hold write and exec; `reds` already repairs tests under G5.4 entries): the test is unprobed and unjudged, listed "never probed" under Not proven as A34's "repaired after red, never probed"; cost: test code no critic reads, A26 and C3-5 lines and K rows added, X3 over the new file. (c) A shortfall to `tests` for that case: the automator writes the test, G4.C judges it and reads the case as a late row: judged, but a stage-4 relaunch and a critic round after `reds`, against the Lead's ruling for the case. Rec (a). Under (b) or (c): AC7's test clauses and AC15's "no test is written for it here" change.

**F-TC2-2** the analyst case and frame 2c's late rows. (a) Frame 2c unchanged (drafted): the case reaches G6.C by name as any late row; the G6 critic judges the report's account of it, not the case by A32 L23 (no `test-case` page in the `report` set), so the report marks it "not critiqued" as a case (W-416JGZ: after the critic's approval, marked and shown); a G6 finding about it takes the existing road (shortfall to `reds`). (b) G6.C judges it by A32 L23 (the page named to the G6 critic): critiqued, no new launch; cost: the report critic judges case craft, a shortfall to `reds` after the report; against the Lead's ruling. (c) Carve analyst cases out of 2c's naming: a branch for one row class, a one-road defect. Rec (a).

**F-TC2-3** keeping the judged version's bytes. (a) A rule in frame 2a and the page (rework at a new `path`); the record keeps the superseded row's `sha256`; the facts compare its file (`kept|changed`) for the person and the G6 critic (drafted): no refusal, minimal code. (b) `record.py` refuses a `revise` from another stage naming the superseded row's `path`, door "save the reworked case at a new path, then revise": bytes kept by code; cost: TA29's door (the case author's revise at a later stage) meets the refusal too, so TC-1a's TA12 K15 row and TC-1a2's L24 gain the new-path clause. Rec (a).

**F-TC2-4** delivery of an analyst case. (a) As any live case (drafted): uploaded after G6.P, marked in the report she approves; one road for every live case. (b) The judged version delivered, the analyst's only in the report: the destination gets a version the record marks superseded, two roads by writer. (c) Delivered only on her word per case: one more question per case. Rec (a).

## 8. Small choices closed

- No new record field: the mark is derived (`stage`, `supersedes`) by `docs_build.py facts`; `tests_from_judged` is a facts field, not a record field.
- The mark tied to the values `reds` and `tests` (F1 ruling), not to "another stage": a row G4.C judged after the analyst carries no analyst mark.
- `test-case.md` named by path in AC15 (A3's and A28's not-loaded road), not added to `reds`' craft set: no start-load growth on every `reds` launch (AR-11).
- Mark words: "created by the analyst" / "reworked by the analyst", "not critiqued"; "the version G4.C judged", never "accepted" (F5); the person reads a case by its title and a file link, never an id (C3-5 K3).
- Open G4.C findings named by the report performer from the `findings` rows it reads (`report` reads all live sections); no facts field for them.
- `cases` joins `reds`' reads and optional leaves, never its required leaves.
- C3-1 K15 extended (no new C3-1 key); C3-5 K10 new (Lead ruling F2 reversed 09.12.2026: TC-2 applies before TR12, which takes K11). The r0 premise "no C3-5 key above K9 in any draft" grepped `20261208-*.md` only; re-measured over `2026120[89]-*.md` (facts).
- AC10's New ends on the K10 key, one sentence whose tail «no row id (K3; W-416JGZ).» is in no other New here and not in part3 at HEAD (W-416JGZ 0 hits in part3; control W-353, 8), so TR12's anchor is unique.
- A35 L8's `manifestations.test` keeps naming a test, never a case.
- Passage ids AC1-AC18.

## 9. Seams, analogs, trail

- seam: TA29's hash door covers an analyst case unchanged (one road); its revise row is listed by its own stage (F1) -> TC-1a, no edit.
- seam: TC-1b J3 compares a case file to its live row's `sha256` at any later G4.C context; an analyst row carries its own (`record.py` at add and revise) -> TC-1b, no edit.
- seam: RD-1 RD13, RD20, RD21 are AC15-AC17's bases; RD4, AC5 and the tests-row TR5 edit the `reds` row: RD4 the outcome cell, AC5 the first four cells, TR5 the leaves cell -- AC5 before TR5 (TR5's Old then matches inside AC5's New: «reds, bugs, exits / delivery, runs, findings, cases»).
- seam: tests-row TR12 (C3-5 keys) -- AC10 before TR12; TR12 takes K11 anchored on AC10's last sentence; TR13's Old (C3-5 test) is disjoint from AC11's.
- seam: TC-1a2 TA28 is AC18's base; TA20, TA21 are AC13's, AC14's.
- analogs (not drafted, other zones): X3 over case files at stages 4 and 5 (whether a `cases` row's `path` counts as a reference; `estimate, not verified`: X3's reading in C3-3 not read) -> the Lead; TC-1a2 TA19 "the critic's word on it" for a deviation no critic read -> covered here by AC7's "as not critiqued", TA19 unchanged.
- Read (r0): the brief, W-415JGZ..W-417JGZ, seams R1-R18, TC-1a, TC-1a2, TC-1b, RD-1, RULES, factory-design.md, frame 1/2a/2c/3, part3 C3-2, C3-5, part3b C4-1, C4-2, A3, A12, A34, dispatch.py, refs.py (full list in r0, commit acbe1c8).
- Measured by the Lead after r1 (script, pattern `Old:?\s*«`): 21 Olds, each once in its named base (5 in part3, 16 in TC-1a, TC-1a2, RD-1); AC10's last sentence 0 in the parts; r0 Olds byte-identical.
