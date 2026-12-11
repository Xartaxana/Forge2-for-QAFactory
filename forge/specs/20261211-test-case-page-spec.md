# Spec: the case author's craft page `test-case` (t-10150PKP, designer draft r0)

Brief: plan forge/specs/20261211-stage-task-and-pages-plan.md (index row 10; "now" list, owner word W-518PKP; work-list L-416PKP); card A32 (part10, TC-1a; L6, L15, L16, L23, L24); recon forge/specs/recon/20261211-t-10140PKP-test-case-practice.md. Model of form: forge/specs/20261211-test-design-page-spec.md. Text in A is English ASCII, LF.

designer: this file (draft for Lead acceptance)
manifest-skip: carry -- the dispatch says skipped (designer draft of a craft-page spec, no card carry)

## 1. Scope, nodes, invariants, variety

Goal: the case author (and the analyst who adds or reworks a case at `reds`) has one page that says what a case is, whose form it takes, how it is written so someone else can follow it, how it is kept current, and the self-check the tests critic judges it by. The page links every rule that already has a home and restates none.

Nodes (disjoint owns; one PR; page and row in one commit: pages_check reads page <-> row both ways, C2-1):
- N1 page and row. owns: /home/user/Forge2-for-QAFactory/factory/craft/test-case.md (new), /home/user/Forge2-for-QAFactory/factory/data/craft-pages.yaml (one row inserted), /home/user/Forge2-for-QAFactory/forge/specs/20261125-forge2-light-factory-spec-part2b.md (one C2-1 map line, F7 (a)). Text: A1, A2, D1.
- N2 witness (the page critic). owns: scratchpad/<task>-1/ only; runs `python3 -I /tmp/claude-0/s/677096537136/scratchpad/td-1/witness.py <root> forge/specs/20261211-test-case-page-spec.md` (unchanged witness of the test-design spec; it reads section E).

DoD (N1): witness PASS over E; craft-pages.yaml parses as JSON, ids unique, the row before `test-code`; no byte > 0x7F and no CR in a touched factory file; `wc -c factory/craft/test-case.md factory/data/craft-pages.yaml` before/after in the report; `git diff --stat` shows only N1's files. No existing page changes (allotted set: none).

test: (strongest first) witness over E, all N1 files (N2) | expected from: this spec E; the statement table below (A32 L6, L15, L16, L23, L24). The live role run (plan phase 3 walk, C4-7) is outside this spec.

Invariants touched (factory/RULES.md, frame section 1) -> check:
- Every form of the factory is a default (RULES Universality) -> A1 "defaults under the index's common rule", the form bullets; E keys `defaults under the index's common rule`, `an example, never a condition`.
- Every factory node answers project differs / free agent (RULES Universality) -> below.
- A path a role needs is given to it (RULES Contracts) -> C3-2 `tests` and `reds` sets already name `test-case` (part3, read); the row lands with the page; read-when A3.
- Producer and readers in one commit (RULES Continuity; Changing the factory) -> one PR; Readers.
- Expectation from a requirement, never from the code (RULES Continuity, P20) -> E `an expected result no source gives is never filled in`, `you write and never run`.
- Text read at every stage added tersely (RULES Writing factory code) -> read on action, not at start (W-515PKP); size reported.
- A practice never widens rights; writes only where the project grants (RULES Refusals and doors) -> E `you delete nothing`, `never deleted, and the person decides` (F2).
- One home per rule (BOOT provision 2) -> every rule with a home is a link; E global counts and link keys.
- No id or forge reference in a page (W-496PKP) -> E `absent_re`.
- Base: not measured -- no shell (`git merge-base --is-ancestor origin/main HEAD`, the Lead runs it).

Checks added (owner, class): the row's three critic criteria (A2) -- judgment (tests critic G4, accepted by the Lead), judgment (P27); the page's self-check lines -- judgment (G4 criteria by the index `common` line already shipped, A34 L5), judgment; E keys -- data (the witness), presence and shape. Direction of error (a new page whose self-check becomes G4 criteria: advice to gate): toward a finding answered in a fix round or a return; no code reads the page; a wrong criterion costs a round, never a block. Adversarial inputs: a project form with no precondition field and the start in its first lines -> no finding; a scenario Then naming the read-back in domain words -> no finding (F1); "if the banner appears, close it" -> finding; an expected message text no source gives -> finding; a second case beside one covering the same behaviour -> finding; a supplied case reworded -> finding; a case for a check marked none -> finding.

Variety walk (frame section 1):
- axis 6: held by key|role -- the case form road (her word -> the project's form found -> the page's default example, C3-5), the place (the project's, else the story's cases folder), destination at delivery (C3-7) -> A1 form bullets and Examples.
- axis 10: held by key|role -- a case is written in the language the project's cases take (the form taken); documents stay in the repository's language (`questions-to-person`, unchanged).
- axis 11: held by role -- one case per check by default; the project's grouping practice wins (A32 L24) -> A1 "One purpose per case" (F3).
- axis 12: functional craft by the owner's "now" list (W-518PKP).
- axis 13: held by role -- the first story without onboarding: the case author finds the project's case form itself at its stage; the onboarding page is absent today and is not named on this page.
- axes 1-5, 7-9: variety: none -- the case author runs nothing (no runner, stand, host, stop or source route is read); a surface's own actions are written in the case by the author's judgment; tools and examples are marked a start, never a condition.
- narrows: none.

project differs: the case's parts, their order and names, title style, tool, file and place, grouping, language, shared steps and parameters -> the project's practice found by the performer, the person's word, else the page's default (A1, the index's common rule); retiring a case (archive or delete) -> the project's way, none found -> marked retired and the person decides at delivery (F2); the examples -> a start, never a list; `case kept:` and `deviation:` words, the return parts -> n/a -- package-internal.
free agent: no -- a free agent writes cases in a form of its own and tends to put preconditions in step 1, fill an expected result from what the screen shows, and add a new case beside an old one (survey P8, P21, P22; `estimate, not verified` until the plan's phase 3 walk); the page asks for the project's form first, a followability self-check the G4 critic reads in the launch it already has, and update before add.

Edges (brief): a project with its own practice -> its form wins (A1 form bullets); a project without the tools a practice names -> "an example, never a condition"; overlap with an existing page -> link (table "Linked, not restated"); a page absent today (onboarding) -> named only here, as absent; a check at the exploratory level -> no case, linked to check-selection, exploration, deep-look; a check marked none -> no case; a group with no case to write -> says so with the reason; a supplied case -> kept word for word, its defect or staleness one question to its supplier; the analyst at `reds` -> the same page through the write-case action (red-analysis keeps its own rework rules, unchanged).

Contradictions noticed in the brief:
- K1 "L6, L15 are statements this page must carry": L6's first clause (a field of a check you disagree with) is homed on `check-selection` and L15's word form on `test-code`; the page links the first and states the case author's own departure in case terms (S3).
- K2 "the case author writes cases and runs nothing": at `reds` the analyst also writes and reworks cases (C3-5 Who writes, A26 STAGE 5; red-analysis); the page serves both through the write-case action; red-analysis keeps its rework rules.
- K3 C3-5 "an item it has no place for is added in its style" vs A32 L23 and its project-differs line "a part the form does not keep owing nothing" -> F6.
- K4 read-when "line form from t-10139PKP (in flight)": that draft pins the index at 15 pages (its E `"pages": 15`, K7 "15 pages, 20 actions") and lists test-case as absent -> F5.
- K5 upkeep "retire" vs writes only where the project grants (RULES Refusals and doors) and cases landing outward only at delivery (C3-7): the case author proposes, never deletes -> F2.

## Statement map (A32 and the card lines that name the case author's page -> the page)

| statement | what the page must carry | page line (E anchor) |
|---|---|---|
| A32 L6 (1) | a field of a check you disagree with: kept, the disagreement said | link: `a field of a check you disagree with is kept` ... `as the `check-selection` page says` |
| A32 L6 (2) | answer each return by a revised case or `case kept: <why>`, also while the automator runs; a return names its part | `case kept: <why>`, `also while the automator runs`, `(start, precondition, data, step, expected, requirement)` |
| A32 L6 (3) | a kept case is automated as written, never returned again | `never returned again` |
| A32 L6 (4) | a supplied case's defect -> one question to its supplier, its words kept | `goes to its supplier as one question` |
| A32 L6 (5) | an expected result no source gives -> never a case defect | `never a case defect` |
| A32 L6 (6) | the return limit, the automator finishing returned cases, the fix-round wait | n/a here: automator side (`test-code`, unchanged) and C4-1 |
| A32 L15 | a departure declared as `deviation: <what> -- <why>`; for a case: obligation added or dropped, requirement relinked, level or mode changed | `deviation: <what> -- <why>`, `an obligation added or dropped` |
| A32 L16 | G4 judges cases per obligation, a returned and kept case over both sides' findings | per-obligation: `test-code` row criterion, unchanged; returned/kept: A2 criterion 3 |
| A32 L23 start | start state stated (build, account, data, screen) | `the start is a state, never a step`; self-check 1 |
| A32 L23 giver | each precondition with its giver | `each precondition names its giver` (link check-selection, stand) |
| A32 L23 reach | each step reachable from the state the step before leaves | `each step is reachable from the state the step before leaves` |
| A32 L23 expected | each step with its expected result, an observation as check-selection says | `one action per step`, `as the `check-selection` page says of a then` |
| A32 L23 Thens | each obligation's Then observed; each linked requirement observed, not only linked | `each obligation's then is observed by one of the steps`, `observed by a then, not only linked` |
| A32 L23 form | a project form keeping fewer parts is followed | `still goes where the form lets it be said` (F6) |
| A32 L23 carry | obligations, requirement, level, mode carried; departure declared | `carries its check's obligations, requirement, level and mode` |
| A32 L23 no source | an expected result no source gives -> never filled in | `an expected result no source gives is never filled in` |
| A32 L23 defect | a case failing a clause is a case defect, returned by L6 | self-check, `as the critic will`; returns bullet |
| A32 L24 order | land each supplied case first, verbatim | `first land each supplied case as given` |
| A32 L24 one per check | one full case per check marked auto, manual or person no live case names; none gets none; none at all said | `one full case for each check`, `a check marked none gets none`, `says so with the reason` |
| A32 L24 form | the form taken (found, her word, else the page's default example) | form bullets; Examples first block |
| A32 L24 supersede | a check superseding one a live case names -> revise that case | `revise that case` |
| A32 L24 run | write, never run | `you write and never run` |
| A32 L24 requirement | a requirement found -> added (A3) | `added the way the `requirements` page adds` |
| A32 L24 direct entry | `plan` unentered -> the checks first | `write the checks first` |
| A32 head | a combined check: each outcome observable, each failure distinguishable | `one purpose per case` (F3) |
| A32 project differs | case grouping and file: the project's practice, else one case per check, a file in the story's cases folder | `the story's cases folder` |
| A32 Delivers, A34 L5 | self-check lines are G4 criteria | `as the critic will` (index `common` line, unchanged) |
| C3-5 cases | default form example on this page; a case left to a person written for a person | Examples block 1; `a case left to a person` |

Linked, not restated (one home each): start of a walk (`manual-pass`); precondition giver, Then as observation, independent channel, search first, order between checks, exploration planning, field disagreement (`check-selection`); stand needs and who gives them, own data and cleanup, masked data (`stand`); values, one invalid value per attempt, a project's checklist (`test-design`); found-later items (`requirements`); exploratory walking (`exploration`, `deep-look`). New here (survey section 2, "new to the factory"): level of detail, end and cleanup, one purpose and size, independence for cases, title, domain words, action-observation pairing and no branching, other forms, upkeep, the smell list.

## A. The page, its row, its read-when (N1)

### A1 factory/craft/test-case.md (whole file: the text between the four-backtick fences)

````
# Test case: a case anyone can follow, in the project's form, kept current

## Outcome

Every check marked automated, by hand or for a person has a case that someone who did not write it can follow and judge: a stated start, each precondition with its giver, steps that each lead on from the state the one before leaves, an expected result per step that comes from a source and is observed, and every obligation of the check observed by one of them. Each case is in the form, tool and place the project keeps for cases, carries its check's obligations, requirement, level and mode or declares its departure, and updates the case that already covers its behaviour instead of adding a second one beside it. You write cases and run nothing: the automator builds tests and walks checks from them and the project may keep them, so a gap you leave is a guess someone else makes.

## Craft

Forms named here (the parts of a case, their order and names, the title, the file and its place, how data, shared steps and retired cases are kept) are defaults under the index's common rule. A tool named here (a test management tool, a scenario runner) is an example, never a condition.

### What a case is and whose form it takes

- A case is a question put to the product, written so that someone else can ask it again and judge the answer. Its worth is what its failure would tell: a case whose steps observe nothing, or whose expected result held before the change, can only pass and tells nothing.
- Before the first case, find how the project keeps cases: a test management tool, a cases folder, scenario files, a checklist, earlier stories' cases. Write in it: its parts, order, field names, title style and language. Why: the project reads, runs and keeps its cases its own way, and a second form beside it splits the suite. A part the form does not keep is not added as a field; what the check needs (its start, its Thens) still goes where the form lets it be said.
- With no form found, use the default parts shown in the Examples, one case per check, each its own file in the story's cases folder. Why: these are the parts someone else needs to repeat the case and judge it.
- Write concrete values wherever the check fixes them. Why: an abstract step ("enter a valid amount") leaves the automator to guess, and a guessed value checks something else. A project that keeps abstract cases is followed, and the values the check fixes still go where its form lets them be said.
- A check at the exploratory level gets no case: it is planned with a goal, a box and what counts as a finding, as the `check-selection` page says, and walked as the `exploration` and `deep-look` pages say. A checklist the project keeps is its case form: each item a question someone can check on its own, kept as the `test-design` page says of a project's checklist.
- A case left to a person is written for a person: what to set up, what to do, what to look at and what to send back, in the story's words, with no factory tool or record named. Why: the person runs it without the factory.

### The start and the preconditions

- The start is a state, never a step: the build, the account, the data and the screen the case begins from, as the `manual-pass` page states the start of a walk. Why: "sign in as a member" written as step 1 hides what must hold before anything is done, and the automator cannot tell setup from the behaviour under check.
- Each precondition names its giver (the case itself, the stand's account, or a question), as the `check-selection` page says; what the case needs of the stand, its data and who provides each, as the `stand` page says. Why: a precondition nobody gives is a case nobody can start.
- Each case runs alone from its own start, in any order: what another case would leave behind becomes this case's start, built by this case. An order that cannot be avoided is named in both cases, as the `check-selection` page asks of an order between checks. Why: a case that needs another to run first cannot be rerun alone when it fails, and its failure is blamed on the wrong case.

### Steps and expected results

- One action per step, each with its expected result, actions and observations in their own fields. Why: an action with no observation is a step nobody judges; several actions in one step hide which one failed; an observation written as an action ("click OK to check the total") hides what to see.
- Each step is reachable from the state the step before leaves: walk the steps in your head from the start. Ground them in the path the first look at the product walked, as the `check-selection` page says; a step you cannot ground is a question, never a guess. Why: a step that needs a screen, a record or a right the steps before did not give is a gap the automator fills by guessing.
- Keep steps short and do not branch: "if the dialog appears, close it" is two cases, or a start that fixes the state. Why: a branch makes two runs incomparable, and its untaken side is never checked.
- An expected result is an observation with its source, as the `check-selection` page says of a Then: it covers what is stored and what is left, not only the screen, read back through another channel where the requirement is about what is kept. Each obligation's Then is observed by one of the steps, and each requirement the check links is observed by a Then, not only linked. Why: a link proves nothing ran; only an observation can fail.
- An expected result no source gives is never filled in: it stays the check's open question, said at its step. Why: an invented expectation turns a guess into a pass or a bug.
- Data stays out of the prose: the values go in the case's data, a table or parameters, and the steps name them; one invalid value per attempt, chosen as the `test-design` page says; real personal data never appears, as the `stand` page says. Why: a value spread through the steps has no single place to change, and its copies drift.
- The end says what the case leaves (records, files, scheduled jobs, a changed setting) and how it is cleaned up, the stand's way. Why: what a case leaves changes the start of the next one.
- In a scenario form, Given is the start state, When the behaviour and Then the observation: write them in the product's terms, not clicks, keep the shared background to a few lines, and let a Then name the read-back it rests on in the domain's words ("the event still has 20 free seats"). Why: a scenario of clicks breaks on every screen change, and a Then that reads only the screen misses what was stored.

### Title, words and size

- The title says the object, the behaviour and the condition: "Booking of 9 seats is refused", not "Seats check". Why: the reader picks the case from a list without opening it, and two near-duplicates show at once.
- Use the story's and the product's words, one name for one thing throughout, and explain an abbreviation or in-house term at first use. Why: a second name reads as a second thing, and a term only the author knows makes the case the author's alone.
- One purpose per case: a case expands one check, and that check's Thens share it. A case covers several checks only where the project groups its cases that way, each outcome observable and each failure told apart. Why: a case with two purposes fails for either, and its runs cannot be compared.

### Your work at this stage

- First land each supplied case as given: its supplier, its original id and its words, kept word for word. Then write one full case for each check of your group marked automated, by hand or for a person that no live case covers; a check marked none gets none, and a group with no case to write says so with the reason. Why: a supplied case is its supplier's text, and the record must show which cases exist before new ones are added.
- Asked for cases with no checks yet, write the checks first, as the `check-selection` page says, then the cases. Why: a case expands a check; without one, nothing says what it must prove.
- A case carries its check's obligations, requirement, level and mode. A case that must depart from them (an obligation added or dropped, a requirement relinked, a level or mode changed) says so where the record keeps it, in the words "deviation: <what> -- <why>", with no stop and no question. Why: the critic and the report judge the case against the approved check, and an undeclared departure reads as a defect.
- A field of a check you disagree with is kept and the disagreement said, as the `check-selection` page says; a requirement you find that the requirements lack is added the way the `requirements` page adds what is found later, never written only into a case. Why: a case is never the place where a check or a requirement changes silently.
- You write and never run: you do not walk the product to fill a case. Why: the automator runs it, and a case fitted to what the product did today can no longer find a defect.
- Answer every case returned to you, also while the automator runs. A return names the part it found defective (start, precondition, data, step, expected, requirement): revise the case, or keep it and write why in the words "case kept: <why>". A kept case is automated as written and never returned again; the disagreement is left for the critic. A return about a supplied case goes to its supplier as one question, its words kept; an expected result no source gives is the check's open question, never a case defect. Why: the automator never guesses a missing step into a test, and every return gets an answer someone can judge.

### Keeping cases current

- Search before you write: the project's cases and the story's live cases, for one that already covers the check's behaviour, as the `check-selection` page searches tests first. One found: update it rather than add a second beside it, its id and title kept where they still hold and what changed said. Why: two cases for one behaviour drift apart, and the reader cannot tell which is right.
- A check that supersedes one a live case names: revise that case; the earlier version stays as history, never as a second live case.
- Cases one branch apart with the same steps are one case with a table of values. A near-duplicate you find in the project's store is named for the person, with which one to keep and why; you delete nothing. Why: copies multiply upkeep and blur which one is meant.
- A case whose behaviour the story removes or replaces is proposed for retirement with the reason and the case that replaces it, in the project's way (archived or deleted, as its store does); with no practice found it is marked retired, never deleted, and the person decides at delivery. Why: a retired case left live is a ritual, and a deleted one loses what was once checked.
- Where the form keeps shared steps or shared preconditions, reuse them instead of copying, and name every case a change to a shared one touches. Why: a copy in each case drifts, and a shared step changed unseen changes cases nobody reread.
- A case kept for regression must still be able to fail when its area breaks: it observes what a change there would break, not a walk through screens. Why: a regression case that can only pass loses its information while it keeps passing.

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

A made-up seat-booking form: 1 to 8 seats per booking, members and guests. The examples are a start, never a list; the project's own case form wins.

A case in the default form:

```
Title: Booking of 9 seats is refused and no seat is held
Check: the seat limit check. Requirement 3: "A booking holds 1 to 8 seats." Level: interface. Mode: by hand.
Start: the build under test on the test stand; signed in as a generated member account with no bookings; the event "Spring concert" with 20 free seats; the booking form of that event open.
Preconditions: the event with 20 free seats -- given by the case itself, created through the API before step 1; the member account -- given by the stand's account.
Data: seats = 9 (just above the upper edge 8).
1. Enter the seats value. Expected: the field shows 9; no message yet.
2. Press Book. Expected: the booking is refused with a message that names the limit of 8 (requirement 3); the field still shows 9.
3. Open My bookings and reload. Expected: no booking for "Spring concert".
4. Open the event page. Expected: 20 free seats (no seat held by the refused booking).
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

- Title. Weak: "Seats check." Good: "Booking of 9 seats is refused and no seat is held."
- Misplaced precondition. Weak: "1. Sign in as a member and create an event with 20 seats." Good: that state in the start, each part with its giver.
- Several actions, one observation. Weak: "2. Enter 9 seats, press Book and open My bookings. Expected: error." Which action failed, and what error? Good: steps 1 to 3 above, each with its own expected result.
- Branch. Weak: "If a cookie banner appears, close it, then press Book." Good: the banner is cleared as an obstacle the stand shows, or the start says it was already accepted.
- Invented expected result. Weak: "Expected: the message 'Max 8 seats'", when no source gives the words. Good: "a message that names the limit of 8", and the exact words a question.
- Abstract value. Weak: "Enter an invalid number of seats." Good: data 0 and 9, each its own attempt with the rest valid.
- Upkeep. The story raises the limit to 10. Weak: a new case "Booking of 11 seats is refused" beside the old one, which now fails on a correct product. Good: the old case revised (title, data and expected result changed to 11, what changed said), the earlier version kept as history.
````

### A2 craft-pages.yaml row

Insert before the `test-code` row, in the neighbours' JSON form (2-space indent). The `stages`/`read_when` line follows F5 (a): if t-10139PKP has landed, `"read_when": ["write-case", "write-test", "walk-by-hand"],` right after `"file"` and no `stages`; else `"stages": [],` as the neighbours.

```
    {
      "id": "test-case",
      "file": "factory/craft/test-case.md",
      "title": "Test case: a case anyone can follow, in the project's form, kept current",
      "stages": [],
      "statements": [],
      "critic_criteria": [
        "the project's case form, tool and place were looked for and followed; a second form beside the project's, or a part added as a field the form does not keep, is a finding",
        "a case that should have updated an existing one stands beside it, a supplied case was reworded, or a case was deleted: a finding",
        "a returned case is judged by the self-check over both sides' findings, the return and the revision or the kept-case reason; a return left unanswered is a finding"
      ],
      "seeded_set": null
    },
```
`statements: []` with the map line D1 (F7 (a)); `seeded_set: null` as all rows (S2). The criteria add only what the self-check lines (already G4 criteria by the `common` entry) do not hold.

### A3 Read-when actions (plan index rows; line form: spec t-10139PKP)

- row 10 "write a test case" (the case author; the analyst at `reds` adding or reworking a case);
- row 11 "write an automated test" (the automator reads its group's cases and judges whether each can be followed before it automates or returns it; F4);
- row 12 "walk a check by hand" (the walk starts from the check's case; F4).
In the in-flight t-10139PKP r0 (section 2) these are the ids `write-case`, `write-test`, `walk-by-hand`; its `write-case` line already says "test-case joins when built". The ids and line form are that spec's, not invented here. The tests critic reads the page as part of the `tests` set (C3-2), unchanged.

## B. Old/new pairs on existing pages

None: allotted set none. Changes outside the owns are forks (F5, F7); "Unchanged, answered" below.

Unchanged, answered (siblings axis 1): test-code (the automator's return and its words, L6 automator side; L15's word form for tests) -- unchanged, the page links nothing there; check-selection (giver, Then, search first, order between checks, cases one branch apart in its self-check) -- linked; stand (case needs before step 1, own data, masking) -- linked; manual-pass (start of a walk) -- linked; red-analysis (the analyst's rework as a new version, supplied case never reworked) -- unchanged, consistent with A1; regression (existing cases as coverage) -- unchanged; test-design (values, checklist) -- linked; requirements -- linked.

## D. Spec edit (N1, F7 (a))

### Edit d1: part2b, C2-1 statement map

After the line `  - test-design (W-505PKP): no digest row; the techniques of `requirements`, `check-selection` and `deep-look` moved to one page` insert: ``  - test-case (A32 TC-1a, W-518PKP): no digest row; states A32 L23, L24 and the case side of L6 and L15 `` (two leading spaces).

## E. Acceptance keys (witness, N2)

`present`: lowercase substring of the lowercased file; `absent_re`: Python regex, no match; `json`: row count and the row's fields; global counts: lines matching (case-insensitive) per factory/craft/*.md. Every touched factory file ASCII only, no CR. The `json` key leaves out `stages`/`read_when` (F5).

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
   "each its own file in the story's cases folder",
   "a case left to a person is written for a person",
   "the start is a state, never a step",
   "each precondition names its giver",
   "runs alone from its own start, in any order",
   "one action per step",
   "each step is reachable from the state the step before leaves",
   "do not branch",
   "each obligation's then is observed by one of the steps",
   "observed by a then, not only linked",
   "an expected result no source gives is never filled in",
   "data stays out of the prose",
   "the end says what the case leaves",
   "let a then name the read-back it rests on",
   "the object, the behaviour and the condition",
   "one name for one thing",
   "one purpose per case",
   "first land each supplied case as given",
   "a check marked none gets none",
   "write the checks first",
   "an obligation added or dropped",
   "deviation: <what> -- <why>",
   "a field of a check you disagree with is kept",
   "you write and never run",
   "also while the automator runs",
   "(start, precondition, data, step, expected, requirement)",
   "case kept: <why>",
   "never returned again",
   "goes to its supplier as one question",
   "never a case defect",
   "update it rather than add a second beside it",
   "revise that case",
   "you delete nothing",
   "proposed for retirement",
   "never deleted, and the person decides at delivery",
   "shared steps or shared preconditions",
   "as the critic will",
   "the `check-selection` page",
   "the `manual-pass` page",
   "the `stand` page",
   "the `test-design` page",
   "the `requirements` page",
   "the `exploration` and `deep-look` pages",
   "title: booking of 9 seats is refused and no seat is held",
   "scenario: booking of 9 seats is refused"
  ],
  "absent_re": [
   "[A-Z]+-[0-9]+",
   "forge/",
   "amend:",
   "[^\\x00-\\x7f]"
  ]
 },
 "factory/data/craft-pages.yaml": {
  "json": {
   "pages": 16,
   "row": {
    "id": "test-case",
    "file": "factory/craft/test-case.md",
    "title": "Test case: a case anyone can follow, in the project's form, kept current",
    "statements": [],
    "seeded_set": null
   }
  }
 },
 "forge/specs/20261125-forge2-light-factory-spec-part2b.md": {
  "present": [
   "- test-case (a32 tc-1a, w-518pkp): no digest row"
  ]
 },
 "global_counts": {
  "one action per step": {
   "test-case.md": 1,
   "others": 0
  },
  "case kept:": {
   "test-case.md": 1,
   "others": 0
  },
  "the start is a state": {
   "test-case.md": 1,
   "others": 0
  },
  "proposed for retirement": {
   "test-case.md": 1,
   "others": 0
  }
 }
}
```

Key notes: the H1 key also pins the title equal to the row's. A rule's reason ("Why:" or its clause) is judged by the page critic, not the witness (judgment). Each global-count term hit 0 files in factory/craft before this draft (Grep -i, trail).

## Readers (each file the spec creates or changes)

- factory/craft/test-case.md (new). Grep `test-case` -i over READER_ROOTS less RECORDS (glob `!forge/specs/**`): 0 hits in factory/, .claude/, measure/tools/, .github/, CLAUDE.md, AGENTS.md; non-record hits only forge/archive/ (23 files: old drafts and reviews of TC-1a, historical, no reader) -> unchanged. Control, same shape (`check-selection`, archive also excluded): factory/data/craft-pages.yaml 3 hits. Future readers: C3-2 `tests` and `reds` sets (part3 rows, read: they already name `test-case`) -> now satisfied; `context.py`, `pages_check.py` (unbuilt) -> page <-> row both ways, N1 lands both; the tests critic (G4) and the pointer's write-case line (t-10139PKP) -> F5.
- factory/data/craft-pages.yaml (Lead's list: forge/mechanisms.json, forge/tests/test_carry.py): mechanisms.json describes the index and pins its cost ("329 nonblank lines, 15059 bytes ... 15 pages'") -> the pinned values go stale by one row: refreshed per F5 (a); test_carry.py builds a fixture `pages: []` and asserts the carry note on the file's presence -> unchanged; carry.py reads presence (`CRAFT`) -> unchanged; t-10139PKP (in flight) pins `"pages": 15` -> F5.
- part2b (d1): C2-1's builders read the map (`pages_check.py`, unbuilt) -> gains the line; forge/refs.json names the file only -> unchanged.
- Blind spots (critic.md, Review form): transitive readers -> context.py -> launches (unbuilt), none today; a built path or name -> `factory/craft/<id>.md` built from the row by pages_check/context.py (unbuilt; Grep `craft/` over READER_ROOTS less RECORDS and archive: forge/FACTORY.md, forge/owner-words.yaml, craft-pages.yaml -- no builder); a pinned VALUE -> page count 15: Grep `15 pages|15 rows|"pages": 15` same scope: forge/mechanisms.json (F5), owner-words and worklist (records, owner text; unchanged); a short stem -> none (`test-case` is not one); prose out of scope -> forge/FACTORY.md says `factory/craft/` does not exist (stale prose, not this node's; similar line); stale base -> not measured, no shell.

## Forks (questions; the draft follows each recommendation)

- F1 (tension a) a Then that rests on stored state, where scenario practice says a Then is an observable output. (a) our rule holds (`check-selection`: an independent channel for what is kept); a scenario Then names the read-back in the domain's words ("the event still has 20 free seats") [recommended: the obligation stays visible in the case]; (b) the Then names only what the user sees and the read-back lives hidden in the automated step's code (the manual walker loses it); (c) the project's scenario practice decides with no rule here (a read-back dropped silently where the practice is screen-only).
- F2 (tension b) retiring a case: delete or archive. (a) the project's way; none found -> marked retired with the reason and the case that replaces it, never deleted, the person decides at delivery; the case author deletes nothing [recommended: writes only where granted; history kept]; (b) delete when no practice is found (TestLodge; loses what was once checked); (c) always archive, whatever the project does (against "its form wins").
- F3 (tension c) a combined case. (a) one case per check, that check's Thens share it; several checks in one case only by the project's grouping practice, each outcome observable and each failure told apart (A32 head, L24) [recommended]; (b) the author may combine on a stable area by judgment (Kaner; departs from L24's default); (c) one Then per case (against `check-selection` "many Thens per check").
- F4 read-when actions. (a) rows 10, 11, 12 [recommended: whoever builds or walks from a case reads what a followable case is; the return the automator writes rests on these clauses]; (b) row 10 only (the automator relies on `test-code`'s two-clause return line; lighter by one page per group, misses the clauses it returns by).
- F5 landing order with t-10139PKP (in flight; it pins 15 pages and rewrites `stages` to `read_when`). (a) whichever lands second carries the join: this row takes `read_when` with the three ids if the pointer landed first, else `stages: []` and t-10139PKP's builder counts 16 pages, adds this row's `read_when` and re-measures mechanisms.json's cost (its A3 already re-measures); if this lands second, N1 also refreshes the cost line [recommended]; (b) this page waits for t-10139PKP; (c) t-10139PKP waits for this page.
- F6 (K3) a part the project's case form does not keep. (a) no new field is added; what the check needs (start, Thens) still goes where the form lets it be said [recommended: reconciles A32 L23 "owing nothing" with C3-5 "added in its style"]; (b) add the missing part in the form's style (C3-5 read alone; changes the project's form); (c) owe it nothing (A32 read alone; a form with no expected field loses the Thens).
- F7 the C2-1 statement map line. (a) N1 owns part2b and inserts d1, `statements: []` as `test-design`, `exploration`, `regression` [recommended]; (b) `statements: ["amend:A32"]` (no row lists an amend id; A32's other lines live on five pages); (c) no map line (the map silent on a row).
- F8 an existing project case the story makes wrong (not supplied). (a) update it: a new version keeps its id and title where they hold, says what changed, and lands in the project's store only at delivery with her permission [recommended: survey P21; C3-7 road]; (b) leave it and write a new case beside it, naming the stale one for the person (duplicates, survey P22).

## Small choices closed

- S1 the row before `test-code` (the `tests` set's pages in work order; index order sets path order in a pointer line).
- S2 `seeded_set: null` as every row.
- S3 the case author's departure stated in case terms with the record's words (`deviation:`, `case kept:`), as `test-code` states the automator's: each role reads its own page (L15, L24); the word form is package-internal.
- S4 level of detail: concrete by default (A32 L23 "can be followed"; survey P4: automating from an abstract case "validating the wrong actual results"); a project's abstract form is followed.
- S5 the H1 equals the title; no tool, page id or record field named beyond the links and the record words; the examples reuse `test-design`'s seat-booking form.
- S6 the self-check carries L23 and the smell list (survey Hauptmann, Soares) as questions; the row's criteria carry only what the self-check does not.
- S7 the default place is "the story's cases folder" (A32 project differs `<story>/cases/`), named in words, no path.

## Sizes (estimate, not verified: no shell; the builder reports `wc -c`)

test-case.md about 13.5 KB (A1); craft-pages.yaml about +1.0 KB. Read on action (rows 10-12), not at start.

## Reading trail

Read whole: the brief; recon t-10140PKP; plan 20261211-stage-task-and-pages-plan.md; model spec 20261211-test-design-page-spec.md; factory/RULES.md; craft-pages.yaml; factory/craft test-design, check-selection, manual-pass, test-code, regression; part10 A32 (head, L1-L24, project differs, free agent); part3 C3-5 table and Who writes; t-10139PKP r0 sections 1-2 and its E action texts; td-1/witness.py. Grep: part10 `A32` (and A34 L5 line); specs `case author|test-case|TC-1a|case_returns_max` (32 files); part3 `CASE AUTHOR`, `cases example`, the `| cases |` row; part3b `case_returns_max`; part2b map lines (`^  - [a-z-]+ \(`: 15 lines); frame Variety walk; factory/craft `record\.py|no_cases|case kept|case defect|deviation:` (control `deviation:` 3 hits; `record.py` 0 in factory/); `language` over factory/craft; red-analysis `case form` (line on the analyst's rework); stand bullets (case needs before step 1, masking); bug bullets; requirements `found at a later stage`; `test-case` over the repo less specs (28 files; factory 0) with control `check-selection` (7 files); `15 pages|15 rows|"pages": 15` (3); `craft/` (3); mechanisms.json craft-pages row and cost; test_carry.py `craft-pages` (1); dispatch.py READER_ROOTS, RECORDS; critic.md blind spots; owner-words W-518PKP. Global-count terms over factory/craft: `one action per step|case kept:|misplaced precondition|start is a state|one purpose per case|proposed for retirement` 0 hits, control `walked path|one character at a time` 7 hits. Not run: `wc -c`, git base (no shell).

similar: stand.md ("a case states what it needs from the stand before step 1 ... say who provides it") and check-selection ("a Given the stand may lack is a precondition that names who gives it") hold one rule twice -- zones of t-10146PKP and t-10148PKP; this page links both. forge/FACTORY.md says `factory/craft/` does not exist (stale prose, Lead's zone). red-analysis's case line takes "the case form from the earlier stage's road" and could link `test-case` (sections designer's zone; its set already holds the page).
friction: no shell -- sizes and the base are estimates; a long spec line in part3/part10 needs a bounded `.{0,N}` Grep to read, and Grep hides lines over its width.
