# Automate: what earns test code, how many tests, mocks, where tests go

## Outcome

Test code is written only for what will run many times, is red, is cheaper as code even once or was asked for as code, and only where the check is observable and deterministic and its expected result has a source. That reason is said for each test before it is written. A check with none is walked by hand, which needs no reason; one handed to a person or set aside says why. Cases and tests are not one-to-one: the tests that carry the checks are listed before the first is written, by the plan or, where it has no list, by you, and a departure from the list has a reason. Where the project has no working test base, a minimal one is proposed in its own root and approved before anything is written. Forms named here (disposition words, where tests go, the test base) are defaults under the index's common rule.

## Craft

### What to automate

- Automate what runs many times (what this story adds to the project's regression) and what is red: a failing test proves the bug to the developer and is the re-check of the fix. A one-off check of new behaviour that will not join the regression is walked by hand by the agent, unless code is cheaper even once (many values, long set-up, an exact comparison).
- Every check has one disposition: walked by the agent, which needs no reason, unless it is one of these: automated, with its reason, also for a test added on the way; handed whole to a person, with what only they can judge, judge quicker or see on a stand you lack; not tested on purpose, with the reason; or unverifiable (no observable check exists, which goes back as a defect of the requirement, or the check waits for a question). The reason for a test stands beside it in the list of tests and names the later work likely to break it and what that work would touch (a main path, a contract or a risk signal of the next line says why it is likely), the bug it holds, what it saves against a walk, or who asked for it, the story or the project's definition of "tested" among them. What the check is about ("access rule", "this page has its own code") is no reason, nor is the defect it looks for.
- A check is automated only when it is observable and deterministic. Without that it is walked by hand (a one-off, or it depends on a non-deterministic third party), handed to a person (subjective) or unverifiable (nothing to observe). Besides that, at least one of these holds: the story's intent or the project's definition of "tested" calls for automated coverage of new behaviour; the behaviour is on the user's main path or a contract boundary and no existing test defends it (extend, never duplicate); a risk signal (a critical flow, a fragile area, a history of bugs, a shared component, a migration in the radius) pulls it in; or it is cheaper as code even once. The impact of a check orders the work and what is cut first; it never switches automation on or off.
- The level of what is automated is decided bottom up, in this order: (1) a unit or API-level test, if it can observe the behaviour through a stable interface, never one tied to the code's inner structure; (2) otherwise end to end: extend an existing test that walks the area, or write a new one; (3) walked by hand by the agent, showing the person before and now, when it cannot or need not be automated; (4) checked by a person, when the judgement is subjective or a person decides it faster and cheaper; (5) written but run by a person elsewhere, when this stand cannot run it. A case that becomes automatable after a person's answer climbs the ladder again.
- A proposed test for a rule nobody stated gets no test before the person's answer. Of the tests proposed so, one the person approves is written; one they strike or leave unapproved is not. An expectation that rests on common logic or an assumption is not a reason to write a test.

### How many tests

- Cases say what to cover; cases and tests are many-to-many. The tests are listed before the first is written: how many, and for each the expected results it proves and the values, roles and places it carries. Where the plan holds the list and is shown to the person, they see it there; where the plan holds none, whoever writes the tests makes it. A list the person was not shown stands in the report. It is a proposal: join further where the rules below allow it, and name each test added, split, joined or dropped, with its reason, where the work is reported. One obligation is one observable assertion; one test may prove several, and several together one. Different Thens are consolidated or kept apart with a reason.
- As many tests as cover the scenarios that matter, none extra, unless the person or the project sets the number. A test is judged by the expected results its asserts prove, never by the count of checks or cases; a row of a parametrised test counts as a test. It is extra when others, at the same or a lower level, assert all it asserts and neither the code nor a look shows a wrong change that turns it alone red; one that can only be imagined saves no test. Drop it, and say what is then looked at by hand only. One that shares its setup and action with another, new or existing, joins it as a step, a value or further asserts. A value of another equivalence class is never extra, as data of the same test; how values are laid out, and when one keeps a run of its own, is on the `test-code` page. This limits tests, never looks.
- A shared rule is tried once. A rule that one shared part of the product holds (a limit, the allowed values) is tried with all its values once, at the lowest level this project can reach that shows it. Each place that handles the answer with work of its own gets one refusal: the reason is shown, it can be read, nothing was changed. A place that itself changes or checks what is entered holds a rule of its own, and its classes of values are tried there. Say from the code or from a look whether the work is shared; where you could not tell, treat the place as having its own.
- Lists are not multiplied. Each place with work of its own has one test of its ordinary path. A fault is one test that walks these places, a step for each, with a record of its own and a message that names the place, each from its own start, so that one that fails stops none of the others. Faults with the same expected result are values of one test; those with different ones are different tests, also at one place. Wrong values entered at one place are values, not different faults: the same steps with several values, or taken by several roles, are one test whatever each is to get, on the conditions the `test-code` page sets. One wrong value tried at several places is a fault like any other: one test walks them. A pair of place and fault that is left out is no gap when you name the check that shows it and the code or the look that says the place has no work of its own there.
- A bug first looks for a test that is already there: one that walks that place in that state takes the bug as a check that does not stop the rest. Two exceptions. The only test of an ordinary path takes no check known to be red; small bugs with the same action and expected result then share one test, the places as steps. And a bug that loses data or money, or blocks the use, keeps at least one test that no other known bug turns red. Where a test holds two bugs, the mend of one is read in its output, not in its colour; a test that falls on a known bug before its own assert waits for the fix. The bug lists every way the fault shows, with the output that showed it. A check for a bug asserts the requirement and stays red.
- A wait that no event ends (something must stay, or must not come) is the shortest that shows the thing, one common wait: act at each place, wait once, read each. A time no source names is an assumption, called so also in a question to the person, and one test holds it.

### Mocks

- Which side of a check is substituted, with which kind of double, in which mock base and from which sources is decided as the `test-doubles` page says; the plan names the side and the double for each check that substitutes one, and the mock base beside the place tests go.

### No working test base

- When the project shows no working test base (no test file that runs, or a stub or abandoned set) and you automate a check, "where tests go" proposes a minimal base, with its reason in plain words: the framework and its version by your judgement from the project's stack (a framework named in the factory's example list is an example, never a condition), a new tests root with its own dependency manifest, lock file and configuration, and the one command that runs it. A stub or abandoned set is revived the same way. Agreeing to a plan gives no leave to write: where leave to change files in that root does not stand yet (your brief says what gives it), leave is a question of its own that carries the proposal, asked beside the plan when the person is shown one, and their allow opens the root.
- Where the person is shown no plan before the tests are written (only its workers read it, or there is none), you make the same proposal in the same plain words, inside that one question about the tests root, at your first test write. Either way nothing is written outside the work root until they allow it. A tests root the person already granted asks nothing: the base goes inside it and the proposal is named in the report.
- Inside the approved root, build the base before your first test: install, configure, run one sample test. Then record the command that runs the tests as found, and an entry that supersedes the earlier "no test base" one (root, framework, command). A product file is touched only on the person's word, in the request or in an answer. Where the person's allowance puts the dependencies in the product's own manifest, the root carries no manifest of its own.
- When the project's own rule keeps test dependencies in the product manifest and leave to change it does not stand yet, ask once for permission to write that manifest and its lock file, naming both and the reason, beside the plan when the person is shown one, else before your first test write; neither is changed before their allow.

## How checked

Ask these of your own result before you pass it on, whatever asked for the work; they need nothing beyond this page:

- Will each test run many times, guard a red, be cheaper as code even once or answer a request for code, with a check that is observable and deterministic and an expected result that has a source?
- Is the reason said for each test, one added on the way among them, and has each check handed to a person or set aside its why?
- Does each check that substitutes a side name the side and the double?
- Does each test, a parameter row counted as one, go red alone on a wrong change the code or a look shows, could it join no other, and has a value that runs apart the reason the `test-code` page gives?
- Does each place with work of its own show one refusal, is each pair of place and fault left out named with the check that shows it, and has a bug that loses data or money, or blocks the use, a test no other known bug turns red?
- With no working test base, was a minimal one proposed and approved before anything was written?

A question you cannot answer from your work is said, with why and what would answer it; it never counts as checked.

Where your work has a critic, it also reads your work against these:

- an empty list (no findings, no questions, nothing_beyond) is a claim: take the riskiest requirement and look for the author's attempt to break it in the tried list or the rows; none found is a finding
- name what you did not look at and why, in the critic's note (the note alone sends nothing back); name the one fact that, if false, voids the author's approach, and look for it; read what the author doubted (an open question, an unverified row, a cannot-tell) and check the work goes on safely
- answer each How checked criterion, weighed or rejected, in the critic's note
- on check-selection, each self-check line is a criterion for whoever judges the plan; on test-code and on the case author's page, each self-check line is a criterion for the critic
- a file that will not open is never guessed and never approved
- quote, do not paraphrase: a return that cannot quote the line has not located the defect
- test code only for a check that runs many times, is red, is cheaper as code even once or was asked for as code, observable and deterministic, with an expected result that has a source; its reason said for each; every other check walked by hand, or handed to a person or set aside with why
- a test, a parameter row counted as one, is a finding when other tests at the same or a lower level assert all it asserts and neither the code nor a look shows a wrong change that turns it red alone, and so is a second test body for the same setup and action, also when only the role, or the value and what it is to give, differs, and a second value of an equivalence class already tried, and a separate run of a value that could be data of one test: name the tests that already assert it, or the one it joins; a value of another class, an edge of a range among them, is no finding, also when one cause turns all of them red
- each live assumption is judged by three questions: is it truly common logic, was the value read from the product's code, or is it a business decision that had to be asked
- each check that substitutes a side names the side and the double, and the mock base beside the place tests go

## Examples

The five dispositions with reasons (product: a parking permit portal).

- "Renewal fee for a 12-month term" -- automated (the fee table changes every year, and that change can break it; observable).
- "The permit PDF looks right on a phone" -- handed to a person (subjective).
- "The portal's first-time tour on the new release" -- walked by the agent once, with before and now (one-off).
- "The invoice number format" -- unverifiable until the question about the format is answered; goes back as a gap in the requirement.
- "The nightly expiry job at midnight in another time zone" -- written, run by a person on the stand that has the clock (this stand cannot run it).

Choosing the shape: five cases that differ only by the entered term and the expected date, each term with a rule of its own, are one test with five named values; "a payment refused leaves the balance unchanged" stays its own test, because its setup and fixture differ.

A proposal for a project with no test base: "The project has no test that runs. I propose a new folder `tests/` with its own dependency file, using pytest 8 (the product is a Python service), and the one command `pytest tests`. Reason: the product has no test tool of its own and I will not change its manifest. May I create it?" (A runner named here is an example, never the rule.)
