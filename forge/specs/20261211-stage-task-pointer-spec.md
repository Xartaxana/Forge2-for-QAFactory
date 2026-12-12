# Spec: every launch knows its task and reads each craft page when its action comes (t-10139PKP r2)

Intent: forge/specs/20261211-stage-task-and-pages-plan.md (W-514PKP, W-515PKP option (c), W-517PKP). Form: forge/specs/20261211-pointer-sets-spec.md. Recon: forge/specs/recon/20261211-t-10135PKP-stage-task-pages.md, forge/specs/recon/20261211-t-10136PKP-world-practice-step-tasks.md. Gaps: measure/runs/20261211-l10-tests-stage-prompt/prompt.md (the hand walk). Sections A-C: English ASCII, LF.

designer: this file (r2, for Lead acceptance)
manifest-skip: carry -- the dispatch says skipped (forge spec, no card carry).

## Revision r2 (review forge/specs/reviews/20261212-stage-task-pointer-review.md; rulings forge/specs/20261212-page-specs-lead-rulings.md; full rewrite)

- 1 -> p3-9; p3-8 NEW -> B, E. 2 -> p3-6 due lines of the checked exit, p3-7, p3-8 -> B, E. 3 -> part4-3 owned; p3-10, a36-1; F8 stays (a) -> 1, B, E, Readers. 4 -> p3-11. 5 -> b4, b5. 6 -> p3-3 NEW -> B, E.
- 7 -> the `cases` null row hands over to the launch that started it -> d2. 9 -> N1 DoD row script -> 1. 10 -> p3-6 head, F2. 11 -> action text, E. 12 -> d3, 0.3-0.6 KB -> 1, d3, Gap map. 13 -> p3-5 none line -> B.
- 8 answered by R8, W-523PKP: the agent-led path is a flow's fallback with its stages; b1 drops "no route" -> B.
- Lead (audit): a request with no route gets no assignment, only the pointer; its entry is t-10160PKP's -> Edges; the `agent_led` row: independent critic if the harness can, else a plain separate pass; Why names the missing guarantees -> d2.
- R1, R5 -> N1 landing order; the mechanisms pointer-bytes key dropped -> 1, E. Rulings on r0 condensed; r1 folded in.

## 1. Scope, nodes, invariants, variety

Goal: every launch and the agent-led path (a flow's fallback launch, W-523PKP) open with the ASSIGNMENT (who the agent is, what it does, why, what it hands over, to whom) and the POINTER (`before you <action>, read: <pages>`); no page is loaded whole, each is read when its action comes (W-515PKP (c)), mapped by a per-page `read_when`. `craft_ref` (A28), the "plan did not run" pages clause (C3-2) and the agent-led page index (C4-1) become this one pointer (siblings axis 1).

Nodes (disjoint owns, paths from /home/user/Forge2-for-QAFactory; one PR, RULES Continuity):
- N1 data. owns: factory/data/craft-pages.yaml (d1), factory/data/assignments.yaml (new, d2), forge/mechanisms.json (d3).
- N2 spec edits (B). owns: the seven forge/specs files E names after mechanisms.json (part2b, part3, part3b, part4-3, part6, part8, the frame spec).
- N3 witness: /tmp/claude-0/s/677096537136/scratchpad/td-1/witness.py unchanged, `python3 -I <witness.py> <root> forge/specs/20261211-stage-task-pointer-spec.md`.
- After N1, one at a time (R1): the page specs (test-case to page sections) add their rows, ids, `actions`, set cells and re-measure the `cost`; no key here pins a count or the cost (R5); one adding an id to an existing page (bug, stand) re-pins that page's key here in its landing.

DoD: N1 -- both data files load with `json.load`; witness PASS on the factory keys (ASCII, no CR); a script prints each d2 row's `text` byte-equal to its line (all rows); `git diff --stat` shows only the N1 files; in the report `wc -c` of craft-pages.yaml before/after and of the rendered pointer; the `size` job command green. N2 -- each OLD hits once (`grep -cF`) before, 0 after; witness PASS; the `refs` job command green; no factory/ byte changed.

test: (strongest first) td-1/witness.py over E | expected from: this spec E; `python -B forge/tools/refs.py check` | B13; `python -B forge/tools/size_ratchet.py` | COORDINATOR Cost of a mechanism. A live launch: the phase 3 walk and C4-7, outside this spec.

Invariants -> check: RULES Contracts -> every page row carries `read_when`, so every path is in every pointer (E, K7). One action, one way (siblings axis 1) -> three "read on need" roads become one (E `gone`). RULES Continuity -> `stages` (no reader) leaves; `read_when`, `actions` -> `context.py`, C4-1, `pages_check.py`; `assignments.yaml` -> `context.py`, C4-1, W1; the `explore` set leaves with its readers (p6-1, p3-10, a36-1). AR-10/FR-38, W-407JGZ, W-519PKP, A28 TOLD AT ENTRY -> due lines of the checked exit at start (F2; f2, c3, p3-11, K16). AR-8 -> f1. RULES Writing factory code (terse) -> pointer about 2.4 KB and a row (0.3-0.6 KB) replace 10-100 KB of pages. Universality -> `project differs:`, `free agent:` below. One home per rule -> a row says what and why, never a page's how. No id or forge reference in factory text -> E `absent_re`, c2. P27 -> `ask-person` in every launch. P32 -> the pointer holds no stage; a free path prints the same bytes.

Checks added: C2-1 K7 (data; shape, xref); C3-2 W1 assignment coverage (data; presence, xref); K16 (data; presence); no critic criterion changes. Direction of error (the agent decides when to read): toward reading LESS, bounded by the due lines (F2), the critic's set line (F4), C4-7 counting reads before questions (plan success 3); any page readable any time. Adversarial: checks chosen without check-selection -> due lines name the plan rules, the plan critic reads the page; a question asked unread -> `ask-person` everywhere, C4-7's journal shows it; a wrong action named by a page author -> K7 passes the id, the page's critic judges (P27); all pages read at once -> bytes only; no `read_when` -> K7 red; `explore` given the reds rules -> its own exit rows (p3-6, K16).

Variety walk (frame section 1): axis 8 held by table -- pointer and assignment are plain text; a host profile may render them its way (provision 8; plan "Решила сама"); an unknown harness gets them on the agent-led path. Axes 1-7, 9-13: variety: none -- the factory's own route (P31).

project differs: `read_when`, `actions`, the pointer, rows -> n/a, package-internal (P31); the project's own way to ask, plan, write cases, tests or bugs -> unchanged roads.
free agent: no -- a free agent knows its task and reads as it goes; this gives the factory's agent the same.

Contradictions in the brief: r0's K1-K7 closed by F1-F8 (K6: automate stays, framework is phase 9, W-517PKP); review finding 8 vs R8: R8 decides.

Edges: several actions -> several ids; several pages -> one line, index order; a kind with no main action (delivery, fix round, onboard while its page is absent) -> its assignment says what to do; a (kind, stage) with no row -> the none line, the launch goes on (p3-5); a page named by a set but absent -> in no line; W1 keeps `tests`, `reds`, `onboard` unlaunchable as today; a page added later -> carries `read_when`, adds its `actions` (K7, R1); a request with no route -> no assignment from this spec, only the pointer; its entry is t-10160PKP's (R8, W-523PKP).

## 2. Actions (the plan's index rows 1-22)

Line form `before you <text>, read: <path>, <path>`; head `read_when_head`, critic action `critic_read_when` and the `actions` rows (`id`, `text`): verbatim in E, rows in E's key order (plan rows 1-14, 16-20, 19a after 19; test-case joins write-case when built). A page's `read_when` is its E key, ids in that order; an action's line lists the pages naming it, in index row order. Not now (no built page): plan rows 15, 21 (onboarding brings `learn-project`), 22, 23-45.

## A. Data (N1)

### d1 factory/data/craft-pages.yaml
Every page row: delete `"stages": [],`; insert `"read_when": [...]` right after `"file"`. `common`: after `manifesto_goal` add `read_when_head`, `critic_read_when`. Top level: after `common`, before `pages`, add `actions` (section 2's `{"id", "text"}` rows, its order). The file's 2-space JSON indent; nothing else changes.

### d2 factory/data/assignments.yaml (new)
`{"schema": "assignments/1", "rows": [{"kind", "stage", "text"}, ...]}`, rows in this order, 2-space JSON indent, `-` = `null`:
- performer, sources: You are the requirements analyst, at the story's first stage. Find every source the request names or implies and give each sentence a home in the requirements register: a requirement, a branch of one, or nothing owed with the reason; a contradiction or silence becomes a question to the person. Why: every later check and verdict counts against these requirements. You hand over sources, the goal as understood, requirements and questions for the person's approval at this stage's stop, then to the product stage.
- performer, product: You are the product scout. Establish which build carries the change and where it runs and can be observed; take a first look as a user would, a row per look as you make it; a breach no test can show becomes a bug draft, a suspicion you cannot settle goes to the red analysis with what you tried. Why: later conclusions hold only for the build and place you establish. You hand over runs, evidence and what you learned (commands, the stand, its address) as project knowledge to the plan stage.
- performer, plan: You are the test planner. Write each live requirement's expectation from its source; choose the checks that tell a consequential failure from expected behaviour, each with its requirement, level, mode (automated, by hand, by a person) and group; name the regression the change could break. Why: the plan decides what is checked within the budget, approved by the person before any test is written. You hand over expectations, checks and the test plan to the plan critic and the person's stop; the tests stage takes the checks group by group.
- performer, tests: You are the automator of one group of checks; its case author writes the cases. Automate the checks marked automated, walk those marked by hand on the stand with evidence of each attempt, run what you wrote and record each run and result against its check; a case you find defective goes back to its author as a return while you go on. Why: the person decides from results anyone can check again. You hand over tests, runs, results, evidence and the manual pass report to the tests critic; the red analysis takes every red and open suspicion.
- performer, reds: You are the analyst of this story's reds. For every failed test, open suspicion and place handed to you, find the root cause with evidence that tells the readings apart, look around for the same cause, and draft one bug per root cause with every manifestation; write a missing case yourself. Why: the team must know what to fix or clarify; a red that is no product bug says whose it is. You hand over every red answered, the bug drafts and your findings for the person's decision on each draft at this stage's stop, then to the report stage.
- performer, report: You are the reporter. Write one report the person can decide from: the answer to the story's goal first, then what is proven, broken, left to the person, not checked and could not be checked, each claim with its witness, every open question and limitation visible. Why: the person acts on it; nothing unknown may read as passed. You hand over the report to the report critic and the person at the last stop; a delivery launch sends what she approved.
- performer, onboard: You are learning this project before its stories. Look at how it builds, tests and accepts work, from the project itself; ask the person only what the project cannot show, within this stage's questions; write what you learn as project knowledge with how you found it. Why: later stories then ask almost nothing. You hand over the knowledge entries and your findings to every later story.
- cases, -: You are the case author of one group of checks. Land each supplied case as given (supplier, original id, words), write one full case for each check marked automated, by hand or by a person that no live case covers, and answer each case returned to you; you run nothing. Why: the automator works from your cases; the project may keep them. You hand over the cases to the launch that started yours: your group's automator at the tests stage.
- critic, plan: You are the plan critic, a separate judge. Read the expectations and checks against the requirements, try to break the riskiest, answer each How checked criterion of the planner's pages, and write each defect as a finding quoting its line and the state expected; you fix nothing. Why: the person approves the plan next. You hand over findings and note to the planner for a fix round; a finding left open goes to the next critic and the report.
- critic, tests: You are the tests critic of one group, a separate judge. Read its cases and tests against the approved checklist per obligation, probe whether a test can fail, open the evidence of each manual result, answer each How checked criterion of the group's pages, and write each defect as a finding quoting its line; you fix nothing. Why: a green that cannot fail or a result with no evidence misleads the person. You hand over findings, probes and verdicts to the case author and automator for a fix round; what stays open goes to the red analysis and the report.
- critic, report: You are the report critic, a separate judge. Read the report against its facts and the record: answer first, each claim with its witness, each number from the facts, nothing unknown shown as passed; answer each How checked criterion of the report page and write each defect as a finding quoting its line; you fix nothing. Why: the person decides from this report. You hand over findings to the reporter for a fix round; what stays open is shown to the person.
- explore, reds: You are the deep look the analyst of this story's reds launched: one short launch that breaks the flow the way the world does, beyond the requirements. Write each look as a row as you make it, with what you tried and saw; ask the person about a suspected bug; you write no bug, case or test. Why: the analyst decides with what the plan did not cover. You hand your rows back to the analyst.
- delivery, report: You deliver what the person approved at the report stop. Write each approved item your delivery line names at its destination under her permission and record each write's state; change no content, send nothing unapproved, re-check a write of unknown state before a re-send. Why: what she approved must land once, and she must know where. You hand back the delivery states, sent to her in one message.
- fix_round, -: This launch is a fix round of the work above: the critic's findings follow, each with its section. Fix each where your stage can, through your own writer, or write why not; leave the rest alone. Why: only the critic decides a finding is fixed; one left open goes to the report. You hand back the revised rows to the critic.
- agent_led, -: You are one agent running this story's flow without the factory's standard launch: play each stage of the route below in order, by its own assignment. At each critic step, if the harness can launch an independent critic, run it in a fresh context; otherwise make a separate pass by its criteria and say plainly that no independent check ran. Why: this environment cannot launch each stage as its own agent with its own tools and fresh context; the person still gets the same work against the same exit rules, told which guarantees were missing. You hand over what the stages would, and the report to the person.

### d3 forge/mechanisms.json
New row `factory/data/assignments.yaml`: protects "every launch kind opens with who the agent is, what it does, why, what it hands over and to whom, from one data row (W-514PKP)"; origin "forge/specs/20261211-stage-task-pointer-spec.md"; cost "15 rows, <wc -c> bytes; one or two rows per launch"; pays "every launch reads its row; a new launch kind writes one"; detector "none -- no calibration row; the phase 3 walk and C4-7 judge it once"; skip "a kind with no row is red only after C3-2's W1 exists; until then review alone". Row `factory/data/craft-pages.yaml`: `cost` re-measured by command; its "carried by every launch that holds the pages" becomes "read on action; the pointer (about 2.4 KB) printed in every launch by context.py (not built)".

## B. Spec edits (N2)

OLD verbatim inside one line (or the span `from ... through ...` inside one line); NEW replaces it; the rest byte-identical.

c1 part2b C2-1 index. OLD: ``Index `factory/data/craft-pages.yaml`: `id`, `file`, `title`, `stages` (empty allowed before C3-2), `statements`,`` NEW: ``Index `factory/data/craft-pages.yaml`: `id`, `file`, `read_when` (ids of the `actions` before which the page is read, at least one; written by the page's author, the owner deciding a dispute; W-515PKP), `title`, `statements`,`` -- and OLD ``the `common` entry also holds the common critic criteria (F212), below.`` NEW ``the `common` entry also holds the common critic criteria (F212), below, the pointer's head line `read_when_head` and the critic line's action `critic_read_when` (C3-2 POINTER); `actions` rows (`id`, `text`, printed after "before you"; a row lands with the first built page naming it).``

c2 part2b C2-1 check. OLD ``no id or forge reference in a page or a critic criterion (W-496PKP);`` NEW ``no id or forge reference in a page, a critic criterion, an action text or a head line (W-496PKP); each page row's `read_when` non-empty, each id an `actions` row, each `actions` row named by a page row;``

c3 part2b C2-1 How checked. OLD ```context.py` hands the craft pages whole, so every rule due at a stage's exit is in its context before work.`` NEW ```context.py` prints the lines of the rules due at the stage, by this generator, at the start of its context (C3-2 POINTER), so every rule due at a stage's exit is in its context before work; pages are read when their action comes (W-515PKP).``

c4 part2b C2-1 keys. OLD ``K6 adding G3.5 to `plan`'s exit regenerates `check-selection` How checked with the row.`` NEW: OLD + `` K7 a page row with empty or absent `read_when` -> red naming the page; a `read_when` id with no `actions` row -> red naming both; an `actions` row no page names -> red naming it; the shipped index green, whatever its page and action count.``

c5 part2b C2-1 test. OLD ``a page lacking it red | expected from:`` NEW ``a page lacking it red / `read_when` {empty, unknown action, action no page names, shipped index green} (K7, W-515PKP) | expected from:``

c6 part2b C2-1. OLD ``- project differs: page sections, index and `manifesto_goal` -> n/a`` NEW ``- project differs: page sections, index, `manifesto_goal`, `read_when`, `actions` and the pointer -> n/a``

c7 part2b C2-5. OLD ``so the route `none` page index (C4-1) and the `craft_ref` pointer line (A28) lead to it by purpose.`` NEW ``so its `read_when` (writing a bug report, verifying a filed bug's fix) puts it on those lines of the pointer every context and the agent-led brief print (C3-2 POINTER).``

p3-1 part3 C3-2 two performers. OLD ``Both get the stage's craft set whole;`` NEW ``Each opens with its own assignment row and, as every context, the due lines and the pointer (POINTER below), never a page whole;``

p3-2 C3-2 context. OLD ```product` no list; its craft pages whole;`` NEW ```product` no list; no craft page whole (POINTER below);``

p3-3 C3-2 plan-did-not-run line. OLD ``; pages factory/craft/requirements.md, check-selection.md, levels.md, test-design.md, automate.md -- read them before your first such row" (paths named, not loaded, as A28's `craft_ref` line)`` NEW ``; before you write such a row, read the craft pages listed for choosing checks, deciding a check's level and deciding what to automate"``

p3-4 C3-2 W1. OLD ``each (kind, stage) row of `launches.yaml` has `tools` (A12);`` NEW ``each (kind, stage) row of `launches.yaml` has `tools` (A12) and an assignment row, its own or its kind's with `stage: null` (POINTER; W-514PKP);``

p3-5 C3-2 start of the prompt. OLD ``For a critic or other scoped launch, use its own assignment.`` NEW ``Next comes the launch's ASSIGNMENT, its one home the `factory/data/assignments.yaml` row of its (kind, stage), else its kind's row with `stage: null`: who the agent is in this launch, what it does, why, what it hands over and to whom (W-514PKP); every kind has one: the performer per stage, `cases`, `critic` per gated stage, `explore`, `delivery`, `fix_round` (after the row of the launch it re-runs) and the agent-led path (C4-1); neither row -> the line `assignment: none for <kind> at <stage>` and the launch goes on (never refused; W1 names it at build).``

p3-6 C3-2 new bullet. OLD ``- Keep sources and other permitted record sections reachable by reference.`` NEW: this bullet, then that line unchanged on the next line: ``- POINTER (W-515PKP option (c), due lines W-519PKP; forge/specs/20261211-stage-task-pointer-spec.md): after the assignment every context prints the DUE LINES of the exit its return is checked at -- the stage row's exit and after_critic rules, or for `explore` (A36) and `delivery` (C4-8) the launch row's own exit rules -- by C2-1's How checked generator, its head line once -- then the POINTER: the index's `read_when_head` (C2-1), then one line per `actions` row in index order, `before you <text>, read: <paths>`, the paths of the page rows whose `read_when` names it, in index row order, each as the resolver prints it (C4-15); the same bytes in every context and the agent-led brief (C4-1), one printer in `context.py`. A critic context adds one line of that form, `before you <critic_read_when>, read: <the stage's craft pages>` (C4-2). No craft page is loaded whole: the `craft` column names the pages a stage's work is judged by (How checked, C2-1; the critic, F12; W1); the agent reads a page when its action comes, or any page any time (AR-8). A page with no index row is in no line; a stage whose `craft` names an absent page stays W1-red. After the pointer the parts follow this card's sentence order, amending cards' parts last by card number. Head line, action texts and assignment rows are data; the code holds none of their words.``

p3-7 C3-2 K16. OLD ``the request and the unconfirmed-intent line, byte-equal to its constant.`` NEW: OLD + `` K16 ASSIGNMENT AND POINTER: every context opens with the goal header, its assignment row byte-equal (a fix round: the re-run kind's row, then `fix_round`), the due lines, then the pointer, byte-equal across a `sources`, a `tests` group, a relaunch and a critic context and the agent-led brief; a critic context adds its set line; an `explore` context's due lines are its own exit rows; no context holds a page body; the bug page's path is on the `write-bug` and `verify-fix` lines of the `product` and `tests` contexts (A28 K9).``

p3-8 C3-2 test. OLD ``a critic context -> its own assignment} (K15) | walk t-10049PKP F1, C3-2 goal delivery;`` NEW ``a critic context -> the goal header, then its assignment row} (K15) | walk t-10049PKP F1, C3-2 goal delivery; assignment and pointer {row per (kind, stage), `stage: null` fallback, fix round two rows, pointer byte-equal in four contexts and the brief, critic set line, due lines, explore due lines its own exit rows, no page body, a `launches.yaml` row with no assignment -> W1 miss} (K16) | W-514PKP, W-515PKP;``

p3-9 C3-2 K15. OLD ``a critic context opens with its own assignment;`` NEW ``a critic context opens with the goal header, then its own assignment row (K16);``

p3-10 C3-2 sets, four pieces of one line, each OLD once: OLD `` (with A26's `explore` row)`` NEW (empty); OLD ```red-analysis` in `tests` and in A26's `explore` row, where`` NEW ```red-analysis` in `tests`, where``; OLD ```questions-to-person` in `product` and in A26's `explore` row, where`` NEW ```questions-to-person` in `product`, where``; OLD ```manual-pass` in `reds` and in that row, where`` NEW ```manual-pass` in `reds`, where``.

p3-11 C3-2 AR-10. OLD ``so the debt is in the stage's page before work (AR-10)`` NEW ``so the debt is in the stage's context before work (AR-10)``

a36-1 part4-3 A36. OLD ``the craft set of the launch row `explore` (C3-2, as A26 sets it), `` NEW ``its assignment row, its due lines and the pointer (C3-2 POINTER), ``

b1 part3b C4-1 brief. OLD ``the craft page index (one line per `craft-pages.yaml` row, C2-1: its `file` and `title`, the title naming the page's purpose; the `bug` row names verifying a filed bug's fix, C2-5)`` NEW ``the `agent_led` assignment row and the pointer (C3-2 POINTER: the same bytes every context prints)``

b2 C4-1 route stages. OLD ``(per stage from `stages.yaml`: outcome, craft page, exit rules and the tools that check them, critic page, stop)`` NEW ``(per stage from `stages.yaml` and `assignments.yaml`: outcome, the performer's assignment row, the due lines and the tools that check them, the critic's set line (C4-2), stop)``

b3 C4-2 critic context. OLD ``with the stage's craft pages (same as the performer, F12), the page's "How checked",`` NEW ``with its assignment row (C3-2), the stage's due lines, the pointer and its set line `before you give your verdict on this stage's work, read: <the stage's craft pages>` (the pages the performer works by, F12; W-515PKP), whose How checked criteria it answers after reading them,``

b4 C4-1 constant. OLD ``follow these stages, their pages and exit checks yourself`` NEW ``follow these stages, their assignments, the pointer and exit checks yourself``

b5 C4-1 constant. OLD ``with a fresh context and the stage's critic page; where it cannot, make a separate pass by that page`` NEW ``with a fresh context and the critic's set line; where it cannot, make a separate pass by the pages that line names``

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

td-1/witness.py: `present` case-insensitive, `gone` exact, `absent_re` regex; factory/ files refused on a byte > 0x7F or a CR. Craft-pages keys assume its 2-space indent, pin no count and no cost (R5).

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
"bug.md\",\n      \"read_when\": [\n        \"write-bug\",\n        \"verify-fix\"\n      ]",
"\"find-requirements\",\n      \"text\": \"find the sources and take the requirements apart: the list, contradictions, silences\"",
"\"ask-person\",\n      \"text\": \"ask a person a question\"",
"\"impact\",\n      \"text\": \"work out what a change touches and what it could break\"",
"\"first-look\",\n      \"text\": \"take a first look at the product or run a smoke check\"",
"\"prepare-stand\",\n      \"text\": \"prepare the stand and its data, or check that the stand is fit\"",
"\"choose-checks\",\n      \"text\": \"choose checks and their expected results\"",
"\"choose-level\",\n      \"text\": \"decide the level of a check: unit, API or interface\"",
"\"decide-automation\",\n      \"text\": \"decide what to automate, how many tests and where mocks go\"",
"\"pick-examples\",\n      \"text\": \"pick examples: values, combinations, states, scenarios\"",
"\"write-case\",\n      \"text\": \"write a test case\"",
"\"write-test\",\n      \"text\": \"write an automated test\"",
"\"walk-by-hand\",\n      \"text\": \"walk a check by hand\"",
"\"break-flow\",\n      \"text\": \"break a flow or look deeper than the requirements\"",
"\"build-framework\",\n      \"text\": \"build a test framework or a mock system from scratch\"",
"\"analyse-red\",\n      \"text\": \"take a red apart, narrow a failure down or judge a flaky test\"",
"\"write-bug\",\n      \"text\": \"write a bug report\"",
"\"verify-fix\",\n      \"text\": \"verify a filed bug's fix\"",
"\"hand-regression\",\n      \"text\": \"find the regression to hand over with a change\"",
"\"run-regression\",\n      \"text\": \"run a regression on request: choose by risk, run, tell a new failure from a known one, report\"",
"\"write-report\",\n      \"text\": \"write a report or a summary\""
],
"gone": ["\"stages\""]
},
"factory/data/assignments.yaml": {
"present": [
"\"schema\": \"assignments/1\"",
"\"performer\",\n      \"stage\": \"sources\",\n      \"text\": \"You are the requirements analyst",
"\"performer\",\n      \"stage\": \"product\",\n      \"text\": \"You are the product scout",
"\"performer\",\n      \"stage\": \"plan\",\n      \"text\": \"You are the test planner",
"\"performer\",\n      \"stage\": \"tests\",\n      \"text\": \"You are the automator of one group",
"\"performer\",\n      \"stage\": \"reds\",\n      \"text\": \"You are the analyst of this story's reds",
"\"performer\",\n      \"stage\": \"report\",\n      \"text\": \"You are the reporter",
"\"performer\",\n      \"stage\": \"onboard\",\n      \"text\": \"You are learning this project",
"\"cases\",\n      \"stage\": null,\n      \"text\": \"You are the case author",
"\"critic\",\n      \"stage\": \"plan\",\n      \"text\": \"You are the plan critic",
"\"critic\",\n      \"stage\": \"tests\",\n      \"text\": \"You are the tests critic",
"\"critic\",\n      \"stage\": \"report\",\n      \"text\": \"You are the report critic",
"\"explore\",\n      \"stage\": \"reds\",\n      \"text\": \"You are the deep look",
"\"delivery\",\n      \"stage\": \"report\",\n      \"text\": \"You deliver what the person approved",
"\"fix_round\",\n      \"stage\": null,\n      \"text\": \"This launch is a fix round",
"\"agent_led\",\n      \"stage\": null,\n      \"text\": \"You are one agent carrying this story",
"a case you find defective goes back to its author as a return",
"to the launch that started yours"
],
"absent_re": ["\\b(W|L|D|FR|FO|FH|AR)-[0-9]+", "\\b(A[0-9]+|C[0-9]-[0-9]+|G[0-9]\\.[0-9A-Z]+|P[0-9]+)\\b", "forge/"]
},
"forge/mechanisms.json": {"present": ["\"id\": \"factory/data/assignments.yaml\""], "gone": ["carried by every launch that holds the pages"]},
"forge/specs/20261125-forge2-light-factory-spec-part2b.md": {
"present": ["`file`, `read_when` (ids of the `actions`", "`critic_read_when` (c3-2 pointer); `actions` rows", "an action text or a head line (w-496pkp)", "prints the lines of the rules due at the stage, by this generator", "k7 a page row with empty or absent `read_when`", "`read_when` {empty, unknown action", "`read_when`, `actions` and the pointer -> n/a", "puts it on those lines of the pointer"],
"gone": ["`stages` (empty allowed before C3-2)", "hands the craft pages whole", "page index (C4-1)", "craft_ref"]
},
"forge/specs/20261125-forge2-light-factory-spec-part3.md": {
"present": ["each opens with its own assignment row", "`product` no list; no craft page whole", "read the craft pages listed for choosing checks", "has `tools` (a12) and an assignment row", "next comes the launch's assignment, its one home", "`assignment: none for <kind> at <stage>`", "- pointer (w-515pkp option (c), due lines w-519pkp", "the due lines of the exit its return is checked at", "k16 assignment and pointer", "an `explore` context's due lines are its own exit rows", "} (k16) | w-514pkp, w-515pkp;", "opens with the goal header, then its own assignment row", "the stage's context before work (ar-10)"],
"gone": ["Both get the stage's craft set whole", "its craft pages whole;", "read them before your first such row", "use its own assignment.", "craft_ref", "opens with its own assignment;", "A26's `explore` row", "in reds` and in that row", "stage's page before work"]
},
"forge/specs/20261125-forge2-light-factory-spec-part3b.md": {
"present": ["the `agent_led` assignment row and the pointer", "the performer's assignment row, the due lines", "before you give your verdict on this stage's work, read:", "their assignments, the pointer and exit checks", "the pages that line names"],
"gone": ["the craft page index", "outcome, craft page, exit rules", "with the stage's craft pages (same as the performer", "the stage's critic page", "these stages, their pages"]
},
"forge/specs/20261125-forge2-light-factory-spec-part4-3.md": {
"present": ["its assignment row, its due lines and the pointer (c3-2 pointer)"],
"gone": ["the craft set of the launch row"]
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

## Readers (Lead's list, then blind spots)

- part2b -> forge/refs.json (its legacy row): unchanged, no line reference added.
- part3b -> forge/FACTORY.md (agent-led path "те же стадии, страницы ремесла и шаг критика", W-403JGZ): still true, unchanged; forge/worklist-rows.yaml (a source path): unchanged.
- craft-pages.yaml -> mechanisms.json: `cost` (d3; then each page spec, R5); forge/tests/test_carry.py (fixture `pages: []`): unchanged; unbuilt `pages_check.py` (c1-c5), `context.py`, `rows.py` (p3-*), agent-led brief (b1, b2), `carry.py`: in their cards; the page specs: rows after N1 (R1).
- assignments.yaml (new) -> unbuilt `context.py`, `rows.py` W1 (C3-2), `run_stage.py start --route none` (C4-1): texts edited here; mechanisms.json row (d3).
- the `explore` set (A26) -> C3-2 set cells (p3-10), A36 in part4-3 (a36-1): rewritten here; no reader left (r1 missed both).
- part3, part4-3, part6, part8, frame -> forge/archive only (history): unchanged; the hand walk is a record.
- this spec -> `refs.py`: headings `d1`-`d3`, no bare card token, no number after "plan"; the Lead runs `refs`.
- Blind spots (critic.md readers line): Grep `(?i)craft_ref|craft-pages|plan did not run|page index|assignments\.yaml|"stages"`, repo, 369 hits in 98 files (r0); in READER_ROOTS less RECORDS, outside forge/archive: factory/data/craft-pages.yaml 16, forge/mechanisms.json 1, forge/tests/test_carry.py 1, forge/tests/test_worklist.py 1, forge/worklist-rows.yaml 1 (the last two: `stages` as a work-list topic). Transitive: no page body changes; every page is in the pointer. Built path or name: no factory/tools (Glob `factory/**/*`: 18 files); no built code reads `stages`, `craft_ref`. Pinned value: `"stages": []` in 15 rows (all removed); "plan did not run" in part3 only (K13 keeps it). Short stem: `stages` searched quoted. Prose out of scope: specs drafts, reviews, reports, recon. Stale base: environment check is outside this role's tools -- a tier with Bash is needed.

## Forks (all ruled (a) on r0; options not taken in brackets)

- F1 read-when home -> (a) `read_when` + `actions`, `stages` leaves [(b) `stages` reused; (c) both].
- F2 due rules -> (a) due lines at start (C2-1's generator); the Lead: exit rules, not a page (W-407JGZ); owner W-519PKP [(b) `exit_check.py` before return; (c) pages whole].
- F3 pointer scope -> (a) all actions, same bytes everywhere (W-515PKP) [(b) per stage; (c) main first].
- F4 critic -> (a) a set line before the verdict [(b) set whole; (c) pointer only].
- F5 assignment home -> (a) `assignments.yaml` + row d3 [(b) `launches.yaml` column; (c) spec text].
- F6 C4-1's plain line -> (a) C4-1's constant after the `agent_led` row, its page words edited (b4, b5) [(b) inside the row].
- F7 gaps 7, 9, 10, 13 (`after_critic`), 14-18, 20 -> (a) a later launch-text node under L-415PKP, phase 3 witness; gap 1 stays L-416PKP [(b) each card's build; (c) widen this spec].
- F8 `explore` set -> (a) withdrawn, p6-1 with its readers p3-10, a36-1 [(b) kept].
Forks left: none (finding 3's "keep the set" would reopen F8).

## Small choices closed

S1 ids English kebab. S2 paths in index order. S3 `read_when` after `file`. S4 head and critic action in `common`. S5 `stage: null` = any stage; a fix round prints the re-run kind's row, then `fix_round`. S6 opening: goal header, assignment, due lines, pointer, C3-2's order. S7 W1's missing-page rule kept. S8 A28 readers edited. S9 long OLDs as spans. S10 `cases` keeps one null row (finding 7, second option).

## Gap map and sizes

Closed: gaps 2, 12 (due lines), 3, 4, 11, 19 (rows), 5, 6 (S6), 8 (X rows in due lines), half of 13; the rest F7. Start load now, B per stage (Lead, `os.path.getsize`): sources 47432, product 24077, the plan stage 88528, tests 99770, reds 84068, explore 67512, report 9835; after: pointer 2396 B (36 paths) and rows 323-557 B (the reviewer's simulated build), due lines unknown (gate-rules.yaml unbuilt).

## Reading trail

r0 whole: plan, recon t-10135PKP, craft-pages.yaml, pointer-sets spec, hand walk, RULES.md, siblings.md, witness.py; in part: C3-2, C2-1, C2-5, C4-1, C4-2, A28, A26, A1, frame section 1, FACTORY.md, mechanisms.json, refs.json, refs.py, READER_ROOTS, critic.md, ci-jobs.json, COORDINATOR; Greps: `craft_ref`, readers pattern, `launches.yaml`, "pages whole", "page index", every OLD. r1: OLDs re-grepped. r2: review and rulings file whole; W-519PKP, W-523PKP lines; new OLDs, A36's "X1, X3, X4, X5 and X7", the mechanisms cost phrase: one hit each. Not read: recon t-10136PKP past the plan; part10; the audit report (its two defects came by the Lead's message). Not run (no shell): wc -c, git, witness.

## Lead's rulings on r0 (2026-12-11)

F1-F8: (a); F5 with its mechanisms.json row (d3). F3: the owner asked for the pointer over any tester work (W-515PKP). F2: the due lines are exit rules, not a page (W-407JGZ), so printing them keeps both words. F7: one later launch-text node under L-415PKP, phase 3 walk witness; gap 1 stays L-416PKP. (Condensed in r2 for the cap; the full text is r1's.)
