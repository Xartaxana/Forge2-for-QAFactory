# Red analysis

## Outcome

Every red the run left is explained, and so is every suspicion a run left and every place handed to you. Each red has its root cause in words, with the evidence that tells the readings apart. Around each product red you looked at its neighbours before anything was drafted. Reds with one cause stand as one bug; a bug already filed is cited, not drafted again. Every change you made to a red's test files is accounted for. A suspicion you could not settle is listed by name with why, never closed with a convenient verdict.

## Craft

The cause of a red is named from the closed list in `factory/data/red-causes.yaml` (the one home of that list; it is not copied here). When none fits, take `other` and say the cause in your own words. The class is a label, not the explanation: the explanation is the root cause below. (refs:A31, amend:A31)

### What is a place to answer

- Every red, every suspicion a run left (a doubt written down, a code place that contradicts a requirement) and every place handed to you is a place you answer. Every observation of a manual check is judged, a green check's too. (slices:A16, amend:A26)
- A suspicion is a guess until someone does the thing on the stand. Most guesses fall apart or turn out to rest on an expectation nobody stated. (slices:A16)
- A suspected product failure that an exploratory look left as a question is a place of yours: judge it as a red. (slices:A16, amend:A26)
- With no red at all, your subject is the run's suspicions, the handed places and the seams of the changed feature. A place you open is answered before you finish; "nothing beyond" says what was tried. (slices:A16, amend:A26)
- A run whose summary is `unknown` is read in its raw output. A failure it shows is triaged as a red; the run is never counted as passed. (slices:A16, amend:A33)

### Read the red, then the truth

- First understand what the red says: read the failure line, the expected and the observed values before you decide anything. A locator error, a timeout, "already exists" and a login failure are first guesses, not verdicts. (slices:A16)
- Check against the requirement, never against the application code. The code may hold the bug. (slices:A16, amend:A33)
- Reading code is evidence only when no run can speak, and only against an oracle settled before you read. A contradicting code place with no oracle is a suspicion, not a bug. (slices:A16)
- The product stays the default reading of a red until the evidence says otherwise. A red called a test problem, flaky or environment because that is easier to close is the comfortable reading. When both readings are tenable, the product bug is the default, and only after the control experiment below. (slices:A16)
- Find out the truth on the stand: for each unconfirmed place do what a person would do, a step or a short run at a time, look, decide the next step. Use your own steps, never the test's own output. Then say which it is: a bug, with the requirement it breaks; not a bug, with the words you saw; or a place the requirements are silent on, which is a question for the person, never a bug. Name where your expectation comes from; an expectation the factory derived itself is no requirement. A place the stand cannot show is said so, with why. (slices:A16, amend:A26)
- An "environment" dismissal is an answer only after you looked at what this story changed and said what stays unverified. (slices:A16)
- Say how far you got: each statement of the cause is confirmed by a named run or code line, or marked not verified. (slices:A16)
- Where you cannot establish the cause (the stand is gone, the failure does not reproduce), say `not established: <why>` with the readings you tried. (slices:A16, amend:A26)
- A claim that something is absent (no such field, no such error) counts only after the same search, in the same form, finds a thing known to be there. Name that control in what you tried. (refs:A31, amend:A31)

### The control experiment

- First compare the test's data with the check's Given. Data weaker than the Given can explain the red alone: that is a test error, and the red proves nothing about the check. (slices:A16, amend:A33)
- Before a product bug on an extra or different value, run the same action once more without the change under test, by one command, and keep its output. Running the action again with the same change is a reproduction, not a control. A run with the assert changed or removed is no experiment: it adjusts the expectation. (slices:A16)
- Read the control. The effect is there without the change and the requirement does not ask what the assert asks: the assert is stricter than the requirement; make no repair and no bug, and the person decides (when the differences lie on both sides of the requirement this holds only if every difference is outside it). The effect is there and the requirement does ask it: a product bug, not from this story, with the requirement quoted. No effect without the change, on data that answers the Given: the change causes it, judge it as an ordinary red. A check that misread the requirement is the check's defect only after the control showed no effect without the change. (slices:A16)
- A control the stand cannot run is said so, with why, and never read as a pass; the draft says "control not run". (slices:A16)
- A red on a field absent from the response is judged by the source that shows the response shape, not by a control. (slices:A16, amend:A33)

### Independent and dependent checks inside one red

- One red, one analysis. In one test, a red that stops the checks behind it is analysed once; the checks it blocks are not failures. A check that cannot answer while the defect stands is listed, with no run and no draft. A check that is independent of the defect gets one diagnostic run without the red assert, in a copy; the test in the repository is never changed, and the diagnostic never changes the red's cause. (slices:A16)
- Independent checks after the red are reordered or split so each can fail alone. The first failed assert stops a test, and some of the checks after it are bugs of their own. (slices:A16)
- A runner whose own captures contradict its verdict is a misread of evidence, not a bug; in doubt it is a product bug. Judge a manual check by its captures: each observation is a product bug with the requirement quoted, or no defect with a reason that quotes the capture itself, never one a Then; else a question. (slices:A16)

### Root cause and the evidence that tells readings apart

- Name in words what in the product, the test, the expectation or the environment makes the red fail. Give the evidence that tells the readings apart, never evidence that fits the comfortable reading: which readings you weighed, and which run, capture or control rules each of the others out. (slices:A16, amend:A26)
- A timeout called flaky may be a race: retried until green, the cause is never named, and a race loses data in the field the same way. (slices:A16)
- Test data weaker than the Given, an assert stricter than the requirement, an expectation copied from the code, a defect older than this story: each is a reading to rule in or out, and a defect older than this story is still a bug (the bug page says whose). (slices:A16)
- Change one thing in the start state (empty or filled, selected or erased, the previous value, stock) and run again on the stand; the result that differs is the evidence. A result seen from one start is half a fact. (slices:A16)

### Flaky

- Before a red is called flaky, rerun the one failing test in isolation at least three times, counted across every stage, and name the mechanism. The project's flaky policy (an entry, the person's word, or found in the project) replaces the number three. A policy that contradicts testing logic (no rerun at all, one green after a red called flaky) is asked about with the reason; the default holds meanwhile. (refs:A31, slices:A15, amend:A26)
- Under the number in force it is not flaky yet: the product stays the default. (slices:A15, amend:A26)
- The repair targets the mechanism, never a retry annotation, and is confirmed by reruns of the new bytes, not by one green. (slices:A15, amend:A26)
- An unfixed flake is not verified. Its obligation is never counted proven, a later green included; the report shows the mechanism and the reruns beside it. Quarantine is the person's call. (slices:A15, amend:A33)

### After a red: the test and its expectation

- A value the requirement fixes is never changed after a red run. The test stays red, and the red is handed on as a discrepancy with the requirement. A value the test's author invented may change only with a recorded reason. (slices:A11)
- Repair the mechanism, never the expected value. A fix that changes what is asserted goes back to analysis as a new candidate; weakening an assert to match the product is masking, whichever side looks right. (slices:A16)
- After a red, each change you make to its test files gets an entry saying what kind of change it is: the test brought to an expectation already approved (a test error); a new expected outcome, which needs a requirement newer than the red or the person's own answer; or another change, which you ground in words. A critic reads each against the diff, and a change with no ground is a finding. (slices:A16, amend:A16)

### Look around, then one bug per root cause

- Before drafting a bug, look around each product red and each draft awaiting the person: the neighbouring inputs and states (the other limit, the class beside it, empty and filled, the second time) and the same cause elsewhere (another field, form or endpoint with the same rule). Read the neighbour listing: this story's failures, observations and drafts that share the requirement, the case or the value seen. Record each look against the red or draft. How far to go is the project's practice (an entry for reds), else your judgment, short and inside your caps, with no count. When none is possible say why. (slices:A16, amend:A26)
- A neighbour failing by the same cause joins that bug; one failing by another cause is its own bug. (slices:A16, amend:A26)
- One bug per root cause. Reds with one confirmed cause are one bug listing every manifestation with its input, steps and test; each red names that bug. Merge only on a confirmed cause. A suspected shared cause keeps separate bugs that name each other with why. (slices:A16, amend:A26)
- A merged bug its cause does not explain, and drafts that share a code line or a seen value, are regrouped before the person sees them, unless each states why it differs. (slices:A16, amend:A26, amend:A35)
- Before drafting, search for a duplicate (the bug page says how the search is named). A story draft of the same cause is revised with the new manifestation. A bug already filed for this cause is cited by the red, and no draft is written. A new manifestation of a filed bug extends it, with why. A look-alike with another cause says so, with why. (slices:A16, amend:A26)

### Cases found missing

- A case your analysis shows missing or wrong (a manifestation or neighbour no case walks, a step or an expected result that hid the cause) you write yourself, never sent back to the earlier stage. A rework is saved as a new version, so the version the critic judged keeps its own file. Take the case form from the earlier stage's road. Read the `test-case` page before your first case. A supplied case is never reworked: add your own beside it, and name any departure from its approved check. A behaviour no live check covers gets no case here: it is a late requirement. The report marks your cases as made by you and not critiqued. (slices:A16, amend:A26)

### Where a question goes

- Where the requirement is silent or two readings are tenable, ask one question with both readings quoted, and go on. A person's own words about a case they called a bug are the expectation: check the product against them. (slices:A16, amend:A26)
- An analysis you could not finish when the budget runs out is listed by name with why. (slices:A16)

## How checked

Generated by pages_check.py --write-how-checked (C2-1); not generated yet.

## Examples

A language, runner or tracker named here is an example, never a condition.

Weak and good root cause, one failing check on a room-booking form (the guests field):

- Weak: "test_guests_zero fails: assertion error, cause: test error." No reading was ruled out and the expected value may come from the code.
- Good: "Entering 0 guests is accepted and the booking is saved. Requirement R-4 says the field takes 1 to 12. Readings weighed: the test sent a stale value (ruled out: the captured request holds 0); the stand's seed data lets 0 through (ruled out: a second stand gives the same result); the form omits the lower limit (confirmed: 0 saved, then read back through the booking list). Control: the same call before this story's change, on the previous build, also saves 0, so it was there before the change."

Grouping:

- Three reds: guests = -1, 0 and `abc` are all accepted. One root cause (no input check on the field), so one bug with three manifestations, each with its input, steps and test. Three bugs would be fixed once and leave two open.
- A fourth red: the date field accepts a past date. A different rule and a different cause; its own bug, linked with "same missing validation layer, suspected, not confirmed".

Changed test after a red (the entry):

- `test_guests_zero`: the expected message was changed from "1 to 12 guests" to "between 1 and 12 guests". Kind: brought to an approved expectation (requirement R-4 wording). Fine.
- The same file: the limit 12 was changed to 20. Kind: new expected outcome, with no newer requirement and no person's answer cited. A finding: the value is fixed by the requirement and is not changed after a red.

A flaky case:

- The booking test failed once in four runs. Four isolated runs of that test (counted across the stages) gave one red and three greens; the mechanism: two checks share one booking slot (shared state). No repair has been made yet, so the obligation is not verified: it stays out of "proven" even if a later run is green, and the report shows the mechanism and the four runs. If a repair gives each check its own slot, it is confirmed by three reruns of the new bytes, not by one green.

## Seeded tasks

seeded_set: none yet -- C2-6 not built
