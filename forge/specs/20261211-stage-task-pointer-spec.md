# Spec: every launch knows its task and reads each craft page when its action comes (t-10139PKP r0)

Intent: forge/specs/20261211-stage-task-and-pages-plan.md (W-514PKP, W-515PKP option (c), W-517PKP). Form: forge/specs/20261211-pointer-sets-spec.md. Recon: forge/specs/recon/20261211-t-10135PKP-stage-task-pages.md, forge/specs/recon/20261211-t-10136PKP-world-practice-step-tasks.md. Gaps: measure/runs/20261211-l10-tests-stage-prompt/prompt.md (the hand walk). Sections A-C: English ASCII, LF.

designer: this file (r0, for Lead acceptance)
manifest-skip: carry -- the dispatch says skipped (forge spec, no card carry).

## 1. Scope, nodes, invariants, variety

Goal: at the start of any launch and on the agent-led path the agent sees its ASSIGNMENT (who it is in this launch, what it does, why, what it hands over, to whom) and the POINTER (`before you <action>, read: <pages>`); no craft page is loaded whole; a page is read when its action comes (W-515PKP (c)). Procedure = one assignment row per launch kind (data); knowledge = pages, many-to-many with actions by a per-page `read_when` in the index. `craft_ref` (A28), the "plan did not run" pages clause (C3-2) and the agent-led page index (C4-1) become this one pointer (forge/siblings.md axis 1).

Nodes (disjoint owns; one PR: producer and readers in one commit, RULES Continuity):
- N1 data. owns: /home/user/Forge2-for-QAFactory/factory/data/craft-pages.yaml (A1), /home/user/Forge2-for-QAFactory/factory/data/assignments.yaml (new, A2), /home/user/Forge2-for-QAFactory/forge/mechanisms.json (A3).
- N2 spec edits (B). owns, folder /home/user/Forge2-for-QAFactory/forge/specs/: 20261125-forge2-light-factory-spec-part2b.md (C2-1, C2-5), 20261125-forge2-light-factory-spec-part3.md (C3-2), 20261125-forge2-light-factory-spec-part3b.md (C4-1, C4-2), 20261126-forge2-light-factory-spec-part6.md (A26), 20261126-forge2-light-factory-spec-part8.md (A28), 20261125-forge2-light-factory-spec.md (section 1, AR-8 and AR-10 lines).
- N3 witness: /tmp/claude-0/s/677096537136/scratchpad/td-1/witness.py unchanged, `python3 -I <witness.py> <root> forge/specs/20261211-stage-task-pointer-spec.md`; no second reader.

DoD: N1 -- both data files load with `json.load`; witness PASS on the factory keys (ASCII, no CR); `git diff --stat` shows only the N1 files; `wc -c` of craft-pages.yaml before/after and of the pointer rendered from section 2 in the report; the `size` job command green. N2 -- each OLD hits once (`grep -cF`) before, 0 after; witness PASS; the `refs` job command green; no factory/ byte changed.

test: (strongest first) td-1/witness.py over E | expected from: this spec E; `python -B forge/tools/refs.py check` | B13; `python -B forge/tools/size_ratchet.py` | COORDINATOR Cost of a mechanism. A live launch on the new form is the plan's phase 3 walk and C4-7, outside this spec.

Invariants -> check:
- A path a role needs is given to it (RULES Contracts) -> each of the 15 pages has `read_when`, so its path is in every pointer; E per-page keys; C2-1 K7.
- One action, one way; a change finds its twins (RULES; siblings axis 1) -> three "read on need" roads become one; E `gone` keys.
- Every field read has a producer and every field produced a reader; a removed producer re-homes its readers (RULES Continuity) -> `stages` (empty, no reader) leaves; `read_when`, `actions` -> `context.py`, C4-1, `pages_check.py`; `assignments.yaml` -> `context.py`, C4-1, W1; the `explore` row's set loses its one reader and leaves (p6-1, F8); Readers.
- AR-10/FR-38 (every check in the stage's page before work), W-407JGZ, A28 TOLD AT ENTRY -> due lines at start (F2); f2, c3, K16.
- AR-8 (`context.py` hands pages) -> f1: names every page by the pointer, forbids nothing.
- Text read at every stage "has no cap but is added tersely" (RULES Writing factory code) -> pointer about 2.4 KB and one assignment row (0.4-0.6 KB) per launch replace 10-100 KB of pages (section F, `estimate`).
- Universality (RULES): `project differs:`, `free agent:` below; no form changes.
- One home per rule -> an assignment row says what and why, never a page's how (the critic of this spec judges it).
- No id or forge reference in factory text -> E `absent_re` on assignments.yaml; c2 extends the page check to action texts and head lines.
- P27 -> `ask-person` names questions-to-person in every launch (`report`, `onboard`, critic, delivery included).

Checks added: C2-1 K7 (data; shape, xref); C3-2 W1 assignment coverage (data; presence, xref); K16 (data; presence); no critic criterion changes. Direction of error (`craft` loses its loading role; the agent decides when to read): toward reading LESS; bounded by the due lines at start (F2), the critic reading the set before its verdict (F4), C4-7 counting reads before questions (plan success 3); any page may be read any time (provision 1). Adversarial: checks written without check-selection -> the due lines name the plan rules, the plan critic reads the page; a question asked unread -> `ask-person` is in every launch, C4-7's journal shows the miss; a wrong action named by a page author -> K7 passes the id, the page's critic judges meaning (P27); every page read at once -> allowed, bytes only; a page with no `read_when` -> K7 red (before `pages_check.py`: the critic, this witness).

Variety walk (frame section 1): axis 8 held by table -- pointer and assignment are plain text in the context file; a host profile may render them its own way, unknown to the factory (provision 8; plan "Решила сама"); an unknown harness -> the same text on the agent-led path. Axes 1-7, 9-13: variety: none -- which page before which action and what a launch kind does are the factory's own route (P31); no axis value is read.

project differs: `read_when`, `actions`, the pointer, assignment rows -> n/a -- package-internal (P31); the project's own way to ask, plan, write cases, tests or bugs -> unchanged roads: the person's word, the practice the performer finds, the page's default (the index's common rule).
free agent: no -- a free agent knows its task and reads what it needs as it goes; this gives the factory's agent the same.

Contradictions noticed in the brief: K1 "the 20 gaps are what this spec must close" vs an intent of task, goal, hand-over and page-per-action: closed here 2-6, 8, 11, 12, 19, half of 13; the rest F7. K2 "at start only assignment and pointer" vs AR-10, W-407JGZ, A28 TOLD AT ENTRY (due rules told before work, today only by pages loaded whole): F2. K3 the critic answers every How checked criterion of its stage's pages (C4-2) yet loads none: F4. K4 C2-1's `stages` and C3-2's `craft` would be two homes of one map (recon gap 9): F1. K5 the `explore` row's set (A26) is read only to load pages: F8. K6 plan row 14 names framework (phase 9, W-517PKP) and test-doubles (absent): automate stays; rows 15, 21, 22 have no built page, no row now. K7 L-412PKP put questions-to-person in `product`, `explore` to load it; under (c) sets only judge and the pointer names it everywhere (the reach of L-413PKP: `report`, `onboard`).

Edges: a page with several actions -> several ids in its `read_when`; an action with several pages -> one line, paths in index order; a launch kind whose stage has no main action (delivery, fix round, onboard while its page is absent) -> its assignment says what to do, the pointer is the same; a page named by a set but absent (test-case, onboarding) -> no index row, in no line; W1 keeps `tests`, `reds`, `onboard` unlaunchable as today; a page added later -> its row must carry `read_when` (K7) and adds the `actions` row its action lacks (plan rows 15, 21-45); the agent-led path with no route -> request, `agent_led` row, the same pointer; questions-to-person -> the `ask-person` line in every context.

## 2. Actions (the plan's index rows 1-22)

Line form `before you <text>, read: <path>, <path>`; head `read_when_head` and critic action `critic_read_when`: texts in E. Each action's text is in E (`"text": ...`, verbatim); a page's `read_when` = the ids whose row lists it, in table order (E per page).

`id (plan row): pages, index order` -- find-requirements (1): requirements, test-design; ask-person (2): questions-to-person; impact (3): check-selection, regression; first-look (4): exploration, stand; prepare-stand (5): stand; choose-checks (6): requirements, check-selection, test-design; choose-level (7): levels; decide-automation (8): automate; pick-examples (9): test-design; write-case (10): test-design (test-case joins when built); write-test (11): levels, automate, test-code; walk-by-hand (12): manual-pass, stand; break-flow (13): test-design, deep-look; build-framework (14): automate; analyse-red (16): red-analysis; write-bug (17): red-analysis, bug; verify-fix (18): test-code, manual-pass, bug; hand-regression (19): regression; run-regression (19a): report, regression, test-code, manual-pass, red-analysis; write-report (20): report. Not now (no built page): rows 15, 21 (onboarding brings `learn-project`), 22, 23-45.

## A. Data (N1)

### A1 factory/data/craft-pages.yaml
Every page row: delete `"stages": [],`; insert `"read_when": [...]` right after `"file"`. `common`: after `manifesto_goal` add `read_when_head`, `critic_read_when`. Top level: after `common`, before `pages`, add `actions` (20 `{"id", "text"}` rows, table order). The file's 2-space JSON indent; nothing else changes.

### A2 factory/data/assignments.yaml (new)
`{"schema": "assignments/1", "rows": [{"kind", "stage", "text"}, ...]}`, rows in this order, 2-space JSON indent, `-` = `null`:
- performer, sources: You are the requirements analyst, at the story's first stage. Find every source the request names or implies and give each sentence a home in the requirements register: a requirement, a branch of one, or nothing owed with the reason; a contradiction or a silence becomes a question to the person. Why: every later check and verdict is counted against these requirements. You hand over the sources, the understanding of the goal, the requirements and the questions; the person approves the understanding at this stage's stop, then the product stage reads them.
- performer, product: You are the product scout. Establish which build implements the change and where it runs and can be observed, and take a first look as a user would, not deep, writing each look as a row when you make it; a breach no test can show becomes a bug draft, a suspicion you cannot settle goes to the red analysis with what you tried. Why: every later conclusion holds only for the build and place you establish. You hand over the runs, the evidence and what you learned (commands, the stand, its address) as project knowledge; the plan stage reads them next.
- performer, plan: You are the test planner. Write each live requirement's expectation from its source, then choose the checks that tell a consequential failure from expected behaviour, each with its requirement, level, mode (automated, by hand, by a person) and group, and name the existing regression the change could break. Why: the plan decides what is checked and how within the budget, and the person approves it before any test is written. You hand over the expectations, the checks and the test plan; the plan critic reads them, the person approves at this stage's stop, and the tests stage takes the checks group by group.
- performer, tests: You are the automator of one group of checks; its case author writes the cases, you write none. Automate the checks marked automated from their cases, walk the ones marked by hand on the stand keeping the evidence of each attempt, run what you wrote and record every run and result linked to its check; a case you find defective goes back to its author as a return while you go on. Why: the person decides from results anyone can check again. You hand over the tests, runs, results, evidence and the group's manual pass report; the tests critic reads them, and the red analysis takes every red and open suspicion.
- performer, reds: You are the analyst of this story's reds. For every failed test, unresolved suspicion and place handed to you, find the root cause with the evidence that tells the readings apart, look around for the same cause, and draft one bug per root cause with every manifestation; a missing case you write yourself. Why: the team must know what to fix or clarify, and a red that is no product bug says whose it is. You hand over every red answered, the bug drafts and your findings; the person decides on each draft at this stage's stop, then the report stage reads them.
- performer, report: You are the reporter. Write one report the person can decide from: the answer to the story's goal first, then what is proven, broken, left to the person, not checked and could not be checked, each claim with its witness, every open question and limitation visible. Why: the person acts on it, and nothing unknown may read as passed. You hand over the report; the report critic reads it, the person approves it at the last stop, and a delivery launch sends what she approved.
- performer, onboard: You are learning this project before its stories. Look at how it builds, tests and accepts work, from the project itself; ask the person only what the project cannot show, within this stage's questions; write what you learn as project knowledge with how you found it. Why: later stories then ask almost nothing. You hand over the knowledge entries and your findings; every later story reads them.
- cases, -: You are the case author of one group of checks. Land each supplied case as given (its supplier, original id and words), then write one full case for each check marked automated, by hand or by a person that no live case covers, and answer each case returned to you. You write cases and run nothing. Why: the automator builds tests and walks checks from your cases, and the project may keep them. You hand over the cases to your group's automator.
- critic, plan: You are the plan critic, a separate judge. Read the expectations and checks against the requirements, try to break the riskiest, answer each How checked criterion of the pages the planner works by, and write each defect as a finding quoting its line and the state expected; you fix nothing. Why: the person approves the plan next. You hand over your findings and note; the planner gets a fix round, and a finding left open travels to the next critic and the report.
- critic, tests: You are the tests critic of one group, a separate judge. Read its cases and tests against the approved checklist per obligation, probe whether a test can fail, open the evidence of every manual result, answer each How checked criterion of the pages the group works by, and write each defect as a finding quoting its line; you fix nothing. Why: a green that cannot fail or a result with no evidence misleads the person. You hand over findings, probes and verdicts; the case author and automator get a fix round, and what stays open travels to the red analysis and the report.
- critic, report: You are the report critic, a separate judge. Read the report against its facts and the record: answer first, every claim with its witness, every number from the facts, nothing unknown shown as passed; answer each How checked criterion of the report page, and write each defect as a finding quoting its line; you fix nothing. Why: the person decides from this report. You hand over your findings; the reporter gets a fix round, and what stays open is shown to the person.
- explore, reds: You are the deep look the analyst of this story's reds launched: one short launch that breaks the flow the way the world breaks it, beyond the requirements. Write each look as a row when you make it, with what you tried and saw; ask the person about a suspected bug instead of drafting one; you write no bug, case or test. Why: the analyst decides with what the plan did not cover. You hand your rows back to the analyst.
- delivery, report: You deliver what the person approved at the report stop. Write each approved item your delivery line names at its destination, under her permission, and record each write's state; change no content, send nothing unapproved, re-check a write of unknown state before any re-send. Why: what she approved must land once, and she must know where. You hand back the delivery states; she gets them in one message.
- fix_round, -: This launch is a fix round of the work above: the critic's findings follow, each with its section. Fix each where your stage can, through your own writer, or write why not; leave the rest alone. Why: only the critic decides whether a finding is fixed, and one left open goes to the report. You hand back the revised rows; the critic reads them again.
- agent_led, -: You are one agent carrying this story without the factory's standard launch: you play each stage of the route below yourself, in order, by its own assignment, and the critic step as a separate pass. Why: the factory could not launch its agents here; the person still gets the same work against the same exit rules, told it is less reliable. You hand over the record and documents the stages would, and the report to the person.

### A3 forge/mechanisms.json
New row `factory/data/assignments.yaml`: protects "every launch kind opens with who the agent is, what it does, why, what it hands over and to whom, from one data row (W-514PKP)"; origin "forge/specs/20261211-stage-task-pointer-spec.md"; cost "15 rows, <wc -c> bytes; one or two rows per launch"; pays "every launch reads its row; a new launch kind writes one"; detector "none -- no calibration row; the phase 3 walk and C4-7 judge it once"; skip "a kind with no row is red only after C3-2's W1 exists; until then review alone". Row `factory/data/craft-pages.yaml`: `cost` re-measured and gains "the pointer (about 2.4 KB) printed in every launch by context.py (not built)".

## B. Spec edits (N2)

OLD verbatim inside one line (or the span `from ... through ...` inside one line); NEW replaces it; the rest byte-identical.

c1 part2b C2-1 index. OLD: ``Index `factory/data/craft-pages.yaml`: `id`, `file`, `title`, `stages` (empty allowed before C3-2), `statements`,`` NEW: ``Index `factory/data/craft-pages.yaml`: `id`, `file`, `read_when` (ids of the `actions` before which the page is read, at least one; written by the page's author, the owner deciding a dispute; W-515PKP), `title`, `statements`,`` -- and OLD ``the `common` entry also holds the common critic criteria (F212), below.`` NEW ``the `common` entry also holds the common critic criteria (F212), below, the pointer's head line `read_when_head` and the critic line's action `critic_read_when` (C3-2 POINTER); `actions` rows (`id`, `text`, printed after "before you"; a row lands with the first built page naming it).``

c2 part2b C2-1 check. OLD ``no id or forge reference in a page or a critic criterion (W-496PKP);`` NEW ``no id or forge reference in a page, a critic criterion, an action text or a head line (W-496PKP); each page row's `read_when` non-empty, each id an `actions` row, each `actions` row named by a page row;``

c3 part2b C2-1 How checked. OLD ```context.py` hands the craft pages whole, so every rule due at a stage's exit is in its context before work.`` NEW ```context.py` prints the lines of the rules due at the stage, by this generator, at the start of its context (C3-2 POINTER), so every rule due at a stage's exit is in its context before work; pages are read when their action comes (W-515PKP).``

c4 part2b C2-1 keys. OLD ``K6 adding G3.5 to `plan`'s exit regenerates `check-selection` How checked with the row.`` NEW: OLD + `` K7 a page row with empty or absent `read_when` -> red naming the page; a `read_when` id with no `actions` row -> red naming both; an `actions` row no page names -> red naming it; the shipped index (15 pages, 20 actions) green.``

c5 part2b C2-1 test. OLD ``a page lacking it red | expected from:`` NEW ``a page lacking it red / `read_when` {empty, unknown action, action no page names, shipped index green} (K7, W-515PKP) | expected from:``

c6 part2b C2-1. OLD ``- project differs: page sections, index and `manifesto_goal` -> n/a`` NEW ``- project differs: page sections, index, `manifesto_goal`, `read_when`, `actions` and the pointer -> n/a``

c7 part2b C2-5. OLD ``so the route `none` page index (C4-1) and the `craft_ref` pointer line (A28) lead to it by purpose.`` NEW ``so its `read_when` (writing a bug report, verifying a filed bug's fix) puts it on those lines of the pointer every context and the agent-led brief print (C3-2 POINTER).``

p3-1 part3 C3-2 two performers. OLD ``Both get the stage's craft set whole;`` NEW ``Each opens with its own assignment row and, as every context, the due lines and the pointer (POINTER below), never a page whole;``

p3-2 C3-2 context. OLD ```product` no list; its craft pages whole;`` NEW ```product` no list; no craft page whole (POINTER below);``

p3-3 C3-2 plan-did-not-run line. OLD ``; pages factory/craft/requirements.md, check-selection.md, levels.md, test-design.md, automate.md -- read them before your first such row" (paths named, not loaded, as A28's `craft_ref` line)`` NEW ``; before you write such a row, read the pages the pointer names for choosing checks, a check's level and what to automate"``

p3-4 C3-2 W1. OLD ``each (kind, stage) row of `launches.yaml` has `tools` (A12);`` NEW ``each (kind, stage) row of `launches.yaml` has `tools` (A12) and an assignment row, its own or its kind's with `stage: null` (POINTER; W-514PKP);``

p3-5 C3-2 start of the prompt. OLD ``For a critic or other scoped launch, use its own assignment.`` NEW ``Next comes the launch's ASSIGNMENT, its one home the `factory/data/assignments.yaml` row of its (kind, stage), else its kind's row with `stage: null`: who the agent is in this launch, what it does, why, what it hands over and to whom (W-514PKP); every kind has one: the performer per stage, `cases`, `critic` per gated stage, `explore`, `delivery`, `fix_round` (after the row of the launch it re-runs) and the agent-led path (C4-1).``

p3-6 C3-2 new bullet. OLD ``- Keep sources and other permitted record sections reachable by reference.`` NEW: this bullet, then that line unchanged on the next line: ``- POINTER (W-515PKP option (c); forge/specs/20261211-stage-task-pointer-spec.md): after the assignment every context (stage, group, relaunch, critic, case author, explore, delivery) prints the stage's DUE LINES -- every rule due at its exit or after its critic, by C2-1's How checked generator, its head line once -- then the POINTER: the index's `read_when_head` (C2-1), then one line per `actions` row in index order, `before you <text>, read: <paths>`, the paths of the page rows whose `read_when` names it, in index row order, each as the resolver prints it (C4-15); the same bytes in every context and the agent-led brief (C4-1), one printer in `context.py`. A critic context adds one line of that form, `before you <critic_read_when>, read: <the stage's craft pages>` (C4-2). No craft page is loaded whole: the `craft` column names the pages a stage's work is judged by (How checked, C2-1; the critic, F12; W1); the agent reads a page when its action comes, or any page any time (AR-8). A page with no index row is in no line; a stage whose `craft` names an absent page stays W1-red. After the pointer the parts follow this card's sentence order, amending cards' parts last by card number. Head line, action texts and assignment rows are data; the code holds none of their words.``

p3-7 C3-2 K16. OLD ``the request and the unconfirmed-intent line, byte-equal to its constant.`` NEW: OLD + `` K16 ASSIGNMENT AND POINTER: every context opens with the goal header, its assignment row byte-equal (a fix round: the re-run kind's row, then `fix_round`), the due lines, then the pointer, byte-equal across a `sources`, a `tests` group, a relaunch and a critic context and the agent-led brief; a critic context adds its set line; no context holds a page body; the bug page's path is on the `write-bug` and `verify-fix` lines of the `product` and `tests` contexts (A28 K9).``

p3-8 C3-2 test. OLD ``a critic context -> its own assignment} (K15) | walk t-10049PKP F1, C3-2 goal delivery;`` NEW: OLD + `` assignment and pointer {row per (kind, stage), `stage: null` fallback, fix round two rows, pointer byte-equal in four contexts and the brief, critic set line, due lines, no page body, a `launches.yaml` row with no assignment -> W1 miss} (K16) | W-514PKP, W-515PKP;``

b1 part3b C4-1 brief. OLD ``the craft page index (one line per `craft-pages.yaml` row, C2-1: its `file` and `title`, the title naming the page's purpose; the `bug` row names verifying a filed bug's fix, C2-5)`` NEW ``the `agent_led` assignment row and the pointer (C3-2 POINTER: the same bytes every context prints; with no route it still names every action's pages)``

b2 C4-1 route stages. OLD ``(per stage from `stages.yaml`: outcome, craft page, exit rules and the tools that check them, critic page, stop)`` NEW ``(per stage from `stages.yaml` and `assignments.yaml`: outcome, the performer's assignment row, the due lines and the tools that check them, the critic's set line (C4-2), stop)``

b3 C4-2 critic context. OLD ``with the stage's craft pages (same as the performer, F12), the page's "How checked",`` NEW ``with its assignment row (C3-2), the stage's due lines, the pointer and its set line `before you give your verdict on this stage's work, read: <the stage's craft pages>` (the pages the performer works by, F12; W-515PKP), whose How checked criteria it answers after reading them,``

p6-1 part6 A26. OLD ``the launch row `explore` (A36) = exploration, deep-look, test-design (W-505PKP), red-analysis (W-509PKP), questions-to-person, manual-pass (L-412PKP);`` NEW ``the launch row `explore` (A36) has no craft set since W-515PKP (no exit or critic judges by one; its pages come by the pointer, C3-2 POINTER);``

p6-2 A26 STAGE 5. OLD ``with the pages of the `explore` row above`` NEW ``with its assignment row and the pointer (C3-2 POINTER)``

p8-1 part8 A28 amends. OLD from ``new column `craft_ref` (`product`: `bug`, `red-analysis`;`` through ``cost about 210 B per launch: L-412PKP)`` NEW ``the pointer's bug and red-analysis lines (the column `craft_ref` of L-412PKP is withdrawn by forge/specs/20261211-stage-task-pointer-spec.md: the C3-2 POINTER names every page before its action in every context, W-515PKP)``

p8-2 A28 TOLD AT ENTRY. OLD from ``(C3-2; How checked generated, A21, so its line is in their context). The `bug` page reaches them`` through ``(`bug` moved from `craft_ref` to `craft`).`` NEW ``(C3-2; its line is among the due lines every context prints at start, C3-2 POINTER). The `bug` page reaches every context by the pointer: its `read_when` (C2-1) puts it on the lines before writing a bug report and before verifying a filed bug's fix; no stage loads it whole (W-515PKP; the column `craft_ref` and CHOICE F183 are withdrawn).``

p8-3 A28 edges. OLD from ``a `craft_ref` id with no page file -> W1 red`` through ``W1 reads an absent column as none, the card's keys K9 wait with it;`` NEW ``a page the pointer names has its index row and file (C2-1); before C3-2 prints the pointer, the card's key K9 waits with it;``

p8-4 A28 K9. OLD ``K9 the `product` and `tests` contexts hold G5.3's How checked line and the bug pointer line;`` NEW ``K9 the `product` and `tests` contexts hold G5.3's due line and the pointer's lines naming the bug page;``

p8-5 A28 test. OLD ``rows context {bug pointer line at `product`/`tests`,`` NEW ``rows context {the pointer's bug-page lines at `product`/`tests`,``

p8-6 A28 readers. OLD ``- C3-2 (`craft_ref`, G5.3 in`` NEW ``- C3-2 (the pointer, G5.3 in``

p8-7 A28 more readers. OLD ```f/data/stages.yaml` column `craft_ref`: `rows.py` W1 and `context.py` (changes here, A28);`` NEW ```f/data/stages.yaml`: no column `craft_ref` (withdrawn by the stage-task pointer spec);``

f1 frame section 1. OLD ``- AR-8, W-353: `context.py` hands the stage its sections, pages and commands and never forbids gathering more;`` NEW ``- AR-8, W-353, W-515PKP: `context.py` hands the stage its sections and commands, names every craft page by the pointer before its action (C3-2), and never forbids gathering more;``

f2 frame section 1. OLD ``- AR-10, FR-38: every check is in the stage's page before work (F12) -> a debt the page never named.`` NEW ``- AR-10, FR-38: every check is in the stage's context before work (its due lines, C3-2 POINTER; F12) -> a debt the context never named.``

## E. Acceptance keys (witness, N3)

td-1/witness.py: `present` (case-insensitive substring, `\n` a newline), `gone` (exact substring absent), `absent_re` (no match), `json` (row count and one row); factory/ files refused on a byte > 0x7F or a CR. Craft-pages lines assume the file's 2-space indent.

```json
{
 "factory/data/craft-pages.yaml": {
  "present": [
   "\"read_when_head\": \"Craft pages: read a page when its action comes, not before; read any other page whenever it helps.\"",
   "\"critic_read_when\": \"give your verdict on this stage's work\"",
   "requirements.md\",\n      \"read_when\": [\n        \"find-requirements\",\n        \"choose-checks\"\n      ]",
   "questions-to-person.md\",\n      \"read_when\": [\n        \"ask-person\"\n      ]",
   "report.md\",\n      \"read_when\": [\n        \"run-regression\",\n        \"write-report\"\n      ]",
   "check-selection.md\",\n      \"read_when\": [\n        \"impact\",\n        \"choose-checks\"\n      ]",
   "test-design.md\",\n      \"read_when\": [\n        \"find-requirements\",\n        \"choose-checks\",\n        \"pick-examples\",\n        \"write-case\",\n        \"break-flow\"\n      ]",
   "levels.md\",\n      \"read_when\": [\n        \"choose-level\",\n        \"write-test\"\n      ]",
   "automate.md\",\n      \"read_when\": [\n        \"decide-automation\",\n        \"write-test\",\n        \"build-framework\"\n      ]",
   "regression.md\",\n      \"read_when\": [\n        \"impact\",\n        \"hand-regression\",\n        \"run-regression\"\n      ]",
   "test-code.md\",\n      \"read_when\": [\n        \"write-test\",\n        \"verify-fix\",\n        \"run-regression\"\n      ]",
   "manual-pass.md\",\n      \"read_when\": [\n        \"walk-by-hand\",\n        \"verify-fix\",\n        \"run-regression\"\n      ]",
   "exploration.md\",\n      \"read_when\": [\n        \"first-look\"\n      ]",
   "deep-look.md\",\n      \"read_when\": [\n        \"break-flow\"\n      ]",
   "stand.md\",\n      \"read_when\": [\n        \"first-look\",\n        \"prepare-stand\",\n        \"walk-by-hand\"\n      ]",
   "red-analysis.md\",\n      \"read_when\": [\n        \"analyse-red\",\n        \"write-bug\",\n        \"run-regression\"\n      ]",
   "\"id\": \"find-requirements\",\n      \"text\": \"find the sources and take the requirements apart: the list, contradictions, silences\"",
   "\"id\": \"ask-person\",\n      \"text\": \"ask a person a question\"",
   "\"id\": \"impact\",\n      \"text\": \"work out what a change touches and what it could break\"",
   "\"id\": \"first-look\",\n      \"text\": \"take a first look at the product or run a smoke check\"",
   "\"id\": \"prepare-stand\",\n      \"text\": \"prepare the stand and its data, or check that the stand is fit\"",
   "\"id\": \"choose-checks\",\n      \"text\": \"choose checks and their expected results\"",
   "\"id\": \"choose-level\",\n      \"text\": \"decide the level of a check: unit, API or interface\"",
   "\"id\": \"decide-automation\",\n      \"text\": \"decide what to automate, how many tests and where mocks go\"",
   "\"id\": \"pick-examples\",\n      \"text\": \"pick examples: values, combinations, states, scenarios\"",
   "\"id\": \"write-case\",\n      \"text\": \"write a test case\"",
   "\"id\": \"write-test\",\n      \"text\": \"write an automated test\"",
   "\"id\": \"walk-by-hand\",\n      \"text\": \"walk a check by hand\"",
   "\"id\": \"break-flow\",\n      \"text\": \"break a flow or look deeper than the requirements\"",
   "\"id\": \"build-framework\",\n      \"text\": \"build a test framework or a mock system from scratch\"",
   "\"id\": \"analyse-red\",\n      \"text\": \"take a red apart, narrow a failure down or judge a flaky test\"",
   "\"id\": \"write-bug\",\n      \"text\": \"write a bug report\"",
   "\"id\": \"verify-fix\",\n      \"text\": \"verify a filed bug's fix\"",
   "\"id\": \"hand-regression\",\n      \"text\": \"find the regression to hand over with the story\"",
   "\"id\": \"run-regression\",\n      \"text\": \"run a regression on request: choose by risk, run, tell a new failure from a known one, report\"",
   "\"id\": \"write-report\",\n      \"text\": \"write a report or a summary\""
  ],
  "gone": ["\"stages\""],
  "json": {"pages": 15, "row": {"id": "bug", "read_when": ["write-bug", "verify-fix"], "title": "Bug: write one; verify a filed bug's fix"}}
 },
 "factory/data/assignments.yaml": {
  "present": [
   "\"schema\": \"assignments/1\"",
   "\"kind\": \"performer\",\n      \"stage\": \"sources\",\n      \"text\": \"You are the requirements analyst",
   "\"kind\": \"performer\",\n      \"stage\": \"product\",\n      \"text\": \"You are the product scout",
   "\"kind\": \"performer\",\n      \"stage\": \"plan\",\n      \"text\": \"You are the test planner",
   "\"kind\": \"performer\",\n      \"stage\": \"tests\",\n      \"text\": \"You are the automator of one group",
   "\"kind\": \"performer\",\n      \"stage\": \"reds\",\n      \"text\": \"You are the analyst of this story's reds",
   "\"kind\": \"performer\",\n      \"stage\": \"report\",\n      \"text\": \"You are the reporter",
   "\"kind\": \"performer\",\n      \"stage\": \"onboard\",\n      \"text\": \"You are learning this project",
   "\"kind\": \"cases\",\n      \"stage\": null,\n      \"text\": \"You are the case author",
   "\"kind\": \"critic\",\n      \"stage\": \"plan\",\n      \"text\": \"You are the plan critic",
   "\"kind\": \"critic\",\n      \"stage\": \"tests\",\n      \"text\": \"You are the tests critic",
   "\"kind\": \"critic\",\n      \"stage\": \"report\",\n      \"text\": \"You are the report critic",
   "\"kind\": \"explore\",\n      \"stage\": \"reds\",\n      \"text\": \"You are the deep look",
   "\"kind\": \"delivery\",\n      \"stage\": \"report\",\n      \"text\": \"You deliver what the person approved",
   "\"kind\": \"fix_round\",\n      \"stage\": null,\n      \"text\": \"This launch is a fix round",
   "\"kind\": \"agent_led\",\n      \"stage\": null,\n      \"text\": \"You are one agent carrying this story",
   "a case you find defective goes back to its author as a return"
  ],
  "absent_re": ["\\b(W|L|D|FR|FO|FH|AR)-[0-9]+", "\\b(A[0-9]+|C[0-9]-[0-9]+|G[0-9]\\.[0-9A-Z]+|P[0-9]+)\\b", "forge/"]
 },
 "forge/mechanisms.json": {"present": ["\"id\": \"factory/data/assignments.yaml\"", "the pointer (about 2.4 kb"]},
 "forge/specs/20261125-forge2-light-factory-spec-part2b.md": {
  "present": ["`file`, `read_when` (ids of the `actions`", "`critic_read_when` (c3-2 pointer); `actions` rows", "an action text or a head line (w-496pkp)", "prints the lines of the rules due at the stage, by this generator", "k7 a page row with empty or absent `read_when`", "`read_when` {empty, unknown action", "`read_when`, `actions` and the pointer -> n/a", "puts it on those lines of the pointer"],
  "gone": ["`stages` (empty allowed before C3-2)", "hands the craft pages whole", "page index (C4-1)", "craft_ref"]
 },
 "forge/specs/20261125-forge2-light-factory-spec-part3.md": {
  "present": ["each opens with its own assignment row", "`product` no list; no craft page whole", "read the pages the pointer names for choosing checks", "has `tools` (a12) and an assignment row", "next comes the launch's assignment, its one home", "- pointer (w-515pkp option (c)", "k16 assignment and pointer", "} (k16) | w-514pkp, w-515pkp;"],
  "gone": ["Both get the stage's craft set whole", "its craft pages whole;", "read them before your first such row", "use its own assignment.", "craft_ref"]
 },
 "forge/specs/20261125-forge2-light-factory-spec-part3b.md": {
  "present": ["the `agent_led` assignment row and the pointer", "the performer's assignment row, the due lines", "before you give your verdict on this stage's work, read:"],
  "gone": ["the craft page index", "outcome, craft page, exit rules", "with the stage's craft pages (same as the performer"]
 },
 "forge/specs/20261126-forge2-light-factory-spec-part6.md": {
  "present": ["the launch row `explore` (a36) has no craft set since w-515pkp", "with its assignment row and the pointer (c3-2 pointer)"],
  "gone": ["(A36) = exploration, deep-look", "with the pages of the `explore` row above"]
 },
 "forge/specs/20261126-forge2-light-factory-spec-part8.md": {
  "present": ["the pointer's bug and red-analysis lines", "no stage loads it whole (w-515pkp", "a page the pointer names has its index row and file", "g5.3's due line and the pointer's lines naming the bug page", "{the pointer's bug-page lines", "- c3-2 (the pointer, g5.3 in", "no column `craft_ref` (withdrawn"],
  "gone": ["new column `craft_ref` (", "one pointer line `bug page:", "a `craft_ref` id with no page file", "and the bug pointer line", "{bug pointer line", "(`craft_ref`, G5.3", "column `craft_ref`: `rows.py`"]
 },
 "forge/specs/20261125-forge2-light-factory-spec.md": {
  "present": ["names every craft page by the pointer before its action", "every check is in the stage's context before work"],
  "gone": ["its sections, pages and commands", "in the stage's page before work"]
 }
}
```

Key notes: the bug page's `read_when` is pinned by the `json` key, the other 14 by `present`; part2b and part3 `gone` "craft_ref" hold once c7 and p3-3 drop their one mention each.

## Readers (the Lead's list answered, then the blind spots)

- part2b -> forge/refs.json (legacy row, token A38): unchanged; no line reference added; `refs` job green.
- part3b -> forge/FACTORY.md (agent-led path "те же стадии, страницы ремесла и шаг критика", W-403JGZ): still true, unchanged; forge/worklist-rows.yaml (a source path): unchanged.
- craft-pages.yaml -> forge/mechanisms.json: `cost` changes (A3); forge/tests/test_carry.py (fixture `pages: []`, reads no field): unchanged; unbuilt `pages_check.py` (c1-c5), `context.py`, `rows.py` (p3-*), the agent-led brief (b1, b2), `carry.py` (advice ids, unchanged): change in their cards when built.
- assignments.yaml (new) -> `context.py`, `rows.py` W1 (C3-2), `run_stage.py start --route none` (C4-1): unbuilt, texts edited here; mechanisms.json new row (A3).
- part3, part6, part8, frame -> forge/archive only (history): unchanged. The hand walk is a record; phase 3 writes a new one.
- Blind spots (critic.md readers line): Grep `(?i)craft_ref|craft-pages|plan did not run|page index|assignments\.yaml|"stages"` over the repo, 369 hits in 98 files; inside READER_ROOTS less RECORDS, outside forge/archive: factory/data/craft-pages.yaml 16, forge/mechanisms.json 1, forge/tests/test_carry.py 1, forge/tests/test_worklist.py 1 and forge/worklist-rows.yaml 1 (both `stages` as a work-list topic, not the field). Transitive: no page body changes; every page is in the pointer, so every page-to-page pointer resolves by path in every launch. Built path or name: no factory/tools (Glob `factory/**/*`: 18 files, none under tools), so no built code reads `stages` or `craft_ref`. Pinned value: `"stages": []` in 15 rows (all removed); "plan did not run" pinned in part3 only (K13 keeps the line). Short stem: `stages` searched quoted. Prose out of scope: forge/specs drafts, reviews, reports, recon (history). Stale base: environment check is outside this role's tools -- a tier with Bash is needed.

## Forks (questions to the Lead, each with a recommendation)

- F1 home of read-when: (a) new `read_when` (action ids) + `actions` rows; the empty `stages` leaves [rec: one home; `craft` keeps the stage map]; (b) `stages` reused for action ids (misleading name); (c) keep `stages` empty and add `read_when` (a field with no reader).
- F2 rules due at exit under (c): (a) `context.py` prints the stage's due lines at start by C2-1's generator [rec: keeps AR-10, W-407JGZ, A28 TOLD AT ENTRY; bytes unknown until gate-rules.yaml]; (b) pointer only, `exit_check.py` before return (breaks those three); (c) pages whole (against W-515PKP).
- F3 pointer scope: (a) all actions, the same bytes in every launch and the brief [rec: one road, about 2.4 KB, questions-to-person everywhere]; (b) per stage, only actions of its `craft` pages (a stage->action map; drops questions-to-person at `report`, `onboard`); (c) (a) with the stage's main actions first (a second home of the assignment's "what").
- F4 the critic under (c): (a) one more line of the pointer form naming the stage's `craft` set before the verdict [rec]; (b) the critic loads its set whole (an exception to W-515PKP: the owner's word); (c) the general pointer only (criteria of unread pages unanswered).
- F5 home of assignment rows: (a) new `factory/data/assignments.yaml`, written now [rec: one reader; phase 3 walks it]; (b) a `launches.yaml` column (A1, unbuilt; the agent-led path is no launch row); (c) spec text until C3-2 is built.
- F6 C4-1's plain line ("No standard launch here ..."): (a) stays C4-1's constant, printed after the `agent_led` row [rec: smallest change]; (b) moved into the row, card references stripped.
- F7 hand-walk gaps outside task and pointer (1 test-case page, 7 wordings, 9 tool name form, 10 rows per group, 13 `after_critic` field, 14 change line, 15 result kinds, 16 load line place, 17 stage `name`, 18 launch template, 20 printed keys): (a) one node on C3-2's launch-text form, executor a designer, witness the phase 3 walk; gap 1 stays L-416PKP [rec]; (b) each left to its card's build; (c) widen this spec (decomposable: past 40,000 B).
- F8 the `explore` row's set: (a) withdrawn, p6-1 [rec: no reader left]; (b) kept as a judged set (nothing judges `explore`).

## Small choices closed

S1 action ids English kebab words, texts read after "before you". S2 paths in an action line in index row order (`write-bug`: red-analysis, bug). S3 `read_when` right after `file`, so a key ties page and list. S4 head line and critic action in `common` (data). S5 `stage: null` = every stage of the kind; a fix round prints the re-run kind's row, then `fix_round`. S6 opening order: goal header, assignment, due lines, pointer, then C3-2's sentence order, amending cards last by number (gaps 5, 6). S7 W1's missing-page rule unchanged. S8 A28's readers lines edited too (p8-6, p8-7). S9 long OLDs given as a span inside one line (p8-1, p8-2, p8-3) to fit the cap.

## Gap map and sizes

Hand walk: closed here 2 and 12 (due lines in every context; the pages' How checked placeholder stays A21's generator), 3, 4, 11, 19 (assignment rows), 5, 6 (S6), 8 (X rows among the due lines), half of 13 (`craft_ref` gone); the rest F7. Start load now (Lead, `os.path.getsize`): sources 47432, product 24077, plan 88528, tests 99770, reds 84068, explore 67512, report 9835 B; after (`estimate`): pointer about 2.4 KB (36 paths) + one row 0.4-0.6 KB + due lines (unknown, gate-rules.yaml unbuilt) + a critic set line; questions-to-person (13689 B) leaves every start.

## Reading trail

Whole: the plan, recon t-10135PKP, craft-pages.yaml, the pointer-sets spec, the hand walk, factory/RULES.md, forge/siblings.md, td-1/witness.py. In part: C3-2 (whole card), C2-1 (whole), C2-5 line, C4-1 brief (Grep -o), C4-2 Delivers, A28 Delivers/keys/edges/readers, A26 set and STAGE lines, A1 Delivers, frame section 1, FACTORY.md agent-led lines, mechanisms.json rows, refs.json, refs.py head, dispatch.py READER_ROOTS, critic.md readers line, ci-jobs.json, COORDINATOR Cost of a mechanism. Greps: `craft_ref` per file; the readers pattern; `launches.yaml`; "pages whole"; "page index"; every OLD anchor (one hit each, the p8 spans by both ends). Size: Grep `[\s\S]{1000}` multiline count. Not read: recon t-10136PKP beyond the plan's digest; part10. Not run (no shell): wc -c, git, the witness.

## Lead's rulings on r0 (2026-12-11)

r0 was cut at the token cap at 44187 B (wc -c), over the 40,000 B draft cap; r1 goes to a fresh designer under the same task.
- F1: (a). F3: (a) -- the owner asked for the pointer over any tester work (W-515PKP). F4: (a). F5: (a), with its mechanisms.json row (A3). F6: (a). F8: (a).
- F2: (a). W-515PKP (c) is about craft pages; the due lines are the exit rules the performer is passed by, which the owner asked every performer to know before work (W-407JGZ). They are not a page, so printing them at start keeps both words.
- F7: (a). The other hand-walk gaps go to one later node on the launch-text form under L-415PKP (noted on the record), witnessed by the phase 3 walk; gap 1 stays L-416PKP.
- r1 brings the draft under 40,000 B without dropping a key: shorter E texts and assignment prefixes, the trail and small choices trimmed; non-ASCII stays out of sections A-C.
