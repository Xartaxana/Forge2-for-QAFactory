# Hand walk: the launch text of the `tests` performer (automator), group A, first launch, story LOCAL-1

task: t-10132PKP (designer, hand walk). Built from the specs alone: `context.py` (C3-2), `run_stage.py` launch (C4-1), `launches.yaml` (A1, A12) and their amending cards are not built. `factory/data/stages.yaml`, `launches.yaml`, `knowledge-keys.yaml` and `person-docs.yaml` do not exist yet, so every stage-row value below comes from the card text. The only built carriers read are `factory/data/craft-pages.yaml` and the pages under `factory/craft/`.

Conventions:
- `SAMPLE` = a value that depends on earlier stages (sources, product, plan) or on the machine. It is a plausible MyBooks LOCAL-1 value, not a measured one.
- `GAP <card>` = a part the spec names but does not define. Its form is not invented here.
- `form: not given` = the card gives the content but not the wording. The labels used (`goal:` and the like) are this walk's presentation only.
- Text in quotes marked "verbatim" is copied whole from the card. Everything else is a rendering of what the card says the part holds.
- Route `story`, mode `live`. The launch comes after G3.P approved the plan, so `plan` has an `exits` row and `approved_plan_seq` is set. Group A's case author has already returned, so this is the performer's first launch (C4-1 `waiting`, `open`).

## 0. Around the text: the launch chain (C4-1 Launch; A1, A12, C1-8, C4-5, A29)

This part is not prompt text. It is what `run_stage.py next` does before and around it, in the order C4-1 gives:

1. A29 (a): `claim` journal event {stage `tests`, group `A`, kind `performer`, the pid of `next`}. A29 (b): the stand lease for the units of group A's checks (`launches.yaml` row `stand: run`; it would be `walk` if every check in the group were manual).
2. `context.py --story LOCAL-1 --stage tests --group A` writes `.light-factory/stories/LOCAL-1/runs/context-tests-A-1.md`. Section 1 below is that file.
3. `world.py snapshot` (C3-4).
4. `record.note_launch`: one `launches` row: kind `performer`, agent and role as the env gives them, stage `tests`, group `A`, `knowledge_given: [KN-1, KN-2]` (SAMPLE).
5. `host_adapter.launch_line(profile, role, prompt, model)` (C4-5), run from the project root as the working folder. Env (SAMPLE values):
   - `FACTORY_STORY=LOCAL-1`
   - `FACTORY_STAGE=tests`
   - `FACTORY_GROUP=A`
   - `FACTORY_AGENT=<SAMPLE: tests-A-1>`
   - `FACTORY_ATTEMPT=tests/A/1`
   - `FACTORY_KIND=performer`
   - `PATH`: starts with the factory executable folder (C1-8: "a launched role runs `factory <tool>`").
   The A12 tools row is rendered into the launch line, not the text: `read+write+exec` for performer at `tests`.
   The context file reaches the agent as "the launch line's prompt file" (C4-5 `stage_context`). The template line: GAP C4-5 (named, not given in the spec text).
6. A `launch` journal event and a `docs_given` event carrying the same `knowledge_given` ids. The performer's return then asks for its exit.

## 1. The assembled launch text (file `.light-factory/stories/LOCAL-1/runs/context-tests-A-1.md`)

Order: the goal header comes first (C3-2 "Start of the actual agent prompt", K15). After that, the parts follow the sentence order of C3-2's `context.py` paragraph. C3-2 states no other order (gap 5). Parts that amending cards add with no position given are placed last, in part P17 (gap 6). Every path is printed as the resolver prints it, relative to the project root (C4-15).

---

### P1 Goal header (C3-2 "Start of the actual agent prompt", K15; C2-1 `manifesto_goal`) -- form: not given

```
manifesto goal: Improve the quality of the released product by investigating consequential discrepancies, preserving evidence and surfacing open questions.
story goal (understanding UND-1, live): SAMPLE -- Check every way a book can reach the cart in MyBooks and every scenario that uses Add to Cart; whatever does not work, or works illogically, may be a bug; where it is unclear whether something is a bug or acceptable behaviour, ask the person.
stage outcome (tests, group A): Deliver the requested tests and observations for the assigned scope, so results and gaps can be checked independently.
```
Sources:
- The `manifesto_goal` is verbatim from `factory/data/craft-pages.yaml` `common.manifesto_goal`.
- The stage outcome is verbatim from the C3-2 `tests` row.
- UND-1 is SAMPLE, drawn from `measure/mybooks/story/LOCAL-1.md`.
- `tests` does not read `understanding`, but the goal is carried anyway (K15).

### P2 The stage row (C3-2 table; frame 2b fields; A26, A28, A3 amendments)

```
id: tests
name: GAP C3-2 (frame 2b field `name`; the C3-2 table gives no value)
outcome: Deliver the requested tests and observations for the assigned scope, so results and gaps can be checked independently.
reads: [requirements, expectations, checks, questions, runs, evidence, assumptions]
supplied: [requirements, expectations, checks, cases, questions, runs, evidence]
leaves:
  required: [cases, tests, links, runs, results, evidence, exits]
  optional: [delivery, reds, findings, assumptions, questions, requirements, sources, bugs]   # bugs: A28 (d)
craft: [test-case, test-design, test-code, manual-pass, exploration, red-analysis, automate, questions-to-person, stand, deep-look]   # deep-look: A26
craft_ref: [bug]                     # A28: named, not loaded
exit: [G4.1, G4.2, G4.3, G4.4, G4.6, G5.3]   # X1-X7 implied (C3-2); G5.3: A28
after_critic: [G4.5, D1]             # C3-2 column; frame 2b lists no such field (gap 13)
critic: craft                        # the stage's own craft set (F12)
stop: none
grouped: yes
parallel_max: 2
```
Notes:
- `expectations` and `checks` would also be optional leaves only while `plan` has no `exits` row (A3). That does not hold here, so they are absent.
- The printed row lists `cases` as a required leave, but C3-2 makes the case author its one writer at `tests` (gap 11).

### P3 Group check list (C3-2 `context.py`, K12; C3-1 `record.group_checks(story, "A")`) -- SAMPLE rows

The live `checks` rows of group A, in record order. Two of the expectations carry `check_group: A`.
```yaml
- id: CHK-1
  seq: 41
  stage: plan
  by: plan-1:performer
  from: EXP-1
  state: live
  obtained_by: record.py
  requirement: REQ-1
  level: api
  rung: integration
  mode: auto
  executable_where: local stand
  then: "POST /api/cart with a book id in stock returns 200 and GET /api/cart lists that book with quantity 1"
- id: CHK-2
  seq: 42
  stage: plan
  by: plan-1:performer
  from: EXP-1
  state: live
  obtained_by: record.py
  requirement: REQ-1
  level: e2e
  rung: ui
  mode: manual
  executable_where: local stand
  then: "Add to Cart on the catalogue card and on the book page each puts the book in the cart shown in the header"
- id: CHK-3
  seq: 43
  stage: plan
  by: plan-1:performer
  from: EXP-2
  state: live
  obtained_by: record.py
  requirement: REQ-2
  level: api
  rung: integration
  mode: auto
  executable_where: local stand
  then: "Setting the quantity to 12 stores 12"
```
If the list were empty, it would print instead: `checks of this group: none`.

### P4 Craft pages, whole (C3-2 "its craft pages whole"; A26 set + "after each page the rows of its data files whole"; A21 How checked)

Each page goes in whole. Here each is one line per file. Line counts are measured (Grep count of `^` over `factory/craft`). Byte sizes are not measured because this role has no shell: estimate, the Lead runs `wc -c factory/craft/*.md`.

1. `factory/craft/test-case.md`: ABSENT. It is not in `factory/craft/` and has no row in `craft-pages.yaml` (gap 1).
2. `factory/craft/test-design.md`: 130 lines, bytes not measured.
3. `factory/craft/test-code.md`: 79 lines, bytes not measured.
4. `factory/craft/manual-pass.md`: 48 lines, bytes not measured.
5. `factory/craft/exploration.md`: 32 lines, bytes not measured.
6. `factory/craft/red-analysis.md`: 127 lines, bytes not measured.
7. `factory/craft/automate.md`: 53 lines, bytes not measured.
8. `factory/craft/questions-to-person.md`: 85 lines, bytes not measured.
9. `factory/craft/stand.md`: 38 lines, bytes not measured.
10. `factory/craft/deep-look.md`: 55 lines, bytes not measured.

About these pages:
- After each page come its data-file rows. There are none: `craft-pages.yaml` has no `data` column (A26, W-498PKP).
- Every page has the sections Outcome, Craft, How checked and Examples. On all 15 pages, How checked reads "Not generated yet: the rules your work is checked against will be listed here." (gap 2).

### P5 Live rows of `reads`, whole and byte-equal to the record (C3-2; frame 2a typed fields) -- SAMPLE rows

```yaml
requirements:
- {id: REQ-1, seq: 7, stage: sources, by: sources-1:performer, state: live, obtained_by: record.py, text: "A book can be added to the cart from every place the app offers Add to Cart", source: "story/LOCAL-1.md: 'Все пути как товар может попасть в корзину'"}
- {id: REQ-2, seq: 19, stage: sources, by: sources-1:performer, state: live, obtained_by: ask.py, text: "Typing a multi-digit number into the cart quantity field (for example 12) must give 12", source: "answer:LOCAL-1/Q-3"}
expectations:
- {id: EXP-1, seq: 38, stage: plan, from: REQ-1, state: live, requirement: REQ-1, kind: explicit_requirement, readiness: implemented, check_group: A}
- {id: EXP-2, seq: 39, stage: plan, from: REQ-2, state: live, requirement: REQ-2, kind: person_word, readiness: implemented, check_group: A}
- {id: EXP-3, seq: 40, stage: plan, from: REQ-3, state: live, requirement: REQ-3, kind: explicit_requirement, readiness: implemented, check_group: B}
checks: [CHK-1, CHK-2, CHK-3 as in P3; CHK-5 of group B whole -- gap 10]
questions:
- {id: Q-3, seq: 18, stage: sources, form: critical, text: "Does a multi-digit quantity have to work?", answer: "Typing a multi-digit number into the cart quantity field (for example \"12\") must give 12.", speaker: person}
runs:
- {id: RUN-1, seq: 25, stage: product, obtained_by: stand.py, variant: default, build: "SAMPLE: unmeasured"}
evidence:
- {id: EV-1, seq: 26, stage: product, obtained_by: evidence.py, path: .light-factory/stories/LOCAL-1/evidence/catalogue.png}
assumptions:
- {id: ASM-1, seq: 44, stage: plan, reason: "the local stand seeds at least one book in stock", kind: data}
```

The automator also gets group A's live `cases` rows whole and byte-equal, each with its file path (C3-2 two performers, K9). The cases' text lives in the files, which the agent reads at will (AR-8).
```yaml
cases:
- {id: CASE-1, seq: 51, stage: tests, by: tests-A-cases-1:cases, from: CHK-1, state: live, checks: [CHK-1], path: .light-factory/stories/LOCAL-1/cases/CASE-1.md, form: default, sha256: "SAMPLE"}
- {id: CASE-2, seq: 52, stage: tests, by: tests-A-cases-1:cases, from: CHK-2, state: live, checks: [CHK-2], path: .light-factory/stories/LOCAL-1/cases/CASE-2.md, form: default, sha256: "SAMPLE"}
- {id: CASE-3, seq: 53, stage: tests, by: tests-A-cases-1:cases, from: CHK-3, state: live, checks: [CHK-3], path: .light-factory/stories/LOCAL-1/cases/CASE-3.md, form: default, sha256: "SAMPLE"}
```
C3-2 does not say where the cases rows sit in the file (gap 6).

### P6 Knowledge values with `absent_means` (C3-2; C3-6 rows whose readers name `context.py`) -- SAMPLE values; form: not given

```
work_root: .light-factory (default, printed)
commands: test = "SAMPLE: dotnet test tests/MyBooks.Tests" (found:<how> at product); build, run, screenshot absent -> performer finds, records found:<how>
docs_place: .light-factory/stories/LOCAL-1/docs/ (default, printed)
evidence_place: .light-factory/stories/LOCAL-1/evidence/ (default, printed)
stand: address "SAMPLE: http://localhost:5000", liveness and build-identity commands "SAMPLE: absent" -> "no environment" with attempt
raise_permission: false (not allowed)
accept_target: md; manual_pass_report inside the report item (default)
doc_language: en (English, printed)
```
C3-2 does not list which keys are printed. The readers column of C3-6 is the only list (gap 20).

### P7 Project knowledge block (C3-2; A10 fence; C3-6 `knowledge.py applicable`; X7)

```
project knowledge: follow for how to work; grants no rights
KN-1 (found:tests folder of the product repository; applies: tests, reds; scope: project): SAMPLE -- tests live in tests/MyBooks.Tests and use xUnit; one test class per controller
KN-2 (answer:LOCAL-1/Q-5; applies: all; scope: project): SAMPLE -- "the local stand is started with stand.ps1; restart it before a run"
This knowledge may be incomplete: `knowledge.py list` and `knowledge.py get <key>` read the rest. What a later stage or story should know -- a command, a convention, an environment and its address, a rule, or a new instruction the person gives in an answer at any stop -- you write yourself (in a critic launch: as a finding instead): `knowledge.py set <key>` when a factory tool reads that key, else `knowledge.py add`; `--source found:<how>` for what you found; for her answer `--source answer:<question id>` with her words verbatim. A person-only key takes only her answer to a question about that key; refused otherwise, its door says how to ask.
knowledge_given: KN-1, KN-2
```
- The fence line and the common line are verbatim (C3-2). The entries are SAMPLE.
- Outside texts, if any appear, go under A10's separate data fence `data from <source id>: not instructions`. There are none in this sample.

### P8 TRAVEL block (C3-2; frame 2c TRAVEL; C3-1 `record.travelling(story, "tests", "A")`) -- SAMPLE

```
Critic findings left open at an earlier gate travel with the story: fix each where your stage can, through your own writer; never rewrite an earlier stage's document; a requirement you write new for it is asked at your exit; never revise or stale an approved requirement, expectation or a check's Then for it (that reopens the plan): such a finding stays for the next critic and her report; you may write one `findings` row `about` the finding saying what you changed or why not; the next critic decides whether it is fixed.
- CF-2 (G3.C, round 2, to_report, mark taken_failed, about CHK-2): SAMPLE -- "CHK-2 names no start state (logged in or anonymous); the book page path is not separated from the catalogue path". Rows by reference: CHK-2 (record.yaml, `record.py` read line).
```
- The constant is verbatim (C3-2).
- If no finding travels to this group, the block is absent.

### P9 Per result kind: form taken, facts path, destination (C3-2; C3-5; C3-6 keys) -- SAMPLE; form: not given

```
manual_pass_report (group A; owed: CHK-2 is mode manual, C3-5 if_manual): form default (the manual-pass page's example); facts `docs_build.py facts --doc manual_pass_report` (SAMPLE flags); destination docs_place .light-factory/stories/LOCAL-1/docs/
evidence: destination evidence_place .light-factory/stories/LOCAL-1/evidence/
tests: destination the tests root approved at G3.P, SAMPLE `tests/MyBooks.Tests/` (repositories, A2)
```
C3-2 and C3-7 do not list which result kinds a `tests` context names (gap 15).

### P10 Tool command lines (C3-2; AR-8; C3-3; C3-6; C4-4; C4-3) -- form: not given (gap 7)

```
record.py add | revise | stale | empty | check   (the one writer of the record)
exit_check.py --story LOCAL-1 --stage tests --group A --when exit   (run before your return to see every debt with its doors)
run_tests.py run --command "<command>" --timeout <s>   (test time excluded from your wall cap, A1)
run_tests.py record --output <file> --command "<the run, in words>" --obtained-by "<who, where>" --evidence <link>
evidence.py   (the project's capture command, C4-4)
ask.py ask --form critical ...   (a question to the person)
knowledge.py get <key> | list [--all] | applicable --stage tests --story LOCAL-1 | set <key> | add
```
- The named tools are the ones C3-2 names. The argument shapes come from the text of C3-3, C4-4, C4-5 and C3-6 where those cards give them. The `evidence.py` capture syntax is not given in the cards read.
- C1-8 has a launched role run `factory <tool>`, not `record.py` (gap 9).

### P11 Relaunch block (C3-2; C4-1 Relaunch block)

None. This is a first launch: no cause, no round, no debts.

### P12 Chat language and rows file (C3-2; D4, A5, A6) -- SAMPLE

```
chat_language: ru
write the rows file for manual_pass_report
```
The person wrote LOCAL-1 in Russian, so `chat_language` is SAMPLE `ru`.

### P13 Change line (C3-2; G3.5, A8)

GAP C3-2 / A8. With a base, the line reads "change: <n> hunks in <m> files; `world.py hunks` lists them", plus the base used and its source. For LOCAL-1 the answer file `no-change-current-code.md` says "current code". The plan would then hold `empty: no_change_given`, and the card defines no line for that case (gap 14).

### P14 Late requirement line (C3-2; A3) -- verbatim

```
a requirement found now: `record.py add` with `found_while`; the person is asked at your exit
```
This line is present because any REQ written after approval is late (frame 2a Derived).

### P15 Plan-unentered line (C3-2; A3, AR-10)

Absent: the record holds an `exits` row of `plan`.

### P16 Sources line (C3-2 as amended by A37) -- verbatim, because the `tests` row holds an optional `sources` leave

```
(amend:A37) A source you find at this stage is a `sources` row of this stage (no second stop): a `source_outcome` and the fields its `source-outcomes.yaml` row needs (A37 L1, L7); G1.1 checks it at this exit; it is listed in Found late of the next document.
```

### P17 Parts the amending cards add to the context, position not given (gap 6)

**P17a Caps and measures (A1; "`context.py` names the caps, how they are measured, and how to record a run made by another authorized tool") -- content per A1, form: not given**
```
caps (performer, tests; temporary until C2-8/C4-7 measure): context 300000 tokens (input + cache-write + cache-read of your latest model call); wall 1200 s (your wall clock minus the time of your run_tests.py runs); 80 turns (watchdog); at 80 %: a note "<left>; record what is done and ask exit"; at 100 %: the launch is cut, every written row kept, the rest handed on by name
story wall: 7200 s (temporary: 6 x the stage wall cap), minus the time the factory waits for the person
a run made by another tool: run it through `run_tests.py run --command` so its time is excluded, or bring it in with `run_tests.py record`
```

**P17b Write scope (A2, A12, "`context.py` prints the launch's write scope at entry"; project places) -- content per A2/A12, form: not given**
```
write scope (performer, tests: read + write + exec; no web): you may write under work_root (.light-factory, never factory/ inside it), under the tests roots approved at G3.P (SAMPLE: tests/MyBooks.Tests/), and at product-root paths matching that root's test_form (SAMPLE: none approved); project places: none set by the person. Any other write is refused, door "record it, use the normal writing stage, or ask the person for this write (`ask.py ask` with `permits`, C4-3)".
```

**P17c Keys that need the person's words (A10 (3), "context.py prints the keys that need the person's words") -- content per A10**
```
person-only keys: repositories (tests roots, test forms: by approval only), mock_base (by approval only), raise_permission, doc_language, caps, work_root, who_answers, stand.account, stand.secret_names (and each variant's), stops_waived; person outside the granted roots: docs_place, evidence_place, stand.lease_place
```

**P17d Bug page pointer (A28 TOLD AT ENTRY, from `craft_ref`) -- verbatim**
```
bug page: factory/craft/bug.md -- read it before your first bugs row or before verifying a filed bug's fix
```
`factory/craft/bug.md`: 103 lines, bytes not measured. It is named, not loaded.

**P17e "the X1 and X7 lines" (A27 C3-2 thin node):** GAP A27. They are named in the thin node and defined nowhere in C3-2 (gap 8).

### P18 Load line (C3-2; AR-11) -- SAMPLE

```
start_load_bytes: SAMPLE 98000
```
This walk includes the line, but C3-2 does not say whether `context.py` prints it into the file or to stdout (gap 16). C4-1 journals it. `stage_start_load` is `null`, so the number is reported and nothing is compared. The window is not exceeded (SAMPLE), so every row goes whole.

---

## 2. What the agent learns, and where (DoD 2)

| question | where in the text, or GAP |
|---|---|
| task | Partly told. P1 gives the stage outcome; P3 the group's checks; P5 the cases; each page's Outcome section (P4). GAP C3-2/C4-1: no part names the automator's assignment (automate the auto checks from the cases, walk the manual ones, return a defective case to its author). The agent sees only `FACTORY_KIND=performer` (gap 3). |
| goal | P1: manifesto goal, story goal UND-1 with its row id, stage outcome (K15). |
| what done means | Partly told. P2 gives the `exit` and `after_critic` rule ids, with no text. P10 gives `exit_check.py --when exit`, which prints the debts with their doors. GAP A21/C2-1: every page's How checked is "Not generated yet" (gap 2). GAP frame 3 X2: the three exit answers of the `exits` leave are told nowhere (gap 12). |
| what to read | P4 (pages), P5 (rows and case files), P6/P7 (knowledge, plus `knowledge.py list/get`). The record goes by reference with the `record.py` read line (C3-2 window rule). P17d (bug page on demand). |
| what to write and where | P10 (`record.py`, `run_tests.py`, `evidence.py`), P9 (destinations per result kind), P17b (write scope), P2 (leaves). P7 (knowledge: `set`/`add`). P14 (late REQ). P16 (sources). P8 (a `findings` row about a travelling finding). GAP C3-2: which leaves are this launch's and which are the case author's (gap 11). GAP C3-1/A32 L6: the `returns: case` road is told by no page (gap 4). |
| what to hand to the next stage | P2 required and optional leaves. The `reds` reads (`requirements, checks, cases, tests, runs, results, evidence`) are not printed to `tests`. The record is the handoff (A35), which is not stated in the text. GAP frame 3 X2 (gap 12). |
| when to stop and ask | P4 `questions-to-person.md` (whole). P10 `ask.py ask --form critical`. P7 common line (person-only keys: ask). P17c (key list). P8 (a finding needing an approved row stays). The 80 % cap note arrives at run time (A1 `observe` verdict), not in the text. The "last relaunch" line exists only in relaunch blocks (C4-1). |
| limits | P17a (A1 caps and measures; form not given). P18 (load line). |
| tools | P10 (command lines), P17b (write scope). The A12 tools row goes into the launch line, not the text (section 0). GAP C1-8 vs C3-2 on the tool name form (gap 9). |

## 3. Gaps (one line each; one-line fix where it is ours to name)

1. C3-2 / A32 L24 / E5: the `tests` craft set names `test-case`, but there is no `factory/craft/test-case.md` and no `craft-pages.yaml` row. By W1 and part10 E5 the `tests` stage is unlaunchable today. Fix: land C2's `test-case` page and row before any `tests` launch.
2. A21 / C2-1: How checked is the placeholder "Not generated yet" on all 15 pages. "What done means" reaches the agent only as rule ids (P2) and through an `exit_check.py` run.
3. C3-2 (two performers) / C4-1: no context part tells the automator its role and assignment. Only the env `FACTORY_KIND=performer` differs from the case author's launch.
4. C3-1 `findings.returns: case` / A32 L6: no page in the set tells the automator how to return a defective case. `test-case` is absent and `test-code` has no such line (Grep with a positive control).
5. C3-2: the `context.py` paragraph lists the parts but fixes no order, except goal first (K15) and data rows after each page (A26). Here the paragraph's sentence order is used.
6. A1, A2/A12, A10 (3), A28 `craft_ref`, C3-2 automator cases: each says `context.py` prints its part but gives no position.
7. C3-2 / A1 / A2 / A12: the wording of the goal header, caps, write-scope, result-kind and tool-command lines is not given (only their content).
8. A27 (C3-2 thin node): "the X1 and X7 lines" are named and defined nowhere.
9. C3-2 vs C1-8: C3-2 prints `record.py ...` lines, while C1-8 has a launched role run `factory <tool>`, giving two forms for the same tool lines.
10. C3-2: at a grouped stage, it is unclear whether the `reads` rows are every group's or the group's own. `checks` then appear twice (the P3 list and P5).
11. C3-2: the printed row shows `cases` as a required leave to the automator, whose one writer is the case author. The context says nothing about whose leave is whose.
12. Frame 3 X2: the "three exit answers" owed in the `exits` leave are told by no context part (How checked is a placeholder).
13. Frame 2b vs C3-2 / A28: the frame's stage fields lack `after_critic` and `craft_ref`, so the printed row's field set differs between frame and card.
14. C3-2 / A8: the change line's form is not defined when the record holds `empty: no_change_given` (LOCAL-1: "current code").
15. C3-2 / C3-7: the result kinds a `tests` context names (manual_pass_report, evidence, tests, cases?) are not listed.
16. C3-2 (AR-11): `start_load_bytes` is "printed", but it is not said whether into the context file or to stdout.
17. C3-2: the `tests` row has no `name` value (frame 2b field).
18. C4-5 / C4-1: the launch line template, and how the prompt file is handed over, are not in the spec text. The value form of `FACTORY_AGENT` and the `agent`/`role` words are not defined.
19. C3-2 K15 vs two performers: for the case author, the spec does not say whether it is a "scoped launch" with its own assignment or gets the stage outcome (see the sibling paragraph).
20. C3-2 / C3-6: which knowledge keys are printed with `absent_means` is not enumerated (here: those whose C3-6 readers name `context.py`). Whether `caps` (A1) and `mock_base` (A7) are printed is open.

## 4. Sibling: the case-author launch of group A (what differs)

The case author of group A launches first (C4-1 `waiting`: a check with mode auto, manual or person has no live case) and differs in these ways:
- Kind and env: kind `cases` (A1, `before: performer`), `FACTORY_KIND=cases`, attempt counted the same way.
- Tools: read+write_work+exec (A12), so it writes case files under `work_root` and rows through `record.py`, never a test file or the product. That means no tests root in its write-scope line (P17b).
- Stand: `stand: none`, so no lease. It writes and never runs, so the caps line has the same numbers ("caps as `performer` until measured") but no run-time exclusion matters.
- `parallel_max`: its launches never count against it.
- Context: the same craft set whole (C3-2 "Both get the stage's craft set whole"), including the absent `test-case` page that is its own (gap 1). It does not get the group's `cases` rows block (P5 tail), because it writes them. Its first act is to land each supplied case (`obtained_by`, original id and words verbatim, `path`), then write one full case per check of the group with no live case.
- Relaunch block (later relaunches): on a return, the block names every open return and the cases they name (cause `cases returned`; C4-1 `open`, K9).
- Open questions: whether its goal header carries the stage outcome or "its own assignment" (K15, gap 19), and whether it is a "performer launch" that gets `knowledge.py set`/`add` (C3-2 says only "in a performer launch") -- open.
- Unchanged: the goal, knowledge block, TRAVEL block (findings about a `cases` row go to it in a fix round, C4-1), chat line, late-REQ line and sources line read as for the automator.

## 5. Reading trail

- C3-2: the whole card, including the context.py paragraph, the goal header and K15.
- Amending cards for C3-2: A26 (the C3-2 bullet), A10, A27 (the C3-2 thin node line), A28 (Delivers (d) TOLD AT ENTRY), C4-11 (amends: rows.py only). A36 and A37 are read through C3-2's own lines (the explore row; the sources line).
- C4-1: Delivers Launch, `waiting`, `open`, the Relaunch block, keys K15/K11.
- Amending cards for C4-1: A1 (whole), A2 (Delivers, F71), A3 (whole), A12 (whole), A29 (a)(b), C1-8 (the amends text naming C4-1).
- Frame: 2a (header, sections, typed fields), 2b, 2c TRAVEL, and section 3 rows X1-X7, G4.x, G5.3 and D1.
- C3-5: Delivers and its table. C3-6: the key table. C4-5: Delivers, for `stage_context` and `launch_line`. A8: Delivers. part10: E5 and the L6/L24 rows.
- Repository: `factory/data/craft-pages.yaml`; Grep over `factory/craft` (line counts with `^`; How checked placeholder 15/15; the `returns: case` absence, with a positive control giving 46 hits for `returns|\bcases?\b` -i). `measure/mybooks`: LOCAL-1.md, project.yaml, SOURCES.md, and the answers `no-change-current-code.md` and `cart-quantity-multidigit.md`.
- Not read: A33 (amends A26), A35 beyond its L6 row, the A7 G4.6 predicate text, A36 and A37 bodies beyond the lines C3-2 carries, and part 4-3.
