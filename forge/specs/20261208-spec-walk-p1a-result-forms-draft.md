# Spec walk, phase 1a: result forms -- frame 2d, frame axis 6, C3-5, C3-7 (t-9592, designer draft)

Brief: plan `forge/specs/20261208-spec-walk-light-plan.md` v3, rulings A, Z (З), I (И) and the kept-fixed table, owner answers of 08.12.2026 (W-374). Inventory rows: `forge/specs/recon/20261202-t-9211-fixed-things-frame-c0-c3.md`. Tools: `forge/specs/recon/20261208-t-9587-factory-tools-table.md`. Owner words: W-305, W-353 (`forge/owner-words.yaml`). This draft is the only file written; no spec file is edited here. The Lead applies section 3 to the spec files after acceptance.

## 0. Manifest

- designer: forge/specs/20261208-spec-walk-p1a-result-forms-draft.md (this file; for the Lead's apply step)
- owns of the apply step: `forge/specs/20261125-forge2-light-factory-spec.md` (frame: 2d, axis 6, and the dependent passages of section 3.5, fork Q1), `forge/specs/20261125-forge2-light-factory-spec-part3.md` (C3-5, C3-7 bodies only)
- manifest-skip: test: -- spec text only, no factory code exists (`factory/` holds `RULES.md` and `data/`, plan fact `ls factory`); the change check is the DoD below
- DoD of the apply step: (1) `python -B forge/tools/refs.py check` green; (2) card headings unchanged: `grep -c -E '^### C3-[0-9] ' forge/specs/20261125-forge2-light-factory-spec-part3.md` -> 8, as before; (3) `grep -c "project differs:" forge/specs/20261125-forge2-light-factory-spec-part3.md` -> 2 (C3-5, C3-7); (4) `grep -n -E "40 lines|6144|and N more" forge/specs/20261125-forge2-light-factory-spec-part3.md forge/specs/20261125-forge2-light-factory-spec.md` -> no hit in 2d, C3-5, C3-7, D1 (hits left in other cards are the amends list of section 5); (5) each invariant of section 1.2 read against the applied text; (6) `python -B forge/board/check_coverage.py` (reads `^### ` card headings) still passes.

## 1. Frame of this draft

### 1.1 Variety walk (frame section 1 axes)

- axis 1 (language, commands, repositories): not touched; no key read here names a language.
- axis 2 (surface kind): not touched.
- axis 3 (test command, runner forms): not touched here (ruling E is phase 2, C4-4).
- axis 4 (readiness): not touched; `readiness` stays a field the facts list reads.
- axis 5 (source routes): not touched.
- axis 6 (delivery targets): CHANGED -- form and place of every result kind become defaults (ruling A); new text in 3.2.
- axis 7 (stand, permissions): not touched; a project place outside the write roots takes the existing 2e road (permission stays the person's, decision 1 of the plan).
- axis 8 (host, Python): not touched.
- axis 9 (stops, forms, who answers): the stops and question forms stay (kept-fixed table, position 7); removing a stop by the person's word (owner answer 3) belongs to the stop cards (C4-3, C3-2), listed in section 5.
- axis 10 (document language): not touched -- `doc_language` only by the person's word (owner 25.11; A6); the code-built English fallback goes because no code builds text any more.
- axis 11 (groups): not touched.
- axis 12 (craft by risk): not touched.
- axis 13 (first story without onboarding): kept -- with no person's word and no project form found, the default form and place act, and the document says so.

### 1.2 Invariants touched and the change check of each

- AR-29, P27 (code judges shape, joins, presence; meaning by the critic): KEPT and widened in use -- code no longer counts lines or fills sections; whether the document agrees with the code's facts is the critic's judgment. Check: no predicate in 3.5 reads document text.
- Frame 2c order invariant ("the person never sees a document the critic has not seen"): KEPT -- D1 compares the shown file's sha256 with the version the critic last read. Check: 3.5 D1 text; adversarial inputs in 1.3.
- P21, P9, P18, P20, AR-27, AR-28 (kept-fixed content rows): KEPT in any form -- written into C3-5 as content the critic judges; facts carry the computed verdict and the lists whole. Check: C3-5 "Content held in any form".
- AR-1 (closed variety in data): KEPT -- default forms and the `md` row stay data files; no language or project name in code.
- AR-4 (relative paths): KEPT -- a project's place is stored relative to the project root.
- AR-16, D3 (every text to the person via `ask.py`, citing document ids): unchanged.
- AR-23 (empty outcome per section): KEPT -- facts print `empty-outcomes.yaml` words and `not recorded: <section>`.
- X5, frame 2e (outward): unchanged -- a place outside the write roots or a publication needs the person's permission; comparison and night unchanged (ruling Zh).
- factory/RULES.md, Universality across projects ("Every form of the factory is a default"; "Every factory node answers two questions"): APPLIED -- `project differs:` and `free agent:` in C3-5 and C3-7. Check: DoD (3).
- factory/RULES.md, Text shown to a person (one question form) and Delivery and reporting (three verdict words; "Left with you" lists every item): kept -- facts compute them, the critic checks the document carries them.
- factory/RULES.md, One action one way ("one artifact, one writer"): the document has one writer (the stage performer); the facts file one writer (`docs_build.py`); the record one writer (`record.py`).

### 1.3 Direction of error and adversarial inputs

D1 changes from a size check to the gate that keeps the order invariant, and the critic takes over the agreement check from code. Direction: D1 errs toward a debt -- a missing `delivery` row, a missing file, or a file whose sha256 differs from the version the critic last read is a debt (door: a fix round, or `passes`), never `met`. Adversarial inputs that stay refused: the performer edits the document after the last critic round (hash mismatch -> debt); a `delivery` row naming a path outside the write roots (X5 debt, 2e road); a hand-edited facts file (facts are rewritten on every `docs_build.py facts` call and the critic gets the sha256 that call printed, C4-2 in section 5); a document claiming `passed` where the facts say `evidence missing` (the critic's finding, G4.C/G6.C).

### 1.4 Checks added or altered (owner, class)

| check | owner | class |
|---|---|---|
| D1: due document present, shown version = the critic's last read | data (code) | presence |
| G6.1: report present, written after the last fix round | data (code) | presence |
| document agrees with its facts (numbers, links, unverified lists) | judgment (critic, accepted by the Lead/person tier) | judgment (P27) |
| content rows of the kept-fixed table hold in the chosen form | judgment (critic) | judgment (P27) |
| a project place outside the write roots | data (code), X5 unchanged | safety |
| D2 (requirement placed check / not check) | data, unchanged | xref |

## 2. Rulings, one row per t-9211 row of these cards

Key form: `t-9211 | <card / field> | <item>` (plan decision 6). Ruling letters as in the plan.

| key | ruling | outcome after the walk | text |
|---|---|---|---|
| t-9211 / Frame 2d / documents | A; kept-fixed "stops" | which document is shown at which stop stays (positions 4, 5, 7); its form and place become defaults: person's word -> project's form found -> factory default | 3.1 |
| t-9211 / Frame 2d / templates | A | `factory/templates/<id>.md` become default forms, never filled by code | 3.1, 3.3 |
| t-9211 / Frame 2d / budgets | A (W-353) | removed: no line, row or byte limit; a document of any length is never a debt | 3.1, 3.5 |
| t-9211 / Frame 2d / forms | kept-fixed "stops" (position 7) | the four question forms stay; the `bug_or_not` body's form and its 40-line, 5-bug limit go by A | 3.1 |
| t-9211 / Frame 1 / axis 6 | A | held by word, found way, default row; unknown target -> preview kept and any authorized project tool | 3.2 |
| t-9211 / C3-5 / templates | A | performer writes in the chosen form; `docs_build.py` gives facts only | 3.3 |
| t-9211 / C3-5 / manual_pass_report | A; E | inline or linked evidence is the project's way; evidence is still tool-recorded (P26), else "executed by agent, no evidence: why"; relative paths kept | 3.3 |
| t-9211 / C3-5 / trace outcomes | A (class O, so not I) | facts carry the factory's outcome words; the document may use the project's words; unknown is never shown as passed (AR-27), judged by the critic | 3.3 |
| t-9211 / C3-5 / bug form | A | default forms `q-bug-or-not.md`, `export-bugs.md`; the project's bug template wins; the record's `bugs` fields and G5.3 stay (record form, kept-fixed) | 3.3 |
| t-9211 / C3-5 / budgets | A (W-353) | removed; D1 becomes presence and version | 3.3, 3.5 |
| t-9211 / C3-5 / language | kept-fixed "language only by the person's word" | `doc_language` stays the person's; the line "template in English: no <lang> template" goes (no code-built text); the performer writes in `doc_language` | 3.3 |
| t-9211 / C3-5 / export | A; Z | `export-cases.md`, `export-bugs.md` become default forms; `export_md.py` leaves (C4-8, phase 2; fork Q3) | 3.3, 5 |
| t-9211 / C3-7 / `md` target | A | the row is the default per result kind; project destination by word or found way; `tool:` field leaves | 3.4 |
| t-9211 / other way / C3-7 edges | kept (already a door) | extended: project place under the roots is not outward | 3.4 |
| t-9211 / other way / C3-5 language fallback | superseded by the C3-5 language row | -- | 3.3 |

Rows of t-9211 that touch these forms but sit in other cards (named, not ruled here): Frame 2a record path (evidence folder, class O/I -> A by the plan: "the evidence folder and the work root are places a person looks at"); C3-6 `accept_target`; C3-6 absent keys "evidence folder, report folder"; Frame 3 G5.3 (record form, stays); Frame 3 G6.1 (changed here as a dependent passage, 3.5); Frame 3 G6.P (stop, stays).

## 3. Changed passages (old quote -> full new text)

### 3.1 Frame 2d (file: `20261125-forge2-light-factory-spec.md`, section 2d)

Old: the three bullets from "- Documents, closed: `understanding`, `test_plan`" ... to "absent record section: \"not recorded: <section>\"." The heading line stays.

New:

- Documents shown at stops (which document at which stop is fixed by positions 4, 5, 7; the form is not): `understanding`, `test_plan`, `manual_pass_report`, `test_report`, `retro` (F3). Fields: `id`, `when`, `from`, `default_form` (`factory/templates/<id>.md`), `language` (F4), `required`. `understanding` places every requirement in checking / not checking (D2). Every form is a default, never a requirement on the project (factory/RULES.md, Universality across projects): no template is filled by code, and no document or form has a line, row or byte limit (W-353).
- Question forms, not documents: `critical`, `approve`, `bug_or_not`, `conductor`. `bug_or_not` body: written by the `reds` performer from the bug-draft rows, every draft awaiting G5.P whole; default form `q-bug-or-not.md`; manual fails attach `manual_pass_report` (F2).
- Each document is written by its stage performer, in the form taken in this order: the person's word on the form (stored with her answers, C3-6) -> a form the project keeps, found by the performer -> the default form; the place likewise, default `<story>/docs/<id>.md`; the document names the form it took. `docs_build.py facts` gives the numbers, links and unverified lists from the record; the critic judges that the document agrees with them (P27); D1 checks only presence and that the shown version is the one the critic read. The content rows of the kept-fixed table hold in any form (C3-5). Every text to the person via `ask.py`, citing only document and form ids (D3). Writers C3-5, C4-3 (forms). Empty section: own words, never omitted; absent record section: "not recorded: <section>".

### 3.2 Frame section 1, axis 6

Old: "- axis 6: delivery targets by result kind" ... "name what was actually delivered."

New:

- axis 6: held by key|role|table -- destination and form per result kind (cases, bugs, report, person documents): the person's word (key `accept_target` and her form records, C3-6) -> the project's own way found by the performer (its case manager, tracker, report or evidence folder) -> the default `md` row (C3-7) and the default forms (C3-5); the run names which default it took. Unknown target -> keep the `md` preview and use any authorized project tool; a place outside the write roots or any publication -> the 2e road and X5 (a person's permission; never in comparison or night). Name what was actually delivered, where.

### 3.3 C3-5 Person documents; templates (file: `...-part3.md`)

Old: from "- Delivers: `person-docs.yaml` (frame 2d fields)" ... to the end of the `- test:` line "... | rule 11." (the paragraphs, the table, the traceability and `q-bug-or-not.md` lines, owns, deps, keys, edges, test). The heading and the `- amended by:` line stay byte-identical.

New:

- Delivers: `person-docs.yaml` (frame 2d fields; no budget field) and `factory/templates/`: one DEFAULT FORM per document, for the `bug_or_not` body (`q-bug-or-not.md`) and per delivered result (`export-cases.md`, `export-bugs.md`; C3-7), each a short Markdown skeleton naming the content items below. A default form is read by the performer (through `context.py`), never filled by code.
- Who writes: the stage performer writes its document, and the `reds` performer the `bug_or_not` body, as author text in the form taken in this order: the person's word on the form (an open knowledge record, C3-6, ruling B) -> a form the project keeps, found by the performer (its report or bug template, the documents of earlier stories) -> the default form. A found project form is followed without a question; a project form that lacks a content item below gets that item added in the project's style; only a project way that forbids such an item is asked, with its reason (factory/RULES.md: a question, never a refusal and never a silent adoption). The document carries one line `form: <the person's word, answer id | project: where found | factory default>`.
- Where: the person's word -> the project's own place found by the performer -> default `<story>/docs/<id>.md`; stored relative to the project root (AR-4); a place outside the write roots takes the 2e unknown-root road (asked once; in comparison and night refused, named in the report, the default place used). The performer records the document by a `delivery` row through `record.py` (`target: person`, `doc: <id>`, `path`; sha256 by fork Q2), and records it again after each fix round.
- `docs_build.py facts --story <s> (--doc <id> | --form bug_or_not) [--group <g>]`: reads the live record through `record.py load` and writes `<story>/docs/<id>.facts.yaml`; stdout is only `ok <path> <sha256>`. Facts per document: the numbers (requirements by placement and source kind; checks by level x mode; obligations by outcome from `passed, bug, waiting, blocked, not_run, unreachable, deferred, not_planned`), the three-outcome verdict computed as before (P21), the links (row ids, relative run and evidence paths), and these lists, each whole: Not proven; Left to you (`readiness`, `executable_where`, regression); Not critiqued (late rows, frame 2c); Added after approval (`seq > approved_plan_seq`); Open questions; What you decided (verbatim); Reasons with their `reason_verdicts` and passes, by name; rows awaiting the person's decision; Factory defects; Goes outward (per result kind, C3-7); the traceability rows, one per (requirement, obligation) with each linked test and outcome, many-to-many kept (an obligation with three tests is one row listing three; a test serving two obligations appears in both). For `bug_or_not`: per bug draft its record fields (what broke, expectation + source, fact, evidence path, repro, origin, plan V26). No template, no wording, no count of lines or bytes. Facts are a working file: the person never gets them (plan 1v issue rule 1); the performer reads them, the critic reads them beside the document.
- Content held in any form (kept-fixed table; judged by the critic, P27): the three outcomes and Left to you whole (P21); no factory names in what the person reads (P9); no money figure (P18); was -> is in an expectation question (P20); the unknown named, never shown as passed (AR-27, AR-28); in `understanding` every requirement placed in checking / not checking (D2, an xref by code over record rows, unchanged); a row awaiting the person's decision never hidden.
- Order (frame 2c, kept): the document exists before the exit rules end; `docs_build.py facts` runs; the critic reads document and facts; each fix round the performer revises the document, facts are rewritten, the critic re-checks; `after_critic` D1 (presence, shown version = the critic's last read) and G6.1; then the stop. Code never judges whether the document agrees with the facts.
- owns: C:/QAFactory/forge2-repo/factory/data/person-docs.yaml, C:/QAFactory/forge2-repo/factory/templates/, C:/QAFactory/forge2-repo/factory/tools/docs_build.py, C:/QAFactory/forge2-repo/factory/tests/test_docs_build.py
- deps: C3-1 (`load`, the `delivery` row, fork Q2), C3-6 (doc language; the person's form records), C3-7; F1, F2, F3, F4, F13; N4 (facts before the critic, rewritten each fix round), N2 (checklist and report read `expectations`).
- keys: K1 every number in the facts equals a count over the live record; K2 stale and superseded rows never appear in the facts; K3 a default form holds no factory field, file or tool name (template test, F13 (a)); K4 every requirement placed in check / not check in the `understanding` facts (D2 view); K5 an empty section -> its words, an absent section -> `not recorded: <section>`, never omitted; K6 a record of 300 requirements -> facts whole, no `and N more`, no refusal; K7 a missing evidence file -> `evidence missing: <id>`, outcome never `passed`.
- project differs: document form (sections, order, tables or prose) -> the person's word, else the project's form the performer finds, else the default form; the document names the one taken. Document place -> the person's word, else the project's own folder found by the performer (under the write roots; outside them the 2e road), else `<story>/docs/<id>.md`. Length -> no limit at all. Language -> only the person's word (`doc_language`, A6); the default is English and is printed. Bug and case form -> the project's template, else `export-bugs.md` / `export-cases.md`; the record's `bugs` fields stay (record form). Outcome words in the traceability -> the project's words may stand in the document, the facts keep the factory's. Severity words -> the project's vocabulary (ruling D; A35, phase 4). Evidence shown inline or linked -> the project's way; evidence still tool-recorded (P26). Which documents are shown at which stop -> fixed by positions 4, 5, 7; a stop removed by the person's word is the stop cards' (C4-3, C3-2). `person-docs.yaml`, the facts file: n/a -- package-internal.
- free agent: no -- the performer writes as a free agent would, in the project's form and place and at any length; code adds what a free agent would count by hand (numbers, verdict, the unverified lists, traceability) and the version check that keeps the critic before the person; nothing is refused for form or size.
- third question (`docs_build.py`): a small helper of the record form -- it turns the record into numbers, links and whole lists; its output is also what the critic checks the document against (the agreement gate is the critic's, P27). It no longer builds, cuts or counts a document (ruling Z, W-353).
- edges: a document of any length -> built by its author, never cut, never a debt; `doc_language` not `en` -> the performer writes in that language and translates the default form's headings itself; no code-built fallback line; the person's word and a found project form differ -> the person's word, the document names it; two project forms found -> the one in current use, both named in a `findings` row; a project form with no place for an unverified list -> the item added, never dropped (P21); the project's place outside the write roots and no answer yet -> the document written at the default place meanwhile, the place question open (2e), other work goes on; comparison and night -> the default place under the clone's `work_root`, a project place only under launch-time roots; record section absent -> `not recorded: <section>`; evidence file missing -> `evidence missing: <id>`; no bug drafts -> no `bug_or_not` body (C4-3); stale or superseded rows never in the facts; facts asked for a document whose stage has not run -> the facts of what is recorded, with `not recorded` lines, never a refusal.
- test: `factory/tests/test_docs_build.py` one table, strongest first: facts numbers and verdict equal the record | P21, frame 2d; lists whole at 300 rows | W-353; stale and superseded out | frame 2a "Derived"; empty, absent, evidence missing | AR-23, AR-28; many-to-many traceability | plan 1v; default forms hold no factory name | F13 (a); battery on record author fields (huge, nested markdown, non-UTF-8, empty) | rule 11.

### 3.4 C3-7 Delivery targets (only `md`) (file: `...-part3.md`)

Old: from "- Delivers: `delivery-targets.yaml`, one row" ... to "- test: rows in `factory/tests/test_rows.py` | frame 4 index; frame 2e, axis 6." The heading stays (non-goal: no heading renamed; "only `md`" stays true of the bundled rows).

New:

- Delivers: `delivery-targets.yaml`, one DEFAULT row: `id: md`, `writes: [cases, bugs, report]`, `where: <work_root>/stories/<id>/delivery/md/`, `outward: false`, `preview: true`, `forms: [export-cases.md, export-bugs.md, test_report]` (C3-5 default forms). The row is a default per result kind, never a requirement on the project: destination and form are, in order, the person's word (key `accept_target`, her form records; C3-6) -> the project's own way found by the performer (its case manager, tracker, report folder) -> this row. The performer writes each result itself (no export tool, ruling Z) and records a `delivery` row per result through `record.py` (target, files or receipt; sha256 by fork Q2). The run names, per result kind, the default it took. Readers: `docs_build.py facts` "Goes outward" (C3-5), `exit_check.py` X5 (`outward: false` needs no permission), key `accept_target` (C3-6), `context.py` (prints the destination per result kind to the performer, C3-2).
- owns: C:/QAFactory/forge2-repo/factory/data/delivery-targets.yaml
- deps: C3-2.
- keys: K1 `rows.py load()` reads the row; K2 W1 finds a reader for each field; K3 no field of the row names a tool.
- project differs: destination per result kind -> the person's word, else the project's way found by the performer, else `md` under `<work_root>/stories/<id>/delivery/md/`. Form of cases and bugs -> the project's template, else the C3-5 default forms. Which results are delivered -> the person's word or the project's way (a project that keeps no case export gets none, said in the report). Unknown target -> the `md` preview kept and any authorized project tool. `delivery-targets.yaml` itself: n/a -- package-internal.
- free agent: no -- a free agent delivers where and how the project delivers; the factory does the same, keeps a local preview, and adds only the permission gate for outward writes (X5, safety) and a record of what went where.
- edges: an unbundled target can be reached by the project's authorized tool using the same delivery contract, with a local `md` preview. The agent can use a new source or target as soon as it has the applicable access and a way to work with it. A project place under the write roots -> used, not outward, paths relative (AR-4); outside them or any publication -> the 2e road and X5. The report gives each result its destination, actual receipt or reason it was left undelivered. After an ambiguous write, reconcile at that destination before retrying. Comparison and night -> no outward target, `md` under the clone only, the rest named in the report (frame 2e, P8). Phase 7 tests simultaneous typed targets, a reachable unbundled target and an unavailable destination that leaves the rest of the work usable.
- test: rows in `factory/tests/test_rows.py` | frame 4 index; frame 2e, axis 6.

### 3.5 Dependent passages in the frame (fork Q1: held here, rec (a))

These carry the same budgets and the code-built document; leaving them would contradict 3.1.

- Frame 2c ORDER. Old: "ORDER at G3, G4, G6: `exit` rules -> `docs_build.py` preview" ... "Critic-less stop (stages 1, 2, 5): `exit` rules -> build -> `after_critic` (D1) -> stop." New: "ORDER at G3, G4, G6: `exit` rules (the stage's document is written by then) -> `docs_build.py facts` (none without a document) -> critic, reading the document and its facts -> fix rounds (the performer revises the document, facts are rewritten, the critic re-checks) -> `after_critic` rules incl. D1, G6.1 on the shown version -> person stop; a failure there: fix round + re-check, never a silent rewrite. Critic-less stop (stages 1, 2, 5): `exit` rules -> facts -> `after_critic` (D1) -> stop." The sentence "Invariant: the person never sees a document the critic has not seen." stays.
- Frame 3 row D1. Old: "| D1 | document and form budgets; `after_critic` (2c ORDER) | docs | data | shape | debt |". New: "| D1 | each due document or form present (a live `delivery` row `target: person` and its file) and, at G3, G4, G6, the shown version is the one the critic last read (sha256); `after_critic` (2c ORDER) | docs | data | presence | debt |".
- Frame 3 row G6.1. Old: "| G6.1 | report built by `docs_build.py` after the last fix round; `after_critic` | delivery | data | presence | debt |". New: "| G6.1 | report present and written after the last fix round (D1's version check); `after_critic` | delivery | data | presence | debt |".
- Frame 2a "Readers:" line. Old: "- Readers: `context.py`, `exit_check.py`" ... "`export_md.py`, `dashboard.py`." New: the same list without `export_md.py` (only if fork Q3 (a) is taken).
- Frame section 8. Old: "- `q-bug-or-not.md`, export templates in `factory/templates/` (C3-5)." New: "- `q-bug-or-not.md`, `export-cases.md`, `export-bugs.md`: default forms in `factory/templates/` (C3-5)."

## 4. The third question: `docs_build.py`, `export_md.py`

| tool | answer | what happens in the walk |
|---|---|---|
| `docs_build.py` (C3-5) | small helper of the record form: numbers, links and whole lists from the record; its output is the reference the critic judges the document against | shrinks to the subcommand `facts` (3.3); no template filled, no cut, no line or byte count; the plan's answer taken without disagreement |
| `export_md.py` (C4-8) | neither gate, nor safety, nor helper: it wrote two files by two templates, which the performer writes in the project's form | leaves (ruling Z); its two templates stay as default forms in C3-5; the C4-8 body is phase 2's (section 5, fork Q3) |

## 5. Amends entries in other files that phases 2-4 must edit

Each entry is edited by the phase that owns its file. "Facts item" = the item moves into `docs_build.py facts` and into the content the critic judges; "default-form item" = a section name becomes a content item of the default form.

| card (file, phase) | what the entry fixes in C3-5 / 2d / C3-7 | required change |
|---|---|---|
| A2 (part4, 2) | test_plan section "Where tests go"; `person-docs.yaml` field `sets_keys` | content item of the test plan in any form (ruling G keeps it: the performer proposes, the person confirms); `sets_keys` stays (approval data) |
| A3 (part4, 2) | test_plan "Requirements added after the understanding"; test_report "Added after approval" | facts item; "rebuilds the report" -> the performer revises it, facts rewritten |
| A4 (part4, 2) | test_plan row "exploration: goal and time cap"; test_report "Looked at beyond the requirements" with the count | facts item (count by code); default-form item |
| A5 (part4, 2) | frame 2d "a document has a repository file and a chat text from the same rows"; understanding sections; edge "over 40 lines -> D1 as now"; K "rebuilt document byte-equals a fresh build" | the 40-line edge and the byte-equal build go; sections -> default-form items; the D4 rows-file road stays |
| A6 (part4, 2) | `docs_build.py --chat --lang`; `templates/<chat_language>/`; English fallback for documents | the chat text is written by the performer in `chat_language`; the template-language fallback stays only for launcher-built question forms (C4-3) |
| A7 (part4-2, 2) | test_report "Proven" and "Left to you" | facts items |
| A22 (part4-2, 2) | "Proven" shows inversion probes apart | facts item |
| A36 (part4-3, 2) | "Looked at beyond the requirements" + mark `stale: <why>` | facts item |
| A27 (part7, 2) | thin node = `test_report` template with a fixed section list; "`and N more` rendering as C3-5" | thin node = `person-docs.yaml` row `test_report`, its default form, `docs_build.py facts`, D1 presence; the section list becomes the default form's items; no `and N more` |
| A24 (part5, 3) | "Looked at beyond the requirements" | facts item |
| A25 (part5, 3) | manual_pass_report per case; Left to you; `q-bug-or-not.md` section `unclear`; C4-8 | default-form items; facts items; C4-8 per fork Q3 |
| A26 (part6, 3) | "Looked at beyond": per place its answer; C3-5's row budget ("and N more") | facts item; the row-budget line goes |
| A28 (part8, 3) | "Product bugs"; `q-bug-or-not.md` line `no test: <why>` | facts item; default-form item |
| A29 (part8, 3) | "Factory defects" line `unprotected` | facts item |
| A30 (part8, 3) | the list cut rule, column `tail_by`, D1 decision-row surplus reading; line "Cost"; "Not proven" line | the cut rule, `tail_by` and the D1 surplus reading go (no budget left); its invariant "a row she must decide on is never hidden" stays as a facts list and a content row; "Cost" a facts item |
| A33 (part10, 4) | Not proven lists every obligation closed by the two new reasons | facts item |
| A34 (part10, 4) | Not proven + "repaired after red, never probed"; Not critiqued + notes | facts items |
| A35 (part10, 4) | `export-bugs.md` + severity lines; Left to you four kinds; "counts and three outcomes by code (P21)" | default-form items (severity: the project's words, ruling D); facts items; P21 by code kept |
| C4-8 (part3b, 2) | `export_md.py` writes `delivery/md/` by two templates | per fork Q3: the card leaves its tool; cases and bugs written by the performer per C3-7 |
| C4-3 (part3b, 2) | `bug_or_not` body by `docs_build.py`, template, 40 lines, 5 bugs | body written by the `reds` performer, every draft whole; plus owner answer 3 (a stop removed by the person's word) |
| C4-1 (part3b, 2) | `docs_build.py --preview` before the critic | `docs_build.py facts`; the document present |
| C4-2 (part3b, 2) | critic reads the built preview | critic reads document + facts, records the sha256 of the version it read; judges agreement |

Also named, outside phases 2-4 (other phase-1 dispatches, or no phase -- fork Q4): C3-1 (the `delivery` row `target: person`, sha256, fork Q2); C3-6 (`accept_target` readers lose `export_md.py`; `doc_language` read by the performer through `context.py`; the person's form records under ruling B); C3-2 (`context.py` prints the form taken, the facts path and the destination per result kind; command list keeps `docs_build.py`); C3-3 (predicate `within_budget` and `built_after_last_fix` -> one predicate `doc_seen`, D1/G6.1); C4-4 and frame 2a (the evidence folder named by the project, ruling A); A20 (part4-2) cites the C3-5 F2 line in its body, not an amends entry: read in phase 2.

## 6. Forks (questions for the Lead)

- Q1 (scope): frame 2c ORDER, frame 3 D1 and G6.1, frame 2a "Readers:" and frame section 8 carry the budgets and the code-built document, but the dispatch names only 2d and axis 6. (a) This draft holds them (3.5), owns of the apply step widen to them; (b) another phase-1 dispatch of the frame edits them from section 5. Rec (a): one class fixed in one round (Fix the class).
- Q2 (C3-1 zone): where the shown document and a delivered result are recorded with their hash once `export_md.py` leaves. (a) a `delivery` row (`target: person|<target id>`, `doc`, `path`), `record.py` computes the sha256 of the named files at `add`; (b) a `docs_build.py register` verb that hashes and writes the row through `record.py`; (c) a new record section `documents`. Rec (a): no new verb, one writer; cost: one C3-1 field rule.
- Q3 (C4-8, phase 2): (a) `export_md.py` leaves; the performer writes cases and bugs in the form taken (C3-7), the default forms stay in C3-5, the rule goes to the report and bug craft pages (C2-2, C2-5; phase 1 C2 dispatch) and C4-8's owns shrink to its test of the delivery contract; (b) keep `export_md.py` as an optional renderer of the default Markdown form only -- a second road for the same result (one-road defect). Rec (a), as ruling Z.
- Q4 (plan gap): C3-2, C3-3, C3-4, C3-8 (part 3) are in no phase of the plan's table, yet C3-3 owns the D1/G6.1 predicate and C3-2 the context lines this draft needs. (a) add them to phase 2 with C4; (b) to phase 1 with C3-1. Rec (a).
- Q5 (reading of ruling A): the plan names the 40-line and 6144-byte caps; the row budgets ("15 then and N more", "5 bugs") and the brief's 2 KB / 5 items are not named. (a) all limits go (W-353: "no fixed template or line limit"); counts always shown and decision rows never hidden; (b) row budgets stay as advice in the default forms only, never checked. Rec (a), applied in this draft; (b) costs nothing in code if the Lead prefers it.

## 7. Small choices closed

- The template file names stay (`q-bug-or-not.md`, `export-cases.md`, `export-bugs.md`, `<id>.md`): readers in A25, A28, A35 cite them.
- Facts path `<story>/docs/<id>.facts.yaml`; stdout `ok <path> <sha256>`.
- The outcome vocabulary of the traceability stays in the facts (ruling I for the record's language); the document may map it.
- The `form:` line wording.
- The default form's headings are translated by the performer when `doc_language` is not `en`; no `templates/<lang>/` for documents.

## 8. Readers of the changed files

Brief `facts:` line: `python -B forge/tools/dispatch.py context --all --owns <the spec files>` -> `forge/board/plan.json`, `forge/refs.json`.

| reader | reads | answer |
|---|---|---|
| `forge/board/plan.json` | card ids and headings | unchanged (no id or heading changes) |
| `forge/refs.json` | spec keys | unchanged; DoD (1) |
| `forge/board/check_coverage.py` | `^### ([AB]\d+|C\d+-\d+) ` over `*light-factory-spec*.md` | unchanged; DoD (6) |
| factory files the cards describe (`person-docs.yaml`, `templates/`, `docs_build.py`, `delivery-targets.yaml`, `export_md.py`) | -- | none exist yet; their readers per the spec change in the streams of section 5 |

Blind spots (critic readers-search line): Grep, case-insensitive, pattern `light-factory-spec|docs_build|export_md|person-docs|delivery-targets`, over the repo with `forge/specs/**` excluded -> 136 hits in 9 files; inside `READER_ROOTS` less `RECORDS`: `forge/board/plan.json` 97, `forge/refs.json` 12, `forge/board/check_coverage.py` 1; outside the roots or in records: `README.md` 1, `forge/owner-words.yaml` 16, `forge/worklist.yaml` 1, `logs/journal/` 8. `factory/`: 0 hits. Positive control, the same tool and flags, pattern `docs_build` over `forge/specs/2026112*-spec*.md` -> 63 hits in 11 files.

## 9. Contradictions noticed in the brief

- The dispatch names frame 2d and axis 6 only; the same budgets live in frame 3 D1, 2c ORDER and section 8 (fork Q1).
- The plan's phase table leaves C3-2, C3-3, C3-4, C3-8 unphased (fork Q4).
- The brief's edges name "the evidence folder and the work root named by the project"; they live in frame 2a, C3-6 and C4-4, not in these cards; this draft covers the document and delivery places and names the rest (section 5).
- The C3-7 heading "(only `md`)" stays by the non-goal, while the body admits any project target.
- The plan's fact line "the spec parts did not change since the inventory" is the Lead's measurement; not re-measured here (no shell).

## 10. Reading trail

- Read whole: the plan v3; t-9211; t-9587; `factory/RULES.md`; the amended-by map; part 3 (cards C3-1..C3-8, forks, gaps, trail).
- Read in ranges: frame lines of sections 1-9 (whole up to section 9 trail); part 3b C4-8 (whole card) and headings; part 4 A2-A6; part 7 A27 amends; part 8 A30 amends and Delivers (a), (b); `forge/owner-words.yaml` W-305, W-353; `forge/tools/dispatch.py` `READER_ROOTS`, `RECORDS`; `forge/board/check_coverage.py` head.
- Searched: amends entries `^\s*-\s+(\*\*)?amends?\b` (-i) over parts 4, 4-2, 4-3, 5, 6, 7, 8, 10 -> 38 lines; `C3-5.{0,220}` (-o) over the same parts -> the fragments used in section 5; `^### ` headings of those parts (line-to-card map); `docs_build|export_md|budget` over the frame -> 18 hits (all placed in 3.1, 3.5 or left as table rows 240, 251 and F9); readers search of section 8.
- Not read: parts 2, 2b, 4b*, 9; the bodies of A24-A36 beyond the fragments above; the plan reviews; `forge/PRINCIPLES.md` and part 3b beyond C4-8 (principles cited as the plan and frame cite them).
- Not measured (no shell): the draft's byte size -- estimate under 40,000 bytes, the Lead runs `python -B -c "import os;print(os.path.getsize('forge/specs/20261208-spec-walk-p1a-result-forms-draft.md'))"`; DoD commands (1)-(6) are the Lead's apply-step checks.
