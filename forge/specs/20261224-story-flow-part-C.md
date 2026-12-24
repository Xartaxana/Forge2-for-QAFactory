# Story flow, part C: changes and expectations (t-10977CWD, L-579IMT)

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
| C3 craft lines | C3-8, A8, A7 | later, with C5 | 4 craft lines, by the one craft builder | 0 |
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
- "as today", and every field not named here: the branch's row unchanged. A renamed field keeps its old `readers` and `from_stage`; "removed" and the old names go.
- a new field: `readers` `["docs_build"]`, and `["docs_build", "exit_check", "record"]` for a `ref` or `refs` type; `from_stage` `plan` in `checks`, `expectations` and `diff_hunks`, `tests` in `cases`, `tests` and `reds`, `reds` in `bugs`. C4 to C8 add `exit_check` to the fields their predicates read.
- the top key `levels` becomes `["unit", "component", "api", "integration", "e2e", "manual", "exploratory"]`; `about_tags` gains `file`.
No field here has an `enum`. `text` means free text; a word outside a list given here is kept as written.

| section | field | type | meaning |
|---|---|---|---|
| expectations | `requirement` | ref:requirements | as today |
| | `kind` | text | how the right result is known: a word of C3-8, or the author's own word |
| | `source` | text | new: the place and its words quoted: `found:<place>: "<quote>"` or `answer:<task>/<n>` |
| | `readiness` | text | as today |
| | `check_group` | removed | moved to `checks`: a group is a group of checks |
| checks | `check_group` | text | new: the group's name; S1's leader reads it, none means the group `all` |
| | `scale` | rung (renames `rung`) | a word of `levels`, or `other: <word>`; `level` stays the project's word |
| | `mode` | text, the enum removed | `auto`, `manual`, `person`, `none`, or the project's own word |
| | `why` | text | new: why no automated or manual check is made; also the reason of an own word |
| diff_hunks | `path` | text (was path) | the file as the project's tool prints it; a pattern for generated files |
| | `text` | text | what changed, in words, with the place (function, key, rule) |
| | `requirement` | ref:requirements | new: the requirement this piece serves or may break |
| | `out_of_scope` | text | new: why the piece needs no requirement (formatting, a lock file) |
| cases | `checks`, `path`, `place`, `form`, `sha256` | as today | `path` is a file the factory opens, anywhere under the project's root (R10); `place` is where the project keeps the case |
| | `origin` | text | new: `new` or `existing` |
| | `supplied_by`, `original` | text | new: who gave a ready case; its own id and words (direct entry, S1) |
| | `where`, `action`, `how`, `lost` | text | new: only for an old case that was changed |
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
| | `severity`, `scale` | text | new: the project's word; the step of the common scale (`critical`, `major`, `medium`, `low`) |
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
- more than one source for one requirement -> one expectation row, all sources in `source` (the record admits one live row).
test: `record_test.go`, one table: {a `tests` row naming `tests/test_a.py::test_x`; one naming a file outside the project; a `diff_hunks` row of a deleted file; a `checks` row with mode `pairing`, `why`, a `check_group` and scale `e2e`; scale `other: lab` kept, scale `lab` refused; a `bugs` row with all new fields; a `bugs` row with no `severity_why` accepted; an old field name refused with its door}. The first row fails today.
fixtures S1's builder changes for C1: in `record_test.go` `rung` becomes `scale`, and `check_group` moves from the `expectations` rows to a `checks` row; in `exit_check/check_test.go` the `bugs` row's `text` becomes `title`.
project differs: levels, severity words, test places and bug forms are the project's words, kept as written. free agent: no worse: one row per thing it already says in prose. harness: none named.

### C2 (thin). Lines the briefs need

owns: none. S1's builder enters the three texts word for word at build step 4, in `factory/data/assignments.yaml`, each in the `performer` row of its stage, directly before `Why:`. In `plan` S1-5's sentence "Read the developer's change ... what you tried." goes; its sentence on groups stays, and so do its sentences in `tests` and `reds`.

`plan`:
> Read the developer's change with the project's own version control or review tool, from the commit it began at to the one under test. Record one `findings` row with `about` `plan:change`: `outcome` `done`, with the tool and the two ends you compared in `text`; `not_applicable` with `why` when the story has no code change; `unavailable` with `attempts` when you could not read it. Then write one `diff_hunks` row per changed piece: `path`, `text`, and either its `requirement` or `out_of_scope`; one row may name a file or a pattern whose pieces need the same answer. With no such row the section gets its empty word: `no_diff_hunks` when there is no code change, `change_unreadable` when you could not read it. For each requirement write one `expectations` row: `kind` is explicit_requirement, reference, confirmed_precedent, person_word, other or none; `source` is the place with its words quoted, `found:<place>: "<quote>"`, or `answer:<task>/<n>`. The product's own code and common sense are never a source. `none` means that nothing reliable says it: it becomes a question, and no test asserts a value. In each check give `check_group`, the project's word in `level`, and in `scale` unit, component, api, integration, e2e, manual, exploratory or `other: <word>`; a `mode` that is neither auto nor manual has its `why`.

`tests`:
> Write the `tests` row before the test's first run: `what` it checks, as a person would say it; `test`, the file and test name; `files`, every other file you wrote for it. Say which outside sides were `real`, `substituted` or `absent`; with none, `real` holds "no outside side". `answers_from` has one entry per substituted side, in the same order: contract, documentation, recorded_from_real, person_word, project_base (the project's own mock base) or other, a colon, and the source in words with its date. A side whose answers have no source is not substituted: ask the person and leave that check open. An old test or case you changed has `origin` `existing` with `where`, `action`, `how` and `lost` (a check still needed that nothing makes any more). A supplied case keeps its supplier in `supplied_by`, its own id and words in `original`. If you change a test after it was red, write a `reds` row with `tests`, `change` (to_approved, new_expectation or other), `ground` and `how`.

`reds`:
> Write one `reds` row per red: `cause`, `root_cause`, the `evidence` that tells the readings apart, `acts` (who acts next) and the `tests` that were red; for a test you changed also `change`, `ground` and `how`. Write one `bugs` row per root cause, by the bug page: its description in `file`, `severity` in the project's word, `scale` critical, major, medium or low, `severity_why` (the harm and how probable it is), each input or path with the same cause in `manifestations`, and in `red_test` the test that shows it, or `none: <why no test can show it>`.

With S1-8 (later) the automator's text gains "You write no `cases` row: a wrong case goes back to its author.", and the case author's "You alone write `cases` in this stage. A supplied case keeps its supplier and its original id."
edges: a word the lists do not name -> kept by C1 (invariant: no answer is lost to a list); nobody to ask -> the check stays open and the report names it (section 6).
test: S1's brief test at step 4: every word in backticks in the three texts is a section or field of `record-schema.yaml`, a word of `empty-outcomes.yaml`, or in the test's own list of values (`done`, `not_applicable`, `unavailable`, `existing`, `none`, `plan:change`, the forms `found:`, `answer:`, `other:`, `none:`).
project differs: tools, words and places are the project's. free agent: no worse: its brief is untouched. harness: none named.

### C3 (later, with C5). Craft lines

owns: none; applied by the one craft builder. The words reach the thin pass through C2. Exact text:

1. `craft/check-selection.md`, What the expected result may rest on, new first line: "Say for each requirement how its right result is known: `explicit_requirement` (a source states it), `reference` (another version or product that is right by agreement), `confirmed_precedent` (an earlier decision or accepted case, quoted), `person_word` (their answer), `other` (your words, and why it is reliable), or `none`.", then C2's two sentences on what is never a source and on `none`.
2. `craft/impact-analysis.md`, beside its line on comparing what was asked with what the change does: the first sentence of C2's `plan` text, then "Say which two you compared: a change merged before you started shows in no list of files changed today. Name every changed piece with its requirement, or why it needs none."
3. `craft/test-doubles.md`, Where each answer comes from, new last line: "Name the source by one word: `contract`, `documentation`, `recorded_from_real` with its date, `person_word`, `project_base` with its date, or `other` in your words with why it is reliable."
4. `craft/levels.md`, the default rungs: `e2e_ui` becomes `e2e` and `component` joins (R9). Until then the page names a word the schema refuses; C2's `plan` text gives the right ones.

test: a package test that every id of `data/expectation-sources.yaml` stands on its page.
project differs: the words are defaults, the project's own go under `other`. free agent: these lines serve a free request too. harness: none.

### C4 (later). A8: the developer's change under test

Delivers a check of the rows C2's `plan` text asks for: one `findings` row `about: plan:change`, one `diff_hunks` row per changed piece, or the empty word `no_diff_hunks` or `change_unreadable` (S2's N3).

Predicate C.1 `change_named`, at the exit of `plan`:
1. exactly one live `plan:change` finding; `done` needs `text`, `not_applicable` needs `why`, `unavailable` needs `attempts`;
2. `done` with an empty section is a debt: "The change was read and no piece is named." `asked` with its question id is no pass: it is an open state S2 carries;
3. each live `diff_hunks` row has `path` and `text`, and either a live `requirement` or `out_of_scope`, not both and not neither.
Door: "Name each changed piece with its requirement or why it needs none; if the change cannot be read, declare that and say what you tried."
Code never says that all pieces are named. That is the plan critic's (section 7).

owns: `factory/tools/exit_check/expect.go`, `factory/tools/exit_check/expect_test.go`.
edges:
- a change already committed before the story began -> the executor compares the change's own base and head; the finding names both. `changes.Since` is not used here (invariant: the list of what agents changed is never taken for the developer's change);
- no access to the code -> `change_unreadable`; the report says the change was not compared with the plan (invariant: an unknown is never a pass);
- a base narrower than the ticket's change -> code cannot see it; both ends stand in the finding, the critic checks them;
- the change moves after the plan (a new push) -> the executor of the later stage records a finding and a late requirement by S2's road; the approved plan is not edited;
- no version control, but the person gives a patch or a build pair -> `done`, `text` names what was compared.
test: `expect_test.go`, C.1: done and empty -> debt (the strongest); each outcome with and without what it needs; no finding; a row with neither `requirement` nor `out_of_scope`, and with both.
project differs: which tool, which base -> found by the executor, else the person's word. free agent: no worse: it reads the diff too; the row makes an unread change visible.

### C5 (later). C3-8: where an expected value comes from

Delivers one data file, its one reader and C.2, with C3's craft lines. `factory/data/expectation-sources.yaml`, schema `expectation-sources/1`, two lists of rows `{id, words, needs}`, the words as C3 gives them:
- `expectations`: explicit_requirement, reference, confirmed_precedent, other (each needs `source`); person_word (`answer`); none (nothing);
- `answers`: contract, documentation, recorded_from_real, project_base, other (each needs `source`); person_word (`answer`); none (nothing).

Reader `rows.ReadExpectationSources(root) (ExpectationSources, error)` in `factory/tools/rows/sources.go`, by `local.PackageData` as `rows.ReadSchema` does. It refuses a file with a blank or doubled id, an unknown word in `needs`, or a list without `other` and `none`. `needs` holds two words: `source` (words after the kind, nonblank) and `answer` (an `answer:<task>/<n>` that `knowledge.Answers` finds).

Predicate C.2 `expectation_sourced`, at the exit of `plan`:
1. each live requirement has a live expectation with a `kind`;
2. the kind's `needs` are met; a kind outside the file is treated as `other` and shown with its own word in the result's `provisional` list (`exit_check/result.go::Provisional`);
3. a check whose `mode` is neither `auto` nor `manual` has `why`;
4. a requirement whose expectation is `none` has no check with `mode: auto`.
Door: "Say how the right result is known and quote the source; if nothing reliable says it, write none and ask the person."

owns: `factory/data/expectation-sources.yaml`, `factory/tools/rows/sources.go`, `factory/tools/rows/sources_test.go`; C.2 in `expect.go`.
edges:
- a requirement with no test -> its check is `manual`, `person` or `none` with `why`; the existing `trace.go::requirePlan` still demands a check for every requirement (invariant: nothing required is silently unchecked);
- a test with no requirement -> the existing `trace.go::executionGap` names it; doors: link it, or record a late requirement by S2's road. An old regression test the project already had is a run row of P, not a `tests` row;
- `person_word` whose answer does not exist -> debt naming the missing answer;
- only common sense says it -> kind `none` and a question; answered, the requirement gets the answer as its source;
- a source that is the product's own code -> code cannot see it; the plan critic's criterion (P20);
- the story's requirement and a reference disagree -> the requirement wins, `source` says so.
test: `sources_test.go`: the shipped file reads; no `other`, a doubled id -> refused. `expect_test.go`, C.2: one row per debt of points 1 to 4, each kind met, an own word -> provisional.
project differs: a project's own word -> kept, treated as `other`. free agent: no worse; no gate asks a free request.

### C6 (later). A7: the real or substituted side, and where its answers come from

Delivers on `tests` rows, and on `evidence` rows that no `links` row names (a manual pass, a direct observation):
the outside sides that were `real`, those a double stood for (`substituted`), those the check did without (`absent`), and `answers_from` as C2's `tests` text says (`recorded_from_real: provider sandbox, 3 December`). Evidence named by a link takes the sides of its test, so nothing is written twice.

Predicate C.3 `sides_named`, at the exit of `tests`, per group:
1. at least one of `real`, `substituted`, `absent` is there;
2. `answers_from` is as long as `substituted`;
3. each entry's id has its `needs` met; an unknown id is treated as `other` and shown as provisional;
4. an entry `none` is a debt.
Door: "Name the source of each substituted answer, or ask the person, take the double out and leave that check open."

What the report says: a result whose evidence and tests are all on `substituted` sides is "checked only on a mock" and never stands for the real side (D-1, later). Whether the double replaces the product itself is the tests critic's judgment.
The project's mock base is a text row of project knowledge; `project_base` names it in `answers_from`. It has no knowledge key (R9, F7).

owns: C.3 in `expect.go` and its tests.
edges:
- a substituted side with no answer source -> `none`: the answer is not written, the person is asked, the check stays open and the rest goes on (invariant: no double answers from invention). In comparison and night: named as open;
- a double inside a unit test for its own collaborator -> not an outside side, no entry;
- lists of unequal length -> debt naming both lengths; never paired by guess;
- one side real in one test and substituted in another -> two rows, each says its own.
test: C.3: lengths differ, `none`, manual evidence without sides -> debt; linked evidence without sides -> met; an own word -> provisional; only this group's rows are read.
project differs: any mock tool or none -> words only. free agent: no worse; `craft/test-doubles.md` already asks the same of it.

### C7 (later). C3-4: what the agents changed, against the record

Built only by C-F4. Delivers: at a stage's end, each project file changed since the request began is named by the record.
1. In `free/changes.go` take out of `exitChanges` the part that lists the changed files outside the work folder: `changed(s, rec) ([]changes.Change, why string, err error)`. `exitChanges` calls it and behaves as before.
2. The leader gives this list to the exit check in `Input`; the exit check runs no git and does not import `free`.
3. Predicate C.4 `agent_changes_named`: a changed file is named when a live row of any stage names it: `tests.test`, `tests.files`, or a `findings` row `about: file:<path or pattern>`. The place in `tests.test` is read by `paths.Place`; names compare by `paths.Same`; a pattern by `opened.Match`. A pattern whose first segment holds a wildcard is not accepted.
Door: "Name each file in the row of the test it belongs to, or record a finding about it: what it is and why it changed; a file you did not touch: say so."

Main's question keep or undo stays as it is, after the gate. When: at the exit of every stage with a G gate, once, after its last group (R8, C-F2).

owns: `factory/tools/exit_check/changed.go`, `changed_test.go`; the extraction in `factory/tools/free/changes.go`.
edges:
- an agent's change outside what the record names -> debt with the path; nothing is undone;
- the person changed the file herself meanwhile -> a finding `outcome: not_applicable`, `why`: "not changed by this work" (invariant: her work is never reported as the factory's silently);
- a file created and removed again -> not listed; an ignored file -> not listed (git's rules);
- a dozen generated files in one folder -> one finding with a pattern such as `file:dist/**`; every file is still listed when unnamed, never a count alone;
- a file with no readable hash (a folder that is its own repository) -> listed, needs a name;
- no git or no baseline -> unknown, never met: no executor can change it, so it costs no return and the report names it at once as not compared (A2, C-F1).
test: `changed_test.go`: unnamed -> debt; list unavailable -> unknown; `file:**` refused; named by each of the four ways. `free/changes_test.go` stays green unchanged.
project differs: another version control or none -> unknown, named. free agent: no worse; it refuses no action.

### C8 (later). A16: a test changed after a red

Delivers: a test that was red and is different now has a reason in the record.
It reads two later fields of P (R9): `runs.failed` (refs:tests, the executor's word) and `runs.test_files` (`<path> <sha256>` for each file in `test` and `files` of those tests), taken when the row is written by `changes.Hash`: today's unexported `hash`, exported, no other change.
Who changes a red test's file writes a `reds` row, at stage `tests` as well as at `reds` (the section is optional there today):
- `tests`: the test rows; `change`: `to_approved` (the test was wrong and now says what the approved expectation says), `new_expectation` (the expected result itself is another one now) or `other`; `ground`: the row it rests on; `how`: what is different.

Predicate C.5 `red_change_grounded`, at the exit of `tests` (this group's tests) and of `reds` (all):
1. for each run row with failed tests: each stored file whose hash now differs has a live `reds` row that names a test of this file and has `change` and `how`;
2. `to_approved` names a live `expectations` row;
3. `new_expectation` names a live `requirements` row, or a `questions` row that S2 counts as answered, with a higher `seq` than the run;
4. any other word is treated as `other`: it needs `how`, and is shown as provisional.
Door: "Say what kind of change it is and what it rests on; if nothing supports a new expected value, put the old one back."

owns: C.5 in `changed.go`; `factory/tools/changes/changes.go` (export of `hash` only).
edges:
- a red whose expectation was wrong, not the product -> cause `case_or_expectation_error`, `change: new_expectation`, `ground` a later requirement or answer; the approved plan is not approved again (W-465JGZ);
- a value changed to match the product with no such ground -> debt (invariant: an expected value never follows the product);
- a test uncommitted at the red and unchanged since -> no debt, the hash is of the content;
- one file with three red tests -> one row naming any of them serves the file;
- a test file deleted after the red -> hash `absent`, a change like any other;
- the test row was written after its first run, or the run has no hashes -> unknown: "changes after this red were not compared", never met;
- `other` that hides a new expected value -> code cannot see it; the tests critic and the report critic read these rows against the file.
test: `changed_test.go`, C.5: changed with no row, `new_expectation` with an older requirement, `to_approved` with a stale expectation -> debt; no hashes -> unknown; unchanged, or a later requirement -> met.
project differs: no version control -> works, hashes need none. free agent: no worse; here the change is shown.

## 4. How the predicates are built in

One signature (R8): `func(in Input) (debts []Gap, unknown string, provisional []Provisional)`. S2 defines `Input` in `tools/exit_check`, assigns the row ids and keeps the one map from name to function. The source words are read from `Input`'s package root by `rows.ReadExpectationSources`. `Input`'s function on an answered question must take both a `questions` row id (C.5) and `answer:<task>/<n>` (C.2, C.3). `Gap` holds row id and words. `unknown` nonempty never becomes `met`.

Order of the later nodes, after S2's `Input`: C3, C4, C5, C6 together (one file, one test file); then C7, and C8 after P's two fields. Each node: `gofmt`, `go vet`, the tests of the packages it touches; of `./tools/free` only the change tests, since the whole package took 291 s in one run (architect-queue-5).

Readers. A Grep over the branch's `*.go` for the section names hit 23 files. Of the story's non-test code: `record/{fields,history,trace}.go`, `exit_check/trace.go`, unchanged by C1: none names a renamed or removed field. Hits in `tools/free`, `dashboard`, `rows` and `pages_check` were counted, not opened (free's own `checks` and `tests` are other data). `exitChanges` has two callers outside tests, both in `free/changes.go`.
Blind spots, searched in r2: `record-schema|expectation-sources|diff_hunks|check_group|e2e_ui`, no case, over `factory`, `.claude`, `measure/tools`, `.github`, `forge/tools`, `forge/tests`, `CLAUDE.md` and `AGENTS.md` of the read copy: 46 hits in 19 files (control `free-stages`: 56 in 10). Outside `factory/` two hits, no reader (`forge/tools/ci.py`, `forge/tests/test_budgets.py`). In it: the schema's code and tests (S1, step 1); three craft pages that name `check_group` rightly; `craft/levels.md` with `e2e_ui` (C3, line 4).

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
| `checks.scale` | kept as `other: <word>`; a bare unknown word is refused with its door |
| `cause` | kept; the words are S2's |
| `outcome` of `plan:change` | `asked` stays open and travels; the list is S1's |
| `severity`, `scale`, `origin`, `confirmed`, `action`, `acts` | kept as written, no gate reads them |
| list of changed files not available | unknown, named at once, no return, never met |
| a file neither test nor finding fits | a finding `about: file:` in free words |
| free words where the person was asked | read by the asking stage (S2); never a source until an answer is recorded |

## 7. Requests to other parts

None is open: every request of the first draft is ruled in the seams file (sections 3, 4 and 6). Two texts are taken from here, both later:

- S2's S2.9, presence at the exit of `reds`: each red has `cause`, `root_cause`, `acts` and `evidence`; a product bug names a `bug`; each bug has `title`, `steps`, `expectation`, `source`, `fact`, `repro`, `file`. A bug with no severity, or a severity with no `severity_why`, is no debt.
- the critic lines, entered by S1 when S2's N8 lands. After `plan`: "Is every changed piece named, were the right two ends compared, does a source rest on the product's own code?" After `tests`: "Does a double replace the product itself, does a `change` called `other` hide a new expected value?"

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
Owner's words are cited as FACTORY.md, the frame and the first verdict quote them; the registry was not opened.
