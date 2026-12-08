# Spec walk, phase 1a: result forms -- frame 2d, frame axis 6, C3-5, C3-7 (t-9592, designer draft r2)

Brief: plan `forge/specs/20261208-spec-walk-light-plan.md` v4 ("plan spec-walk": rulings А (forms are defaults), Б, Д, Е, Ж, З, И, kept-fixed table, W-374, decisions 1-10 of "Развилки первой фазы"); seams `forge/specs/20261208-spec-walk-p1-seams.md`; review `forge/specs/reviews/20261208-spec-walk-p1a-review.md` (t-9595); inventory `forge/specs/recon/20261202-t-9211-fixed-things-frame-c0-c3.md`; W-305, W-353. The Lead applies section 3 with p1b, p1c.

## Revision r2

Full rewrite. Plan decisions 2-6, 8, 9 and seams S1-S5, S7, S8 (S1, S2 as refined 08.12) are written as rules in 3.1-3.5 and 5; decisions 1, 7, 10, seams S6, S9-S12 are not this draft's. Per finding: "Fix round 2".

## 0. Manifest

- designer: forge/specs/20261208-spec-walk-p1a-result-forms-draft.md (fix round 2 of t-9592)
- owns of the apply step: `forge/specs/20261125-forge2-light-factory-spec.md` (axis 6, 2a "Readers:" and three state-table cells, 2c ORDER, 2d, section 3 rows D1, G6.1, G6.C, section 4 row C3-5, section 8 line), `forge/specs/20261125-forge2-light-factory-spec-part3.md` (C3-5, C3-7 bodies only)
- manifest-skip: test: -- spec text only, no factory code exists (`ls factory`: `RULES.md`, `data/`, review t-9595); the change check is the DoD
- DoD of the apply step: (1) `python -B forge/tools/refs.py check` green; (2) `grep -c -E '^### C3-[0-9] ' <part3>` -> 8, as before; (3) `grep -n "project differs:" <part3>` -> one hit inside C3-5, one inside C3-7 (others are p1c's cards); (4) `grep -n -E "40 lines|6144|2048|2 KB|5 items|5 bugs|15 then|15 plan rows|15 check rows|and N more|row budget|within_budget|export_md|fork Q" <frame> <part3>` -> no hit inside the passages of section 3; hits left are section 5 entries (C3-3 `within_budget`: p1c; C3-6 reader cells: p1b; frame row C4-8: phase 2); (5) before apply, each old quote of section 3 `grep -F -c` -> 1 in its file; (6) each invariant of 1.2 read against the applied text; (7) `python -B forge/board/check_coverage.py` passes.

## 1. Frame of this draft

### 1.1 Variety walk (frame section 1 axes)

- axes 1, 2, 5, 8, 11, 12: not touched; no key read here names a language or a project.
- axis 3: not touched (ruling Е is phase 2, C4-4). axis 4: not touched; `readiness` stays a field the facts read.
- axis 6 (delivery targets): CHANGED -- form and place of every result kind become defaults (ruling А); 3.2.
- axis 7 (stand, permissions): not touched; a result place inside the roots the person granted follows the project's way without a question; outside them it is the person's (decision 8, S2 as refined), else the 2e road.
- axis 9: stops and four question forms stay; the waiver (`stops_waived`, S1) is p1c's text; a waived stop's document is still written, critic-read, D1-checked (2c ORDER).
- axis 10: not touched -- `doc_language` only by the person's word (A6); the code-built fallback line goes.
- axis 13: kept -- no word, no project form -> the default form and place.

### 1.2 Invariants touched and the change check of each

- AR-29, P27 (code: shape, joins, presence; meaning: the critic): KEPT -- code no longer counts or fills; agreement is the critic's. Check: no predicate in 3.5 reads document text; D1 reads a row, a file and its hash.
- Frame 2c invariant ("the person never sees a document the critic has not seen"): KEPT, now checkable -- D1 hashes the file against the critic's `doc_sha256`. Check: 3.5 D1; 1.3.
- P21, P9, P18, P20, AR-27, AR-28 (kept-fixed content rows): KEPT in any form, written even when the form lacks them; nothing factory-made injected (P9). Check: C3-5 "Content held in any form", edges.
- P24 and every default-form item: KEPT -- old C3-5 table items, bug form, C4-8 export items; only budgets go. Check: 3.3 table vs the old table and C4-8 Delivers.
- AR-1 (variety in data): KEPT -- default forms and `md` row are data; no language or project name in code.
- AR-4 (relative paths): KEPT -- `docs_place` and delivery paths relative to the project root.
- AR-16, D3 (text to the person via `ask.py`, citing ids): unchanged.
- AR-23 (empty outcome): KEPT -- facts print `empty-outcomes.yaml` words, `not recorded: <section>`.
- X5, frame 2e (outward): unchanged -- outside the roots, `outward: true` or publication needs the person's permission; comparison and night unchanged (ruling Ж).
- factory/RULES.md, Universality across projects (forms are defaults; two questions per node): APPLIED in C3-5, C3-7. Check: DoD (3).
- factory/RULES.md, Text shown to a person, Delivery and reporting (three verdict words; "Left with you" whole): kept -- facts compute, the critic checks.
- factory/RULES.md, One action one way (one artifact, one writer): document -> performer; facts -> `docs_build.py`; rows -> `record.py`; read version -> `critic.py`; no second road for cases and bugs (decision 3).

### 1.3 Direction of error and adversarial inputs

D1 turns from a size check into the gate of the order invariant; the critic takes agreement from code. Direction: toward a debt -- no live `delivery` row, no file at `path`, or a file sha256 at the check unlike the critic's last `doc_sha256` on it: debt, never `met`. Refused: an edit after the last critic round, with or without a new row (D1 hashes the file); a performer's `add` of a critic round row (only via `critic.py`; S3); a `docs_place` or `path` outside the roots (2e, X5); a `delivery` target with no C3-7 row (counted outward: X5, a waived G6.P still asked); a hand-edited facts file (rewritten each `facts` call; the critic reads the file of the printed sha256); a document saying `passed` where facts say `evidence missing` (critic, G4.C/G6.C).

### 1.4 Checks added or altered (owner, class)

| check | owner | class |
|---|---|---|
| D1: due document present (live `delivery` row + file); at G3, G4, G6 file sha256 = critic's last `doc_sha256` | data (code) | presence, xref |
| G6.1: D1 for `test_report` | data (code) | presence |
| document agrees with its facts | judgment (critic; Lead/person tier accepts) | judgment (P27) |
| kept-fixed content rows hold in the chosen form | judgment (critic) | judgment (P27) |
| `docs_place` or a delivery place outside the write roots; a target with `outward: true` or no row | data (code), X5 unchanged | safety |
| D2 | data, unchanged | xref |

## 2. Rulings, one row per t-9211 row of these cards

| key (`t-9211 / ...`) | ruling | outcome | text |
|---|---|---|---|
| Frame 2d / documents | А; kept-fixed "stops" | document per stop stays; form, place: word -> found form -> default | 3.1 |
| Frame 2d / templates | А | default forms, never filled by code | 3.1, 3.3 |
| Frame 2d / budgets | А, decision 2 | removed | 3.1, 3.5 |
| Frame 2d / forms | kept-fixed "stops" | four forms stay; `bug_or_not` body by А | 3.1 |
| Frame 1 / axis 6 | А | `accept_target` -> default row; unknown -> preview + authorized tool | 3.2 |
| C3-5 / templates | А, З | performer writes; `docs_build.py` gives facts | 3.3 |
| C3-5 / manual_pass_report | А, Е | evidence inline or linked by the project's way, tool-recorded (P26) | 3.3 |
| C3-5 / trace outcomes | А (class O, not И) | facts keep factory words; unknown never passed (AR-27) | 3.3 |
| C3-5 / bug form | А | project template wins; `bugs` fields, G5.3 stay | 3.3 |
| C3-5 / budgets | А, decision 2 | removed; D1 = presence + version | 3.3, 3.5 |
| C3-5 / language | kept-fixed language | `doc_language` stays; fallback line goes | 3.3 |
| C3-5 / export | А, З, decision 3 | templates -> default forms; `export_md.py` leaves | 3.3, 5 |
| C3-7 / `md` target | А | default row; `tool:` leaves | 3.4 |
| other way / C3-7 edges | kept | + project place under the roots not outward | 3.4 |
| other way / C3-5 language fallback | superseded | -- | 3.3 |

Ruled elsewhere: 2a evidence folder (`evidence_place`, S2, p1b); C3-6 `accept_target`, absent "evidence folder, report folder" (p1b); G5.3 (p1c); G6.P (stays; S1 (a)).

## 3. Changed passages (old quote -> full new text)

### 3.1 Frame 2d (file: `20261125-forge2-light-factory-spec.md`, section 2d)

Old: the three bullets from "- Documents, closed: `understanding`, `test_plan`" ... to "absent record section: \"not recorded: <section>\"." The heading line stays.

New:

- Documents shown at stops (which document at which stop is fixed by the stage rows; the form is not): `understanding`, `test_plan`, `manual_pass_report`, `test_report`, `retro` (F3). Fields: `id`, `when`, `from`, `default_form` (`factory/templates/<id>.md`), `language` (F4), `required`. `understanding` places every requirement in checking / not checking (D2). Every form is a default, never a requirement on the project (factory/RULES.md, Universality across projects): no form is filled by code; no document or form has a line, row or byte limit; counts are always shown and a row awaiting the person's decision is never hidden (W-353).
- Question forms, not documents: `critical`, `approve`, `bug_or_not`, `conductor`. `bug_or_not` body: written by the `reds` performer from the bug-draft rows, every draft awaiting G5.P whole; default form `q-bug-or-not.md`; manual fails attach `manual_pass_report` (F2).
- Each document is written by its stage performer in the form and place C3-5 orders (the person's word -> a project form found -> the default; place key `docs_place`); the form taken is recorded in its `delivery` row (C3-1), never as a line in the document. `docs_build.py facts` gives numbers, links and whole lists from the record; the critic judges the document agrees with them (P27); D1 checks presence and that the file shown is the one the critic last read. Every text to the person via `ask.py`, citing only document and form ids (D3). Writers C3-5, C4-3 (forms). Empty section: own words, never omitted; absent record section: "not recorded: <section>".

### 3.2 Frame section 1, axis 6

Old: "- axis 6: delivery targets by result kind" ... "name what was actually delivered."

New:

- axis 6: held by key|table -- destination and form per result kind (cases, bugs, report, person documents): key `accept_target` (C3-6: the person's word, or the project's own way found by the performer -- its case manager, tracker, report folder) and key `docs_place` for documents -> the default `md` row (C3-7) and default forms (C3-5); the run names, per result kind, which it took. Unknown target -> keep the `md` preview and use any authorized project tool; a target row with `outward: true` (C3-7), a place outside the write roots or any publication -> the 2e road and X5 (a person's permission; never in comparison or night); the `md` preview is not outward. Name what was actually delivered, where.

### 3.3 C3-5 Person documents; templates (file: `...-part3.md`)

Old: from "- Delivers: `person-docs.yaml` (frame 2d fields)" to the end of the C3-5 test line "... language fallback, template names) | plan 1в, frame 2d; battery on author fields (huge, nested markdown, non-UTF-8, empty) | rule 11." The heading and the `- amended by:` line stay byte-identical.

New:

- Delivers: `person-docs.yaml` (frame 2d fields) and `factory/templates/`: one DEFAULT FORM per document, for the `bug_or_not` body and per delivered result, a Markdown skeleton holding the items below. A default form is printed to the performer by `context.py`, never filled by code, never a requirement on the project; no document or form has a line, row or byte limit (W-353; plan spec-walk ruling А).

| doc | from (record) | default form items |
|---|---|---|
| understanding | sources, understanding, requirements, questions, assumptions, findings | Sources (read, unavailable + tried, gave no requirements); Why this change; How understood; What we check (row per requirement + source kind); What we do not check and why; What else may be affected; Contradictions; Blocking questions; count line |
| test_plan | understanding, requirements, checks, findings `about: plan:<s>`, questions | Goal and depth; Pyramid decision per level (`levels`, C3-1); Checklist by level (row per check: what, requirement, breaks, impact, mode, level); Techniques; Seams; Requirements without a check + reason; Non-functional; Regression or "no regression: why" (P24); Environment; What you decided; Questions to the team |
| manual_pass_report | checks (mode manual), results, evidence, runs | Count passed of planned; per case: expectation verbatim, how it was + source or "not recorded in requirements", what the agent saw, outcome, screenshots inline (relative paths, before/after); "executed by agent, no evidence: why" |
| test_report | all live sections, passes, delivery preview | Look first (brief); Change; Verdict (three outcomes, P21); Proven; Checked by hand (link to manual_pass_report); Product bugs; Tests the critic did not accept; Left to you (`readiness`, `executable_where`, regression); Open questions; Skipped by plan; Not proven; Coverage level x mode; Readiness per requirement; What you decided (verbatim); Added after approval (`seq > approved_plan_seq`); Not critiqued; Reasons (with `reason_verdicts`, N7) and passes by name; Goes outward (C3-7 preview); Factory defects; Appendix traceability |
| retro | - | F3 (a): row `required: false`, `when: none`, no default form; F3 (b): plan 1в section 5 |
| `bug_or_not` body (`q-bug-or-not.md`) | bug-draft rows | per draft: what broke, expectation + source, fact, evidence path, repro, origin (plan V26), options with cost; every draft awaiting G5.P; manual fails attach `manual_pass_report` (F2 (a)) |
| cases (`export-cases.md`) | checks, links, tests | per check: requirement, level, mode, obligations with their Then; per obligation the linked tests; reverse index: per test the obligations it serves |
| bugs (`export-bugs.md`) | bugs | per bug draft the `bug_or_not` fields above |

- The items are content, not a layout: the form taken orders, names and merges them its own way; an item it has no place for is added in its style.
- Who writes: the stage performer its document, the `reds` performer the `bug_or_not` body, the delivering performer cases and bugs (C3-7), as author text in the form taken in this order: the person's word on the form (a knowledge entry citing her answer, C3-6; plan spec-walk ruling Б) -> a form the project keeps, found by the performer (its report or bug template, earlier stories' documents), followed without a question -> the default form. The form taken is the `form` field of the document's `delivery` row (`word:<answer id>|project:<path>|default`); nothing is added to the document for it: a project form followed exactly gets no factory line or id (P9, W-353); the document may say in its own words which form it follows. A project way that forbids a content row below is asked, with its reason (factory/RULES.md: a question, never a refusal, never a silent adoption).
- Where: key `docs_place` (C3-6; default `<story>/docs/`): a documents folder the performer finds inside the roots the person already granted (`repositories`, `work_root`) is the project's way, followed without a question and recorded `found:<how>`; a place outside those roots is the person's only (one question; the default used until she answers), and a write there takes the 2e unknown-root road; file name in the form's style, default `<id>.md`; relative to the project root (AR-4). The performer records a `delivery` row through `record.py` (`target: person`, `doc`, `path`, `form`; `record.py add` computes `sha256` from the file; fields per C3-1) when the document is written and after any change; D1 never trusts that hash, it hashes the file at the check.
- `docs_build.py facts --story <s> (--doc <id> | --form bug_or_not) [--group <g>]`: reads the live record through `record.py load` and key `docs_place`, writes `<story>/facts/<id>.yaml`; stdout only `ok <path> <sha256>`. Facts per document: the numbers (requirements by placement and source kind; checks by level x mode; obligations by outcome from `passed, bug, waiting, blocked, not_run, unreachable, deferred, not_planned`), the three-outcome verdict computed as before (P21), links (row ids; run and evidence paths relative to the project root), the document's place, and these lists, each whole: Not proven; Left to you (`readiness`, `executable_where`, regression); Not critiqued (late rows, frame 2c); Added after approval (`seq > approved_plan_seq`); Open questions; What you decided (verbatim); Reasons with their `reason_verdicts` and passes, by name; rows awaiting the person's decision; Factory defects; Goes outward (per result kind, C3-7); traceability, one row per (requirement, obligation) with each linked test and outcome, many-to-many kept (an obligation with three tests is one row listing three; a test serving two obligations appears in both). For `bug_or_not`: per bug draft its record fields. No form, no wording, no count of lines or bytes. Facts are a working file the person never gets (plan 1в issue rule 1); performer and critic read them.
- Content held in any form (kept-fixed table; judged by the critic, P27): the three outcomes and Left to you whole (P21); no factory names or ids in what the person reads (P9); no money figure (P18); was -> is in an expectation question (P20); the unknown named, never shown as passed (AR-27, AR-28); in `understanding` every requirement placed in checking / not checking (D2, code xref over record rows, unchanged); a row awaiting the person's decision never hidden; each row written even when the form taken has no place for it.
- Order (frame 2c, kept, for a waived stop too): the document exists before the exit rules end; `docs_build.py facts`; the critic reads document and facts and records the file's sha256 (`doc_sha256`, C4-2); each fix round the performer revises, facts are rewritten, the critic re-reads; `after_critic` D1, G6.1; then the stop (waited on, or passed by the person's waiver, frame 2a `at_stop`; a waived G6.P is skipped at the report and the stop comes back at the story's first outward write: hook `outward_write` (X5) sees every outward write -- tracker, case manager, MR, push, publication (frame 2e) -- stops there and shows the person the critic-seen report with the permission question, a stop never waived; S1). Code never judges agreement.
- owns: C:/QAFactory/forge2-repo/factory/data/person-docs.yaml, C:/QAFactory/forge2-repo/factory/templates/, C:/QAFactory/forge2-repo/factory/tools/docs_build.py, C:/QAFactory/forge2-repo/factory/tests/test_docs_build.py
- deps: C3-1 (`load`, `delivery` row, the critic round's `doc_sha256`), C3-2 (`context.py` prints the default form, the form taken, the facts path), C3-6 (`docs_place`, `doc_language`, `stops_waived`, form entries), C3-7; F1, F2, F3, F4, F13; N4 (facts before the critic, rewritten each fix round), N2 (checklist and report read `expectations`).
- keys: K1 every number in the facts equals a count over the live record; K2 stale and superseded rows never in the facts; K3 a default form holds no factory field, file, tool or row id (template test, F13 (a)); K4 every requirement placed in check / not check in the `understanding` facts (D2 view); K5 empty section -> its words, absent -> `not recorded: <section>`, never omitted; K6 300 requirements -> facts whole, every row listed, no refusal; K7 missing evidence file -> `evidence missing: <id>`, never `passed`.
- project differs: document form -> the person's word, else the project's form found, else the default; recorded in the `delivery` row, not the document. Place -> `docs_place`: a folder found inside the granted roots followed without a question, a place outside them only by the person's word, else `<story>/docs/`. Length -> no limit. Language -> only the person's word (`doc_language`, A6); default English, printed. Bug and case form -> the project's template, else `export-bugs.md` / `export-cases.md`; the record's `bugs` fields stay. Outcome words -> the project's may stand in the document, facts keep the factory's. Severity words -> the project's (ruling Д; A35, phase 4). Evidence inline or linked -> the project's way, still tool-recorded (P26, ruling Е). Document per stop -> fixed by the stage rows; a stop waived by the person's word (`stops_waived`) keeps its document, critic and D1. `person-docs.yaml`, facts file: n/a -- package-internal.
- free agent: no -- the performer writes as a free agent would, in the project's form and place at any length; code adds what a free agent counts by hand (numbers, verdict, unverified lists, traceability) and the version check keeping the critic before the person; nothing refused for form or size.
- third question (`docs_build.py`): a small helper of the record form -- numbers, links and whole lists, the reference the critic checks the document against (P27); it no longer builds, cuts or counts a document (plan spec-walk ruling З, W-353).
- edges: a project form followed exactly -> no factory line, field or id injected (W-353, P9); a project form missing a kept-fixed content row (P21, P9, P18, P20, AR-27) -> the row still written, in its style; any length -> never cut, never a debt; the document edited after the critic's last round -> D1 unmet, the stop not reached until the critic re-reads the file (frame 2c; with rounds spent the re-read still runs, findings to the report); `doc_language` not `en` -> written in it, default headings translated by the performer; a found form in another language -> its structure, the text in `doc_language`; the person's word vs a found form -> the word; two project forms found -> the one in current use, both named in a `findings` row; a found folder inside the granted roots -> used, no question; a found folder outside them, no answer yet -> default place meanwhile, work goes on; comparison and night -> default place under the clone's `work_root`, the project place named in the report; a document outside `<story>/` -> evidence links relative from its place; record section absent -> `not recorded: <section>`; evidence missing -> `evidence missing: <id>`; no bug drafts -> no `bug_or_not` body (C4-3); facts before the stage ran -> what is recorded, `not recorded` lines, never a refusal.
- test: `factory/tests/test_docs_build.py` one table, strongest first: facts numbers and verdict equal the record | P21, frame 2d; lists whole at 300 rows | W-353; stale and superseded out | frame 2a "Derived"; empty, absent, evidence missing | AR-23, AR-28; many-to-many traceability | plan 1в; default forms hold every table item, no factory name | F13 (a); battery on record author fields (huge, nested markdown, non-UTF-8, empty) | rule 11.

### 3.4 C3-7 Delivery targets (only `md`) (file: `...-part3.md`)

Old: from "- Delivers: `delivery-targets.yaml`, one row" to "- test: rows in `factory/tests/test_rows.py` | frame 4 index; frame 2e, axis 6." The heading stays ("only `md`" stays true of the bundled rows).

New:

- Delivers: `delivery-targets.yaml`, one DEFAULT row: `id: md`, `writes: [cases, bugs, report]`, `where: <work_root>/stories/<id>/delivery/md/`, `outward: false`, `preview: true`, `forms: [export-cases.md, export-bugs.md, test_report.md]` (C3-5 default forms). A default per result kind, never a requirement on the project: destination and form are key `accept_target` (C3-6: the person's word, or the project's own way found by the performer and recorded `found:<how>` -- case manager, tracker, report folder; an outward one still needs X5's permission) -> this row. The performer writes each result itself in the form taken (no export tool: plan spec-walk ruling З) and records a `delivery` row per result through `record.py` (`target`, `path` or receipt, `form`; `sha256` by `record.py add`; fields per C3-1). The run names, per result kind, which it took. Every target row carries `outward` (true when the write leaves the roots the person granted or publishes: tracker, case manager, MR); it is the one outward test: the `md` preview is not outward; a project folder inside the granted roots is recorded as target `md` with its found `path` (not outward); a `delivery` row naming a target with no row counts as outward. Readers: `docs_build.py facts` "Goes outward" (C3-5), `exit_check.py` X5 (`outward: false` needs no permission), `run_stage.py` (a waived G6.P comes back at the first outward write, X5 hook `outward_write`; S1, C4-1 amend by p1b), `context.py` (destination per result kind, C3-2), key `accept_target` (C3-6; readers `docs_build.py`, `exit_check.py`, `context.py`).
- owns: C:/QAFactory/forge2-repo/factory/data/delivery-targets.yaml
- deps: C3-1, C3-2, C3-5, C3-6.
- keys: K1 `rows.py load()` reads the row; K2 W1 finds a reader for each field; K3 no field names a tool; K4 a row without `outward` read as `outward: true` (asked, X5) and named by W1.
- project differs: destination per result kind -> `accept_target` (word or found way), else `md` under `<work_root>/stories/<id>/delivery/md/`. Form of cases and bugs -> the project's template, else the C3-5 defaults. Which results are delivered -> the person's word or the project's way (no case export kept -> none, said in the report). Unknown target -> `md` preview kept and any authorized project tool. `delivery-targets.yaml`: n/a -- package-internal.
- free agent: no -- a free agent delivers where and how the project delivers; the factory does the same, keeps a local preview, and adds only the permission gate for outward writes (X5, safety) and a record of what went where.
- edges: an unbundled target can be reached by the project's authorized tool using the same delivery contract, with a local `md` preview. The agent can use a new source or target as soon as it has the applicable access and a way to work with it. A project place under the write roots -> used, not outward, paths relative (AR-4); outside them or any publication -> the 2e road and X5. The report gives each result its destination, actual receipt or reason it was left undelivered. After an ambiguous write, reconcile at that destination before retrying. Comparison and night -> no outward target, `md` under the clone only, the rest named in the report (frame 2e, P8). Phase 7 tests simultaneous typed targets, a reachable unbundled target and an unavailable destination that leaves the rest of the work usable.
- test: rows in `factory/tests/test_rows.py` | frame 4 index; frame 2e, axis 6.

### 3.5 Dependent passages in the frame (plan decision 5: the class held here)

- Frame 2c ORDER. Old: "ORDER at G3, G4, G6: `exit` rules -> `docs_build.py` preview" ... "Critic-less stop (stages 1, 2, 5): `exit` rules -> build -> `after_critic` (D1) -> stop." New: "ORDER at G3, G4, G6: `exit` rules (the stage's document is written by then) -> `docs_build.py facts` (none without a document) -> critic, reading the document file and its facts; its round row holds that file's sha256 (`doc_sha256`) -> fix rounds (the performer revises the document, facts are rewritten, the critic re-reads) -> `after_critic` rules incl. D1, G6.1 on the file as it is at the check -> person stop; a failure there: fix round + re-read, never a silent rewrite. Critic-less stop (stages 1, 2, 5): `exit` rules -> facts -> `after_critic` (D1, presence) -> stop." The sentence "Invariant: the person never sees a document the critic has not seen." stays.
- Frame 2a state table, row `in_critic`, When cell. Old: "`exit` rules met, preview built, stage has a critic". New: "`exit` rules met, document written, facts given, stage has a critic".
- Row `fix_round`, Move cell tail. Old: "no critic: relaunch with the person's words, rebuild -> `at_stop`". New: "no critic: relaunch with the person's words, the performer revises the document -> `at_stop`".
- Row `at_stop`, When cell (p1c rewrites this row's Move cell; the strings are disjoint). Old: "rules met, document built, stage has a stop". New: "rules met (D1 incl.), document written, stage has a stop".
- Frame 3 row D1. Old: the one line starting "| D1 | document and form budgets;". New: "| D1 | each due document or form present: a live `delivery` row `target: person` for it and its file at `path`; at G3, G4, G6 also the sha256 of the file at the check equals the `doc_sha256` of the critic's last round on that document; `after_critic` (2c ORDER) | docs | data | presence, xref | debt |".
- Frame 3 row G6.1. Old: the one line starting "| G6.1 | report built by `docs_build.py`". New: "| G6.1 | D1 for `test_report`; `after_critic` | delivery | data | presence | debt |".
- Frame 3 row G6.C, reads cell. Old: "record, report preview". New: "record, report and its facts".
- Frame 2a "Readers:" line. Old: "- Readers: `context.py`, `exit_check.py`" ... "`export_md.py`, `dashboard.py`." New: "- Readers: `context.py`, `exit_check.py`, `world.py`, `docs_build.py`, `run_stage.py`, `critic.py`, `ask.py`, `dashboard.py`."
- Frame section 4, row C3-5. Old: "| C3-5 | Person documents; templates incl. `q-bug-or-not.md`, C4-8's |". New: "| C3-5 | Person documents; templates: default forms incl. `q-bug-or-not.md`, `export-cases.md`, `export-bugs.md` |" (rest of the row unchanged; the name keeps the heading's words).
- Frame section 8. Old: "- `q-bug-or-not.md`, export templates in `factory/templates/` (C3-5)." New: "- `q-bug-or-not.md`, `export-cases.md`, `export-bugs.md` and one per document: default forms in `factory/templates/` (C3-5), never filled by code."

## 4. The third question

`docs_build.py`: a helper, shrinks to `facts` (3.3). `export_md.py` (C4-8): neither gate, safety nor helper; leaves (ruling З, decision 3); its items stay as C3-5 default forms; C4-8 body: phase 2 (5).

## 5. Amends entries in other files

"Facts item" = into `docs_build.py facts` and the content the critic judges; "default-form item" = an item of the 3.3 table.

| card (file, phase) | fixes in C3-5 / 2d / C3-7 | required change |
|---|---|---|
| A2 (part4, 2) | "Where tests go"; `sets_keys` | default-form item (ruling Г); `sets_keys` stays |
| A3 (part4, 2) | "Requirements added after the understanding"; "Added after approval" | facts item; "rebuilds the report" -> the performer revises it |
| A4 (part4, 2) | "exploration: goal and time cap"; "Looked at beyond" + count | facts item (count by code); default-form item |
| A5 (part4, 2) | 2d file + chat text from the same rows; sections; edge "over 40 lines"; K byte-equal build | 40-line edge, byte-equal build go; sections -> default-form items; D4 rows-file road stays |
| A6 (part4, 2) | `docs_build.py --chat --lang`; `templates/<chat_language>/`; fallback | chat text by the performer in `chat_language`; template fallback only for launcher-built question forms (C4-3) |
| A7 (part4-2, 2) | "Proven", "Left to you" | facts items |
| A22 (part4-2, 2) | "Proven" shows inversion probes apart | facts item |
| A36 (part4-3, 2) | "Looked at beyond" + `stale: <why>` | facts item |
| A27 (part7, 2) | thin node = `test_report` template, section list; tail marker | thin node = `person-docs.yaml` row, default form, `facts`, D1; sections = default-form items; no tail marker |
| A24 (part5, 3) | "Looked at beyond the requirements" | facts item |
| A25 (part5, 3) | manual_pass_report per case; Left to you; `unclear`; C4-8 | default-form items; facts items; C4-8 as below |
| A26 (part6, 3) | "Looked at beyond" per place; C3-5 row budget | facts item; row-budget line goes |
| A28 (part8, 3) | "Product bugs"; `no test: <why>` | facts item; default-form item |
| A29 (part8, 3) | "Factory defects" `unprotected` | facts item |
| A30 (part8, 3) | cut rule, `tail_by`, D1 surplus; "Cost"; "Not proven" | cut rule, `tail_by`, D1 surplus go; "a row she must decide on is never hidden" stays (facts list, content row); "Cost" a facts item |
| A33 (part10, 4) | Not proven: obligations of the two new reasons | facts item |
| A34 (part10, 4) | "repaired after red, never probed"; Not critiqued + notes | facts items |
| A35 (part10, 4) | `export-bugs.md` + severity; Left to you four kinds; P21 by code | default-form items (severity: ruling Д); facts items; P21 by code kept |
| C4-8 (part3b, 2) + frame row C4-8 | `export_md.py` by two templates; row Owns `f/tools/export_md.py` | the tool leaves (decision 3); cases and bugs by the performer (C3-7), items in C3-5; the phase-2 writer of the C4-8 body sets the frame row's Owns to what the body keeps; id and name stay |
| C4-3 (part3b, 2) | `bug_or_not` body by `docs_build.py`, 40 lines, 5 bugs | written by the `reds` performer, every draft whole; waiver lines per S1 (p1b) |
| C4-1 (part3b, 2) | `docs_build.py --preview` before the critic | `docs_build.py facts` once the document exists; waiver move per S1 (p1b) |
| C4-2 (part3b, 2) | critic reads the built preview | this line, written here (S3): "C4-2: `critic.py` reads the document file at its `delivery` row's `path` and its facts; on the `critic_findings` round row of that document it writes `doc_sha256`, the sha256 of the file it read -- one round row per document read, a finding or none; a re-read of a changed document is a new round row; it judges that the document agrees with its facts and holds the kept-fixed content rows (P27, G6.C)." |
| C4-4 (part3b, 2) + frame 2a heading | evidence folder fixed at `<story>/evidence/` | evidence under key `evidence_place` (S2; readers `evidence.py`, `context.py`); the 2a heading stays (its folders are the defaults) |

Phase-1 siblings, cited, not written here: C3-1 `delivery` fields (`target`, `doc`, `path`, `form`, `sha256` by `record.py add`), `doc_sha256` only via `critic.py` (S3, p1c); C3-3 `within_budget`, `built_after_last_fix` leave, `doc_seen` reads those fields, ORDER copy -> 2c (S5, p1c); C3-2 `context.py` prints form taken, facts path, destination per result kind (S7, p1c); C3-6 rows `docs_place`, `evidence_place` (S2), readers of `accept_target`, `doc_language` (S8): p1b; C3-8 readers "`docs_build.py` checklist and report" -> "`docs_build.py facts`" (p1c; no seam, the Lead routes it). A20 (part4-2) cites the C3-5 F2 line: phase 2.

## 6. Forks (questions for the Lead)

- none open (round 4: Q1, Q2 closed by S3, S4).

## 7. Small choices closed

- Template file names stay: A25, A28, A35 cite them.
- Facts path `<story>/facts/<id>.yaml` whatever `docs_place` is (no working file in a project folder); stdout `ok <path> <sha256>`.
- Outcome words stay in the facts (ruling И); the document may map them.
- Field `template` -> `default_form` (sole reader the 2d line, review t-9595).
- No `templates/<lang>/` for documents; the performer translates headings.
- C3-7 `forms` holds file names only.

## 8. Readers of the changed files

Readers list of attempt 1's brief (`python -B forge/tools/dispatch.py context --all --owns <the spec files>` -> `forge/board/plan.json`, `forge/refs.json`), answered:

| reader | reads | answer |
|---|---|---|
| `forge/board/plan.json` | card ids and headings | unchanged (the C3-5 index name keeps the heading's words) |
| `forge/refs.json` | spec keys | unchanged; DoD (1) |
| `forge/board/check_coverage.py` | `^### ([AB]\d+|C\d+-\d+) ` over `*light-factory-spec*.md` | unchanged; DoD (7) |
| sibling drafts p1b, p1c (records) | the same two spec files | disjoint passages; the one shared line (2a `at_stop`) is edited in disjoint cells (3.5) |
| factory files of these cards (`person-docs.yaml`, `templates/`, `docs_build.py`, `delivery-targets.yaml`, `export_md.py`) | -- | none exist yet; their readers change in the streams of section 5 |

Blind spots: Grep -i `light-factory-spec|docs_build|export_md|person-docs|delivery-targets|docs_place|doc_sha256`, glob `!forge/specs/**` -> 136 hits, 9 files; in `READER_ROOTS` less `RECORDS`: `plan.json` 97, `refs.json` 12, `check_coverage.py` 1; else `README.md` 1, `owner-words.yaml` 16, `worklist.yaml` 1, `logs/journal/` 8. `factory/`: 0. Control, same tool and flags, `docs_build` over `forge/specs/2026112*-spec*.md` -> 63 hits, 11 files.

## 9. Contradictions noticed in the brief

- Headings C3-7 "(only `md`)" and 2a "beside `docs/`, `evidence/`" stay (non-goal) while bodies admit project places; read as the bundled defaults.
- S2 makes `docs_build.py facts` a `docs_place` reader: facts carry the document's place (3.3).
- Edge "D1 refuses": D1's kind stays `debt`; the stop is not reached while it is open.

## 10. Reading trail

- Read whole: r1 draft; review t-9595; seams file (S1, S2 re-read after the refinement); plan sections "Вопросы владельцу", "Ответы владельца", "Развилки первой фазы".
- Read in ranges: frame 2a-2d (incl. state table), section 3 rows G4.1-W1, section 4 index; part 3 C3-5, C3-6, C3-7; part 3b C4-8; p1c F14-F17 and its `G6.C|G6.1|D1|C3-5|C3-7` hits; p1b hits `accept_target|doc_language|C3-5|C3-7|export_md`; `dispatch.py` `READER_ROOTS`, `RECORDS`.
- Measured with Grep: old quotes of the new 3.5 rows (state cells, G6.C cell, index rows C3-5, C4-8, section 8 line) -> 1 each in the frame; the C3-5 test-line tail with "plan 1в" -> 1 in part 3; part 3 `docs_build|export_md|within_budget|built_after_last_fix` -> 9 lines, each placed in 3.3, 3.4 or 5; the section 8 search; size (below). Old quotes kept from r1: 1 each per review t-9595.
- Not read: parts 2, 2b, 4-10 bodies (section 5 as in r1); `forge/PRINCIPLES.md`.
- Size (no shell): multiline Grep `(?s).{10}` count x 10 -> characters, plus about 150 bytes of Cyrillic -- `estimate, not verified`; the Lead runs `wc -c` on this file. DoD (1)-(7) are the apply step's.
- Verification after the last edit: `(?s).{10}` -> 3932 chunks (about 39,300 characters, about 39,400 bytes); the DoD (4) pattern over this file -> no hit in 3.1-3.4; in 3.5 only the 2a "Readers:" old quote.

## Fix round 2

1: fixed in 3.1, 3.3, 7 (form in the `delivery` row, no line in the document)
2: fixed in 3.3 (table restored without budgets; bug form and export items kept)
3: fixed in 3.5 (D1 hashes the file against `doc_sha256`; G6.1 = D1 for `test_report`), 3.3, 5 (C4-2 line); fork Q2
4: fixed in 5 (C3-3, C3-2 cited to p1c, S5, S7; plan decision 6)
5: fixed in 3.3 "Where", 3.2, 5 (`docs_place`, `evidence_place`; rows p1b, S2)
6: fixed in 5 (C3-1 text by p1c, S3, cited)
7: fixed in 3.4, 5 (cells by p1b, S8)
8: fixed in 3.3 (old quote = the C3-5 test-line tail, 1 hit)
9: fixed in 3.3, 3.4, 3.5 (rules for fork ids; C3-5 index row), 5 (C4-8 row, phase 2)
10: fixed in 0 DoD (4)
11: fixed in 3.4 (deps; `forms` file names)

## Fix round 4 (the Lead, on the re-review t-9598)
- N1: fixed in 3.3 Order (the outward test reads `accept_target` and the `delivery` rows; S1). N2: the passages below (frame 2c `door` field and frame 3 header say "except D1"; S4). N3: fixed in 3.4 K4 (no refusal; read as outward). N4: p1c's fix (round 3, C15). N5: the passage below (frame 2a writer line; S3). N6: p1b's fix. N7: S3 adds `receipt` for a target outside the roots; 3.4 "`path` or receipt" stands. N8: p1c C38 (S7). Forks Q1, Q2 closed as recommended (S3, S4).

### 3.5b Frame passages added in fix round 4
- Frame 2c, field list: old "`door` (tool, field or reason; always also a `passes` row)" -> new "`door` (tool, field or reason; always also a `passes` row, except D1, whose door is the critic's read of the file as it is: the 2c invariant)".
- Frame 3 header: old "Every door includes the person's word." -> new "Every door includes the person's word, except D1 (its door is the critic's read of the shown file, 2c)."
- Frame 2a ONE writer bullet: old "`reason_verdicts` only from `critic.py`, `ask.py` or the conductor;" -> new "`reason_verdicts` only from `critic.py`, `ask.py` or the conductor; `critic_findings` round rows (with `doc_sha256`, one per document read, with a finding or none) only from a `critic.py` launch;".

## Fix round 5 (the Lead, on re-review t-9601)
- R1: 3.3 Order (a waived G6.P comes back at the first outward write, hook `outward_write`; S1). R2: 3.4 readers. R10: stale fork Q2 notes dropped.
