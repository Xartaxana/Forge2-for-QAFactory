# Rework of the story after the fourth thin pass: the spec (t-11413CWD, 28.12.2026)

Brief: `forge/specs/20261228-story-rework-brief.md`, its five added sections included. Part two, `forge/specs/20261228-story-rework-spec-2.md`, holds items 6, 7 and 11; part three, `forge/specs/20261228-story-rework-spec-3.md`, item 12; the nodes of all three stand here, section 4. Branch `w/story-road`, head d90cc67d7; every `factory/` path is of that branch. Status: the plan critic's thirteen findings are in (`forge/specs/reviews/20261228-story-rework-spec-review.md`); ready to build.

designer: forge/specs/20261228-story-rework-spec.md

Память: лишние тесты; команда стори; метка требования / extra tests; story command; one label -- W-893CWD replaces W-627LOQ (the factory decides story or free by itself) and closes the choice W-628LOQ kept as a node (L-495LOQ); W-861CWD, W-863CWD, D-149CWD and L-697CWD on extra tests stand: a test is judged by the expected results its asserts prove, not by a count; none on one label per requirement row.

## 1. What this is, and what it touches

Items 3 and 5 need a little code: one field that ties an expected result to its requirements, one result word, one print. All other items are held by texts and data. Three nodes (section 4). The forks are all ruled (section 5); none is open.

**Variety walk** (axes of the frame spec, as part A of the story spec numbers them). 1 to 5, 7, 10, 11, 13: not touched, no value of theirs is read. 6 (where results go): the place of the requirements file stays `delivery`'s. 8 (harness): item 1; without commands the road is the default form `register --print` already gives (`qa-story: <request>`). 9 (stops, questions): item 2, item 4, F2, part three. 12 (craft kinds): part two. variety: narrows none.

**Invariants touched** (`factory/RULES.md`):

| invariant | what keeps it | change check, in the DoD |
|---|---|---|
| "A request in chat is a free request" | item 1 | search `--flow story` and `as a whole` over `factory/` outside tests: each hit is in item 1 or about the flag |
| Requirements are the unit; every field read has a producer | the schema names who writes `proves`, `blocked_by`, `assumption`; `--chain` and the gate read them | R3 names each field's reader |
| Counts come from one source | code counts a requirement's word | R3's test of the words |
| A closed set has a member that takes the rest | `blocked` joins `one_of`; `unknown` still takes the rest | R3 |
| Every state has a way out | the gate asks back a `blocked` whose blocker fails no more | R3's gate row |

**Checks added or altered:** `proves` against `then` and `requirements` (owner data, class xref); `blocked` names its blocker (data, presence); what no requirement takes (the person at the stop, intent; then the critic, judgment). **Direction of error.** The trace now decides a requirement's word: a missing or short `proves` is refused at the write, never guessed; whether the tie is true is the critic's question 4. Adversarial inputs: `proves` with one entry too few, with an id outside `requirements`, with a requirement nothing proves; a blocker that passes; a blocker that is the blocked result itself.

**project differs:** R1: no commands in the harness: item 1. R2: no tests of its own: one line says so (T6.8). R3: the project's form of requirements and cases wins, code prints a default. Tests: part two. **free agent:** no node does worse: it kept its labels right by one row a fact, and the story now does so by code. Outside a story an agent gets item 1, the pages of part two and the bullet on shared tools. **harness:** all three nodes are texts, data and one flag of the program; no profile is read, so it works on a harness no file names.

**otherwise:**

| choice | in a case it does not name |
|---|---|
| the command used (ordinary, story) | goes free; with no commands in the harness, the person who names `qa-story` gets the story |
| the reply to a corrected list (go on, correct again) | other words go to the step; none: the stop stays open; nobody to ask: carried, as today |
| a requirement's word (holds, broken, blocked, not proven, not checked) | `not proven`, with the tester's words |
| a result's word (passed, failed, blocked, not run, unknown) | `unknown` with `why`, as today |
| why a check did not run; why a value or a red stands apart | the tester's words, shown |
| where a requirement comes from (a source, an assumption) | a question of the step; the answer is a source |

## 2. Facts looked at before use

| claim | what the carrier says |
|---|---|
| CHK-47 and CHK-48 of story-2 lose their results in the join | **does not hold.** They replace CHK-8 and CHK-15 with the same `what` and the same first two expected results; `fields.go::resolve` follows replacements while both stay, so RES-15, 16, 87, 88 and RES-32, 33, 103, 104 stand for 47.1, 47.2, 48.1, 48.2; the reworded third has new rows (RES-145, 141). The reader's script joined by the literal number. By reading, and confirmed by the Lead's run of `--trace` on a copy, 28.12.2026 |
| L-711CWD: the report step's text contradicts itself | **holds, in other steps.** The two `story_report` briefs of story-2 (13, 15) name no `plan.json`; the last `story_test` (14) and the answer turns of `story_sources` (2) and `story_plan` (4) hold both texts: the row `part_answer` against "You write no `plan.json`" |
| L-712CWD; stops closed by the leading agent; no tie of `requirements` and `then` | hold: reply 3 to the list came after the last report brief, which held two; the code raised questions 2 and 4 and waited; `Trace` prints the check's whole list beside each result |
| a requirement may rest on an assumption alone | not today: the schema needs `sources` |
| the story's steps carry the acts that wait for the person | holds: `part_safety`, in 15 of 15 briefs of story-2; it names no shared tool of the machine |
| fewer tests lower the price | **weakly**: 96 against 65 tests, the test stage 4.58 against 4.41 USD |

## 3. The rulings

A text is a fragment to find and what stands in its place; "add after" keeps the fragment. In `assignments.yaml` a row's text is one JSON string: inner quote marks are escaped.

### Item 1. The command

Ruling: the story starts by its own command only; the ordinary command says nothing of it.

**T1.1** `data/craft-pages.yaml`, `command_text`, step 3: cut from "; when the person asks to test a story" up to "costs more", so that "`. Do what it prints" follows the command.

**T1.2** `qa-story`, `about`, new whole: "Tests a story, a task or a feature as a whole with the light test factory, by a fixed route (its requirements, a check plan, the testing and a report). Only the person's own call of this command starts it. Never choose it from what a request asks for; without this call a request goes by the command `qa-factory`."

**T1.3** `qa-story`, `entry`, new whole: "When the person calls `<call>`, follow the command text at `<command place>`; never because a request asks for the whole of a story, and never on your own. (light-factory entry)"

**T1.4** `tools/host_adapter/testdata/register-claude-code.golden`, line 14: the cut of T1.1.

**T1.5** `START.md`, Work on one request, first bullet. Old: from "when the person asks to test a story, a task" to "costs more; and do what it prints;". New: "add `--flow story` only when the person called the story's command (`qa-story`, or the name it was given) or, where the harness has no commands, named it; what a request asks for is never the reason, and every other request starts without the flag; and do what it prints;".

**T1.6** `START.md`, setup step 2. Old: "(a story, a task or a feature tested as a whole): print and place it". New: "(a story, a task or a feature tested as a whole), and nothing else starts one: print and place it".

**T1.7** `README.md`. Old: "goes on a fixed route with no planner, started with `--flow story` or the chat command `qa-story`." New: "goes on a fixed route with no planner. You choose: the chat command `qa-story` (`--flow story` on the command line) starts a story, and any other request is an ordinary one, whatever it asks for." Diagram: `S -->|"a story"| T1` becomes `S -->|"qa-story"| T1`.

**T1.8** `docs/story.md`. Old: ", or ask through `qa-factory` for a story, a task or a feature to be tested as a whole; when the agent cannot tell which you mean, it asks." New: ". Nothing else starts a story: a request through `qa-factory` is a free request, whatever it asks for. Where your agent's program has no commands, begin your message with `qa-story:`." `docs/install.md`, add after "on a longer and dearer route than `qa-factory`.": " Nothing else starts one."

### Item 2. Corrected lists

Ruling: **texts hold it; the code stays.** The code already opens the stop again on a replaced, ended or added row, shows the changes alone and lets no free words pass. It cannot see who chose `go_on`: the word comes from the same agent either way, so a refusal by time or a second word would add a turn and prove nothing.

Ways a stop closes with no reply of the person to it:

| way | legal |
|---|---|
| `--option go_on` by the leading agent from words said earlier; the same through `--file` holding only that word | **no**: T2.1, T2.2 |
| `--file` with words the agent made up or repeats | no; it closes nothing, the stop is shown again |
| `resume --choice without` or `stop` | on the person's word only, as today |
| `stops.*` in project knowledge; the modes `comparison` and `night` | yes, unchanged: carried and written |
| nothing they saw changed after `go_on`, or a source row alone was added | yes: they agreed to what stands |
| a later step changes a shown row | opens no stop today; what the person agreed to is changed by a question only (T2.4, T12.1, T3.3); a requirement a later step adds is named in the report (T5.4) |

**T2.1** the rows `part_stop`, last line (that of `story_plan` becomes `story_plan_check`, T12.3). Old: "For the agent only: when they agree and add nothing: factory free said". New: "For the agent only: only a reply they give after they were shown this print answers it; earlier words do not, an earlier go on among them. Show it, end your turn and wait. When they then agree and add nothing: factory free said".

**T2.2** `START.md`, second bullet. Old: "show the whole text; when they agree and add nothing,". New: "show the whole text; a list that changed after their reply is shown once more, the changes alone, and waits for a new reply, also when the earlier one said to go on: never answer a stop from words said before it was shown; when they agree and add nothing,".

**T2.3** `docs/story.md`. Old: "and you are asked again with what changed." New: "and you are asked again with what changed, also when your words said to go on."

**T2.4** `story_plan`, step 1, add after "Test nothing, change nothing.": " What the person agreed to in the requirements you do not change or end. You may split one that joins two facts, when nothing is added or lost. Any other change, and what you would add, is one `findings` row that begins `Open question:`: what stands, what you propose, why. Plan by what stands; what you add from a source is planned at once." (The second reader asks these beside the stop: T12.1, step 5.)

### Item 3. The trace

Forms weighed (Z4):

- Split a requirement after a bug broke one part: three calls or more in the tester's largest context (262 to 297 thousand tokens), again after each round, 0.1 to 0.3 USD (estimate); checks are replaced, numbers move, the approved list grows unseen. No.
- The report's author names the parts: no turn, no number moves, but the word is judged by hand and nothing says which result proves what. No: the owner asks for a trace.
- **Chosen: one fact a requirement from the start; each expected result names what it proves; code counts the word.** No turn of its own (a field in rows written anyway), no number moves.

**The tie.** A new field `proves` of `checks`: a list as long as `then`, entry k holding the ids of the requirements that expected result k proves ("REQ-3" or "REQ-3, REQ-7"). Written by whoever writes the check (`story_plan`, `story_test`). A check of one requirement may leave it out: all its results prove that one. The assumption: a new field `assumption` of `requirements`, `refs:assumptions`, shown at the stop; a requirement needs `sources` or `assumption`.

**D3.1** `data/record-schema.yaml`:
- `requirements`: `needs` `[["text", "sources"], ["text", "assumption"]]`; `text` says "one behaviour that can be checked, one fact: what needs an `and` is two rows"; new `"assumption": {"type": "refs:assumptions", "says": "when no source says so: the common logic it rests on; it is shown as an assumption everywhere", "shown": true}`.
- `checks`: new `"proves": {"type": "list", "says": "for each of `then`, in its order, the requirements it proves, a list of texts: [\"REQ-3, REQ-7\", \"REQ-3\"]; leave it out when the check has one requirement"}`.
- `results`: `one_of` gains `"blocked"`; new `"blocked_by": {"type": "expected", "says": "for blocked: the failed expected result that stops the way to these"}`; `why` says "needed for not run and unknown; for blocked, what was tried to get past it".
- `cases`: new `"name": {"type": "text", "says": "the case's title or number in that file; one row a case"}`.
- `links`: `assert` says "file and line, or its name in the framework's terms; and the parameter row, when the test has rows".

**C3.1** `record/fields.go`, `tied(row)`, called by `judge` after `needs`, for a `checks` row with `then`. Refuses, naming what to write: more than one requirement and no `proves`; a length other than that of `then`; an entry with an id that is none of the row's `requirements` (compared where each stands now, through `Current`); a requirement of the row that no entry proves. A revise that adds to `then` is thus asked for `proves` in the same call; so is any other revise of `then` where `proves` stands, a pure rewording too: code cannot tell a reworded entry from a moved one (code critic, F1). Estimate 26 lines.

**C3.2** `record/trace.go`, `proven(check, k)`: the requirements expected result k proves, by `proves`, else all of the check's. `Trace` prints these in its first cell in place of the whole list. A record written before this change has no `proves` and prints as today; it loads, for a load judges nothing. Estimate 13 lines.

**C3.3** `record/trace.go`, `Chain()`, printed by `factory record load --task <id> --chain` (`cmd/factory/record_cli.go`, its usage line with it). First line, the counts: "50 requirements: 38 hold, 7 broken, 2 blocked, 2 not proven, 1 not checked; 6 are assumptions". Then for each live requirement one line and under it one line per expected result that proves it, in the words the rows hold and with no row number:

```text
- <requirement text> | from: <where of each source> or: assumption: <its text> | <word>, <n> of <m> expected results hold
  - <then text> | <outcome>, <bug title> | case: <path>, <name> | <test name>, <assert> or: by hand or: <why>
```

The word, first that fits: no expected result proves it -> `not checked` with the `not_checked` text; one failed whose `reds` name a live bug -> `broken`; one blocked -> `blocked`; one failed with no such bug, not run, unknown or with no result, or a `not_checked` row beside its results -> `not proven`, with the red's cause or the why; else `holds`. The word is a function of its own. "from: ..." and "assumption: ..." are both printed when a requirement has both; "N are assumptions" counts the rows with `assumption`. A `none` row prints its reason. A blocked line names the bugs of the blocker's `reds`. Estimate 46 lines with the flag. A second print and not a longer `--trace`, because the tester and the critic load the trace several times and pay for every line.

**T3.1** `story_sources`, step 3. Old: "one behaviour that can be checked a row,". New: "one fact that can be checked a row, never several joined in one,". Old: "common practice of such a product is an `assumptions` row, with why and what would prove it wrong." New: "common practice of such a product is an `assumptions` row, with why and what would prove it wrong, and each requirement that rests on it names it in `assumption`: it is marked so wherever it is shown."

**T3.2** `story_plan`, step 5. Old: "One check may serve several requirements;". New: "One check may serve several requirements when the steps are the same; then `proves` says of each expected result which of them it proves;". And at the end of the step: " A requirement that rests on an assumption gets its check like any other: the person was shown it, marked so, and a page that keeps a test back until they answer speaks of what they were not shown."

**T3.3** `story_test`, Part one. Old: "What the plan lacks becomes a new check, or a new expected result at the end of `then`." New: "What the plan lacks becomes a new check, or a new expected result at the end of `then`, with its place in `proves`. A fault in something the requirement's own words do not state never breaks that requirement: it is a requirement of its own, by a source or an assumption, and the expected result that shows it proves that one. A requirement you add is named in a `findings` row with why; what the person agreed to you change only by their answer."

**T3.4** `story_test`, third bullet, add after "or stand in the md file the plan names.": " A case is one `cases` row with its name. Requirements proved by the same steps are one check, and so one case." (The page `test-case` lets a case cover several checks only where the project groups them so.)

**T3.5** `critic`, question 4. Old: "Has every requirement a check that covers it, and a result?" New: "Has every requirement a check that covers it, and a result? Take the riskiest checks that serve several: does each expected result prove the requirement `proves` names? Is one requirement in truth two?"

**T3.6** `story_report`, step 1, add after "Load `--trace`,": " `--chain`,". Step 2. Old: "the requirements, each with its sources and what came of it (proven, broken with its bug, not proven with why);". New: "the requirements: the print of `factory record load --task %(task_id)s --chain`, whole, in the project's form when it keeps one. It leads each requirement from its source, or the word assumption, through its cases and asserts to what came of it; its words and counts are counted from the results, and you change none; in another language each fixed word of it gets one word, always the same;". Step 3. Old: "A requirement is proven only when all its expected results are." New: "The counts of requirements are those of the first line of that print, and a requirement has the same word in the report as there; one that rests on an assumption is called so."

### Item 4. Nothing left out in silence

Ruling: an unclear, contradicted or awkward requirement is a question; one of another feature stands with its reason at the end of the source's own row, which the first stop shows. No section, no row per behaviour.

**T4.1** `story_sources`, step 1. Old: "Find every source the request names or implies and read it. Each is". New: "Find every source the request names or implies and read it whole; of one read in part, `read` says which part was not read and why. Each is".

**T4.2** `story_sources`, step 3, add after "what later steps do with the result.": " Nothing a source states is dropped in silence. What belongs to another feature or lies beyond the request ends the `what` of that source, after `left out:`, by groups in a few words, with why, or `left out: nothing`: the person sees it at the stop and can take it back in. A place that uses the changed thing is not beyond the request only because it belongs to another feature." Step 4, add before "Ask the person only": "A requirement that is unclear, that two sources tell differently, or that is awkward in any other way is asked about, never left out. Beyond that, ". (The sentence goes on "ask the person only ...".)

**D4.1** schema, `sources.what` says: "what it is, what in it matters here, and `left out:` what it states and no requirement takes, with why".

**T4.3** `part_stop`, `story_sources`. Old: "Below are the sources that were read, the factory's understanding,". New: "Below are the sources that were read, each with what it says that was left out and why (name what you want back in), the factory's understanding,".

**T4.4** `critic`, question 4. Old: "Does a source say something no requirement holds?" New: "Open the sources that state most: does one say something that no requirement holds and its `left out:` does not name? Does each reason there hold?" Closing row. Old: "Close with one row that answers each question in a line and says what you did not open." New: "Close with one row that answers each question in a line, names the sources you held against the requirements with what was missing, or that nothing was, and says what you did not open."

**T4.5** `docs/story.md`, steps table. Old: "records what was read, what the story is for and the requirements". New: "records what was read, what the story is for, the requirements, and what the sources say that was left out and why".

### Item 5. Blocked checks

Ruling: a result that a bug kept from being seen has a word of its own, `blocked`, and names the failed expected result that stops the way. The bug is not named directly: when the run is recorded no bug row exists yet, and `reds` leads from the blocker to its bug later. A test that falls before its assert gives two results of one run: `failed` for the expected result it fell on, `blocked` for those behind it, each with its link to the assert that was not reached. A hand walk does the same with evidence in place of the run. Not a bug but the environment or an access: `not run` with `why`, as today.

**C5.1** `fields.go::proof`: `blocked` needs `blocked_by`, and any other word refuses it; else it is judged as today (a run or evidence). `trace.go::Outcomes`: failed, then `blocked`, then the first other word that is not a pass, then the pass, so that an earlier `not run` does not hide a later `blocked` (code critic, F2, ruled by the Lead). Estimate 6 lines. **C5.2** `story_gate.go::askResults`: a `blocked` result whose blocker does not fail now (passed, ended, or is itself blocked with no failed one behind it) is given back: "... is blocked by a result that does not fail: run it again, or say what stops it". The walk keeps the ids it has seen: a loop has no failed one behind it and is given back. Estimate 12 lines.

**T5.1** `story_test`, first bullet, add after "What you could not settle is `unknown` with why, never passed.": " When a bug closes the way to a place, go there by another way you know (its address, a direct call, another account, a reload). With none, what lies behind the failed step is `blocked`, with the failed expected result in `blocked_by`: make it an expected result of its own when it was part of another. Its case is written, and its test too where one can be, with the assert in place: it falls on the other bug for now and checks this once that is mended."

**T5.2** `second_tester`, step 5, before "Close with your account:": "A way that a bug closed ends no look: take another you know to the same place; with none, the finding or `not_looked` names the bug and what stays unseen. "

**T5.3** `critic`, question 4, add after "a `not run`: does the reason hold?": " A `blocked`: was another known way tried, and do a case and a test, or the reason why no test can be, wait for the fix?"

**T5.4** `story_report`, step 3. Old: the sentence from "Each requirement left `not run`" to "with them in view." New: "The section on what was not checked begins with what is blocked, apart from failed and from not run: each expected result, the bug that blocks it, and what waits for the fix (the case, the test, or neither). Then each requirement and expected result left `not run`, `unknown` or `not_checked`, with its reason; a part that a line anywhere else in the report calls not run or not walked stands here too. None of these is counted as checked. Requirements added after the first stop are named as such. What the sources say and the requirements left out (`left out:`) follows, a line a group. The verdict is given with all of this in view."

**T5.5** `story_report`, step 5, `list`. Old: "the environment, not known; else null>". New: "the environment, not known; what it could not reach yet, when it fell before that; else null>".

**T5.6** moment `first_bug`, add after "the cause stands in `reds`.": " One that was never reached is corrected to `blocked`, with what stopped it."

### Item 6. The number of tests

Part two, `forge/specs/20261228-story-rework-spec-2.md`: texts T6.1 to T6.11.

### Items 7, 11 and 12. What the plan did not see; the critic optimises; a second reader of the plan

Part two: texts T7.1 to T7.4, T11.1 to T11.5, TP2. Part three: D12.1 to D12.3, T12.1 to T12.5.

### Item 8. Small faults

**T8.1** (L-711CWD) `part_answer`. Old: "as a row {text, source: answer:%(task_id)s/%(n)d, scope}: in work.json". New: "as a row {text, source: answer:%(task_id)s/%(n)d, scope} (a step of a story before its last writes no such row: its brief says where the answer goes): in work.json".

(L-712CWD) Text, for the state is rare and handing the step again by code costs a report turn on both roads. **T8.2** `part_final_again`, `story_report`, before "Your last message: what the answers changed": "When a reply reaches you after this and you change the report for it, bring `%(task)s/save.json` in line in the same turn: the open questions and the lasting facts are taken from it alone. " **T8.3** `START.md`, second bullet, add after "and later answers go on with the same request": " (in a story, a reply that comes when the report is written and that no step takes goes to the subagent that wrote the report: it brings the report and `save.json` in line before the next `factory free next`; do not change them yourself)". Who changed story-1's report that time was not measured. If it comes again, the code form is one ask of the last gate: a reply to a list that no brief held.

CHK-47 and CHK-48: no change (section 2).

### Item 9. The machine's shared tools

Ruling: `part_safety` reaches every step and covers a file rewritten in a shared folder; it does not cover a project's command that installs or removes a shared tool. The bullet stands in `part_safety` (F1, ruled). **T9.1**, after the bullet "The product and its stand": "- What this machine shares with other work: installing, updating or removing a program, a browser or a package outside this project's own folders, also by a command of the project that does it by the way. What the work lacks goes into a folder of the project or of this request, by the tool's own setting for that, and needs no word; a file in a shared temporary folder gets a name nobody else has."

### Item 10. Price

**Estimates, not verified**, but for those marked measured (rows 8 to 10 file). USD per story:

| item | change | why |
|---|---|---|
| 1, 8, 9 | 0 | a plain request no longer costs a story: about 11 against 7.13 (measured, third pass) |
| 2 | +0.02 to 0.05 | one more turn |
| 3 | +0.1 to 0.25 | more, shorter requirements; `proves`; a row a case |
| 4 | +0.05 to 0.15 | words in source rows; the critic opens sources |
| 5 | +0.1 to 0.3 | other ways tried; cases and tests of what is blocked |
| 6, 7, 11 | +0.05 to 0.6 | part two, section 5 |
| 12 | +0.55 to 1.0 | the critic of the plan with its share of the leading agent 0.5 to 0.9, the question at the end (TP2) 0.03 to 0.1 |
| F2 (a) | -1.1 to -0.4 | of the round after the last answers the second report falls away for sure (0.51 and 0.55, measured); the tester's turn in it (1.03 and 1.04) only in part, for new bugs and changed tests are made all the same, in the return; the critic's own answer turn comes in |
| together | **-0.2 to +2.0** | |

A story of 11.1 comes to about 10.9 to 13.1 USD, **5.5 to 6.7 times** the free agent (about 1.97 USD, 11.08 / 5.63): still over the ceiling of five, which is no reason to cut a step (W-914CWD: quality first). The saving of F2 holds when every question the report would raise was asked before it; one that comes up while the report is written still costs a round. No other cut was found that takes out no part of the trace, the checks or the critics.

## 4. The nodes

R3 first; then R1 and R2 side by side. Worktrees cut from `w/story-road`, joined there.

### R3. The tie, the word, the print (code)

- `owns:` `factory/data/record-schema.yaml`, `factory/tools/record/fields.go`, `trace.go`, `trace_test.go`, `record_test.go`, `factory/cmd/factory/record_cli.go`, `record_cli_test.go`, `factory/tools/free/story_gate.go`, `story_gate_test.go`, `story_walk_test.go`
- content: D3.1, D4.1, D12.2, C3.1 to C3.3, C5.1, C5.2
- net code lines, estimate: +103 nonblank (26 + 13 + 46 + 6 + 12), by the ratio measured on this branch (seams S10, 1.55) about **+160**; nothing removed. The branch stands at about 2,512, so about 2,670 after it. The size is a guide (W-908CWD): of two equal forms the smaller, and no part of the trace or of `blocked` goes to save lines
- `test:` the words of `Chain`, one table over one record: a check over two requirements with one failed result (one `broken`, the other `holds`); one result that proves two; `not_checked` alone; a blocked result with the bug's title; an assumption; cases only; a person's check still `not run`; an old check of two requirements with no `proves`; a red of the environment (`not proven`); a `not_checked` beside a pass (`not proven`); the first line's counts
- `test:` the refusals of `tied`: too few entries, a stranger's id, a requirement nothing proves, a revise that lengthens `then` alone; a requirement replaced since passes
- `test:` the gate gives back a `blocked` whose blocker passed, one blocked by itself and two blocked by each other; it is quiet while the blocker fails and for a blocked with a failed one behind its blocker
- `TestTrace` and `TestNoPassHidesAFail` stay; `TestShippedStoryWalk` has one expected result over two requirements: add `"proves": ["REQ-1, REQ-2"]` there

### R1. The command, the pages, the documents

- `owns:` `factory/data/craft-pages.yaml`, `factory/tools/host_adapter/testdata/register-claude-code.golden`, `factory/START.md`, `factory/README.md`, `factory/docs/story.md`, `factory/docs/install.md`, `factory/craft/test-code.md`, `automate.md`, `red-analysis.md`, `test-design.md`
- net code lines: 0
- texts: T1.1 to T1.8, T2.2, T2.3, T4.5, T6.1 to T6.7, T6.10, T6.11, T7.3, T8.3, the sentences of F2 for `docs/story.md` and `START.md`, and of T12.5 `docs/story.md` and `README.md`. `docs/story.md` besides: The record and its links gains "each expected result names the requirements it proves, and `load --chain` prints each requirement from its source, or the word assumption, through its cases and asserts to its outcome"; the gates' paragraph gains "a blocked result needs the failed one that stops it". The generated block Commands of `README.md` is made anew after R3
- `test:` `go -C factory test ./cmd/factory -run TestRegisterOnInstalledPackage`: the golden pins the ordinary command's whole text (see it red with T1.1 done and T1.4 not)
- `test:` `go -C factory test ./tools/pages_check`: the `about` has no colon, the entry its slots, the blocks are fresh
- the critic reads: the four pages whole against each other and against `levels` and `test-case`, which stay

### R2. The texts of the story's steps

- `owns:` `factory/data/assignments.yaml`, `free-stages.yaml`, `knowledge-keys.yaml`, `factory/docs/knowledge.md`, `factory/docs/free-request.md`, `factory/tools/free/stop_test.go`, `factory/tools/rows/story_rows_test.go`; and `factory/tools/free/story_walk_test.go`, which R3 has let go by then (R3 lands before R2 is cut)
- net code lines: 0; tests about +10
- texts: T2.1, T2.4, T3.1 to T3.6, T4.1 to T4.4, T5.1 to T5.6, T6.8, T6.9, T7.1, T7.2, T7.4, T8.1, T8.2, T9.1, T11.1 to T11.5, TP2, TF2, D12.1, D12.3, T12.1 to T12.4 and of T12.5 the two documents with generated tables, made anew by `python -B forge/tools/product_docs.py`
- `test:` `go -C factory test ./tools/free ./tools/rows ./tools/knowledge`: `TestShippedStoryWalk` walks a whole story over the shipped texts, the second reading of the plan in it, no slot left open; each step writes only its sections; the lifted stop; the free goldens unchanged. The changes to the tests: part three, section 4
- the critic reads each changed row whole, as its performer; of the free request's rows only `part_answer` and `part_safety` differ; the builder prints each changed row whole and reads it as its performer, and gives its bytes before and after

**DoD of all three:** the texts of the three parts and TF2 stand; the change checks of their sections 1 are answered; no Cyrillic and no word of a product, a language or a runner in what is added; `docs:` answered; CI green on the pushed branch.

**Need a live run to prove** (a wording's effect is unknown until the pass the owner orders): items 2 to 7, 9, 11, 12 and F2. To read there: the time and reply between a repeated stop and its `resumed`; the `--chain` print against the judge's row 5; `left out:` in the source rows; blocked results with their cases and tests; writes outside; whether a list of questions still came with the report; for the rest, parts two and three. Item 1: one start by the ordinary command with a request for a whole feature, stopped after the start: the `start` row holds no `flow`. Proved without a run: C3.1 to C5.2, T8.1.

## 5. Forks, all ruled

**F1, the Lead: (a).** The bullet on shared tools (T9.1) stands in `part_safety`, the one row every step of every request gets: one home, and the free request that runs the same installs is guarded; about 75 words a brief.

**F3** fell away: the size of the code is a guide. **F4, the Lead:** a critic of the plan, part three.

**F2, the owner: (a), W-911CWD.** The open questions are asked at the end of the check, by the critic, as one message, before the report is written; today they come once, with the finished answer. What it means for the person: while they are away there is no report until they answer or say `without`; what comes up later still comes with the report, by the road there is. In a night run nobody is asked: the end of the brief tells no way to ask, and the questions stay `Open question:` rows for the report. With no open question nothing is asked. A cut after the asking: the question stands, and the reply goes to the critic's step, as any step's. Text **TF2**, `critic`, after the closing-row sentence: " Then take the live `findings` rows that begin `Open question:` and whose answer could change a result, a bug or the verdict. When the end of this brief tells how to ask the person, ask them all as one question, once, numbered, each with its answers, but for those already answered or left undecided above, though nothing of yours rests on it: the tester has one return left, and it takes findings and answers together. When the reply comes, write what it changes as findings with `send_back` that name `question <n>`; what they did not decide stays open." And there, old: "A question nothing rests on is one `findings` row", new: "A question of your own that nothing rests on is one `findings` row". `docs/story.md` (R1), The check and the one return: "Before the return you are asked, in one message, the questions left open so far whose answer could change the result." `story_report`, step 5, add after "none that a source or a reply settles.": " A question put to the person before the report, which they left undecided or went on without, is no entry: it stands in the report and in the list of questions as open, with what waits for it. One that nobody was asked, for nobody could be, is an entry." (Else the same question comes back with the report and the round is paid after all. The price: `status` and the dashboard, which read `save.json`, do not show such a question.) `START.md` (R1), second bullet, old: "The questions that held nothing up come once, as one list, with the finished answer;" new: "The questions that held nothing up come once, as one list, with the finished answer (in a story, most of them come in one message at the end of the check, before the report);".

## 6. Small choices closed, readers, trail

**Closed:** the ordinary command does not mention the story. A requirement the person agreed to is changed at the plan step by a question only; one added there is named in the report, and the whole list is not shown again at the second stop. `left out:` goes into `what`, which the stop shows already. `proves` is a list beside `then`, not words inside it: an expected result's text is compared to follow a revised check, and an id in it would free its results whenever a requirement is revised. `requirements` of a check stays, for the gate and the dangling references read it. The blocker is an expected result, not a bug, by the order of the tester's work. No closed list of the old factory is taken but the word `blocked`.

**Edges of the trace:** several requirements in a check: `proves`. One result for two: an entry with two ids. A requirement with `not_checked` alone: word `not checked`. A revised check: results follow while `what` and the text at place k stay; a text moved to another place is asked a new result, as today; `proves` revised alone frees nothing. An old record: loads, prints as before; its checks are asked for `proves` when revised. No autotests, cases only: the link's `why` or "by hand" stands in the assert's place. A person's check: `not proven` until the result comes, with its `why`. A requirement ended while a check names it: the ask `refs` names the check, as today.

**Readers** (the Lead's list, and a Grep over `factory/` and `forge/tests`, `forge/tools` of the branch):

- `record-schema.yaml`: `rows.ReadSchema`, `record/*`, `story_gate.go`, the `%(form)s` slot, `story_rows_test.go`: changes in R3; fields are added, none renamed.
- `Trace`, `Outcomes`: `record_cli.go`, `story_gate.go` (results, reds), `trace_test.go`: the first cell is narrower where `proves` stands; `Outcomes` puts `blocked` before the other words.
- `craft-pages.yaml`: `host_adapter`, `collect.go`, `pages_check` and their tests, `free/record_test.go`, `rows/walk_check_test.go`, `docs/craft-pages.md`: unchanged, no key, name or title moves; the golden in R1.
- `assignments.yaml`: `free/{ask,run,brief,stop}.go` through `rows/assignments.go`, tests of both, `docs/free-request.md`: no kind, slot or `lines` moves; one performer row is added and one `part_stop` row changes its stage (part three); tests render from the shipped rows.
- `automate.md`, `test-code.md`: the page feed, `collect_test.go`, `pages_check_test.go`, `golden.json`: unchanged, read by name.
- `START.md`, `README.md`, `docs/*`: `cmd/factory` tests, `install`, `test_install_smoke.py`, `product-docs.json`: unchanged, read by name; the block Commands in R1.
- `measure/mybooks/seeded/`, the arms' prompts (a story arm calls `qa-story`, a request arm `qa-factory`): outside this spec; the Lead looks before the next pass.

Hits in `forge/archive` and `forge/specs` are records. **Who else orders the same act:** the wait at a stop: `command_text` step 5 of every question, T2.1 adds which words count. A case per check: the gate `cases`; T5.1 asks it of a blocked result by text.

**States:** a source with no `left out:` is read as not said, never as nothing. `save.json` absent or cut: its gate, unchanged. `--chain` on a record with no requirements prints the zero counts; on one that cannot be read, the refusal `load` gives today.

**Trail.** Read whole: every file of the dispatch's `given:` but the two large data files, the page `report`, `stop_test.go`, `story_walk_test.go`, `record/{trace,story,edit}.go`, `trace_test.go`, `story_rows_test.go`, `pages_check/run_test.go`, `ROLES.md`. In part: `assignments.yaml` (the story's rows whole), `craft-pages.yaml`, `free-stages.yaml`, `record-schema.yaml`, `fields.go`, `ask.go`, `run.go`, `docs/install.md`, part A section 1; of the old factory the "Traceability" lines and the head of `traceability.py`, not `blocked_by_check`. By search: the record and briefs of thin4-story-2, the rows file and replies 1, 2, 5, 7 of thin4-story-1. Not opened: the seeds, transcripts, `record_cli.go` beyond its call of `Trace`, the owner's rows whole. No shell: no test was run; every line count and price not marked measured is an estimate (to count lines: `ROLES.md`, builder).
