# Spec: the case author's craft page `test-case` (t-10150PKP, designer r2)

## Revision r3

Review forge/specs/reviews/20261212-page-specs-r2-review-a.md (t-10168PKP): 4 -> "; the field still shows 9" deleted from step 2; Sizes gives the measured 14,385 B -> d1 Examples, Sizes.

## Revision r2

Review forge/specs/reviews/20261212-test-case-page-review.md (c1-c9); rulings forge/specs/20261212-page-specs-lead-rulings.md (R1-R9).
- c1, R1, R5 -> d2 row `read_when` only, no `stages`, conditional dropped; N1 owns forge/mechanisms.json, cost re-measured by command; E: yaml row with its ids, `gone` `"stages"`, no count or cost pinned -> 1, d2, E
- c2, R9 -> update bullet: the new version reaches the project's store only when the person approves the hand-over -> d1, E
- c3 -> example: requirement 3 names the message; step 1 "the field shows 9"; step 3 one action -> d1 Examples
- c4, R4, R8 -> heading "Supplied cases, new cases and returns"; "each check you are given"; "when the cases are handed over"; "where the work keeps its results (on a flow, ...)"; free-path line in Edges and Variety -> d1, 1, E
- c5 -> "A supplied case is never reworded" -> d1, E
- c6 -> seven E keys added -> E
- c7 (a)-(e) -> test-design link on the value table; test-code link on the kept case; "as check-selection asks" dropped from the order line; checklist bullet reworded with its reason; branch example -> d1
- c8 -> K4, Readers, F5: pointer r1 pins no count; R1 orders the landing -> 1, Readers, Forks
- c9 -> size measured; reason on the supersede bullet; "by a person" -> d1, Sizes
- R2 -> no `actions` row owed (write-case, write-test, walk-by-hand exist); R3/R6 -> the real-data link pair on this page is test-data's: the clause "real personal data never appears, as the `stand` page says" stays verbatim for its OLD -> d1
- R7 -> no seam on this page; F1-F4, F6-F8 (a), F5 by R1 -> Forks marked ruled

Brief: plan forge/specs/20261211-stage-task-and-pages-plan.md (index row 10; owner word W-518PKP; L-416PKP); card A32 (part10, TC-1a; L6, L15, L16, L23, L24); recon forge/specs/recon/20261211-t-10140PKP-test-case-practice.md. Text in d1 is English ASCII, LF.

designer: this file (r2, for Lead acceptance)
manifest-skip: carry -- the dispatch says skipped (craft-page spec, no card carry)

## 1. Scope, nodes, invariants, variety

Goal: the case author (and the analyst reworking a case at `reds`, or any agent writing a case on a free path) has one page: what a case is, whose form it takes, how to write it so others can follow it, how to keep it current, and the self-check the tests critic judges it by; a rule homed elsewhere is linked.

Nodes (one PR, landing after the pointer spec's N1 and first of the page specs, R1; page and row in one commit):
- N1 page and row. owns: /home/user/Forge2-for-QAFactory/factory/craft/test-case.md (new), /home/user/Forge2-for-QAFactory/factory/data/craft-pages.yaml (one row inserted), /home/user/Forge2-for-QAFactory/forge/mechanisms.json (craft-pages `cost` re-measured, R5), /home/user/Forge2-for-QAFactory/forge/specs/20261125-forge2-light-factory-spec-part2b.md (one C2-1 map line, F7 (a)). Text: d1, d2, p1.
- N2 witness. owns: scratchpad/<task>-1/ only; runs `python3 -I /tmp/claude-0/s/677096537136/scratchpad/td-1/witness.py <root> forge/specs/20261211-test-case-page-spec.md` (unchanged; reads section E).
actions rows: none owed; C3-2 cells: none owed (`tests` and `reds` already name test-case).

DoD (N1): witness PASS over E; craft-pages.yaml parses as JSON, ids unique, the row before `test-code`; mechanisms.json's craft-pages `cost` numbers replaced by the output of `grep -c . factory/data/craft-pages.yaml`, `wc -c factory/data/craft-pages.yaml` and the JSON page count, in the form the pointer's landing left, commands and output in the report; no byte > 0x7F and no CR in a touched factory file; `wc -c` of the page and the yaml before/after; `git diff --stat` shows only N1's files. No existing page changes.

test: (strongest first) witness over E, all N1 files (N2) | expected from: this spec E; the statement map (A32 L6, L15, L16, L23, L24). The live run (plan phase 3 walk, C4-7) is outside this spec.

Invariants touched (factory/RULES.md, frame section 1) -> check:
- Every form of the factory is a default (RULES Universality) -> d1 form bullets; E `defaults under the index's common rule`, `an example, never a condition`.
- Every factory node answers project differs / free agent (RULES Universality) -> below.
- A path a role needs is given to it (RULES Contracts) -> C3-2 `tests` and `reds` sets name `test-case`; the row lands with the page; `read_when` d3.
- Producer and readers in one commit (RULES Continuity; Changing the factory) -> one PR; Readers.
- Expectation from a requirement, never from the code (RULES Continuity, P20) -> E `an expected result no source gives is never filled in`, `you write and never run`.
- Text read at every stage added tersely (RULES Writing factory code) -> read on action (W-515PKP); size reported.
- A practice never widens rights; a project artifact reaches its store only after the person approves (RULES Refusals and doors; R9) -> E `reaches the project's store only when the person approves the hand-over`, `you delete nothing`.
- A page never assumes a story record (P32, R8) -> E `where the work keeps its results`.
- One home per rule (BOOT provision 2) -> links; E global counts and link keys.
- No id or forge reference in a page (W-496PKP) -> E `absent_re`.
- Base: not measured -- no shell (the critic measured HEAD 0a5ce526, merge-base exit 0).

Checks added (owner, class): the row's three critic criteria (d2) -- judgment (tests critic G4, accepted by the Lead), judgment (P27); the self-check lines -- judgment (G4 criteria through the index `common` line, A34 L5); E keys -- data (the witness), presence and shape. Direction of error (advice to gate): toward a finding answered in a fix round or a return; no code reads the page. Adversarial inputs: a project form with no precondition field, the start in its first lines -> no finding; a scenario Then naming the read-back in domain words -> no finding (F1); "if the banner appears, close it" -> finding; an expected message text no source gives -> finding; a second case beside one covering the same behaviour -> finding; a supplied case reworded -> finding; a case for a check marked none -> finding; a case edited live in the project's tool before approval -> finding.

Variety walk (frame section 1):
- axis 6: held by key|role -- the case form road (her word -> the project's form found -> the page's default example, C3-5), the place (the project's, else where the work keeps its results), the store only after her approval (R9, C3-7) -> d1.
- axis 10: held by key|role -- a case takes the language of the project's cases; documents stay in the repository's language (`questions-to-person`, unchanged).
- axis 11: held by role -- one case per check by default; the project's grouping practice wins (A32 L24) -> d1 one purpose per case (F3).
- axis 12: functional craft, the owner's "now" list (W-518PKP).
- axis 13: held by role -- no onboarding: the author finds the project's case form itself; the onboarding page is absent and not named.
- free path (P32, R4): the same page through write-case, write-test, walk-by-hand; the record and the hand-over are whatever the path keeps.
- axes 1-5, 7-9: variety: none -- the case author runs nothing (no runner, stand, host, stop or source route is read); tools and examples are a start, never a condition.
- narrows: none.

project differs: the case's parts, order, names, title style, tool, file and place, grouping, language, shared steps and parameters -> the project's practice found, the person's word, else the page's default (d1, the index's common rule); retiring (archive or delete) -> the project's way, none found -> marked retired, the person decides when the cases are handed over (F2); examples -> a start; `case kept:` and `deviation:` words, the return parts -> n/a -- package-internal.
free agent: no -- a free agent writes cases in a form of its own and tends to put preconditions in step 1, fill an expected result from what the screen shows, and add a case beside an old one (survey P8, P21, P22; `estimate, not verified`); the page asks for the project's form first, a followability self-check the G4 critic reads in its launch, and update before add.

Edges (brief): a project with its own practice -> its form wins; no tool a practice names -> "an example, never a condition"; overlap with an existing page -> link; a page absent today (onboarding) -> named only here; a check at the exploratory level -> no case, linked; a check marked none -> no case; work with no case to write -> says so with the reason; a supplied case -> kept word for word, never reworded, its defect one question to its supplier; the analyst at `reds` -> the same page through write-case (red-analysis keeps its rework rules); a free path with no stage -> the same page through write-case, write-test, walk-by-hand; the record and the hand-over are whatever the path keeps (P32).

Contradictions noticed in the brief:
- K1 "L6, L15 are statements this page must carry": L6's first clause is homed on `check-selection`, L15's word form on `test-code`; the page links the first and states the case author's departure in case terms (S3).
- K2 "the case author writes cases and runs nothing": at `reds` the analyst also writes and reworks cases (C3-5, A26 STAGE 5); the page serves both through write-case.
- K3 C3-5 "an item it has no place for is added in its style" vs A32 L23 "a part the form does not keep owing nothing" -> F6.
- K4 read-when "line form from t-10139PKP": pointer r1 pins no count; R1 orders the landing -> F5.
- K5 upkeep "retire" vs writes only where the project grants (RULES Refusals and doors): the case author proposes, never deletes -> F2.

## Statement map (card lines naming the case author's page -> page line, by its E key)

| statement | page line (E key) |
|---|---|
| L6 field of a check disagreed | link `a field of a check you disagree with is kept` |
| L6 returns answered, also while the automator runs; part named | `also while the automator runs`, `case kept: <why>`, `(start, precondition, data, step, expected, requirement)` |
| L6 kept case; supplied case; no-source expected | `never returned again`, `goes to its supplier as one question`, `never a case defect` |
| L6 return limit, fix-round wait | n/a: automator side (`test-code`), C4-1 |
| L15 `deviation:` for a case | `deviation: <what> -- <why>`, `an obligation added or dropped` |
| L16 per obligation; returned and kept | `test-code` row, unchanged; d2 criterion 3 |
| L23 start, giver, reach, expected, Thens | `the start is a state`, `names its giver`, `each step is reachable`, `one action per step`, `each obligation's then is observed`, `not only linked` |
| L23 fewer parts; carry; no source; case defect | `still goes where the form lets it be said` (F6); deviation row; `never filled in`; `as the critic will` |
| L24 supplied first; one per check; none; form; supersede; never run; requirement found; direct entry | `first land each supplied case as given`, `one full case for each check`, `a check marked none gets none`, form bullets, `revise that case`, `you write and never run`, requirements link, `write the checks first` |
| A32 head: combined check; project differs: file | `one purpose per case` (F3); `each its own file where the work keeps its results` |
| A34 L5: self-check = G4 criteria | `as the critic will` |
| C3-5 cases: default form; a case by a person | Examples block 1; `check marked by a person is written for a person` |
| linked, not restated | manual-pass, check-selection, stand, test-design, test-code, requirements, exploration, deep-look (E link keys) |

## A. The page, its row, its read-when (node one)

### d1 factory/craft/test-case.md (whole file: the text between the four-backtick fences)

````
# Test case: a case anyone can follow, in the project's form, kept current

## Outcome

Every check marked automated, by hand or by a person has a case that someone who did not write it can follow and judge: a stated start, each precondition with its giver, steps that each lead on from the state the one before leaves, an expected result per step that a source gives, and every obligation of the check observed. Each case is in the project's case form and place, carries its check's obligations, requirement, level and mode or declares its departure, and updates the case that already covers its behaviour instead of adding one beside it. You write cases and run nothing: the automator builds tests and walks checks from them, so a gap you leave is a guess someone else makes.

## Craft

Forms named here (the parts of a case, their order and names, the title, the file and its place, how data, shared steps and retired cases are kept) are defaults under the index's common rule. A tool named here is an example, never a condition.

### What a case is and whose form it takes

- A case is a question put to the product, written so that someone else can ask it again and judge the answer. A case whose steps observe nothing, or whose expected result held before the change, can only pass and tells nothing.
- Before the first case, find how the project keeps cases (a test management tool, a cases folder, scenario files, a checklist, earlier cases) and write in it: its parts, order, field names, title style and language. Why: the project reads, runs and keeps its cases its own way; a second form splits its suite. A part the form does not keep is not added as a field; what the check needs (its start, its Thens) still goes where the form lets it be said.
- With no form found, use the default parts in the Examples, one case per check, each its own file where the work keeps its results (on a flow, the story's cases folder). Why: they are what someone else needs to repeat the case and judge it.
- Write concrete values wherever the check fixes them. Why: "enter a valid amount" leaves the automator to guess, and a guessed value checks something else.
- A check at the exploratory level gets no case: it is planned as the `check-selection` page says and walked as the `exploration` and `deep-look` pages say. A checklist the project keeps is its case form, followed as the `test-design` page says; each item is a question someone can check on its own. Why: an item that bundles two checks cannot fail alone.
- A case of a check marked by a person is written for a person: what to set up, do, look at and send back, in the words of the requirements, with no factory tool or record named. Why: the person runs it without the factory.

### The start and the preconditions

- The start is a state, never a step: the build, the account, the data and the screen, as the `manual-pass` page states the start of a walk. Why: "sign in as a member" as step 1 hides what must hold before anything is done, and setup reads as the behaviour under check.
- Each precondition names its giver, as the `check-selection` page says; what the case needs of the stand and its data, and who provides each, as the `stand` page says. Why: a precondition nobody gives is a case nobody can start.
- Each case runs alone from its own start, in any order: what another case would leave behind becomes this case's start, built by this case; an order that cannot be avoided is named in both cases. Why: a case that needs another first cannot be rerun alone, and its failure is blamed on the wrong case.

### Steps and expected results

- One action per step, each with its expected result, actions and observations in their own fields. Why: an action with no observation is never judged; several actions in one step hide which one failed; an observation written as an action ("click OK to check the total") hides what to see.
- Each step is reachable from the state the step before leaves: walk the steps in your head from the start, along the path the first look at the product walked, as the `check-selection` page says; a step you cannot ground is a question, never a guess. Why: a step that needs a screen, record or right the steps before did not give is a gap the automator fills by guessing.
- Keep steps short and do not branch: "if the dialog appears, close it" is two cases, or a start that fixes the state. Why: a branch makes two runs incomparable, and its untaken side is never checked.
- An expected result is an observation with its source, as the `check-selection` page says of a Then, including what is stored and left behind, read back through another channel. Each obligation's Then is observed by one of the steps, and each requirement the check links is observed by a Then, not only linked. Why: a link proves nothing ran; only an observation can fail.
- An expected result no source gives is never filled in: it stays the check's open question, said at its step. Why: an invented expectation turns a guess into a pass or a bug.
- Data stays out of the prose: the values go in the case's data, a table or parameters, and the steps name them; values are chosen as the `test-design` page says, one invalid value per attempt; real personal data never appears, as the `stand` page says. Why: a value spread through the steps has no single place to change.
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
- You write and never run: you do not walk the product to fill a case. Why: a case fitted to what the product did today can no longer find a defect.
- Answer every case returned to you, also while the automator runs. A return names the defective part (start, precondition, data, step, expected, requirement): revise the case, or keep it and write why in the words "case kept: <why>". A kept case is automated as written, as the `test-code` page says, and never returned again. A return about a supplied case goes to its supplier as one question, its words kept; an expected result no source gives is the check's open question, never a case defect. Why: the automator never guesses a missing step into a test, and every return gets an answer someone can judge.

### Keeping cases current

- Search the project's cases and the cases this work already holds for one that covers the check's behaviour, as the `check-selection` page searches tests first. One found: update it rather than add a second beside it, its id and title kept where they still hold, what changed said; the new version is written with your cases and reaches the project's store only when the person approves the hand-over. A supplied case is never reworded: a new case beside it names the supplied one and the departure. Why: two cases for one behaviour drift apart, and nobody can tell which is right.
- A check that supersedes one a live case names: revise that case; the earlier version stays as history, never as a second live case. Why: two live versions of one check drift, and the history shows what was checked before.
- Cases one branch apart with the same steps are one case with a table of values, as the `test-design` page says of a check. A near-duplicate in the project's store is named for the person with which to keep and why; you delete nothing. Why: copies multiply upkeep and blur which one is meant.
- A case whose behaviour the change removes or replaces is proposed for retirement, with the reason and the case that replaces it, in the project's way (archived or deleted, as its store does); with no practice found it is marked retired, never deleted, and the person decides when the cases are handed over. Why: a retired case left live is a ritual, and a deleted one loses what was once checked.
- Where the form keeps shared steps or shared preconditions, reuse them instead of copying, and name every case a change to a shared one touches. Why: copies drift, and a shared step changed unseen changes cases nobody reread.
- A case kept for regression must still be able to fail when its area breaks: it observes what a change there would break, not a walk through screens. Why: a case that can only pass loses its information while it keeps passing.

### Self-check before you finish

Ask each of these of your own cases, as the critic will:

- Could someone who did not write the case follow it from its start alone: the start stated (build, account, data, screen) and each precondition with its giver?
- Is each step reachable from the state the step before leaves, one action with its expected result, with no branch?
- Is each obligation's Then observed by a step, and each requirement the check links observed by a Then, not only linked?
- Does the case carry its check's obligations, requirement, level and mode, and is each departure declared?
- Is any expected result filled in that no source gives?
- Smells: a precondition written as a step; an action with no observation; an observation written as an action; several actions in one step; a value spread through the prose; a title that names no behaviour; two names for one thing or an unexplained term; a case that needs another to run first; a near copy of another case; a case that can only pass.

## How checked

Not generated yet: the rules your work is checked against will be listed here.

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
````

### d2 craft-pages.yaml row

Insert before the `test-code` row, in the neighbours' JSON form after the pointer's landing (`read_when` right after `"file"`, R1; no `stages`):

```
    {
      "id": "test-case",
      "file": "factory/craft/test-case.md",
      "read_when": [
        "write-case",
        "write-test",
        "walk-by-hand"
      ],
      "title": "Test case: a case anyone can follow, in the project's form, kept current",
      "statements": [],
      "critic_criteria": [
        "the project's case form, tool and place were looked for and followed; a second form beside the project's, or a part added as a field the form does not keep, is a finding",
        "a case that should have updated an existing one stands beside it, a supplied case was reworded, or a case was deleted or written to the project's store before the person approved: a finding",
        "a returned case is judged by the self-check over both sides' findings, the return and the revision or the kept-case reason; a return left unanswered is a finding"
      ],
      "seeded_set": null
    },
```
`statements: []` with map line p1 (F7 (a)); `seeded_set: null` as all rows (S2). The criteria hold only what the self-check lines (G4 criteria through `common`) do not.

### d3 Read-when actions (plan index rows; ids and line form: the pointer spec)

Row 10 "write a test case" (`write-case`: the case author, the analyst at `reds`, a free path); row 11 "write an automated test" (`write-test`: the automator judges whether a case can be followed before it automates or returns it; F4); row 12 "walk a check by hand" (`walk-by-hand`: from the check's case; F4). All three `actions` rows exist in the pointer's index; none owed (R2). The tests critic reads the page in its `tests` set (C3-2), unchanged.

## B. Old/new pairs on existing pages

None: allotted set none. Unchanged, answered (siblings axis 1): test-code (the automator's return and its words; L15 word form for tests) -- linked, unchanged; check-selection, stand, manual-pass, test-design, requirements -- linked, unchanged; red-analysis (rework as a new version, a supplied case never reworked) -- consistent with d1; regression (existing cases as coverage) -- unchanged. Incoming (R6): test-data's pair on this page (the real-data link) lands with test-data, after this page; its OLD clause stays verbatim here.

## D. Spec edit (node one, fork seven (a))

### Edit p1: part2b, the statement map of the index card

After the line `  - test-design (W-505PKP): no digest row; the techniques of `requirements`, `check-selection` and `deep-look` moved to one page` insert: ``  - test-case (A32 TC-1a, W-518PKP): no digest row; states A32 L23, L24 and the case side of L6 and L15 `` (two leading spaces).

## E. Acceptance keys (witness, node two)

`present`: lowercase substring of the lowercased file; `gone`: exact substring absent; `absent_re`: Python regex, no match; global counts: lines matching (case-insensitive) per factory/craft/*.md. Every touched factory file ASCII only, no CR. No page count, action count or cost is pinned (R5); mechanisms.json is checked by the DoD's commands.

```json
{
 "factory/craft/test-case.md": {
  "headings_in_order": [
   "# Test case: a case anyone can follow, in the project's form, kept current",
   "## Outcome",
   "## Craft",
   "## How checked",
   "## Examples"
  ],
  "present": [
   "not generated yet: the rules your work is checked against will be listed here.",
   "defaults under the index's common rule",
   "an example, never a condition",
   "what the check needs (its start, its thens) still goes where the form lets it be said",
   "each its own file where the work keeps its results",
   "check marked by a person is written for a person",
   "write concrete values wherever the check fixes them",
   "the start is a state, never a step",
   "each precondition names its giver",
   "each case runs alone from its own start, in any order",
   "each step is reachable from the state the step before leaves",
   "do not branch",
   "each obligation's then is observed by one of the steps",
   "observed by a then, not only linked",
   "an expected result no source gives is never filled in",
   "the end says what the case leaves",
   "let a then name the read-back it rests on",
   "the object, the behaviour and the condition",
   "one name for one thing",
   "one purpose per case",
   "### supplied cases, new cases and returns",
   "first land each supplied case as given",
   "one full case for each check you are given",
   "a check marked none gets none",
   "write the checks first",
   "an obligation added or dropped",
   "deviation: <what> -- <why>",
   "a field of a check you disagree with is kept",
   "you write and never run",
   "also while the automator runs",
   "(start, precondition, data, step, expected, requirement)",
   "never returned again",
   "goes to its supplier as one question",
   "never a case defect",
   "update it rather than add a second beside it",
   "reaches the project's store only when the person approves the hand-over",
   "a supplied case is never reworded",
   "revise that case",
   "two live versions of one check drift",
   "you delete nothing",
   "never deleted, and the person decides when the cases are handed over",
   "reuse them instead of copying",
   "must still be able to fail when its area breaks",
   "as the critic will",
   "could someone who did not write the case follow it from its start alone",
   "is any expected result filled in that no source gives?",
   "smells: a precondition written as a step",
   "the `manual-pass` page",
   "the `stand` page",
   "the `test-design` page",
   "the `test-code` page",
   "the `requirements` page",
   "the `exploration` and `deep-look` pages",
   "a larger booking is refused with a message naming the limit"
  ],
  "absent_re": [
   "[A-Z]+-[0-9]+",
   "forge/",
   "amend:",
   "[^\\x00-\\x7f]",
   "decides at delivery",
   "Your work at this stage"
  ]
 },
 "factory/data/craft-pages.yaml": {
  "present": [
   "\"id\": \"test-case\",\n      \"file\": \"factory/craft/test-case.md\",\n      \"read_when\": [\n        \"write-case\",\n        \"write-test\",\n        \"walk-by-hand\"\n      ],\n      \"title\": \"Test case: a case anyone can follow, in the project's form, kept current\",\n      \"statements\": [],",
   "\"seeded_set\": null\n    },\n    {\n      \"id\": \"test-code\""
  ],
  "gone": [
   "\"stages\""
  ]
 },
 "forge/specs/20261125-forge2-light-factory-spec-part2b.md": {
  "present": [
   "- test-case (a32 tc-1a, w-518pkp): no digest row"
  ]
 },
 "global_counts": {
  "one action per step": {"test-case.md": 1, "others": 0},
  "case kept:": {"test-case.md": 1, "others": 0},
  "the start is a state": {"test-case.md": 1, "others": 0},
  "proposed for retirement": {"test-case.md": 1, "others": 0}
 }
}
```

The H1 key pins the title equal to the row's; the second yaml key pins the row before `test-code`; a rule's reason is judged by the page critic (judgment).

## Readers (each file the spec creates or changes)

- factory/craft/test-case.md (new). Grep `test-case` -i over READER_ROOTS less RECORDS (glob `!forge/specs/**`): 0 hits in factory/, .claude/, measure/tools/, .github/, CLAUDE.md, AGENTS.md; non-record hits only forge/archive/ (23 files, historical) -> unchanged. Control, same shape (`check-selection`): factory/data/craft-pages.yaml 3 hits. Future readers: C3-2 `tests` and `reds` sets (they name `test-case`) -> satisfied; `context.py`, `pages_check.py` (unbuilt) -> page <-> row both ways, N1 lands both; the tests critic (G4); the pointer's write-case, write-test, walk-by-hand lines -> d3.
- factory/data/craft-pages.yaml (Lead's list: forge/mechanisms.json, forge/tests/test_carry.py): mechanisms.json pins the index's cost -> re-measured by command in N1 (R5); test_carry.py builds a fixture `pages: []` -> unchanged; carry.py reads presence (`CRAFT`) -> unchanged; pointer r1 pins no count; R1 orders the landing.
- forge/mechanisms.json (N1, R5): its readers (size_ratchet, the `size` job) read the row's fields, not the numbers -> unchanged.
- part2b (p1): the C2-1 map's builder (`pages_check.py`, unbuilt) -> gains the line; forge/refs.json names the file only -> unchanged.
- Blind spots (critic.md, Review form): transitive readers -> context.py -> launches (unbuilt); a built path -> `factory/craft/<id>.md` from the row (unbuilt; Grep `craft/`: no builder); a pinned VALUE -> page count: mechanisms.json only, re-measured (R5); a short stem -> none; prose out of scope -> forge/FACTORY.md says `factory/craft/` does not exist (similar line); stale base -> the critic measured it.

## Forks (ruled 2026-12-12; ruling list in the Revision block)

- F1 (tension a) a Then resting on stored state. (a) our rule holds; a scenario Then names the read-back in the domain's words [ruled]; (b) the Then names only what the user sees, the read-back hidden in step code; (c) the project's scenario practice decides, no rule here.
- F2 (tension b) retiring a case. (a) the project's way; none found -> marked retired, never deleted, the person decides at the hand-over; the case author deletes nothing [ruled]; (b) delete when no practice is found; (c) always archive.
- F3 (tension c) a combined case. (a) one case per check; several checks in one case only by the project's grouping, each outcome observable and each failure told apart [ruled]; (b) combine on a stable area by judgment; (c) one Then per case.
- F4 read-when. (a) rows 10, 11, 12 [ruled]; (b) row 10 only.
- F5 landing order with the pointer. Ruled by R1: the pointer lands first, this page first of the page specs; the row in the `read_when` form; pointer r1 pins no count; mechanisms.json re-measured here (R5). Options were (a) whichever lands second joins, (b) this page waits, (c) the pointer waits.
- F6 (K3) a part the project's form does not keep. (a) no field added; what the check needs goes where the form lets it be said [ruled]; (b) add the part in the form's style; (c) owe it nothing.
- F7 the C2-1 map line. (a) N1 inserts p1, `statements: []` [ruled]; (b) `statements: ["amend:A32"]`; (c) no map line.
- F8 an existing project case the change makes wrong. (a) update: a new version keeps its id and title, says what changed, reaches the store only after the person approves (R9) [ruled]; (b) a new case beside it, the stale one named.

## Small choices closed

- S1 the row before `test-code` (work order; index order sets path order in a pointer line).
- S2 `seeded_set: null` as every row.
- S3 the case author's departure stated in case terms with the record's words, as `test-code` states the automator's (L15, L24).
- S4 concrete values by default (A32 L23; survey P4); a project's abstract form is followed through the form bullet.
- S5 the H1 equals the title; no tool or record field named beyond links and record words; examples reuse `test-design`'s seat-booking form.
- S6 the self-check carries L23 and the smell list (Hauptmann, Soares); the row's criteria only what it does not.

## Sizes

r0 page 13,855 bytes, yaml 15,850 bytes after the row (the critic's build, review trail); r2 page 14,385 bytes (`wc -c` of the r2 scratch build, review forge/specs/reviews/20261212-page-specs-r2-review-a.md, spot-check 3); r3 deletes 25 bytes from Examples step 2. Read on action (rows 10-12), not at start.

## Reading trail

r0: the brief; recon t-10140PKP; the plan; model spec test-design; factory/RULES.md; craft-pages.yaml; factory/craft test-design, check-selection, manual-pass, test-code, regression; part10 A32; part3 C3-5; pointer r0 sections 1-2; td-1/witness.py; Greps: `case author|test-case|TC-1a|case_returns_max` (32 spec files), part3 `CASE AUTHOR`, part3b `case_returns_max`, part2b map lines, frame Variety walk, factory/craft `record\.py|deviation:` (control 3), red-analysis `case form`, stand and bug bullets, `test-case` over the repo less specs (28; factory 0; control 7), `15 pages|15 rows|"pages": 15` (3), `craft/` (3), mechanisms.json cost, test_carry.py, dispatch.py READER_ROOTS, critic.md blind spots, refs.py card-id form; global-count terms 0 hits (control 7). r2: the review whole; the rulings whole; pointer r1 Greps `no count pinned|write-case|read_when`, `cost` (its d1 form, K7, c4); test-data spec `test-case` (2 lines). Not run: `wc -c`, git base (no shell).

similar: stand.md and check-selection.md both carry "a precondition names its giver" (zones of t-10146PKP and t-10148PKP); forge/FACTORY.md says `factory/craft/` does not exist (Lead's zone); red-analysis's case line could link `test-case` (sections spec).
friction: no shell -- sizes are Grep chunk counts; the token cap was reached mid-revision.
