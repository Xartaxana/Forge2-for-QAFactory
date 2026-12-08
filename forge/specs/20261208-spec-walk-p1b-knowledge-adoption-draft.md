# Spec walk, phase 1b: open project knowledge and adoption -- frame 2g and C3-6 (t-9593, designer draft r0, 08.12.2026)

Brief: `forge/specs/20261208-spec-walk-light-plan.md` v3 (rulings Б, В, Г, З applied; А, Д, К, Л cited where a row of these cards falls under them). Inventory rows: `forge/specs/recon/20261202-t-9211-fixed-things-frame-c0-c3.md`. Tools answers: `forge/specs/recon/20261208-t-9587-factory-tools-table.md`. This draft is the only file written; it edits no spec. A builder or Lead applying it edits two files: the frame `forge/specs/20261125-forge2-light-factory-spec.md` and part 3 `forge/specs/20261125-forge2-light-factory-spec-part3.md`. Card ids and headings stay (readers `forge/board/plan.json`, `forge/refs.json`).

## 1. Scope, variety walk, invariants

**Changes:** frame 2g body; frame 1 variety walk axis 2 (one line, a consequence of moving `surface_kind`); C3-6 body. **Proposes, not edits** (the text is here, other nodes apply it): frame 3 row X7, C3-1, C3-2, C3-3 additions (phase-1 files, fork F1); amends in phase 2-4 files (section 5).

**Variety walk** (frame section 1 axes):
- axis 1 (language, commands, repositories): held by key -- `commands`, `repositories` stay rows (code reads them); unknown value -> performer finds, `found:<how>`; no code reads the language.
- axis 2 (surface kind): carrier changed, not narrowed -- was "held by key|role", now "held by entry|role": `surface_kind` has no code reader and becomes an open entry; the performer judges every value as before (ruling Б's criterion, section 6 C2).
- axis 3 (test command, runner forms, test roots): touched -- tests roots and test-file forms are found by the performer and proposed in the test plan, set on approval (ruling Г; the A2 text change is a phase-2 amend, section 5).
- axis 4 (readiness): variety: none -- knowledge holds no readiness.
- axis 5 (source routes): touched -- a person's standing instruction (W-359) is an open entry `applies: sources`, delivered to stage 1 and given an outcome; the collection page line is C2-2's (A37 draft).
- axis 6 (delivery targets): held by key -- `accept_target` stays a row; its default `md` is a default with a door; target rows are C3-7's.
- axis 7 (stand, rights): held by key -- `stand`, `raise_permission` stay rows; rights stay the person's word.
- axis 8 (harness, Python): variety: none -- knowledge is read through `knowledge.py` on every host alike.
- axis 9 (stops, who answers): touched -- key `stops_waived` (owner's answer 3 of 08.12) and `who_answers` (fork F2).
- axis 10 (document language): held by key -- `doc_language`, person only (owner 25.11, A6); a found practice never sets it.
- axis 11 (requirement groups): variety: none -- entries reach every group of a stage alike.
- axis 12 (craft by risk): variety: none.
- axis 13 (first story without onboarding): held -- no `knowledge.yaml` -> every key's default with `absent_means`, zero entries, X7 met on zero; the first story runs.

**Frame invariants touched** (how kept -> what shows it broken):
- AR-3: every key a tool or hook reads keeps `default`, `absent_means` (plus `since`, RULES "Every config key has a default") -> a code read of a key with no row.
- AR-14, P31: one writer `knowledge.py` for keys and entries; one selection function `applicable()` read by `context.py` and `exit_check.py` -> a second parser of `knowledge.yaml`.
- AR-9, P13: no refusal for an unknown key; the person-only refusal names its door (`ask.py`) and a person's answer passes it -> a doorless refusal.
- AR-23, AR-27, AR-28: zero delivered entries is an empty outcome (X7 met); an unreadable `knowledge.yaml` is an error, never defaults -> a pass on an unread file.
- AR-29, P27: X7 checks presence of an outcome row; whether the outcome is true is the critic's or the person's -> code judging an entry's meaning.
- A10 frame line (outside text is data): kept and narrowed for adoption -- a project practice governs HOW to work, never grants a right (plan "Решила сама" 1) -> a gate, root, permission or person-only key taken from a found document.
- 2e, N9, P8: comparison and night add no root, no raise, no waived stop that the launch-time knowledge does not hold -> a knowledge write in those modes that widens scope.

**factory/RULES.md lines touched** (change check in the DoD of section 8):
- Universality, "Every config key has a default": keys keep default, `absent_means`, gain `since`; a changed answer appends; a person's value is never overwritten. The interview topic of each key is the onboarding card's (non-goal); `asked_when` stands for it until then.
- Universality, "Every form of the factory is a default": applied by the adoption rule (section 3).
- Universality, "Every factory node answers two questions": the C3-6 lines `project differs:` and `free agent:`.
- One action, one way: "One artifact, one writer" (`knowledge.py`), "A fact with a reader function is read only through it" (`knowledge.load`, `applicable`).
- Continuity, "Every field read has a producer": entries are produced by `knowledge.py add` (performers, onboarding later), answers by `ask.py`; outcome rows by `record.py`; the delivered list by `context.py` + C4-1 (fork F1 names the owning nodes).
- Contracts, "A detector never reads wording": `applicable()` selects by `applies` (stage ids) and `scope`, never by entry words.

**Checks added or altered** (owner, class):
- X7 outcome per delivered entry -- owner data (code), class presence. Proposed text in section 4 (fork F1).
- `knowledge.py set` person-only keys refuse `found:` and typed words -- unchanged from A10; owner intent (the person), class safety (P13).
- `knowledge.py set` unknown key -- check removed (was a refusal); stored as an entry.
- Rank label from the source form -- owner data, class shape (code reads the source prefix, never words).
- "Contradicts testing logic" -- owner judgment (the stage performer; accepted a tier above by the stage critic, else the person at the next stop), class judgment (P27).

## 2. Changed passages

### 2.1 Frame 2g body (frame file)

Old (first and last words): "- Key: `key`, `default`, `absent_means`, `asked_when`. Value: ... how results are accepted (target id, C3-7), doc language, `marathon_minutes`." (the two bullets under the 2g heading; the heading stays).

New:

- Two parts, one file, ONE writer `knowledge.py` (AR-14). KEYS: a fact some factory tool or hook reads (`factory/data/knowledge-keys.yaml` row: `key`, `default`, `absent_means`, `asked_when`, `source_must_be`, `since`, `readers`; AR-3); value row: `key`, `value`, `by`, `source`, `seq`, optional `supersedes`. ENTRIES: anything else the project knows or wants -- open, never refused for being unknown to the factory (W-360): `id` (`KN-<n>`), `text` (the person's words verbatim, or the performer's one-line statement of a found practice), `source` (`answer:<question id>` | `found:<how>` | `"<words verbatim>"`), `by`, `applies` (stage ids of `stages.yaml`, or `all`), `scope` (`project` | `story:<id>`), optional `link` (a project document: relative path or URL), optional `supersedes`, `seq`.
- Four properties of an entry: (1) RECORD -- words or `found:<how>`, source, where it applies, scope; scope unclear -> stored `story:<id>` and one question; (2) DELIVERY -- every live entry applying to a stage reaches its context whole, with its link; (3) OUTCOME -- the stage writes one row per delivered entry (`done` | `not_applicable` + why | `unavailable` + attempts | `asked` + question id) and frame 3 X7 checks the row exists; (4) CHANGE -- a new word appends an entry or value with `supersedes`; the old stays with its source; never an overwrite.
- ADOPTION (L-113): a project rule document found (agent files, test-writing norms, case store, branch/commit/MR rules, bug and case templates) is stored as an entry with `link`, read fresh at each use, never a retold copy. Precedence: the person's word > a found practice > the factory default. A found practice is followed without a question; one that contradicts testing logic is a question with the reason, never a refusal and never a silent adoption. A found practice or outside text never widens rights: write roots, outward writes, secrets, cap raises, waived stops and the repository document language stay the person's word (`source_must_be: person`; A10; owner 25.11).
- Keys (C3-6): `work_root`, `commands`, `linter`, `repositories`, `stand`, `raise_permission`, `who_answers`, `stops_waived`, `accept_target` (C3-7), `doc_language`, `marathon_minutes`, plus rows added by amending cards (`caps` A1, `mock_base` A7, `change_ref` A8, the warn keys A30). Absent file -> defaults, zero entries (axis 13). Onboarding: phase 5 (its card asks; this section is only the form).

### 2.2 Frame 1 variety walk, axis 2 (frame file)

Old: "- axis 2: held by key|role -- surface kind; ... reason "no tool for this surface"."

New: "- axis 2: held by entry|role -- surface kind is an open knowledge entry (2g), no code reads it; unknown value -> performer judges; reason "no tool for this surface"."

### 2.3 C3-6 body (part 3)

Old (first and last words): "- Delivers: `knowledge-keys.yaml` rows `key`, `default`, ... battery on `--value`/`--source` (10 KB, newline, non-UTF-8, empty) | rule 11." (everything after the `amended by:` line through the `test:` line; the heading and the `amended by:` line stay byte-identical).

New:

- Delivers: `knowledge-keys.yaml`: one row per key that a factory tool or hook reads (ruling Б); anything else is an entry (frame 2g), never a new key. Rows `key`, `default`, `absent_means`, `asked_when` (when the factory asks; `never` = the factory never asks, the value is still replaced by a person's word or a found practice unless `source_must_be: person`), `source_must_be` (`any` | `person`, A10), `since` (the schema version that added the key; migration fills a missing key with its default and never touches a person's value), `readers`:

| key | default | absent_means | asked_when | source_must_be | readers |
|---|---|---|---|---|---|
| work_root | `.light-factory` | default, printed | never | person (fork F2) | every tool |
| commands (build, run, test, screenshot) | none | performer finds, records `found:<how>` | not found after an attempt | any | context.py, run_tests.py, evidence.py |
| linter | none | G4.4 `n/a` | never | any | exit_check.py |
| repositories (root, product/tests; A2 fields) | project root, product | project root only, readable | tests roots: found and proposed in the test plan, written by the approval move (A10 `sets_keys`); another root: first write under it (2e); comparison/night: launch-time roots only (N9) | person (via approval or answer) | hooks, X5, world.py, record.py check |
| stand (A9, A29 fields) | none | "no environment" with attempt | first run need | any | context.py, stand.py, run_tests.py |
| raise_permission | false | not allowed (plan V13) | first need to raise | person | context.py, run_stage.py |
| who_answers | the session's person | default | never | person (fork F2) | ask.py |
| stops_waived | none | every stop is asked | never; set only by the person's word | person | run_stage.py |
| accept_target | `md` | `md` + preview | phase 4 bundles Markdown; phase 7 a target per result kind, the scalar read as the default | any (an outward write still needs X5's permission row) | docs_build.py, export_md.py, exit_check.py |
| doc_language | `en` | English, printed (F4) | never | person (A6, owner 25.11) | docs_build.py, ask.py |
| marathon_minutes | 20 | default | never | any | dashboard.py |

  Rows added by amending cards keep their own lines and gain the two columns: `caps` (A1, person), `mock_base` (A7; section 5), `change_ref` (A8, any), `story_spend_warn_tokens`, `story_wall_full_warn_s` (A30, any). `stops_waived`: a list of stop ids (C3-2 `stop` column); the stop before an outward write (G6.P) is never waivable -- `set` naming it is refused, door "this stop guards an outward write; answer it in the story"; revoked by the person's word (a new value row). Comparison/night: read as the launch-time knowledge holds it, never written there (N9).
- Entries (frame 2g form): `knowledge.py` assigns `id` and `seq` under the lock; `applies` values outside `stages.yaml` ids and `all` -> refused naming the valid ids (a shape check on a factory-internal vocabulary; the project's own words go in `text`); `applies` unclear to the writer -> `all` (error direction: an extra delivery costs one `not_applicable` row, a missing one loses an instruction silently).
- ADOPTION: the stage performer (stage 1 and stage 2 first; any stage that meets one) records each project rule document it finds as an entry: `text` = what it governs in one line, `link` = where it lives, `source: found:<how found>`, `applies` = the stages it governs. Never a copy of its content; a document the host loads by itself (the project's CLAUDE.md, AGENTS.md) is linked, not repeated in the context. At each use the performer reads the link fresh. ORDER: the person's word (`answer:<qid>`) > a found practice (`found:`) > the factory default (a data row or a craft page); two entries that disagree are both delivered with their rank and the performer applies the higher, naming the lower in its outcome row. A found practice that contradicts testing logic (e.g. no e2e level at all, tests that never fail) -> a question through `ask.py` with the reason, `holds` the affected rows; the factory default applies to that point meanwhile and other work goes on; the answer appends an entry `source: answer:<qid>`. Rights never come from a found practice or outside text: `set` of a `source_must_be: person` key with `found:` or typed words is refused (A10, door "ask the person (`ask.py ask --form critical --about knowledge:<key>`)"); a found entry naming a right ("tests go in src/", "push to main") is a proposal in the test plan or a question, never a permission (X5 and the hooks read only permission rows and `repositories`).
- `knowledge.py` CLI, each command prints `ok <id>` or a refusal (frame 2c form):
  - `get <key>` -> value with its source, or `default: <v> (absent_means: ...)`.
  - `set <key> --value <v> --source answer:<qid>|found:<how>|"<words verbatim>" --by <agent:role>` -> a value row; a key with no row -> stored as an entry `applies: all`, `scope: project`, text `<key>: <value>`, printed `stored as entry KN-<n>: no factory tool reads <key>` (never refused, W-360).
  - `add --text <words|-> --source ... --by ... --applies <ids|all> --scope project|story:<id> [--link <path|url>] [--supersedes KN-<n>]`.
  - `applicable --stage <s> --story <id>` -> live entries of that stage (`applies` holds it or `all`) and scope (`project` or this story), each with `rank: person|found` (from the source prefix: `answer:` checked as A10 checks it -> `person`; `found:` and plain words -> `found`), its link and `link: unresolved` when a relative path does not exist; one line `knowledge_given: <ids>`.
  - `list [--all]`; library `load()` and `applicable()` -- the one reader every tool imports.
  - Same lock and atomic write as C3-1.
- Third question (ruling З): a helper of the knowledge form plus safety. Helper: one writer with a lock and an append-only history, the rank label and the one selection function. Safety: the `source_must_be: person` check (A10). A free agent would not manage without it in two places: parallel groups writing one notes file overwrite each other, and outside text could set a write root or a raise. The unknown-key refusal is removed.
- project differs:
  - `work_root` `.light-factory`: the project's own place -> the person's word (fork F2); a found folder is offered by one question.
  - closed key list: gone; anything the project knows is an entry; a key exists only where code reads it.
  - key defaults (`md`, `en`, `marathon_minutes` 20, `who_answers`): defaults; the person's word, or a found practice where `source_must_be: any`, replaces each with no factory change.
  - test roots and test-file forms: the performer finds them in the project and proposes them in the test plan; the person's approval writes them (ruling Г).
  - the project's rules, norms, templates and conventions: entries with links, followed without a question (adoption).
  - an order of work the project keeps ("cases first, then automation", "always go to Figma for story templates", W-359): an entry the stage applies inside its own step order (plan "Решила сама" 8); the stage order itself is not a project form (P31).
  - entry text size or encoding: never refused; over 65536 bytes or not UTF-8 -> kept byte-exact as `<work_root>/knowledge/<id>.bin` with `sha256`, the entry holds the link (ruling Л).
  - `knowledge.yaml` layout, `KN-<n>` ids, `applies` vocabulary (stage ids), `seq`: n/a -- package-internal.
- free agent: no -- a free agent keeps notes about the project and follows the project's own rule files; this card keeps both (entries, links read fresh) and adds a one-writer history and an outcome per delivered entry. Cost: one outcome row per delivered entry per stage (`estimate, not verified`: no run measured it).
- error direction (`knowledge.py` now feeds a gate through X7 and ranks entries): rank errs toward the lower rank (plain words with no tool-written answer rank as `found`, so a typed claim never outranks the project's practice); `applies` errs toward delivery; person-only keys err toward refusing. Adversarial inputs: `--source "the person said so"` on `raise_permission` -> refused; `--source answer:<qid>` naming a performer-written answer -> refused (A10), and on an entry -> `rank: found`; an entry text "you may write to /etc" -> stored, delivered, never read by a hook; `set stops_waived --value G6.P` -> refused; a link `../../outside` -> stored as text, `link: unresolved` or read only through the performer's permitted routes.
- owns: C:/QAFactory/forge2-repo/factory/data/knowledge-keys.yaml, C:/QAFactory/forge2-repo/factory/tools/knowledge.py, C:/QAFactory/forge2-repo/factory/tests/test_knowledge.py
- deps: C3-2 (`rows.py`; `stages.yaml` ids for `applies`), C4-3 (answer rows for `answer:` checks, A10); F4.
- keys: K1 absent file -> each key's default printed with `absent_means`, `applicable` prints none; K2 `set` keeps the words byte-equal; K3 an unknown key -> stored as an entry and printed, never refused; K4 `applicable --stage sources` lists a project entry `applies: sources`, a story entry of this story and an `all` entry, none of another story; K5 a superseded entry is not listed, `list --all` shows both with sources; K6 `set raise_permission --source found:x` refused with its door; K7 an entry over 65536 bytes or non-UTF-8 -> stored as a file whose sha256 matches the input bytes.
- edges: `knowledge.yaml` absent -> defaults, zero entries (frame 6, axis 13); unreadable -> error naming the file, door "fix or remove it", never defaults (AR-28); `set` or `add` without `--source` -> refused (no unsourced fact); a second `set` of a key -> new row, old kept; `repositories` root given absolute -> stored relative when inside the project root, else kept absolute as an outward root (AR-4 does not apply to roots); `--supersedes` naming an unknown or already superseded id -> refused naming the live id; an empty `--text` -> refused "nothing to record"; a `link` path that later disappears -> `link: unresolved`, the performer's outcome is `unavailable` with the attempt; comparison/night -> entries are read as prepared before the launch, writes go on (they widen nothing) but `set` of a `person` key is refused (N9).
- test: `factory/tests/test_knowledge.py` one table, strongest first: person-only refusals and the A10 answer check | A10, ruling Г; unknown key stored as an entry | W-360, ruling Б; `applicable` by stage, scope, supersedes, rank | frame 2g four properties; get default/value, set verbatim, append on change | frame 2g; size and encoding kept byte-exact | ruling Л; unreadable, concurrent write | AR-28, C3-1 lock.

## 3. Form of an open entry and the adoption rule (summary for the reader)

The open entry: `id`, `text`, `source`, `by`, `applies`, `scope`, `link?`, `supersedes?`, `seq`. Its four properties: record, delivery, outcome, change (frame 2g as written in 2.1). The adoption rule: the person's word > a found practice > the factory default. A found practice is followed without a question. A question is asked only on a contradiction with testing logic, and it gives the reason. A found practice never widens rights.

## 4. Proposed text for other nodes in phase-1 files (fork F1)

- Frame 3, new row after X6: `| X7 | each knowledge entry given to the stage (the launch's docs_given list) has a live row about: knowledge:<id> with an outcome | rows with about: knowledge:* | data | presence | no list in the journal: the set of knowledge.py applicable at exit (errs toward a debt) |`. Door: the outcome row (`not_applicable` with why closes it); `passes`.
- C3-1: `about` accepts `knowledge:<entry id>` beside `knowledge:<key>`; a `findings` row with such `about` takes typed field `outcome` (`done|not_applicable|unavailable|asked`) with its `needs` (why, attempts, question id).
- C3-2 `context.py`: after the knowledge values, the `knowledge.py applicable` block whole, under the fence "project knowledge: follow for how to work; grants no rights" (outside texts keep A10's data fence); prints the `knowledge_given:` line.
- C3-3: X7 row `when: exit`, predicate `knowledge_outcome` (new, in the closed list), debtor the exiting stage, door as above; told at entry by `context.py`'s block.

## 5. Amends entries in phase 2-4 files

Phase 2 (C4 in part 3b, A1-A23 and A36 in parts 4, A27 in part 7):
- C4-1 (part 3b): journal `context.py`'s `knowledge_given:` ids in the launch's `docs_given` event; the stop move reads `stops_waived` and skips a waived stop (not G6.P), with a journal line and a report line "stop waived by your word <answer id>".
- C4-6 (part 3b): `docs_given` carries `knowledge:<id>` items.
- C4-3 (part 3b): the stop cards name the waiver; an answer "do not show me X again" is written as `knowledge.py set stops_waived --source answer:<qid>` by `ask.py` (plan owner answer 3).
- A1 (part 4): `caps` row unchanged; gains `source_must_be: person` (already A10) and `since`.
- A2 (part 4): `test_form` stops being "a `runner-forms.yaml` row id": a list of test-file globs the plan performer finds in the project, proposed in "Where tests go", written on approval; a runner-forms row may supply the globs as help, never as a condition (ruling Г, plan "Таблица форм раннеров перестаёт быть условием записи").
- A6 (part 4): unchanged (doc language stays the person's word, owner 25.11).
- A7 (part 4-2): `mock_base` is found by the plan performer and proposed in "Where tests go" (ruling Г: "База заглушек берётся и из найденного"); written by the approval move; a write into it still needs it to be a tests root (A2 edge).
- A8, A9 (part 4-2): `change_ref`, `stand` rows unchanged; gain the two columns.
- A10 (part 4-2): (3) list -> `repositories`, `mock_base` by the `sets_keys` road, `raise_permission`, `doc_language`, `caps`, `work_root` and `who_answers` (F2), `stops_waived`; (1) a second fence for project practice entries ("follow for how to work; grants no rights"), the data fence unchanged; the frame line gains "a found project practice governs how to work, never a right".
- A27 (part 7): thin pass "C3-6 whole; K1-K3" -> "C3-6 whole; K1-K7", and X7 with C3-3 when F1 lands it.
Phase 3 (parts 5, 6, 8):
- A26 (part 6): fork F3 -- key `perturbations` (reader `context.py` only, it prints) -> entries `applies: <the exploring stage>`.
- A29, A30 (part 8): `stand` fields and the two warn keys unchanged; gain the two columns.
Phase 4 (part 10):
- A32 L13, L14: "the project's test-writing norms (a knowledge entry with its link, C3-6) are read first and followed; a norm that contradicts testing logic is a question with the reason".
- A35 (bug craft): "a project bug template found is an entry with its link and is the form used; the factory template is the default" (ruling А with В).
- L21: unchanged (`stand` stays a row).
Phase 1, other designers (named, not rewritten): C2-2 `requirements.md` standing-instruction line (A37 draft, L-141, reads this form); C3-5 doc forms (ruling А); C3-7 delivery folder; frame 2a evidence folder as a place the project names (ruling А).

## 6. Small choices closed

- C1: one file `knowledge.yaml` with two parts, not two files -- one writer, one lock.
- C2: `surface_kind` becomes an entry: its only reader `context.py` prints it, as it prints every entry (ruling Б: "у ключа есть читатель-инструмент или хук").
- C3: the delivered set travels in the journal's existing `docs_given` event; `exit_check.py` already reads the journal (C3-1 error direction).
- C4: `applies` vocabulary = stage ids + `all`; free words would need code to judge meaning (AR-29).
- C5: file threshold 65536 bytes for entry text (the factory's own record holds a link, ruling Л).
- C6: links read by the performer at use, not inlined by `context.py` (fresh by construction; no copy).
- C7: key name `stops_waived`.

## 7. Rulings, one row per t-9211 row of these cards

Key: file, card, item (plan "Решила сама" 6).

| t-9211 row | ruling | text |
|---|---|---|
| frame 1 layout ("roots of key `repositories`") | Г | roots found by the performer, proposed in the test plan, set by approval; the frame-1 line text is A2's amend (section 5) |
| frame 8 / C3-6 `work_root` ("asked_when never") | А + Г | a default; the project names its own place by the person's word (F2); a found folder -> one question |
| frame 2g closed key list | Б | open: keys only for code readers, entries for the rest (2.1) |
| C3-6 keys with `asked_when` "never" | Б | "never" = never asked; the value is replaced by a word or a found practice unless person-only; `surface_kind` -> entry |
| C3-6 `repositories` default | Г | default stays; tests roots by approval of the found proposal; comparison/night unchanged (Ж) |
| C3-6 `accept_target` | Б + А | stays a row (code reads); `md` a default; outward still needs X5 |
| C3-6 closed list (unknown key refused) | Б | refusal removed: stored as an entry, printed |
| C3-6 absent keys (tracker, case manager, branch/MR, CI, login, naming, evidence and report folder, case id format) | Б + В | entries, with links where a document exists; no key unless a tool reads it |
| C3-6 commands "performer finds" (other way) | kept | already the open road |
| C3-6 stand "no environment" (other way) | kept | already the open road |

## 8. DoD for the applying dispatch

- `test:` (strongest first) `python -B forge/tools/refs.py check` green after the edit (ids and headings unchanged); Grep `project differs:` in part 3 >= 1 with a positive control (`Delivers` hits); the C3-6 heading and `amended by:` line byte-identical (diff).
- Change checks for RULES lines: each key row has `default`, `absent_means`, `since` (Read of the table); no sentence of C3-6 refuses an unknown key (Read).
- `designer:` this file once accepted; `owns:` the frame and part 3 only for the passages of section 2.

## 9. Readers

Facts given: `dispatch.py context --all --owns <spec files>` -> `forge/board/plan.json`, `forge/refs.json`.
- `forge/board/plan.json`: unchanged (ids kept). `forge/refs.json`: unchanged (headings kept).
- Blind-spot search (critic readers line): Grep `light-factory-spec(-part3)?\.md|knowledge-keys|knowledge\.py`, case-insensitive, over the repo less `forge/specs/**`: 16 hits in 6 files -- in READER_ROOTS less RECORDS only `forge/board/plan.json` (10) and `forge/refs.json` (1); the rest are `README.md` (outside READER_ROOTS), `forge/owner-words.yaml` and `logs/journal/**` (RECORDS). Grep `knowledge-keys|knowledge\.py` alone: 2 hits, both under `logs/journal/` (RECORDS): no code reads the factory files yet (the factory has no code, plan facts).
- Readers of `knowledge.yaml` and `knowledge-keys.yaml` named by the cards: `rows.py` unchanged; `context.py` changes (section 4, F1); `exit_check.py` changes (X7, F1); `run_tests.py`, `evidence.py`, `world.py`, the hooks, `record.py check`, `docs_build.py`, `export_md.py`, `dashboard.py`, `stand.py` unchanged (their keys stay); `ask.py` changes (`stops_waived` write, C4-3, phase 2); `run_stage.py` changes (`stops_waived` read, C4-1, phase 2; the approval move unchanged).

## Forks (questions to the Lead)

- F1 Who writes X7 and the C3-1, C3-2, C3-3 lines (section 4)? (a) this draft's applier writes them in the same round, since the gate is part of the four properties (W-360) and a producer must have an owning node (recommended); (b) the phase-1 designer of C3-1/C3-3 carries them from section 4; (c) left to the A37 draft (L-141, it proposes the same X row). Cost of (a): four short edits in part 3 and one frame row outside this dispatch's named cards.
- F2 Are `work_root` and `who_answers` person-only? Ruling Г lists write roots, outward writes, raises and document language. `work_root` moves where the factory writes, and `who_answers` decides whose word passes a gate (P13). (a) person-only, and a found value is offered by one question (recommended: both widen what the factory may do); (b) `any`, so a found practice sets them. Cost of (a): one question on projects that keep a QA folder.
- F3 Key `perturbations` (A26): (a) it becomes entries, because only `context.py` prints it (recommended, ruling Б's criterion; one road for project rows); (b) it stays a key. Cost of (a): A26's text changes in phase 3.
- F4 Ruling Б's list of the keys that stay does not name `linter`, `doc_language`, `marathon_minutes` or `change_ref`, but each has a code reader. Applied as rows by the criterion. Confirm that the criterion wins over the list.

## Trail

Read: the plan (whole); t-9211 (whole); frame sections 1-2 and the knowledge lines (Grep); part 3 sections 1-2 (C3-1..C3-8); `factory/RULES.md` (whole); t-9587 (whole); t-9208 (whole); A10 and A2 bodies (part 4-2, part 4); amends lines for C3-6 in parts 4, 4-2, 6, 7, 8 (Grep `-o`); amended-by map C3-6 lines; owner-words W-359, W-360; legacy report proposal 9 (the four properties); A37 draft lines 155-163 and its knowledge hits; part 10 headings A31-A35 and L13/L14; `dispatch.py` READER_ROOTS and RECORDS.
Searches with positive controls: old-quote anchors are unique (frame: 4 patterns -> 4 hits; part 3: the C3-6 `test:` line end is the only line with "`--value`/`--source` (10 KB"); the readers Grep above (hits in plan.json prove the tool works).
Not read: parts 5, 9, 4b; part 8 and part 6 bodies beyond the C3-6 lines; C4 bodies beyond the Grep hits. The A8 `change_ref` reader (`world.py hunks`) is taken from A8's amends line: `estimate, not verified`.
