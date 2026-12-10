# Bug: write one; verify a filed bug's fix

## Outcome

A bug a stranger can replay: it names the requirement it breaks, the damage to a person, the steps from a stated start, the evidence and the failing test (or why there is none), where it came from, and what was searched and looked at around it. It is written in the project's bug form and place when the project keeps one, else in the default form under the story folder. It stays a draft until a person decides; nothing goes outward without her permission; the application is never changed.

When you verify a filed bug's fix, the outcome is one of four words, each with the runs and evidence behind it: confirmed, same bug, another defect, not yet possible.

## Craft

### Form and place

- Write the bug in the project's bug template and place when it keeps one: the person's word first, then the practice you find in the project, then the default form in the Examples. A template with no place for severity, impact or the red test is written in its own style where it allows, never refused. A practice that contradicts testing logic is asked about with the reason, never refused and never adopted silently. (refs:A32, amend:A35)
- The default place is under the story folder. A folder you found under a product root is the default place until the person says yes. (refs:A32, amend:A35)
- Whatever the form, the bug carries: steps, the expectation and its source, the fact, the evidence and the repro; its origin; its manifestations, links, the duplicate search and the look around; the requirement or check it breaks; severity and impact; the red test or why there is none. (refs:A32, amend:A35)
- The local file is the bug. A bug that goes to a tracker is a proposal that waits for the person's permission; you never write to a tracker yourself, and a comparison run writes it only to a Markdown file or the chat. (refs:A32)
- The factory never changes the application, for any reason, however small or obvious the fix. A found defect is a bug report and a question, never a patch. (refs:A32)

### What makes it a bug

- A bug is a draft until someone reproduces it, and the person decides before anything is filed. Say who has seen it: nobody outside this run; the factory's own rerun on fresh data (a tool's record, never your claim); the person; or a second run on another stand. The same stand twice is not a second reading. (slices:A17)
- A bug needs an oracle: the requirement it breaks, quoted in its own words. With no requirement it is an observation or a question, not a bug. The expected result never comes from the code. (slices:A17, refs:A32)
- A bug found by reading code names the requirement and the code place: path, line and the quoted text. A contradicting code place with no requirement behind it is a suspicion. (slices:A17, amend:A33)
- Impact is the damage to a person: who loses what (data, money, access, a blocked flow, a worse experience). A damage you can only phrase with "may" is an observation or a risk, not a bug. (slices:A17, amend:A35)
- Severity is your call, with the reason. Use the project's scale when it keeps one; else the default words in the Examples. A word outside them is kept as the project wrote it. It is never a reason to refuse the bug. (slices:A17, amend:A35)
- A breach with no test: a suspicion stays a question or an observation. It becomes a bug only when you hold the requirement id, evidence taken by a tool or a quote read from the product's source, and repro steps or "not repeatable: <why>"; and the bug says why no test can show it. If the proof rests only on your word, the person sees it as "by the agent's word, no proof". (slices:A17, amend:A28)

### Steps and evidence

- Steps are what a person does in the product, never the test's assertion line. Start from a stated state and say what must exist before step 1; a reproduction that works only on your leftovers fails for the developer. (slices:A17, amend:A35)
- Keep the fewest steps that still show it: remove steps one at a time until the bug disappears. (slices:A17, amend:A35)
- Read the actual result through a channel other than the one that acted, and quote it. Quote the requirement and the observed value; do not paraphrase. (slices:A17, amend:A35)
- Say how many times it reproduced. A failure seen once in a dirty state may be the stand. (slices:A17, amend:A35)
- The failing test goes with the bug: its path and the one command that shows it red, or `no red test: <why>`. (slices:A17)
- A real person's data in a quoted value is masked: evidence outlives the run. (slices:A17, amend:A35)
- Read the bug as the developer would: could someone who was not here reproduce it from your words alone? Where you can, walk your own steps once more. (slices:A17, amend:A35)

### Origin

- State where the bug came from, in one of four ways: introduced by this change; was there before; already registered; cannot be established. Whether the current requirement is violated and when the defect first appeared are different questions, so a red that proves the first does not answer the second. (W-174)
- "Was there before" and "introduced by this change" each rest on a named run or record, for example the same check on a build before the change. With none, say "cannot be established" and what you tried. (W-174)

### Manifestations, links, duplicates, look around

- A bug with several manifestations lists each with its own input, steps from its own start and its own test. Which reds make one bug is decided on the red-analysis page. A suspected shared cause is a link to the other bug with why, never a merge. (slices:A17, amend:A35)
- The bug names the duplicate search: where you searched (this story's bugs, the project's tracker), what you asked (area and symptom), and what you found. A possible duplicate is named with why and the person decides. The route is the project's practice and your own tools; when the tracker cannot be reached, write `duplicates: not searched: <why>`, never imply it was done. (slices:A17, amend:A35)
- The bug records the look around: what you tried near it, or why none was possible. (slices:A17, amend:A26)

### Verify a filed bug's fix

- The filed ticket's text is the state before the fix. The expectation comes from the requirement source, not from the ticket's own expected result. (card C2-5)
- Same bug: the red cites the ticket and no draft is written. The report gives the steps that reproduced it (its check's case), the run and the evidence ids, and proposes keeping the ticket open or reopening it. Changing the ticket is an outward write and waits for the person's permission. (amend:A26)
- Confirmed: the original failure is established and the same check is green on the build that carries the fix. The report gives both runs with their evidence ids, and the checks of the behaviour the fix touched with their results. It proposes closing the ticket; the close waits for the person's permission. (W-28)
- A failure in behaviour the fix touched is named in that proposal and drafted as its own bug (another defect); it is never hidden behind "confirmed". (card C2-5)
- A green on a build you cannot identify, or with the original failure unestablished (no supplied evidence of it, no red on an older build), is "not yet possible". Ask for the build when its identity matters. (card C2-5)

## How checked

Generated by pages_check.py --write-how-checked (C2-1); not generated yet.

## Examples

A runner, tracker or language named here is an example, never a condition.

Default form (used when the project keeps none), one bug of the room-booking form:

```
Title: Booking with 0 guests is saved
Requirement: R-4 "the guests field takes 1 to 12"
Severity: major   Impact: a hall is held for nobody; the next customer is told it is taken
Origin: was there before (same result on the build before this change; run r-7)
Start: signed in as a customer, hall "North" free on the chosen date
Steps: 1. open Book a hall. 2. enter 0 in Guests. 3. press Book.
Expected: an error that the field takes 1 to 12 (R-4).
Fact: the booking is saved; "My bookings" lists it with 0 guests (read back through the list).
Evidence: evidence/e-12 (request and response), evidence/e-13 (the list). Reproduced 3 of 3.
Manifestations: Guests = 0 (test_guests_zero); Guests = -1 (test_guests_negative); Guests = abc (test_guests_text)
Red test: tests/test_booking.py::test_guests_zero -- pytest tests/test_booking.py::test_guests_zero
Links: none. Duplicates: this story's bugs, none; tracker searched "guests" + "booking", 4 results, none the same cause.
Look around: the date field accepts a past date (a different cause, bug B-2); the "children" field was tried and refuses 0.
Person's answer: q-9
```

Default severity words, used when the project keeps no scale: blocker -- data or money lost; critical -- access lost; major -- a flow blocked; minor -- degraded or cosmetic. With no severity at all write `severity: not set`; with no impact write `Impact: not stated`. A test that cannot be written: `no red test: <why>`; with no reason given, `no red test: no reason given`.

Steps, weak and good:

- Weak: "Guests validation is broken; test fails." No start, no requirement, and no steps a person could follow.
- Good: the Steps, Expected and Fact lines above.

Damage, weak and good:

- Weak: "may confuse users".
- Good: "a customer who types 0 holds a hall for nobody; the next customer is told it is taken".

Verifying a fix:

- Ticket T-31 "guests = 0 accepted" is reported fixed in build 1.4.2. The original failure was established earlier (run r-7 red on build 1.4.1, evidence e-12). The same check is green on 1.4.2 (run r-19, evidence e-31); the three checks of the guests field the fix touched are green too. Verdict: confirmed; proposal: close T-31, waiting for the person's permission.
- Same report, but the date check is red on 1.4.2: confirmed for T-31, and the date failure is named in the proposal as its own bug (another defect).
- No build number can be read from the stand, and no red on an older build exists: not yet possible; ask for the build.

## Seeded tasks

seeded_set: none yet -- C2-6 not built
