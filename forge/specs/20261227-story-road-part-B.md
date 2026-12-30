# Story on the request's road, part B: the record, its links and the gates (27.12.2026, draft t-11171JHC)

designer: forge/specs/20261227-story-road-part-B.md
Intent: `forge/specs/20261227-story-on-request-road-plan.md` (v4). Binding: `forge/specs/20261227-story-road-seams.md` (S1 to S13). Joined with part A by the Lead; fixed after both critics (S13). "The branch" is `w/story-flow`; "the free gates" are `factory/tools/free/gates.go` in main; the steps are `story_sources`, `story_plan`, `story_test`, `story_check`, `story_report`.

## 1. What this part gives, and what it must not break

One file per request, `free/<id>/record.yaml`, written through one tool and read in small pieces. The unit of proof is an expected result `CHK-n.k`. Code owns ids, references, form and the list of what is open; the critic judges reasons, asserts and proofs. The price rests on:

1. A row has little overhead: `seq`, `by`, `group`, `obtained_by`, `from` go.
2. One row names many: expected results, checks, targets, files.
3. No text stands twice: a bug's, a case's and an output's text stands in its file.
4. A correction does not end its neighbours, as it silently did on the branch (section 4).

**Invariants touched** (`factory/RULES.md`), each with its change check in the DoD: Minimal code (each kept function has its case, section 5); the gate boundary (test `reason is any words`); a stage may not require what nothing can produce (every ask names a verb the step may use: test `every door works`); One artifact, one writer; Every choice has an otherwise (section 9); A gate does not decide on an unknown (an unreadable record or an unknown ask is an error); A fact with a reader function is read only through it (targets, accounts and paths go through the functions main has). P13, P20, P23, P27 hold: a reference grants no right, an expectation names its source, requirements stay the unit of completeness, meaning stays with roles.

**Checks added, owner and class.** The form of a row at the write: data; shape, xref. The asks of section 7: data; presence, xref. Secrets in a text: safety. Intent: none here, the stops are part A's.

**Variety walk** (axes of the frame spec): 1, 2, 3 -- no code reads a language, a surface or a runner; the command, the test's name and the assert's place are the tester's words. 4 -- code not written yet: a check with `not_checked`, or a result `not run`. 5 -- `sources.read` is free words, a source not reached included. 6 -- `delivery` holds the project's place or the default. 7 -- `stand` and `build` are free words. 8 -- only a shell command and files are asked of a harness, named or not. 9 -- questions and stops are part A's. 10 -- values in the project's language, keys the factory's. 11 -- groups are gone, one tester. 12 -- `added_pages`. 13 -- not touched. No axis is narrowed.

**Direction of error.** The gate errs toward asking: what it cannot resolve proves nothing. The dangerous error is a green gate over a missing proof; adversarial inputs are in section 8.

## 2. The file and a row

`record.yaml` is JSON: `{"schema":"story-record/1","request":"r-...","rows":[...],"sha256":"<of the same text with this value empty>"}`. A stored row: `{"id":"CHK-3","step":"story_plan","fields":{...}}`, and when they apply `"checker":2` (only in `story_check`), `"none":"<why>"`, `"replaces":"CHK-1"`, `"ended":"<why>"`. Ids count within the section and are never reused. A performer writes a file of rows:

```
{"rows":[
 {"section":"links","fields":{"expected":["CHK-3.1","CHK-3.2","CHK-7.1"],"test":"TST-2","assert":"cart.spec.ts line 41, toHaveText total"}},
 {"section":"assumptions","none":"every requirement is answered by a source"}
]}
```

`none` is the one empty outcome, allowed in every section: why this step has nothing to put there. It replaces `empty-outcomes.yaml`; a data row of the section takes it out of `Live`, a checker's only a data row of the same checker; a reader of values (targets, accounts, added pages, places) passes a `none` row by; the critic judges its reason. A check may name the `none` row of `requirements`: when no requirement is found, checks come from the request's words.

## 3. `factory/data/record-schema.yaml`, whole

Shape: `{"schema":"record-schema/1","sections":{"links":{"prefix":"LNK","steps":["story_test"],"needs":[["expected","test","assert"],["expected","why"]],"fields":{"assert":{"type":"text","says":"..."}}}}}`. `needs` lists alternatives; a row holds every field of one. A field may carry `shown: true` (a stop shows it: the fields of readers 1 and 2), `steps` (only these write it), `one_of` (closed), `known` (open: any other word is kept). `says` is printed in the brief's form of the section. `"writer":"tool"` on a field refuses a performer (no section is code's whole). The reader refuses a section with no `needs`, an empty alternative or a prefix that is not capital letters; that each step it names is a step of the table is a line of `walk_check_test.go`, A6, when the rows land. The second stop shows the page, the step and the checker of `added_pages` beside its reason.

Types: `text`; `list` (non-empty texts); `count` (whole number from 1); `ref:<section>`; `refs:<section>` or `refs:*` (live ids); `expected` (one or more `CHK-n.k`); an id that was replaced stands for the row in its place; `file`, `files` (a regular file, there at the write, with a byte in it but for `runs.output` and `findings.files`); `place` (a path that may not exist yet). `runs.output`, `evidence.files` and `bugs.file` stand inside the project; a test, a case and a `delivery` place may also be a path outside it (`paths.Place` says which): a project keeps its autotests in another repository, or the person names another folder. A bug's home is the place `delivery` names, in another repository or a tracker too, and the report names that place; when it is outside, `bugs.file` is a copy under the request's own folder, `<task>/results/bugs/`, made by the tester as he writes the bug: T4 wants each defect's file inside the project. Nothing goes into the project's own tree for that, and the refusal of a path outside says so: `copy it under the request's folder and name the copy`.

Readers: **G** gate, **W** the writer's own rule, **1** and **2** the stops, **P** plan, **T** test, **S** second tester, **C** critic, **R** report. A field with none was dropped.

| section, prefix; steps that write it; needs | field: type | says | read by |
|---|---|---|---|
| `sources` SRC; sources, plan, test; what, where, read | what: text | what it is and what in it matters here | 1 P R |
| | where: text | its address or path | 1 T R |
| | read: text | how it was read; or not reached, and each way tried | 1 R |
| `understanding` UND; sources; text | text: text | the goal and what changes for whom | 1 P T S |
| | touches: list | what else the change can reach | 1 P S |
| `requirements` REQ; sources, plan, test; text, sources | text: text | one behaviour that can be checked | 1 P T C R |
| | sources: refs:sources | what says so | 1 C R |
| `targets` TGT; plan, test; name, weight | name: text | a part of the scope or a way in | G T S C |
| | weight: text, known main, ordinary | what a miss here would cost | G T S C |
| `findings` FND; all five; text / about, looks / about, not_looked | about: refs:* | the rows it speaks of; targets in an account | G T C R |
| | text: text | what was seen and what follows; one thing a row | 2 T C R |
| | looks: count | times each target in `about` was looked at | G R |
| | not_looked: text | why those targets were not looked at | G C R |
| | files: files | what shows it | T C R |
| | send_back: text; step check | what the tester is to put right; this field returns the finding | G T R |
| | answers: refs:findings; step test | the returned findings this row settles; `text` says what was done | G R |
| `assumptions` ASM; sources, plan, test, report; text, why | text: text | what was taken as true | 1 2 C R |
| | why: text | why, and what would prove it wrong | C R |
| | about: refs:* | the rows that stand on it | C R |
| `added_pages` ADP; plan; step, page, why | step: text | the step that gets the page | G, the feed |
| | checker: count | which checker, when the step has two | G, the feed |
| | page: text | a page id of the index | G, the feed |
| | why: text | the project's need | 2 |
| `delivery` DEL; plan, test, report; doc, path / doc, why | doc: text, known requirements, cases, autotests, bugs, questions, report | which result | G 2 |
| | path: place | its file or folder; several rows may name one doc | G 2 T C R, the change question |
| | why: text | why there is none | G 2 C R |
| `checks` CHK; plan, test; requirements, what, then, level, mode / requirements, not_checked | requirements: refs:requirements | what it checks, one or more | G C R |
| | what: text | setup and action in a line | 2 T C |
| | then: list | expected results, each one observable thing | G 2 T C |
| | level: text | the project's own word, else as the page on levels | 2 T C |
| | mode: text, known auto, manual, person | who does it | G 2 T C |
| | rests_on: refs:* | when `then` rests on more than the requirement: a source (a person's answer is a source, `where` its question), an assumption | C R |
| | risk: text | what breaks, for whom; sets the order | 2 T |
| | not_checked: text | why this requirement gets no check | G 2 C R |
| `runs` RUN; test; command, output, ended, stand, build | command: text | as run, or where it ran | C R |
| | output: file | this launch's output, a file of its own | W C |
| | ended: text, known finished, timed out, cut | how it ended | W C |
| | stand: text | for a look by hand: the stand's name, and how to bring it up when this work did; or none and why | C R |
| | build: text | the build and where it was read; or unknown and what was tried | C R |
| | sha256, bytes: tool | | W |
| `evidence` EVD; test; files, shows, run / files, shows, stand, build | files: files | screens, answers, logs; one or more | C, the bug file |
| | shows: text | what they show | C R |
| | run: ref:runs | the launch they come from | W C |
| | stand, build: text | as in `runs`, for a look by hand | C R |
| `cases` CASE; test; checks, path / checks, why | checks: refs:checks | the checks this file describes | G C |
| | path: file | the case file, in the project's form | C R |
| | why: text | why they need no case | C |
| `tests` TST; test; name, files, origin | name: text | the name the runner uses to run it alone | C R |
| | files: files | where it stands | C R |
| | origin: text, known new, changed, existing | what this work did to it | C R |
| | doubles: text | what stands in for a real part, and what that leaves unproven | C R |
| `links` LNK; test; expected, test, assert / expected, why | expected: expected | what the assert proves | G C R |
| | test: ref:tests | | G C R |
| | assert: text | file and line, or its name in the framework's terms | G C |
| | why: text | why no test proves them | G C R |
| `results` RES; test; expected, result | expected: expected | those that got this outcome in this run | G C R |
| | result: text, one_of passed, failed, not run, unknown | `unknown` takes every other case, with `why` | G W R |
| | run: ref:runs | | W C R |
| | evidence: refs:evidence | | W C R |
| | why: text | needed for not run and unknown | W C R |
| `reds` RED; test; expected, cause, bugs / expected, cause, why | expected: expected | every failure of this one cause | G C |
| | cause: text, known product, test, data, environment, unclear | | C R |
| | bugs: refs:bugs | | G C |
| | why: text | why it is no bug | C R |
| `bugs` BUG; test; title, file, rests_on, severity, proof | title: text | what goes wrong, in the user's words | R |
| | file: file | the whole bug, in the project's form | G C R |
| | rests_on: refs:* | what says the product must behave otherwise | C |
| | severity: text | the project's word | R |
| | proof: refs:* | runs, evidence, tests | C |

What the readers of the dropped sections read now. `expectations`: the source is `checks.rests_on`, by default the requirement's own sources; an unconfirmed one names an `assumptions` row, which the critic and the report read. `diff_hunks`: a changed piece no check covers is a `findings` row of `story_plan`, `files` naming the code; the second stop, the critic and the report read it. `unknowns`: `not_checked`, a result `unknown`, or a finding. `exits`: the rows file holds every gate and return. No reader is left without its content.

## 4. How rows live

- **Write.** Every write takes one lock (`local.Store.Locked`, outside the request's folder) and replaces the file by one rename: two writes at once stand in line; a cut leaves the old file or the new one. A lock left by a cut names itself and how to remove it, as today.
- **All or nothing.** A batch with a bad row writes nothing and names every bad row by number and field; one unknown expected result among several refuses the row and is named. A row may name earlier rows of the same file by the ids they will get.
- **Read.** `Load` checks the digest and nothing else: rows were judged when written, and a project's files move. An edit by hand fails: `record.yaml was changed outside factory record; restore it`.
- **Secrets.** Each value is judged alone by `Store.Check`: `<field>: mask the secret value, then add again`.
- **A reference follows the replacement** to the end of the chain. `CHK-3.2` follows only while the check's `what` and the text at place 2 are the same in the replacement; a changed text frees that place alone, a changed `what` frees them all (the same result of another action is not proven), and the gate asks for link and result again. An item added at the end of `then` costs nothing.
- **Revise** takes the changed fields, `null` removes one, the rest is carried over. Live rows that name it are then judged by the proof rule; one that no longer holds refuses the revise by name (a run corrected to `cut` while `RES-4` says passed on it).
- **Stale** ends a row with a reason, and with it evidence of an ended run, links to an ended test, and results for which the proof rule no longer holds. Any other row that names it stays and is printed; the ask `refs` holds the next gate until it is put right.
- **Who may write.** The `steps` of the section and of the field. A `findings` row is changed only by the step and checker that wrote it: the tester answers a finding, never edits it. Checkers write `findings` only (S7).
- **The proof rule** (one function, `proofShape`). `passed` and `failed` need a run or evidence; the run's output is not empty; `passed` on a run whose `ended` is not `finished` needs evidence too, of that run or of a look by hand (no `run`): `passed on RUN-3, which ended "cut": save the part that shows it as a file and name it in evidence, or run the check again so that it finishes, or write unknown with why`. A run whose output file another live run holds with other bytes is refused: `RUN-1 keeps this file; save this output in a file of its own`.
- **Several results for one expected result** (D-156CWD): no order decides. Of the standing rows that name it (neither ended nor replaced) one `failed` makes it failed; it is passed when there is at least one row and every one says `passed`; else it is open and shown by the word of the first row that does not say `passed`. No row: no result. Links add up.
  - A `failed` that is no longer true is settled by the step that wrote it: `revise` or `stale` with why, its cause in a `reds` row. A pass added beside it changes nothing; a failure of the product stays and names its bug. Nothing refuses a mixed state: the error goes one way, to an extra red, and the trace, the critic and the report show it.
  - What was settled stays visible: after the expected results the trace prints a line for each `failed` row, live or not, and each expected result it names that is failed no more, or stands no more (the check reworded or ended; then by the row's name for it): `was failed: CHK-7.2 RES-9`. `load` shows live rows only, so without it nobody after the tester could ask why a fail went.
  - Retracted, wherever it was said (this file's earlier texts of 27.12.2026, the Architect's word on a corrected result keeping its first place, commit 7ec8faeff): the last row counts, a corrected row keeps the place of the first, the latest chain decides.

| case | the outcome |
|---|---|
| two tests prove one expected result, one fails | failed: a true red |
| a run fails, its repeat passes, nothing was changed | failed until the cause is known, not the product's and gone (the stand is up again); then corrected or ended, the cause in `reds`. Still there, or not found (`unclear`): it stays |
| `not run` or `unknown`, then a pass beside it | open by its word until that row is corrected or ended |
| a fault of the test, put right, run again | the row revised to the new run and `passed`, or ended beside a new pass; the cause in `reds` |
| a failure of the product, run twice, both recorded | failed; both rows stand, one `reds` row and one bug |
| a pass, then a regression | failed; the pass may stand |
| a row says failed for several, one of them passes now | the row revised to name the rest, a new pass for the one; a `was failed` line for the one |
| a failed row revised to `unknown`, or to name one fewer with nothing in its place | open, or as its other rows say; a `was failed` line |
| the only row ended | no result; the gate asks for one |
| the check's text reworded | its place is freed with every row on it, settled or not: the new text is another expected result, and a fail of the old one is a `was failed` line |

  Measured, the price of the rule: how many expected results had a `failed` and a later `passed` in the third pass's two story records: 0 of 154 and 0 of 127 under one id (reworded checks are not followed); none ended with two standing rows (`python -B measure/runs/20261226-story-thin-3/tools/fail_then_pass.py thin3-story-1b thin3-story-2`). Those testers wrote a result once and replaced the row later: the number says the rule is cheap on that habit, not that a failure followed by a pass does not happen. The records of the fourth pass are the second measurement.

  Other readers of several rows: `ByExpected` and `SendBacks` are sets, no order in them; `proofShape` judges one row by what it names; `Account` takes the last of several rows on one target and stays: its one reader asks only that the target is spoken of, `looks` and `not_looked` both answer that, and its form holds one entry a target.

## 5. The branch's functions

| function | verdict | what gets worse without it |
|---|---|---|
| `Story`, `Item`, `Draft`, `Text`, `List`, `Live` | taken, cut to section 2 | nothing reads the record |
| `Init`, `initialize`, `Load`, `change`, `mutate`, `locked`, `openFile`, `read`, `write`, `encode`, `Digest`, `storyLock` | taken, cut to one `edit(s, id, fn)` and `load` | two workers lose each other's rows; a hand edit passes unseen |
| `checkAccess` | cut to `journal.ValidTicket(id)` | an id with `..` leaves the folder |
| `ErrSaved` | cut to a line `saved; do not write it again` | a repeat after a lock fault doubles rows |
| `Add`, `add`, `appendBatch`, `append`, `nextID` | taken, cut to one loop | no ids, no all-or-nothing |
| `AddTool` | left | questions and answers have their one store, `questions/` (A) |
| `Revise`, `revision` | taken, changed as in section 4 | a correction rewrites the row and its neighbours |
| `Stale`, `cascade` | taken, cut to proof references | a result outlives its proof |
| `rowIndex`, `index`, `note`, `ref` | cut to two maps | a row can name nothing |
| `scalar`, `field`, `refusal`, `body`, `checkContent` | taken, cut to the types of section 3 | a wrong field is found a step later, for a whole return |
| `obligation` | taken as `resolve`, with the same-text rule | a link proves a reworded result |
| `measure` | taken for `runs.output` | a second run overwrites the first's proof unseen |
| `resultShape`, `passedShape`, `shows`, `cutShort` | taken, cut to `proofShape` | a pass on an empty or cut run looks proven |
| `rows.ReadSchema`, `checkSection`, `validField` | taken, cut to section 3 | a typo in the table shows on a project |
| `rows.SectionForm` | taken as `Schema.Form(step)` | each brief repeats the fields and drifts |
| `record_cli.go`, its nine functions | taken, cut to one verb | no door for a performer |

Left, with what holds the case now:

- Writers' marks: `MayWrite`, `criticDraft`, `criticFields`, `criticsRow`, `author`, `performer`, `factoryTool`, `writerDoor`, `staleEmpty` -- `steps` and `writer` of the schema.
- Paths: `about`, `checkPath`, `availablePath`, `deadLink`, `fileStore`, `spelled`, `slashed`, `sameFile`, `unopenable` -- `paths.Place`, the free gates' one road.
- Ties of a capture to a launch by bytes: `needsDigest`, `fileShape`, `attachDigest`, `checkDigest`, `measureOutput`, `takes`, `capturedFirst`, `content`, `folder`, `joined`, `kept`, `sameName`, `fileKey`, `keepers`, `launchOf`, `latestLive`, `misnamed`, `passedOnCaptures`, `refusedPass`, `quoteStands` -- `evidence.run` as the tester names it; the critic opens it.
- Parsed words and old switches: `launchShape`, `untold`, `placeShape`, the old `proofShape`, the `needed` table -- `needs`.
- Judging again at load: `validate`, `checkItem`, `checkWitness`, `checkLinks`, `checkHeader`, `liveSet`, `admit`, `derivedFrom`, `includeRefs`, `primaryRefs` -- the digest.
- Six stages, routes, empty words: `Knows`, `EmptyAllowed`, `EmptyWords`, `Sections`, `Required`, `Routed`, `IsFinal`, `onRoute`, `loadContract`, the schema's `check`, `checkTags`, `validKnown`, `bindEmpty`, `emptyRows`, `addEmpty`, `checkHomes`.
- `LinkedTest` (one test, one requirement); the package `exit_check`; `ExitCheck`, `mirror`, `groupsLeft`, `corrected` of `free` -- section 7.

## 6. The package and the verb

**`factory/tools/record`**; what part A may call is marked A:

- `story.go`: types; `Live(section) []Item` (A; `""` is every section); `Line(row) string` (A: the id and the `shown` fields in one line, control characters folded); `Current(id) (Item, bool)` follows replacements.
- `storage.go`: `Init(s, id) error` (A; a standing record is an error); `Load(s, id) (Story, error)` (A); `edit`. Bound 8 MiB, as on the branch.
- `edit.go`: `Writer{Step string; Checker int}`; `Add(s, id, Writer, []Draft) ([]string, error)`; `Revise(s, id, Writer, []Change) ([]Moved, error)` with `Change{ID string; Fields map[string]any}`, `Moved{Old, New string; NamedBy []string}`; `Stale(s, id, Writer, ids []string, why string) (ended, namedBy []string, err error)`.
- `fields.go`: the types, `needs`, `steps`, `resolve(expected) (string, bool)`, `proofShape`, `measure`.
- `trace.go`: `Expected()` (id, check; live checks); `Outcomes() map[string][]Item` (the standing rows that decide each, all of one word, section 4); `ByExpected(section) map[string][]Item` (`results`, `links`, `reds`); `Trace() []string`; `SendBacks() []Item` (A: live `story_check` findings with `send_back`; none, no return); `Account(step string, checker int) []any` (A: entries `{target, looks, not_looked}` in the free account's form, one per target).

**`factory record`**, in `factory/cmd/factory/record_cli.go`; the step and checker come from the request (`free.StepOf`), never from the caller:

| call, each with `--task <id>` | prints |
|---|---|
| `add --file <rows>` | one line, the ids in the file's order: `LNK-4 RES-9 RES-10` |
| `revise --file <rows>`, rows `{"id","fields"}`, one or many | a line each: `CHK-12 replaces CHK-3; named by LNK-4 RES-9`; `named by nothing` when no live row names it; a file with no rows is refused, here and in `add` |
| `stale --id <a,b> --reason <words>` | `ended RUN-2 RES-7; still named by RED-1` |
| `load` | a line per section that was written, `checks 61 (CHK-1..CHK-64)`: how many are live, and the range to the last number given; all ended, `results 0 (RES-1..RES-9)`; never the whole record |
| `load --section <a,b>` | live rows, a JSON object a line: `id` and fields; `findings` also `step` and `checker` |
| `load --id <a,b>` | those rows, an ended one with its reason (`row_ended`), a replaced one with `replaced_by` and after it the row that stands there now |
| `load --trace` | a line per expected result: `REQ-3 CHK-7.2 auto failed RES-12,RES-14 LNK-9 TST-4 BUG-3` (the link's row holds the assert), `-` where nothing stands; then the `was failed` lines of section 4 |
| `load --open` | the gate's problems for the step in flight, or `nothing is open; end your step` |

Two selections at once are refused with the call's form. Load works at any time, a standing stop flag included; the writes need a step in flight, else print the refusal of `free.StepOf`, which names `factory free next --task <id>`. A bad call names the form, a bad row its number and field.

`--open` saves a gate return for a line; `--trace` is about 16 KB against 79 KB of the four sections it joins (estimate).

## 7. The gate of each step

**Data.** Each story row of `free-stages.yaml` carries `asks`, a list of names; a step with checkers carries them on each checker's entry. One rule joins `gate-rules.yaml` (it lands with the rows, node A6), the exit of the first four steps; `story_report` keeps `exit: "T4"` (S3):

```
{"id":"T6","over":["record.yaml"],"when":"exit","checks":"story_form","owner":"data","class":"presence, xref",
 "protects":"the next step finds in the record what it stands on, and every expected result has its proof or a reason",
 "origin":"spec 20261227-story-road-part-B section 7; W-863CWD","on_unknown":"ask"}
```

| row | asks |
|---|---|
| `story_sources` | `filled:sources`, `filled:understanding`, `filled:requirements` |
| `story_plan` | `targets`, `requirements`, `added_pages`, `delivery`, `refs` |
| `story_test` | `requirements`, `results`, `links`, `cases`, `reds`, `account`, `answers`, `refs` |
| `story_check`, checker 1; checker 2 | `filled:findings`, `account`; `filled:findings` |
| `story_report`, after T4's own form | `verdict`, `six_results`, `refs` |

**One function**, `factory/tools/free/story_gate.go::(r *runner) storyAsks(st rows.FreeStage, k int) ([]string, error)`: takes the asks of the row, or of its checker k, loads the record once, runs `map[string]func(askIn) []string` over the names, returns the lines. A name with no function, or a record that does not load, is an error, never a pass. In the same file: `StepOf(s, id) (record.Writer, error)`, the `stage` and `group` of the row `askingStage` returns; `StoryOpen(s, id, out)` for `load --open`.

An ask gives one line with all its ids, then the door:

| ask | a problem when | text |
|---|---|---|
| `filled:<s>` | this step (and checker) wrote no live row there, data or `none` | `nothing is recorded in <s>; add rows, or one row with none and why (factory record add)` |
| `targets` | `targetProblems` over the live rows | its texts, `; put it right in the targets rows` |
| `requirements` | a live requirement (a data row) no live check names | `REQ-4, REQ-9 have no check: add a check, or a checks row with not_checked` |
| `added_pages` | a page not in the index, no later step of the route, a checker missing or unknown at a step with two | `ADP-2: <what>; correct it with factory record revise, or end it with factory record stale` |
| `delivery` | one of the schema's six words has no live row | `delivery names no place for cases, report: add doc with path, or with why there is none` |
| `results` | a live expected result has no live result | `CHK-3.1, CHK-3.2 have no result: name them in a results row, or as not run with why` |
| `links` | one of a check whose `mode` is neither `manual` nor `person` has no live link | `CHK-3.2 has no link: name its test and assert, or why no test proves it` |
| `cases` | a live check with `then` stands in no live cases row | `CHK-5 stands in no case: name its file, or why it needs none` |
| `reds` | an expected result that is failed (section 4) stands in no live reds row | `CHK-8.1 failed and no reds row names it: say the cause, and the bug or why it is none` |
| `account` | `accountProblems` over `Account(step, checker)`; with no targets a checker is asked nothing | its texts, `; add a findings row whose about names the target, with looks or not_looked` |
| `answers` | a finding of `SendBacks()` no live row of `story_test` names in `answers` | `FND-31 came back and is not answered: say what was done, or why nothing, in a findings row with answers` |
| `refs` | a live row that the step in flight may change (`own`) names a row that was ended and not replaced | `CHK-9 names REQ-3, which was ended: revise it, or end it too` |
| `verdict` | `save.json` has no `verdict` | the text of `wordProblems`, split so that both routes call it |
| `six_results` | one of the six words has no live row, or a `path` that is no file and no folder with a file in it; or a live bug's file is not in `defects` of `save.json` | `DEL-4 (bugs: docs/bugs) holds no file here: write it, or revise the row: path null, and in why where it is kept or why there is none`; `BUG-4 (<file>) is not in defects` |

The bug line stands because nobody reads the report after its author.

## 8. Edges

| edge | what happens |
|---|---|
| a section empty or absent | the same: no rows; `filled` asks only of what the step owes |
| no requirement can be found | `requirements` with `none`; the first stop shows it |
| a check done by hand (`manual`, `person`) | results with evidence; no link asked |
| `mode` is an unfamiliar word (`automated`) | kept and shown; result and link are asked, as for `auto`; the link's `why` is the door |
| a `then` item reworded, moved or dropped after links stand | its place is freed; the link's other results stay; the gate asks for the new text |
| a requirement revised; ended | its checks follow and are printed, the role judges; `refs` names the checks |
| a row names one freed and one live expected result | the live one counts |
| a link with no assert and no why | refused at the write |
| a result with no run and no evidence | `passed` and `failed` refused with the three doors |
| `not run` with why for everything | the gate passes; the critic and the report judge it: the gate boundary |
| the tester ends or edits a checker's finding | refused: `FND-31 is a finding of story_check; say yours in a findings row of your own (story_test: with answers)` |
| `send_back` from another step | refused: the field's steps |
| an added page that is already core | no problem; A gives it once |
| record over 8 MiB; rows file over 1 MiB | nothing written; the refusal names the way: long text in a file, two files |
| the package updated while a story runs | old rows are not judged again; new rows follow the new schema |
| a path with a backslash or outside the project | `paths.Place` decides; outside only where section 3 lets it |

Adversarial inputs, each a test: a `why` of one dot (passes, stays visible); `CHK-3.0`, `CHK-3.01`, `CHK-3` as an expected result; a chain of three replacements; a `none` row beside a data row; `looks` of `"x"` or `0.5`; a results row whose run was ended; the record with one byte changed.

## 9. `otherwise:`

| choice | a case it does not name |
|---|---|
| section names, field names, types, flags | refused with the known names: the factory's own words |
| `result` | closed; `unknown` with `why` takes the rest |
| `mode`, `cause`, `ended`, `origin`, `weight` | kept as written and shown; a `mode` other than manual and person asks a link; `ended` other than finished asks a pass for evidence; `weight` other than main counts as ordinary, as on the free road |
| `level`, `severity` | the project's word; no list in this schema (the scales of `dashboard.yaml` stay the one list) |
| `doc` | a seventh word is kept, shown and its path checked; the six must be there |
| ask names | an unknown one is an error that names it; a test walks the shipped rows |
| a record that cannot be read | an error on the road of faults that says what to restore |
| no step in flight; a secret in a value | sections 6 and 4 |

## 10. Size and price

**Estimates, not verified**: rows counted from the first story of thin pass 3, bytes from the fields of section 3 with about 45 bytes of overhead a row. The Lead checks them on the fourth pass by the same count that gave the facts.

| section | rows, KB then | rows, KB now | what keeps it there |
|---|---|---|---|
| findings | 187, 124 | 60, 29 | an account row names many targets; no critic rounds |
| results | 307, 133 | 45, 15 | a row per outcome and run |
| evidence | 123, 75 | 30, 10 | several files in a row |
| checks | 104, 86 | 70, 36 | several requirements in a row; 180 expected results kept |
| links | 119, 31 | 70, 16 | a row per assert |
| tests, bugs, runs | 130, 137 | 84, 28 | the number of tests; a bug's text in its file |
| the other ten | 162, 54 | 100, 33 | a red per cause |
| whole, with a tenth of replaced rows | 1,132, 640 | about 500, 185 | under a third |

Thousand tokens loaded, at four bytes each: plan about 6, test 14, critic 20, report 16, against 160 for the whole old record. Turns: about four `add` calls a step, one `revise`, one `--open`; no model call is added to S9.

## 11. Nodes

Lines are nonblank; a node not built is estimated again by the measured ratio of S10. Every node may be built in the cloud: it needs the repository and the branch (`git show origin/w/story-flow:<path>`); CI runs the full sets on both systems. Order: N1, N2, N3, N4. N3 also waits for A1, which adds the key `asks`, and for part D, which changes `gates.go`. N4 is one branch with A6 and C1. The order with part A stands in its section 10.

**N1. The schema and its reader.** owns: `factory/data/record-schema.yaml`, `factory/tools/rows/schema.go`, `factory/tools/rows/schema_test.go`, one line of `tableReaders` in `factory/tools/rows/walk_check_test.go`. Code: built 130; tests 50, data about 110.
Does: section 3; `ReadSchema(root) (*Schema, error)` through `local.PackageData`, refusing an unknown type, a `ref` to no section, a repeated prefix, a `needs` naming no field; `Form(step) string`: per section the step writes, a line `links (LNK): expected+test+assert, or expected+why`, then a line a field with type, words and `says`.
test: a `needs` that names a missing field is refused; `Form("story_check")` holds `findings` with `send_back` and no other section; `Form("story_test")` holds no tool field and no `send_back`.
project differs: level, severity, cause are open words -- the performer finds the project's; field names are package-internal. free agent: no worse: a free request loads none of this.

**N2. The record.** owns: `factory/tools/record/{story,storage,edit,fields}.go`, `factory/tools/record/record_test.go`, the package's row in `forge/mechanisms.json`. Code: built 675; tests 297.
Does: sections 2 and 4 and the four files of section 6.
test: a batch of three rows with one unknown expected result writes nothing and names it; a pass on an empty, a cut and a missing run is refused, and each door named opens; a reworded `then` item frees its result and keeps its neighbour's, a reworded `what` frees both; a pass on a cut run with another run's evidence is refused; ending a run ends its result and prints who else names it; two writers at once both land with different ids; a changed byte, and a cut before the rename; a run whose output file another run holds; a secret refused in a field; the tester cannot revise or end a checker's finding; a revise of one field keeps the rest; `Line` prints the shown fields only.
project differs: paths -- any place inside the project; a file outside is copied under the request's folder. free agent: no worse: a free request never opens the package.

**N3. The trace and the gate.** owns: `factory/tools/record/trace.go`, `factory/tools/record/trace_test.go`, `factory/tools/free/story_gate.go`, `factory/tools/free/story_gate_test.go`, `factory/tools/free/gates.go` (the verdict lines of `wordProblems` become `noVerdict(doc, name)`). Code 450, tests 240.
Does: `trace.go` and section 7 but its data: the rule T6, `StoryForm` in `due.go` and the asks of the shipped rows land in A6, because a rule no row names fails the walk test. The tests here call `storyAsks` directly.
test: a table with one record per ask, once with the problem and its text, once put right the way the text names; `reason is any words`; a check of mode `automated` is asked a link; every ask of section 7 has a function, an unknown one is an error; an unreadable record is an error; over random records and sequences of `add`, `revise`, `stale` an expected result is never passed while a standing failed row names it, always passed when every standing row says so, and every `failed` row is in a result failed now or in a `was failed` line, a reworded check included; an expected result with one failed and one missing link traces right; a finding with `send_back` holds `story_test` until answered, and nothing is asked at the first pass; the second checker is asked no account; `six_results` with a folder, an empty folder, a missing file, a `why`, a bug absent from `defects`; the free gates' tests unchanged.
project differs: places of the results -- `delivery` holds the project's; the number of tests or cases is not counted. free agent: no worse: no free row has `asks`.

**N4. The verb.** owns: `factory/cmd/factory/record_cli.go`, `factory/cmd/factory/record_cli_test.go`, the `record` row in `factory/cmd/factory/main.go`. Code 194, tests 60.
Does: the table of section 6; `whileStopped` is true for `load` only.
test: from `free start` to a written row through the program, the ids printed and nothing else; `load` with nothing chosen prints counts, never rows; `--id CHK-n` prints that row alone; `--open` prints what the gate would; two selections, a missing flag and a write with no step in flight are refused with their doors.
project differs: n/a -- package-internal, the project's words are printed as written. free agent: no worse: the verb is named only in the story's briefs.

Whole: code 1,449 (built and estimated again, S10); the branch's record package alone is 1,374 and 1,222.

DoD of each node: its `test:` rows green on CI on both systems; the change checks of section 1; the walk of the `factory/RULES.md` headings named there.

## 12. For part A

1. `free-stages.yaml` and `FreeStage`: key `asks` on each story row and on each checker's entry, values of section 7; exit T6 for the first four, T4 for `story_report`.
2. `run.go`: `predicate` accepts a rule that has no entry in `Gates` when the row has `asks`; `exitProblems` adds `r.storyAsks(st, k)` for any row with `asks`, after T4's own problems at the report.
3. At the start `record.Init(s, id)`, on the store with the secret filter.
4. The plan's questions: targets `Live("targets")`; accounts `Account(step, checker)`; outputs of the change question: `path` of live `delivery` rows; pages `Live("added_pages")`; the return `SendBacks()`, whose ids the brief of the return names.
5. The `group` of a checker's `stage_start` row is its number, 1 or 2: `StepOf` reads it.
6. The stops show rows of `Live` through `Line`.
7. `Schema.Form(step)` fills a slot of the brief.
## 13. For part C

1. Briefs name the calls of section 6, ask for few `add` files and end with `load --open`.
2. Loads: plan -- `sources,understanding,requirements,assumptions`; test -- `checks,requirements,targets,understanding,delivery`; second tester -- `understanding,requirements,targets`, the tester's rows only after its own look; critic -- `--trace`, then `checks,tests,links,cases,bugs`; report -- `--trace`, then `requirements,sources,bugs,findings,assumptions,delivery`. Questions and answers come with every brief, slot `said`.
3. Plan: compare the change with the checks; each changed piece no check covers is a finding (it replaces `diff_hunks`). An expected result nobody confirmed names its assumption in `rests_on`.
4. Test: a link per assert, a result per outcome and run; a new expected result goes to the end of `then` or into a new check. A finding is what is no result, bug or question.
5. `defects` of `save.json` names every live bug's file.
6. The report step writes the lists of requirements with sources and questions with answers (from the slot `said`) to the places in `delivery`.
7. A checker writes `send_back` only for what the tester must put right; a remark for the report has none.

## 14. Forks

Ruled by the Lead (seams file, S11).

- **F1. Where a step's asks stand.** Key `asks` in the story's rows of `free-stages.yaml`, one rule T6, as drafted. The other way, five rules in `gate-rules.yaml`, would loosen its "exactly one rule a predicate" and give the report a second exit beside T4.
- **F2. `due.go`, its test, the rule T6**: node A6, with the rows. The one line of `walk_check_test.go` for the new table: N1.
- **F3. "A file that exists" for each of the six results**: a folder with a file in it counts too, and a `doc` may have several rows, as drafted.
- **F4. The bound of S10.** Cut after the critics: the neighbours in `load --id` (35) and the moment in `added_pages` (10), which no text used. The bound is a tripwire of 2,500 added lines (D-159CWD), read net of code that only moved (a line deleted in one counted file and added unchanged in another; the Architect, 27.12.2026: both numbers are reported, with the command), not a guillotine (D-153CWD): `--trace`, the asks and the proof rule are not cut for it. A cut is chosen by what a piece gives the agent or the person, least first; each boundary reports built against estimate per node.

## 15. Small choices closed

- The schema word is new, `story-record/1`: no story of the branch goes on in main. `ticket`, `route`, `entry`, `approved_plan_seq` leave the header; the rows file holds what is read.
- `mode` lost `none`: `not_checked` says it with a reason and cannot hide a check with no expected result.
- One id may be given as a bare text where a list is asked; it is stored as a list of one.

## 16. Readers of the files changed

- `factory/data/gate-rules.yaml` (the Lead's list, 49 outside owns): `pages_check/due.go` and its test change in A6; `rows/walk_check_test.go`: its orphan check is why T6 lands with A's rows, code unchanged; `forge/budgets.json` counts rows, six of at most 50; `forge/tests/test_budgets.py`, `forge/tools/size_ratchet.py`, `forge/mechanisms.json` name the file: unchanged; the archive: unchanged.
- `factory/tools/free/gates.go`: `free/record.go` unchanged; `wordProblems` keeps its texts for a free request.
- `factory/cmd/factory/main.go`: `forge/tests/test_budgets.py`, `test_factory_build.py`, `test_rule_cuts.py`: one more row of the table, unchanged; `verbs_test.go`: the verb is named by the doors printed in `tools/record`, then by C's briefs.
- `factory/data/record-schema.yaml`, `factory/tools/record/*`: new in main. Search `record-schema|record\.yaml|tools/record\b` over `factory/`, `forge/tools`, `forge/tests`, `forge/*.json`, `forge/*.md`, `measure/tools`, `.claude`: 3 files. `factory/tools/local/store_test.go` uses the name as a path; `factory/tools/install/install_test.go` builds made-up packages, one of them with a dropped `record-schema.yaml`: both unchanged; `forge/FACTORY.md`: a later step (S0). Positive control of the same shape, `tools/(opened|knowledge)\b`: found in `forge/mechanisms.json`. The same words in `forge/ci-jobs.json`, `forge/factory-build.json`, lint and workflow files: none, so no list there names packages one by one.

Siblings (`forge/siblings.md`: a search for record, obligation and expected result found no row): targets and accounts have one form and one checker on both routes; the change question reads the plan's `outputs` or `delivery` (A); knowledge rows have one home, `save.json`; the scales of level and severity have one list, `dashboard.yaml`.

## 17. Reading trail

- Read whole: the plan, the seams, `factory/RULES.md`, readers.txt; on the branch every non-test file of `factory/tools/record`, `rows/schema.go`, `record_cli.go`, `free/story_gate.go`, `free/story_rows.go`, `exit_check/predicates.go`, `record-schema.yaml`; in main `free/gates.go`, `free/record.go`, `free/save.go`, `local/store.go`, `rows/free_stages.go`, `pages_check/due.go`, `cmd/factory/main.go`, `free-stages.yaml`, `gate-rules.yaml`.
- Read in part: `free/run.go` 425 to 513; `free/ask.go` 405 to 434; `rows/walk_check_test.go` 60 to 135; `install_test.go` 38 to 163; the branch's `free/story.go` 139 to 183; the recon of the story as built, E2 to E5; the causes of the tests, to line 71; the prices of the thin pass README by search.
- By name only: the branch's 24 test functions of the record, so the cases above come from the code and its comments. The recon of the old factory by its headings; its findings are taken from the plan's table of facts.
- Not opened: `forge/FACTORY.md` beyond one search; the two records of the thin pass (the figures are the Lead's facts).
- After N2 the estimate was checked: S10.
