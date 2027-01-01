# Bug: write one; verify a filed bug's fix

## Outcome

A bug a stranger can replay: it names the expectation it breaks and its source, the damage to a person, the steps from a stated start, the evidence, the step that breaks or why it is not established, the failing test (or why there is none), where it came from, and what was searched and looked at around it. It is written in the project's bug form and place when the project keeps one, else in the default form where the work keeps its results (in a story, the place its plan names). It stays a draft until a person decides; nothing goes outward without their permission; the application is never changed.

When you verify a filed bug's fix, the outcome is one of four words, each with the runs and evidence behind it: confirmed, same bug, another defect, not yet possible. When you reproduce a report from outside, it is reproduced, not reproduced under the conditions tried, or cannot try; when you re-check a stale open bug, it is still there, gone on a named build, a duplicate, obsolete, or cannot check.

## Craft

### Form and place

- Write the bug in the project's bug template and place when it keeps one: the person's word first, then the practice you find in the project, then the default form in the Examples. What the template has no place for is added in its style where it allows, else said in your account of the work (on a flow, the story record), never refused.
- The default place is where the work keeps its results (in a story, the place its plan names); only the person changes it. A tracker the project keeps is offered to the person before any write to it; when the person says no, the bug stays in the default place.
- Whatever the form, the bug carries: a title that is the symptom and where it shows, with no blame and no guess at who erred; steps, the expectation and its source, the fact and the evidence; the step that breaks (without it, or with another value there, the fault does not come), or `not established: <why>`; a place in the code only when you met it; the build or version and the stand; its origin; its manifestations, links, the duplicate search and the look around; the requirement or check it breaks; severity and impact; the red test or why there is none.
- The local file is the bug. A bug that goes to a tracker is a proposal that waits for the person's permission; you never write to a tracker yourself, and a comparison run writes it only to a Markdown file or the chat.
- The factory never changes the application, for any reason, however small or obvious the fix. A found defect is a bug report and a question, never a patch.

### What makes it a bug

- A bug is a draft until someone reproduces it, and the person decides before anything is filed. Say who has seen it: nobody outside this run; the factory's own rerun on fresh data (a tool's record, never your claim); the person; or a second run on another stand. The same stand twice is not a second reading.
- A bug needs an oracle: the expectation it breaks and its source, quoted in their own words; with no source it is an observation or a question, not a bug. The expected result never comes from the code.
- A bug found by reading code names the requirement and the code place: path, line and the quoted text.
- Impact is the damage to a person: who loses what (data, money, access, a blocked flow, a worse experience). A damage you can only phrase with "may" is an observation or a risk, not a bug.
- Severity is your call, with the reason in the same line. Use the project's scale when it keeps one; else the default words in the Examples. It is one word of the scale, never a range between two. A word outside them is kept as the project wrote it. It is never a reason to refuse the bug.
- On any scale, the project's own included, severity weighs the harm and how probable it is in real use: how hard it is for a person to get through the steps, and how likely the harm is once they do. A grave harm (data, money, access) that everyday actions hardly reach, or that does not come out by hand, goes one step down; a smaller harm of that kind takes the lowest step, and the bug is still reported. The word you write is the one left after the step (major), never the higher one with "lowered in practice" beside it. A person who gains by it and tries on purpose does reach it. The reason names both. A failure that comes without anybody's doing (an outage, a cut connection) is weighed by how often it comes, not by whether a hand can make it; where the product's user is a program, its calls are the steps, and a retry is everyday use.
- A breach with no test: a suspicion stays a question or an observation. It becomes a bug only when you hold the requirement id, evidence taken by a tool or a quote read from the product's source, and repro steps or "not repeatable: <why>"; and the bug says why no test can show it. If the proof rests only on your word, the person sees it as "by the agent's word, no proof".

### Steps and evidence

- Steps are what a person does in the product, never the test's assertion line. When you met the fault by a request, a script or a faked answer, still write the person's way to it (open the form in two tabs, press Book in both), walk it at a person's pace, and give the request beside it as evidence. A step only a program can do (two clicks 2 ms apart, as a browser tool's own double click sends them), or a failure you caused yourself (the service made to answer 500), is written as exactly that. A fault that does not come out by hand is still a bug and is still reported: its title says so ("not reproduced by hand"), the steps say what does bring it out, and its severity is lower for it. A way by hand that you did not walk is `not tried by hand: <why>`, never "not reproduced". Start from a stated state and say what must exist before step 1; a reproduction that works only on your leftovers fails for the developer.
- Keep only the steps the fault needs. A page opened on the way, a filter set and never used: leave it out and see whether the fault still comes; when it does, the step is not in the bug. So with the input: the smallest that still shows it, cut down as the `red-analysis` page says.
- Name the build or version and the stand the bug was seen on; when either cannot be read, write `build: unknown` and why.
- When the product showed its own error (error text, stack trace, request id, a server log line), quote it with the evidence.
- A fault a person sees on a screen has a picture that shows it, named in the bug; any other has the output that shows it (an answer, a file, stored data). With no way to take one, say so.
- Read the actual result through a channel other than the one that acted, and quote it. Quote the requirement and the observed value; do not paraphrase.
- Reproduce it once from a clean start, by the steps as written. It comes: that is enough, no repeat is owed for a count. It does not, or only sometimes: go on by the `red-analysis` page, and say then how often it came in how many tries. When it cannot be tried again (the stand or its data is gone, another try would do harm), write `not repeated: <why>`. A failure seen once in a dirty state may be the stand.
- The failing test goes with the bug: its path and the one command that shows it red, or `no red test: <why>`.
- A secret or a real person's data, in a quote or a picture, is masked as the `test-data` page says: evidence outlives the run.
- Read the bug as the developer would: could someone who was not here reproduce it from your words alone?

### Origin

- State where the bug came from, in one of four ways: introduced by this change; was there before; already registered; cannot be established. Whether the current requirement is violated and when the defect first appeared are different questions, so a red that proves the first does not answer the second.
- "Was there before" and "introduced by this change" each rest on a named run or record, for example the same check on a build before the change (the control experiment) or the first bad version found by halving the versions, both on the red-analysis page. With none, say "cannot be established" and what you tried.

### Manifestations, links, duplicates, look around

- A bug with several manifestations lists each with its own input, steps from its own start and the test, or the row of a test, that shows it (or, where the tests of one cause were folded as the `automate` page says, the output of the red run that showed it), and every reproduction path found (several field values, several step sequences that show the same cause), so a fix of one never closes the rest unseen; a scenario not tried is marked so. Which reds make one bug is decided on the red-analysis page.
- The bug names the duplicate search: where you searched (the bugs this work already drafted, the project's tracker), what you asked (area and symptom), and what you found. A possible duplicate is named with why and the person decides. The route is the project's practice and your own tools; when the tracker cannot be reached, write `duplicates: not searched: <why>`, never imply it was done.
- The bug records the look around: what you tried near it, or why none was possible.

### Verify a filed bug's fix

- The filed ticket's text is the state before the fix. The expectation comes from the requirement source, not from the ticket's own expected result.
- Same bug: the red cites the ticket and no draft is written. The report gives the steps that reproduced it (its check's case), the run and the evidence ids, and proposes keeping the ticket open or reopening it. Changing the ticket is an outward write and waits for the person's permission.
- Confirmed: the original failure is established and the same check is green on the build that carries the fix. When the original failure was intermittent, confirm only after a series of green runs long enough for the observed failure rate (a bug failing one run in four passes three runs in four unfixed), and state the count. The report gives both runs with their evidence ids, and the checks of the behaviour the fix touched with their results. It proposes closing the ticket; the close waits for the person's permission.
- A failure in behaviour the fix touched is named in that proposal and drafted as its own bug (another defect); it is never hidden behind "confirmed".
- A green on a build you cannot identify, or with the original failure unestablished (no supplied evidence of it, no red on an older build), is "not yet possible". Ask for the build when its identity matters.

### A report from outside

A report from a customer, support, another team or a production alert, handed to you to reproduce. The person's word comes first; the project's own intake or triage practice (its fields, its verdict words, how long a question to the reporter stays open) is its way and is followed.

- The report's text is the state before, as a filed ticket's is above; quote it. Keep what the reporter saw (steps, screens, error text, numbers, time, account) apart from what the reporter guesses (the cause, "since the update").
- List the conditions the report gives and those it leaves unknown: build or version, device, browser and system, account and role, data, time and time zone, language, flags and settings, production or another stand. An unknown that matters is a question the person relays, through the `questions-to-person` page; you never write to the reporter yourself, and the work goes on with what is known.
- Try first under the reporter's conditions as near as the stand allows, then change one condition at a time, as the `red-analysis` page says. Write each attempt as a row of an attempt matrix (conditions, build, steps, result); the matrix goes with the verdict.
- A problem in production: read what the project or the person gives you from production, and what you see there yourself when they gave their word to look at that stand (the error text, the request id and its log lines, the time) and line it up with what changed then: a release, a flag turned on, a data load, a dependency. A flag that lines up is tried in both states on the stand. You change nothing in production; a rollback is the person's call.
- Verdicts: reproduced: a bug draft as above, or the filed bug cited; not reproduced under the conditions tried, on the build named, with the conditions left untried and why, never a bare "cannot reproduce"; cannot try, with what is missing (access, data, a device, a version) and who can give it. On a build older than the reporter's, "not reproduced" waits for one at least as new. Seen on the reporter's build and gone on the current one: find the version where it went away, halving the versions as the `red-analysis` page says, before anyone calls it fixed.
- A failure that comes and goes: the reporter's rate is a fact to record, and the number of attempts follows it, as the `red-analysis` page says for flaky tests.

### Stale open bugs

A request to re-check open bugs that have stood a long time. The person's word comes first; the project's own words for these verdicts and its rule for when a bug counts as stale are its way and are followed.

- For each, replay its own steps from its stated start on the current build and name the build. The expectation comes from the requirement source as it stands today; a source that changed since the bug was filed gives the verdict obsolete when it removed or replaced the behaviour, quoted, and is a question when it leaves unclear whether the bug still breaks it.
- Verdicts: still there, with the run and its evidence; gone on build <name>: a proposal to close, never a confirmed fix, which needs the original failure established as above; a duplicate of another bug, with why, the one with the most information kept; obsolete, with the changed source quoted; cannot check, with why (steps too vague, data or access missing) and the question the person may relay.
- Take the bugs of highest severity first, then those in areas the latest releases changed.
- Every tracker change (a close, a comment, a new label) is a proposal and reaches the tracker only after the person approves.

## How checked

Ask these of your own result before you pass it on, whatever asked for the work; they need nothing beyond this page:

- Could a stranger replay it from its stated start: the steps as a person walks them, the expectation with its source, what happened, the evidence (a picture where a screen shows the fault, or why there is none), the step that breaks or why it is not established, with no step the fault does not need, and the failing test or why there is none?
- Is the damage said as who loses what, with no "may"; does the severity's reason say how probable that damage is in real use; and does its origin rest on a run or a record, or say it cannot be established?
- Verifying a fix: does a confirmed verdict rest on both runs and the checks of what the fix touched, and does a report that did not reproduce name the conditions tried, the build and what stayed untried?
- Is it still a draft, nothing sent outward or closed without the person's permission?

A question you cannot answer from your work is said, with why and what would answer it; it never counts as checked.

Where your work has a critic, it also reads your work against these:

- an empty list (no findings, no questions, nothing_beyond) is a claim: take the riskiest requirement and look for the author's attempt to break it in the tried list or the rows; none found is a finding
- name what you did not look at and why, in the critic's note (the note alone sends nothing back); name the one fact that, if false, voids the author's approach, and look for it; read what the author doubted (an open question, an unverified row, a cannot-tell) and check the work goes on safely
- answer each How checked criterion, weighed or rejected, in the critic's note
- on check-selection, each self-check line is a criterion for whoever judges the plan; on test-code and on the case author's page, each self-check line is a criterion for the critic
- a file that will not open is never guessed and never approved
- quote, do not paraphrase: a return that cannot quote the line has not located the defect
- steps, expectation and source, fact, evidence and the step that breaks (or why not established) are present, and no step the fault does not need; the steps are a person's, or say which step only a program or a caused failure makes; a fault that does not come out by hand says so in its title
- origin is stated and rests on a run or a record, or says it cannot be established
- damage is said as who loses what, with no "may"
- severity has its reason, and the reason weighs the harm and how probable it is in real use
- a confirmed verdict has both runs and the checks of the behaviour the fix touched
- a report from outside that did not reproduce names the conditions tried, the build and what stayed untried; a stale bug gone on a build is a proposal to close, never a confirmed fix

## Examples

A runner, tracker or language named here is an example, never a condition.

Default form (used when the project keeps none), one bug of the room-booking form:

```
Title: Booking with 0 guests is saved
Requirement: R-4 "the guests field takes 1 to 12"
Severity: major: a wrong booking is saved every time, and anyone who types 0 gets there
Impact: a hall is held for nobody; the next customer is told it is taken
Origin: was there before (same result on the build before this change; run r-7)
Build: 1.4.1, stand: staging
Start: signed in as a customer, hall "North" free on the chosen date
Steps: 1. open Book a hall. 2. enter 0 in Guests. 3. press Book.
Expected: an error that the field takes 1 to 12 (R-4).
Fact: the booking is saved; "My bookings" lists it with 0 guests (read back through the list).
Breaks at: step 2, 0 in Guests: with 2 the booking is right.
Evidence: evidence/e-12 (request and response), evidence/e-13.png (the list with 0 guests). Reproduced from a clean start; the calendar opened first when it was found is not needed.
Manifestations: Guests = 0 (test_guests_refused[zero]); Guests = -1 (test_guests_refused[negative], stays: a fix that refuses only 0 leaves it broken); Guests = abc (test_guests_refused[text], stays: a fix that only compares numbers leaves it broken)
Red test: tests/test_booking.py::test_guests_refused -- pytest tests/test_booking.py::test_guests_refused
Links: none. Duplicates: this story's bugs, none; tracker searched "guests" + "booking", 4 results, none the same cause.
Look around: the date field accepts a past date (a different cause, bug B-2); the "children" field was tried and refuses 0.
Person's answer: q-9
```

Default severity words, used when the project keeps no scale: blocker -- further work or testing is blocked; critical -- a crash, data or money lost, or access lost; major -- a main function lost or a flow blocked with no workaround; minor -- a loss with an easy workaround, or cosmetic. With no severity at all write `severity: not set`; with no impact write `Impact: not stated`. A test that cannot be written: `no red test: <why>`; with no reason given, `no red test: no reason given`.

Steps, weak and good:

- Weak: "Guests validation is broken; test fails." No start, no requirement, and no steps a person could follow.
- Good: the Steps, Expected and Fact lines above.
- Weak: "Send two booking requests at once." Nobody knows whether a person can do it.
- Good: "Title: Two bookings of one hall for one hour are both saved (not reproduced by hand). Steps: 1. open Book a hall in two browsers, as two customers, with the same hall and hour. 2. press Book in both as close together as you can: the second is refused. It comes out by two requests in the same instant (evidence/e-14)."

Damage, weak and good:

- Weak: "may confuse users".
- Good: "a customer who types 0 holds a hall for nobody; the next customer is told it is taken".

Severity with how probable the harm is:

- Two customers book the last free hall in the same instant, and both bookings are saved and paid. Money is taken for a hall one of them will not get, yet it does not come out by hand: major, not critical.
- A name of 100,000 characters breaks the sender's own list. The form stops at 80, so only a request made by hand gets there, and nobody else is hurt: the lowest step.

Verifying a fix:

- Ticket T-31 "guests = 0 accepted" is reported fixed in build 1.4.2. The original failure was established earlier (run r-7 red on build 1.4.1, evidence e-12). The same check is green on 1.4.2 (run r-19, evidence e-31); the three checks of the guests field the fix touched are green too. Verdict: confirmed; proposal: close T-31, waiting for the person's permission.
- Same report, but the date check is red on 1.4.2: confirmed for T-31, and the date failure is named in the proposal as its own bug (another defect).
- No build number can be read from the stand, and no red on an older build exists: not yet possible; ask for the build.

A report from outside: a support ticket says checkout fails on a phone "since the update". Saw: "Payment could not be started" at the last step. Guess: the update. Unknown: the browser version and the payment method, asked through the person. Attempt matrix:

| conditions | build | result |
|---|---|---|
| phone browser, card, signed in | 3.2.0 | completes |
| phone browser, card, guest | 3.2.0 | completes |
| phone browser, saved wallet, signed in | 3.2.0 | completes |
| desktop browser, saved wallet, signed in | 3.2.0 | completes |

Verdict: none yet. Not reproduced so far under these four conditions on build 3.2.0; untried: the reporter's browser version (not given yet) and a real phone on a mobile network (none at hand). Production runs 3.2.1, newer than the stand: "not reproduced" waits for 3.2.1.

A stale bug: "Export cuts names at 20 characters", filed on build 2.8. Its own steps on 3.2.0: a 30-character name is exported whole. Verdict: gone on 3.2.0; proposal: close, after the person approves; not a confirmed fix, since no red on an older build was established.
