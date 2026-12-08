# Spec walk, phase 1 (part c): frame 2a/2b/2c/2e/2f, variety walk, C3-1..C3-4, C3-8, C2-1..C2-5, the bug-file line (t-9594, designer draft r0, 08.12.2026)

Brief: `forge/specs/20261208-spec-walk-light-plan.md` v3 (rulings Д, Ж, З, И, К, Л; owner's answer 3 = W-374). This file is the only one written; the Lead (or an applier) carries each passage into its file. "Old" = first and last words of the passage, found once in its file; "new" = the full replacement text. Card ids and headings stay (readers `forge/board/plan.json`, `forge/refs.json`). Siblings own frame 2d, 2g, axis 6, C3-5, C3-6, C3-7.

Manifest
- task: t-9594; role: designer; owns: this file only; handoff: this path
- designer: this draft (r0)
- manifest-skip: builder `test:` tables -- no builder node: spec text only; the cards' own test lines are amended in place below
- manifest-skip: `forge/specs/recon/20261208-spec-walk-rulings.md` -- phase 5 file; the ruling rows of section 3 are its input

## 0. Contradictions noticed in the brief
1. Frame section 3 (gate table) is assigned to no draft, yet its G5.3 row fixes the bug form and D1/G6.1 hold the budgets. This draft writes G5.3 (C3-3 owns `gate-rules.yaml`, one row per frame-3 id); D1 and G6.1 are named for the 2d sibling. Fork Q4.
2. Ruling Ж needs a producer that writes the project knowledge for both arms before a comparison launch; the plan keeps C0 cards untouched. Fork Q2.
3. W-374 exempts "the stop before an outward write"; G6.P reads "before MR and any outward write" and is also the report approval. Fork Q1.
4. My cards need code-read values (result places, stop waivers, parallel groups, test timeout) whose home is the C3-6 key table of a sibling draft. Fork Q3.
5. The plan's tool table says `context.py`'s "over window" refusal "is reviewed"; W-353 says context never forbids gathering more. Applied here (C3-2), not a fork: rows beyond the window go by reference, no launch refusal.

## 1. Frame of this draft

**Variety walk** (frame section 1; per axis):
- axis 1: no change -- commands and `repositories` stay keys read by code (C3-6).
- axis 2: no change -- surface kind judged by the performer.
- axis 3: changes -- the runner-form table becomes a helper, never a condition of writing or counting a run; test roots are found by the performer, proposed in the test plan and confirmed by the person (ruling Г; detail in C4-4, phase 2).
- axis 4: no change.
- axis 5: changes -- the person's standing instructions on sources (W-359) are read first.
- axis 6: sibling draft (delivery targets).
- axis 7: no change -- widening rights stays the person's; the parallel-groups count on the project's stand becomes a default (ruling К).
- axis 8: no change (F10 runtime; agent-led path kept).
- axis 9: changes -- a person's standing word waives any stop but the one before an outward write (W-374).
- axis 10: no change -- document language only by the person's word (owner 25.11).
- axis 11: changes -- context over the window: rows by reference, never a refusal (W-353).
- axis 12, 13: no change.
- narrows: none.

**Invariants touched** (frame 1 and `factory/RULES.md`) and how each is kept: AR-1 (closed record vocabularies stay rows, each with a free word; project vocabularies are defaults); AR-4 (relative paths kept, door named); AR-8 + W-353 (context hands everything, by reference past the window); AR-9 (every refusal kept here names a door the refused party has); AR-13/14 (one record writer); AR-15 (one secret table; unread content is unknown for it); AR-23 (empty outcomes unchanged); AR-27/28 (unknown never passes: `other` rows are provisional); AR-29/P27 (code checks presence and links; bug form by critic/person); P8, P13 (comparison: no passes, no new roots; standing waiver is a stop answer, not a gate pass); P16/P19 (rungs); P20 (product code never an expectation kind). RULES lines: "Every form of the factory is a default", "Every factory node answers two questions", "Closed variety lives in data", "A comparison run leaves no trace", "A gate does not decide on an unknown", "A discrepancy with a requirement has a road" (rewritten, section 2.8).

**Checks added or altered** (owner; class):
- `record.py add`: `rung` in `levels` rows or `other:` (data; shape); `level` any word (no check).
- G5.3 new reading (data; xref) + bug form (judgment: critic at G6.C, person at G5.P).
- `exit_check.py` predicate `within_budget` leaves (with frame 2d, sibling).
- `other` red cause and `other` expectation kind: provisional, routed up (data + judgment; presence).
- standing stop waiver read by `run_stage.py` (intent; safety: never the outward stop).

**DoD of the application** (the applier's change check): `python -B forge/tools/refs.py check` green; `grep -c -E '^### C[23]-[0-9] '` on part 3 and part 2b unchanged (8 and 8); `grep -c 'project differs:'` = 1 in each of the 10 edited cards (C3-1..C3-4, C3-8, C2-1..C2-5); no Cyrillic in `factory/RULES.md` (C1-2); each RULES invariant above re-read against the applied text.

## 2. Changed passages

### 2.1 Frame `20261125-forge2-light-factory-spec.md`, section 1

F1. Old: "In a project the factory writes ... of key `repositories` (2e)."
New: "In a project the factory writes its own record under `<work_root>/` (2a, 2f, 2g); the results a person reads (documents, evidence, cases, bugs) go to the project's place for them when the project keeps or names one, else under `<work_root>/` (plan ruling А); test code goes where the project keeps its tests: the performer finds the place and proposes it in the test plan, the person confirms it as a root of key `repositories` (2e; ruling Г)."

F2. Old: "- AR-8: `context.py` hands ... a performer searching the package."
New: "- AR-8, W-353: `context.py` hands the stage its sections, pages and commands and never forbids gathering more; rows past the host window go by reference, never cut, never a launch refusal -> a performer searching the package; a launch refused for size."

F3. Old: "- P13, FR-4: a person's word ... a pass in a comparison run."
New: "- P13, FR-4: a person's word passes any gate (`passes`), never the launching model's; a person's standing word, stored in knowledge and undone by a word, waives any stop but the one before an outward write (W-374) -> an unpassable gate; a pass in a comparison run; a waived outward stop."

F4. New line after F3 (no old text): "- Universality (`factory/RULES.md`): every form is a default; precedence: the person's word -> the project's practice found by the performer -> the factory's default (plan decision 3); a practice never widens rights (roots, outward writes, secrets, raised ceilings stay the person's word) -> a project's form refused; a default taken silently."

F5. Old: "- axis 3: held by key|table -- test command, ... summary `unknown`."
New: "- axis 3: held by key|role -- test command, test roots (found by the performer, proposed in the test plan, confirmed by the person as a root); the runner-form table (C4-4) is a helper, never a condition of writing or counting a run; unknown value -> raw output kept, summary `unknown`, the critic judges the result against its evidence at G4."

F6. Old: "- axis 5: held by role -- every source route; ... "source unavailable"."
New: "- axis 5: held by role -- every source route; the person's standing instructions on where sources live (W-359, knowledge) are read first; unknown value -> attempt recorded, else "source unavailable"."

F7. Old: "- axis 9: held by table|key -- stops in stage rows, ... conductor."
New: "- axis 9: held by table|key -- stops in stage rows, question forms, key "who answers"; a person's standing word waives any stop but the one before an outward write (W-374; 2a `at_stop`); unknown value -> answer verbatim, conductor."

F8. Old: "- axis 11: held by table|role -- stage 4 by requirement group; ... unknown value -> one group."
New: "- axis 11: held by table|role -- stage 4 by requirement group; context over the window -> rows by reference (C3-2), the conductor may split a group; unknown value -> one group; the count of parallel groups is a default (2b)."

F9. Old: "- AR-1: closed variety (routes, reasons, ... -> a value list in code."
New: "- AR-1: closed variety of the factory's own record language (routes, reasons, expectation kinds, red causes, gate rules, empty outcomes, states) is rows, one loader `rows.py`; reasons, expectation kinds and red causes each carry `other` (own words), never refused (ruling Д). A project's vocabularies (levels, severities, splits by environment) are default rows the project's words replace with no factory change -> a value list in code; a project word refused."

F10. New line after the axis lines (no old text): "- Thresholds (ruling К): a loop of the factory's own (fix rounds, relaunches, follow-up questions, rewrites) stays a data row; when it fires the work is kept, the rest is named and a person's word continues it. A threshold of the project's testing policy (reruns before `flaky`, parallel groups on its stand) is a default the project's practice or the person's word replaces."

### 2.2 Frame section 2a

F11. New bullet after the "Header:" bullet (the heading stays): "- Places: `docs/` and `evidence/` beside the record are default places; the project's place for documents and evidence, found or named (a code-read key, C3-6; fork Q3), replaces them; the record, `runs/` and the journal stay internal (ruling И)."

F12. Old: "check: `requirement`, `level`, `mode` (auto|manual|person|none), `executable_where`, `then`."
New: "check: `requirement`, `level` (the project's level word, any word, never refused), `rung` (the pyramid rung the performer maps the level to: a row of C3-1 `levels` or `other: <words>`; P16, P19), `mode` (auto|manual|person|none; internal), `executable_where`, `then`."

F13. Old: "In `mode: comparison|night` it refuses `passes` and outward permission rows, door "stop named in the report; the gate stays"."
New: "In `mode: comparison|night` it refuses `passes` and outward permission rows, door "stop named in the report; the gate stays" (ruling Ж: an honest measuring run). Content is never refused for size or encoding (ruling Л): bytes it cannot decode are kept byte for byte in a file under the story folder with their sha256 and referenced from the field; a limit protects only the record itself (a reference instead of a copy)."

F14. Old (state table, row `refused`): "apply a trusted, applicable pass ... `refusal_relaunch_max` (2) times -> conductor"
New: "apply a trusted, applicable pass to its named debt and re-check that step (C4-1); relaunch for remaining debts; same set refused `refusal_relaunch_max` (2, a loop threshold) times -> conductor: the written rows stay, the open debts are named, a person's word relaunches past the threshold"

F15. Old (row `at_stop`): "`ask.py`; by answer (V4): ... stop -> `stopped`"
New: "`ask.py`; by answer (V4): approved -> `exited` (stage 3 sets `approved_plan_seq`); fixes -> `fix_round` with the words; partial -> returned rows staled, `open`; intent changed -> `approved_plan_seq` `null`, old-intent rows staled, stage 1 or 3 reopened, next approval sets it; stop -> `stopped`. A stop the person waived by a standing word (knowledge, source = the person's verbatim words; W-374) is not waited on: `ask.py` records those words as the answer `approved` with the knowledge entry id, the document still reaches the person, critic-seen as always; never for the stop before an outward write (X5 permission; Q1); a word undoes the waiver from the next stop on"

F16. Old (row `no_move`): "context over the host window, repeated refusal,"
New: "repeated refusal,"

### 2.3 Frame section 2b

F17. New bullet after the "Stage:" bullet: "- Defaults in the shipped rows: `parallel_max` is the factory's default for parallel groups; the project's practice or the person's word on its stand replaces it (a code-read key, C3-6; ruling К). The route and the stage order stay one for every project (P31, plan "what stays fixed"); a project's own order of work inside a stage (cases before automation, a design tool for story templates; W-359) is a knowledge entry the stage follows. A `stop` is waived only as 2a `at_stop` says."

F18. Old: "Context over the window: use scoped rows ... preserve their whole source text."
New: "Context over the window: the rows that do not fit are handed by reference (record path, row ids, the read command), never cut and never refusing the launch; the role reads more at will (W-353); the conductor may split a group when the role reports it cannot work so."

### 2.4 Frame section 2c

F19. New bullet after the "Reasons:" bullet: "- Red causes (`red-causes.yaml`, C3-3) and expectation kinds (C3-8) follow the same rule: closed rows of the record's own language, each with `other` (own words + what supports it), never refused; an `other` row is provisional and routed up as an `other` reason is, accepted or returned in `reason_verdicts` (ruling Д)."

2c otherwise unchanged: ORDER and "the person never sees a document the critic has not seen" hold for a waived stop too (positions 4, 5).

### 2.5 Frame section 2e

F20. Old: "An unknown root is asked once at first need and stored;"
New: "An unknown root is asked once at first need and stored (the test roots the performer found are proposed in the test plan; the person's confirmation there is that ask, ruling Г; a waived plan stop never confirms a root);"

F21. New sentences after "Permission: a person's row, never in `mode: comparison|night`.": "So that the factory does not lose to the free agent there, all the project knows about itself (test places, commands, stand) is written into knowledge before launch, the same for both arms (ruling Ж; producer: Q2). Night mode: its rows wait for the night-mode card (plan phase 8). Content the code could not read (non-UTF-8, over a size) counts as unknown for `secrets` and `outward_write`: it is not published until checked; the refusal stands at the outward exit, never at intake (ruling Л)."

### 2.6 Frame section 2f
Unchanged: journal path, event fields and kinds are internal (ruling И); `marathon_minutes` is C3-6's (sibling).

### 2.7 Frame section 3, row G5.3
F22. Old: "| G5.3 | bug draft: steps, expectation + source, fact, evidence, repro | bugs | data | shape | debt |"
New: "| G5.3 | each bug row: expectation source, evidence and the requirement or check it breaks (links); its form is the project's or the default of C2-5, judged at G6.C and by the person at G5.P | bugs | data; form judgment | xref | debt |"

### 2.8 `factory/RULES.md`, Delivery and reporting
F23. Old: "- A discrepancy with a requirement has a road ... even when no test can fail."
New: "- A discrepancy with a requirement has a road to a bug report even when no test can fail: a bug row in the story record, written out in the project's bug form and place when the project keeps one (found by the performer or named by the person), else in the factory's default form under the story's folder; a bug that goes outward (a tracker) waits for the person's permission, and a comparison run writes it only to a Markdown file or the chat."

### 2.9 Part 3 `C3-1 Story record (2a)`
C1. Old: "`levels: [unit, api, integration, e2e_ui, manual, exploratory]` (the one level list, plan 1в test plan, slices:D1);"
New: "`levels: [unit, api, integration, e2e_ui, manual, exploratory]` (the pyramid rungs: the one default level list, plan 1в test plan, slices:D1; ruling Д): check field `level` takes the project's own level word, never refused (its vocabulary is a knowledge entry, C3-6), field `rung` takes a row of `levels` or `other: <words>`;"

C2. Old: "paths relative (AR-4) and under the story folder or a `repositories` root;"
New: "paths relative to the project root (AR-4) and under the story folder, a `repositories` root or a result place the project named (C3-6);"

C3. Old: "batch over 500 rows -> refused naming the count (AT 500 accepted);"
New: "batch over `record_batch_max` (data, 500) rows -> refused naming the count, door "split the batch" (a limit on the factory's own write, never on content; AT 500 accepted);"

C4. Old: "non-UTF-8 or BOM batch -> refused naming the byte offset;"
New: "a BOM is dropped and named; a field holding bytes that are not UTF-8 (a quote of project material) -> kept byte for byte in `sources/<row-id>-<field>.bin` under the story folder, the field holds `undecoded: <path> sha256:<h>`, the `ok` line names it, never refused (ruling Л); a batch that does not parse as YAML -> refused naming the byte offset, door "rewrite the batch";"

C5. Old (keys): "K7 an `expectations` row keys REQ-n without changing REQ-n's id."
New: "K7 an `expectations` row keys REQ-n without changing REQ-n's id; K8 a check with a project level word outside `levels` is accepted, a `rung` outside `levels` and not `other:` is refused naming the rows; K9 a field with non-UTF-8 bytes lands as a referenced file with its sha256, the batch accepted."

C6. Old (test): "check defects | this card; battery"
New: "check defects | this card; open level word, rung rows, undecoded bytes kept | rulings Д, Л; battery"

C7. New lines after `error direction`:
- "project differs: levels -> the project's word in `level`, the performer maps it to a rung (P16, P19); a project with no level a check needs (no e2e at all) -> a question with the reason (C2-3), never a refusal; sections, ids, enums of states and modes -> n/a -- package-internal (ruling И); paths -> under the story folder, a root or a project-named result place; size and encoding of content -> kept, never refused (Л)."
- "free agent: no -- a free agent keeps notes in any form; the record adds one writer and gates over it and refuses only what no later row can fix, each refusal with a door the performer has."
- "third question: `record.py` -- a helper of the record form (position 3) and, for `passes`, `probes`, `reason_verdicts`, a gate on writers (N6); stays."

### 2.10 Part 3 `C3-2 Stages, routes, loader, W1, context (2b)`
C8. Old: "over the profile's `context_window_bytes` (C4-5) -> exit 3 ... (never cut, frame 2b)."
New: "over the profile's `context_window_bytes` (C4-5) -> live rows go whole in `reads` order, the exiting group's first, until the window; the rest are listed by reference (record path, row ids, the `record.py` read line), never cut; exit 0, the line `over window: <n> > <w>; by reference: <ids>` journaled; no `no_move` from size alone (W-353, frame 2b)."

C9. New bullet after the "The `exit` column" bullet: "- Stops: the shipped `stop` cells stand for every project (position 7). A person's standing word in knowledge (source: the person's verbatim words) waives a stop from then on, any but the stop before an outward write (W-374; frame 2a `at_stop`; Q1). Error direction (knowledge takes a gate-skipping role): `run_stage.py` errs toward asking -- adversarial inputs that still stop: a waiver entry with source `found:`; an entry naming the outward stop; an unreadable or ambiguous entry; an entry written after launch in `mode: comparison|night`. `parallel_max` is a default (frame 2b): the project's practice or the person's word on its stand replaces it."

C10. Old (keys): "K5 over-window exit 3 writes no cut file."
New: "K5 over the window: every row whole or by reference, none cut, exit 0, the journal line written; K6 a person-sourced waiver skips its stop with the words recorded, a `found:` waiver or one naming the outward stop does not."

C11. Old (edges): "Unknown window -> journal `unknown`; over-window -> give the conductor the affected row ids and available references."
New: "Unknown window -> journal `unknown`, every row whole; over the window -> rows by reference in the context file; the conductor only when the role reports it cannot work so (P22)."

C12. Old (test): "window over/at | 2b, F9;"
New: "window over/at (by reference, no refusal) | 2b, W-353; standing waiver person/found/outward | W-374;"

C13. New lines after `edges`:
- "project differs: route and stage order -> one for all (P31); the project's order inside a stage -> a knowledge entry the stage follows; stops -> waivable by the person's standing word but the outward one; `parallel_max` -> the project's practice or word; context file path -> n/a -- package-internal."
- "free agent: no -- the free agent works in one context with no window rule; the context file hands the same material and lets the role read the rest; no launch is refused for size."
- "third question: `rows.py` -- a small helper (one loader of the factory's own tables); `walk` (W1) runs at the factory's build in CI, never in a project; a broken package file at launch refuses naming file and card, door "reinstall the package, or the agent-led path with the craft and tools that load"; stays. `context.py` -- kept by the owner (W-353) on the condition it hands everything and forbids nothing; its size refusal leaves (C8); stays."

### 2.11 Part 3 `C3-3 Gate rules, reasons, red causes, exit check`
C14. Old: "`flaky`, `no_defect`; each `who_acts`, `needs`."
New: "`flaky`, `no_defect`, `other` (own words + evidence; never refused; provisional, routed up as an `other` reason, frame 2c); each `who_acts`, `needs`. Reruns before `flaky` are the project's testing policy: a default (ruling К; A26 owns the `flaky` `needs`)."

C15. Old: "`built_after_last_fix`, `within_budget`, `linter_passed`."
New: "`built_after_last_fix`, `linter_passed` (`within_budget` left with the document budgets, frame 2d; D1 reads `built_after_last_fix`)."

C16. Old (keys): "K8 group A's exit sees no debt on group B's rows."
New: "K8 group A's exit sees no debt on group B's rows; K9 an `other` red cause is `provisional`, never a debt; K10 G5.3 met by a bug row with its links in any form, a debt naming each missing link."

C17. New lines after `edges`:
- "project differs: gate rules, predicates, output shape -> n/a -- package-internal; red causes and reasons -> closed rows with `other`, never refused (Д); bug form -> the project's (G5.3 checks links only)."
- "free agent: no -- the gates check presence and links the free agent would also need to show; every debt names a door incl. the person's word."
- "third question: `exit_check.py` -- a gate; stays; the form-of-document predicate leaves (ruling А)."

### 2.12 Part 3 `C3-4 World diff per group (X3)`
C18. No text change. New lines after `edges`:
- "project differs: VCS-ignored files and `work_root` out -> the project's own ignore rules decide; no VCS -> `unknown: no VCS`; the 50-file grouping -> n/a -- package-internal output shape."
- "free agent: no -- it names files the agent changed and did not mention, which a free agent's reviewer would ask for; it refuses nothing."
- "third question: `world.py` -- a helper of gate X3; stays."

### 2.13 Part 3 `C3-8 Expectation-source kinds`
C19. Old: "`common_logic` (flagged, needs person confirmation: a question id);"
New: "`common_logic` (flagged, needs person confirmation: a question id); `other` (own words naming the source and why it is reliable; never refused; provisional, routed up as an `other` reason; ruling Д);"

C20. Old (keys): "K2 a kind outside the file refused by `record.py add`."
New: "K2 a kind outside the file and not `other` refused by `record.py add`; K3 `other` -> G3.1 met provisionally; an `other` resting on the product's code is returned at G3.C (P20)."

C21. New lines after `edges`: "project differs: kinds -> the factory's record language with `other`; the project's own oracle words go in `other` or in the requirement's source." / "free agent: no -- the kind records the oracle a free agent also needs; `other` keeps every reading open."

### 2.14 Part 2b `C2-1 Craft page form, index, page check`
C22. Old: "`## Seeded tasks` (set id)."
New: "`## Seeded tasks` (set id). Each page states its forms (documents, fields, levels, places, order of work) as defaults, under one rule of the index's `common` entry: the person's word -> the project's practice found -> the default; a practice is followed without a question, asked only where it contradicts testing logic, with the reason; a practice never widens rights."

C23. New lines after `edges`:
- "project differs: page sections, index and `manifesto_goal` -> n/a -- package-internal (ruling И; the story's own goal is `understanding.goal`); a runner, tracker or language -> an example only."
- "free agent: no -- pages are craft text the free agent lacks; `pages_check.py` runs at build."
- "third question: `pages_check.py` -- checks pages at the factory's build (CI); never runs in a project; untouched."

### 2.15 Part 2b `C2-2 Pages: requirements, questions, report`
C24. Old: "Applicable clean results can still support coverage."
New: "Applicable clean results can still support coverage. `requirements` (ruling В): find the project's practice -- agent files, test-writing norms, where and in what form cases live, branch, commit and MR rules, bug templates -- and record a reference to each in knowledge, never a retelling; read it fresh at each use. `questions`: a practice that contradicts testing logic is asked with the reason, never refused and never adopted silently. `report`: in the project's form when it keeps one, else the default; whatever the form it carries the three outcomes and "left to you" (P21), no internal names (P9), no money in files (P18), "was -- is" in an expectation question (P20), the unknown named (AR-27, AR-28)."

C25. New lines after `edges`: "project differs: forms of requirements, questions and report -> the project's, found or named; else the default." / "free agent: no -- the free agent follows the project's files too; the pages add the craft."

### 2.16 Part 2b `C2-3 Pages: check selection + techniques, levels, automate, regression`
C26. Old: "K5 `levels.md` holds no level list of its own (slices:D1)."
New: "K5 `levels.md` holds no level list of its own (slices:D1): it cites the default rungs of `record-schema.yaml` and states that the performer maps the project's level words onto them, checking at the lowest rung where the behaviour shows (P16, P19); a project with no level a check needs (no e2e) -> a question with the reason, then the answer is followed and recorded."

C27. New lines after `edges`: "project differs: level words, case store -> the project's (Д, В)." / "free agent: no -- the same pyramid judgment, with the project's words."

### 2.17 Part 2b `C2-4 Pages: test code, manual pass + evidence, exploration, stand (F22)`
C28. Old: "`stand` points to C2-2's question rule ... leave a consequential observation unresolved."
New: "`stand` points to C2-2's question rule when the available environments leave a consequential observation unresolved; it states that the count of groups in parallel on the project's stand is a default the project's practice or word replaces (ruling К). `test-code`: tests go where the project keeps them and follow its norms, proposed in the test plan (ruling Г, В). `manual-pass`: proof of a manual pass is recorded by the evidence tool with the project's capture command; with none, the honest reason "executed by agent, no evidence" (P26, ruling Е)."

C29. New lines after `edges`: "project differs: test places, norms, capture command, parallel groups -> the project's." / "free agent: no -- evidence by tool is the one thing kept stricter (P26)."

### 2.18 Part 2b `C2-5 Pages: red analysis, bug`
C30. Old: "how to choose and evidence a cause; the cause list stays in `red-causes.yaml` (C3-3, part 3)."
New: "how to choose and evidence a cause; the cause list stays in `red-causes.yaml` (C3-3, part 3), `other` with own words when none fits. `bug`: the bug is written in the project's bug form and place when it keeps one, else in the default form under the story folder (`factory/RULES.md`, Delivery and reporting); whatever the form it carries expectation and source, fact, evidence and how to repeat it (G5.3 links, G6.C)."

C31. New lines after `edges`: "project differs: bug template and place -> the project's; causes -> closed with `other`." / "free agent: no -- the free agent uses the project's template too."

### 2.19 Part 3 section 5 trail, small choices
C32. Old: "`test_timeout_s` 1800, run summary 20 lines;"
New: "`test_timeout_s` 1800 (a default: the project's own run timeouts or the person's word on a stage or the project replace it; ruling К), run summary 20 lines (internal: the raw output stays whole);"

## 3. Ruling rows (one per t-9211 row of these cards)
Key: t-9211 row -> ruling -> where applied.
- Frame 1 layout -> А (result places), Г (test roots by the person) -> F1
- Frame 2a record path / evidence folder -> И (record), А (docs, evidence places) -> F11
- Frame 8 / C3-6 `work_root` -> sibling (C3-6 draft)
- Frame 2a header `mode` -> И kept: internal
- Frame 2a check `mode`, `level` -> `level` Д (F12, C1); `mode` И kept: internal
- Frame 2a row ids -> И; supplied case ids kept (C3-2 door)
- Frame 2a / F10 format -> kept (axis 8 untouched; agent-led path)
- Frame 2a `refusal_relaunch_max` -> К loop threshold, exit + door (F14)
- Frame 2a closed row enums -> И kept: internal
- Frame 2b route -> kept: data row, P31; other requests own route or agent-led (F17)
- Frame 2c ORDER -> kept: gate (positions 4, 5), holds for waived stops
- Frame 2c reasons -> Д kept, `other` never refused
- Frame 2c debts -> kept: gate
- Frame 2d documents, templates, budgets, forms -> sibling (2d)
- Frame 2e outward -> Г kept: safety; test roots proposed in the plan (F20)
- Frame 2e comparison/night -> Ж kept; knowledge before launch; night: waits for the night-mode card (F21)
- Frame 2e hook points -> kept: safety; unread content unknown (Л, F21)
- Frame 2f journal -> И kept: internal
- Frame 2g knowledge -> sibling (2g)
- Frame 3 X3 -> kept (helper of gate)
- Frame 3 X5 -> kept: safety
- Frame 3 G4.2 -> Е kept: another road counts with `obtained_by`
- Frame 3 G4.4 -> kept: `n/a` without `linter`
- Frame 3 G5.1 -> Д: `other` cause (F19, C14)
- Frame 3 G5.3 -> А: links by code, form by critic and person (F22)
- Frame 3 G6.1 -> sibling (2d); G6.P -> kept, waiver scope Q1
- Frame 3 G3.C -> kept: judgment
- Frame 3 D3 -> kept (P9)
- Frame 1 P24 -> kept: content duty
- Frame 1 axis 6 -> sibling
- C1-5 secret table -> kept: safety (AR-15); unread content unknown (F21)
- C2-1 page form -> И kept: internal
- C2-1 `manifesto_goal` -> И kept: internal (C23)
- C2-2 pages -> kept example rule; В added (C24)
- C2-3 levels -> Д (C26)
- C2-4 stand page -> kept stage-2 scope (P31); К parallel default (C28)
- C2-4 runner -> kept: example only
- C2-5 cause list -> Д `other` (C30)
- C3-1 `levels` -> Д (C1)
- C3-1 `add` absolute/dangling -> И (AR-4), door "write it relative"
- C3-1 `check` paths -> А, Г (C2)
- C3-1 batch size -> Л: own-write limit with door (C3)
- C3-1 mode -> Ж kept
- C3-2 routes -> kept, P31
- C3-2 stops -> kept + W-374 waiver (C9)
- C3-2 `parallel_max` -> К default (C9, F17)
- C3-2 `context.py` -> path И; over window З/W-353 (C8)
- C3-2 supplied inputs -> kept (door)
- C3-3 predicates -> И kept; `within_budget` leaves (C15)
- C3-3 red causes -> Д (C14)
- C3-3 reasons -> Д kept
- C3-3 exit output -> И kept
- C3-4 `world.py` ignore -> kept, unknown on no VCS
- C3-4 grouping -> И kept: helper output
- C3-5 rows (6) -> sibling
- C3-6 rows (4) -> sibling
- C3-7 `md` -> sibling
- C3-8 kinds -> Д `other` (C19)
- C3-2 small choices `test_timeout_s` -> К default; run summary -> И (C32)
- added (not a t-9211 row): C3-1 non-UTF-8/BOM batch -> Л (C4)

## 4. Third question (plan ruling З)
| Tool | Answer | In this walk |
|---|---|---|
| `record.py` | helper of the record form; gate on writers of `passes`/`probes`/`reason_verdicts` | stays; levels open, `other` words, bytes kept (C1-C4) |
| `rows.py` | small helper; W1 at build | stays; launch refusal names the agent-led door (C13) |
| `context.py` | kept by the owner (W-353) | stays; size refusal leaves (C8) |
| `exit_check.py` | gate | stays; `within_budget` leaves (C15) |
| `world.py` | helper of gate X3 | stays (C18) |
| `pages_check.py` | build-time only | untouched (C23) |

## 5. Amends entries in other files, for phases 2-4 (named, not edited)
Per the amended-by map; each line = the card, its entry on my cards, what the ruling asks of its phase.
Phase 2 (parts 3b, 4, 4-2, 4-3, 7):
- C4-1 `run_stage.py`: waived-stop move (2a `at_stop`, C9 error direction); `refusal_relaunch_max` door (F14); no `no_move` on window size (F16, C8); `parallel_max` override read.
- C4-3 `ask.py`: records a standing waiver as the answer with the knowledge id; never for the outward stop.
- C4-4 `run_tests.py`, `evidence.py`: runner forms a helper (F5); `test_timeout_s` default (C32); project capture command.
- C4-5 hooks: unread content unknown for `secrets`/`outward_write` (F21).
- A1 (frame 2a `cut`, 2f events): ruling К second-question check of the cut ladder -- a finding for the owner, not a quiet edit.
- A2 (frame 2e OUTWARD, C3-6 `repositories`): Г -- roots found and proposed, confirmed by the person.
- A3, A4, A5 (stops, `person_word`): W-374 waiver reaches the first stop and the plan stop; C3-8 `other`.
- A6 (`chat_language` in the 2a header): doc language only by the person's word.
- A7 (C3-8 `mock_answer_sources`, `red-causes.yaml` `mock_stale`): closed rows kept, `other` beside them.
- A13 `fix_rounds_max`, A14 `timeout_runs_max`: К loop thresholds -- exit that keeps the work and names the rest, door by the person's word.
- A15 (`keep_as_before` `before_from`), A16, A36 (frame 2b `kind`, 2c `explore`): no ruling change beyond `other`.
- A23 (C3-3 `live_ref`): unchanged.
- A27 (thin node values of C3-1, C3-2, C3-3, C3-8): carry `levels`/`rung`, the `other` rows and the open `level`.
Phase 3 (parts 5, 6, 8):
- A24 (`reasons.yaml` `stopped at a cap`, C3-1 `nothing_beyond`, frame 2b filter): kept, Д.
- A25 (`red-causes.yaml` `unclear`; replay rewrite max; replay over 262 144 bytes): Л -- replay kept whole, a reference in the record; rewrite max a К loop threshold with door.
- A26 (C3-3 X4, `flaky` `needs`, C3-1 `findings` `outcome`): reruns before `flaky` a project default (К).
- A28 (X4 by pointer), A29 (`stand.py`, parallel groups): К -- parallel count a default; the lease's reason named in the card.
- A30 (C3-3, C3-5 rows): checked against А with the 2d sibling.
Phase 4 (part 10):
- A31, A32, A33 (C3-2 craft sets, C2-3 `levels`, C3-3 `reasons.yaml`): levels page per C26; reasons closed with `other`.
- A34 (C3-3 `probe_per_autotest`, C3-1 `probes.method`): unchanged.
- A35 (C3-1 severity, `severities.yaml`, bug export): Д -- severities a default vocabulary the project's replaces; bug form per F23/C30.

## 6. Readers
Brief's readers line (quoted): "code readers of the spec files | `python -B forge/tools/dispatch.py context --all --owns <the spec files>` | `forge/board/plan.json`, `forge/refs.json`". Answers: `forge/board/plan.json` -- unchanged (card ids kept); `forge/refs.json` -- unchanged (headings kept; F11, F17, F19 add bullets under unchanged headings).
`factory/RULES.md` (F23): Grep `factory/RULES\.md|RULES\.md`, -i, outside `forge/specs/` -> 24 files; inside READER_ROOTS less RECORDS: `.claude/agents/{builder,critic,designer}.md`, `.claude/skills/idea-goal/SKILL.md`, `forge/COORDINATOR.md`, `forge/PRINCIPLES.md`, `forge/rule-cuts.json` (file list), `forge/tools/dispatch.py`, `forge/tests/test_dispatch_paths.py`, `factory/RULES.md` -- all name the file, none the line: unchanged.
Blind spots (critic.md, Review form): transitive readers -- none found beyond the above (estimate); built path or name -- none; pinned value: Grep "story's `bugs/`|e2e_ui|refusal_relaunch_max|parallel_max", -i, outside `forge/specs/` -> 1 file (`factory/RULES.md`, the positive control); "bug file" -> `measure/seeded/forge/designer/T7/key.yaml` quotes a packet path `bugs/I-7.md`, not the rule: unchanged; short stem -- n/a; prose out of scope -- the spec parts of phases 2-4 (section 5); stale base -- environment check is outside this role's tools -- a tier with Bash is needed.

## 7. Forks (questions to the Lead / owner)
- Q1 (W-374 vs G6.P): (a) G6.P (report approval, "before MR and any outward write") is never waived; (b) G6.P is waivable like the others, and the stop before an outward write is the X5 permission question, never waived. Rec (b): the owner's exemption names the outward write, and X5 already asks it; cost of (a): every story keeps one report wait even with nothing going out.
- Q2 (ruling Ж producer): (a) C0-4 `arm.py prepare` writes the measuring project's knowledge through `knowledge.py` for both arms before launch (one road; amends a C0 card the plan keeps untouched); (b) a hand step in the measuring run cards (C2-7, C4-7) with `knowledge.py`. Rec (a); cost: one C0-4 amends line and a test row.
- Q3 (code-read values homed in the sibling's C3-6 table): result places (docs, evidence), stop waivers, `parallel_max` override, `test_timeout_s` override. (a) the C3-6 sibling carries them as code-read keys (ruling Б: a key with a reader tool); (b) they stay knowledge entries read by code -- breaks Б. Rec (a); the Lead aligns both drafts.
- Q4 (frame section 3 unassigned): (a) this draft carries G5.3 (F22) and the 2d sibling carries D1 and G6.1; (b) a separate pass over frame 3. Rec (a).

## 8. Small choices closed
- `levels` keeps its key name (readers: C2-3, A32, A35); the new field is `rung`.
- `rung` free word form `other: <words>`, matching `other` reasons.
- Over-window order: `reads` order, the exiting group's rows first.
- `record_batch_max` 500 kept as data with door "split the batch" (own-write limit, Л).
- Undecoded bytes file name `sources/<row-id>-<field>.bin`.
- `manifesto_goal` kept internal.
- `within_budget` removed; D1 reads `built_after_last_fix` (subject to the 2d sibling).

## 9. Trail
- Read whole: the plan (v3); t-9211; t-9587; `factory/RULES.md`; the amended-by map; part 2b C2-1..C2-5; part 3 C3-1..C3-4, C3-8, sections 3-5. Read in ranges: frame lines 1-259 (sections 1-4); PRINCIPLES P16 by Grep.
- Not read: parts 3b, 4, 4-2, 4-3, 5, 6, 7, 8, 10 bodies (amends entries by Grep only, `-o` windows); siblings' drafts (not yet present to me); `forge/owner-words.yaml` (W-353, W-374 taken from `facts:`).
- Greps (all case-insensitive where shown; positive controls noted in section 6): amends terms over parts 4-10 (80-line cap reached: further entries may exist -- phase 2-4 designers re-walk their own amends); `^### A\d+` headings; READER_ROOTS/RECORDS in `dispatch.py` (READER_ROOTS = forge/, factory/, .claude/, measure/tools/, .github/, CLAUDE.md, AGENTS.md; RECORDS = forge/specs/, forge/owner-words.yaml, forge/worklist.yaml, logs/journal/).
- Facts from `facts:` used: spec parts unchanged since 02.12 (git log, 0 lines); W-353; W-374; the bug-file line; code readers of the spec files.
- Size: `estimate, not verified` about 33 KB; the Lead runs `python -B -c "import os;print(os.path.getsize('forge/specs/20261208-spec-walk-p1c-levels-frame-pages-draft.md'))"`.
