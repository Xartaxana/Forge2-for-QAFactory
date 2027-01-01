# Test case: a case anyone can follow, in the project's form, kept current

## Outcome

Every check marked automated, by hand or by a person has a case that someone who did not write it can follow and judge: a stated start, each precondition with its giver, steps that each lead on from the state the one before leaves, an expected result per step that a source gives, and every obligation of the check observed. Each case is in the project's case form and place, carries its check's obligations, requirement, level and mode or declares its departure, and updates the case that already covers its behaviour instead of adding one beside it. While you write the cases you run nothing: tests are built and checks are walked from them afterwards, so a gap you leave is filled by a guess.

## Craft

Forms named here (the parts of a case, their order and names, the title, the file and its place, how data, shared steps and retired cases are kept) are defaults under the index's common rule. A tool named here is an example, never a condition.

### What a case is and whose form it takes

- A case is a question put to the product, written so that someone else can ask it again and judge the answer. A case whose steps observe nothing, or whose expected result held before the change, can only pass and tells nothing.
- Before the first case, find how the project keeps cases (a test management tool, a cases folder, scenario files, a checklist, earlier cases) and write in it: its parts, order, field names and title style. Why: the project reads, runs and keeps its cases its own way; a second form splits its suite. A part the form does not keep is not added as a field; what the check needs (its start, its Thens) still goes where the form lets it be said.
- With no form found, use the default parts in the Examples, one case per check, each its own file where the work keeps its results; in a story, all in the file or the folder its plan names. Why: they are what someone else needs to repeat the case and judge it.
- Write concrete values wherever the check fixes them. Why: "enter a valid amount" leaves whoever builds the test or walks the check to guess, and a guessed value checks something else.
- A check at the exploratory level gets no case: it is planned as the `check-selection` page says and walked as the `exploration` and `deep-look` pages say. A checklist the project keeps is its case form, followed as the `test-design` page says; each item is a question someone can check on its own. Why: an item that bundles two checks cannot fail alone.
- A case of a check marked by a person is written for a person: what to set up, do, look at and send back, in the words of the requirements, with no factory tool or record named. Why: the person runs it without the factory.

### The start and the preconditions

- The start is a state, never a step: the build, the account, the data and the screen, the screen where its person's way to the checked screen begins, as the `manual-pass` page states the start of a walk. Why: "sign in as a member" as step 1 hides what must hold before anything is done, and setup reads as the behaviour under check.
- Each precondition names its giver, as the `check-selection` page says; what the case needs of the stand and its data, and who provides each, as the `stand` page says. Why: a precondition nobody gives is a case nobody can start.
- Each case runs alone from its own start, in any order: what another case would leave behind becomes this case's start, built by this case; an order that cannot be avoided is named in both cases. Why: a case that needs another first cannot be rerun alone, and its failure is blamed on the wrong case.

### Steps and expected results

- One action per step, each with its expected result, actions and observations in their own fields. Why: an action with no observation is never judged; several actions in one step hide which one failed; an observation written as an action ("click OK to check the total") hides what to see.
- Each step is reachable from the state the step before leaves: walk the steps in your head from the start, along the path the first look at the product walked, as the `check-selection` page says; a step you cannot ground is a question, never a guess. Why: a step that needs a screen, record or right the steps before did not give is a gap that gets filled by guessing.
- Keep steps short and do not branch: "if the dialog appears, close it" is two cases, or a start that fixes the state. Why: a branch makes two runs incomparable, and its untaken side is never checked.
- An expected result is an observation with its source, as the `check-selection` page says of a Then, including what is stored and left behind, read back through another channel. Each obligation's Then is observed by one of the steps, and each requirement the check links is observed by a Then, not only linked. Why: a link proves nothing ran; only an observation can fail.
- An expected result no source gives is never filled in: it stays the check's open question, said at its step. Why: an invented expectation turns a guess into a pass or a bug.
- Data stays out of the prose: the values go in the case's data, a table or parameters, and the steps name them; values are chosen as the `test-design` page says, one invalid value per attempt; real personal data never appears, as the `test-data` page says. Why: a value spread through the steps has no single place to change.
- The end says what the case leaves (records, files, scheduled jobs, a changed setting) and how it is cleaned up, the stand's way. Why: what a case leaves changes the start of the next one.
- In a scenario form, Given is the start state, When the behaviour and Then the observation, in the product's terms, not clicks, with a short shared background; let a Then name the read-back it rests on in the domain's words ("the event still has 20 free seats"). Why: a scenario of clicks breaks on every screen change, and a Then that reads only the screen misses what was stored.

### Title, words and size

- The title says the object, the behaviour and the condition: "Booking of 9 seats is refused", not "Seats check". Why: the reader picks the case from a list unopened, and near-duplicates show at once.
- Use the requirements' and the product's words, one name for one thing throughout, and explain an abbreviation or in-house term at first use. Why: a second name reads as a second thing, and an unexplained term makes the case its author's alone.
- One purpose per case: a case expands one check, and that check's Thens share it; it covers several checks only where the project groups its cases that way, each outcome observable and each failure told apart. Why: a case with two purposes fails for either, and its runs cannot be compared.

### Supplied cases, new cases and returns

- First land each supplied case as given: its supplier, its original id and its words, kept word for word. Then write one full case for each check you are given marked automated, by hand or by a person that no live case covers; a check marked none gets none, and work with no case to write says so with the reason. Why: a supplied case is its supplier's text, and which cases exist must be on record before new ones are added.
- Asked for cases with no checks yet, write the checks first, as the `check-selection` page says. Why: a case expands a check; without one nothing says what it must prove.
- A case carries its check's obligations, requirement, level and mode. A case that must depart from them (an obligation added or dropped, a requirement relinked, a level or mode changed) says so where the work keeps its results (on a flow, the story record), in the words "deviation: <what> -- <why>", with no stop and no question. Why: the case is judged against its check, and an undeclared departure reads as a defect.
- A field of a check you disagree with is kept and the disagreement said, as the `check-selection` page says; a requirement you find that the requirements lack is added as the `requirements` page adds what is found later, never only written into a case. Why: a check or a requirement never changes silently inside a case.
- Writing a case is not running it: you do not walk the product to fill a case. Why: a case fitted to what the product did today can no longer find a defect.
- Answer every case returned to you, also while its test is being built or run. A return names the defective part (start, precondition, data, step, expected, requirement): revise the case, or keep it and write why in the words "case kept: <why>". A kept case is automated as written, as the `test-code` page says, and never returned again. A return about a supplied case goes to its supplier as one question, its words kept; an expected result no source gives is the check's open question, never a case defect. Why: a missing step is never guessed into a test, and every return gets an answer someone can judge.

### Keeping cases current

- Search the project's cases and the cases this work already holds for one that covers the check's behaviour, as the `check-selection` page searches tests first. One found: update it rather than add a second beside it, its id and title kept where they still hold, what changed said; the new version is written with your cases and reaches the project's store only when the person approves the hand-over. A supplied case is never reworded: a new case beside it names the supplied one and the departure. Why: two cases for one behaviour drift apart, and nobody can tell which is right.
- A check that supersedes one a live case names: revise that case; the earlier version stays as history, never as a second live case. Why: two live versions of one check drift, and the history shows what was checked before.
- Cases one branch apart with the same steps are one case with a table of values, as the `test-design` page says of a check. A near-duplicate in the project's store is named for the person with which to keep and why; you delete nothing. Why: copies multiply upkeep and blur which one is meant.
- A case whose behaviour the change removes or replaces is proposed for retirement, with the reason and the case that replaces it, in the project's way (archived or deleted, as its store does); with no practice found it is marked retired, never deleted, and the person decides when the cases are handed over. Why: a retired case left live is a ritual, and a deleted one loses what was once checked.
- Where the form keeps shared steps or shared preconditions, reuse them instead of copying, and name every case a change to a shared one touches. Why: copies drift, and a shared step changed unseen changes cases nobody reread.
- A case kept for regression must still be able to fail when its area breaks: it observes what a change there would break, not a walk through screens. Why: a case that can only pass loses its information while it keeps passing.

### Self-check before you finish

Ask each of these of your own cases, as whoever judges the cases will:

- Could someone who did not write the case follow it from its start alone: the start stated (build, account, data, screen) and each precondition with its giver?
- Is each step reachable from the state the step before leaves, one action with its expected result, with no branch?
- Is each obligation's Then observed by a step, and each requirement the check links observed by a Then, not only linked?
- Does the case carry its check's obligations, requirement, level and mode, and is each departure declared?
- Is any expected result filled in that no source gives?
- Smells: a precondition written as a step; an action with no observation; an observation written as an action; several actions in one step; a value spread through the prose; a title that names no behaviour; two names for one thing or an unexplained term; a case that needs another to run first; a near copy of another case; a case that can only pass.

## How checked

Ask these of your own result before you pass it on, whatever asked for the work; they need nothing beyond this page:

- Ask each question under Self-check before you finish, above.
- Read each case as someone who has only the case: every guess you would have to make is a gap to close or a question to ask.

A question you cannot answer from your work is said, with why and what would answer it; it never counts as checked.

Where your work has a critic, it also reads your work against these:

- an empty list (no findings, no questions, nothing_beyond) is a claim: take the riskiest requirement and look for the author's attempt to break it in the tried list or the rows; none found is a finding
- name what you did not look at and why, in the critic's note (the note alone sends nothing back); name the one fact that, if false, voids the author's approach, and look for it; read what the author doubted (an open question, an unverified row, a cannot-tell) and check the work goes on safely
- answer each How checked criterion, weighed or rejected, in the critic's note
- on check-selection, each self-check line is a criterion for whoever judges the plan; on test-code and on the case author's page, each self-check line is a criterion for the critic
- a file that will not open is never guessed and never approved
- quote, do not paraphrase: a return that cannot quote the line has not located the defect
- the project's case form, tool and place were looked for and followed; a second form beside the project's, or a part added as a field the form does not keep, is a finding
- a case that should have updated an existing one stands beside it, a supplied case was reworded, or a case was deleted or written to the project's store before the person approved: a finding
- a returned case is judged by the self-check over both sides' findings, the return and the revision or the kept-case reason; a return left unanswered is a finding

## Examples

A made-up seat-booking form: 1 to 8 seats per booking. The examples are a start, never a list; the project's own case form wins.

A case in the default form:

```
Title: Booking of 9 seats is refused and no seat is held
Check: the seat limit check. Requirement 3: "A booking holds 1 to 8 seats; a larger booking is refused with a message naming the limit." Level: interface. Mode: by hand.
Start: the build under test on the test stand; signed in as a generated member account with no bookings; the event "Spring concert" with 20 free seats; its booking form open.
Preconditions: the event -- given by the case itself, created through the API before step 1; the member account -- given by the stand's account.
Data: seats = 9 (just above the upper edge 8).
1. Enter the seats value. Expected: the field shows 9.
2. Press Book. Expected: the booking is refused with a message that names the limit of 8 (requirement 3).
3. Open My bookings. Expected: no booking for "Spring concert".
4. Open the event page. Expected: 20 free seats.
End: nothing booked; delete the event the case created.
```

The same case where the project writes scenarios:

```
Scenario: Booking of 9 seats is refused and no seat is held
  Given a member is signed in and an event has 20 free seats
  When the member books 9 seats
  Then the booking is refused with the limit of 8 named
  And the event still has 20 free seats
```

Weak and good:

- Misplaced precondition. Weak: "1. Sign in as a member and create an event with 20 seats." Good: that state in the start, each part with its giver.
- Several actions, one observation. Weak: "2. Enter 9 seats, press Book and open My bookings. Expected: error." Which action failed, and what error? Good: steps 1 to 3 above.
- Branch. Weak: "If a cookie banner appears, close it, then press Book." Good: the start says it was accepted; one that still shows is an obstacle the walker clears, as the `stand` page says.
- Invented expected result. Weak: "Expected: the message 'Max 8 seats'", when no source gives the words. Good: "a message that names the limit of 8", as requirement 3 says, the exact words a question.
- Upkeep. A change raises the limit to 10. Weak: a new case "Booking of 11 seats is refused" beside the old one, which now fails on a correct product. Good: the old case revised (title, data and expected result changed to 11, what changed said), the earlier version kept as history.
