# Red analysis

## Outcome

Every red the run left is explained, and so is every suspicion a run left and every place handed to you. Each red has its root cause in words, with the evidence that tells the readings apart. Around each product red you looked at its neighbours before anything was drafted. Reds with one cause stand as one bug; a bug already filed is cited, not drafted again. Every change you made to a red's test files is accounted for. A suspicion you could not settle is listed by name with why, never closed with a convenient verdict.

## Craft

Name the class of a red's cause: a product bug, a mistake in the test, a wrong case or expectation, an expectation stricter than the requirement, a stale mock, the environment, the wrong version, a flaky test, or no defect. When none fits, say the cause in your own words. The class is a label, not the explanation: the explanation is the root cause below.

The ways to narrow a failure down on this page serve every failure you meet: a red, a suspicion, a breach seen in a manual pass or a live look. Take those the failure gives you a reason for; they are a start, never a list to finish. A breach met while walking or looking is handed on as that work says; before that, while the stand is at hand, cut its steps, repeat it once from a clean start and say the worst effect on a person you saw; the search for a worse one is the analysis's, as below.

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
- Where you cannot establish the cause (the stand is gone, the failure does not reproduce), say `not established: <why>` with the readings you tried, and, when the product was reached, ask the person "bug or not": what was seen and from which start, what you tried, what each answer makes of it. What a source or an answer of theirs already decides is cited, not asked; it settles whether this is a bug, never what caused it.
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
- Test data weaker than the Given, an assert stricter than the requirement, an expectation copied from the code (a test written to the implementation can only pass: its green is no evidence), a defect older than this story: each is a reading to rule in or out, and a defect older than this story is still a bug.
- Vary the start: change one thing in the start state (empty or filled, selected or erased, a previous value, a different stock) and repeat the same steps or keys; write each start beside its result. The result that differs is the evidence; a result seen from one start is half a fact. When a field behaves oddly, try this first.
- Vary what surrounds the failure the same way: the settings that persist between sessions, the data the product loads (a file or a list it reads at start, records an older version wrote) and the environment (a browser, a device, a locale or time zone, another stand). The data loaded at start is the one most often forgotten.
- Find the first step where the state goes wrong. The failure you see ends a chain: from a start you know is good, read the state after each step (the stored record, the response, the screen, the log) and name the first step whose state already breaks what the requirements and the other named sources expect. The cause is looked for at that step, not at the one that shows the failure. With many steps, read the state halfway first, then halfway again in the half where it went wrong.
- Cut the steps and the input to the fewest that still fail: remove half at a time, not one by one, and keep the half that still fails; when neither half fails alone, cut smaller pieces. Stop when every step and every part left is needed. A run that fails with another message has not reproduced the failure: count it as a different result. A cut-down failure is easier to explain and shows duplicates.
- When it worked before, find where it stopped working, where older versions can be run: run the same check on a version known good and one known bad, then on the one halfway between, and go on in the half that holds the change (for example git bisect over commits, or halving over nightly builds). Start each step from a clean build; a version you cannot test is marked and skipped, and the wider range it leaves is said. The first bad version and its change are evidence, not yet the cause.
- Watch for the probe changing the result: added logging, a debugger, a slower step, a capture or a wait can hide or create a failure, above all one about timing. A failure that goes away as soon as you look closer is a sign of timing, not a fix: say so.
- Keep a log as you go, one line per experiment: what you changed, what you expected, what you saw. Change one thing per run, so each result speaks for one change. The log is the "what you tried" of your answer, and each reading it rules out is named there.

### Flaky

- Before a red is called flaky, rerun the suspected test both alone and in its original suite order, at least three times in all, counted across every stage, and name the mechanism; a red only in order points to state shared between tests. Only a suspected test is rerun several times or in another order; a test with no sign of flakiness is never run several times in a row. The project's flaky policy (a project knowledge entry for red analysis, the person's word, or found in the project) replaces the number three. A policy that contradicts testing logic (no rerun at all, one green after a red called flaky) is asked about with the reason; the default holds meanwhile.
- Under the number in force it is not flaky yet: the product stays the default.
- To find the mechanism of a failure that comes and goes, a test's or the product's, list what the runs do not control: state left by earlier checks, the order of events, timing and waits, data that changes, the clock, the stand's load. Take control of one at a time until the failure comes every time or never. The failure is intermittent; its cause is not.
- Look at thresholds and first use: a cache cold on the first run, a limit crossed only after many records, a session that expires after a while, a counter that rolls over.
- Test a suspected race by moving the timing on purpose: a short wait at the suspect spot in a copy of the test (the test in the repository is never changed), checks run in parallel, a slower stand where it is marked safe to break. A failure that comes every time with the wait in one place and never with it in another names the race. A recording of a failing run that can be replayed helps where the project keeps one.
- Size the number of runs to the failure rate: a failure once in twenty runs still passes twenty runs in a row about one time in three, and telling one in a hundred from one in fifty takes about a thousand runs. Say the count and the rate it can rule out; when the runs needed do not fit, say what the runs you made cannot rule out.
- The repair targets the mechanism, never a retry annotation, and is confirmed by a series of reruns of the new bytes long enough for the observed failure rate, with the count stated, not by one green.
- An unfixed flake is not verified. Its obligation is never counted proven, a later green included; the report shows the mechanism and the reruns beside it. Quarantine is the person's call.

### After a red: the test and its expectation

- A value the requirement fixes is never changed after a red run. The test stays red, and the red is handed on as a discrepancy with the requirement. A value the test's author invented may change only with a recorded reason.
- Repair the mechanism, never the expected value. A fix that changes what is asserted goes back to analysis as a new candidate; weakening an assert to match the product is masking, whichever side looks right.
- After a red, each change you make to its test files gets an entry saying what kind of change it is: the test brought to an expectation already approved (a test error); a new expected outcome, which needs a requirement newer than the red or the person's own answer; or another change, which you ground in words. A critic reads each against the diff, and a change with no ground is a finding.

### Look around, then one bug per root cause

- Before drafting a bug, look around each product red and each draft awaiting the person: the neighbouring inputs and states (the other limit, the class beside it, empty and filled, the second time) and the same cause elsewhere (another field, form or endpoint with the same rule, another product built on the same component). Read the neighbour listing: this story's failures, observations and drafts that share the requirement, the case or the value seen. Record each look against the red or draft. How far to go is the project's practice (a project knowledge entry for red analysis), else your judgment, short and inside your caps, with no count. When none is possible say why.
- Look for a worse consequence before you settle on the one you saw: follow the failure a step further, with more data, into a flow that depends on it, and see whether a person loses data, money or access or is blocked. A failure that looks minor is often the edge of a serious one. Each consequence is judged against the requirements and the other named sources like the first; the worst you showed, and how, goes with the bug.
- Show it with ordinary values too: a failure shown only with an extreme value (the longest name, the largest amount) is easy to put off, and the most ordinary values that still fail make it believable. Give both.
- A neighbour failing by the same cause joins that bug; one failing by another cause is its own bug.
- One bug per root cause. Reds with one confirmed cause are one bug listing every manifestation with its input, steps and test; each red names that bug. Merge only on a confirmed cause. A suspected shared cause keeps separate bugs that name each other with why.
- A merged bug its cause does not explain, and drafts that share a code line or a seen value, are regrouped before the person sees them, unless each states why it differs.
- Before drafting, search for a duplicate. A story draft of the same cause is revised with the new manifestation. A bug already filed for this cause is cited by the red, and no draft is written. A new manifestation of a filed bug extends it, with why. A look-alike with another cause says so, with why.

### Cases found missing

- A case your analysis shows missing or wrong (a manifestation or neighbour no case walks, a step or an expected result that hid the cause) you write yourself, never sent back to the earlier stage. A rework is saved as a new version, so the version the critic judged keeps its own file. Take the case form from the earlier stage's road. A supplied case is never reworked: add your own beside it, and name any departure from its approved check. A behaviour no live check covers gets no case here: it is a late requirement. The report names your cases as made by you, and as checked by nobody else when nobody has.

### When the budget runs out

- An analysis you could not finish when the budget runs out is listed by name with why.

## How checked

Ask these of your own result before you pass it on, whatever asked for the work; they need nothing beyond this page:

- Does each red's root cause name the readings weighed and the run, capture or control that rules each out?
- Did you look at each product red's neighbours before anything was drafted?
- Do reds with one cause stand as one bug, and is a bug already filed cited, not drafted again?
- Is each change to a red's test files accounted for, and each suspicion you could not settle listed with why?

A question you cannot answer from your work is said, with why and what would answer it; it never counts as checked.

Where your work has a critic, it also reads your work against these:

- an empty list (no findings, no questions, nothing_beyond) is a claim: take the riskiest requirement and look for the author's attempt to break it in the tried list or the rows; none found is a finding
- name what you did not look at and why, in the critic's note (it opens no round); name the one fact that, if false, voids the author's approach, and look for it; read what the author doubted (an open question, an unverified row, a cannot-tell) and check the work goes on safely
- answer each How checked criterion, weighed or rejected, in the critic's note
- on check-selection, each self-check line is a criterion for the plan critic; on test-code and on the case author's page, each self-check line is a criterion for the tests critic
- a file that will not open is never guessed and never approved
- quote, do not paraphrase: a return that cannot quote the line has not located the defect
- a root cause names the readings weighed and the run, capture or control that rules each out
- a changed test file after a red has an entry with a ground
- reds with one cause are one bug; a merged bug its cause does not explain is regrouped
- an absence claim names its control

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

Narrowing a failure down (a booking at 99.99 with a discount code of 10%; the requirement: prices are rounded down to whole cents; payment shows 90.00 where 89.99 is due):

- First bad step: reading the state after each step, the cart holds the right price, the discount step stores 89.991, and payment only shows it rounded up. The cause is looked for at the discount step, not at payment.
- Worse and ordinary: followed one step further, the payment provider refuses the odd amount and the booking stays locked, so the person cannot book at all: the worst effect shown. It was first seen on the largest price the form takes, 99999.99; the ordinary 99.99 fails the same way, and the bug gives both.
- The log: "1. Changed: no discount code. Expected: 99.99 paid. Saw: 99.99 paid. 2. Changed: the code on a price of 50.00 (45.00 exactly). Expected: 45.00 paid. Saw: 45.00 paid. So: only a discount that leaves part of a cent fails."

A flaky case:

- The booking test failed once in four runs. Four reruns of that test (counted across the stages), two alone and two in its original suite order, gave three greens and one red, in suite order; the mechanism: two checks share one booking slot (shared state). No repair has been made yet, so the obligation is not verified: it stays out of "proven" even if a later run is green, and the report shows the mechanism and the four runs. If a repair gives each check its own slot, it is confirmed by a series of reruns of the new bytes long enough for a one-in-four rate, with the count stated (with no fix, three greens in a row still come about four times in ten), not by one green.
- Timing: another booking test failed 5 runs of 20. In a copy of the test with a 2-second wait between the save and reading the list, it failed 0 of 20; the same wait before the save changed nothing (5 of 20). The mechanism: reading the list races the save. Whether the list must show the booking at once is for the requirements and the other named sources to say; if it must, this is a product bug, and the repair is never a fixed wait or a retry.
