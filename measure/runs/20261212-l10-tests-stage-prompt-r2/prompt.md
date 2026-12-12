# Hand walk r2: three launch texts of story LOCAL-1 (MyBooks) walked again from the cards (launch-text spec N3)

task: t-10217PKP (designer, hand walk). Base: the cards as the working tree holds them, taken as main 1a3d6c87 (the Lead's fact `git log origin/main -1`; this role has no shell: that the tree equals it is `estimate, not verified`). r1: measure/runs/20261211-l10-tests-stage-prompt/prompt.md (t-10132PKP). Nothing here is built: `context.py`, `run_stage.py`, `host_adapter.py`, `stages.yaml`, `launches.yaml`, `knowledge-keys.yaml`, `gate-rules.yaml` do not exist; every value comes from card text. Built carriers read: `factory/data/craft-pages.yaml`, `factory/data/assignments.yaml`, `factory/craft/test-case.md` (Grep).

Conventions (as r1):
- `SAMPLE` = a value that depends on earlier stages or the machine; plausible for MyBooks LOCAL-1, not measured.
- `GAP <card>` = a part a card names but does not define; its form is not invented. New gaps carry ids `N<n>` (section 5).
- `form: not given` = the card gives the content, not the wording; the rendering shown is this walk's only.
- "verbatim" = copied whole from the card or data file, with each `<tool>.py` printed `factory <tool>` as frame f1 and C3-2 LAUNCH TEXT require ("Every other line is its constant as quoted in this card, each `<tool>.py` in it printed `factory <tool>`").
- Route `story`, mode `live`, after G3.P approved the plan (`plan` has an `exits` row). Group A holds CHK-1 (auto), CHK-2 (manual), CHK-3 (auto); group B holds CHK-5 (SAMPLE). Paths are relative to the project root (C4-15). The installed package is P = `.light-factory/factory/` (C4-14), so an index `file` `factory/craft/<id>.md` prints `.light-factory/factory/craft/<id>.md` (derived from C4-14's P; C4-15's mapping of an index `file` under P was not read: estimate).
- Order (C3-2 POINTER): goal header, assignment, due lines, pointer; then the `context.py` paragraph's sentence order; then the LAUNCH TEXT bullet's own line (`you write as`); then amending cards' parts by card number (A1 caps, A2/A12 write scope, A10 person keys).

## 0. Around text A: the launch chain (C4-1 Launch, A1, A12, A29, C4-5)

1. A29 claim and the stand lease (`launches.yaml` `stand: run` for the performer at `tests`).
2. `context.py --story LOCAL-1 --stage tests --group A` writes `.light-factory/stories/LOCAL-1/runs/context-tests-A-1.md` (section 1). Its stdout holds only `start_load_bytes: <n>` (n = that file's bytes; SAMPLE 31000) and, over the window, the `over window` line; neither is in the file (C3-2 t5). `run_stage.py` carries both on the launch's journal event (m2).
3. `world.py snapshot`; `record.note_launch` (kind `performer`, agent `tests/A/2`, role `performer`, `knowledge_given: [KN-1, KN-2]` SAMPLE).
4. Attempt: `tests/A/2` -- n = 1 + the earlier `launches` rows of LOCAL-1, `tests`, `A` (frame 2f); the case author's launch (text B) was row 1.
5. Env: `FACTORY_STORY=LOCAL-1`, `FACTORY_STAGE=tests`, `FACTORY_GROUP=A`, `FACTORY_ATTEMPT=tests/A/2`, `FACTORY_AGENT=tests/A/2` (the bytes of `FACTORY_ATTEMPT`, m1), `FACTORY_KIND=performer`; `PATH` starts with the running executable's folder, absolute in the env only (m7), so `factory <tool>` runs.
6. `host_adapter.launch_line(profile, role, prompt, model)`: the profile's `launch_line` argv with `{model}`, `{role}` = `performer`, `{tools}` = A12's rendering of `read+write+exec`, `{turn_cap}` = `turn_cap_arg` with `{n}` = 80 (claude-code: `--max-turns`, `80`); `prompt_via` `stdin` or `arg`: the agent's first message is the whole context file, never a sentence asking it to open the file (m4). The claude-code argv list and its `prompt_via` value: "written at this card's build, its `launch` point PROVED by C4-13's probe" (C4-5) -- a build value by the card's own word, shown here as SAMPLE, not a GAP of the text.

## 1. Text A: the automator, group A, first launch (`context-tests-A-1.md`)

### A1 Goal header (C3-2 K15, LAUNCH TEXT) -- form given
```
manifesto goal: Improve the quality of the released product by investigating consequential discrepancies, preserving evidence and surfacing open questions.
story goal (UND-1): SAMPLE -- Check every way a book can reach the cart in MyBooks and every scenario that uses Add to Cart; what does not work, or works illogically, may be a bug; where unsure whether it is a bug, ask the person.
stage outcome: Deliver the requested tests and observations for the assigned scope, so results and gaps can be checked independently.
```
manifesto goal verbatim (`craft-pages.yaml` `common.manifesto_goal`); outcome verbatim (C3-2 table, `tests`).

### A2 Assignment (C3-2; `assignments.yaml` row performer/tests) -- verbatim, no label
```
You are the automator of one group of checks; its case author writes the cases. Automate the checks marked automated, walk those marked by hand on the stand with evidence of each attempt, run what you wrote and record each run and result against its check; a case you find defective goes back to its author as a return while you go on. Why: the person decides from results anyone can check again. You hand over tests, runs, results, evidence and the manual pass report to the tests critic; the red analysis takes every red and open suspicion.
```

### A3 Due lines (C3-2 POINTER; C2-1 How checked LINE FORM) -- form given, row words GAP C3-3 (N1)
Head line, verbatim (C2-1), `ask.py` printed `factory ask`:
```
A rule marked after the critic reads is checked once the critic has read, against what your return left in place: have in place what its doors name; a door naming `critic.py` is not your move. In `mode: live` every rule below except D1 also passes by the person's word: `factory ask ask --form critical --cause <id> --tried ...` naming the rule, its rows in the question's `holds` (`factory_refusal` when you judge the debt wrong)
```
One line per rule, `<id> (<when>; <predicate>): <debt> -- doors: <door>`. The rules: X1-X7 at every stage, the `tests` exit cell G4.1-G4.4, G4.6 plus G5.3 (A28 (d): "due at `product` and `tests` too"), after_critic G4.5, D1. Doors: C3-3's table, verbatim. Predicates: tied to the row by C3-3 or an A card for X5 (A2), X7, G4.1 (A23), G4.5, G4.6 (A7), D1; for X1, X2, X3, X6, G4.3, G4.4, G5.3 matched by name from C3-3's closed predicate list (a reading); X4, G4.2: none named. `<debt>`: gate-rules.yaml's `debt` words, which no card writes (N1); the frame 3 `check` cell stands in brackets so the walk can be read.
```
X1 (exit; row_or_empty): [debt words: GAP C3-3; frame 3: each required leave has a row or `empty:`] -- doors: the row, an `empty:` row, a named reason
X2 (exit; exit_answers): [GAP C3-3; frame 3: three exit answers; "nothing" is a row] -- doors: the row, an `empty:` row, a named reason
X3 (exit; world_unreferenced): [GAP C3-3; frame 3: each project file the group's agent made/changed and each run referenced] -- doors: reference the file/run in a row
X4 (exit; <predicate: GAP C3-3>): [GAP C3-3; frame 3: no stale row among the stage's rows] -- doors: the row, an `empty:` row, a named reason
X5 (exit; outward_permitted): [GAP C3-3; frame 3: nothing outward without a live `permissions` row covering it] -- doors: a live `permissions` row covering the write (`factory ask` from her answer)
X6 (exit; reason_closed): [GAP C3-3; frame 3: reason closure] -- doors: the row, an `empty:` row, a named reason (`other` provisional until a `reason_verdicts` row)
X7 (exit; knowledge_outcome): [GAP C3-3; frame 3: each knowledge entry given has a live row about: knowledge:<id> with an outcome] -- doors: the outcome row (`not_applicable` with why closes it)
G4.1 (exit; live_ref): [GAP C3-3; frame 3: each check/test links a live requirement] -- doors: field, link, applicable run, tool evidence or reason; G4.1 live requirement ...
G4.2 (exit; <predicate: GAP C3-3>): [GAP C3-3; frame 3: each planned obligation: applicable run or tool evidence, or reason] -- doors: field, link, applicable run, tool evidence or reason
G4.3 (exit; xref_both_ways): [GAP C3-3; frame 3: links whole both ways] -- doors: as G4.2
G4.4 (exit; linter_passed): [GAP C3-3; frame 3: linter passes ... `n/a`] -- doors: as G4.2; G4.4 `n/a` without `linter`
G4.6 (exit; mock_sourced): [GAP C3-3; A7: each substituted side names a mock under a `mock_base` path and an answer source] -- doors: in the same card (A7)
G5.3 (exit; fields_present): [GAP C3-3; frame 3: each bug row: steps, expectation + source, fact, evidence, repro ...] -- doors: as G4.2
G4.5 (after the critic reads; probe_per_autotest, rerun_per_agent_run): [GAP C3-3; frame 3: each autotest has a probe ...] -- doors: `factory critic` relaunched for the unprobed tests ... else a "not proven" row to the report
D1 (after the critic reads; doc_seen): [GAP C3-3; frame 3: each due document present ...] -- doors: in place at the return, read after the critic: the document at its `delivery` row's `path` ...
```
Line order: not given (frame 3 order used). The X1 line "names the stage's required leaves with their filters" (C2-1, A26): its words are N1's.

### A4 Pointer (C3-2 POINTER; `craft-pages.yaml` as built) -- form given, data verbatim
```
Craft pages: read a page when its action comes, not before; read any other page whenever it helps.
before you find the sources and take the requirements apart: the list, contradictions, silences, read: .light-factory/factory/craft/requirements.md, .light-factory/factory/craft/test-design.md
before you ask a person a question, read: .light-factory/factory/craft/questions-to-person.md
before you work out what a change touches and what it could break, read: .light-factory/factory/craft/impact-analysis.md
before you take a first look at the product or run a smoke check, read: .light-factory/factory/craft/exploration.md, .light-factory/factory/craft/stand.md
before you prepare the stand and its data, or check that the stand is fit, read: .light-factory/factory/craft/stand.md, .light-factory/factory/craft/test-data.md
before you choose checks and their expected results, read: .light-factory/factory/craft/requirements.md, .light-factory/factory/craft/check-selection.md, .light-factory/factory/craft/test-design.md
before you decide the level of a check: unit, API or interface, read: .light-factory/factory/craft/levels.md
before you decide what to automate, how many tests and where mocks go, read: .light-factory/factory/craft/automate.md, .light-factory/factory/craft/test-doubles.md
before you pick examples: values, combinations, states, scenarios, read: .light-factory/factory/craft/test-design.md
before you write a test case, read: .light-factory/factory/craft/test-design.md, .light-factory/factory/craft/test-case.md
before you write an automated test, read: .light-factory/factory/craft/levels.md, .light-factory/factory/craft/automate.md, .light-factory/factory/craft/test-case.md, .light-factory/factory/craft/test-code.md, .light-factory/factory/craft/test-data.md
before you walk a check by hand, read: .light-factory/factory/craft/test-case.md, .light-factory/factory/craft/manual-pass.md, .light-factory/factory/craft/stand.md, .light-factory/factory/craft/test-data.md
before you break a flow or look deeper than the requirements, read: .light-factory/factory/craft/test-design.md, .light-factory/factory/craft/deep-look.md
before you build a test framework or a mock system from scratch, read: .light-factory/factory/craft/automate.md, .light-factory/factory/craft/test-doubles.md, .light-factory/factory/craft/test-data.md
before you take a red apart, narrow a failure down or judge a flaky test, read: .light-factory/factory/craft/red-analysis.md
before you write a bug report, read: .light-factory/factory/craft/red-analysis.md, .light-factory/factory/craft/bug.md
before you verify a filed bug's fix, read: .light-factory/factory/craft/impact-analysis.md, .light-factory/factory/craft/test-code.md, .light-factory/factory/craft/manual-pass.md, .light-factory/factory/craft/bug.md
before you find the regression to hand over with a change, read: .light-factory/factory/craft/impact-analysis.md, .light-factory/factory/craft/regression.md
before you run a regression on request: choose by risk, run, tell a new failure from a known one, report, read: .light-factory/factory/craft/report.md, .light-factory/factory/craft/impact-analysis.md, .light-factory/factory/craft/regression.md, .light-factory/factory/craft/test-code.md, .light-factory/factory/craft/manual-pass.md, .light-factory/factory/craft/stand.md, .light-factory/factory/craft/red-analysis.md
before you write a report or a summary, read: .light-factory/factory/craft/report.md
before you make, mask or isolate test data, read: .light-factory/factory/craft/test-data.md
before you check an API: its requests, answers and errors, read: .light-factory/factory/craft/api-and-contract.md
before you check a contract between services, or whether an interface change breaks its users, read: .light-factory/factory/craft/api-and-contract.md
before you make stubs, mocks or a simulation of an external service, read: .light-factory/factory/craft/test-doubles.md
before you reproduce a report from outside or re-check stale open bugs, read: .light-factory/factory/craft/red-analysis.md, .light-factory/factory/craft/bug.md
When your work ends, record your path: each action you took, in order, with the pages you read for it and its gap, if any: no_page (no page fit: you used your own experience and checked the result), partial (a page covered part: you added your own and say what lacked), not_found (a page existed but the pointer did not lead you to it), file_missing (a page the pointer names is absent: a package defect, never a pass), fact_missing or permission_missing (you gathered evidence or left the question open: experience never replaces a fact or a permission), tool (a factory tool failed). Name only action ids and page names, never task text, addresses, accounts or product details. Write it once with the collect tool's path command and repeat it in your last message.
```
25 action lines, pages in index row order, from the built index (its `read_when` cells for check-selection, regression, stand, red-analysis and bug, and its later actions and pages, differ from the pointer spec's E: the page specs landed after it; the built file is the carrier). The index holds 20 page rows and `factory/craft/` 20 `.md` files, the same names (Glob, section 7).

### A5 Stage line (C3-2 LAUNCH TEXT; frame 2b order) -- form given
```
stage: tests (tests)
reads: requirements, expectations, checks, questions, runs, evidence, assumptions
supplied: requirements, expectations, checks, cases, questions, runs, evidence
leaves: required: cases, tests, links, runs, results, evidence, exits; optional: delivery, reds, findings, assumptions, questions, requirements, sources, bugs
craft: test-case, test-design, test-code, api-and-contract, manual-pass, exploration, red-analysis, automate, test-doubles, questions-to-person, stand, test-data, deep-look
exit: G4.1, G4.2, G4.3, G4.4, G4.6, G5.3
after_critic: G4.5, D1
critic: craft
stop: none
grouped: yes
parallel_max: 2
```
- `name` `tests` (t7). `supplied` from C3-2's "Supplied `tests` inputs" bullet (the table has no column). `bugs` leave and G5.3: A28 (d). `deep-look`: A26 (`tests` + deep-look). Ranges expanded to ids: form not given.
- `leaves`: LAUNCH TEXT gives `<values, comma-joined>` for a field frame 2b holds in two parts (`required|optional`); the `required: ...; optional: ...` split is this walk's rendering (N3).

### A6 The group's checks and the rest of `reads` (C3-2 t1, K9) -- SAMPLE rows
```yaml
checks:                      # record.group_checks(LOCAL-1, "A"), once
- {id: CHK-1, seq: 41, stage: plan, from: EXP-1, state: live, requirement: REQ-1, level: api, rung: integration, mode: auto, executable_where: local stand, then: "POST /api/cart with a book in stock returns 200 and GET /api/cart lists it with quantity 1"}
- {id: CHK-2, seq: 42, stage: plan, from: EXP-1, state: live, requirement: REQ-1, level: e2e, rung: e2e_ui, mode: manual, executable_where: local stand, then: "Add to Cart on the catalogue card and on the book page each puts the book in the cart shown in the header"}
- {id: CHK-3, seq: 43, stage: plan, from: EXP-2, state: live, requirement: REQ-2, level: api, rung: integration, mode: auto, executable_where: local stand, then: "Setting the quantity to 12 stores 12"}
checks of other groups, by reference: CHK-5 (B); read: <the `record.py` read line: GAP C3-1/C3-2, N2>
requirements: [REQ-1, REQ-2, REQ-3 whole, as r1 P5]
expectations: [EXP-1, EXP-2 (check_group A), EXP-3 (check_group B) whole]
questions: [Q-3 whole]; runs: [RUN-1]; evidence: [EV-1]; assumptions: [ASM-1]
cases:                       # the automator only (K9), each with its file path
- {id: CASE-1, seq: 51, stage: tests, by: "tests/A/1:cases", checks: [CHK-1], path: .light-factory/stories/LOCAL-1/cases/CASE-1.md, form: default, sha256: SAMPLE}
- {id: CASE-2, ..., checks: [CHK-2], path: .light-factory/stories/LOCAL-1/cases/CASE-2.md}
- {id: CASE-3, ..., checks: [CHK-3], path: .light-factory/stories/LOCAL-1/cases/CASE-3.md}
```
The `by` value `tests/A/1:cases` follows m1 (r1 had `tests-A-cases-1:cases`, an invented form).

### A7 Key lines (C3-2 t2; C3-6 rows whose `readers` name `context.py` or `every tool`) -- form given, `get`'s value form not given (N14)
```
work_root: default: .light-factory (absent_means: default, printed)
commands: SAMPLE test = "dotnet test tests/MyBooks.Tests" (source found:<how>) -- `get`'s value-with-source form not given
docs_place: default: <story>/docs/ (absent_means: default, printed)
evidence_place: default: <story>/evidence/ (absent_means: default, printed)
stand: SAMPLE address "http://localhost:5000" (source found:<how>) -- form as `commands`
raise_permission: default: false (absent_means: not allowed)
accept_target: default: md; doc id manual_pass_report: report, inside the report item (absent_means: md + preview; manual_pass_report inside the report item)
doc_language: default: en (absent_means: English, printed)
mock_base: default: none (absent_means: no base)
```
- The row set is the C3-6 table (8 rows) plus `mock_base`, whose readers "include `context.py`, so the automator sees it at entry" (C3-6, landed by the knowledge spec k15; Grep, section 6). `caps` prints only in A1's line (A18); `change_ref` (reader `world.py hunks`) is not printed.
- Order: the table's; where the appended rows (`caps`, `mock_base`, `change_ref`) sit in `knowledge-keys.yaml` is not said (`mock_base` placed last).
- Three `absent_means` cells carry forge ids ("(plan V13)", "(F4)", "(decision 8)" in other cells); they are dropped above: whether the built rows keep them is the C3-6 builder's (observation, no gap).

### A8 Knowledge block (C3-2; A10 fence; C3-6 `applicable`, AREAS) -- fence and common line verbatim, entries SAMPLE
```
project knowledge: follow for how to work; grants no rights
KN-1 (rank: found; applies: tests, reds; scope: project): SAMPLE -- tests live in tests/MyBooks.Tests and use xUnit
KN-2 (rank: person; applies: all; scope: project): SAMPLE -- the local stand starts with stand.ps1; restart it before a run
This knowledge may be incomplete: `factory knowledge list` and `factory knowledge get <key>` read the rest. What a later stage or story should know -- a command, a convention, an environment and its address, a rule, or a new instruction the person gives in an answer at any stop -- you write yourself (in a critic launch: as a finding instead): `factory knowledge set <key>` when a factory tool reads that key, else `factory knowledge add`; `--source found:<how>` for what you found; for her answer `--source answer:<question id>` with her words verbatim. A person-only key takes only her answer to a question about that key; refused otherwise, its door says how to ask.
knowledge_given: KN-1, KN-2
```
- Areas: MyBooks has one area (SAMPLE: no `area` row), so no `areas:` line and every byte as before areas (C3-6 AREAS, K14). With an `area` row the `areas:` line would stand right after the fence line.
- Entry line form (`applicable`'s print): not given beyond its fields (rank, `applies`, `area`, link); rendering only.

### A9 TRAVEL block (C3-2; frame 2c) -- constant verbatim, finding SAMPLE
```
Critic findings left open at an earlier gate travel with the story: fix each where your stage can, through your own writer; never rewrite an earlier stage's document; a requirement you write new for it is asked at your exit; never revise or stale an approved requirement, expectation or a check's Then for it (that reopens the plan): such a finding stays for the next critic and her report; you may write one `findings` row `about` the finding saying what you changed or why not; the next critic decides whether it is fixed.
- CF-2 (G3.C, to_report, taken_failed, about CHK-2): SAMPLE -- "CHK-2 names no start state (logged in or anonymous)". Rows by reference: CHK-2.
```

### A10 Result kinds (C3-2 t3, LAUNCH TEXT) -- form given
```
result manual_pass_report: form default; facts factory docs_build facts --story LOCAL-1 --doc manual_pass_report --group A; destination .light-factory/stories/LOCAL-1/docs/
result evidence: destination .light-factory/stories/LOCAL-1/evidence/
result bugs: form default; facts none; destination md (.light-factory/stories/LOCAL-1/delivery/md/)
```
- `manual_pass_report`: owed (CHK-2 `mode: manual`, C3-5 `if_manual`). `evidence`: the leaves hold it.
- `bugs`: t3 gives it "where the stage row's leaves hold `bugs`", and A28 (d) puts `bugs` in the `tests` leaves; K18's example names only `manual_pass_report` and `evidence` for a `tests` group (N4). Facts for bugs: no command named for `tests` (`--form bug_or_not` is the `reds` body): `none` is a reading. How `destination` prints an `md` target (id, folder, both): form not given.

### A11 Tool lines (C3-2 paragraph order; LAUNCH TEXT, frame f1, C1-8) -- form given; purpose words not given (N3)
```
factory record add --stage tests --by tests/A/2:performer --batch <file|->  (<purpose: not given>)
factory exit_check --story LOCAL-1 --stage tests --group A --when exit  (see every debt with its doors before your return)
factory run_tests run --command "<command>" --timeout <s>  (<purpose: not given>)
factory evidence capture ...  (<purpose: not given>)
factory ask ask --form critical ...  (<purpose: not given>)
factory knowledge get <key> | list [--all] | applicable --stage tests --story LOCAL-1 | set <key> --value <v> --source <s> --by tests/A/2:performer | add ...  (<purpose: not given>)
factory collect path ...  (<purpose: not given>)
```
- One line per tool, `factory <tool>` (no `<tool>.py` anywhere). No `factory =` line: the launch env sets `PATH` (m7). Argument shapes from C3-1 (`add`, `revise`, `stale`, `empty`, `check`), C3-3, C4-4 (`run`, `record`), C3-6; `evidence capture` arguments and `collect path` arguments not walked (C4-4, C4-9).
- `<what it is for>`: C3-2 gives words for `exit_check` only ("which the performer may run before its return to see every debt with its doors"); for the rest no words are quoted (N3).

### A12 Relaunch block (C4-1): none (first launch).

### A13 Chat and rows file (C3-2; D4, A5, A6) -- SAMPLE
```
chat_language: ru
write the rows file for manual_pass_report
```

### A14 Change line (C3-2 t4, A8) -- form given, verbatim filled
```
change: no base named (`change_ref` unset); a change you find: `factory knowledge set change_ref --value <ref> --source found:<how> --by <agent:role>`, then `factory world hunks` lists it; the plan's attempt: SAMPLE -- the person answered "current code": no change to diff
```
LOCAL-1's answer `no-change-current-code.md` says "current code"; SAMPLE: `diff_hunks` holds `empty: no_change_given`. The `--by <agent:role>` placeholder is the constant's; the value is the `you write as` line (A16).

### A15 Late-requirement line (C3-2, A3) -- verbatim
```
a requirement found now: `factory record add` with `found_while`; the person is asked at your exit
```
Plan-unentered line: absent (`plan` has an `exits` row).

### A16 Sources line (C3-2, A37) -- verbatim (the row holds an optional `sources` leave)
```
(amend:A37) A source you find at this stage is a `sources` row of this stage (no second stop): a `source_outcome` and the fields its `source-outcomes.yaml` row needs (A37 L1, L7); G1.1 checks it at this exit; it is listed in Found late of the next document.
```
The constant carries forge ids (`amend:A37`, `A37 L1, L7`, `G1.1`) into a factory text: observation, as in r1.

### A17 `you write as` (C3-2 LAUNCH TEXT, m1) -- form given
```
you write as: tests/A/2:performer
```

### A18 Caps (A1; LAUNCH TEXT) -- form given, values A1's
```
caps (performer at tests): context 300000 tokens (input + cache-write + cache-read tokens of your latest model call); wall 1200 s (your wall clock minus the time of your run_tests runs); turns 80 turns (watchdog); story wall 7200 s (the story's wall clock minus the time the factory waits for the person); at 80 %: <left>; record what is done and ask exit; at 100 %: the launch is cut, every written row kept, the rest named
a run made by another tool: run it through `factory run_tests run --command` so its time is excluded
```
`<how measured>` and the cut words are A1's content rendered (A1 MEASURES, its 80 % note verbatim). Whether `story_wall_s` is "a cap" of this line: A1 lists it with the caps (rendering).

### A19 Write scope (A2, A12; LAUNCH TEXT) -- form given
```
write scope (performer at tests, tools read+write+exec): you may write under .light-factory (never .light-factory/factory/), under SAMPLE tests/MyBooks.Tests/ (the tests root approved at G3.P), at SAMPLE no test-file-form path; project places: none; any other write is refused, door "record it, use the normal writing stage, or ask the person for this write (`factory ask ask` with `permits`, C4-3)"
```
The door is A12's, verbatim; it carries "C4-3" (a forge id) in a factory text: observation.

### A20 Person keys (A10 (3); LAUNCH TEXT) -- form given
```
only the person's word sets: work_root, repositories (tests roots, test forms: by approval), raise_permission, who_answers, stops_waived, doc_language, secret_patterns, caps, mock_base (by approval), stand.account, stand.secret_names, stand.variants.<v>.account, stand.variants.<v>.secret_names; outside the granted roots also: docs_place, evidence_place, stand.lease_place, accept_target md:<path>
```

### A21 Load line (C3-2 t5): on stdout only, not in the file (section 0, step 2).

## 2. Text B: the case author, group A, first launch (`context-tests-A-1.md` written first; C4-1 `waiting`)

Env: `FACTORY_KIND=cases`, `FACTORY_ATTEMPT=tests/A/1`, `FACTORY_AGENT=tests/A/1`; `launches.yaml` `stand: none` (no lease); tools `read+write_work+exec`. Byte-equal to text A (K16, K18): A1 goal header, A3 due lines (the stage row's: C3-2 POINTER names no other set for `cases`), A4 pointer, A5 stage line, A7 key lines, A8 knowledge block, A9 TRAVEL (group A's set), A13 chat line, A15, A16, A20. A6 without the `cases` block (K9: the automator only); A12 none. What differs:

### B2 Assignment (row cases/null) -- verbatim
```
You are the case author of one group of checks. Land each supplied case as given (supplier, original id, words), write one full case for each check marked automated, by hand or by a person that no live case covers, and answer each case returned to you; you run nothing. Why: the automator works from your cases; the project may keep them. You hand over the cases to the launch that started yours: your group's automator at the tests stage.
```

### B10 Result kinds (t3, K18: "a `cases` launch -> `cases` alone")
```
result cases: form default; facts none; destination md (.light-factory/stories/LOCAL-1/delivery/md/)
```
The line names the delivery destination (`accept_target`), while the case file goes "where the work keeps its results (on a flow, the story's cases folder)" (test-case page) -- `<story>/cases/` by frame 2a's `path` default, printed by no line of this text (N5).

### B11 Tool lines: as A11 with `--by tests/A/1:cases`. Whether a `cases` launch is "a performer launch" that gets `knowledge set`/`add` (C3-2 tool lines; C3-6 CALLERS) is not said: C3-2 calls the case author one of "two performers", A1 makes it its own kind (N10). `run_tests` and `evidence` lines print to a launch that "runs nothing" (no rule narrows tool lines by kind: observation).

### B14 Change line: base part as A14; the tail "a change you find ..." is "in a performer launch" only: N10 again.

### B17, B18, B19
```
you write as: tests/A/1:cases
caps (cases at tests): context 300000 tokens (...); wall 1200 s (...); turns 80 turns (...); story wall 7200 s (...); at 80 %: ...; at 100 %: ...
a run made by another tool: run it through `factory run_tests run --command` so its time is excluded
write scope (cases at tests, tools read+write_work+exec): you may write under .light-factory (never .light-factory/factory/); project places: none; any other write is refused, door "record it, use the normal writing stage, or ask the person for this write (`factory ask ask` with `permits`, C4-3)"
```
Caps "as `performer` until measured" (A1).

### B21 Load line: stdout only, as A.

## 3. Text C: the agent-led brief (`run_stage.py start --story LOCAL-1 --route none --follows story --mode live`, first start)

Printed by `start` (C4-1); nothing is launched through `host_adapter`, no launch env, no `launches` row. Order: the goal header and assignment first (C3-2: "The agent-led path carries the same brief"; K16 lists the brief), then C4-1's list order. SAMPLE: the harness has no PROVED `launch` point.

### C1 Goal header -- partly GAP (N8, N9)
```
manifesto goal: Improve the quality of the released product by investigating consequential discrepancies, preserving evidence and surfacing open questions.
Задача: Проверить функционал "Add to Cart" в приложении. Все пути как товар может попасть в корзину и все сценарии где этот функционал используется.
Мы проверяем что функционал работает, всё что не работает или работает не логично может быть багом. Если есть сомнения баг это или допустимое поведение, то надо спросить пользователя.
Что уже было сделано: стори "task/XPANBFLFA-44.xml". Выгруженный тикет это не то что мы тестируем, это то что уже было сделано. Из него можно брать требования, но нельзя ими ограничиваться.
Код самого приложения: https://github.com/e-semenyuk/MyBooks
Стенд: локальный
<the unconfirmed-intent line: GAP C3-2 (N8)>
```
- No live `understanding` row at a first start, so "use the supplied request and say which intent remains unconfirmed" (C3-2): the request verbatim (`measure/mybooks/story/LOCAL-1.md`), then the unconfirmed-intent line, "its one home a `context.py` constant" whose words no card quotes (N8).
- `stage outcome:` -- the brief has no single stage; each stage's outcome is in its stage block (C7). Whether the request prints once (goal fallback) or twice (C4-1 "the request verbatim") is not said (N9).

### C2 Assignment (row agent_led/null, printed since `--follows` names a route) -- verbatim
```
You are one agent running this story's flow without the factory's standard launch: play each stage of the route below in order, by its own assignment. At each critic step, if the harness can launch an independent critic, run it in a fresh context; otherwise make a separate pass by its criteria and say plainly that no independent check ran. Why: this environment cannot launch each stage as its own agent with its own tools and fresh context; the person still gets the same work against the same exit rules, told which guarantees were missing. You hand over what the stages would, and the report to the person.
```

### C3 Record path (C4-1): `record: .light-factory/stories/LOCAL-1/record.yaml` -- form not given (label is this walk's).

### C4 Pointer: byte-equal to A4 (C3-2 POINTER, K16, K17).

### C5 Tool lines (C4-1 m9; LAUNCH TEXT) -- form given
```
factory = .light-factory/factory/bin/<system>/factory.exe   (SAMPLE: Windows; <system> as named under the package's bin/)
factory record add --stage <s> --by <the --by value: not printed, N7> --batch <file|->  (<purpose: not given>)
factory exit_check --story LOCAL-1 --stage <s> --when exit  (see every debt with its doors before your return)
factory run_tests run --command "<command>" --timeout <s>  (...)
factory evidence capture ...  (...)
factory ask ask --form critical ...  (...)
factory knowledge get <key> | list [--all] | applicable --stage <s> --story LOCAL-1 | set ... | add ...  (...)
factory collect path ...  (...)
```
- The `factory =` line first, as m9 and LAUNCH TEXT say (no launch env sets `PATH`); its path is C4-15 `Command`'s print (SAMPLE).
- Which tool lines the brief carries: "the tool command lines (AR-8 ...; `knowledge.py` and `collect.py path` among them as C3-2 gives them)" -- the C3-2 list is used; `exit_check --outward` is named in the plain line (C9).
- `--by`: C3-6 says an agent with no launch env writes `session`; no line of the brief prints it: LAUNCH TEXT's `you write as` is "In a launch" only, and the launch-text spec's seam (3) ("the `--by` value of a writer with no launch, once C3-6 names it, prints as LAUNCH TEXT's `you write as: <value>` line") was not carried into C3-2 (Grep, section 6) (N7).

### C6 Knowledge block (C3-2 FREE PATH function, the story's entries added; C3-6 AREAS)
Fence, entries, common line and `knowledge_given:` as A8 (entries with `applies` printed, every live project entry, the story's none yet). No `areas:` line (one area, SAMPLE). Key lines (A7): none -- C4-1's brief list names no key values; the agent reads them with `factory knowledge get` (observation).

### C7 TRAVEL line (C4-1: "C3-2's TRAVEL line from its one `context.py` constant") -- verbatim as A9's constant
Printed with no finding at a first start: C4-1 says the brief prints the line; C3-2 says "none -> no block". Which holds on the brief: not said (observation, N11).

### C8 Caps and write scope (C4-1 m3: "by C3-2 LAUNCH TEXT's printers") -- GAP C3-2 / C4-1 (N6)
```
caps (<kind> at <stage>): <not fillable: no launch kind; which of A1's caps apply on the agent-led path is not said>
write scope (<kind> at <stage>, tools <the A12 row>): <not fillable: no launch env, no scope row; A12 K5 judges a write by C4-5 K2's roots and `permissions` rows alone>
```
The forms need a launch kind and stage; the brief has neither. A12 gives the content of the scope with no launch env (roots and permissions alone), A1 gives no cap for a path where nothing is launched (the story wall is watched by `run_stage.py` over launches it starts). The line cannot be printed in LAUNCH TEXT's form (N6, gap 7's class).

### C9 Stages of the route (C4-1 b2: "per stage from `stages.yaml` and `assignments.yaml`: outcome, the performer's assignment row, the due lines and the tools that check them, the critic's set line (C4-2), stop") -- block form not given
The `tests` block, rendered:
```
stage: tests (tests)                         <- the stage line form (A5) is a reading: C4-1 names the content, no form
outcome: Deliver the requested tests and observations for the assigned scope, so results and gaps can be checked independently.
<the performer/tests assignment row, verbatim as A2>
<the due lines of `tests`, as A3> -- checked by: factory exit_check --story LOCAL-1 --stage tests [--group <g>] --when exit|after_critic
before you give your verdict on this stage's work, read: <the twelve-plus-one craft pages of the `tests` row, as A5's craft cell, each path as A4 prints it>
stop: none
```
Stages `sources`, `product`, `plan`, `reds`, `report` follow with their rows' values (not rendered here). The case author's row (`cases`) is not named in a stage block: C4-1 names "the performer's assignment row" alone, while the agent "plays each stage ... by its own assignment" (observation: the agent learns the case author's work from the `tests` performer row's "its case author writes the cases" and the test-case page).

### C10 The plain line (C4-1 constant) -- verbatim, tool names printed `factory <tool>`
```
No standard launch here, and hooks only where the project registered them: follow these stages, their assignments, the pointer and exit checks yourself; the critic step is never your own pass: where your harness can start a separate agent, start the critic as one, with a fresh context and the critic's set line; where it cannot, make a separate pass by the pages that line names and say plainly in the report that the critic was not independent; put each stop to the person through `factory ask`, at the report stop each outward destination with `opens: story`, as no delivery launch runs here (C4-3); write each outward item's `delivery` row through `factory record` as C3-7 Receipts say (`unknown` with the attempt before the send, then the state its answer settles); before any re-send of an `unknown` row re-check it at its destination and revise it with `recheck`, and where the re-check cannot read the destination do not re-send: the row stays `unknown`, named in the report; after your last outward write run `factory exit_check --story <id> --outward` (X5 alone, no stage rule, with or without `--follows`: C3-3), so X5 reads the new rows, and tell the states in one message as the delivery launch does (`factory ask ask --form notice`, each `refused` item a `delivery_blocked` entry, C4-3); name the story on any outward command (`FACTORY_STORY=<id>`); the tools you call still check what they check; this is less reliable than the standard launch
```
The constant carries forge ids (C4-3, C3-7, C3-3, X5) into a factory text: observation, as A16.

### C11 Load line: none. C3-2 t5 gives stdout for contexts and "no such line" for `--free`; the brief is printed by `start`, with no launch to journal it; C3-2 and C4-1 say nothing of it (N12, gap 16's class). Later `start`: every live `unknown` `delivery` row with its re-check line (not at a first start).

## 4. What the agent learns (per text)

### Text A (automator)
| question | where, or GAP |
|---|---|
| task | A2 assignment row (automate auto checks, walk manual ones with evidence, run and record, return a defective case); A6 the group's checks and cases. |
| goal | A1: manifesto goal, story goal with UND-1, stage outcome. |
| hand-over | A2 ("tests, runs, results, evidence and the manual pass report to the tests critic; the red analysis takes every red"); A5 leaves; A10 result destinations. |
| page per action | A4: 25 `before you ..., read: ...` lines, every page of the index on at least one line; path line last. |
| what done means | A3 due lines: ids, `when`, doors given; `debt` words GAP C3-3 (N1). |
| knowledge | A7 key lines (C3-6 readers, `mock_base` included); A8 fenced entries, common line, `knowledge_given`; no areas in this project (no `areas:` line). `get`'s value-with-source form not given (N14). |
| tool lines | A11: every line `factory <tool> ...`, no `factory =` line (PATH, m7); `--by` from A17; purpose words not given but for `exit_check` (N3). Other groups' checks: read line GAP (N2). |
| write scope, caps, person keys | A18, A19, A20, forms given. |
| load line | stdout only (`start_load_bytes:`), journaled by `run_stage.py`; not in the file. |

### Text B (case author)
| question | where, or GAP |
|---|---|
| task | B2 row (land supplied cases, write one case per check with no live case, answer returns; run nothing); A6 checks of the group. |
| goal | A1, byte-equal (the `tests` outcome). |
| hand-over | B2 ("the cases to the launch that started yours: your group's automator"). |
| page per action | A4 byte-equal; `write a test case` -> test-design, test-case. |
| what done means | A3 due lines (the stage's): `debt` words GAP C3-3 (N1). |
| knowledge | A7, A8 byte-equal; whether it may `set`/`add`: N10. |
| tool lines | B11: `factory <tool>`, `--by tests/A/1:cases`; purpose words N3; read line N2. |
| where to write a case | B10 names the delivery destination; the story's cases folder printed nowhere (N5). |
| load line | stdout only, as A. |

### Text C (agent-led brief)
| question | where, or GAP |
|---|---|
| task | C2 `agent_led` row (play each stage by its own assignment; critic independent or said not); C9 each stage's performer row; C10 plain line. |
| goal | C1: manifesto goal and the request verbatim; the unconfirmed-intent line GAP C3-2 (N8); no single stage outcome (N9). |
| hand-over | C2 ("what the stages would, and the report to the person"); C9 per stage the performer row's hand-over. |
| page per action | C4 = A4, byte-equal; C9 the critic's set line per gated stage. |
| what done means | C9 due lines per stage with their check commands; `debt` words N1. |
| knowledge | C6 block (applies printed, story entries added; areas rule: none here); key values not printed (read by `get`). |
| tool lines | C5: `factory =` first, then `factory <tool>` lines; `--by session` printed nowhere (N7); purpose words N3. |
| caps, write scope | GAP C3-2 / C4-1: not fillable in LAUNCH TEXT's form (N6). |
| load line | none named (N12). |

## 5. Pass line (launch-text spec N3) and gaps

N3 pass: "its what the agent learns table holds no GAP row for task, goal, hand-over, page per action (plan success 1) and none of gaps 7, 9, 10, 13-18, 20".
- Text A: PASS. Task, goal, hand-over, page per action: told, no GAP. Gaps 7, 9, 10, 13-18, 20 as r1 wrote them: closed (section 7). Residuals of the same class (Fix the class): N2 (a read line that is no command: gap 9/10's class), N3 (purpose words, `leaves` split: gap 7's), N14 (`get`'s value form: gap 7/20's) -- the Lead decides whether they count as the old gaps.
- Text B: PASS on the same reading, with N2, N3, N14 and its own N5 (where the case file goes: gap 15's class) and N10.
- Text C: NOT PASS on a strict reading. Goal row: told (manifesto goal, the request verbatim), but one part is GAP C3-2 (N8). Gap 7's caps and write-scope lines cannot be filled on the brief (N6). Gap 18's class: the brief's `--by` value printed nowhere (N7). Gap 16's class: no load line rule for the brief (N12). Task, hand-over and page per action: told.

New gaps (r2), each with its card:
- N1 C3-3 (gate-rules.yaml data): the due lines' `debt` words, and the predicate of X4, G4.2, are written in no card; C2-1 fixes the line form, C3-3 K2 the use. What done means reaches the agent as ids, `when` and doors.
- N2 C3-2 / C3-1: "the `record.py` read line" (t1, the window rule) names no command: the `record.py` CLI has `init`, `add`, `revise`, `stale`, `empty`, `check`, no read verb.
- N3 C3-2 LAUNCH TEXT: `<what it is for>` of each tool line is quoted for `exit_check` only; `<values, comma-joined>` does not say how the two-part `leaves` field prints.
- N4 C3-2 t3 vs K18 / A28 (d): `bugs` is a `tests` leave by A28 (d), so t3 prints `result bugs:` to a `tests` group; K18's example lists `manual_pass_report` and `evidence` only.
- N5 C3-2 t3 / frame 2a `cases.path`: a `cases` launch's result line names the delivery target; the story's cases folder the test-case page sends it to is printed by no line.
- N6 C3-2 LAUNCH TEXT / C4-1 brief / A1: the caps and write-scope forms need `<kind> at <stage>`; the brief has no launch kind; which caps hold on the agent-led path is not said.
- N7 C3-2 LAUNCH TEXT / C3-6: the brief's `--by` value (`session`) is printed by no line; the launch-text spec's seam (3) did not land.
- N8 C3-2: the unconfirmed-intent line's words are not quoted (a brief at first start, a direct `tests` entry).
- N9 C3-2 / C4-1: the brief's goal header has no single `stage outcome`; the request may print twice.
- N10 C3-2 / C3-6 CALLERS / A1: whether a `cases` launch is "a performer launch" (knowledge `set`/`add` lines, the change line's tail). Carried from r1 section 4.
- N11 C3-2 / C4-1: the TRAVEL line on a brief with no travelling finding (C3-2 "none -> no block" vs C4-1 prints the line).
- N12 C3-2 t5 / C4-1: the brief's load line: neither printed nor said absent.
- N14 C3-6: `knowledge.py get`'s "value with its source" print form is not given, so a key line with a value has no fixed bytes.
(N13 not used.)

## 6. Diff against r1 (section 3 of r1)

| r1 gap | r2 | carrier |
|---|---|---|
| 1 test-case page absent | closed | `craft-pages.yaml` row `test-case`; page file present (Grep hit in it) |
| 2 How checked placeholder | closed (due lines at start); residual N1 | C2-1 How checked, C3-2 POINTER |
| 3 automator's assignment | closed | assignments.yaml performer/tests |
| 4 the case-return road | closed | assignment row; test-case.md return rule (read at write-case, write-test, walk-by-hand); C3-1 door |
| 5 part order | closed | C3-2 POINTER "parts follow this card's sentence order" |
| 6 amending parts' positions | closed | the same: "amending cards' parts last by card number" |
| 7 wording | closed for contexts; residual N3; open on the brief (N6) | C3-2 LAUNCH TEXT |
| 8 X1 and X7 lines | closed | due lines include X1-X7 (C2-1) |
| 9 `record.py` vs `factory <tool>` | closed; residual N2 | frame f1, LAUNCH TEXT, C4-1 m7 |
| 10 grouped `reads` | closed; residual N2 | C3-2 t1 |
| 11 whose leaves | closed | the two assignment rows |
| 12 three exit answers | closed in kind (X2 due line); words N1 | C2-1 |
| 13 `after_critic` field | closed | frame f2, stage line split |
| 14 change line with `no_change_given` | closed | C3-2 t4 |
| 15 result kinds | closed; residuals N4, N5 | C3-2 t3 |
| 16 load line file or stdout | closed for contexts; brief N12 | C3-2 t5, C4-1 m2 |
| 17 `name` | closed | C3-2 `name` bullet, frame f3 |
| 18 launch line, hand-over, `FACTORY_AGENT` | closed (form; claude-code values a build value by C4-5's word); brief N7 | C4-5 m4, C4-1 m1 |
| 19 case author's goal and assignment | closed (row `cases`); N10 open | assignments.yaml cases/null |
| 20 printed keys | closed, `mock_base` half too | C3-2 t2, C3-6 `mock_base` readers (k15) |

Closed 20 of 20 as r1 worded them; stayed open as class residuals or brief-only gaps: 7 (N3, N6), 9/10 (N2), 15 (N4, N5), 16 (N12), 18 (N7), 19 (N10), 2/12 (N1). New outside r1's list: N8, N9, N11, N14.

## 7. Reading trail and measurements

Read: the launch-text spec whole; the stage-task pointer spec whole; r1 whole; `assignments.yaml` and `craft-pages.yaml` whole; part3 C3-1 Delivers (CLI verbs), C3-2 whole, C3-3 Delivers and table, C3-5 Delivers and table, C3-6 whole, C3-7 Delivers; part3b C4-1 Delivers through `at_stop`; part2b C2-1 Delivers and How checked; frame 2b stage fields, section 3 table; part4 A1, A2; part4-2 A10, A12, A7's G4.6 line; part6 A26 C3-2 sets line; part8 A28 K9 and the (d) line; `measure/mybooks` story LOCAL-1.md, project.yaml.
Greps (Grep tool; each negative with a positive control of the same shape):
- `mock_base` reader in part3 C3-6: the k15 NEW text present ("readers include `context.py`, so the automator sees it at entry"), the reading of gap 20's second half.
- `record.py` read verb: pattern `` `record\.py (show|get|read|load|list)[^`]{0,80}` `` in part3: 1 hit, `record.py load` (C3-5, a library call: the positive control); the CLI list (C3-1) holds no read verb (N2).
- `you write as` with no launch: C3-2 holds only "In a launch, `you write as: ...`" and the K18 clause (Read of the line); the seam (3) text: 0 in part3 by Read of C3-2 whole (N7).
- `evidence.py` verbs in part3b: `capture`, `replay`, `rebind` (8 hits).
- test-case.md: "return names the defective part ..." (line hit) and "the story's cases folder" (N5).
- forge/FACTORY.md: `(?i)follows|agent-led|launch text|context\.py` 0 hits; positive control `(?i)factory` 16 hits; its prose is Russian, so a one-language query may miss: read beyond this was not done.
- craft-pages.yaml `read_when` cells differ from the pointer spec's E for check-selection, regression, stand, red-analysis, bug (Read of the built file); the pointer above uses the built file.
- Glob `factory/craft/*.md`: 20 files, the names of the index's 20 page rows.
Not read: C4-2 beyond its clause in the spec, C4-4 argument shapes, C4-9 `collect path`, C4-14/C4-15 bodies (the P prefix and `Command`), A9, A29 bodies, part10.
Not run (no shell): `wc -c` of this file (estimate about 33 KB, under 40,000 B), `git log` (the base is the Lead's fact). The Lead runs `wc -c measure/runs/20261212-l10-tests-stage-prompt-r2/prompt.md`.
