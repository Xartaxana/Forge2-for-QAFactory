# Story fixes after the fifth pass, part A: the texts (t-11551CWD, 29.12.2026)

Base: worktree `C:/QAFactory/forge2-wt/story-road`, branch `w/story-road`, head 9d1f75236. Plan: `forge/specs/20261229-story-after-pass-5-plan.md` (v2), points 1, 2, 5 (instruction), 6, 8, 9, 10, 11. Part B (another draft) owns the return, the order of questions, `story_report`, `part_stop`, `part_answer_list`, `part_check_return` and all Go code.

## 1. How to read this, and what the node keeps

A line tagged `O-xx` is the old text, the `N-xx` line under it the new one. The tag and the one space after it are no part of the text. Each old text stands once in its file: replace it, touch nothing around it. In `assignments.yaml` and `craft-pages.yaml` the text is as the file has it: a quote is `\"`, a line break `\n`. Paths are below `factory/`. "Goes in after" means: the old text stays and the new one follows it.

- One home a rule. How many tests, a shared rule, lists, a bug's place, waits: `craft/automate.md`. Values in one test, the words of a link, when the whole set runs: `craft/test-code.md`. What each worker has of his own: `craft/test-data.md`. The folder: `part_safety`. Other places point there or ask.
- Invariants touched (`factory/RULES.md`): every field read has a producer (`planned_tests`: planner, second reader, tester; read by the stop, the tester, the critic; `not_done` of a bug with no test: executor, read by the last stage); every form is a default; every choice has an otherwise; a change finds its twins (page line and `critic_criteria` row change in one commit). Change check: `go test ./tools/rows ./tools/pages_check ./tools/free ./tools/record` in `factory/`, by the builder's narrow run.
- Owner and class of what is added: `planned_tests` is data (presence is not gated: a missing list stops nothing); every other passage is judgment, held by the second reader, the critic or the last stage. The folder and the product's code: safety, text only.
- variety: walked in section 8; no `narrows`.
- **Seam that breaks the program if split:** edit AS-4 puts the slot `%(task)s` into `part_safety`, and `RenderBrief` fails on an unfilled slot. AS-4 and part B's need 1 (section 6) land in one commit.

## 2. Pages

### craft/automate.md

AU-1, `## Outcome`.
O-AU you choose how many tests carry the checks.
N-AU the tests that carry the checks are listed before the first is written, by the plan or, where it has no list, by you, and a departure from the list has a reason.

AU-2, `### How many tests`: the three bullets of the section are replaced by the six below.
The old text is the whole body of the section, three lines, 3,562 bytes: they begin `- Cases say what to cover; you choose`, `- As many tests as cover the scenarios` and `- One cause, one red.` All three go; the heading and the blank lines stay. (Not copied here: the size cap of a draft.)
N-AU - Cases say what to cover; cases and tests are many-to-many. The tests are listed before the first is written: how many, and for each the expected results it proves and the values and places it carries. Where the plan holds the list, the person sees it there; where it does not, whoever writes the tests makes it, and it stands in the report. It is a proposal: join further where the rules below allow it, and name each test added, split, joined or dropped, with its reason, where the work is reported. One obligation is one observable assertion; one test may prove several, and several together one. Different Thens are consolidated or kept apart with a reason.
N-AU - As many tests as cover the scenarios that matter, none extra, unless the person or the project sets the number. A test is judged by the expected results its asserts prove, never by the count of checks or cases; a row of a parametrised test counts as a test. It is extra when others, at the same or a lower level, assert all it asserts and neither the code nor a look shows a wrong change that turns it alone red; one that can only be imagined saves no test. Drop it, and say what is then looked at by hand only. One that shares its setup and action with another, new or existing, joins it as a step, a value or further asserts. A value of another equivalence class is never extra, as data of the same test; how values are laid out, and when one keeps a run of its own, is on the `test-code` page. This limits tests, never looks.
N-AU - A shared rule is tried once. A rule that one shared part of the product holds (a limit, the allowed values) is tried with all its values once, at the lowest level this project can reach that shows it. Each place that handles the answer with work of its own gets one refusal: the reason is shown, it can be read, nothing was changed. A place that itself changes or checks what is entered holds a rule of its own, and its classes of values are tried there. Say from the code or from a look whether the work is shared; where you could not tell, treat the place as having its own.
N-AU - Lists are not multiplied. Each place with work of its own has one test of its ordinary path. A fault is one test that walks these places, a step for each, with a record of its own and a message that names the place. Faults with the same expected result are values of one test; those with different ones are different tests. A pair of place and fault that is left out is no gap when you name the check that shows it and the code or the look that says the place has no work of its own there.
N-AU - A bug first looks for a test that is already there: one that walks that place in that state takes the bug as a check that does not stop the rest. Two exceptions. The only test of an ordinary path takes no check known to be red; small bugs with the same action and expected result then share one test, the places as steps. And a bug that loses data or money, or blocks the use, keeps at least one test that no other known bug turns red. Where a test holds two bugs, the mend of one is read in its output, not in its colour; a test that falls on a known bug before its own assert waits for the fix. The bug lists every way the fault shows, with the output that showed it. A check for a bug asserts the requirement and stays red.
N-AU - A wait that no event ends (something must stay, or must not come) is the shortest that shows the thing, one common wait: act at each place, wait once, read each. A time no source names is an assumption, called so also in a question to the person, and one test holds it.

AU-3, `## How checked`, the fourth question.
O-AU - Does each test, a parameter row counted as one unless its value is of another class, assert something the others at the same or a lower level do not, so that a wrong change the code or a look shows turns it red and leaves them green, could it join none of them, and does one cause hold one red, or is the other place, way in or class of values named where a second stays?
N-AU - Does each test, a parameter row counted as one, go red alone on a wrong change the code or a look shows, could it join no other, and has a value that runs apart the reason the `test-code` page gives?
N-AU - Does each place with work of its own show one refusal, is each pair of place and fault left out named with the check that shows it, and has a bug that loses data or money, or blocks the use, a test no other known bug turns red?

AU-4, the critic's list. The same words stand in `data/craft-pages.yaml`, page `automate`, `critic_criteria`: replace them there too, in the same commit.
O-AU a second value of an equivalence class already tried: name the tests that already assert it; a parameter whose value is of another class, an edge of a range among them, is no finding, also when one cause turns all of them red
N-AU a second value of an equivalence class already tried, and a separate run of a value that could be data of one test: name the tests that already assert it, or the one it joins; a value of another class, an edge of a range among them, is no finding, also when one cause turns all of them red

AU-5, `## Examples`.
O-AU are one parametrised test with five parameter names;
N-AU are one test with five named values;

### craft/test-code.md

TC-1, bullet "In the change under test".
O-TC The place is a finding with file and line, a suspected defect of the product.
N-TC The place is a finding with the file, the function and the words of the code, a suspected defect of the product.

TC-2, bullet "One setup and action".
O-TC - One setup and action is one parametrised test whose parameter id names the case or cases the row proves (where the framework has no parameters, its own equivalent that keeps each case's name and failure apart); a differing set
N-TC - One setup and action is one test whose checks name the case and the value they prove; a differing set

TC-3, the same bullet.
O-TC another value is a parameter or one more assert;
N-TC another value is data of the same test or one more assert;

TC-4, bullet "Asserts are placed".
O-TC A case expected red joins others by the same rule: as a row it fails alone, in a shared body its assert is soft or stands last; it gets a test of its own only where its red would hide the rest all the same.
N-TC A case expected red joins others by the same rule, its assert soft or last; which test takes it is on the `automate` page, under How many tests.

TC-5, bullet "Wait for an observable event".
O-TC no read of a state still changing;
N-TC no read of a state still changing (a wait that no event ends is on the `automate` page);

TC-6, bullet "The values a test takes".
O-TC are rows, and the third is a row only where its outcome is its own, or where no other row takes a further value on its side of the edge
N-TC are taken, and the third only where its outcome is its own, or where no other value taken lies further on its side of the edge

TC-7, the same bullet.
O-TC Values are parameters of one test where setup and action must run again for each, and further asserts of one test where one setup serves them all; then the state is read again after each and put back when a value was let in, and the asserts are placed as above, so that one red value hides no other. A value of another class is never surplus, also when one cause turns all of them red: where a field makes 1 of every invalid value, a negative number, zero and a text are three parameters of one test.
N-TC Values of different classes are data of one test, tried one after another, when the action and the kind of expected result are the same. Each gets a fresh record, or the state is read again after it and put back, also when the product wrongly let the value in. Each check names its value and does not stop the rest, and the test's time limit is long enough for every value to fail. When the action uses up the start (it can be done only once from there), the values go in together if the result shows each of them apart; if it does not, or the framework has no way to go on after a failed check, each value keeps a run of its own. A value of another class is never surplus, also when one cause turns all of them red: a negative number, zero and a text are three values in one test.

TC-8, bullet "A test command ends by itself": goes in after its last sentence.
O-TC A command that has printed its results and does not come back is stopped, and its results are read.
N-TC While tests still change, run the new and changed ones and those that use a shared part you changed; the whole set runs once, after your last change.

TC-9, `## How checked`, the question "Which asserts prove".
O-TC the place of its assert (file and line; for a helper, the line that calls it and what the helper asserts; for a stored snapshot, the part that shows the result; for a check the tool makes itself, the line that sets it).
N-TC the place of its assert (the file, the group or title, the words of the check and its value, never a line number; for a helper, the call and what the helper asserts; for a stored snapshot, the part that shows the result; for a check the tool makes itself, its setting).

TC-10, `## How checked`, the question "Is there a test".
O-TC - Is there a test, or a parameter row whose value is of a class already tried, that adds nothing: others at the same or a lower level assert all it asserts, and neither the code nor a look shows a wrong change that turns it red alone? Does a test repeat
N-TC - Could a test be a step or a value of another, new or existing? Does a test repeat

TC-11, the same question.
O-TC Is there a second red of one cause at the same place and way in that is neither another place nor a value of another class? Name the tests that already catch it.
N-TC Is there a second red of one cause that could be a step or a value of the first? Name the tests that already catch it.

TC-12, the critic's list; the same words in `data/craft-pages.yaml`, page `test-code`, `critic_criteria`: replace them there too.
O-TC a finding names file and line, the problem
N-TC a finding names the file, the test and the words it speaks of, the problem

TC-13, `## Examples`: the first sentence and the whole code block.
O-TC One setup and action, four cases, one parametrised test; each parameter id names its case, the count is asserted before unpacking, and the refusal check carries a control
N-TC One setup and action, four values, one test; each failure names its value and stops no other, the state is put back for each, and the accepted values are the control of the refused ones
The old block runs from the line `@pytest.mark.parametrize("name, expected", [` to the line that begins `    assert stored == want`, 14 lines, all that stands between the two fences. The new one:

```python
def test_display_name_rules(profile_api):
    failed = []                                      # every value is tried, the failing ones are named together
    for value, name, expected in [
        ("limit", "a" * 40, "accepted"),
        ("limit-plus-one", "a" * 41, "too_long"),
        ("empty", "", "required"),
        ("lower-limit", "a", "accepted"),
    ]:
        profile_api.reset_name("Base name")          # puts the base back and reads it, or stops the test
        result = profile_api.save_name(name)
        stored = profile_api.read_name()             # another route than the save call
        want = name if expected == "accepted" else "Base name"
        if (result.reason, stored) != (expected, want):
            failed.append(f"{value}: want {expected}, stored {want!r}; got {result.reason}, stored {stored!r}")
    assert not failed, "Then: " + "; ".join(failed)
```

### craft/test-data.md

TD-1, `### States and roles`: this bullet goes away, TD-2 holds it.
O-TD - Checks that change server-side state and run in parallel each get their own account or data set; a shared one has them run one after another, as the `stand` page says. Why: two checks writing one account see each other's changes.

TD-2, `### Names and isolation in parallel runs`: two bullets go in at its head, before "- Name each created record".
N-TD - Whoever works at the same time as another, a test in a parallel run or a second agent, has its own user, records, browser profile or device named by its id (never the first in the list), port, folder and run file. A user is shared only while nobody changes anything on the server. With one user, device or stand to go round, the work goes in turn; what changes a thing all of them use (a setting, the build, a restart, bulk data) one does alone, while nobody else works. Why: two who write one thing see each other's changes, and finding that out costs more than the wait.
N-TD - A test red only beside another is run again alone before its cause is named, and both results are kept.

TD-3, `## How checked`: goes in after the question that begins "- Do created names follow".
N-TD - Has each thing that runs at the same time its own user, records, browser or device, port and folder, or does it go in turn?

### craft/stand.md

ST-1.
O-ST - Checks that share a mutable resource (an account, a data set, a results folder) without proven isolation run one after another, in the order of the check list.
N-ST - Checks that share a thing one of them changes, without proven isolation, run one after another, in the order of the check list; what each must have of its own is on the `test-data` page.

ST-2, bullet "Every block carries its remedy".
O-ST where (the file and lines, or the variable NAME)
N-ST where (the file and the setting, or the variable NAME)

### Other pages

LV-1, `craft/levels.md`, bullet "Several checks that share one requirement".
O-LV one parametrised check when a failing line still names the check and the branch.
N-LV one check with several values when a failing line still names the check and the branch.

LV-2, `craft/levels.md`, `## Examples`.
O-LV one parametrised check, each parameter id names its term, so a red line shows which term failed.
N-LV one check with three values, each named in its message, so a red line shows which term failed.

CS-1, `craft/check-selection.md`, `### Self-check before you finish`.
O-CS does the plan name the expected results and leave the number of tests open, unless the person or the project sets it (how many tests carry them is on the `automate` page),
N-CS does the plan name the expected results and, where it keeps a list of tests, propose the tests that carry them by the `automate` page,

NE-1, `craft/no-environment.md`, "A finding is written as".
O-NE the requirement quoted, file and line,
N-NE the requirement quoted, the file, the function and the words of the code,

RA-1, `craft/red-analysis.md`, bullet "Say how far you got".
O-RA is confirmed by a named run or code line,
N-RA is confirmed by a named run or a named place in the code,

RP-1, `craft/report.md`, bullet "Every count, verdict and size".
O-RP No factory word, internal id or machine state stands where the person reads:
N-RP No factory word, internal id, number of a check or machine state stands where the person reads, and a requirement's number only beside what it says:

RP-2, `craft/report.md`, `## Examples`, the left item.
O-RP (requirement 4, check C-9)
N-RP (requirement 4: a late cancel is refused)

## 3. The record: data/record-schema.yaml

RS-1, section `checks`: one field goes in after the line of `proves`.
N-RS     "planned_tests": {"type": "list", "says": "new autotests proposed, one text a test: its name, the numbers of `then` it proves, its values and places; one that serves several checks stands once, where it proves most, and names the others by what they check", "shown": true},

RS-2, section `links`, field `assert`.
O-RS file and line, or its name in the framework's terms; and the parameter row, when the test has rows
N-RS the file, the group or title as the file writes it, the words of the check, and its value or place; never a line number

The reader is generic (`rows/schema.go::Form`, `record/story.go::Line`): the stop prints the field because of `shown`, the brief because of `says`. No `needs` changes, so an older record loads. `record/fields.go::tied` asks `proves` again only when `then` changes: a revise of `planned_tests` alone passes.

## 4. The briefs: data/assignments.yaml

AS-1, `free_execute`, step 1.
O-AS and write every test by them.\n   A document
N-AS and write every test by them. Where you write tests, a bug that gets none is a row of `not_done` with why.\n   A document

AS-2, `free_final`, step 2.
O-AS One root cause stays one defect. A verdict is given once
N-AS One root cause stays one defect. Where this request wrote autotests, a defect that no test shows says why. A verdict is given once

AS-3, `free_final`, step 2: goes in after this sentence.
O-AS what was checked has a row per target of the plan and per target a tester added.
N-AS Say too, in a few lines, what was checked and works, each thing with the source that asks for it; what nobody looked at is not among them.

AS-4, `part_safety`, the third point (one commit with part B's need 1).
O-AS a file in a shared temporary folder gets a name nobody else has.
N-AS scripts, outputs and browser profiles needed only while you work go into a folder of your own in `%(task)s/tmp/`, or where the person said; with no setting for it, into the machine's temporary folder under a name nobody else has. Remove them before you end, but for a file your record names.

AS-5, `part_safety`: one point goes in before "- Any other act that cannot be undone".
N-AS - The product's own code from anywhere but what this request, the project or the person gave (a public repository, an installed copy, a deployment folder).\n

AS-6, `story_plan`, step 5.
O-AS Every requirement gets a check, or a `not_checked` with why. `then` lists
N-AS Every requirement gets a check, or a `not_checked` with why, and so does each extreme or state a source or an answer names. `then` lists

AS-7, `story_plan`, step 5.
O-AS and the outcomes that matter; how many tests or rows carry them is the tester's to decide, unless the person or the project sets it.
N-AS and the outcomes that matter. Propose the tests in `planned_tests`, by How many tests of your page on automation, its rule on waits too: the person sees them, and the tester may join them further.

AS-8, `story_plan_check`, step 1.
O-AS Open the sources that state most and, where there is one, the change
N-AS Open the sources and, where there is one, the change

AS-9, `story_plan_check`, step 2: the four questions become five; the new one goes in before "- Is there a limit".
O-AS Then four questions more:
N-AS Then five questions more:
N-AS - Do the targets hold the changed act and each later act that takes its result, done twice and two at once?\n

AS-10, `story_plan_check`: goes in at the end of step 2, after `a place dropped?`, before `\n3. Put right`.
N-AS \nJoin in `planned_tests` what `%(task)s/pages/automate.md`, How many tests, lets be joined.\nThen hold each source against the requirements, statement by statement, not by a word search: each statement about this story's scope has a requirement, stands after `left out:` with why, or gets its row now; the rest is passed over. Of a source too large, read the parts about the scope. Write one `findings` row a source, `about` its id, also one out of reach now: `Compared: <which parts>. Missing: <what, and what you did>, or nothing. Not reread: <which parts and why>, or nothing.`

AS-11, `story_plan_check`, step 3.
O-AS Only a requirement that joins two facts may be split, when nothing is added or lost; `proves` then says which of the two each expected result proves.
N-AS So is a requirement weaker than the person's words, or a row against an answer of theirs. A requirement that joins two facts is split, with nothing added or lost; `proves` then says which of the two each expected result proves. A fault its words do not state (a later step fails, the connection is lost) is a requirement of its own, by a source or an assumption.

AS-12, `story_test`, what must be there, the link's point.
O-AS One test may prove many, one may need several tests; how many tests there are follows from the page on automation, never from the number of checks.
N-AS The tests are those of `planned_tests`, joined further where the page on automation lets you; each one added, split, joined or dropped stands with why in one `findings` row that begins `Tests changed:`, and so does the whole list when the plan has none.

AS-13, `story_test`, the point on failures.
O-AS shown by one red test, and one more only at another place or way in that can stay broken after the first is mended, or by its evidence and why no test can show it.
N-AS shown by a red check in the test that the page on automation gives it, or by its evidence and why no test can show it.

AS-14, `second_tester`, step 1.
O-AS Make your own looks first, by your page and these targets.
N-AS Make your own looks first, by your page and these targets, with a user, records and a browser or device of your own.

AS-15, `critic`, question 2.
O-AS Of each new test ask: can it be a step or an assert of another, a parameter of one, or part of an existing one? Answer `join`, with the place, or `keep`, with the reason: another setup or level, a red line that could no longer tell what broke, a place or way in that the code or a look shows can break alone (never one that can only be imagined), the project's own rule. A second body for the same setup and action is `join`, and so is a second value of an equivalence class already tried. A value of another class (the edges of a range are classes of their own) is `keep`, as a parameter of the one test, also when one cause turns all of them red. A second red of one cause is `keep` at another place or way in that can stay broken after the first is mended; a test that waits behind a bug is `keep`.
N-AS Hold each new test against How many tests of the page on automation and answer one word with its reason: `join`, with the place; `drop`, with the tests that already assert all it asserts; or `keep`, with the rule there or of the project that keeps it. A value that runs apart is `join` unless the page on test code lets it. Then say what is missing: a place with work of its own, a fault, a class of values or an expected result that no test holds, though a test could, and no row says why. Is each new test in `planned_tests`, or after `Tests changed:` with a reason that holds, and is what a dropped or joined one proved still proved?

AS-22, `critic`, the paragraph on sending back (W-954CWD).
O-AS Put every `join` into one finding, each with its place;
N-AS Put every `join` and `drop` into one finding, each with its place;

AS-16, `critic`, question 4.
O-AS a `not run`: does the reason hold?
N-AS a `not run`: does the reason hold, and was it tried? \"Could not be made to happen\" with no try behind it goes back.

AS-17, `critic`, question 4.
O-AS Open the sources that state most: does one say something that no requirement holds
N-AS Open first the sources with no row that begins `Compared:` or with parts not reread, then those that state most, and read them by statement, not by a word search: does one say something that no requirement holds

AS-18, moment `first_case`.
O-AS Lay the checks and the project's own tests side by side by setup and action, and for each test you mean to write ask whether it can be a step or an assert of another, a parameter of one, or part of an existing one. Write the first test, and when it is ready for its first run end with your reply: the test's file and name, the command that runs it, and the tests you will write, a line each with the expected results it proves and why it joins no other; or that no test is to be written; the rest come after that.
N-AS Lay `planned_tests` and the project's own tests side by side by setup and action, and join what the page on automation lets you join. Write the first test, and when it is ready for its first run end with your reply: the test's file and name, the command that runs it, and what differs from the plan's list, with why; or that no test is to be written; the rest come after that.

AS-19, moment `first_run`.
O-AS Run the first test, write the rest, run them all; the output of each launch is a file of its own. Every red gets its cause before anything in the test is changed; fold reds of one cause into one test, values of other classes as its parameters, but for one at another place or way in, as the page on automation says.
N-AS Run the first test, then write the rest and run what is new or changed; the output of each launch is a file of its own. Every red gets its cause before anything in the test is changed; which test keeps the red of a bug is on the page on automation.

AS-20, moment `first_bug`.
O-AS Run once more what you changed after its last run.
N-AS After your last change run the whole set once: the tests this story wrote or changed and the project's own that `links` name.

AS-21, `critic`, question 2: goes away, the critic's own page `test-code` has it in its list.
O-AS Can an assert stop the test before an independent one is reached, or is a soft one followed by a read that is junk once it has failed? Then the cases,
N-AS Then the cases,

## 5. Documentation

`docs/story.md`, `## The six steps`, the table:
O-DS a test lead records the targets, the checks with their expected results, and where each result goes
N-DS a test lead records the targets, the checks with their expected results, the new autotests proposed for them, and where each result goes
O-DS holds it against the sources and the code, puts right what would let a failure through, and records each change with why
N-DS holds each source against the requirements and the plan against the code, joins tests that can be one, puts right what would let a failure through, and records each change with why

`docs/story.md`, `## The two stops`: goes in after this sentence.
O-DS of the requirements and assumptions it shows those that are new, changed or ended since.
N-DS With each check it shows the autotests proposed; the tester may join them further and records why.

`docs/story.md`, `## The record and its links`:
O-DS a link names an expected result, its test and the assert,
N-DS a link names an expected result, its test and the assert by its words, never by a line number,

`docs/safety.md`, the paragraph on the `.gitignore` of a first install:
O-DS which hold your request and your replies, so look at them
N-DS which hold your request, your replies and whatever an agent left in a `tmp/` there, so look at them

No other page becomes false (Grep for "parameter", "line number", "temp" over `docs/`; control: "leaves", found in seven). The sentences of `docs/story.md` on the one return are part B's.

## 6. For part B

1. **Code for AS-4.** `tools/free/run.go::brief` renders `part_safety` with `nil`; it needs `map[string]string{"task": r.rec.Rel}`. `tools/free/next_test.go::expected` renders the same row with `nil`: the same map there (`rec.Rel`). These are its only two readers (Grep `part_safety` over `*.go`, 2 hits). About 2 lines, one commit with AS-4 and AS-5. No code makes or removes `tmp/`.
2. **The number of tests at the second stop** (rule 5 says "how many"). `tools/free/stop.go::stopShown`, section `checks`: one line `autotests proposed: <n>`, the sum of the entries of `planned_tests` over the live checks, printed whenever that section prints a line; 0 is printed too. About 6 lines and a test row. Without it the person counts the entries.
3. `part_stop` of `story_plan_check`: "what becomes an autotest" gains "and by which tests". Both stops print row ids: one line, `The mark a line begins with is its number in the record: name it when you speak of that line.`
4. `story_report`: a line on the tests that differ from the list shown, from the row `Tests changed:`; where the person saw no list (the stop lifted, nobody asked, entry at the tests), the report lists the tests, a line each. It runs no tests. An extreme or state with `not_checked` stands among what was not checked, as today.
5. `part_check_return`, and `part_answer_list`: after a repair run the tests it changed and those that use a shared part it changed, not the whole set again (fork 1).
6. The critic's rereading should name `Tests changed:` among the rows he reads, since a repair can join or drop a test.
7. For step C (two checkers at once): the rule both need is `test-data`, Names and isolation; neither checker is handed that page today.

## 7. Every point has its place

The 14 sentences of the paper check, in its order:

| sentence | edit |
|---|---|
| automate: "you choose how many tests carry them" | AU-1, AU-2 bullet 1 |
| "Parametrise when setup and action are the same" | AU-2 bullet 2, TC-7 |
| "never extra, as a parameter of the same test" | AU-2 bullet 2 |
| "then one test for it, added and never multiplied" | AU-2 bullet 4 |
| "Another stays when it stands at another place" | AU-2 bullets 4 and 5 |
| "stay as parameters of the one test, red together" | AU-2 bullet 2, TC-7 |
| "a parameter row counted as one unless" (How checked) | AU-3 |
| "a parameter whose value is of another class" (critic) | AU-4, both files |
| "one parametrised test with five parameter names" | AU-5 |
| test-code: "one parametrised test whose parameter id" | TC-2, TC-3 |
| "Values are parameters of one test where" | TC-7 |
| "are three parameters of one test" | TC-7 |
| "neither another place nor a value of another class" | TC-10, TC-11 |
| "four cases, one parametrised test" and its code | TC-13 |

| plan's point | edits |
|---|---|
| 1 | rules 1, 2, 4: AU-2; rule 3: TC-7; rule 5: AU-2, RS-1, AS-7, AS-12, AS-18; planner and critic: AS-7, AS-10, AS-13, AS-15, AS-21, CS-1, LV |
| 2 | AS-8 to AS-11, AS-16, AS-17 |
| 5, instruction | TD-1 to TD-3, ST-1, AS-14 |
| 6 | AU-2 last bullet, TC-5, TC-8, AS-7, AS-19, AS-20 |
| 8 | RS-2, TC-1, TC-9, TC-12, ST-2, NE-1, RA-1 |
| 9 | AS-4 |
| 10 | AS-1 to AS-3 |
| 11 | numbers RP-1, RP-2 (and need 3); the named edge AS-6; the product's code AS-5 |

How three cases are treated: a red known bug, AU-2 bullet 5 and TC-4; a value the product let in, TC-7 (read again, put back); the time limit, TC-7 (long enough for every value to fail).

Point 8, the search: Grep `files? and (the )?lines?|line number|file:line` and `code line|the line that` over `craft/`, `data/`, `docs/`. Places that ask for a link by line: TC-1, TC-9 (two), TC-12 with its row in `craft-pages.yaml`, ST-2, NE-1, RA-1, RS-2. Left as they are: "drafts that share a code line" (`red-analysis`, `report`: a likeness of two bugs, no link), "a line of code" as evidence (`impact-analysis`), and the common criterion "a return that cannot quote the line" (words quoted, no number).

Siblings: `free_plan` unchanged (its plan has no list of tests; AU-2 sends the list to the report, where `tests` of `save.json` holds every new one); `free_check` unchanged (it reads the pages and `part_safety`); `test-design` unchanged ("one check with a table of values", "One invalid value per attempt" agree with TC-7); `concurrency` unchanged (its overlap is made on purpose inside one check, on own records).

## 8. Passes and answers

- project differs: no API -- "the lowest level this project can reach" (AU-2); no browser, account or a single device -- in turn (TD-2); an assert that always stops -- failures collected and named at the end, else a run for each value (TC-4's bullet, TC-7); no autotests -- `planned_tests` left out, a result is reached by its case and evidence; a number of tests set by the person or the project -- it wins (AU-2); another place for temporary files -- the person's word (AS-4).
- free agent: not worse. Points 1 and 6 bring the factory nearer to its few tests and no idle waits; point 2 it does not do; a free request gets the pages, `part_safety` and the last answer with no new stage. Harness: any, texts and data only; with no subagent one agent follows the same texts.
- Minimal code: none here, about 8 lines to part B. Refusals and doors: nothing new is refused.
- Text shown to a person: tests at the stop; no check numbers in the report.
- Contracts between code and roles: the slot of AS-4; `Compared:` and `Tests changed:` are read by roles only.
- Identity and evidence: a link's words survive an edit. Delivery: a bug with no test says why.
- Measurement, factory code: section 9.
- Universality and one way: one home a rule, one road for story and free request. Continuity: section 1; a check with no `planned_tests` proposes none.

| otherwise: the choice | what happens in a case not named |
|---|---|
| shared or own work of a place | cannot tell: treated as own |
| how a check goes on after a failure | the framework's own way, else a run for each value |
| a source at the second reading | unreachable or too large: its row says what was not reread and why |
| no second stop (lifted, nobody asked, entry at the tests) | the list goes into `Tests changed:` and the report |
| a fault or value of a kind no rule names | by its expected result: the same, a value; another, a test |
| something shared that the list of TD-2 does not name | "a thing all of them use": one does it alone |
| a tool with no setting for its folder | the machine's folder, a name nobody has, removed after |

Readers of what changes:

| file | who else reads it |
|---|---|
| `automate`, `test-code` | steps `story_plan` (automate), `story_test`, critic; `free_execute`, `free_final`, a free checker with `test-code`: all follow the new text; `craft-pages.yaml` changes with them |
| `test-data`, `stand` | `story_test`; free stages by the plan: new text |
| `levels`, `check-selection` | `story_plan`, `story_plan_check`: new text |
| `report`, `red-analysis`, `no-environment` | `story_report`, `story_test`, free stages: a clause each |
| `record-schema.yaml` | `rows/schema.go`, `record/*`, `free/stop.go`: unchanged; `schema_test.go::TestSchemaForm` quotes none of the changed lines |
| `assignments.yaml` | `rows/story_rows_test.go`: its forms "write one `findings`", "in one `findings`" name sections those steps may write; `free/next_test.go`: need 1 |

Every old text was found by Grep once in its file (AU-4 and TC-12 once in each of their two). No shell here: no test was run on the changed bytes.

## 9. Bytes

Counted with Grep over the files and this draft's tagged lines, not by a run of the edits.

| file | before | after |
|---|---|---|
| craft/automate.md | 12928 | 13023 |
| craft/test-code.md | 28880 | 29034 |
| craft/test-data.md | 15193 | 15768 |
| craft/stand.md | 10487 | 10520 |
| craft/levels.md | 5752 | 5757 |
| craft/check-selection.md | 19161 | 19124 |
| craft/no-environment.md | 15063 | 15098 |
| craft/red-analysis.md | 22426 | 22442 |
| craft/report.md | 20176 | 20263 |
| data/craft-pages.yaml | 53390 | 53486 |
| data/record-schema.yaml | 9833 | 10132 |
| data/assignments.yaml | 141843 | 143162 |
| docs/story.md, docs/safety.md | 22664 | 22939 |

Sum: +2952, of it 275 in the docs, which no run reads. Over the 2,500 asked by about 450: the source comparison (AS-10) and the rule on parallel work (TD-2) are the new matter. What goes away: the old bullets of How many tests, a bullet of `test-data`, the critic's list of `keep` reasons and his question on asserts, half a question on `test-code`.

## 10. Forks, as questions

1. **When the whole set runs.** The plan says once, after the last change before the report, and that the report step runs none. At the end of testing nobody knows yet whether the critic will return anything. (a) The tester runs it once at the end of testing; after a repair only what the repair touched runs. (b) Only after the repair: a story with no return then never runs it. (c) Both: 280 to 485 s more (the paper check's estimate) where there is a return. Written as (a); (a) is advised.
2. **W-907CWD** calls -1, 0 and a text "valid parameters of one test". Written as data inside one test, each value named. If the owner meant separate runs, TC-7 and with it most of the drop from 80 and 119 falls. The Lead settles or asks.
3. **The product's code (AS-5)** stands among the acts that wait for the person's word, in every brief. The other way is a line in `story_test` alone. Advised as written: the search was made in a story, but the free request has the same road.

Ruled by the Lead, 29.12.2026: 1 (a). 2: data of one test (W-905CWD: "the test must be, but not a separate one", the values told apart by their asserts; W-907CWD does not ask for separate runs). 3: as written. The needs of section 6 are taken into part B, its 5.5; need 1 is built with this part. The 452 bytes over are accepted. The builder takes the old text of AU-2 and TC-13 from the file.

## 11. Small choices closed

- The field is `planned_tests`, not `tests`: `tests` is a section of the record already.
- `Tests changed:` and `Compared:` begin a row, as `Plan changed:` does today; no new field. A free request's bug with no test uses `not_done`, which the last stage reads.
- Sold out and full stock stay two faults : their expected results differ.

## 12. Reading trail

Whole: the plan; the paper check; the plan review; the lost-requirements file; `factory/RULES.md`; the frame plan; ROLES `## designer`; in the worktree `assignments.yaml`, `record-schema.yaml`, `free-stages.yaml`, the pages automate, test-code, test-data, stand, levels, check-selection, test-design, concurrency, report, red-analysis, `docs/story.md`; `rows/schema.go`, `rows/brief.go`, `record/edit.go`, `fields.go`, `story.go`, `free/stop.go`, `flow.go`, `story_gate.go`; the tests `story_rows_test.go`, `schema_test.go`. In part: `craft-pages.yaml` (to the page test-doubles), `free/run.go`, `next_test.go`, `brief_test.go` (by search), `docs/safety.md` and `docs/free-request.md` (by search), owner words W-899 to W-949 (some lines too long for the tool: W-899, W-905, W-907, W-942 taken from the plan and the paper check). Not opened: `back.go`, `ask.go`, `trace.go`, the other craft pages except by search.
