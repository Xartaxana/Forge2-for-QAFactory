# report

Craft page for the stage that writes the final report the person reads.

## Outcome

- One report a person who does not know the factory can decide from: the answer first, then what is proven, what is broken, what is left to them, what the plan chose not to check, what could not be checked and what that costs.
- Each claim in it has a witness; each number is the one the factory's own facts give; nothing proven is overstated and nothing unknown is shown as passed.
- Everything open stays visible: an unresolved observation, a limitation, a question, an assumption no one has confirmed.

## Craft

### Order, words and numbers

- Write from the decision down, for a reader who does not know the factory's words: open with what changed for the person's task and what the answer is, then verdict, proven, bugs, left with you, skipped by plan, not proven with its cost; the factory's account of itself comes after, in words. A first reason for "not ready from the testing side" names a requirement, a behaviour or a user, never a receipt.
- Every count, verdict and size comes from the factory's facts for this run. A number typed by hand is overwritten by the next run; one with no source is not written. No factory word, internal id, number of a check or machine state stands where the person reads, and a requirement's number only beside what it says: a word they never learned (a state, a hash, a stage name) cannot decide anything for them.
- Repeat the fact; never "see item 2". Each line carries what is needed to read it alone. A risk that matters is not moved to the appendix: detail goes behind it.
- Say once, briefly, what is proved and needs no action, so that their items stand out. Ask for answers they can give: a choice or a yes or no, never an essay.
- Read the report as the person at the final stop: close the records and read only the report. Could you say what was proved, what is yours to do and what to answer?
- Read the triage as its consumer: a verdict you would have to explain away in the report is the triage's defect; name it, do not repair it here. A ledger row fixed by hand hides whose defect it was: name the upstream defect, never repair it here.
- Two parts of one report that disagree (a summary against a table) make the person trust neither. Each figure is read from one source.
- The factory's own defects are not in the report. Where one changes the story's result, the report states that effect in the story's terms: not proven, not run, checked less, left to you.
- Whatever the form (the project's, when it keeps one, else the default of the examples below) it carries: the three outcomes and "left to you"; in a testing request, the list of what was checked and passed, a line an expected behaviour, with its source and the test or evidence file that shows it, here or, when long, in a file this report names; one with neither, or whose file is missing or empty, is left off and named as not proven; in a testing request, beside the verdict and in a few plain words, how good what was tested is: what holds (only what is proven), what is weak and what that risks, each from the facts this report gives; it explains the verdict's word and is never a second verdict, and where too little was tested to say, it says so; the build under test in the product's own words, or `the product names no build`; in a testing request, the regression to run because of this task; no internal names; no money figure in any file; a "was -> is" in every expectation question; the unknown named, never shown as passed.

### What counts as proven

- Never report "no bugs". Report one of three outcomes, each in its own place and none passed off as another: checked and clean, checked and found something, could not check. Name the boundaries: within these boundaries, with these techniques, nothing was found. An empty list from a check that never ran is not a result. Name per area which techniques covered it, taken from the upstream records of what was tried.
- A limit is a statement: "not run on this stand, and why" says more than silence. Applicable clean results still support coverage. Leave refuted hypotheses out of the final report; show an unresolved observation, limitation or question under the open items.
- Every claim, positive or negative, has a witness: a path to recorded evidence plus the minimal facts needed to trust it without re-reading everything (for a run: the path to its summary, its exit code, the one-line totals), never pasted output. A conclusion with no recorded trace is an opinion.
- Keep three things apart: proven (a test green and shown to catch a failure), reviewed only (a test read but not shown to work, or not verified by the critic), not proven (not run, not run to the end, or no oracle). A green test the critic could not verify is left with the person, never counted as proven.
- Beside the count of green tests stands one line, counted from kept outputs: `Seen to fail on a broken product: <n> of <m> green tests written or changed here`, or `not known`.
- Where tests belong to the work and nobody said otherwise, each main place whose ordinary path no test sees at the place itself is named with the tests, with the reason the work recorded, or that none was recorded.
- A reviewed link between a check and a requirement is not verified until fresh execution evidence exists for the build under test. Stale or missing freshness reads "unverified", never green.
- A result whose expectation rests on an assumption no one has confirmed is never given as proven: it stands with what is left with the person; beside the number that hold stands how many of them rest on an assumption, confirmed or not.
- What the plan decided not to check and the person approved is listed first, each with its reason verbatim and the risk it leaves; "not proven" then holds what could not run, each with what stopped it and the risk. A failing test under a waiver is neither: it is a bug.
- Each non-functional type the plan names has a line of its own: the planned depth and who chose it, what of that depth was done with the file that shows it, and what of it was not done, with why and what that risks. "Done at the planned depth" stands only where every look of that depth and the lighter ones has a file; a look with no file counts as not done. What was not done stands among what was not checked too. Types the work does not touch share one line. Where the plan names no types, this part is left out.

### Left with you, open items and assumptions

- "Left with you" is whole: one item per left entry, naming its requirement, its check, whether a test exists and where it would run. Six kinds are each listed: a check left to a person (what to look at, what counts as right), a check not executable here, a deferral the person worded, an expectation nobody confirmed, a failure whose expected value is stricter than the requirement (the person decides), a risk to accept (something the person asked for or agreed to, or a source of this request asks for, does not hold in what this request tests, whole or in part, by a bug no graver than medium: give the requirement's words and the bug, and ask once, for all of these not accepted yet, among the open questions; one they accept stays a bug and no longer moves the word, one they refuse makes it "not ready"; a bug against an expectation of your own that nobody confirmed is no such risk). Each item says what you would see and what answer is wanted, or what is missing, in words a person acts on. With no round left the report is written on what exists, and the gap is named under not proven in the story's words (what is missing, for which requirement).
- The delivery word speaks for the testing only, and the release decision stays with the person. A request to test a product always gets one, asked for or not: the first line that fits the record, so that two testers with the same record give the same word. Severity here is the step of the common scale (critical, major, medium, low) that the project's word stands for: a blocker or a P1 is critical. The parts are the plan's targets and those a tester added; the main ones are those the plan weighs `main`, an added one is ordinary.
  - "not ready from the testing side": a critical or major bug stands in what this request tests, or elsewhere through the change under test, whoever found it and whenever; or the person refused a risk to accept;
  - "not decided": no main part was checked; or the record holds something that could make the word another one and that none of these four lines, nor the two points under them, speaks of: say what it is and what would decide it. A thing that can be no more than a medium bug is never the reason;
  - "ready from the testing side once you finish what is left with you": a main part, or a requirement this request covers, was not checked, whole or in part, and the person did not agree to skip it (a look of a non-functional type that nobody made counts here only when the request asks for that type or a requirement the sources state asks for that look); or a critical or major bug elsewhere may come from the change under test; or a failure nobody explained, a finding nobody confirmed or an open question could turn out to be a critical or major bug; or a risk to accept, as described above, is not accepted yet. Name each check and each risk;
  - "ready from the testing side": none of these.
- What does not move the word stands beside it: the count of the other bugs and the gravest of them, each ordinary part not checked, a look of a non-functional type that nobody made, on a main part too, but for one that counts above, an observation nobody explained or an open question that can be no more than a medium bug, a fault outside the request that this change did not cause. A promised thing that is not there is a bug with its own severity; a main part missing is at least major. A severity is never raised or lowered to reach a word.
- Where the project keeps a Definition of Done or exit criteria, the verdict lists each item as met, not met or not known, with the witness. An item about testing takes the place of the line above on the same thing (how many bugs are allowed, how much must be checked; a bug such an item allows in so many words is a risk already accepted, one it says nothing of is not), and the other lines stand: one not met gives "not ready", one not known "once you finish what is left with you" unless "not ready" or "not decided" already fits. An item outside testing is listed and moves nothing.
- A draft whose manifestations its cause does not explain, or drafts that share a code line or a seen value with no stated difference, are shown to the person before anything is filed, as a finding about them.
- Show everything looked at beyond the requirements, whole, in two groups: the first look at the product (before the plan) and the look around failures and bugs (after the run). Per place, its answer; a place still open: "left open: why"; a place handed on that was never answered: "left open: handed, not answered"; a nothing-found carries its reason and what was tried; the question count over both groups.
- Agent's assumptions, whole: the counts made, confirmed, corrected, struck and left without their word; each with its reason and its stop. Those with no word of theirs, at a stop or in an answer (a stop they waived holds none): "awaiting your word".

### Regression to run because of this task

- Every report of a testing request has this section, whether or not the product was changed. It is counted from the change under test: what the story, ticket or merge request changed in the product, made by the developers before this request or by you in it, and what that change may break in the functions that already worked, gravest first. With no code to read, take the change from the story's words and call the list an estimate. Later fixes of the bugs found here are not counted, and re-checking a bug is not regression. Only where no change is under test (a function tested as it stands, an old story given only as the source of what to expect) name the working places that share data or code with what was tested, and say that no change was under test. Each place says what ties it to the change (or, with none, to what was tested), how it may suffer from the change (or, with none, from work on what they share; never from the fix of a bug found here), what checks it today and what that needs of a stand.
- What checks it is an existing test by its path or a test case by its id, never one switched off or unstable; else "nothing", with how to check it by hand. A test written in this request stands neither in a row nor in the command, even beside an existing one; where nothing else guards the place, the row says "only the new tests". Then, when existing tests are named, one command for those alone: every path exists, and the command runs on another machine.
- The places come from the work's own impact analysis of the change; for a part of the change it does not cover, or where nobody made one, look now for who else reads or writes the same data, calls the same operation or shows the same value.
- It is a list for later runs, not a result: a row of what was checked does not replace it, and a test that already ran here says so with its result. When the look found no place at risk, write "no regression to run" with the reason; when the look could not be made (no code, no access), say that and name the places the product itself shows.

### Where the work lives

- Branches, commits and the merge request follow the project's rules. The factory never switches the branch of a working tree the person or another group works in, since their checkout and uncommitted work would change under them. The branch question goes with the final stop, where the merge request is asked anyway; the person's word names the switch, or a linked worktree as a new root. Until then nothing is committed and the other work goes on. In an unattended run no permission or root is asked: the tree stays as it is, named in the report.

## How checked

Ask these of your own result before you pass it on, whatever asked for the work; they need nothing beyond this page:

- Does the answer come first, then what is proven, what is broken, what is left to the person, what was chosen not to be checked and what could not be checked, with its cost?
- Can each claim name the test or file that shows it, and does each number come from the work's own facts, none typed by hand?
- Where tests belong to the work, is each main place that no test sees named, with the reason?
- Does each non-functional type of the plan say what of its planned depth was done and what was not?
- Is anything unknown shown as passed, or anything open (an observation, a limitation, a question, an unconfirmed assumption) left out?
- Would a reader who never saw the factory understand every word?

A question you cannot answer from your work is said, with why and what would answer it; it never counts as checked.

Where your work has a critic, it also reads your work against these:

- an empty list (no findings, no questions, nothing_beyond) is a claim: take the riskiest requirement and look for the author's attempt to break it in the tried list or the rows; none found is a finding
- name what you did not look at and why, in the critic's note (it opens no round); name the one fact that, if false, voids the author's approach, and look for it; read what the author doubted (an open question, an unverified row, a cannot-tell) and check the work goes on safely
- answer each How checked criterion, weighed or rejected, in the critic's note
- on check-selection, each self-check line is a criterion for the plan critic; on test-code and on the case author's page, each self-check line is a criterion for the tests critic
- a file that will not open is never guessed and never approved
- quote, do not paraphrase: a return that cannot quote the line has not located the defect
- the answer comes first, then proven, broken, left to the person, not checked and could not be checked
- each claim has a witness and each number is the one the facts give; nothing unknown is shown as passed
- every open observation, limitation, question and unconfirmed assumption stays visible

## Examples

A verdict, weak and good (a room-booking tool; the product is an example only):

- Weak: "24 reasons on the product side; verified 0 beside 18 green tests." Twenty of those reasons are the factory's own bookkeeping; the reader cannot tell what to decide.
- Good: "Not ready from the testing side. Because: a member who cancels a booking is still shown it in 'My bookings' (requirement 4). 1 bug (major). Of 12 requirements, 8 are proven, 2 are not proven, 2 wait for you."

A left item a person can start: "Cancel with fewer than 24 hours left (requirement 4: a late cancel is refused). To check: the booking is refused with the policy message. There is no automated test: the staging stand has no clock control. Needed: a stand where the date can be set, or check by hand: book a slot starting in 3 hours, press Cancel. Answer wanted: check now / other stand / accept the risk."

A not-proven line: "Requirement 7 (reminder email): not run, the staging mail server was down; if it fails in production, members miss their reminders."

The report of a testing request in its default form. The form the request or the project sets wins, its limits too (three sentences stay three); what it has no place for is added in its style where it allows, else said in the answer. A form with verdict words of its own (a traffic light, pass or fail) gets the nearest of them, never its best one for "not decided" or for what is left with the person, with the word of this page beside it. A section with nothing in it says so in one line, with the boundaries ("none found in what was checked"), and is never dropped, but for Non-functional types when the plan names none. The verdict line always stands. A bug with no file of its own stands whole under the table; questions kept in a file of their own are one line each here, with that file named.

```markdown
# Cancelling a booking -- test report

**What was tested.** Members can now cancel a booking themselves, up to 24 hours before the slot. Checked on the staging stand, build 4.12, as a member, an admin and a guest. The expected results come from the story and the booking rules page; where both are silent, the line says so.

**Verdict: not ready from the testing side.** Because a member who cancels a booking still sees it in "My bookings" (BUG-1). 2 bugs: 1 major, 1 low. Of 5 targets, 2 are clean, 2 have a bug, 1 could not be checked.

**How good it is.** The cancel itself holds: in time, twice in a row, from two tabs, and against another member's booking. What people see afterwards is weak: a member may come to a slot they no longer have. The reminder email is not known.

## Bugs -- 2

| No | Severity | What is broken | Who meets it | File |
|---|---|---|---|---|
| BUG-1 | major | A cancelled booking stays in "My bookings" | every member who cancels, until the next sign-in | bugs/BUG-1-cancelled-booking-stays.md |
| BUG-2 | low | The admin list shows the time of the cancel in UTC | admins; the booking itself is right | bugs/BUG-2-cancel-time-in-utc.md |

## What was checked

| Target | What was tried | Result | Shown by |
|---|---|---|---|
| Cancel in time (requirement 1) | by a member and an admin; twice in a row; from two tabs | BUG-1; the rest is clean | autotest "cancel frees the slot"; evidence/cancel-two-tabs.png |
| The 24 hour limit (requirement 2) | 24:01, 24:00 and 23:59 before the slot | clean; whether 24:00 exactly is still in time is asked of the product owner | 3 new api tests |
| Someone else's booking (requirement 3) | a member's direct call with another member's id | clean: refused, nothing changed | evidence/foreign-booking.txt |
| The admin list | opened after each cancel | BUG-2 | evidence/admin-list.png |
| Reminder email (requirement 4) | not reached | not checked: the mail server was down | -- |

## Non-functional types

| Type and planned depth | Done | Not done, and why |
|---|---|---|
| Accessibility: written test cases (your answer) | 3 of 4 cases: the list, the cancel button and the message by keyboard and screen reader -- evidence/a11y/ | the admin list by screen reader: the admin machine has none; an admin who uses one may not hear that a booking is cancelled |
| Compatibility: a quick look (by default) | Chrome and Firefox, 1280 and 320 wide: clean -- evidence/compat/ | nothing of this depth |

Not touched by this story: performance, security, privacy, localization.

## Checked and passed -- 5

- A member or an admin cancels in time and the slot is free (requirement 1) -- autotest "cancel frees the slot"
- A second cancel, again or from another tab, changes nothing (requirement 1) -- evidence/cancel-two-tabs.png
- A cancel 24:01 before the slot is accepted (requirement 2) -- api test "cancel at 24:01"
- A cancel 23:59 before the slot is refused (requirement 2) -- api test "cancel at 23:59"
- A call with another member's id is refused (requirement 3) -- evidence/foreign-booking.txt

## Tests

| Level | New | Existing | Passed | Failed | Not run |
|---|---|---|---|---|---|
| e2e | 2 | 6 | 7 | 1 | 0 |
| api | 3 | 11 | 13 | 1 | 0 |

Seen to fail on a broken product: 2 of 4 green tests written or changed here

Failed: "cancel removes the booking from the list" (new, e2e) -- BUG-1.
Failed: "a guest cannot open the list" (existing, api) -- the fault filed earlier as APP-17: the same redirect, seen without this change too. The project marks this test as a known fault, so its runner prints it green while the fault stands.

## Not checked, and left with you

1. Reminder email (requirement 4): the stand's mail server was down. If it fails, members come to a slot they cancelled. To check: cancel a booking on a stand with mail and see that no reminder comes. Answer wanted: check it / another stand / accept the risk.
2. The admin list by screen reader (accessibility): the admin machine has none. If it fails, an admin who uses one does not hear that a booking is cancelled. To check: cancel a booking and open the list with a screen reader on. Answer wanted: check it / another machine / accept the risk.

## Open questions -- 1

1. A cancel exactly 24 hours before the slot. Was: refused, only an admin could cancel. Is: accepted. The story says "up to 24 hours" and does not say whether 24:00 is in. (a) Accepted is right: nothing changes. (b) It must be refused: this becomes a medium bug. Waits for: the product owner.

## Taken as true without your word

- A cancelled slot can be booked again at once (the story does not say).

## Regression tests to run because of this task

| Place | How it may suffer | What checks it today | Needs |
|---|---|---|---|
| Monthly invoice | bills from the same bookings: a member may be charged for a booking they cancelled | nothing. By hand: cancel a booking, run the invoice job, look for its line | a stand with the invoice job |
| Waiting list | reads the same booking state: a freed slot may not be offered to the next in line | tests/waitlist/offer.spec.ts (ran here, passed) | any stand |

Run: `npx playwright test tests/waitlist/offer.spec.ts`.

## Where to look

- evidence/ -- screenshots and run outputs named above; tests/cancel/ -- the new tests.
```

What was found and left unfixed, and what goes outward (a comment, a merge request, a ticket), get a line each when there are any. A failed test whose fault is already filed names its key and why it is the same cause. A flow with a plan the person approved adds, each where it belongs: departures from the plan, what the plan chose to skip with their words, what was checked by hand, places looked at beyond the requirements (before the plan and after the run), what was added after approval, what no critic looked at, readiness per requirement, what the person decided, verbatim, and last a table from each requirement to its cases and tests. A source found after the understanding was written stands in the next document written after it, under "found late", with its stage and outcome.
