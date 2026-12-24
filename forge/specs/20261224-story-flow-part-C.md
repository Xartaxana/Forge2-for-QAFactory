# Story flow, part C: changes and expectations (t-10977CWD, L-579IMT)

## Revision r3 (t-11005CWD)

By `reviews/20261224-story-flow-part-C-review.md` (F, N) and the seams file v5 (Q), which wins where they differ. "The later file" is `20261224-story-flow-part-C-later.md`.

- F1, Q9, S1 review B8 -> level words are open, the type `rung` goes -> C1, C2 `plan`, 2, 4, 6; later file C3
- F2 -> markers and allow rows for the ratchet -> C1, C2
- F3 -> `cases.form` free, `cases.path` required -> C1, C2 `tests`, 6
- F4 -> known words and the `bugs` fields said -> C1 request 3, C2 `plan`, `reds`
- F5, D review F13 -> the old case's id and title in `original`; `lost` its own field -> C1, C2 `tests`
- F6, Q19 -> an old test changed at `reds` gets its `tests` row -> C1 request 4, C2 `reds`
- N1, N2, Q11, Q20 -> `readers`; `grounding` and `docs_build` dropped -> C1
- N3, Q10 -> the answered question -> later file, 4
- N4 -> the place of the texts -> C2
- N5 -> `scale` absent -> C1
- N6, N7 -> sides of a hand check, own doubles, nobody to ask -> C2 `tests`
- N8 -> a case file corrected in place -> C1 edges
- N9 -> C3 to C8, 4 (predicates) and 7 (two texts) moved -> later file
- N6 -> the sentence on doubles names no level: "A double for the product's own part is no outside side."; the row of `tests` carries no marker (ruled by the Architect)

## Revision r2 (t-10994CWD)

By `20261224-story-flow-seams.md` v3 ("the seams file"; R, A and section numbers named "seams" are its), which wins over this draft.

- C item 1 -> C3 is later, with C5; the mock base is a text row of project knowledge; no debt for a missing `severity_why`; `bugs.red_test` -> C1, C3, C6, 7
- C item 2 -> the exact brief lines, the sentence on `cases` with S1-8, paths by R10 -> C1, C2
- C item 3 -> time and price -> 9
- C item 4, R8, A2 -> forks ruled, placements, one signature -> C4 to C8, 4, 8
- cut to fit, later nodes only: C5's data file is lists, not JSON; the tests of C4 to C8 are key rows; C3, C4 and C6 point to C2 for shared words; repeats left sections 4, 5 and 9

Draft by the designer, 24.12.2026, on the frame `20261224-story-flow-frame-plan.md` v5 (spine 0, W-785CWD included). Cards: C3-4 (L-324JGZ), A16 (L-351JGZ), A8 (L-331JGZ), C3-8 (L-328JGZ, with A15 merged in), A7 (L-330JGZ). "Main" is `C:/QAFactory/forge2-repo/factory`; "the branch" is `C:/QAFactory/forge2-wt/story-flow-read/factory`. No shell in this role: nothing below was run.

## 1. What this part gives

At the story's end each result can be traced: the developer's changed piece -> requirement -> where the expected value is known from -> check -> case or test -> what was real and what was substituted -> red -> cause -> bug. The factory adds record fields and, later, five small checks at stage exits. It lists no hunks, compares no meaning and runs no test.

Facts the draft rests on (carriers read):

- `tools/changes/changes.go::Since` gives each file that differs now from the request's baseline: path, content hash, path below the project. It covers commits made since the start. A change committed before the start is not in it. Main and the branch have the same functions.
- Main already checks changed files at every stage's end: `tools/free/changes.go::exitChanges` leaves out the work folder, places the person opened and changes she kept, and `runner.changes` asks one question, keep or undo. So the files it does NOT show are those inside opened places: there nothing says why a file changed.
- A record field of type `path` accepts only files under the story's own folder (`record/fields.go::checkPath`). So the branch's `tests.path` and `diff_hunks.path` can hold no file of the project, and no story could record a real test. C1 makes both text; for the fields that stay `path`, S1-2 widens the bound to the project's root (R10).
- A declared empty section carries no words (`record/fields.go::body`: an empty row has no fields). The reason of an empty section must stand in another row.
- `record/history.go::liveSet.admit` allows one live expectation per requirement.
- `cascade` marks as stale only rows whose `from` names the revised row; other references do not cascade.
- The record accepts no row with a group today (`record/history.go`, `row.Group != ""` is refused). The grouped record is S1's and S2's (B4).
- A free request's bug row is `save.json` `defects`: `id`, `title`, `severity`, `scale`, `file`, `found_by`, `confirmed`. Its test entry: `what`, `test`, `result`, `why`, under `level`, `scale`, `origin`. Its row of a changed old test: `existing`: `what`, `where`, `action`, `how`, `lost`. Its source forms: `found:<place>` and `answer:<task>/<n>`, the latter resolved by `free/answers.go::AnswerOf`.

Variety walk: project kind and language, no code reads either; version control, C3-4 and A8 say what happens with git, another system or none; place of tests (beside the code, another folder, another repository), kept as written; mock practice (a base, none, another tool), by words; person present or not (live, comparison, night), section 6; harness, no node names one.
Direction of error: C.1 to C.5 are new conditions on the record, no advice becomes a gate silently. Each errs toward a named debt that the executor can close alone. None can refuse an action or undo a file.
Invariants touched (`factory/RULES.md`): Every choice has an otherwise; A gate does not decide on an unknown; Every required list declares its empty outcome; Every field read has a producer; One artifact, one writer; A fact with a reader function is read only through it; an expectation never comes from the implementation (P20). Change check for the DoD: the pull request names each with the test that holds it.

## 2. Nodes at a glance

| node | card | cut | what it is | code, nonblank lines |
|---|---|---|---|---|
| C1 record fields | all | thin | data, entered by S1's builder at build step 1 | 0, test about 45 |
| C2 lines for briefs | all | thin | text, entered by S1's builder at build step 4 | 0 |
| C3 craft lines | C3-8, A8, A7 | later, with C5 | 3 craft lines, by the one craft builder | 0 |
| C4 C.1, the developer's change is named | A8 | later | code: `tools/exit_check/expect.go` | 20 |
| C5 the source words and C.2 | C3-8 | later | data file, reader, predicate | 30 + 35 |
| C6 C.3, sides and answers | A7 | later | code, same file | 30 |
| C7 C.4, the agents' files are named | C3-4 | later | code: `tools/exit_check/changed.go`, one extraction in `free/changes.go` | 40 |
| C8 C.5, a test changed after a red | A16 | later | code, `changed.go`; `changes.hash` exported | 45 |

Code in all: about 200 lines, all later (estimate). In the thin pass C has no code and no builder of its own.

## 3. Card texts, rewritten

### C1 (thin). The record fields of part C's eight sections

owns: none. S1's builder enters all of C1 at build step 1 (S1-6), in `factory/data/record-schema.yaml`, with the test and the fixtures below.
How a table row becomes a schema row:
- "as today", and every field not named here: the branch's row unchanged, but the pending readers: `grounding` on `checks.requirement` and `checks.then` (Q11) and `docs_build` everywhere (Q20) are dropped at build step 2, with their rows in `rows/walk_check_test.go::pendingReaders`; a field left with no reader gets `["record"]`. A renamed field gets `readers` `["record"]` at step 1 (S1-6) and keeps its `from_stage`; "removed" and the old names go.
- a new field: `readers` `["record"]`, and `["exit_check", "record"]` for a `ref` or `refs` type (as S1-6); `from_stage` `plan` in `checks`, `expectations` and `diff_hunks`, `tests` in `cases`, `tests` and `reds`, `reds` in `bugs`. C4 to C8 add `exit_check` to the fields their predicates read.
- the top key `levels` becomes `["unit", "component", "api", "integration", "e2e", "manual", "exploratory"]`, and the marker on its line `"default_of": "entry:team_rules"` (the old `entry:project-test-levels` names no topic); `about_tags` gains `file`. They are the known words of `checks.scale`, printed in the brief by `SectionForm`; a word outside them is kept (Q9).
No field here has an `enum`. `text` means free text; a word outside a list given here is kept as written.
The record requires no field but `cases.path`; what a row needs beyond it is asked by the brief, later by the predicates.

Request to S1's builder, to copy into S1-6, S1-2, S1-5 and S1-1:
1. Step 1, `record/fields.go::scalar` and `rows/schema.go::validField`: the type `rung` goes, `checks.scale` has the type `text`, and a word outside `levels` is written as it is, with no `other: ` before it.
2. Step 1, `record/files.go`: `validForm` and its call go, so `cases.form` takes any text; `fileShape` still refuses a `cases` row with no `path`.
3. Step 2, `rows.SectionForm`, the slot `leaves`: the known words (Q30), as S1-6 enters them at step 1: `checks.scale` `"known_from": "levels"`; `checks.mode` `"known": ["auto", "manual", "person", "none"]`; `bugs.scale` `"known": ["critical", "major", "medium", "low"]`, with `"default_of": "entry:team_rules"` on its line. `rows.SectionForm` prints them, followed by "or your own word". The known words of `kind`, `answers_from`, `change` and `confirmed` stand in C2's texts alone.
4. The stage row `reds`: optional leaves + `tests`, `links` (Q19).
5. Step 1, `record/edit.go::revision`: the refusal becomes "keep the previous case file: save the rework at a new path; if the project's own file was corrected in place, end the old row with factory record stale and add the case as a new row".

| section | field | type | meaning |
|---|---|---|---|
| expectations | `requirement` | ref:requirements | as today |
| | `kind` | text | how the right result is known: a word of C3-8, or the author's own word |
| | `source` | text | new: the place and its words quoted: `found:<place>: "<quote>"` or `answer:<task>/<n>` |
| | `readiness` | text | as today |
| | `check_group` | removed | moved to `checks`: a group is a group of checks |
| checks | `check_group` | text | new: the group's name; S1's leader reads it, none means the group `all` |
| | `scale` | text (renames `rung`, whose type goes) | a word of `levels`, or the project's own word when none fits; `level` stays the project's word |
| | `mode` | text, the enum removed | `auto`, `manual`, `person`, `none`, or the project's own word |
| | `why` | text | new: why no automated or manual check is made; also the reason of an own word |
| diff_hunks | `path` | text (was path) | the file as the project's tool prints it; a pattern for generated files |
| | `text` | text | what changed, in words, with the place (function, key, rule) |
| | `requirement` | ref:requirements | new: the requirement this piece serves or may break |
| | `out_of_scope` | text | new: why the piece needs no requirement (formatting, a lock file) |
| cases | `checks`, `path`, `place`, `form`, `sha256` | as today | `path` is required: a file the factory opens, anywhere under the project's root (R10); a case kept in another system, or given in words, is saved as text under the request's folder and `place` says where it lives. `form` is free text; S1's builder removes `validForm` from `record/files.go` at step 1, and its row `word:Q-1` in `TestLocalFiles` goes |
| | `origin` | text | new: `new` or `existing` |
| | `supplied_by`, `original` | text | new: `supplied_by`: who gave a ready case; `original`: the id and title an old or supplied case has of its own, and a supplied one's words |
| | `where`, `action`, `how`, `lost` | text | new: only for an old case that was changed; what was lost stands in `lost`, not inside `how` |
| tests | `what` | text (renames `text`) | what the test checks, as a person would say it |
| | `test` | text (replaces `path`) | file and test name |
| | `files` | list | new: other files written for this test (helper, fixture, mock) |
| | `requirement`, `checks` | as today | |
| | `origin`, `where`, `action`, `how`, `lost` | text | new: as in `cases` |
| | `real`, `substituted`, `answers_from`, `absent` | list | new: card A7, meaning in C6; P enters the same four in `evidence` |
| links | all | as today | obligation, test, check, evidence |
| reds | `cause` | text | a word of S2's list (C3-3), or the author's own |
| | `root_cause`, `run`, `bug`, `text` | as today | `text`: what failed |
| | `evidence` | refs:evidence | new: what tells the readings apart |
| | `acts` | text | new: who acts next (product team, test author, environment, person) |
| | `tests` | refs:tests | new: the tests that were red |
| | `change`, `ground`, `how` | text, ref:*, text | new: card A16 |
| bugs | `title` | text (renames `text`) | the symptom and where it shows |
| | `severity`, `scale` | text | new: the project's word; the step of the common scale (`critical`, `major`, `medium`, `low`); `scale` is absent when the project's word stands for no step |
| | `severity_why` | text | new: the harm and how probable it is; missing, it is no debt and holds no gate |
| | `file` | path | new: the file that describes the bug, under the project's root |
| | `found_by`, `confirmed` | text | new: as in `defects`; `found_by` is a stage id |
| | `red_test` | text | new: the test that shows the bug, or `none: <why no test can show it>` |
| | `impact`, `origin`, `build`, `looked_around` | text | new: the bug page's own list |
| | `manifestations` | list | new: each input or path that shows the same cause |
| | `steps`, `expectation`, `source`, `fact`, `repro`, `evidence`, `linked`, `duplicates` | as today | |

Behaviour:
- `factory record add` accepts and `record.Load` returns every field above.
- `diff_hunks.path`, `tests.test` and `tests.files` are kept byte for byte, a file in another repository or a deleted file included. The secret check of `scalar` still applies.
- The writer of `cases`: at stage `tests` the group's tester in the thin pass, the case author alone from S1-8 on; at stage `reds` the analyst. It is a rule of the briefs: a record row does not say which agent wrote it (`edit.go::append` writes one author for all), so no code can check it. This closes L-419PKP (C-F3).

edges:
- a test in another repository -> kept as written (invariant: no work is lost because its place is unfamiliar);
- a check mode the factory does not know -> kept, `why` says what it means (Every choice has an otherwise);
- a supplied case with no expected result -> the case is kept, its check's expectation is `none` with a question, the rest goes on (FACTORY.md section 6);
- a bug with no severity -> kept with the field absent (FACTORY.md section 4: severity is nowhere required);
- more than one source for one requirement -> one expectation row, all sources in `source` (the record admits one live row);
- a level, a severity or a case form the lists do not name -> kept as written (Q9);
- the project's own case file corrected in place at `reds` -> `record/edit.go::revision` refuses a later stage's revise at the same `path`; the old row is ended with `factory record stale` and the corrected case added as a new row (invariant: the earlier stage's row is not rewritten silently).
test: `record_test.go`, one table: {a `tests` row naming `tests/test_a.py::test_x`; scale `lab` kept as written; a `cases` row with form `gherkin` kept, one with no `path` refused; a `tests` row naming a file outside the project; a `diff_hunks` row of a deleted file; a `checks` row with mode `pairing`, `why`, a `check_group` and scale `unit` (one level word in the file: a second one makes a pair and the ratchet reports both); a `bugs` row with all new fields; a `bugs` row with no `severity_why` accepted; an old field name refused with its door}. The first row fails today.
fixtures S1's builder changes for C1: in `record_test.go` `rung` becomes `scale`, and `check_group` moves from the `expectations` rows to a `checks` row; `TestRefusedStages` expects `rung: outside` to be refused: that row becomes `{"requirement": "REQ-99"}`; the row `word:Q-1` of `TestLocalFiles` goes; in `exit_check/check_test.go` the `bugs` row's `text` becomes `title`.
project differs: levels, severity words, test places and bug forms are the project's words, kept as written. free agent: no worse: one row per thing it already says in prose. harness: none named.

### C2 (thin). Lines the briefs need

owns: none. S1's builder enters the three texts word for word at build step 4, in `factory/data/assignments.yaml`, each in the `performer` row of its stage, after S1-5's own edits, directly before `Why:`. S1-5's sentences stay.
The `performer` rows of `plan` and `reds` get `"default_of": "entry:team_rules"` on the line of their `text`, as `free_final` has it: the level and severity words are defaults the project's rules replace. The story golden gets allow rows in `forge/universality-names.json` for the same words, as `golden.json` has them, and for `smoke`, which S1-5 puts into `product`; S1-5 owns that file at step 4. Seven rows are added (`unit`, `integration`, `e2e`, `exploratory`, `critical`, `major`, `smoke`), and the commit carries one line for each: `ratchet-raise: universality-names.json <path of the golden>::<token> -- <W-n | D-n>`. The id is a live word or decision in `forge/owner-words.yaml` of the branch; a decision is enough, no ceiling rises (the Architect writes the record before step 4).

`plan`:
> Read the developer's change with the project's own version control or review tool, from the commit it began at to the one under test. Record one `findings` row with `about` `plan:change`: `outcome` `done`, with the tool and the two ends you compared in `text`; `not_applicable` with `why` when the story has no code change; `unavailable` with `attempts` when you could not read it. Then write one `diff_hunks` row per changed piece: `path`, `text`, and either its `requirement` or `out_of_scope`; one row may name a file or a pattern whose pieces need the same answer. With no such row the section gets its empty word: `no_diff_hunks` when there is no code change, `change_unreadable` when you could not read it. For each requirement write one `expectations` row: `kind` is explicit_requirement, reference, confirmed_precedent, person_word, other or none; `source` is the place with its words quoted, `found:<place>: "<quote>"`, or `answer:<task>/<n>`. The product's own code and common sense are never a source. `none` means that nothing reliable says it: it becomes a question, and no test asserts a value. In each check give `check_group`, the project's word in `level`, and in `scale` unit, component, api, integration, e2e, manual, exploratory, or your own word when none fits. `mode` is auto, manual, person (only a person can do it), none, or your own word; every one but auto and manual has its `why`.

`tests`:
> Write the `tests` row before the test's first run: `what` it checks, as a person would say it; `test`, the file and test name; `files`, every other file you wrote for it. Say which outside sides were `real`, `substituted` or `absent`; with none, `real` holds "no outside side". A check walked by hand says the same on its `evidence` row. A double for the product's own part is no outside side. `answers_from` has one entry per substituted side, in the same order: contract, documentation, recorded_from_real, person_word, project_base (the project's own mock base) or other, a colon, and the source in words with its date. A side whose answers have no source is not substituted: ask the person where one answers; the check stays open either way. A `cases` row needs its `path`, a file you can open: a case kept in another system, or given in words, is saved as text in the request's folder, and `place` says where it lives. An old test or case you changed has `origin` `existing` with `where`, `action`, `how` and `lost` (a check still needed that nothing makes any more); an old case also keeps its own id and title in `original`. A supplied case keeps its supplier in `supplied_by`, its own id and words in `original`. If you change a test after it was red, write a `reds` row with `tests`, `change` (to_approved, new_expectation or other), `ground` and `how`.

`reds`:
> Write one `reds` row per red: `cause`, `root_cause`, the `evidence` that tells the readings apart, `acts` (who acts next) and the `tests` that were red; for a test you changed also `change` (to_approved, new_expectation or other), `ground` and `how`; an old test you changed also gets its `tests` row, new or revised: `what`, `test`, `origin` `existing`, `where`, `action`, `how`, `lost`, and a `links` row that names it. Write one `bugs` row per root cause, by the bug page: `title` (the symptom and where it shows), `steps`, `expectation` with its `source`, `fact`, `repro`, the description in `file`, `found_by` (the stage that first saw it), `confirmed` (repeated, by evidence only, not confirmed), `severity` in the project's word, `scale` critical, major, medium or low, left out when that word stands for none of them, `severity_why` (the harm and how probable it is), each input or path with the same cause in `manifestations`, and in `red_test` the test that shows it, or `none: <why no test can show it>`. What else the page asks goes into `impact`, `origin`, `build`, `duplicates`, `looked_around`.

With S1-8 (later) the automator's text gains "You write no `cases` row: a wrong case goes back to its author.", and the case author's "You alone write `cases` in this stage. A supplied case keeps its supplier and its original id."
edges: a word the lists do not name -> kept by C1 (invariant: no answer is lost to a list); nobody to ask -> the check stays open and the report names it (section 6).
test: S1's brief test at step 4: every word in backticks in the three texts is a section or field of `record-schema.yaml`, a word of `empty-outcomes.yaml`, or in the test's own list of values (`done`, `not_applicable`, `unavailable`, `existing`, `none`, `plan:change`, the forms `found:`, `answer:`, `none:`). `python -B forge/tools/universality.py` -> no new site.
project differs: tools, words and places are the project's. free agent: no worse: its brief is untouched. harness: none named.

### C3 to C8 (later)

C3 to C8, section 4's rules for the predicates and section 7's two texts stand in `20261224-story-flow-part-C-later.md`; each node is redrafted before it is built.

## 4. How the predicates are built in

The predicates are later: their signature and build order stand in the later file. Here: who reads what C1 and C2 change.

Readers. A Grep over the branch's `*.go` for the section names hit 23 files. Of the story's non-test code: `record/{fields,history,trace}.go`, `exit_check/trace.go`: none names a renamed or removed field but `trace.go::resultGap` (`status`, S1's at step 1); the type `rung` and the closed `form` are read by the code C1's request to S1 changes. Hits in `tools/free`, `dashboard`, `rows` and `pages_check` were counted, not opened (free's own `checks` and `tests` are other data). `exitChanges` has two callers outside tests, both in `free/changes.go`.
Blind spots, searched in r2: `record-schema|expectation-sources|diff_hunks|check_group|e2e_ui`, no case, over `factory`, `.claude`, `measure/tools`, `.github`, `forge/tools`, `forge/tests`, `CLAUDE.md` and `AGENTS.md` of the read copy: 46 hits in 19 files (control `free-stages`: 56 in 10). Outside `factory/` two hits, no reader (`forge/tools/ci.py`, `forge/tests/test_budgets.py`). In it: the schema's code and tests (S1, step 1); three craft pages that name `check_group` rightly; `craft/levels.md` keeps `e2e_ui` (Q9).
Added in r3: `forge/universality-names.json` gets allow rows (C2). A search for its name over `forge/tools`, `forge/tests`, `.github`, `factory`, `measure/tools` and `.claude` of main hits four files: its one reader in code `forge/tools/universality.py`, the test `forge/tests/test_budgets.py`, and two texts, `factory/RULES.md` and `.claude/agents/critic.md`; all unchanged.

## 5. Differs from the free request

| what | free request | story | reason |
|---|---|---|---|
| bug row's names | `defects`: `title`, `severity`, `scale`, `file`, `found_by`, `confirmed` | the same names and words in `bugs` | same; the section keeps the frozen name `bugs` |
| bug's content | in the bug's file only | also fields (`steps`, `fact`, `source` ...) | the next stages and the "bug or not" stop read the record |
| reason of a severity | in the bug's text; no gate asks | `severity_why` | five of eight bugs of release 1.2.0 had none |
| a test | entry in `save.json` `tests.list`: `what`, `test`, `result`, `why` | `what`, `test`; the result is a row of `results` | a result belongs to an obligation, several per test |
| `level`, `scale` of a test | on the row of counts | on the test's check, under the same two names; `scale` also has `manual` and `exploratory` | the plan chooses the level before a test exists; not every check is an autotest |
| an old test or case changed | `existing`: `what`, `where`, `action`, `how`, `lost` | the same names on the `tests` or `cases` row, `origin: existing` | one row per test instead of a second list |
| a source; the permission for changed files | `found:<place>`, `answer:<task>/<n>`; `exitChanges` | the same | no difference |
| changed files, naming | not asked | C.4 | only the story promises that each file traces to the record |
| the developer's change | read by the planner, named nowhere | `diff_hunks`, C.1 | the story's plan is approved by the person against this list |
| source of expectation | words in a finding | `expectations` row, C.2 | the critic and the stop judge it before any test is written |
| sides of a check | words by the test-doubles page | four fields, C.3 | FACTORY.md section 3 asks for it at the exit of `tests` |
| a test changed after a red | words by the red-analysis page | `reds` row, C.5 | the plan was approved; a silent change breaks the approval |
| case file | none | `cases.path` | `record/files.go` hashes it by this name |

## 6. Answers for the whole part

- `project differs:` paths, levels, severity words, mock tools, version control and change bases are the project's own and are kept as written. Section and field names and the ids of C5: n/a -- package-internal.
- `free agent:` no worse: nothing here refuses an action. A free request gets the craft lines of C3 later; its gates stay.
- harness: no node names one. With no subagent the leading agent writes the same rows itself; the critic's judgments named here are then not independent and the report says so (S1, S2).
- comparison and night: nobody is asked. A missing source is `none`, a change that cannot be read and an open question are named in the report.

`otherwise:`

| choice | a case it does not name |
|---|---|
| `kind`, id in `answers_from`, `change` | kept, treated as `other`, shown as provisional |
| `mode` | kept, `why` says what it is |
| `checks.scale` | kept as written; shown under its own name |
| `cases.form`, `cases.place` | kept as written; a case with no file of its own is saved as text and `place` says where it lives |
| `cause` | kept; the words are S2's |
| `outcome` of `plan:change` | `asked` stays open and travels; the list is S1's |
| `severity`, `scale`, `origin`, `confirmed`, `action`, `acts` | kept as written, no gate reads them |
| list of changed files not available | unknown, named at once, no return, never met |
| a file neither test nor finding fits | a finding `about: file:` in free words |
| free words where the person was asked | read by the asking stage (S2); never a source until an answer is recorded |

## 7. Requests to other parts

Thin: C1's request to S1 and C2's marker and allow rows, both S1's builder's. The two later texts, for S2's S2.9 and for the critics, stand in the later file.

## 8. Forks (ruled in the seams file, section 5)

- C-F1: (b), by A2: with no git or no baseline the report names C.4 at once as not compared, with no return.
- C-F2: (b): C.4 runs once, after the last group.
- C-F3: (a): the brief alone says who writes `cases`.
- C-F4: decided after the thin pass, by whether such files occurred in its two story runs.

Small choices closed here: flat lists for the sides, no new type; one data file for both source lists; `source` replaces the old `reference_from` and `question`.

## 9. What the part costs per story (estimate, not verified: no story has run on the led road)

Basis, as in the other parts: the free agent on LOCAL-1 about 410 s and 1.1 USD; one handed step of release 1.2.0 about 460 s and 1.3 USD. Assumed story: 10 requirements, 15 checks, 12 changed pieces, 15 cases, 12 tests with 15 links, 3 reds, 6 bugs.

| what | thin | full |
|---|---|---|
| rows written | about 100 rows of 60 to 120 tokens: 6,000 to 12,000 output tokens | the same |
| tool calls | 5 to 8 `factory record add` with many rows each | the same |
| brief text | about 1,000 tokens over three briefs | craft lines about 250, plus the debts of a return |
| returns | none | expected one per story from this part |
| critic | none | reading 100 rows: about 10,000 tokens per critic |
| **time and price of the rows** | **120 to 290 s, 0.4 to 1.2 USD** | the same, plus one return: 150 s and 0.4 USD (S2's figure) |

How the figure is made, `estimate, not verified`: part P prices 3,000 to 5,000 written tokens of record rows at 60 to 120 s and 0.2 to 0.5 USD; the same rate is applied to C's 6,000 to 12,000. That is 0.3 to 0.7 of the free agent's time and 0.4 to 1.1 of its price.
In the sum: the rows are written inside `plan`, `tests` and `reds`, and a free request's step already writes its plan, tests and bugs, so an unmeasured part of the figure is in the 460 s of a step. If none of it were, the thin story of the seams file's section 7 would take about 3020 to 3340 s and 8.4 to 9.9 USD: 7.4 to 8.1 times the free agent's time, 7.6 to 9 times its price.
The thin pass replaces the figure: time and price per stage from its README, rows per section from `record.yaml`.
Where it saves: later stages read the expectation with its quote and do not search the sources again.
To cut cost first: one `diff_hunks` row per behaviour, not per hunk.

## 10. Reading trail

Read whole: the frame v3, then spine and Frozen now of v4; both verdicts; the code recon t-10964CWD; FACTORY.md; RULES.md; cards-after-one-road-b; architect-queue-5; the README of release 1.2.0. Branch: `record-schema.yaml`, `stages.yaml`, `empty-outcomes.yaml`, `gate-rules.yaml`, `knowledge-keys.yaml`; `exit_check/{trace,predicates,check,result}.go`; `changes/changes.go`, `free/changes.go`; `record/{fields,edit,story,trace,files,details}.go`; `rows/schema.go`; the pages red-analysis, test-doubles, bug. Main: `assignments.yaml`, `free-stages.yaml`.
Read in part: `record/history.go`, `paths.go`, check-selection; main's `free/gates.go` (`gateSave` on) and `free/changes.go`; the old texts and work-list notes of the cards.
Not read: the design recon t-10961CWD (the frame and the verdicts carry its facts); `record_cli.go`; impact-analysis beyond a search, so craft line 2 is placed by its neighbour line.
Revision r2: the seams file, the frame v5 and the second seams review whole; the first review's findings B6 to N9; part P whole; S1 and S2 in part. The code was read in the copy `story-flow-read` (779925c7, before main was merged in) and in main; the branch's head 70f772a5 has no checkout, so its files were not read. `lost` is in main's `existing` rows and not in that copy.
Revision r3: the review of part C and the seams file v5 whole; of the reviews of S1 and D the findings on this part; parts S1 (S1-5, S1-6) and D (D-1, D-2); of main `forge/tools/universality.py` and `forge/universality-names.json`. Claims on the merged branch are the reviews'.
Owner's words are cited as FACTORY.md, the frame and the first verdict quote them; the registry was not opened.
