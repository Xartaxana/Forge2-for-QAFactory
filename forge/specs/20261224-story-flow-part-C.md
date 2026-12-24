# Story flow, part C: changes and expectations (t-10977CWD, L-579IMT)

Draft by the designer, 24.12.2026, on the frame `20261224-story-flow-frame-plan.md` v4 (spine 0, W-785CWD included). Cards: C3-4 (L-324JGZ), A16 (L-351JGZ), A8 (L-331JGZ), C3-8 (L-328JGZ, with A15 merged in), A7 (L-330JGZ). "Main" is `C:/QAFactory/forge2-repo/factory`; "the branch" is `C:/QAFactory/forge2-wt/story-flow-read/factory`. No shell in this role: nothing below was run.

## 1. What this part gives

At the story's end each result can be traced: the developer's changed piece -> requirement -> where the expected value is known from -> check -> case or test -> what was real and what was substituted -> red -> cause -> bug. The factory adds record fields and, later, five small checks at stage exits. It lists no hunks, compares no meaning and runs no test.

Facts the draft rests on (carriers read):

- `tools/changes/changes.go::Since` gives each file that differs now from the request's baseline: path, content hash, path below the project. It covers commits made since the start. A change committed before the start is not in it. Main and the branch have the same functions.
- Main already checks changed files at every stage's end: `tools/free/changes.go::exitChanges` leaves out the work folder, places the person opened and changes she kept, and `runner.changes` asks one question, keep or undo. So the files it does NOT show are those inside opened places: there nothing says why a file changed.
- A record field of type `path` accepts only files under the story's own folder (`record/fields.go::checkPath`). So the branch's `tests.path` and `diff_hunks.path` can hold no file of the project, and no story could record a real test. Node C1 repairs this.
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
| C1 record fields | all | thin | data: `data/record-schema.yaml` (assembled by S1) | 0, test about 45 |
| C2 lines for briefs | all | thin | text, requests to S1 | 0 |
| C3 craft lines | C3-8, A8, A7 | thin | 3 craft lines, by the one craft builder | 0 |
| C4 C.1, the developer's change is named | A8 | later | code: `tools/exit_check/expect.go` | 20 |
| C5 the source words and C.2 | C3-8 | later | data file, reader, predicate | 30 + 35 |
| C6 C.3, sides and answers | A7 | later | code, same file | 30 |
| C7 C.4, the agents' files are named | C3-4 | later | code: `tools/exit_check/changed.go`, one extraction in `free/changes.go` | 40 |
| C8 C.5, a test changed after a red | A16 | later | code, `changed.go`; `changes.hash` exported | 45 |

Code in all: about 200 lines, all later (estimate).

## 3. Card texts, rewritten

### C1 (thin). The record fields of part C's eight sections

owns: the part C sections of `factory/data/record-schema.yaml` (S1 assembles the file); `factory/tools/record/record_test.go`, `trace_test.go`, `exit_check/*_test.go`, `cmd/factory/record_cli_test.go` (fixtures of the renamed fields only).
Every field not named here stays as on the branch. `text` means free text; a word outside a list given here is kept as written.

| section | field | type | meaning |
|---|---|---|---|
| expectations | `requirement` | ref:requirements | as today |
| | `kind` | text | how the right result is known: a word of C3-8, or the author's own word |
| | `source` | text | new: the place and its words quoted: `found:<place>: "<quote>"` or `answer:<task>/<n>` |
| | `readiness` | text | as today |
| | `check_group` | removed | moved to `checks`: a group is a group of checks |
| checks | `check_group` | text | new: the group's name; S1's grouping reads it |
| | `mode` | text, the enum removed | `auto`, `manual`, `person`, `none`, or the project's own word |
| | `why` | text | new: why no automated or manual check is made; also the reason of an own word |
| diff_hunks | `path` | text (was path) | the file as the project's tool prints it; a pattern for generated files |
| | `text` | text | what changed, in words, with the place (function, key, rule) |
| | `requirement` | ref:requirements | new: the requirement this piece serves or may break |
| | `out_of_scope` | text | new: why the piece needs no requirement (formatting, a lock file) |
| cases | `checks`, `path`, `place`, `form`, `sha256` | as today | the case file lies in the story's folder; `place` is where the project keeps it |
| | `origin` | text | new: `new` or `existing` |
| | `supplied_by`, `original` | text | new: who gave a ready case; its own id and words (direct entry, S1) |
| | `where`, `action`, `how`, `lost` | text | new: only for an old case that was changed |
| tests | `what` | text (renames `text`) | what the test checks, as a person would say it |
| | `test` | text (replaces `path`) | file and test name |
| | `files` | list | new: other files written for this test (helper, fixture, mock) |
| | `requirement`, `checks` | as today | |
| | `origin`, `where`, `action`, `how`, `lost` | text | new: as in `cases` |
| | `real`, `substituted`, `answers_from`, `absent` | list | new: card A7 |
| links | all | as today | obligation, test, check, evidence |
| reds | `cause` | text | a word of S2's list (C3-3), or the author's own |
| | `root_cause`, `run`, `bug`, `text` | as today | `text`: what failed |
| | `evidence` | refs:evidence | new: what tells the readings apart |
| | `acts` | text | new: who acts next (product team, test author, environment, person) |
| | `tests` | refs:tests | new: the tests that were red |
| | `change`, `ground`, `how` | text, ref:*, text | new: card A16 |
| bugs | `title` | text (renames `text`) | the symptom and where it shows |
| | `severity`, `scale` | text | new: the project's word; the step of the common scale (`critical`, `major`, `medium`, `low`) |
| | `severity_why` | text | new: the harm and how probable it is |
| | `file` | path | new: the file that describes the bug |
| | `found_by`, `confirmed` | text | new: as in `defects`; `found_by` is a stage id |
| | `impact`, `origin`, `build`, `red_test`, `looked_around` | text | new: the bug page's own list |
| | `manifestations` | list | new: each input or path that shows the same cause |
| | `steps`, `expectation`, `source`, `fact`, `repro`, `evidence`, `linked`, `duplicates` | as today | |

Behaviour:
- `factory record add` accepts and `record.Load` returns every field above. Each field names its reader tool and its first stage as the schema demands (`rows/schema.go::validField`): readers `exit_check` and `docs_build` where a predicate or a document reads it.
- `diff_hunks.path` and `tests.test` are kept byte for byte, a file in another repository or a deleted file included. The secret check of `scalar` still applies.
- The writer of `cases`: at stage `tests` the case author, at stage `reds` the analyst. It is a rule of the briefs: a record row does not say which agent wrote it (`edit.go::append` writes one author for all), so no code can check it. This closes L-419PKP (fork C-F3).

edges:
- a test in another repository -> kept as written (invariant: no work is lost because its place is unfamiliar);
- a check mode the factory does not know -> kept, `why` says what it means (Every choice has an otherwise);
- a supplied case with no expected result -> the case is kept, its check's expectation is `none` with a question, the rest goes on (FACTORY.md section 6);
- a bug with no severity -> kept with the field absent (FACTORY.md section 4: severity is nowhere required);
- more than one source for one requirement -> one expectation row, all sources in `source` (the record admits one live row).
test: `record_test.go`, one table: {a `tests` row naming `tests/test_a.py::test_x`; one naming a file outside the project; a `diff_hunks` row of a deleted file; a `checks` row with mode `pairing` and `why`; a `bugs` row with all new fields; an old field name refused with its door}. The first row fails today.
project differs: levels, severity words, test places and bug forms are the project's words, kept as written. free agent: no worse: one row per thing it already says in prose. harness: none named.

### C2 (thin). Lines the briefs need

owns: none: requests to S1 (section 7), its test included.

### C3 (thin). Craft lines

owns: none; applied by the one craft builder (R5). Exact text:

1. `craft/check-selection.md`, What the expected result may rest on, new first line: "Say for each requirement how its right result is known: `explicit_requirement` (a source states it), `reference` (another version or product that is right by agreement), `confirmed_precedent` (an earlier decision or accepted case, quoted), `person_word` (their answer), `other` with the source in your words and why it is reliable, or `none`: nothing reliable says it, so it becomes a question and no test asserts a value. The product's own code and common sense are never such a source."
2. `craft/impact-analysis.md`, beside its line on comparing what was asked with what the change does: "Read the change itself with the project's own version control or review tool, from the commit it began at to the one under test, and say which two you compared: a change merged before you started shows in no list of files changed today. Name every changed piece with the requirement it serves, or why it needs none. When the change cannot be read, say what you tried."
3. `craft/test-doubles.md`, Where each answer comes from, new last line: "Name the source by one word: `contract`, `documentation`, `recorded_from_real` with its date, `person_word`, `project_base` with its date, or `other` in your words with why it is reliable."

test: a package test that every id of `data/expectation-sources.yaml` stands on its page; it lands with C5.
project differs: the words are defaults, the project's own go under `other`. free agent: these lines serve a free request too. harness: none.

### C4 (later). A8: the developer's change under test

Delivers: at stage `plan` the executor reads the developer's change with the project's own tool. It leaves one `findings` row with `about: plan:change` and one `diff_hunks` row per changed piece. One row may name a whole file or a pattern when the pieces need the same answer (a lock file, generated code).
The `findings` row (fields exist):
- change read -> `outcome: done`, `text`: the tool, the base and the head compared, and where the base came from;
- the story has no code change -> `outcome: not_applicable`, `why`; the section is declared empty as `no_diff_hunks`;
- the change cannot be read -> `outcome: unavailable`, `attempts` lists what was tried; the section is declared empty as `change_unreadable` (new kind, S2).

Predicate C.1 `change_named`, at the exit of `plan`:
1. exactly one live `plan:change` finding; `done` needs `text`, `not_applicable` needs `why`, `unavailable` needs `attempts`;
2. `done` with an empty section, or an empty section with `done`, is a debt: "The change was read and no piece is named." `asked` with its question id is no pass: it is an open state S2 carries;
3. each live `diff_hunks` row has `path` and `text`, and either a live `requirement` or `out_of_scope`, not both and not neither.
Door: "Name each changed piece with its requirement or why it needs none; if the change cannot be read, declare that and say what you tried."
Code never says that all pieces are named. That is the plan critic's: request to S2 for the critic's criterion.

owns: `factory/tools/exit_check/expect.go`, `factory/tools/exit_check/expect_test.go`.
edges:
- a change already committed before the story began -> the executor compares the change's own base and head; the finding names both. `changes.Since` is not used here (invariant: the list of what agents changed is never taken for the developer's change);
- no access to the code -> `change_unreadable`; the report says the change was not compared with the plan (invariant: an unknown is never a pass);
- a base narrower than the ticket's change -> code cannot see it; both ends stand in the finding, the critic checks them;
- the change moves after the plan (a new push) -> the executor of the later stage records a finding and a late requirement by S2's road; the approved plan is not edited;
- no version control, but the person gives a patch or a build pair -> `done`, `text` names what was compared.
test: `expect_test.go` table for C.1: {done with a row; done and empty; not_applicable with why; not_applicable without why; unavailable with attempts; unavailable without attempts; no finding at all; row with neither requirement nor out_of_scope; row with both}. Strongest: done and empty -> debt.
project differs: which tool, which base -> found by the executor, else the person's word. free agent: no worse: it reads the diff too; the row makes an unread change visible.

### C5 (later). C3-8: where an expected value comes from

Delivers one data file and its one reader, then C.2.

`factory/data/expectation-sources.yaml`:

```
{"schema": "expectation-sources/1",
 "expectations": [
  {"id": "explicit_requirement", "words": "a source states it", "needs": ["source"]},
  {"id": "reference", "words": "another version or product that is right by agreement", "needs": ["source"]},
  {"id": "confirmed_precedent", "words": "an earlier decision or accepted case, quoted", "needs": ["source"]},
  {"id": "person_word", "words": "the person's answer", "needs": ["answer"]},
  {"id": "other", "words": "a source in the author's words, and why it is reliable", "needs": ["source"]},
  {"id": "none", "words": "nothing reliable says it", "needs": []}],
 "answers": [
  {"id": "contract", "words": "the other side's contract", "needs": ["source"]},
  {"id": "documentation", "words": "the other side's documentation", "needs": ["source"]},
  {"id": "recorded_from_real", "words": "a recorded real answer, with its date", "needs": ["source"]},
  {"id": "person_word", "words": "the person's answer", "needs": ["answer"]},
  {"id": "project_base", "words": "the project's own mock base, with its date", "needs": ["source"]},
  {"id": "other", "words": "a source in the author's words, and why it is reliable", "needs": ["source"]},
  {"id": "none", "words": "no source", "needs": []}]}
```

Reader `rows.ReadExpectationSources(root) (ExpectationSources, error)` in `factory/tools/rows/sources.go`, by `local.PackageData` as `rows.ReadSchema` does. It refuses a file with a blank or doubled id, an unknown word in `needs`, or a list without `other` and `none`: the factory's own data, named by its file. `needs` holds two words: `source` (words after the kind, nonblank) and `answer` (an `answer:<task>/<n>` that `knowledge.Answers` finds).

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
test: `sources_test.go`: {the shipped file reads; no `other`; doubled id}. `expect_test.go` for C.2: {each kind met; kind missing; own word -> met and provisional; person_word with no such answer -> debt; mode none without why -> debt; expectation none with an auto check -> debt; requirement with no expectation -> debt}.
project differs: a project's own word -> kept, treated as `other`. free agent: no worse; a free request may use the same words from the page, and no gate asks it.

### C6 (later). A7: the real or substituted side, and where its answers come from

Delivers on `tests` rows, and on `evidence` rows that no `links` row names (a manual pass, a direct observation):
- `real`: the outside sides that were real;
- `substituted`: the outside sides a double stood for;
- `answers_from`: one entry per entry of `substituted`, in the same order: an id of the `answers` list, a colon, the source in words (`recorded_from_real: provider sandbox, 3 December`);
- `absent`: sides the check did without.
A check that touches no outside side writes `real: ["no outside side"]`. Evidence named by a link takes the sides of its test, so nothing is written twice.

Predicate C.3 `sides_named`, at the exit of `tests`, per group:
1. at least one of `real`, `substituted`, `absent` is there;
2. `answers_from` is as long as `substituted`;
3. each entry's id has its `needs` met; an unknown id is treated as `other` and shown as provisional;
4. an entry `none` is a debt.
Door: "Name the source of each substituted answer, or ask the person, take the double out and leave that check open."

What the report says: a result whose evidence and tests are all on `substituted` sides is "checked only on a mock" and never stands for the real side (request to D). Whether the double replaces the product itself is the tests critic's judgment.
The project's mock base is a row of project knowledge under the key `mock_base` (request to P). No mechanism reads it (F7).

owns: C.3 in `expect.go` and its tests.
edges:
- a substituted side with no answer source -> `none`: the answer is not written, the person is asked, the check stays open and the rest goes on (invariant: no double answers from invention). In comparison and night: named as open;
- a double inside a unit test for its own collaborator -> not an outside side, no entry;
- lists of unequal length -> debt naming both lengths; never paired by guess;
- one side real in one test and substituted in another -> two rows, each says its own.
test: C.3 table: {real only; one substituted with a source; lengths differ; `none`; own word -> provisional; manual evidence without sides -> debt; linked evidence without sides -> met; two groups, only this group's rows read}.
project differs: any mock tool or none -> words only. free agent: no worse; `craft/test-doubles.md` already asks the same of it.

### C7 (later). C3-4: what the agents changed, against the record

Delivers: at a stage's end, each project file changed since the request began is named by the record.
1. In `free/changes.go` take out of `exitChanges` the part that lists the changed files outside the work folder: `changed(s, rec) ([]changes.Change, why string, err error)`. `exitChanges` calls it and behaves as before. No second list, no second baseline.
2. The leader gives this list to the exit check as input. The exit check does not run git and does not import `free`.
3. Predicate C.4 `agent_changes_named`: a changed file is named when a live row of any stage names it: `tests.test`, `tests.files`, or a `findings` row `about: file:<path or pattern>`. The place in `tests.test` is read by `paths.Place`; names compare by `paths.Same`; a pattern by `opened.Match`. A pattern whose first segment holds a wildcard is not accepted.
Door: "Name each file in the row of the test it belongs to, or record a finding about it: what it is and why it changed; a file you did not touch: say so."

C.4 asks what a file is. The question keep or undo that main already asks says whether it may stay; it is left as it is and runs after the gate, so the person sees files the record can explain.
When: at a stage's end, after its last group (fork C-F2).

owns: `factory/tools/exit_check/changed.go`, `changed_test.go`; the extraction in `factory/tools/free/changes.go`.
edges:
- an agent's change outside what the record names -> debt with the path; nothing is undone;
- the person changed the file herself meanwhile -> a finding `outcome: not_applicable`, `why`: "not changed by this work" (invariant: her work is never reported as the factory's silently);
- a file created and removed again -> not listed; an ignored file -> not listed (git's rules);
- a dozen generated files in one folder -> one finding with a pattern such as `file:dist/**`; every file is still listed when unnamed, never a count alone;
- a file with no readable hash (a folder that is its own repository) -> listed, needs a name;
- no git or no baseline -> see fork C-F1: unknown, never met; the gap is named in the report.
test: `changed_test.go`: {named by test; by `files`; by finding; by pattern; `file:**` refused; unnamed -> debt; two groups' files at stage end; list unavailable -> unknown}. `free/changes_test.go` stays green unchanged: a free request behaves as before.
project differs: another version control or none -> unknown, named. free agent: no worse; it refuses no action, and it names what a reviewer would ask about.

### C8 (later). A16: a test changed after a red

Delivers: a test that was red and is different now has a reason in the record.
At the run, P's tool stores for each failed test row the content hash of its files (request to P), by `changes.Hash`: today's unexported `hash`, exported, no other change.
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
test: `changed_test.go` table for C.5: {changed, no row -> debt; `new_expectation` with an older requirement -> debt; with a later one -> met; `to_approved` with a stale expectation -> debt; unchanged -> met; deleted; shared file; no hashes -> unknown; other group's red not read}.
project differs: no version control -> works, hashes need none. free agent: no worse; it may bend a test to a red unseen, here the change is shown.

## 4. How the predicates are built in

One signature, so that S2 can register rows without knowing the bodies (S2's form wins if it differs):

`func(in Input) (debts []Gap, unknown string, provisional []Provisional)`, where `Input` holds the record snapshot, stage id, group, the live rows, the changed files with the reason when there are none, the source words, and a function that hashes a project file; `Gap` holds row id and words. `unknown` nonempty never becomes `met`.

Order of building: C1 with S1's schema; C4, C5, C6 together (one file, one test file); then C7 and C8, after P's run row and S2's grouped check exist. Each node: `gofmt`, `go vet`, `go test ./tools/exit_check ./tools/record ./tools/rows ./tools/changes`; for C7 also the change tests of `./tools/free` alone, since the whole package took 291 s in one run (architect-queue-5).

Readers. A Grep over the branch's `*.go` for the section names hit 23 files. Of the story's non-test code: `record/{fields,history,trace}.go`, `exit_check/trace.go`, unchanged: the bodies read name none of the renamed or removed fields. Hits in `tools/free`, `dashboard`, `rows` and `pages_check` were counted, not opened (free's own `checks` and `tests` are other data). `check_group` in Go: `record_test.go` only. `exitChanges` has two callers outside tests, both in `free/changes.go`. The blind-spot search over `forge/tools/dispatch.py::READER_ROOTS` was not made (the token cap was reached): the Lead runs it before a builder starts: `grep -rniE "record-schema|expectation-sources|diff_hunks|check_group"` over those roots, with `free-stages` as the control.

## 5. Differs from the free request

| what | free request | story | reason |
|---|---|---|---|
| bug row's names | `defects`: `title`, `severity`, `scale`, `file`, `found_by`, `confirmed` | the same names and words in `bugs` | same; the section keeps the frozen name `bugs` |
| bug's content | in the bug's file only | also fields (`steps`, `fact`, `source` ...) | the next stages and the "bug or not" stop read the record; one bug holds several reds |
| reason of a severity | in the bug's text; no gate asks | `severity_why` | five of eight bugs of release 1.2.0 had none; the report can show it without reading files |
| a test | entry in `save.json` `tests.list`: `what`, `test`, `result`, `why` | `what`, `test`; the result is a row of `results` | a result belongs to an obligation, several per test |
| `level`, `scale` of a test | on the row of counts | on the test's check (`level`, `rung`) | the plan chooses the level before a test exists. `rung` and `scale` mean the same: request to S1 to name it `scale` with the common words |
| an old test or case changed | `existing`: `what`, `where`, `action`, `how`, `lost` | the same names on the `tests` or `cases` row, `origin: existing` | one row per test instead of a second list |
| a source | `found:<place>`, `answer:<task>/<n>` | the same | same |
| a check | a checker of the finished result | a planned check of a requirement | two meanings of one word; the story's stage critics are the free checkers' counterpart |
| changed files, permission | `exitChanges` and its question | the same code | same |
| changed files, naming | not asked | C.4 | only the story promises that each result and file traces to the record; for a small free request it would be cost without a reader |
| the developer's change | read by the planner, named nowhere | `diff_hunks`, C.1 | the story's plan is approved by the person against this list |
| source of expectation | words in a finding | `expectations` row, C.2 | the critic and the stop judge it before any test is written |
| sides of a check | words by the test-doubles page | four fields, C.3 | FACTORY.md section 3 asks for it at the exit of `tests` |
| a test changed after a red | words by the red-analysis page | `reds` row, C.5 | the plan was approved; a silent change breaks the approval |
| case file's field | none | `cases.path` | `record/files.go` attaches the content hash by this name; the free request has no case row to agree with |

## 6. Answers for the whole part

- `project differs:` paths, levels, severity words, mock tools, version control and change bases are the project's own and are kept as written. The section and field names and the ids of C5 are n/a -- package-internal.
- `free agent:` no worse: nothing here refuses an action or asks the person more. What a free request gets: the three craft lines; its gates stay.
- harness: no node names one. With no subagent the leading agent writes the same rows itself; the critic's judgments named here are then not independent and the report says so (S1, S2).
- comparison and night: nobody is asked. A missing source is `none`, a change that cannot be read and an open question are named in the report.

`otherwise:`

| choice | a case it does not name |
|---|---|
| `kind`, id in `answers_from`, `change` | kept, treated as `other`, shown as provisional |
| `mode` | kept, `why` says what it is |
| `cause` | kept; the words are S2's |
| `outcome` of `plan:change` | `asked` stays open and travels; the list is S1's |
| `severity`, `scale`, `origin`, `confirmed`, `action`, `acts` | kept as written, no gate reads them |
| list of changed files not available | unknown, named, never met |
| a file neither test nor finding fits | a finding `about: file:` in free words |
| free words where the person was asked | read by the asking stage (S2); never a source until an answer is recorded |

## 7. Requests to other parts

to S1:
- the fields of C1 in `data/record-schema.yaml`; `check_group` leaves `expectations` and joins `checks`; `rung` renamed `scale` with the words of the free request's level scale (`unit`, `component`, `api`, `integration`, `e2e`), `manual` and `exploratory` kept as the story's own;
- the word `file` in `about_tags`, for findings about a changed file;
- `record/fields.go::checkPath` moves with the record to the request's folder, for `cases.path` and `bugs.file`;
- `free/changes.go::changed` (C7) is passed by the leader to the exit check;
- brief of `plan`: "Read the developer's change with the project's own version control or review tool; record one finding about `plan:change` (what you compared, with what, or what you tried), then one `diff_hunks` row per changed piece with its requirement or `out_of_scope`. For each requirement write one expectation: `kind` (explicit_requirement, reference, confirmed_precedent, person_word, other, none) and `source` with the quote. `none` means a question and no automated check.";
- brief of `tests`, automator: "Write the `tests` row before its first run. Name in `files` every other file you wrote for it. Say which outside sides were `real`, `substituted` (with `answers_from`, one entry each) or `absent`. If you change a test after it was red, write a `reds` row with `change`, `ground` and `how`. You write no `cases` row: a wrong case goes back to its author.";
- brief of `tests`, case author: "You alone write `cases` in this stage. A supplied case keeps its supplier and its original id.";
- brief of `reds`: "One `reds` row per red: `cause`, `root_cause`, the `evidence` that tells the readings apart, `acts`, the `tests` you changed and why. One `bugs` row per root cause, by the bug page, with `severity_why`.";
- a package test that every record field a brief names is in the schema.

to S2:
- `data/empty-outcomes.yaml`: {"kind": "change_unreadable", "section": "diff_hunks", "words": "the change could not be read"};
- `data/gate-rules.yaml`: rows for C.1 and C.2 (exit of `plan`), C.3 (exit of `tests`, per group), C.4 (end of every stage, after its last group), C.5 (exit of `tests` per group, and of `reds`), with the doors above; all later. `on_unknown` of C.4 and C.5: the state is named in the report as not compared;
- the words for `reds.cause`; how a predicate learns that a question is answered (C.5, point 3);
- presence at the exit of `reds`: each red has `cause`, `root_cause`, `acts` and `evidence`; a product bug names a `bug`; each bug has `title`, `steps`, `expectation`, `source`, `fact`, `repro`, `file`. A severity without `severity_why` is a debt; a bug with no severity is not;
- critic's criteria: plan -- is every changed piece named, was the right base compared, does a source rest on the product's code; tests -- does a double replace the product, does `other` hide a new expected value.

to P:
- on `evidence`: `real`, `substituted`, `answers_from`, `absent`, types and meaning as in C1, needed only where no link names the row;
- on `runs`: `failed` (refs:tests, the executor's word) and `test_files` (list of `<path> <sha256>` for the files of those tests, `test` and `files`), taken by `changes.Hash` when the row is written;
- `data/knowledge-keys.yaml`: {"key":"mock_base","default":"none","absent_means":"look for the project's own mocks; none and a check needs one: ask once","source_must_be":"any","since":1,"observed_fields":["path","run","sides"]}. "any": the key only tells where the base lies; writing there is still held by the places the person opened.

to D:
- severity fields for you: `severity`, `scale`, `severity_why`, `impact`; the bug's file is `bugs.file`;
- the report names: results with substituted sides only as "checked only on a mock"; `change_unreadable` as "the plan was not compared with the change"; an unknown C.4 or C.5 as not compared; rows with `origin: existing` go to the chat message, not the report (W-649LOQ), from `where`, `action`, `how`, `lost`;
- the comparison may count: requirements by `kind`, bugs with `severity_why`.

## 8. Forks (questions; the draft runs on the recommendation)

- C-F1. No git or no baseline: C.4 cannot be judged. The frame sends every such state back to the executor, who cannot change it. (a) Return it, then a dead-end question: one round and one question that settle nothing. (b) Named in the report at once, as main does today with one debt row, said once; the executor names its files itself in findings. Recommended: (b), the free request's way (spine 0). It narrows spine 4 for this one state, so it needs the Architect's word.
- C-F2. C.4 per group or per stage end. Two groups may run at once, and git cannot say which one changed a file. (a) Per group: group A is asked about B's files. (b) Once, after the last group. Recommended: (b); the price is that a missing name is found later.
- C-F3. Who writes `cases` (L-419PKP). (a) The brief alone. (b) A writer's name in each row, which any agent can type. Recommended: (a); (b) would look like a guard and guard nothing.
- C-F4. Is C.4 built at all? Main's question already shows files outside the opened places. (a) Build it: it covers files inside them, where nothing speaks today, 40 lines. (b) Leave it to the critic. Recommended: (a), after the thin pass shows whether such files occur; FACTORY.md section 3 promises it.

Small choices closed here: flat lists for the sides, so the record needs no new type; one data file for both source lists; `source` replaces the old `reference_from` and `question`.

## 9. What the part costs per story (estimate, not verified: no story has run on the led road)

Base: the one full free request of release 1.2.0, 2314 s and 6.46 USD. Assumed story: 10 requirements, 15 checks, 12 changed pieces, 15 cases, 12 tests with 15 links, 3 reds, 6 bugs.

| what | thin | full |
|---|---|---|
| rows written | about 100 rows of 60 to 120 tokens: 6,000 to 12,000 output tokens | the same |
| tool calls | 5 to 8 `factory record add` with many rows each | the same |
| brief text | about 350 tokens over three briefs, craft lines about 200 | plus the debts of a return |
| returns | none | at most two per stage by the frame, shared with all predicates; expected one per story from this part: 5,000 to 15,000 tokens |
| critic | none | reading 100 rows: about 10,000 tokens per critic |
| time and USD | not measured: no carrier read splits a stage's writing from its work | the same |

The Lead measures the share on the thin pass: tokens and wall per stage from the dashboard, rows per section from `record.yaml`.
Where it saves: later stages read the expectation with its quote instead of searching the sources again; the reporter takes bugs, sides and changed old tests from rows. The hunk lister, observe log and launch snapshots of the old cards are dropped.
To cut cost first: one `diff_hunks` row per behaviour, not per hunk.

## 10. Reading trail

Read whole: the frame v3, then spine and Frozen now of v4; both verdicts; the code recon t-10964CWD; FACTORY.md; RULES.md; cards-after-one-road-b; architect-queue-5; the README of release 1.2.0. Branch: `record-schema.yaml`, `stages.yaml`, `empty-outcomes.yaml`, `gate-rules.yaml`, `knowledge-keys.yaml`; `exit_check/{trace,predicates,check,result}.go`; `changes/changes.go`, `free/changes.go`; `record/{fields,edit,story,trace,files,details}.go`; `rows/schema.go`; the pages red-analysis, test-doubles, bug. Main: `assignments.yaml`, `free-stages.yaml`.
Read in part: `record/history.go`, `paths.go`, check-selection; main's `free/gates.go` (`gateSave` on) and `free/changes.go`; the old texts and work-list notes of the cards.
Not read: the design recon t-10961CWD (the frame and the verdicts carry its facts); `record_cli.go`; impact-analysis beyond a search, so craft line 2 is placed by its neighbour line.
Owner's words are cited as FACTORY.md, the frame and the first verdict quote them; the registry was not opened.
