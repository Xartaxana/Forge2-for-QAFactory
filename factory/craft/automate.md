# Automate: what earns test code, how many tests, mocks, where tests go

## Outcome

Test code is written only for what will run many times or is red, and only where the check is observable and deterministic and its expected result has a source. Everything else is walked by hand, handed to a person, or set aside, each with a reason. Cases and tests are not one-to-one: you choose how many tests carry the checks. Where the project has no working test base, a minimal one is proposed in its own root and approved before anything is written. Forms named here (disposition words, where tests go, the test base) are defaults under the index's common rule.

## Craft

### What to automate

- Automate what runs many times (what this story adds to the project's regression) and what is red: a failing test proves the bug to the developer and is the re-check of the fix. A one-off check of new behaviour that will not join the regression is walked by hand by the agent. Each check's reason says "regression: yes" or "regression: no".
- Give every check one disposition with a reason, never without one: automated; walked by the agent; handed whole to a person; not tested on purpose, with the reason; or unverifiable (no observable check exists, which goes back as a defect of the requirement, or the check waits for a question). A disposition with no reason is a guess with a label.
- A check is automated only when it is observable and deterministic. Without that it is walked by hand (a one-off, or it depends on a non-deterministic third party) or unverifiable (subjective). Besides that, at least one of these holds: the story's intent or the project's definition of "tested" calls for automated coverage of new behaviour; the behaviour is on the user's main path or a contract boundary and no existing test defends it (extend, never duplicate); a risk signal (a critical flow, a fragile area, a history of bugs, a shared component, a migration in the radius) pulls it in. The impact of a check orders the work and what is cut first; it never switches automation on or off.
- The level of what is automated is decided bottom up, in this order: (1) a unit or API-level test, if it can observe the behaviour through a stable interface, never one tied to the code's inner structure; (2) otherwise end to end: extend an existing test that walks the area, or write a new one; (3) walked by hand by the agent, showing the person before and now, when it cannot or need not be automated; (4) checked by a person, when the judgement is subjective or a person decides it faster and cheaper; (5) written but run by a person elsewhere, when this stand cannot run it. A case that becomes automatable after a person's answer climbs the ladder again.
- A proposed test for a rule nobody stated gets no test before the person's answer. A test the person approved is written; a struck or unapproved one is not. An expectation that rests on common logic or an assumption is not a reason to write a test.

### How many tests

- Cases say what to cover; you choose how many tests carry them. For each group of checks pick one of: reuse an existing test unchanged, extend one, parametrise, consolidate into one scenario, or write a new one. Cases and tests are many-to-many, never assumed one-to-one. One obligation is one observable assertion, though one test may prove several obligations and several tests may together prove one. Parametrise when setup and action are the same: the data and the expected value are the parameter's data, and each row names the case or cases it proves. Different Thens are consolidated or kept apart with a reason. Keep several asserts of one behavioural outcome together; weigh maintainability, diagnostic value and cost. A relative result asserts both sides; cancelling actions assert after each action.
- As many tests as cover the scenarios that matter, none extra, unless the person or the project sets the number (a test for each case). A test is judged by the expected results (obligations) its asserts prove, never by the count of checks or cases; a row of a parametrised test counts as a test. It is extra when other tests, at the same or a lower level, assert all it asserts and neither the code nor a look shows a wrong change that turns it red and leaves them all green; one that can only be imagined saves no test. The same expected result is not enough to call it extra, nor is one cause that turns both red: a value of another equivalence class is never extra, as a parameter of the same test; another edge of the same range, a path or a role the product treats apart, or another place the result shows (the answer and the stored record) can break alone, and you name where the code or a look shows it. Drop an extra one. One that is not extra but shares its setup and action with another joins it, as a row or as further asserts; before you write a new test, ask whether it can be a step or an assert of another, a parameter of one, or part of an existing one, and say why when it cannot. How values and asserts are laid out in it, one expected red among them, is on the `test-code` page. Say in your account what is then looked at by hand only. One more entry point, role or state gets a test of its own only where a source, the code path or a look shows that the product treats it apart, or where you looked for that and could not tell: then one test for it, added and never multiplied by another list, and you say so; ways in that share one path are automated once, at the lowest level that shows the path. Lists are not multiplied: three screens by two states is not six tests until each can fail alone. This limits tests, never looks: what you try by hand is not cut by it.
- One cause, one red. When your new tests are red by one confirmed cause, keep the plainest, at the lowest level that shows it, before you hand them over. Another stays when it stands at another place or another way in that can stay broken after the first is mended (one wrong caption on buttons of several pages is checked on each), and you name that place; this is rare. At the same place and way in, the values of other equivalence classes stay as parameters of the one test, red together; a second value of one class, or a second test body, does not stay. A test that falls on this cause before an assert of its own is no second red: it waits for the fix. The bug still lists every way the fault shows, with the output of the red run that showed it. It is folding your own new tests, never hiding a red: the kept test asserts the requirement and stays red.

### Mocks

- Which side of a check is substituted, with which kind of double, in which mock base and from which sources is decided as the `test-doubles` page says; the plan names the side and the double for each check that substitutes one, and the mock base beside the place tests go.

### No working test base

- When the project shows no working test base (no test file that runs, or a stub or abandoned set) and you automate a check, "where tests go" proposes a minimal base, with its reason in plain words: the framework and its version by your judgement from the project's stack (a framework named in the factory's example list is an example, never a condition), a new tests root with its own dependency manifest, lock file and configuration, and the one command that runs it. A stub or abandoned set is revived the same way. The approval of the test plan is the one ask and writes the root.
- With no planning stage in this run (tests entered directly), you make the same proposal in the same plain words, inside the one question about the tests root at your first test write; nothing is written outside the work root meanwhile, and the answer writes the root. A tests root the person already granted asks nothing: the base goes inside it and the proposal is named in the report.
- Inside the approved root, build the base before your first test: install, configure, run one sample test. Then record the command that runs the tests as found, and an entry that supersedes the earlier "no test base" one (root, framework, command). A product file is touched only by the product-file question. Where the person's allowance puts the dependencies in the product's own manifest, the root carries no manifest of its own.
- When the project's own rule keeps test dependencies in the product manifest, ask once for permission to write that manifest and its lock file, naming both and the reason, in the same message that proposes the plan; their allow writes the permission.

## How checked

Ask these of your own result before you pass it on, whatever asked for the work; they need nothing beyond this page:

- Will each test run many times or guard a red, with a check that is observable and deterministic and an expected result that has a source?
- Has every other check its disposition (by hand, to a person, set aside) with its reason?
- Does each check that substitutes a side name the side and the double?
- Does each test, a parameter row counted as one unless its value is of another class, assert something the others at the same or a lower level do not, so that a wrong change the code or a look shows turns it red and leaves them green, could it join none of them, and does one cause hold one red, or is the other place, way in or class of values named where a second stays?
- With no working test base, was a minimal one proposed and approved before anything was written?

A question you cannot answer from your work is said, with why and what would answer it; it never counts as checked.

Where your work has a critic, it also reads your work against these:

- an empty list (no findings, no questions, nothing_beyond) is a claim: take the riskiest requirement and look for the author's attempt to break it in the tried list or the rows; none found is a finding
- name what you did not look at and why, in the critic's note (it opens no round); name the one fact that, if false, voids the author's approach, and look for it; read what the author doubted (an open question, an unverified row, a cannot-tell) and check the work goes on safely
- answer each How checked criterion, weighed or rejected, in the critic's note
- on check-selection, each self-check line is a criterion for the plan critic; on test-code and on the case author's page, each self-check line is a criterion for the tests critic
- a file that will not open is never guessed and never approved
- quote, do not paraphrase: a return that cannot quote the line has not located the defect
- test code only for a check that runs many times or is red, observable and deterministic, with an expected result that has a source; every other check walked by hand, handed to a person or set aside, each with a reason
- a test, a parameter row counted as one, is a finding when other tests at the same or a lower level assert all it asserts and neither the code nor a look shows a wrong change that turns it red alone, and so is a second test body for the same setup and action, and a second value of an equivalence class already tried: name the tests that already assert it; a parameter whose value is of another class, an edge of a range among them, is no finding, also when one cause turns all of them red
- each live assumption is judged by the plan critic's three assumption questions (is it truly common logic, was the value read from the product's code, or is it a business decision that had to be asked)
- each check that substitutes a side names the side and the double, and the mock base beside the place tests go

## Examples

The five dispositions with reasons (product: a parking permit portal).

- "Renewal fee for a 12-month term" -- automated (runs on every build; observable; regression: yes).
- "The permit PDF looks right on a phone" -- handed to a person (subjective; regression: no).
- "The portal's first-time tour on the new release" -- walked by the agent once, with before and now (one-off; regression: no).
- "The invoice number format" -- unverifiable until the question about the format is answered; goes back as a gap in the requirement.
- "The nightly expiry job at midnight in another time zone" -- written, run by a person on the stand that has the clock (this stand cannot run it).

Choosing the shape: five cases that differ only by the entered term and the expected date, each term with a rule of its own, are one parametrised test with five parameter names; "a payment refused leaves the balance unchanged" stays its own test, because its setup and fixture differ.

A proposal for a project with no test base: "The project has no test that runs. I propose a new folder `tests/` with its own dependency file, using pytest 8 (the product is a Python service), and the one command `pytest tests`. Reason: the product has no test tool of its own and I will not change its manifest. Say yes to create it." (A runner named here is an example, never the rule.)
