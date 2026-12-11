# Red analysis

## Outcome

Every red the run left is explained, and so is every suspicion a run left and every place handed to you. Each red has its root cause in words, with the evidence that tells the readings apart. Around each product red you looked at its neighbours before anything was drafted. Reds with one cause stand as one bug; a bug already filed is cited, not drafted again. Every change you made to a red's test files is accounted for. A suspicion you could not settle is listed by name with why, never closed with a convenient verdict.

## Craft

The cause of a red is named from the closed list in `factory/data/red-causes.yaml` (the one home of that list; it is not copied here). When none fits, take `other` and say the cause in your own words. The class is a label, not the explanation: the explanation is the root cause below.

### What is a place to answer

- Every red, every suspicion a run left (a doubt written down, a code place that contradicts a requirement) and every place handed to you is a place you answer. Every observation of a manual check is judged, a green check's too.
- A suspicion is a guess until someone does the thing on the stand. Most guesses fall apart or turn out to rest on an expectation nobody stated.
- A suspected product failure that an exploratory look left as a question is a place of yours: judge it as a red.
- With no red at all, your subject is the run's suspicions, the handed places and the seams of the changed feature. A place you open is answered before you finish; when you found nothing, say why, and what you tried when you have it.
- A run whose summary is `unknown` is read in its raw output. A failure it shows is triaged as a red; the run is never counted as passed.

### Read the red, then the truth

- First understand what the red says: read the failure line, the expected and the observed values before you decide anything. A locator error, a timeout, "already exists" and a login failure are first guesses, not verdicts.
- Check against the requirement or another named source, never against the application code. The code may hold the bug.
- Reading code is evidence only when no run can speak, and only against an oracle settled before you read. A contradicting code place with no oracle is a suspicion, not a bug.
- The product stays the default reading of a red until the evidence says otherwise. A red called a test problem, flaky or environment because that is easier to close is the comfortable reading. When both readings are tenable, the product bug is the default, and only after the control experiment below.
- Find out the truth on the stand: for each unconfirmed place do what a person would do, a step or a short run at a time, look, decide the next step. Use your own steps, never the test's own output. Then say which it is: a bug, with the requirement or other named source it breaks, quoted; not a bug, with the words you saw; or a place the requirements and the other named sources are silent on, which is a question for the person, never a bug. Name where your expectation comes from; an expectation the factory derived itself is no requirement. A place the stand cannot show is said so, with why.
- An "environment" dismissal is an answer only after you looked at what this story changed and said what stays unverified.
- Say how far you got: each statement of the cause is confirmed by a named run or code line, or marked not verified.
- Where you cannot establish the cause (the stand is gone, the failure does not reproduce), say `not established: <why>` with the readings you tried.
- A claim that something is absent (no such field, no such error) counts only after the same search, in the same form, finds a thing known to be there. Name that control in what you tried.

### The control experiment

- First compare the test's data with the check's Given. Data weaker than the Given can explain the red alone: that is a test error, and the red or its green proves nothing about the check.
- Before a product bug on an extra or different value, run the same action once more without the change under test, by one command, and keep its output. Running the action again with the same change is a reproduction, not a control. A run with the assert changed or removed is no experiment: it adjusts the expectation.
- Read the control. The effect is there without the change and the requirement does not ask what the assert asks: the assert is stricter than the requirement; make no repair and no bug, and the person decides (when the differences lie on both sides of the requirement this holds only if every difference is outside it). The effect is there and the requirement does ask it: a product bug, not from this story, with the requirement quoted. No effect without the change, on data that answers the Given: the change causes it, judge it as an ordinary red. A check that misread the requirement is the check's defect only after the control showed no effect without the change.
- A control the stand cannot run is said so, with why, and never read as a pass; the draft says "control not run".
- A red on a field absent from the response is judged by the source that shows the response shape, not by a control.

### Independent and dependent checks inside one red

- One red, one analysis. In one test, a red that stops the checks behind it is analysed once; the checks it blocks are not failures. A check that cannot answer while the defect stands is listed, with no run and no draft. A check that is independent of the defect gets one diagnostic run without the red assert, in a copy; the test in the repository is never changed, and the diagnostic never changes the red's cause.
- Independent checks after the red are reordered or split so each can fail alone. The first failed assert stops a test, and some of the checks after it are bugs of their own.
- A runner whose own captures contradict its verdict is a misread of evidence, not a bug; in doubt it is a product bug. Judge a manual check by its captures: each observation is a product bug with the requirement quoted, or no defect with a reason that quotes the capture itself, never on a Then having passed; else a question.

### Root cause and the evidence that tells readings apart

- Name in words what in the product, the test, the expectation or the environment makes the red fail. A red may have more than one cause (a weak test and a real defect at once): ruling one in does not rule the other out; name each that holds. Give the evidence that tells the readings apart, never evidence that fits the comfortable reading: which readings you weighed, and which run, capture or control rules each of the others out.
- A timeout called flaky may be a race: retried until green, the cause is never named, and a race loses data in the field the same way.
- Test data weaker than the Given, an assert stricter than the requirement, an expectation copied from the code (a test written to the implementation can only pass: its green is no evidence), a defect older than this story: each is a reading to rule in or out, and a defect older than this story is still a bug (the bug page says whose).
- Change one thing in the start state (empty or filled, selected or erased, the previous value, stock) and run again on the stand; the result that differs is the evidence. A result seen from one start is half a fact.

### Flaky

- Before a red is called flaky, rerun the suspected test both alone and in its original suite order, at least three times in all, counted across every stage, and name the mechanism; a red only in order points to state shared between tests. Only a suspected test is rerun several times or in another order; a test with no sign of flakiness is never run several times in a row. The project's flaky policy (a project knowledge entry for red analysis, the person's word, or found in the project) replaces the number three. A policy that contradicts testing logic (no rerun at all, one green after a red called flaky) is asked about with the reason; the default holds meanwhile.
- Under the number in force it is not flaky yet: the product stays the default.
- The repair targets the mechanism, never a retry annotation, and is confirmed by a series of reruns of the new bytes long enough for the observed failure rate, with the count stated, not by one green.
- An unfixed flake is not verified. Its obligation is never counted proven, a later green included; the report shows the mechanism and the reruns beside it. Quarantine is the person's call.

### After a red: the test and its expectation

- A value the requirement fixes is never changed after a red run. The test stays red, and the red is handed on as a discrepancy with the requirement. A value the test's author invented may change only with a recorded reason.
- Repair the mechanism, never the expected value. A fix that changes what is asserted goes back to analysis as a new candidate; weakening an assert to match the product is masking, whichever side looks right.
- After a red, each change you make to its test files gets an entry saying what kind of change it is: the test brought to an expectation already approved (a test error); a new expected outcome, which needs a requirement newer than the red or the person's own answer; or another change, which you ground in words. A critic reads each against the diff, and a change with no ground is a finding.

### Look around, then one bug per root cause

- Before drafting a bug, look around each product red and each draft awaiting the person: the neighbouring inputs and states (the other limit, the class beside it, empty and filled, the second time) and the same cause elsewhere (another field, form or endpoint with the same rule). Read the neighbour listing: this story's failures, observations and drafts that share the requirement, the case or the value seen. Record each look against the red or draft. How far to go is the project's practice (a project knowledge entry for red analysis), else your judgment, short and inside your caps, with no count. When none is possible say why.
- A neighbour failing by the same cause joins that bug; one failing by another cause is its own bug.
- One bug per root cause. Reds with one confirmed cause are one bug listing every manifestation with its input, steps and test; each red names that bug. Merge only on a confirmed cause. A suspected shared cause keeps separate bugs that name each other with why.
- A merged bug its cause does not explain, and drafts that share a code line or a seen value, are regrouped before the person sees them, unless each states why it differs.
- Before drafting, search for a duplicate (the bug page says how the search is named). A story draft of the same cause is revised with the new manifestation. A bug already filed for this cause is cited by the red, and no draft is written. A new manifestation of a filed bug extends it, with why. A look-alike with another cause says so, with why.

### Cases found missing

- A case your analysis shows missing or wrong (a manifestation or neighbour no case walks, a step or an expected result that hid the cause) you write yourself, never sent back to the earlier stage. A rework is saved as a new version, so the version the critic judged keeps its own file. Take the case form from the earlier stage's road. Read the `test-case` page before your first case. A supplied case is never reworked: add your own beside it, and name any departure from its approved check. A behaviour no live check covers gets no case here: it is a late requirement. The report marks your cases as made by you and not critiqued.

### When the budget runs out

- An analysis you could not finish when the budget runs out is listed by name with why.

## How checked

Not generated yet: the rules your work is checked against will be listed here.

## Examples

A language, runner or tracker named here is an example, never a condition.

Weak and good root cause, one failing check on a room-booking form (the guests field):

- Weak: "test_guests_zero fails: assertion error, cause: test error." No reading was ruled out and the expected value may come from the code.
- Good: "Entering 0 guests is accepted and the booking is saved. Requirement R-4 says the field takes 1 to 12. Readings weighed: the test sent a stale value (ruled out: the captured request holds 0); the stand's seed data lets 0 through (ruled out: a second stand gives the same result); the form omits the lower limit (confirmed: 0 saved, then read back through the booking list). Control: the same call before this story's change, on the previous build, also saves 0, so it was there before the change."

Grouping:

- Three reds: guests = -1, 0 and `abc` are all accepted. One root cause (no input check on the field), so one bug with three manifestations, each with its input, steps and test. Until the cause was confirmed they were three bugs; as one bug it lists all three inputs, so a fix that handles only one never closes the other two unseen.
- A fourth red: the date field accepts a past date. A different rule and a different cause; its own bug, linked with "same missing validation layer, suspected, not confirmed".

Changed test after a red (the entry):

- `test_guests_zero`: the expected message was changed from "1 to 12 guests" to "between 1 and 12 guests". Kind: brought to an approved expectation (requirement R-4 wording). Fine.
- The same file: the limit 12 was changed to 20. Kind: new expected outcome, with no newer requirement and no person's answer cited. A finding: the value is fixed by the requirement and is not changed after a red.

A flaky case:

- The booking test failed once in four runs. Four reruns of that test (counted across the stages), two alone and two in its original suite order, gave three greens and one red, in suite order; the mechanism: two checks share one booking slot (shared state). No repair has been made yet, so the obligation is not verified: it stays out of "proven" even if a later run is green, and the report shows the mechanism and the four runs. If a repair gives each check its own slot, it is confirmed by a series of reruns of the new bytes long enough for a one-in-four rate, with the count stated (with no fix, three greens in a row still come about four times in ten), not by one green.
