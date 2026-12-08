# Spec walk, phase 1 (part c): frame 2a/2b/2c/2e and section 3 rows, variety walk, C3-1..C3-4, C3-8, C2-1..C2-5, C2-8 edge, the bug-file line (t-9594, designer draft r2, 08.12.2026)

Brief: plan `forge/specs/20261208-spec-walk-light-plan.md` v4 (rulings А-Л; decisions 1-10, "Развилки первой фазы"); seams `forge/specs/20261208-spec-walk-p1-seams.md`; review t-9597. The applier carries each passage. "Old" = first and last words, found once in its file; "new" = the full replacement. Card ids and headings stay. Cited only: p1a (frame 2c ORDER, 2d, D1, G6.1, axis 6, C3-5, C3-7, C4-2 line); p1b (2g, C3-6 key rows, C4-1/C4-3 waiver lines).

Manifest
- task: t-9594; role: designer; owns: this file only; handoff: this path
- designer: this draft (r2, fix round of r0)
- manifest-skip: builder `test:` tables -- no builder node: spec text only; the cards' test lines are amended below
- manifest-skip: `forge/specs/recon/20261208-spec-walk-rulings.md` -- phase 5 file; section 3 is its input

## 0. Contradictions noticed in the brief
1. (Closed in round 3: S11 was refined by the Lead with a measured private-use mapping; C4 carries it.)
3. Designer rules ask a `## Revision rN` block on top; the dispatch asks "Fix round 2" at the end; section 1 changes (full rewrite), so the end section serves.

## 1. Frame of this draft

**Variety walk** (frame section 1):
- axis 1, 2, 4, 8 (F10 runtime, agent-led path), 10 (document language by the person's word), 12, 13: no change.
- axis 3: changes -- runner forms a helper, never a condition of writing or counting a run; test roots found, proposed in the test plan, confirmed by the person (Г); key `test_timeout_s` a default (К).
- axis 5: changes -- the person's standing instructions on sources (W-359) read first.
- axis 6: sibling (p1a).
- axis 7: rights unchanged; key `parallel_max` (any) a default the project's stand practice replaces (К).
- axis 9: changes -- key `stops_waived` (C3-6, person only) waives listed stops; never G6.P in a story with an outward write, never a question asked as `critical` (decision 1).
- axis 11: changes -- context over the window: rows by reference, never a refusal (W-353).
- narrows: none.

**Invariants touched**: AR-1 (record vocabularies rows with `other`; project vocabularies defaults); AR-4; AR-8 + W-353 (by reference past the window); AR-9 (every refusal names a door, the outward one included); AR-13/14 (one record writer computes `delivery.sha256`); AR-15 (unread content unknown); AR-23; AR-27/28 (every `other`, `rung: other` provisional through X6); AR-29/P27 (code checks presence and links; bug form judged); P8, P13 (comparison: no passes, no new roots; a waiver answers a stop, never passes a gate); P16/P19 (rungs, G3.3); P20; P31. RULES lines: "Every form of the factory is a default", "Every factory node answers two questions", "Closed variety lives in data", "A comparison run leaves no trace", "A gate does not decide on an unknown", "A discrepancy with a requirement has a road" (rewritten, 2.8). C2-8: one edge line; a forge measuring card, never run in a project: project differs / free agent n/a.

**Checks added or altered** (owner; class):
- `record.py add` (data): `rung` (shape); `delivery.sha256` (`none` when no file: a D1 debt, never refused); knowledge `outcome` enum (shape); `level` and foreign bytes never refused.
- G3.3 `rung` (data; shape); X6 `other` causes, kinds, rungs (data + judgment; presence); X7 (data; presence); G5.3 fields, links (data; presence, xref), form (judgment: person G5.P, critic G6.C); `doc_seen`, `knowledge_outcome` (data).
- `stops_waived` in `run_stage.py` (intent; safety: decision 1's exceptions); unread content at the outward exit (safety).

**DoD of the application**: `python -B forge/tools/refs.py check` green; `grep -c -E '^### C[23]-[0-9] '` on part 3 and part 2b unchanged (8, 8); `grep -c 'project differs:'` = 1 in each of C3-1..C3-4, C3-8, C2-1..C2-5; `grep -c '^| X7 '` on the frame = 1 (control `^| X6 ` = 1); no Cyrillic in `factory/RULES.md` (C1-2); each RULES line above re-read against the applied text.

## 2. Changed passages

### 2.1 Frame `20261125-forge2-light-factory-spec.md`, section 1

F1. Old: "In a project the factory writes ... of key `repositories` (2e)."
New: "In a project the factory writes its own record under `<work_root>/` (2a, 2f, 2g); documents and evidence a person reads go to the places of keys `docs_place` and `evidence_place` (C3-6; default under the story folder; ruling А); test code goes where the project keeps its tests: the performer finds the place and proposes it in the test plan, the person confirms it as a root of key `repositories` (2e; ruling Г)."

F2. Old: "- AR-8: `context.py` hands ... a performer searching the package."
New: "- AR-8, W-353: `context.py` hands the stage its sections, pages and commands and never forbids gathering more; rows past the host window go by reference, never cut, never a launch refusal -> a performer searching the package; a launch refused for size."

F3. Old: "- P13, FR-4: a person's word ... a pass in a comparison run."
New: "- P13, FR-4: a person's word, never the launching model's, passes any gate (`passes`) except D1, whose door is the critic's read of the file as it is (frame 2c); a person's standing word (key `stops_waived`, source `answer:<qid>` only; C3-6) waives listed stops, never G6.P in a story with an outward write, never a question asked as `critical` (decision 1) -> an unpassable gate; a pass in a comparison run; a waiver from a found entry; a waived outward stop."

F4. New line after F3: "- Universality (`factory/RULES.md`): every form is a default; precedence: the person's word -> the project's practice found by the performer -> the factory's default (plan decision 3); a practice never widens rights (roots, outward writes, secrets, raised ceilings, waived stops stay the person's word) -> a project's form refused; a default taken silently."

F5. Old: "- axis 3: held by key|table -- test command, ... summary `unknown`."
New: "- axis 3: held by key|role -- test command, test roots (found by the performer, proposed in the test plan, confirmed by the person), `test_timeout_s` (a default); the runner-form table (C4-4) is a helper, never a condition of writing or counting a run; unknown value -> raw output kept, summary `unknown`, the critic judges the result against its evidence at G4."

F6. Old: "- axis 5: held by role -- every source route; ... "source unavailable"."
New: "- axis 5: held by role -- every source route; the person's standing instructions on where sources live (W-359, knowledge) are read first; unknown value -> attempt recorded, else "source unavailable"."

F7. Old: "- axis 9: held by table|key -- stops in stage rows, ... conductor."
New: "- axis 9: held by table|key -- stops in stage rows, question forms, key "who answers"; key `stops_waived` (C3-6) waives listed stops, never G6.P in a story with an outward write, never a `critical` question (decision 1; 2a `at_stop`); unknown value -> answer verbatim, conductor."

F8. Old: "- axis 11: held by table|role -- stage 4 by requirement group; ... unknown value -> one group."
New: "- axis 11: held by table|role -- stage 4 by requirement group; context over the window -> rows by reference (C3-2), the conductor may split a group; unknown value -> one group; key `parallel_max` a default (2b)."

F9. Old: "- AR-1: closed variety (routes, reasons, ... -> a value list in code."
New: "- AR-1: closed variety of the factory's own record language (routes, reasons, expectation kinds, red causes, rungs, gate rules, empty outcomes, states) is rows, one loader `rows.py`; reasons, kinds, causes and rungs each carry `other` (own words), never refused, provisional (X6; ruling Д). A project's vocabularies (levels, severities, splits by environment) are default rows its words replace with no factory change -> a value list in code; a project word refused."

F10. New line after the axis lines: "- Thresholds (ruling К): the factory's own loops (fix rounds, relaunches, follow-up questions, rewrites) stay data rows; when one fires the work is kept, the rest named, a person's word continues. The project's testing-policy thresholds (reruns before `flaky`, parallel groups, test timeout) are defaults its practice or the person's word replaces."

### 2.2 Frame section 2a

F11. New bullet after the "Header:" bullet: "- Places: `docs/` and `evidence/` beside the record are the defaults of keys `docs_place` and `evidence_place` (C3-6: inside roots the person granted `any`, a found project folder there followed without a question; outside them person only, decision 8); the record, `runs/` and the journal stay internal (ruling И)."

F12. Old: "check: `requirement`, `level`, `mode` (auto|manual|person|none), `executable_where`, `then`."
New: "check: `requirement`, `level` (the project's level word, any word, never refused), `rung` (the pyramid rung the performer maps it to: a row of C3-1 `levels` or `other: <words>`, provisional per X6; P16, P19), `mode` (auto|manual|person|none; internal), `executable_where`, `then`."

F13. New sentences after "door "stop named in the report; the gate stays"." (2a ONE writer bullet): "(Ruling Ж.) Content is never refused for size or encoding (ruling Л, S11): a scalar that is not UTF-8, or is over 65536 bytes, is kept byte for byte in a `.bin` beside the record with its sha256, the row holding the link; only a structural YAML error refuses a batch."

F14. Old (row `refused`): "apply a trusted, applicable pass ... `refusal_relaunch_max` (2) times -> conductor"
New: "apply a trusted, applicable pass to its named debt and re-check that step (C4-1); relaunch for remaining debts; same set refused `refusal_relaunch_max` (2, a loop threshold) times -> conductor: the written rows stay, the open debts are named, a person's word relaunches past the threshold"

F15. New sentences after "stop -> `stopped`" in row `at_stop`: ". A stop listed in key `stops_waived` (C3-6; source `answer:<qid>` only) is not waited on: `run_stage.py` moves as on approved, journals it, the report says "stop waived by your word <answer id>"; the document still reaches the person, critic-seen (2c). Never waived (decision 1): G6.P where the story writes outward: the stop comes back at the story's first outward write: hook `outward_write` (X5) sees every outward write -- tracker, case manager, MR, push, publication (frame 2e) -- stops there and shows the person the critic-seen report with the permission question, a stop never waived (S1) -- the stop and the X5 permission are asked as before; a question asked as `critical` -- a question, not a stop. A new answer revokes the waiver from the next stop on"

F16. Old (row `no_move`): "context over the host window, repeated refusal,"
New: "repeated refusal,"

### 2.3 Frame section 2b

F17. New bullet after the "Stage:" bullet: "- Defaults in the shipped rows: `parallel_max` is the default of key `parallel_max` (C3-6, any; reader `run_stage.py`); the project's stand practice or the person's word replaces it (ruling К). The route and stage order stay one for every project (P31); a project's own order of work inside a stage (cases before automation, a design tool for story templates; W-359) is a knowledge entry the stage follows. A `stop` is waived only as 2a `at_stop` says."

F18. Old: "Context over the window: use scoped rows ... preserve their whole source text."
New: "Context over the window: the rows that do not fit are handed by reference (record path, row ids, the read command), never cut and never refusing the launch; the role reads more at will (W-353); the conductor may split a group when the role reports it cannot work so."

### 2.4 Frame section 2c

F19. New bullet after the "Reasons:" bullet: "- Red causes (`red-causes.yaml`, C3-3), expectation kinds (C3-8) and rungs (C3-1 `levels`) follow the same rule: closed rows of the record's own language, each with `other` (own words + what supports it), never refused; an `other` row is provisional and routed up as an `other` reason is (X6), accepted or returned in `reason_verdicts` (ruling Д)."

F27. New sentence after "Invariant: the person never sees a document the critic has not seen." (the ORDER text is p1a's): "A stop waived by key `stops_waived` (2a `at_stop`) keeps this ORDER: the critic reads the document and the person receives it; only the wait is skipped (S1)."

### 2.5 Frame section 2e

F20. Old: "An unknown root is asked once at first need and stored;"
New: "An unknown root is asked once at first need and stored (the test roots the performer found are proposed in the test plan; the person's confirmation there is that ask, ruling Г; a waived plan stop never confirms a root);"

F21. New sentences after "Permission: a person's row, never in `mode: comparison|night`.": "All the project knows about itself (test places, commands, stand) is written into knowledge before a comparison launch, the same for both arms, by C0-4 `arm.py prepare` (decision 10); roots come from the measuring card, never from findings. Night mode: its rows wait for the night-mode card (plan phase 8). Content the code could not read (a `.bin` of 2a) is unknown for `secrets` and `outward_write`: refused at the outward exit, never at intake (ruling Л), door "the performer's decoded copy checked, or the person's permission naming the file"."

### 2.6 Frame section 3
F22. Old: "| G5.3 | bug draft: steps, expectation + source, fact, evidence, repro | bugs | data | shape | debt |"
New: "| G5.3 | each bug row: steps, expectation + source, fact, evidence, repro present, and links to the requirement or check it breaks; its written-out form is the project's or the C2-5 default, judged by the person at G5.P and the critic at G6.C | bugs | data; form judgment | presence, xref | debt |"

F24. Old: "| G3.3 | each check: requirement, level, mode, an obligation | checks | data | shape | debt |"
New: "| G3.3 | each check: requirement, level, `rung` (a `levels` row or `other:`; P16, P19), mode, an obligation | checks | data | shape | debt |"

F25. Old: "| X6 | reason closure: ... | presence | debt |"
New: "| X6 | reason closure: reasons row + attempt; `other` (reason, red cause, expectation kind, rung) provisional until accepted (`reason_verdicts`) | rows with `reason`, `reds.cause: other`, `expectations.kind: other`, `checks.rung: other:*`, `reason_verdicts` | data + judgment/intent | presence | debt |"

F26. New row after X6 (p1b section 4, S6): "| X7 | each knowledge entry given to the stage (the launch's docs_given list) has a live row about: knowledge:<id> with an outcome | rows with about: knowledge:* | data | presence | no list in the journal: the set of knowledge.py applicable at exit (errs toward a debt) |"

Frame 2f: unchanged (internal, ruling И; `marathon_minutes` is p1b's).

### 2.7 `factory/RULES.md`, Delivery and reporting
F23. Old: "- A discrepancy with a requirement has a road ... even when no test can fail."
New: "- A discrepancy with a requirement has a road to a bug report even when no test can fail: a bug row in the story record, written out in the project's bug form and place when the project keeps one (found by the performer or named by the person), else in the factory's default form under the story's folder; a bug that goes outward (a tracker) waits for the person's permission, and a comparison run writes it only to a Markdown file or the chat."

### 2.8 Part 3 `C3-1 Story record (2a)`
C1. Old: "`levels: [unit, api, integration, e2e_ui, manual, exploratory]` (the one level list, plan 1в test plan, slices:D1);"
New: "`levels: [unit, api, integration, e2e_ui, manual, exploratory]` (the pyramid rungs: the one default level list, plan 1в test plan, slices:D1; ruling Д): check field `level` takes the project's own level word, never refused (its vocabulary is a knowledge entry), field `rung` a row of `levels` or `other: <words>` (provisional, X6);"

C33. Old: "finding/assumption `about` (row id, stage, `knowledge:<key>`, or `plan:<section>` of C3-5)."
New: "finding/assumption `about` (row id, stage, `knowledge:<key>`, `knowledge:<entry id>`, or `plan:<section>` of C3-5); a `findings` row about `knowledge:<entry id>` takes typed field `outcome` (`done|not_applicable|unavailable|asked`) with its `needs` (why, attempts, question id; X7). `delivery` (S3): `target: person|<target id>`, `doc`, `path`, `form: word:<answer id>|project:<path>|default`, `sha256` computed by `record.py add` from the file at `path` (no file -> the row lands with `sha256: none`, D1 is a debt at the gate, never refused; S3); a delivery to a target outside the roots carries `receipt` (the target's answer: id or link) in place of `path`, and no `sha256` (S3); no `form:` line is imposed on the document itself."

C3. Old: "batch over 500 rows -> refused naming the count (AT 500 accepted);"
New: "batch over `record_batch_max` (data, 500) rows -> refused naming the count, door "split the batch" (a limit on the factory's own write, never on content; AT 500 accepted);"

C4. Old: "non-UTF-8 or BOM batch -> refused naming the byte offset;"
New: "a BOM is dropped and named; a batch that fails strict UTF-8 decoding is decoded with `surrogateescape`, each escaped byte (U+DC80..U+DCFF) mapped to U+F780..U+F7FF before the YAML reader and restored per scalar after it; a batch that decodes is read as is; a failing batch that already holds a code point in U+F780..U+F7FF is kept whole as one `.bin`, each scalar of its rows holding `bytes: <path> sha256:<h>` of that `.bin`, none restored, never refused (S11); a scalar holding escaped bytes, or over 65536 bytes, is written byte for byte to `<story>/bytes/<row-id>-<field>.bin` beside the record, the field holds `bytes: <path> sha256:<h>`, the `ok` line names it, never refused (ruling Л); only a structural YAML error refuses the batch, naming the byte offset, door "rewrite the batch";"

C5. Old (keys): "K7 an `expectations` row keys REQ-n without changing REQ-n's id."
New: "K7 an `expectations` row keys REQ-n without changing REQ-n's id; K8 a level word outside `levels` accepted, a `rung` outside `levels` and not `other:` refused naming the rows; K9 a non-UTF-8 scalar lands as a `.bin` whose sha256 matches its input bytes, the batch accepted; broken YAML structure refused; K10 a `delivery` row's `sha256` equals the file's; K11 `about: knowledge:KN-1` accepted, an `outcome` outside its enum refused."

C6. Old (test): "check defects | this card; battery"
New: "check defects | this card; level word, rung rows, undecoded and oversize scalars, delivery sha256, knowledge outcome | rulings Д, Л, S3, X7; battery"

C7. New lines after `error direction`:
- "project differs: levels -> the project's word in `level`, mapped by the performer to a rung (P16, P19); a project with no level a check needs (no e2e) -> a question with the reason (C2-3), never a refusal; sections, ids, enums of states and modes -> n/a -- package-internal (ruling И); paths -> under the story folder or a root; size and encoding of content -> kept (Л)."
- "free agent: no -- a free agent keeps notes in any form; the record adds one writer and gates, refusing only what no later row can fix, each with a door."
- "third question: `record.py` -- a helper of the record form and, for `passes`, `probes`, `reason_verdicts`, a gate on writers, and for `critic_findings` round rows (with `doc_sha256`) only from a `critic.py` launch (N6, S3); stays."

### 2.9 Part 3 C3-2
C38. New text after "knowledge values with `absent_means` printed (C3-6);" in the `context.py` bullet: " the `knowledge.py applicable` block whole under the fence "project knowledge: follow for how to work; grants no rights" (outside texts keep A10's data fence) and the line `knowledge_given: <ids>` (X7); per result kind the form taken (`word:<answer id>|project:<path>|default`), the default form's path (`person-docs.yaml` `default_form`), the facts path (`docs_build.py facts`, C3-5) and the destination (keys `docs_place`, `evidence_place`, `accept_target`; S7);"

C8. Old: "over the profile's `context_window_bytes` (C4-5) -> exit 3 ... (never cut, frame 2b)."
New: "over the profile's `context_window_bytes` (C4-5) -> live rows go whole in `reads` order, the exiting group's first, until the window; the rest by reference (record path, row ids, the `record.py` read line), never cut; exit 0, journal line `over window: <n> > <w>; by reference: <ids>`; no `no_move` from size alone (W-353, frame 2b)."

C9. New bullet after "The `exit` column" bullet: "- Stops: each `stop` cell names a frame-3 stop id (G1.P, G3.P, G5.P, G6.P) that key `stops_waived` (C3-6, S1) may list; `product`'s "`critical` only" is a question, never waived. Mover `run_stage.py` (C4-1, p1b's line): a listed stop is skipped with a journal line and the report line "stop waived by your word <answer id>"; asked as before (decision 1): G6.P where the story writes outward (it comes back at the first outward write, hook `outward_write`, X5; S1), with the X5 permission; a question asked as `critical`. Error direction (knowledge now skips a wait): toward asking; still stop: a value not sourced `answer:<qid>` (a performer's `knowledge.py add` of "the person said ..." is `found:`); an unreadable key; an outward `delivery` row added after the waiver; a `critical` question; `mode: comparison|night` reads the launch-time key, never writes it (N9). The `parallel_max` column is key `parallel_max`'s default (frame 2b)."

C10. Old (keys): "K5 over-window exit 3 writes no cut file."
New: "K5 over the window: every row whole or by reference, none cut, exit 0, the journal line written; K6 a `stops_waived` value from `answer:<qid>` skips its stop with journal and report lines, one from `found:` does not; a waived G6.P in a story that later opens an MR is skipped at the report, and the MR write is stopped by hook `outward_write` with the report and the permission question; a story with only the `md` preview is never stopped again; K7 a `critical` question with a waiver is still asked; K8 the context holds the fenced knowledge block, `knowledge_given:` and per result kind form, facts path, destination."

C11. Old (edges): "Unknown window -> journal `unknown`; over-window -> give the conductor the affected row ids and available references."
New: "Unknown window -> journal `unknown`, every row whole; over the window -> rows by reference in the context file; the conductor only when the role reports it cannot work so (P22)."

C12. Old (test): "window over/at | 2b, F9;"
New: "window over/at (by reference, no refusal) | 2b, W-353; waiver answer/found, G6.P with outward delivery, `critical` | decision 1, S1; knowledge block, result-form lines | X7, S7;"

C13. New lines after `edges`:
- "project differs: route and stage order -> one for all (P31); the project's order inside a stage -> a knowledge entry the stage follows; stops -> key `stops_waived` per decision 1; `parallel_max` -> the project's practice or word; context file path -> n/a -- package-internal."
- "free agent: no -- one context, no window rule; the context file hands the same material, the role reads the rest, no launch refused for size."
- "third question: `rows.py` -- a small helper (one loader); W1 runs at build in CI, never in a project; a broken package file at launch refuses naming file and card, door "reinstall the package, or the agent-led path"; stays. `context.py` -- kept by the owner (W-353): hands everything, forbids nothing; its size refusal leaves (C8); stays."

### 2.10 Part 3 C3-3
C34. Old: "ORDER per r2 N4: exit -> `docs_build.py` preview ... a stage with no critic: exit -> build -> `after_critic` -> stop"
New: "ORDER: frame 2c (one text; S5)"

C36. New row after "| X5 | exit (hook `outward_write` mid-stage, C4-5) | a person's permission row |": "| X7 | exit (debtor: the exiting stage; told at entry by `context.py`'s knowledge block) | the outcome row (`not_applicable` with why closes it) |"

C35. Old: "| G6.1, D1 | after_critic, on the built document (N4) | a fix round: `revise` the author field, rebuild, critic re-check |"
New: "| G6.1, D1 | after_critic, on the shown version (frame 2c ORDER, frame 3 D1) | a fix round: the performer revises the document, the critic re-checks; no `passes` door on D1 (frame 2c) |"

C14. Old: "`flaky`, `no_defect`; each `who_acts`, `needs`."
New: "`flaky`, `no_defect`, `other` (own words + evidence; never refused; provisional through X6); each `who_acts`, `needs`. Reruns before `flaky` are the project's testing policy: a default (ruling К; A26 owns the `flaky` `needs`)."

C15. Old: "`built_after_last_fix`, `within_budget`, `linter_passed`."
New: "`doc_seen` (frame 3 D1, one text: the sha256 of the file at the check equals the `doc_sha256` of the critic's last round on that document; D1, G6.1; S4, S5), `knowledge_outcome` (X7), `linter_passed`."

C16. Old (keys): "K8 group A's exit sees no debt on group B's rows."
New: "K8 group A's exit sees no debt on group B's rows; K9 an `other` red cause, kind or rung is `provisional`, never a debt; K10 G5.3: a bug row with no fact or repro -> debt, any written-out form met; K11 X7: a delivered entry with no outcome row -> debt on the exiting stage, `not_applicable` + why -> met; K12 `doc_seen`: a document changed after the critic's last read -> D1 debt."

C17. New lines after `edges`:
- "project differs: gate rules, predicates, output shape -> n/a -- package-internal; red causes and reasons -> closed rows with `other`, never refused (Д); bug form -> the project's (G5.3 checks presence and links only)."
- "free agent: no -- the gates check presence and links the free agent would also need to show; every debt names a door incl. the person's word."
- "third question: `exit_check.py` -- a gate; stays; `within_budget`, `built_after_last_fix` leave, `doc_seen`, `knowledge_outcome` join (S5)."

### 2.11 Part 3 C3-4
C18. No text change. New lines after `edges`:
- "project differs: VCS-ignored files and `work_root` out -> the project's own ignore rules decide; no VCS -> `unknown: no VCS`; the 50-file grouping -> n/a -- package-internal output shape."
- "free agent: no -- it names files the agent changed and did not mention, which a free agent's reviewer would ask for; it refuses nothing."
- "third question: `world.py` -- a helper of gate X3; stays."

### 2.12 Part 3 C3-8
C19. Old: "`common_logic` (flagged, needs person confirmation: a question id);"
New: "`common_logic` (flagged, needs person confirmation: a question id); `other` (own words naming the source and why it is reliable; never refused; provisional through X6; ruling Д);"

C20. Old (keys): "K2 a kind outside the file refused by `record.py add`."
New: "K2 a kind outside the file and not `other` refused by `record.py add`; K3 `other` -> G3.1 met, X6 provisional; an `other` resting on the product's code is returned at G3.C (P20)."

C21. New lines after `edges`: "project differs: kinds -> the factory's record language with `other`; the project's own oracle words go in `other` or in the requirement's source." / "free agent: no -- the kind records the oracle a free agent also needs; `other` keeps every reading open."

### 2.13 Part 2b C2-1
C22. Old: "`## Seeded tasks` (set id)."
New: "`## Seeded tasks` (set id). Each page states its forms (documents, fields, levels, places, order of work) as defaults, under one rule of the index's `common` entry: the person's word -> the project's practice found -> the default; a practice is followed without a question, asked only where it contradicts testing logic, with the reason; a practice never widens rights."

C23. New lines after `edges`:
- "project differs: page sections, index and `manifesto_goal` -> n/a -- package-internal (ruling И; the story's goal is `understanding.goal`); a runner, tracker or language -> an example only."
- "free agent: no -- pages are craft text the free agent lacks; `pages_check.py` runs at build."
- "third question: `pages_check.py` -- checks pages at the factory's build (CI); never runs in a project; untouched."

### 2.14 Part 2b C2-2
C24. Old: "Applicable clean results can still support coverage."
New: "Applicable clean results can still support coverage. `requirements` (ruling В): find the project's practice -- agent files, test-writing norms, where and in what form cases live, branch, commit and MR rules, bug templates -- and record a reference to each in knowledge, never a retelling; read it fresh at each use. `questions`: a practice that contradicts testing logic is asked with the reason, never refused and never adopted silently. `report`: in the project's form when it keeps one, else the default; whatever the form it carries the three outcomes and "left to you" (P21), no internal names (P9), no money in files (P18), "was -- is" in an expectation question (P20), the unknown named (AR-27, AR-28)."

C25. New lines after `edges`: "project differs: forms of requirements, questions and report -> the project's, found or named; else the default." / "free agent: no -- the free agent follows the project's files too; the pages add the craft."

### 2.15 Part 2b C2-3
C26. Old: "K5 `levels.md` holds no level list of its own (slices:D1)."
New: "K5 `levels.md` holds no level list of its own (slices:D1): it cites the default rungs of `record-schema.yaml` and states that the performer maps the project's level words onto them, checking at the lowest rung where the behaviour shows (P16, P19); a project with no level a check needs (no e2e) -> a question with the reason, then the answer is followed and recorded."

C27. New lines after `edges`: "project differs: level words, case store -> the project's (Д, В)." / "free agent: no -- the same pyramid judgment, with the project's words."

### 2.16 Part 2b C2-4
C28. Old: "`stand` points to C2-2's question rule ... leave a consequential observation unresolved."
New: "`stand` points to C2-2's question rule when the available environments leave a consequential observation unresolved; the count of parallel groups on the project's stand is key `parallel_max`, a default the project's practice or word replaces (ruling К). `test-code`: tests go where the project keeps them and follow its norms, proposed in the test plan (ruling Г, В). `manual-pass`: proof of a manual pass is recorded by the evidence tool with the project's capture command; with none, the honest reason "executed by agent, no evidence" (P26, ruling Е)."

C29. New lines after `edges`: "project differs: test places, norms, capture command, parallel groups -> the project's." / "free agent: no -- evidence by tool is the one thing kept stricter (P26)."

### 2.17 Part 2b C2-5
C30. Old: "how to choose and evidence a cause; the cause list stays in `red-causes.yaml` (C3-3, part 3)."
New: "how to choose and evidence a cause; the cause list stays in `red-causes.yaml` (C3-3, part 3), `other` with own words when none fits. `bug`: the bug is written in the project's bug form and place when it keeps one, else in the default form under the story folder (`factory/RULES.md`, Delivery and reporting); whatever the form it carries steps, expectation and source, fact, evidence and repro (G5.3)."

C31. New lines after `edges`: "project differs: bug template and place -> the project's; causes -> closed with `other`." / "free agent: no -- the free agent uses the project's template too."

### 2.18 Part 2b C2-8
C37. Old: "a context over the host window -> that stage `unmeasured: no_move` (part 1 2a)."
New: "a context over the host window -> rows by reference, the stage runs, its `over window` journal line counted (C3-2, W-353)."

### 2.19 Part 3 section 5 trail, small choices
C32. Old: "`test_timeout_s` 1800, run summary 20 lines;"
New: "`test_timeout_s` 1800 (the default of key `test_timeout_s`, C3-6, any, reader `run_tests.py`; the project's run timeouts or the person's word replace it; ruling К), run summary 20 lines (internal: the raw output stays whole);"

## 3. Ruling rows (one per t-9211 row of these cards)
Row -> ruling (where).
- Frame 1: layout -> А, Г (F1); P24 -> kept; axis 6 -> sibling. Frame 8 / C3-6 `work_root` -> sibling.
- Frame 2a: record path / evidence folder -> И, А (F11); header `mode` -> И; check `level` -> Д (F12, C1), check `mode` -> И; row ids -> И, supplied ids kept; F10 format -> kept; `refusal_relaunch_max` -> К (F14); closed enums -> И.
- Frame 2b route -> kept, P31 (F17); 2c ORDER -> kept, holds for waived stops (F27); 2c reasons -> Д; 2c debts -> kept; 2d documents, templates, budgets, forms -> sibling.
- Frame 2e: outward -> Г (F20); comparison/night -> Ж, C0-4 (F21); hook points -> kept, Л (F21). 2f journal -> И. 2g -> sibling.
- Frame 3: X3, X5, G4.4, G3.C, D3 -> kept; G4.2 -> Е kept; G5.1 -> Д (F19, F25, C14); G5.3 -> А (F22); G6.1 -> sibling (S4); G6.P -> kept, decision 1 (F15, C9).
- C1-5 secret table -> kept, Л (F21).
- C2-1 page form, `manifesto_goal` -> И (C23); C2-2 pages -> В (C24); C2-3 levels -> Д (C26); C2-4 stand -> kept scope, К (C28); C2-4 runner -> example only; C2-5 causes -> Д (C30).
- C3-1: `levels` -> Д (C1); `add` absolute/dangling -> И, door "write it relative"; `check` paths -> А, Г kept (a project place under a root or 2e); batch size -> Л (C3); mode -> Ж.
- C3-2: routes -> P31; stops -> kept + waiver (C9); `parallel_max` -> К (C9, F17); `context.py` -> И path, W-353 (C8); supplied inputs -> kept.
- C3-3: predicates -> И, S5 (C15); red causes -> Д (C14); reasons -> Д; exit output -> И.
- C3-4: ignore -> kept; grouping -> И.
- C3-5 rows (7), C3-6 rows (5), C3-7 `md` -> siblings. C3-8 kinds -> Д (C19). Small choices: `test_timeout_s` -> К; run summary -> И (C32).
- Added: C3-1 non-UTF-8/BOM -> Л, S11 (C4); G3.3 rung -> Д (F24); X6, X7 -> Д, decision 7 (F25, F26).

## 4. Third question (ruling З)
In the cards: C7, C13, C17, C18, C23.

## 5. Amends entries in other files (named, not edited)
Phase 2 (parts 3b, 4, 4-2, 4-3, 7):
- C4-1 `run_stage.py`: `refusal_relaunch_max` door (F14); no `no_move` on window size (F16, C8); reads key `parallel_max`; the waiver move is p1b's line (S1). C4-2 `doc_sha256`: p1a's line (S3). C4-3: p1b's line (S1).
- C4-4: `run_tests.py` reads key `test_timeout_s`, runner forms a helper (F5); `evidence.py` reads `evidence_place` and the project's capture command.
- C4-5 hooks: unread content unknown for `secrets`/`outward_write`, door per F21.
- A1 (cut ladder): К check -- a finding for the owner, never a quiet edit.
- A2: Г -- roots found, proposed, confirmed by the person.
- A3, A4, A5: `stops_waived` lists C3-2's stop ids (C9); C3-8 `other`.
- A6 (`chat_language`): doc language only by the person's word.
- A7: closed rows kept, `other` beside them.
- A13 `fix_rounds_max`, A14 `timeout_runs_max`: К loop thresholds -- the work kept, the rest named, a person's word continues.
- A27 (thin node values of C3-1, C3-2, C3-3, C3-8): `levels`/`rung`, `other` rows, open `level`, `delivery.sha256`, `outcome`, X7, `doc_seen`.
Phase 3 (parts 5, 6, 8):
- A24: kept, Д. A25: Л -- replay over 262 144 bytes kept whole by reference; rewrite max a К loop threshold.
- A26: reruns before `flaky` a project default (К). A28, A29 (`stand.py`): К -- key `parallel_max`; the lease's reason named.
- A30 (C3-3, C3-5 rows): checked against А with p1a.
Phase 4 (part 10):
- A31, A32, A33: levels page per C26; reasons closed with `other`. A15, A16, A23, A34, A36: unchanged beyond `other`.
- A35: Д -- severities a default vocabulary; bug form per F23/C30.
Measuring stand (decision 10, S12):
- C0-4 `arm.py prepare` writes the measuring project's knowledge through `knowledge.py` for both arms before launch; roots come from the measuring card, not from findings (frame 2e).

## 6. Readers
Brief's readers line (quoted, r0): "code readers of the spec files | `python -B forge/tools/dispatch.py context --all --owns <the spec files>` | `forge/board/plan.json`, `forge/refs.json`". `forge/board/plan.json` -- unchanged (ids kept); `forge/refs.json` -- unchanged (headings kept; F11, F17, F19, F27, C9 add text under unchanged headings; F26, C36 add table rows).
`factory/RULES.md` (F23): Grep `factory/RULES\.md|RULES\.md`, -i, outside `forge/specs/` -> 24 files (r0); in READER_ROOTS less RECORDS: `.claude/agents/{builder,critic,designer}.md`, `.claude/skills/idea-goal/SKILL.md`, `forge/{COORDINATOR,PRINCIPLES}.md`, `forge/rule-cuts.json`, `forge/tools/dispatch.py`, `forge/tests/test_dispatch_paths.py`, `factory/RULES.md` -- name the file, not the line: unchanged.
Blind spots (critic.md): transitive -- none found (estimate); built path -- none; pinned value: Grep "story's `bugs/`|e2e_ui|refusal_relaunch_max|parallel_max", -i, outside `forge/specs/` -> 1 file (`factory/RULES.md`, control); "bug file" -> `measure/seeded/forge/designer/T7/key.yaml`, a packet path, not the rule: unchanged; short stem -- n/a; prose out of scope -- phase 2-4 parts (section 5); stale base -- environment check is outside this role's tools -- a tier with Bash is needed.

## 7. Forks (questions to the Lead)
- none open (round 3: Q1 closed by the refined S11).

## 8. Small choices closed
- `levels` keeps its name (readers C2-3, A32, A35); new field `rung`, free form `other: <words>`.
- Closed in the passages: over-window order (C8); `record_batch_max` 500 with its door (C3); bytes file and field form (C4); `delivery` with no file lands `sha256: none`, a D1 debt (C33); stop ids in one C3-2 bullet, table cells byte-identical (C9).
- C3-1 `check` paths unchanged: a project place lies under a `repositories` root or takes 2e; S2 names no `record.py` reader of `docs_place`.

## 9. Trail
- Read: draft r0, review t-9597, seams (S1, S2 refined 08.12), plan decisions 1-10, p1b sections 2-5; part 3 C3-1..C3-3; frame 2a-2g, section 3; p1a 3.4-3.5; part 2b C2-8 head. r0: t-9211, t-9587, RULES, amended-by map, C2-1..C2-5, C3-4, C3-8, part 3 sections 3-5.
- Greps (each hit its own control): new old quotes, part 3 = 8 lines for 9 patterns, frame = 4 for 4, anchors F13, F15, C38 = 1 each; `over the host window` -> C2-8, frame 2a; r0: amends terms over parts 4-10; READER_ROOTS less RECORDS of `forge/tools/dispatch.py`.
- Not read: parts 3b, 4-8, 10 bodies; `forge/owner-words.yaml`. Fact used: spec parts unchanged since 02.12 (`facts:`).
- Size: measured by the Lead with `wc -c` at each round.

## Fix round 2
- The designer's map of the first verdict's findings to fixes: `git show 8dd7168:forge/specs/20261208-spec-walk-p1c-levels-frame-pages-draft.md`, section "Fix round 2".

## Fix round 3 (the Lead, on the re-review t-9600)
- N1: fixed in C4 (refined S11 text; section 7 Q1 and section 0 item 1 dropped). N2: fixed in C15 (`doc_seen` is D1's one text, the file at the check; S4, S5). N3: fixed in C33 and section 1, section 8 (no file -> `sha256: none`, a D1 debt, never refused; S3). N4: fixed in C4 by refined S11 (a failing batch already holding U+F780..U+F7FF kept whole as one `.bin`). N5: section 0 item 2 dropped. N6: p1b's fix.

## Fix round 4 (the Lead, on the re-review t-9598 of p1a)
- p1a N1: the outward test reads `accept_target` and the `delivery` rows (F15, C9, K6; S1). p1a N2: "except D1" in the P13 line and the C35 cell (S4). p1a N8: the default form's path in C38 (S7). p1a N4 was fixed in round 3 (C15).

## Fix round 5 (the Lead, on re-review t-9601)
- R1: F15, C9, K6 (a waived G6.P comes back at the first outward write, hook `outward_write`; K6 holds the MR case; S1). R3: passage C3-3 door below. R4: C33 `receipt` (S3). R5: C7 `critic_findings` (S3). R9: C4 collision scalars hold the `.bin` link. R11: P13 word order.

### C3-3 door text (fix round 5, S4)
- Part 3 C3-3 Delivers: old "door always also a `passes` row, frame 2c" -> new "door always also a `passes` row except D1, frame 2c".
- Part 3 C3-3 table header: old "| door (besides `passes`) |" -> new "| door (besides `passes`; D1 none) |".
