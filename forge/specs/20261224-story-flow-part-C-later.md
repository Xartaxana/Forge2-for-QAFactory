# Story flow, part C, the later nodes: C3 to C8 (L-579IMT)

Moved word for word on 24.12.2026 (t-11005CWD) out of `20261224-story-flow-part-C.md` ("the part file"), which keeps the thin nodes C1 and C2. Nothing here is built in the thin pass, and each node is redrafted before it is built, on what the thin pass measured and on the merged branch. Sections 4 and 7 stand here under their old numbers; every other section number, "C1" and "C2" mean the part file; "seams", R, A and Q mean `20261224-story-flow-seams.md`.
Changed after the move, by the review of r2 and by nothing else: C3 lost its line 4 (F1, Q9); section 4 gained the sentence on Q10 (N3).
Shortened in r2 and not restored: the data file of C5 is lists, the tests of C4 to C8 are key rows.

## 3. Card texts of the later nodes

### C3 (later, with C5). Craft lines

owns: none; applied by the one craft builder. The words reach the thin pass through C2. Exact text:

1. `craft/check-selection.md`, What the expected result may rest on, new first line: "Say for each requirement how its right result is known: `explicit_requirement` (a source states it), `reference` (another version or product that is right by agreement), `confirmed_precedent` (an earlier decision or accepted case, quoted), `person_word` (their answer), `other` (your words, and why it is reliable), or `none`.", then C2's two sentences on what is never a source and on `none`.
2. `craft/impact-analysis.md`, beside its line on comparing what was asked with what the change does: the first sentence of C2's `plan` text, then "Say which two you compared: a change merged before you started shows in no list of files changed today. Name every changed piece with its requirement, or why it needs none."
3. `craft/test-doubles.md`, Where each answer comes from, new last line: "Name the source by one word: `contract`, `documentation`, `recorded_from_real` with its date, `person_word`, `project_base` with its date, or `other` in your words with why it is reliable."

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

One signature (R8): `func(in Input) (debts []Gap, unknown string, provisional []Provisional)`. S2 defines `Input` in `tools/exit_check`, assigns the row ids and keeps the one map from name to function. The source words are read from `Input`'s package root by `rows.ReadExpectationSources`. `Input`'s function on an answered question must take both a `questions` row id (C.5) and `answer:<task>/<n>` (C.2, C.3). S2 writes this with the first later predicate that needs it (Q10); S2's thin `Input.Answered` takes a `questions` id alone. `Gap` holds row id and words. `unknown` nonempty never becomes `met`.

Order of the later nodes, after S2's `Input`: C3, C4, C5, C6 together (one file, one test file); then C7, and C8 after P's two fields. Each node: `gofmt`, `go vet`, the tests of the packages it touches; of `./tools/free` only the change tests, since the whole package took 291 s in one run (architect-queue-5).

## 7. Requests to other parts

None is open: every request of the first draft is ruled in the seams file (sections 3, 4 and 6). Two texts are taken from here, both later:

- S2's S2.9, presence at the exit of `reds`: each red has `cause`, `root_cause`, `acts` and `evidence`; a product bug names a `bug`; each bug has `title`, `steps`, `expectation`, `source`, `fact`, `repro`, `file`. A bug with no severity, or a severity with no `severity_why`, is no debt.
- the critic lines, entered by S1 when S2's N8 lands. After `plan`: "Is every changed piece named, were the right two ends compared, does a source rest on the product's own code?" After `tests`: "Does a double replace the product itself, does a `change` called `other` hide a new expected value?"
