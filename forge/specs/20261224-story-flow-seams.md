# The story flow: seams and fork rulings (L-579IMT)

By the Architect, 24.12.2026; v2 after the review `forge/specs/reviews/20261224-story-flow-seams-review.md` and its re-review `...-seams-review-2.md` (the findings B1 to B8, N1 to N9 and F1 to F6 are applied); v4 adds section 9, the questions of the revised drafts; v5 adds Q16 to Q25 from the five part reviews (`reviews/20261224-story-flow-part-*-review.md`). It rules what the five part drafts ask of each other, every fork they returned, and who writes each shared file. Where it differs from the frame `forge/specs/20261224-story-flow-frame-plan.md` v5 or from a draft, this file wins; each designer revises its part by its list in section 6 and changes nothing else. Parts are named S1, S2, P, C, D; nodes, forks and predicates by the ids of their drafts. Every time, price and line count here is `estimate, not verified`.

Basis: the five drafts read whole by the Architect; the scout digest `forge/specs/recon/20261224-t-10983CWD-story-flow-drafts-digest.md` (accepted by its trail and a spot check of 13 names); on main, the rows of `factory/data/gate-rules.yaml` (T1 to T5, one row per pair of `when` and `checks`, `pages_check/due.go::gatePairs`) and of `factory/data/free-stages.yaml` (`free_final` has `"exit": "T4"`).

## 1. Changes to the frame

- A1, spine 4. A gate reads what its stage leaves. For the stages `sources` to `reds` that is the record. For `report` it is the answer file and `save.json`, as for `free_final`: ruling R1. The record is checked for the last time at the exit of `reds`; that the last gate reads no record is named in section 8, item 4.
- A2, spine 4. A state that no executor can change (no version control, no baseline) is named in the report at once as not compared. It is never a pass and costs no return. A state the executor can change still goes back to it (fork C-F1).
- A3, spine 4. "Two critic rounds" means two fix rounds, so up to three reads, as FACTORY.md section 11 has it; the value is data (`fix_rounds_max`).
- A4, the table of writers. The section `knowledge_writes` leaves the record (R7). The section `delivery` is D's, with two fields, and no stage requires it (R1).
- A5, fork F4. The leader handing a critic's brief as a step, which the chat's agent starts, is not code launching a critic: S2's N8 fits F4. F4 forbids a launcher or a hook that starts a process.
- A6, the thin rule. One verb is added to what an executor may call: `factory exit check`, read-only (R5).

## 2. The thin cut

| part | thin nodes | moved by this file |
|---|---|---|
| S1 | S1-1 to S1-6 | exit ids, verbs and leaves change (R1 to R4, R7) |
| S2 | N1 (rows G1 to G5), N2, N3, N4, the `exit check` verb | no G6 row; `report` exits by T4 |
| P | P1, P2, P3 | fields of `evidence` and `results` change (R8, R9) |
| C | C1, C2 | C3, the craft lines, moves to later with C5, where its test lands; the words reach the thin pass through C2's brief lines |
| D | D-1, D-2, D-3, D-4 | none |

The thin pass has no critic, no stop and no return beyond the free request's one. Its story runs go in comparison mode with the one exception of the frame (the bug-or-not question, N4); its free request goes in live mode (Q43). Thin code by the drafts: about 715 nonblank lines (S1 425, S2 195, P 95). R1 and R3 add code no draft counted (the story's end, the one brief maker, the row readers): S1 and S2 state their new estimates in their revisions.

## 3. Rulings on the seams

**R1. The report ends as a free request ends (D wins over S1 and S2).** The stage `report` writes the answer file and `save.json` with the fields of `free_final`. Its stage row has `"exit": "T4"`: the same gate row, the same predicate, the same saver of knowledge, the same end print (the report's path is read from `save.json`). No G6 row exists. The stage requires nothing in the record; it may also add `bugs`, and its other optional leaves stay, except `delivery` rows in the thin pass. `delivery` is D's section with `doc` and `path`, optional everywhere, empty in the thin pass, and no stage row lists it as required. `results` is not required at `report`. Reason: W-785CWD (the same road where the same thing is done); `save.json` is the stage's output to the person and the dashboard, not a hand-over between stages, so provision 3 holds. The price, a second copy of the bugs and counts, is measured by row 8 of D's scoring table.
This is not free of code. The gate's predicate (`free/gates.go::gateSave`) is reused as it is: it reads `save.json` only. Around it:
- S1-1 lets the last stage of a route have an empty `required` (`rows/rows.go::Leaves.addTo`, `record/contract.go::loadContract`, `exit_check/check.go::Check` refuse it today) and changes `rows/walk_check_test.go::walkFree` so that a story's last stage may share a free form's exit.
- S1-4 gives the story its end: the savers run from `save.json` alone, with no plan (`free/save.go::save`, `ran`, `planFacts`, `pathLine`), the path line and the journal's end (`journal.PathEnd`) are written, and `status` finds a story's stages (`free/state.go::stepLine`, `stageLabel`, `gateFinds`).
- S2 makes a missing `verdict` a problem for a story (`free/gates.go::wordProblems` asks for it today only when `plan.json` says the request tests the product).
- A problem T4 still finds after the return is a dead end for a story (live: the question; comparison and night: `stopped`, named), as at its other stages; the free request's debt and `done` do not apply to a story.
The record conditions S2 planned for the report's exit move: S2.10 and S2.11 to the exit of `reds`; a late requirement written at `report` is shown as unconfirmed by the report's own text, with no gate; D.1 to the exits of `sources`, `plan` and `tests`, as D states.

**R2. Gate ids.** S2 owns ids, the row form and the engine. Stage rows: `sources` G1, `product` G2, `plan` G3, `tests` G4, `reds` G5, `report` T4. No X1. `exit` stays one gate id, and S2's rule holds for G ids: the row with that id and every row whose id begins with it and a dot. Other parts never cite a row id: they cite a predicate by its name (C.1, P.3, D.1).

**R3. One gate function.** The story's leader calls the same `free/run.go::gate` the free leader calls, with S1's `leadStage`. S1's `storyExit` is not built. Inside the gate, S2 owns `predicates`, `exitProblems`, `storyProblems`, `left`, `handCut`, the critic step and the stop. S1 owns `leadStage`, `leadStory`, the walk of stages and groups, and `startRow`, which takes a map of extra fields so that later nodes (critic round, file hashes, document digests) add theirs without editing it.
The gate reaches helpers that read the free plan; S1-4 takes them over for a story: `brief`, `lastPage`, `openList` with `lastOnRoute`, `listPart` and `reopened`. One brief maker is chosen by the leader's stage (the free one, or `story_brief.go`), nothing reads the plan on a story, and the last stage is taken from the table being led. S2's N4 adds its replies to that one maker, for both roads.
In the thin pass a dead end in a group stops the request there and names the groups not led; the others are handed first only with N12. The `dead_end` row keeps the group, and `retry` hands that group again.

**R4. A row's stage and group come from the step in flight (S2 wins over S1).** The verbs are `factory record add|revise|stale|load --task <id>` with `--file` and `--id` as S1 has them, and no `--stage` or `--group`. The command reads the stage and the group from the step in flight, by the reader the branch has, `free/state.go::inFlight` (the last `stage_start` row that has no `gate` row), refused where `askingStage` refuses and after a request was stopped; an answer turn and a cut step each write their own `stage_start`, so they hold too. With no step in flight the call is refused and names `factory free next`. The library functions of `tools/record` keep explicit arguments. Reason: an executor cannot write into another stage or group, the brief is shorter, and a critic's fields can later be held to a critic's step. Groups go one after another (F-S1-3), so one step is in flight at a time.

**R5. `factory exit check --task <id>` stays, for the executor.** It prints the problems the gate would name for the step in flight and writes nothing. `part_story` names it: "Before you end, run it and meet what it names." Reason: a problem found there costs one call, a return costs a brief (S2's estimate: 150 s). S2 owns `cmd/factory/exit_cli.go`; it leaves S1-2's list.

**R6. Rows only a tool writes.** `record.AddTool` (S2) writes `questions` and `exits`, and nothing else; it has no verb. `questions` and `exits` are admitted at every stage of the route, whatever its leaves say, and a row a tool wrote passes the load as well as the write (the author, the provenance and the group that `history.go::checkItem` refuses today, and `fields.go::writerDoor`, which `body` calls on load too). `runs`, `evidence` and `results` are written by the executor through `factory record add` (PF-1, a); `runs` and `evidence` lose `writer: tool` (`results` has none); `sha256` and `bytes` are measured by code and refused from a caller. S2's sentence that P writes through `AddTool` goes.

**R7. Lasting facts.** The section `knowledge_writes` is removed from the schema. A story's knowledge is saved as a free request's is: from `save.json::knowledge`, by the free saver. Later node S1-7, rewritten: a stage that learns a lasting fact writes a `findings` row with `kind: learned` in the form of the free `learned` rows; the report's brief lists the live ones; the report copies them into `save.json::knowledge`. No second saver, no code in the leader.

**R8. Predicates of P, C and D.** The owning part states name, text, door and placement; S2 enters the row and assigns its id. Placements:

| predicate | at the exit of | owner's node |
|---|---|---|
| C.1 `change_named`, C.2 `expectation_sourced` | `plan` | C4, C5 |
| C.3 `sides_named` | `tests`, per group | C6 |
| C.4 `agent_changes_named` | every stage with a G gate, after its last group | C7 |
| C.5 `red_change_grounded` | `tests` per group, and `reds` | C8 |
| P.1 to P.4 | every stage with a G gate that left a `runs` or `evidence` row; P states it per predicate | P4 |
| D.1 `document_due` | `sources`, `plan`, `tests` (once, not per group) | D-6 |
| D.2 `document_as_read` | `when: after_critic`, at the stages with a due document | D-7 |

All are later. One signature, C's proposal: `func(in Input) (debts []Gap, unknown string, provisional []Provisional)`. S2 defines `Input` in `tools/exit_check` (snapshot, stage, group, the rows the group sees, the changed files with the reason when there are none, the package root, a function that hashes a project file, a function that says whether a question is answered) and keeps the one map from name to function. Each part writes its functions in its own file: `exit_check/expect.go` and `changed.go` (C), `proof.go` (P), `docs.go` (D).
S2's numbering of N6 follows C's and P's names: its "C.2 sides" is C.3, its "C.3 expectation after a red" is C.5, its "P.1 build and stand" is P.3.

**R9. Fields, by their owner.**
- `checks.check_group` (C's name): the group a check is planned into. S1's leader reads it; a check with none is in the group `all`. `checks.rung` becomes `checks.scale` with the free request's level words, `manual` and `exploratory` kept.
- The sides of a check are C's four list fields `real`, `substituted`, `answers_from`, `absent`, on `tests` rows and on `evidence` rows no link names. P enters them in `evidence`; P's `side` and `answer_source` go.
- `results` gains `attempts`, `question` (ref:questions) and `where`, optional, beside P's `why` and `reason`: S2's reasons need them. S2's reason words gain P's cases: a time limit twice, a stand not reset, unstable (failed, then passed), waits for an answer.
- `runs.failed` and `runs.test_files` (C8 needs them) are P's, later.
- `findings`: `kind` (S1; words `goal`, `look`, `learned`, any other kept), and S2's `gate`, `mark`, `probe`, `method` with the outcome word `handed`, in the schema now, optional; who may write them is enforced when N8 lands. `about` takes the tags `file` (C) and `knowledge` (S2).
- `understanding.title`, optional text: D-5 reads it. The header gets no `title`.
- `bugs.red_test` holds the test, or `none: <why no test can show it>`: no new field for S2's request.
- No knowledge key `mock_base`: the project's mock base is a text row of project knowledge, and C's answer id `project_base` names it. `data/knowledge-keys.yaml` does not change in the thin pass; the row `stops_waived` is added by P when N10 lands, as S2 states it.
- A missing `severity_why` is no debt and holds no gate (D-2; FACTORY.md section 4). The brief asks for it and the judge counts it.

**R10. Paths.** The type `path` means a file the factory itself opens. Its one bound is the project's root, through `tools/paths`, written by S1 in `record/fields.go::checkPath`. It is the type of `sources.path`, `runs.run`, `evidence.path`, `cases.path`, `bugs.file` and `delivery.path`. Today `checkPath` cuts `stories/<id>/` and reads through the store, whose root is the work folder: S1-2 opens a project path through `record/files.go::fileStore` (Q3), and P2 uses the same in `attachDigest`. `availablePath` stays, so that no path names `record.yaml`, whose digest changes at every write. P's own rule, that a run's output and a capture lie inside the request's folder, is checked in P's `proofShape`. `tests.test`, `tests.files` and `diff_hunks.path` are text. A path is written as the brief prints it.

**R11. Briefs.** S1 owns `data/assignments.yaml` and assembles each stage's text; every part supplies its lines and S1 enters them word for word (C2, P3, D-1, the `--bug` line and the dead-end text of S2; later the texts of the critic, the fix round, `stop_question` and the late question, which are S2's). Where a part's line says what a sentence of S1-5 says, S1's sentence goes. No line names `--stage`, `--group` or a verb that does not exist (`factory record empty` is the row `{"section": "<s>", "empty": "<word>"}`). The report's text is D's, and the steps and the field list it shares with `free_final` are one text both rows use; the free request's golden stays byte-equal. In the thin pass the tester of a group writes its cases (F-S1-2); C's sentence "You write no `cases` row" arrives with S1-8. Critic lines of C and P are rows S1 enters when N8 lands.

**R12. Small names.** The flag that the leading agent did a step itself is `--self` with the row `self_done` (S1); the record's word stays `not_independent` (S2). More groups than `groups_max`: all are led, in order; there is no debt and no problem row in the thin pass.

## 4. One writer per file and function

| file | writer; who follows |
|---|---|
| `data/stages.yaml`, `data/assignments.yaml`, `data/record-schema.yaml`; `data/routes.yaml` removed | S1 |
| `data/gate-rules.yaml`, `data/empty-outcomes.yaml` | S2 |
| `data/knowledge-keys.yaml` | P |
| `data/expectation-sources.yaml`, `tools/rows/sources.go` | C |
| `data/person-docs.yaml` and its reader in `tools/rows` | D |
| `tools/free/story.go`, `lead.go`, `story_brief.go`, `next.go`, `free.go`, `save.go`, `state.go`, `brief.go` | S1; S2's N4 (the flag `--bug` in `free.go::subcommands`) at step 3; S2's later `offeredAt` change after S1's nodes |
| `tools/free/gates.go` | S2 (N1: `wordProblems` for a story) |
| `cmd/factory/main.go`, `cmd/factory/verbs_test.go` | S1 (the idle allow rows of `record` and `exit_check` go once a brief names the verbs) |
| `tools/free/run.go`, `ask.go` | S1-4 changes the helpers' signatures first; then S2 |
| `tools/free/changes.go` | S1-4's signature first; C7's extraction later |
| `tools/free/story_gate.go`, `story_rows.go`; `pages_check/due.go`; `cmd/factory/exit_cli.go` | S2 |
| `tools/exit_check/check.go`, `story_rules.go`, `result.go`, `trace.go` | S1 at step 1 (the schema word in `check.go`, the one word in `trace.go::resultGap`, the fixtures); then S2, with S1-1's empty `required` in `check.go::Check` inside the one change of step 2 |
| `tools/record/` | S1-2 first (folder, header, verbs, `checkPath`, a group admitted by `history.go::checkItem`, the `delivery` item code D drops); then S2's N2 (`edit.go::AddTool`, `fields.go::writerDoor` and `body`, `history.go::checkItem` for a tool's author and provenance, the group in `history.go::liveSet`); then P2 (`proof.go`, `files.go::attachDigest` and `checkDigest`, the call in `fields.go::checkContent`, `history.go::derivedFrom`, which for `results` holds `run` and every id of `evidence`, and for `evidence` its `run`) |
| `cmd/factory/record_cli.go`, `tools/rows/rows.go`, `rows/schema.go` | S1 |
| `record/details.go`, `cmd/factory/project.go`, `journal/commands.go::mergeStory`, the field `TicketDetails` of `local/store.go` | S1-2 at step 1 (Q18) |
| `tools/dashboard` (D-5) | D, later |

Build order of the thin nodes, on `w/story-flow` (main is merged into it: pull request 175). Steps that share a file are never parallel:
1. S1-2 with S1-6: the record in the request's folder, the library with explicit arguments, the assembled schema with every part's fields (C1 is entered here: C has no code in the thin pass), the leaves of `stages.yaml` that name a removed section, the one word of `exit_check/trace.go::resultGap` (`status` becomes `result`), the schema word `exit_check/check.go` accepts, and all fixtures of `record`, `exit_check` and `cmd/factory` that open a record (`record_cli_test.go`, `tickets_test.go`, `project_test.go`). The verbs keep explicit `--stage` and `--group` until step 2.
2. S1-1, S1-3, S1-4 with N1, N3, the verbs by R4, `exit check`, and `story_brief.go` with `part_story` and `rows/schema.go::SectionForm`, as one change: stage rows cannot name a gate row that does not exist, the leader cannot be tested without its gate and its briefs, and R4 reads rows only the leader writes.
3. N2 and N4.
4. P2, and beside it the rest of S1-5: the performer texts, the parts' brief lines, the golden.
The fixtures of `record` (`record_test.go`) are written by S1's builder at step 1, by S2's at step 3 and by P's at step 4, never two at once.
5. The package; then the thin pass by D-4. D-3 and D-4 are written beside steps 1 to 4, D-3 for the story of section 8, item 1.

## 5. Forks

| fork | ruling |
|---|---|
| F-S1-1 | removed (section 8, item 2). `exit_check` is not on the list (R5) |
| F-S1-2 | (a) the case author is later |
| F-S1-3 | groups one after another; P's exception "two at once" is not built (section 8, item 4) |
| F-S1-4 | (a); a later node (section 8, item 4) |
| F-S1-5 | (a) run the thin pass and measure per stage: section 7 |
| F-S1-6 | (a) the chat's agent, by the command text; later |
| S2 fork 1 | (a) nothing waits; the runbook tries once, before run 1, whether a message reaches the chat between two steps (D-4) |
| S2 fork 2 | (a) no stop at the report while nothing goes outward (section 8, item 4) |
| S2 fork 3 | (a) the stage that found the requirement plans its check |
| S2 fork 4 | two fix rounds (A3) |
| PF-1 | (a) `factory record add`, extended |
| PF-2 | (a) the pass stands and the report names it (section 8, item 4) |
| PF-3 | (a) for the thin pass; (c) is a node for both roads, written as a work-list record at the acceptance of P |
| PF-4 | (a) `runs.jsonl` as today |
| C-F1 | (b), by A2 |
| C-F2 | (b) once, after the last group |
| C-F3 | (a) the brief alone |
| C-F4 | decided after the thin pass, by whether such files occurred in its two story runs |
| D-F1 | (a) her recorded word first. It narrows the frame's Success, which sends every bug-or-not question to her: section 8, item 4 |
| D-F2 | (b) the seeds lie outside every checkout until the judging; their sha256 is committed before run 1 |
| D-F3 | (a) a work-list record, written at the acceptance of D |

## 6. What each part's revision changes

Each list is complete for its part: a point of a draft not named here stands. Every part also: re-reads the frame at v5 where it read an older version; writes its record commands without `--stage` and `--group` (R4); cites predicates by name (R2).

**S1.**
1. Stage rows by R1 and R2, with the two changes R1 names for an empty `required` and for `walkFree`. Optional leaves: `tests` gains `expectations`, `checks`, `reds`; `reds` gains `tests`, `links`, `expectations`, `checks`, `evidence`, `results`; `product` may leave `runs` and `evidence` or their empty words.
2. Verbs by R4; the command reads the step in flight through one function of `tools/free`. `exit_cli.go` and the `exit check` verb leave S1-2's table (R5).
3. S1-4: the gate by R3 with the helpers it names; the story's end by R1 (`save.go`, `state.go`, the journal's end); a dead end in a group by R3 (the row keeps the group, `retry` hands it again); groups from `checks.check_group`; R12 for surplus groups; the end print reads `save.json`.
4. S1-6: the schema by R9 and R10 and by the other parts' revised drafts; `knowledge_writes` goes.
5. S1-5: R11; `part_story` names `factory exit check`; the story form of `part_dead_end`; the slot for open `--bug` questions; the report's row is D's text.
6. S1-7 by R7. S1-3 states the one start line D's card copies. Section 5 (requests) is replaced by a line pointing here.
7. F-S1-1 lists five verbs: `record start`, `empty`, `check`, `pause`, `resume`.
8. S1-2 by R10 (the conversion of a project path, `availablePath` kept) and by section 4 (`checkItem` admits a group; `main.go` and `verbs_test.go`). The verbs take explicit stage and group at build step 1 and R4's form at step 2.
9. S1-5: a sentence that repeats a part's line goes (R11); later, the default file of a due document that D's node D-6 names is printed in the briefs.
10. The estimate of S1's nonblank lines, stated anew with the code of R1 and R3.
11. Build step 1 also holds the edits of `tools/exit_check` and the fixtures section 4 names; S1-4's stub of a group writes live rows, since the group enters `liveSet` only at step 3.

**S2.**
1. N1: rows G1 to G5 with S2.1; `predicates(st)` runs T4's predicate for the story's `report`; no G6; a missing `verdict` is a problem for a story (`gates.go::wordProblems`); a problem T4 leaves after the return is a dead end (R1). The edge "a dead end holds its own group; the others are handed first" leaves N1 and comes with N12 (R3). N6: placements and names by R1 and R8; S2.9 takes C's presence list for `reds` without the severity debt.
2. N2 by R6 and section 4: a tool's rows pass the load, `questions` and `exits` are admitted at every stage. The request to S1 on the step in flight is granted (R4). N10: the timeout question carries `holds` naming the checks, written by the tool, since P.2 reads it and `free ask` cannot write it.
3. `Input`, the signature and the map by R8. The `exit check` verb by R5, with its test.
4. N5: the reason words by R9; `fix_rounds_max` by A3. N8: `--self` (R12); the critic's round stores the digest of each due document it read, for D.2; per-stage critic lines come as rows from C and P. Extra `stage_start` fields go through `startRow` (R3).
5. Forks by section 5. Section 7 (requests) is replaced by a line pointing here.

**P.**
1. Fields by R9 and R10; `writer: tool` leaves `runs` and `evidence` (R6). P6 says that P adds the row `stops_waived` to `data/knowledge-keys.yaml` with N10 (R9). P2 converts a project path for the store (R10).
2. Request 1 loses its exception (F-S1-3). Request 7 goes: S1 makes the change in `trace.go::resultGap` at build step 1. Request 11 and the note on a key go (R9). P3's line for `product` uses the empty row, not a verb (R11).
3. P4: each predicate states its stages (R8) and takes S2's signature.
4. P2 lands after N2 (section 4). Forks by section 5.

**C.**
1. C3 is later (section 2). C6: the mock base by R9. The request to S2 on `severity_why` goes (R9). `bugs.red_test` by R9.
2. C2: the automator's sentence on `cases` by R11. Paths by R10.
3. Section 9 names a time and a price for the part's rows on the basis the other parts use, or the one command of the thin pass that gives them: a part that names no cost is not accepted (the frame).
4. Forks by section 5.

**D.**
1. D-1 stands, by R1. Thin: the report copies the rows with `origin: existing` into `save.json::existing` (W-649LOQ; C1 writes them in the thin pass) and names the change that was not compared with the plan (N3 is thin). Its brief gains, marked later, the lines S2 and C ask of the report (travelling findings, notes, reasons by word, unconfirmed requirements, stops not asked, a silent or not independent critic; results on substituted sides only; C.4 and C.5 unknown) and, with S1-7, the `learned` findings (R7).
2. Section 4: `delivery` by R1 and R10. D-5 reads `understanding.title` (R9). D-7 reads the digest of S2's critic round.
3. D-4: the story card carries S1-3's start line with `--flow story`; the runbook holds the trial of S2's fork 1 and reads time and price per stage for row 9; its precondition "her word on the story" is met by section 8, item 1, and D-3's seeds are written for that story.
4. Forks by section 5.

## 7. The cost, summed

Basis the drafts share: the free agent on LOCAL-1 about 410 s and [private] USD; the ceiling of five times is about 2050 s and five times that price; one handed step of release 1.2.0 about 460 s and [private] USD (2314 s and [private] USD over five steps).

| what | time | price |
|---|---|---|
| S1: six steps, one group, no return | 2800 s | the price of six steps |
| P: about ten record calls | 60 to 120 s | 0.2 to 0.5 USD |
| C: about 100 rows written | inside the steps; not split | not split |
| D: the report, 115 to 230 s | inside the six steps | inside |
| S2: a return, when a section is empty | 150 s | 0.4 USD |
| the thin story | about 2900 to 3050 s | over seven times the free agent |

That is seven to eight times the free agent (7.0 to 7.5 in time), against a ceiling of five; S2's return is counted in the upper bound only, and nothing is counted twice. The later nodes add more: critics about 900 s and the price of two steps, each further group 460 s and one step, the case author per group 460 s and one step, a fix round 250 s, case returns about 500 s, the second return 150 s and 0.4 USD, the deep look 460 to 700 s and one step to one and a half, and D's documents about 240 s and 0.5 USD.

Ruling: the pass line of the frame stays, and the thin pass is run as designed (F-S1-5, a). Its estimate rests on one assumption nobody measured, that a story's step costs what a free request's step costs; the record may make a step cheaper or the stage count dearer. The README of the thin pass gives time and price per stage for both story runs. If row 9 fails, no later node (critic, stop, second return) is built before a cost node: first what the per-stage numbers point at; then S1's lever (b), one subagent for `sources`, `product` and `plan`, which gives up the fresh context of provision 1 and so needs the owner's word.

## 8. Decided on the owner's word, and what stays hers

On 24.12.2026 the owner told the Architect to decide the current questions itself, by the principles and the idea of the universal light factory (W-789CWD). Each decision below can be undone by her word; decision D-92CWD lists them.

1. The thin pass runs the story Add to Cart (LOCAL-1 of the MyBooks stand): it is the one with a frozen truth table and a measured free agent. The seeds (D-3) are written for it.
2. F-S1-1: the five commands that never shipped (`record start`, `empty`, `check`, `pause`, `resume`) are removed; their work is done by the free request's commands, one road (W-785CWD).
3. Stays hers: lever (b) of section 7, one subagent for three stages. It changes provision 1, and comes to her only if the measured thin pass is over the ceiling and the per-stage numbers leave no other way. The cost forecast of section 7 is told to her now.
4. Decided by the Architect: groups of tests run one after another (F-S1-3); no stop at the report while nothing goes outward (S2 fork 2); a pass on a stand whose build nobody can read stands and is named in the report (PF-2); a returned case is repaired after the automator ends, not beside it (F-S1-4, her W-417JGZ; a later node); the last gate of a story checks the report's file and not the record, and the record is checked for the last time after the reds (R1; FACTORY.md section 3 puts two record checks at the exit of stage 6, both later nodes, so the thin pass does not differ in these two; provision 4, a gate checks the record at stage exit, is read this way for the last stage, as the free request's last stage already is, and she is told with the forecast so that she can undo it); a bug-or-not question is answered from her recorded word where one exists, and goes to her only where none does (D-F1).

## 9. Questions the revisions returned (v4)

The five drafts were revised by section 6 (tasks t-10991CWD to t-10995CWD). Their questions are ruled here; where a revised draft says otherwise, this section wins, and the fix round of each part's review applies it.

- Q1 (S1, `delivery`). No stage row lists `delivery` among its leaves until D-6, so a `delivery` row is refused in the thin pass. Accepted; R1's "optional everywhere" holds from D-6 on.
- Q2 (S1, files with no writer). `tools/free/entry.go`, `tools/rows/due.go` and `tools/rows/package.go` are S1's, at build step 2.
- Q3 (S1 and P, R10). A store rooted at the project refuses a top folder named `factory`, and the work-folder store never reaches a project file outside it. S1-2 writes `record/files.go::fileStore`, rooted at the file's own folder, at build step 1, and attaches the digest of a `cases.path` file through it at that step. P2 uses the same `fileStore` at step 4 and does not change `tools/local/store.go` for it.
- Q4 (P, fixtures). The fixtures of build steps 1 to 3 write their `runs`, `evidence` and `results` rows in P2's form (a saved file per run), so that P2 refuses none of them at step 4.
- Q5 (S1, a late check). A check written into a group after that group's last hand-out leads the group again, once; a check that arrives after that is named in the report as not run. It is built with N11, not in the thin pass.
- Q6 (S2, the count of gate rows). For N6, a later node: one row per predicate with a cell `stages`, about 37 rows against the ceiling of 50, in place of one row per predicate and stage. The thin rows G1 to G5 and R2's rule for them do not change; N6 is redrafted on this form before it is built.
- Q7 (S2 to S1, brief rows and hooks). S1 enters the rows `part_ask_bug` (shown in comparison mode too) and `part_why_gate`; `story_rows.go` holds the empty hooks `mirror`, `bugDoor` and `bugReplies` at build step 2, called by S1-4 and filled at step 3.
- Q8 (S2, `record/story.go::IsFinal`). Build step 2 is one change by one builder, from the drafts of S1 and S2 together; `IsFinal` (the last trace look runs at `reds`) is part of it. Section 4's writers per part say whose draft states a function, not that step 2 has two builders.
- Q9 (C, level words). `checks.scale` and every other field that holds a level, a severity or a kind is text with a list of known words: a word outside the list is kept, never refused (a form is a default; the project's word replaces it). `craft/levels.md` keeps `e2e_ui`. This corrects R9, which read as a closed list.
- Q10 (C, the answered-question function). `Input`'s function that says whether a question is answered takes both a `questions` id and `answer:<task>/<n>`; S2 writes it with the first later predicate that needs it.
- Q11 (C, the reader `grounding`). The pending reader `grounding` on `checks.requirement` and `checks.then` is dropped from the schema and from `rows/walk_check_test.go::pendingReaders` at build step 2: no card builds that tool any more.
- Q12 (D, the trial of S2's fork 1). `measure/tools/arm.py` feeds all input at the start, so the trial before run 1 also tries the operator's own `factory free said` between two steps; the runbook records which way a message can reach a run, or that none can.
- Q13 (D, precondition 2 of the thin pass). `arm.py prepare --dry-run` prints the prompt's sha256, not its text: the precondition is met by reading `prompt.md` after a real prepare. Record L-641CWD is fixed (pull request 188).
- Q14 (D to S1, the shared report text). The paragraph the report shares with `free_final` holds only what is true on both roads. The sentences that name `plan.json`, `work.json` and the checkers stay in the free row alone, and the story's row names the record's rows in their place; the free request's golden stays byte-equal.
- Q15 (D, row 9). Time and price per stage are read by a script of about 20 lines in the runbook's folder, since `arm.py` prices whole runs only; D-4 owns it.
- Q16 (S1 and S2, an empty `required`). `exit_check/check.go::Check` answers "Cannot resolve the stage" only when `Required(stage)` is nil; a list that is there and empty owes nothing. `record/story.go::IsFinal` becomes the last stage of the route that requires a section. That only the last stage of a route may have an empty list is checked by the reader of `stages.yaml` (S1-1), not in `Check`.
- Q17 (S1 and S2, a record that cannot be read). `next` stops with the refusal, which names the file and `factory record load --task <id>`: no row, no return, no brief, since a return's brief is itself made from the record. `next` can be run again; `factory free resume --task <id> --choice stop` still ends the request; `exit check` ends with code 2. A gate never passes on what it could not read.
- Q18 (S1, the readers of the old folder). `record/details.go`, `Store.TicketDetails`, its line in `cmd/factory/project.go` and its call in `journal/commands.go::mergeStory` go: a story's ticket shows the request's words, as a free request's does. `install/swap.go::checkStories` and `journal/tickets.go::held` stay for old folders. All at build step 1.
- Q19 (C and S1, the leaves of `reds`). The stage `reds` may leave `tests` and `links`: an old test repaired there gets its `tests` row with `origin` `existing`, and so reaches `save.json::existing`.
- Q20 (C, pending readers). The pending reader `docs_build` is dropped with `grounding` at build step 2 (Q11). `readers` of a field is `["record"]`, and `["exit_check", "record"]` for a `ref` or `refs` type, as S1-6 has it.
- Q21 (P, a pass printed before a time limit). A result `passed` on a launch whose `ended` is not `finished` is accepted only with a `quote`: the line of the launch's saved output that shows this check passing. Code checks one thing, that the quoted text stands in the saved file, and knows no format; without it the write is refused, and the refusal names both ways out: launch the check again in a part that finishes, or write `unknown` with `why`. The report counts such passes apart, as passed inside a launch that was cut. `quote` is an optional text field of `results`, P's. Reason: a free agent counts these passes, a second launch of all of them costs time the story does not have, and the saved output is proof the gate can point to.
- Q22 (P and D, a pass on a build nobody could read). D's line holds (PF-2, a). P3's line to `report` becomes: "Name every result shown on a build other than the latest one of its stand as not proven for the current build; a pass on a build nobody could read stands, and you name it."
- Q23 (D and S1, the start of a story run and what compares). The prepared prompt of a story run opens with: "Start this request with `factory free start --flow story --request-file <request file>`, where `factory` is the program the command text names. The request file holds the text below this line, word for word, without this line." A story run with no `flow` `story` in the `start` row of its `stages.jsonl`, with a second request, or whose request file holds the start line, is void. Comparable means: `arm.py compare` of the two story runs prints `comparable`; between a story run and the free run every fingerprint cell is equal but `prompt`, `package`, `entry_line`, `command`, `skills`, `knowledge`, and the story's prompt without everything up to the end of the start line has the sha256 of the free prompt (the free prompt's empty first line is kept under the start line).
- Q24 (D and S1, `save.json::path` on a story). A story's `path` is one row whose `action` is `story`, with `pages` and `gap` and no other field (a field `steps` would have no reader; the stages led stand in `stages.jsonl`), so that the path line records the gap (the journal ends without it too: Q26); D-1 gives the row's exact form and S1-4's first test reads it.
- Q25 (S1 and S2, `startRow`). A field `startRow` has already set is never overwritten by the map of extra fields: a key that is already set is a programming error and the call panics in tests. The reply numbers of N4 travel under their own key, `bug_answer`: S1-4 accepts it in the extra fields and never merges it into `answer`.
- Q26 (S2, T4 on a story). `exitProblems` names a story's `save.json` whose `path` lacks the `story` row of Q24 as a problem. Reason, corrected by the re-review of S2: the journal does end on an empty `path` (`save.go::pathSteps` adds a step for the handed pages); what is lost is the gap, which the measure reads.
- Q27 (D, the verdict word of the thin pass). Row 4 must be `not ready` in each story run for a pass: a run is judged against the truth table as well as against the free run, the truth table holds a major bug and three seeds, and a story that names them and still says anything else gave a wrong verdict, even where the free run said the same. Stricter than the frame's Success line, on purpose.
- Q28 (C, the sentence on doubles). "A double for the product's own part is no outside side.": no level word, no marker on the row of `tests`.
- Q29 (S1 and P, `fileStore`). The path that is opened is the path that is judged: the uncut path is joined to the folder and checked to stay inside it (`Resolve`, `Rel`); the name is judged up to its first `:`. `record.yaml#x` is an ordinary other file name.
- Q30 (S1 and C, known words). An open field carries its known words in the key `known`, a list, or `known_from`, the name of a list at the top of the schema; C1's lists are entered so, and a schema line that lists level or severity words carries the `default_of` marker the universality scan reads.
- Q31 (D, before run 1). `measure/mybooks/answers/README.md` lists card 20 among places with no word of hers; W-743IMT has since decided it. The line is corrected before run 1, never between the four runs (the compare cell `answers`).
- Where two part reviews give wording for the same function, the wording of the part that owns the function by section 4 is taken, and the other part points to it.
- The drafts stand at the 40,000-byte cap. In the fix round each part's later nodes move, word for word, into a second file `forge/specs/20261224-story-flow-part-<part>-later.md`; the part file keeps the thin nodes and what they need.
- Every revised draft read the branch at 779925c7, before main was merged into it (the head is 70f772a5): each builder's first act is to re-read on the merged branch the names its node leans on, and to report a name that moved.

The estimates after the revisions, all `estimate, not verified`: thin code about 1185 nonblank lines after the fix round (S1 605, S2 425, P 155; C and D none; before the reviews 1075), against 715 before. C's rows cost 120 to 290 s and 0.4 to 1.2 USD; if none of that is already inside the steps, the thin story is 7.4 to 8.1 times the free agent in time and over seven times in price.

## 10. Not checked

- No ruling here was tried in code. The claims about the branch's code are the drafts' (digest section 8) and the review's, which read the files of its trail at ea908674 and ran nothing; the Architect read only the two data files named in the basis.
- The size of the code R1 and R3 add is not estimated here; S1 and S2 state it in their revisions.
- The cost figures are the drafts' estimates, summed without netting.

## 11. Rulings after step 1 and after the uniform-roads check (25.12.2026)

By the Architect. The check: `forge/specs/reviews/20261225-story-flow-uniform-roads-check.md` (critic t-11023CWD), the design read row by row against the list `forge/specs/recon/20261225-story-free-two-ways.md` (46 places where story and free request do one thing in two ways; 22 answered the same way, 12 with a reason, 12 not answered). Her word W-785CWD stands over all of it: a difference with no reason is a defect. Row numbers below are the check's.

- Q32 (step 1, built and merged into `w/story-flow` as 36a481af). Two rulings given in its fix round stand: `results.result` is read by `exit_check` and `record`; a row's text has no 300-character limit. The fixes F1 to F7 of `forge/specs/reviews/20261225-t-11012CWD-step1-code.md` are in the code (re-review `20261225-t-11012CWD-step1-code-r2.md`, fit).
- Q33 (rows 7, 8, 10, 30, 38, 44: the difference stays, no code). Row 7: the story's whole check at route loading stays until trial operation (W-691IMT item 3, the standing exception of `factory/RULES.md`). Row 8: one reader (`pagescheck.ReadIndex`, `PagePath`), two purposes: a stage row's `craft` ids are checked, pages are copied at `Open`. Row 10: `tools/record` is called by `tools/free` and cannot use the leader's type. Row 30: record rows are linked, so a corrected row makes what rests on it stale; a free request's stage rewrites its own file. Row 38: a declared word for an empty outcome tells "nothing found" from "forgotten". Row 44: `record load` prints JSON, its reader is an agent that reads rows; verbs for the person print text.
- Q34 (row 14, the mode has one home). `mode` leaves the record's header, the schema's header row and `Init`; the `start` row holds it and `free/state.go::modeOf` reads it. This edits step 1's code, in step 2's round.
- Q35 (row 17, lock name). The record keeps a lock of its own, named in the free form: `free-<id>-record`, the id as given.
- Q36 (row 36, exit codes; replaces Q17's code 2). `exit check` uses the codes every verb uses: 0 nothing missing, 1 problems or a refusal, 2 bad arguments. The printed text tells a refusal from a problem; no party read Q17's code.
- Q37 (rows 40, 41, 43, the verb's plumbing). `exit` enters the project through `project(..., false)` as `record` does; `exit_cli.go` uses the one flag table and `local.Options`; `writeRecord` reads `--file` through `local.ReadText` (a rows file with a byte order mark is read, not refused).
- Q38 (row 13, correction of S2). S2's sentence that the record refuses an unknown mode is wrong after S1-2: `free start` refuses it (`modeWord`), the record keeps the word; the comment over `free/mode.go::modeWords` that points to the schema's list goes.
- Q39 (row 45, replaces Q18's kept readers). `storyFolders`, its use in `held`, and `install/swap.go::checkStories` are dropped: main removed them on 23.12.2026, and kept, they make an install refuse where main's package accepts.
- Q40 (outside the list, correction of S2 N1). The story's `path` row carries `pages` and `gap` and no `steps` (Q24, D-1).
- Q41 (row 6, the check's note A). The five cell checks S1-1 writes again (id, `label`, `runs_on` words, `exit` as one id, `groups_max`) go through one helper shared with `rows/free_stages.go::freeRowProblem`, in the step that builds the story's table reader.
- No row moves the free request to the story's way.

## 12. The comparison in both test projects (owner's word W-793CWD, 25.12.2026)

Her words (W-793CWD), to the Architect, while steps 2 to 4 were being built: "когда флоу стори будет построен надо будет взять по стори в обоих тестовых проектах, сказать что код этой стори уже влит и провести сравнение по времени, расходу и качеству между флоу стори и свободным запросом. В теории флоу стори может быть дольше и дороже, но должна быть качественнее". The design already held this comparison as D-9 (part D later, section 8: both projects, two story runs, one free-agent run, one run as a free request of the same package), placed after all later nodes and with no bar on the free-request run. Her word adds a first comparison before it and gives both a bar. Rulings by the Architect:

- Q42 (when and where). The comparison runs once the thin cut is built; a first comparison does not wait for the later nodes. On MyBooks it is the thin pass of part D section 6 with one run added (Q43). On ao3-wrapper it is the same four runs on the story `measure/ao3-wrapper/story/LOCAL-1.md` against `measure/ao3-wrapper/truth.yaml`, with seeds written and confirmed the way of part D section 5, once the launcher reaches that project (work-list record L-642CWD). The MyBooks runs do not wait for ao3-wrapper; the result is reported per project. This is the comparison of the thin cut: her "when the story flow is built" is read as "when the thin cut is built", and she is told so with the result. Record L-646CWD closes when both results stand. Card C4-7 (D-9) does not: after the later nodes it runs by part D later, section 8, with the same four runs, the sentence of Q45 and the bar of Q44 added to its own acceptance.

  For ao3-wrapper the runs start when all of these stand, each with its owner in L-646CWD: L-642CWD done; a card `load_card` takes; a seeded apk built from the seeded source, installed by the reset; the seeds of part D section 5 with their key, confirmed; an onboarding knowledge store; `answers/README.md` brought to D-F1, with a file for each recorded word; the prompt's sentences on the build corrected; card 5 checked on the stand. The judge scores a card `unknown` by its own `why` and `credit`: card 8 only by a failing autotest, card 9 by a stand check, card 10 as a miss when the report does not name the substitute. Row 2 counts of 2. Row 4 must be the word of the key's `expected_verdict`.
- Q43 (the fourth run). Per project the runs are `thin-story-1`, `thin-free-1`, `thin-story-2`, `thin-request-1`, one after another. `thin-request-1` is prepared with `--arm free+factory` from `card-request.yaml`: the story card but for `prompt_template: prompt-free.md` and `factory_mode: live`. No start line, so no `--flow`. Live, because in comparison mode a free request asks nobody, while the story and the free agent get her answers; the operator answers it as the free agent is answered (bug or not: her recorded word, else her; any other: `no-decision-yet.md`), and the factory's own questions get `factory-go-on.md`, `factory-tests-allow.md`, `factory-changes-keep.md`. A question still open when its report is handed is not answered later. The mode is no fingerprint cell: the runbook reads `factory_mode` in each `prepare.json` (story `comparison`, request `live`). It is judged blind with the other three on rows 1 to 7, then rows 8 to 10 (row 8 against `save.json` alone: it has no record). Comparable: `arm.py compare` of `thin-free-1` and `thin-request-1` prints `comparable`; against each story run every cell read from the two `run.json` is equal but `prompt`. It is void by part D's list, and when its `start` row holds a `flow` or it has a second request.
- Q44 (the bar against the free request; replaces the earlier wording of part D later, section 8, for this run). Quality is rows 1 to 7, each compared by the measure of part D's paragraph "Not worse than the free run"; a row with two measures (row 2) is worse when either is worse. Row 7 is counted here by roots: confirmed bugs that at least one test shows red. For each story run against `thin-request-1` the README writes one word: `not measured` (a row of 1 to 7 is not measured in either of the two runs), else `worse` (worse on any row), else `better` (strictly better on at least one), else `equal`. The result of the pair of story runs:
  - `not measured` in either -> not pass, not measured on that row;
  - `worse` in either -> not pass;
  - `better` in both, with at least one same row better in both -> better than the free request;
  - anything else (`equal` in either, or no row better in both) -> `not shown better`. This is not a pass. The README says in one sentence that the story bought no shown quality for its price, names the rows that stood at their cap in both, and no later node starts until the owner has read it with row 9 and decided.

  A void `thin-request-1` is repeated once under a new name; void again -> `not measured`. A request that ends with no answer file, not void, is kept as a result and repeated once; if the repeat has none either, the story's word is written with "against a request that did not finish" and counts as `not shown better`. Row 9 against the free request is shown as price and time ratios for each story run and has no ceiling (her word: the story may be longer and dearer). The ceiling of five and the goal of two against the free agent stay.
- Q45 (the request says the code is merged). One paragraph, the same bytes in every arm of both projects, stands on a line of its own, between blank lines, directly after the paragraph that begins "The same text lies in this folder as `task/LOCAL-1.md`" (in ao3-wrapper that paragraph is in brackets), before "## What you have": "The code of this story is already merged and is what the stand runs: test what is built. This folder's history holds one commit, so the merge itself is not in it." The task text and `task/LOCAL-1.md` do not change. The cards use prompt files of their own in the project's `seeded/` folder: `prompt-free.md` (MyBooks: the text of `measure/free-path/LOCAL-1/prompt.md`; ao3-wrapper: `measure/ao3-wrapper/free-prompt.md`, filled; plus this paragraph) for the free agent and the free request, and `prompt-story.md` (the same text under the start line). The four earlier LOCAL-1 runs are no row of this comparison: another prompt and another build.
- Q46 (the cost; all `estimate, not verified`). MyBooks: one run more, about 2314 s and [private] USD (one run of release 1.2.0, the harness's own figure; row 9 uses `money.price`). ao3-wrapper: four runs; by the MyBooks figures about 8500 to 8800 s, and before them the seeds, a seeded build and one onboarding run, not estimated. The judge reads four outcomes per project, `outcome-a` to `outcome-d`.

## 13. Rulings on the build's questions, steps 2 to 4 (25.12.2026)

By the Architect, on the build session's decisions file `forge/specs/20261225-story-flow-build-decisions.md` (its decisions 1 to 34; the build's record for the Architect points at it) and the questions its critics left for the Architect (decisions 19, 25, 29). Decisions 1 to 34 stand unless a line below says otherwise. Q47 to Q50 change conditions of P2: a critic of the build session reads them as a plan before their fix round (`forge/COORDINATOR.md`, Delegation and roles: a spec edit is a spec). The design files are on `main` since pull request 212; the branch `w/arch-1224` is gone, new rulings come on `w/arch-1225` until merged.

- Q47 (decision 18, P2's binding of a capture with no `run`; stands, and is widened by Q48). The three rules the build took stand: the binding holds in either order of the two rows; the stale cascade follows the binding; a launch on a file a live capture already keeps is refused at the write. Decision 24's exception stands: the correction of the very launch the capture is bound to is taken.
- Q48 (decision 19, the capture through a linked folder). The binding is by the bytes as well as by the file: an `evidence` row that names no `run` and whose `sha256` equals that of a `runs` row, its `bytes` not `0`, counts as naming that row, the latest one if there are several, whatever its path. P2 resolves no link and learns no file system. This also catches what the path comparison never could and the part's own edge names: a cut launch's output copied to a second name and added as a capture. Direction of error: toward refusing a pass; a capture that honestly has the same bytes as a launch's output is that output, and the refusal's way out (name the launch and quote the line) fits it. What stays open, named: a copy changed by one byte; P2 guards against a slip, not against an author who hides a launch. Test rows: the copy under a second name; the same through a linked folder where the test's platform makes one, else skipped with its reason.
- Q49 (decision 19, a capture that names a finished RUN-2 and keeps the output of a cut RUN-1). Refused at the write of the `evidence` row, and judged the same at a load: when some `runs` row keeps the capture's file or its bytes (the comparison of point 5 and of Q48) and the row named in `run` is not one of them, the text is `run: <path> is the output of <RUN-1>, not of <RUN-2>; name <RUN-1>, or keep this capture in a file of its own`. The other order is decision 18's third rule widened: a launch on a file that a live capture keeps under another launch's name is refused with the same "keeps this file" text. A capture that names the launch whose output it is stays allowed (a run's output is also evidence).
- Q50 (decision 19, an empty capture of a finished launch that has output; and decision 25). The refusal names what is empty: `passed needs a capture that is not empty: <EVD-n> has 0 bytes; way out: name <RUN-n> in run; or save what you saw to a file under <request folder>/evidence/ and name it`. Decision 25's text for a result on a capture whose launch was withdrawn or replaced stands word for word.
- Q51 (decision 29, a later group's step withdraws or corrects a needed row of a group whose gate has passed). No gate is run again at the moment of the change: a gate reads the record at a stage's exit, never the moves (provision 4). The invariant is at the end: a story does not reach `done` while a needed row of any group is stale or missing, and the exit check of the stage in flight names the group and the row. If the checks as built hold only the group in flight, the last stage's exit check reads every group's needed rows. Test row: from a step of the second group, `stale` the first group's needed row, walk to the end; refused, the text names the first group and the row. A critic's sentence "no road to done with a problem left" is not this row: the row is written.
- Q52 (decisions 29 and 32, words of `save.json` shown without the mask: the `gate_return` row and its brief on both roads, and `factory free status` through `knowledge.Redacted`, which misses a token on the line after its word). One class, fixed once and on `main`, not in the story build: a word of `save.json` that is printed or put into a brief passes one mask that catches a token on the line after its word; where the lines must stand, the masker learns it, not each caller (`knowledge.OneLine` already reads the joined text; `Redacted` does not). The form is the builder's and its critic's. The build's record of decision 32 is widened to name `gate_return` and its brief; executor: the Lead, with the factory's safety work (plan `forge/specs/20261225-factory-safety-assessment-plan.md`), before release 2.0.0. Until then the story road and the free road differ in nothing here, so W-785CWD is kept.
- Q53 (decisions 11 and 28, the ceiling's question names a stage by its id and the status at a ceiling names no group). The reason for leaving them is gone: the emergency-stop follow-ups are on `main` since pull request 219, and `factory/tools/free/ceiling.go` has no other writer now. The build session takes its record of decision 11 itself, in the step it is in, after it merges `main`: the ceiling's question names stages by their labels on the story road, and the status at a ceiling names the group when one was issued. No record stays for it (No tails).
- Q54 (decision 2, the acceptance of step 1's task `t-11012CWD` written by the build session). Stands; the Architect's session writes no second line.
- Q55 (decision 33, `main` merged into step 2 by the build session, four conflicts in `factory/tools/free` settled by joining the sides, one call in `ceiling_test.go` wrapped). Stands on the verdict of its critic t-11043EEQ; a blocker there returns the merge, not this ruling.
- The build's two tool findings (`ci.py --local` compares the work list with the tip of `origin/main`, so a branch behind `main` reads red; `dispatch.py new` marks as `(new)` a file the branch has and the main checkout has not) go to the tools round of 25.12.2026, not to the build.

### Corrections and further rulings, 25.12.2026, after the plan review of Q47 to Q50

The plan critic of the build session read Q47 to Q50 at e297487d (`forge/specs/reviews/20261225-step4-P2-Q47-Q50-plan.md` on the build's records branch): `blocker`, class spec. The fault is the wording of Q48 and Q49 above, the Architect's, not the build's. Its answers A1 to A9 were tried by a prototype on the package's tests and are taken here as the rulings' text; where a line below and Q48 to Q50 above differ, the line below stands. The build's decisions 35 to 49 stand unless a line below says otherwise.

- Q56 (corrects Q48, Q49, Q50; the critic's answers A1 to A9, each confirmed).
  - Order of the tie (A1): a capture that names no `run` is tied to the latest launch on its own file; only when no launch is on that file, to the latest launch with its bytes, not `0`. Q48's "the latest one, whatever its path" is withdrawn: it accepted a pass on the file of a cut launch and refused the correction decision 24 allows.
  - Dead launches (A2, A3): Q49 refuses only when a live launch keeps the capture's file or bytes and the launch named in `run` is not among all the keepers, dead ones included. The function that finds a capture's launch does not ask whether the launch is live: a load computes the same tie again, and a later withdrawal must not make a record unreadable.
  - Capture first (A4): a launch, or a revision of one, whose bytes, not `0`, equal those of a live capture in another file that names no `run` and is tied to no launch is refused: `<EVD-n> has the same bytes as this output and names no run; withdraw <EVD-n> with factory record stale, record this launch, then add the capture again with this launch in run`.
  - A dead tie by bytes (A5): decision 25's text gains, for a tie by bytes alone, `; or, if no launch made it, save a new capture that shows more and name that file`. For a tie by file the words stay.
  - Q49's text by bytes (A6): by file, Q49's text; by bytes alone, `run: <path> has the same bytes as the output of <RUN-1>, not of <RUN-2>; name <RUN-1>, or keep a capture that shows more than that output`. `<RUN-1>` is the latest live launch on the file, else the latest live one with the bytes.
  - The other order (A7, A8): the launch-side refusal is by file only (by bytes a rerun that prints the same line could never be recorded); a revision that stays on its own file is taken when the capture names a run; a new `passed` runs Q49's check on each capture it cites, prefix `evidence: <EVD-n>: `.
  - At a load: Q49 is judged after the digest check, by the same function; the launch-side refusals stay write-only.
  - Q50's text (A9) applies when no cited capture carries the pass, none reaches an unfinished launch with output (that text stays) and a cited capture is empty with a finished launch or none; the first such capture is named; `name <RUN-n> in run; or ` is printed only when that launch has output.
  - One function lists a capture's keepers for both rulings; one home per text. Named and left open: a withdrawn cut launch's output saved under another name, and a pass written before a later cut launch. No second plan review: this ruling takes the critic's tried answers and adds none of its own.
- Q57 (decisions 40, 43 and 49; the build's record on the wording of shared brief rows). One rule for every shared row of a brief on the story road: a story brief names no file, field or role that its stage does not have. Where a shared row names a place of the free road (`work.json`, `plan.json`, `questions_open` of a record file, a checker and its `checks/` files), the place becomes a slot: its free value is the bytes cut from today's row, so every expected text of the free request stays byte for byte; its story value is story words kept in data (decision 43's form). Where the story record has no place for the thing, the sentence is left out on the story road, never pointed at a file of the free road; the builder's hand-back names each such sentence. The words the code critic gave for B1 (a question nothing rests on is a `findings` row with `kind` `question`, collected by the report) and for B2 (a stage whose form has no `results` writes none) are confirmed. This covers `part_ask`, `part_answer`, `part_cut` and `part_final_again`. A sentence of a part entered word for word that reads badly in its row is rewritten for its reader: a part gives the meaning of a brief's sentence, not its bytes. The hand-over sentence keeps the product stage's words about project knowledge. What D-1 and P3 both say is said once in a brief, in P3's place. The texts are read by a critic as role texts.
- Q58 (decision 38, `mirror` loses its `out` parameter and returns an error; part S2 wrote `mirror(s, rec, out)`). Stands. A function's form written in a part is an illustration unless another part calls it by that form.
- Q59 (decision 39, three allow rows for the universality check, the build's decision D-102EEQ). Stands: `look first` and `where tests go` are the factory's own prose, not a project's words.
- Q60 (decision 45, step 3's last round after two `blocker` verdicts was checked by the coordinator with no critic). The acceptance into `w/story-flow` stands for the window. The round's fixes are logic on the secret's road, so the fix diff of that round, with the verdict it answers, is read by the code critic of the next round that reads `factory/tools/free` (`re-review: blocker`); a finding there is a `defect_found` line on step 3's task, not a reopening. It holds no step.
- Q61 (decision 42, its last line). The ban on `factory/tools/free/ceiling.go` was the launching session's seam between two builds, not the owner's word; Q53 lifts it with no word of hers touched.

### The way out of Q51's refusal, 25.12.2026 (finding R1 of the code review of Q51)

- Q62 (the build's decisions 61 to 64; its pull request with Q51 stays open). A way out is wanted. A refusal that leaves only a stop, at which nothing is saved, is worse than the flow without Q51 and worse than a free agent; provision 4 names the two ways past a gate: the necessary is finished, or the person lets it pass. The three rules below are intent. Their wording and code shape are drafted by a designer and read by a plan critic who plays the review's inputs A to F on the wording before any builder starts: Q48 and Q49 were blocked because their wording was written without that play.
  1. Need follows the live plan. A group needs a row only while a live check of that group stands. A group the person dropped needs nothing, and the report names it as dropped, with the person's words. Input E reaches `done`.
  2. A row answers the group it names, not the step that wrote it. When a later step writes again a row that a cascade withdrew, the new row carries its group and the withdrawn row it replaces, and the last exit check counts it for that group. No new command: the carrier is the designer's choice, a field of the row is the expected one. Error direction: a row that names a group with no live check, or a kind that group does not need, is refused at the add, and the refusal names the open groups. Input F reaches `done`.
  3. A stop loses nothing. When the last exit check refuses and the request stops (the person's choice, a night run, a comparison run), the savers run: the report is saved as unfinished with the refusal's lines in it, and the answer names the group and the row. An unfinished report carries no delivery verdict. Ruled for this refusal; if another stop of the flow also saves nothing, the designer names it as the same class and it comes back as a question.
  Not ruled, on purpose: a passage by the person's words past this refusal. After rules 1 and 2 the play shows whether an honest story still ends at the refusal; one that does comes back with its input.
  Until this is built, `w/story-flow` stands without Q51 and the thin pass runs on it; the operator's sheet names the known hole of decision 29: a story can reach `done` while an earlier group's needed row is withdrawn.
- Q63 (the build's decisions 50 to 64, read whole). All stand. Decision 51: the text of A4 with the condition "if the snapshot is already written" is the code critic's and replaces the wording of Q56 for that refusal. Decision 57: the wording of node S1-7 enters step 4 early; the sentence of Q57 stays. Decision 53's lesson is taken as a rule of this build and of the next: a coordinator's own walk never replaces the critic on a fix that changes an error condition.
