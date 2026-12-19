# Road cards draft: self-check items rewritten as actions (t-10365LOQ, 15.12.2026)

Basis: owner's words W-580PGG ("if the whole self-check is questions and they do not work, rewrite all of it as actions") and W-583PGG ("what if the application has no screens? check all the self-check for universality"); plan forge/specs/20261215-selfcheck-actions-plan.md node 1 and revision 2 F1, F2 (the nine rules); forge/specs/20261215-free-road-architect-answer.md section 4 (the mock road that reads these lines as cards). This file is data for the throwaway experiment and, if it holds, the first draft of plan node 1. It changes no file of `factory/`.

Conventions used in every line (all nine rules apply):
- Each line starts with a verb and says what to do to the finished work and what to record. Its outcome is one of: done (the place of evidence or the report line holding the result), not applicable (why, and what was looked at), unavailable (why, and what would answer it), asked (the question put to the person).
- Where the subject of the action can be absent from a work, the line ends with "None in the work: not applicable" (rule 1, condition from the work, never from the product). Lines without that tail apply to every work of the page.
- No line names a screen, a stand, a data store or a language as given; "running copy of the product" stands for any environment the checks run against (rule 2).
- A record names a place; it never copies a secret, credentials or a real person's data (rule 7). An action whose effect lies outside the work's rights ends in unavailable or a proposal (rule 6).

## Items

### api-and-contract
- api-and-contract#1 | Take each interface operation the work changes or checks through the list (result code, answer shape, error answer, who may call, another user's object, a repeated call, a list, limits, across calls); record the check per entry or why not. Weak: access tried with one account where roles or owners are named; a status-only check where an error can ride in a success answer. None in the work: not applicable.
- api-and-contract#2 | Record for each expected answer in the work the requirement or published description it comes from, quoted; an expected answer taken from what the interface answers today is marked unknown, not used as the expectation.
- api-and-contract#3 | Name each change the work makes to an interface others use as compatible or breaking, and record the consumers it reaches as found by a search or named by the project; a consumer you could not look for is recorded unchecked, with why. None in the work: not applicable.

### automate
- automate#1 | Record for each check you automated why it is worth it (it runs many times, or it guards a red), that its result is observable and deterministic (run it twice by default, same result both times), and the source of its expected result. None in the work: not applicable.
- automate#2 | Record for every check of the work you did not automate its disposition (by hand, handed to a person, set aside) with its reason.
- automate#3 | Record in each check that replaces a real side with a double which side it replaces and which double stands in. None in the work: not applicable.
- automate#4 | Record, where the project had no working test base, the minimal base you proposed and the person's approval given before any test was written; without approval the outcome is asked and nothing is written. A working base already there: not applicable.

### bug
- bug#1 | Replay each bug from its stated start using only what it says (steps, expectation with its source, what happened, evidence, the failing test or why there is none) and record the replay's result; a step you had to guess is added before hand-over; a replay you cannot run is unavailable, with why.
- bug#2 | Write each bug's damage as who loses what, with no "may", and record the run or record its origin rests on, or that the origin cannot be established, with why.
- bug#3 | Record, when the work verifies a fix, the run before and the run after the fix and the checks of what the fix touched behind a confirmed verdict; a report that did not reproduce names the conditions tried, the build and what stayed untried. None in the work: not applicable.
- bug#4 | Confirm each bug is still a draft: record that nothing was sent outward, filed or closed, or the person's permission for what was; without permission the outcome is a proposal to the person, never the act.

### check-selection
- check-selection#1 | Walk every sentence, field and branch of the sources and record the requirement each lands in; split a requirement that folds two behaviours; a limit or case the text is silent on (empty, maximum, the second time) gets a branch or a question, else it is recorded as a gap.
- check-selection#2 | Plant the defect of each check's hypothesis at its place (in a copy, or an edit reverted after) and record whether its Then fails; one that holds is weak. Enough: a Then that fails on the planted defect, from a source you can quote. Weak: a Then that held before the change, or whose source is the code. No right to edit even a copy: unavailable.
- check-selection#3 | Record for each negative check proof that its branch is reachable, and for each permission refusal an allowed call by the same account and the source naming the reason; confirm the data tells the outcomes apart and the defect is not replaced by a double. None in the work: not applicable.
- check-selection#4 | Merge checks one branch apart, and record for each check on a high level why no lower level can observe its behaviour through a stable interface.
- check-selection#5 | Record for each test design technique the plan declares where its rule shows in the check data and the occasion in the request or the product that called for it.
- check-selection#6 | Write each Given the running copy of the product may lack (an account, data, a setting) as a precondition and record who or what gives it. None in the work: not applicable.
- check-selection#7 | Search the other sources (comments, out-of-scope notes, the parent item) for a contradiction of each Then; a contradicted Then becomes a question with both quotes; a value taken from a precedent with no named, quoted source is recorded unknown, not asserted.
- check-selection#8 | Record for each Then read from a response the field it names as seen in a real response or the published description; when the shape cannot be read, mark the Then unverified, never passed. None in the work: not applicable.
- check-selection#9 | Confirm each Then answers its own requirement, not another's; for a value the product writes later than its answer (a stamp, a count), record the tolerance from the requirements and a "cannot tell" outcome, whose upper bound is never the moment the call returned.
- check-selection#10 | Record the account and roles each check uses as ones the project knows, and that steps follow the path the first look at the product walked or say why not; a new value for a fixed list of the work is written as other with words, never refused and never a way to cite the code as a source.
- check-selection#11 | Record for each doubt in the plan (an open question, an unverified row, a "cannot tell") the default that covers it, so the work goes on safely from it. None in the work: not applicable.
- check-selection#12 | Follow one requirement, by default the riskiest, from its source through the requirement, its check and its Then, and record each hand-over; a word lost on the way is a finding, fixed before hand-over.

### deep-look
- deep-look#1 | Break the flow the way the user's world does (a dependency fails, an interruption in the middle of a save, a repeat, a second actor at once), besides the listed requirements, and record each attempt with what happened; a look made only along the requirement list is recorded as such.
- deep-look#2 | Write each look as a row when you make it; record every place you opened with its answer, and for a look that found nothing, what was tried.
- deep-look#3 | Record what slowed or blocked you and what was left unwalked, each with why.

### exploration
- exploration#1 | Write each look as a row at the moment you make it, never afterwards, with the evidence it names.
- exploration#2 | Answer every place you opened before hand-over (seen fine with what you saw, asked, not done with the attempt, handed on with what you tried), and record for a look that found nothing what was tried.
- exploration#3 | Record whether the product starts, whether the feature is there, whether it is grossly broken, and what you noticed that nobody asked about; a point you could not reach is unavailable, with why.

### impact-analysis
- impact-analysis#1 | List each behaviour change the work brings and record, per place it reaches, the evidence tying it to the change and how a user or a calling system meets it. Enough: a reference, a call path, a configuration or a record. Weak: a name match or a guess, and then it is labelled a guess.
- impact-analysis#2 | Record every key flow the change can reach, and name what your search could not see (generated code, configuration held elsewhere, other repositories), with why.
- impact-analysis#3 | Turn each difference between what was asked and what was built into a question to the person; record none found with what you compared.
- impact-analysis#4 | Record, where you say the change touches nothing else, the reason and the way your method can miss a place. None in the work: not applicable.

### levels
- levels#1 | Place each check at the lowest level that can observe its behaviour through a stable interface, and record for a check placed higher why the lower level cannot see it.
- levels#2 | Map each level word the project uses (its test folders, labels, documents) to a level in your work and record the map; a word you cannot place is asked.
- levels#3 | Ask the person once, with the reason, for a level the work needs and the project lacks; record the question and follow the answer, and until it comes the outcome is asked. None in the work: not applicable.
- levels#4 | Merge checks that differ by one branch into one (parameters or a table) and record each merge, or why two stay apart.

### manual-pass
- manual-pass#1 | Cite for each verdict a capture made in this attempt, and for each pass a quote of what was observed per Then and the proof the operation completed (a later read, a stored result); a pass with no completion proof is recorded as not passed.
- manual-pass#2 | Write down every oddity met on the way, even off the checked path, with its capture, as you meet it.
- manual-pass#3 | Capture each message, notice or state the product shows a person when it appears and again after the time a person needs to read and act on it; record how long it stayed and that it was readable then; one gone before it can be read is a defect, whatever its presence check says. None in the work: not applicable.
- manual-pass#4 | Compare what you report as checked with what ran, removing anything that did not run, and record what slowed or blocked you and what was left unwalked, each with why.

### questions-to-person
- questions-to-person#1 | Search the sources, the product, the project's files and earlier answers for the answer before asking, and record where you looked; a question one of them settles is dropped, with the answer and its place.
- questions-to-person#2 | Put each question once, in the words of the work, with a closed set of answers the person can give in one sentence and the price of each, and record the question as put.
- questions-to-person#3 | Go on with the work past each open question and mark in the work what rests on its answer; record the marks. None in the work: not applicable.
- questions-to-person#4 | Reread each question for factory words, unexplained ids and machine states, replace each with plain words, and record the reread.

### red-analysis
- red-analysis#1 | Record for each red its root cause with the readings weighed (product, test, expectation, environment) and the run, capture or control that rules each other reading out; a cause not established says why, with the readings tried.
- red-analysis#2 | Run or read the neighbours of each red read as a product defect (checks near it in place or data) before drafting anything, and record what they showed. None in the work: not applicable.
- red-analysis#3 | Join reds with one cause into one bug, and search where the project keeps bugs for one already filed: cite it, never draft it again; record the search and its result.
- red-analysis#4 | Record each change you made to a red's test files with its reason, and list each suspicion you could not settle, with why.

### regression
- regression#1 | Record for each place on the regression list how it may suffer, what checks it today and what that check needs to run; a place nothing checks stays on the list with how to check it.
- regression#2 | Record, where you say there is no regression, the reason: what was compared, run or read. None in the work: not applicable.
- regression#3 | Record for a regression run its build and its baseline run (or that there is none); sort each red against that run, count a red as known only with its filed bug cited, and record what did not run. None in the work: not applicable.

### report
- report#1 | Order the report: the answer first, then what is proven, what is broken, what is left to the person, what was chosen not to be checked and what could not be checked, each with its cost; write "none" for a part left empty.
- report#2 | Point each claim to its witness (a place of evidence) and take each number from the work's own records by a command or a copy, never typed by hand; a claim with no witness is removed or marked unproven.
- report#3 | Search the report for anything unknown shown as passed, and carry into it everything open (an observation, a limitation, a question, an unconfirmed assumption); record the count of open items carried.
- report#4 | Reread the report as a reader who never saw the factory or this project's internals, and replace each internal word, id or code name with plain words.

### requirements
- requirements#1 | Record an outcome for every source you found, and give every sentence of the text you were given a home: a requirement, a branch of one, or "obliges nothing" with the reason.
- requirements#2 | Write each requirement as one verifiable statement with its source quoted as written, the damage if it is broken, and whether it is new or changed.
- requirements#3 | Turn each contradiction between sources (both quotes kept) and each silence of the text into a question to the person, and record it.
- requirements#4 | Record for each expected value the quote it comes from; a value taken from the code is marked unknown. Enough: a quote you can point to. Weak: your paraphrase, or what the product does today.

### stand
- stand#1 | Record before the first check which running copy of the product the work uses, whether the project marked it safe to break (no mark means unsafe), and what each check needs of it. None in the work: not applicable.
- stand#2 | Record for each block met on the running copy its owner and its remedy, by name only and never a value, with what you tried. None in the work: not applicable.
- stand#3 | Repeat each red another way (a direct call, a health read) before blaming it on the running copy, and record the second route; a wrong answer of the product stays a red, never a block. None in the work: not applicable.
- stand#4 | Record for a check run on another copy than the one meant: allowed for that check and chosen before it ran, equal on what the check depends on, the copy used, what kept the meant one out and when seen, who allowed it, availability read again just before; a check needing the meant copy stays open. None in the work: not applicable.

### test-case
- test-case#1 | Follow each case from its stated start alone (build, account, data, entry point) as someone who did not write it; record every guess you had to make and close it in the case or as a question; each precondition names its giver.
- test-case#2 | Check that each step is reachable from the state the step before leaves and holds one action with its expected result and no branch; record each step you fixed.
- test-case#3 | Map each obligation's Then to the step that observes it, and each requirement the check links to a Then that observes it; record any linked but not observed.
- test-case#4 | Record in each case its check's obligations, requirement, level and mode, and declare each departure from the check.
- test-case#5 | Record for each expected result the source that gives it; one no source gives is removed or turned into a question.
- test-case#6 | Scan each case for structure smells (a precondition written as a step, an action with no observation, an observation written as an action, several actions in one step, a case that needs another to run first, a case that can only pass) and record each fixed.
- test-case#7 | Scan each case for wording smells (a value spread through the prose, a title that names no behaviour, two names for one thing, an unexplained term, a near copy of another case) and record each fixed.

### test-code
- test-code#1 | Run each new test against the product made wrong at the line it guards (the build before the change, or the smallest wrong edit, reverted after) and record that it went red; a test you could not make fail is reported as unproven, with why.
- test-code#2 | Record for each new test what it sees that no lower test already sees, and loosen an assert stricter than the requirement.
- test-code#3 | Search the existing tests for one covering the behaviour before each new test, and record whether you extended, merged, parametrised or added, with why.
- test-code#4 | Compare what the report says ran with the run output, removing anything that did not run, and record what could not be automated with its reason.

### test-data
- test-data#1 | Record for each check that it runs on data its own setup made, or on a type the project declared shared, never on an existing record, the first of a type or a guessed key. None in the work: not applicable.
- test-data#2 | Search every test, case, fixture and saved artifact of the work for production keys, environment constants, credentials, saved sessions and real people's data (masked data a key still links to a person counts as real); remove each hit and record its place, never its value.
- test-data#3 | Record that cleanup deletes only what the check's own setup returned, children first, and reports each failed delete. None in the work: not applicable.
- test-data#4 | Record that created names follow the project's pattern, or are unique per run and per parallel worker, and that the seed of any random data is in the run's output. None in the work: not applicable.

### test-design
- test-design#1 | Record for each technique used its occasion in the request or the product, and for each class it touches an example or a reason to leave it.
- test-design#2 | Record for each edge of an ordered range the three values taken (just below, on, just above) or the reason it is left. None in the work: not applicable.
- test-design#3 | Try each invalid value on its own, every other input valid, and record each such case; split a case that mixes two invalid values. None in the work: not applicable.
- test-design#4 | Record what the techniques you used leave out.

### test-doubles
- test-doubles#1 | Record for each double why the real side could not serve, and that it is the simplest kind that serves, with the simpler kinds you rejected. None in the work: not applicable.
- test-doubles#2 | Record for each answer a double gives its source (a published description, a recorded real answer, the requirement), then send it a request it does not know and record that it refuses. None in the work: not applicable.
- test-doubles#3 | Change one answer of each double, run its check and record that it went red, restoring the answer after; one that stays green means the double hides the defect and is reported so. None in the work: not applicable.
- test-doubles#4 | Record in each result which sides were real, substituted or absent.

Counts: api-and-contract 3, automate 4, bug 4, check-selection 12, deep-look 3, exploration 3, impact-analysis 4, levels 4, manual-pass 4, questions-to-person 4, red-analysis 4, regression 3, report 4, requirements 4, stand 4, test-case 7, test-code 4, test-data 4, test-design 4, test-doubles 4; total 87 on 20 pages (by hand count of this file; the DoD command is the counting carrier).

## Mapping

Old items numbered in file order between the two markers; "body" rows are the questions of the section "Self-check before you finish" in the page body, numbered in file order. Nothing is dropped; every merge and split is named.

| page | old | first six words | new | note |
|---|---|---|---|---|
| api-and-contract | 1 | For each changed operation, did you | #1 | Weak lines of old 4 attached |
| api-and-contract | 2 | Does each expected answer come from | #2 | |
| api-and-contract | 3 | Is each change to an interface | #3 | |
| api-and-contract | 4 | Weak: an access rule checked with | #1 | merge: graded action is the list walk (rule 9) |
| automate | 1 | Will each test run many times | #1 | |
| automate | 2 | Has every other check its disposition | #2 | |
| automate | 3 | Does each check that substitutes a | #3 | |
| automate | 4 | With no working test base, was | #4 | rule 6: no approval, asked |
| bug | 1 | Could a stranger replay it from | #1 | |
| bug | 2 | Is the damage said as who | #2 | |
| bug | 3 | Verifying a fix: does a confirmed | #3 | |
| bug | 4 | Is it still a draft, nothing | #4 | rule 6: proposal |
| check-selection | 1 | Ask each question under Self-check before | #1-#12 | pointer: replaced by the body questions; its three "ask instead" questions merged into #4, #5, #12 |
| check-selection | 2 | Enough for a check: a Then | #2 | merge: Enough/Weak attached to the planting action |
| check-selection | body 1 | Does every sentence, field and branch | #1 | |
| check-selection | body 2 | Seed the defect: plant the defect | #2, #3 | split: planting (#2); reachability, permission, data, no double (#3) |
| check-selection | body 3 | Are cases one branch apart merged | #4 | "as the levels page asks" inlined (rule 4) |
| check-selection | body 4 | Does each technique the plan declares | #5 | "test-design page" reference removed (rule 4) |
| check-selection | body 5 | Is every Given the stand may | #6 | "stand" -> running copy (rule 2) |
| check-selection | body 6 | Is a Then contradicted by another | #7, #8 | split: contradiction (#7); response field (#8) |
| check-selection | body 7 | Does a Then answer its own | #9 | "server-written values rule" inlined (rule 4) |
| check-selection | body 8 | Did you steer by the stand's | #10 | |
| check-selection | body 9 | Was a doubt (an open question, | #11 | |
| check-selection | body 10 | Follow one requirement end to end: | #12 | "by default the riskiest" added (rule 5) |
| deep-look | 1 | Did each attempt break the flow | #1 | example made medium-free (reload -> interruption, repeat, second actor) |
| deep-look | 2 | Is each look a row made | #2 | |
| deep-look | 3 | Are what slowed or blocked you | #3 | |
| exploration | 1 | Is each look a row made | #1 | |
| exploration | 2 | Is every place you opened answered, | #2 | |
| exploration | 3 | Did you say whether it starts, | #3 | |
| impact-analysis | 1 | Ask each question under Self-check before | #1-#3 | pointer: replaced by the body questions |
| impact-analysis | 2 | Enough evidence for a place: a | #1 | merge: Enough/Weak attached to the evidence action |
| impact-analysis | 3 | Does "touches nothing else" give its | #4 | |
| impact-analysis | body 1 | Is each behaviour change listed, and | #1 | "the way a person sees it" -> a user or a calling system (rule 2) |
| impact-analysis | body 2 | Is every key flow the change | #2 | |
| impact-analysis | body 3 | Did each difference between what was | #3 | |
| levels | 1 | Does each check sit at the | #1 | |
| levels | 2 | Is each level word of the | #2 | |
| levels | 3 | Was a level the project lacks | #3 | |
| levels | 4 | Are checks that differ by one | #4 | |
| manual-pass | 1 | Does every verdict quote a capture | #1 | |
| manual-pass | 2 | Is every oddity met on the | #2 | |
| manual-pass | 3 | Was a message a person must | #3 | rule 8: whole life; any medium |
| manual-pass | 4 | Is anything reported as checked that | #4 | |
| questions-to-person | 1 | Could the sources, the product, the | #1 | |
| questions-to-person | 2 | Is it asked once, in the | #2 | "she" -> the person |
| questions-to-person | 3 | Did the work go on past | #3 | |
| questions-to-person | 4 | Is any factory word, unexplained id | #4 | |
| red-analysis | 1 | Does each red's root cause name | #1 | |
| red-analysis | 2 | Did you look at each product | #2 | |
| red-analysis | 3 | Do reds with one cause stand | #3 | |
| red-analysis | 4 | Is each change to a red's | #4 | |
| regression | 1 | Does each place on the list | #1 | "needs of a stand" -> needs to run (rule 2) |
| regression | 2 | Is "no regression" given with its | #2 | |
| regression | 3 | On a run: does it name | #3 | |
| report | 1 | Does the answer come first, then | #1 | |
| report | 2 | Can each claim point to its | #2 | |
| report | 3 | Is anything unknown shown as passed, | #3 | |
| report | 4 | Would a reader who never saw | #4 | |
| requirements | 1 | Has every source you found its | #1 | |
| requirements | 2 | Is each requirement one verifiable statement, | #2 | |
| requirements | 3 | Did each contradiction between sources (both | #3 | |
| requirements | 4 | Did any expected value come from | #4 | Enough/Weak kept inside |
| stand | 1 | Before step 1, do you know | #1 | "step 1" -> before the first check; stand -> running copy |
| stand | 2 | Does each block name its owner | #2 | |
| stand | 3 | Was each red told from a | #3 | |
| stand | 4 | If you used another stand than | #4 | |
| test-case | 1 | Ask each question under Self-check before | #1-#7 | pointer: replaced by the body questions |
| test-case | 2 | Read each case as someone who | #1 | merge with body 1 (already an action, form aligned) |
| test-case | body 1 | Could someone who did not write | #1 | "screen" -> entry point (rule 2) |
| test-case | body 2 | Is each step reachable from the | #2 | |
| test-case | body 3 | Is each obligation's Then observed by | #3 | |
| test-case | body 4 | Does the case carry its check's | #4 | |
| test-case | body 5 | Is any expected result filled in | #5 | |
| test-case | body 6 | Smells: a precondition written as a | #6, #7 | split: structure smells (#6), wording smells (#7) |
| test-code | 1 | Would each test go red on | #1 | the brief's example turn |
| test-code | 2 | Does it see something no lower | #2 | |
| test-code | 3 | Was an existing test looked for | #3 | |
| test-code | 4 | Is anything reported as run that | #4 | |
| test-data | 1 | Does each check run on data | #1 | "guessed id" -> guessed key (no data store assumed) |
| test-data | 2 | Is any production id, environment constant, | #2 | rule 7: place, never value |
| test-data | 3 | Does cleanup delete only the ids | #3 | |
| test-data | 4 | Do created names follow the project's | #4 | |
| test-design | 1 | Does each technique you used name | #1 | |
| test-design | 2 | Is each edge of an ordered | #2 | |
| test-design | 3 | Is each invalid value tried on | #3 | |
| test-design | 4 | Have you said what the techniques | #4 | |
| test-doubles | 1 | Does each double give the reason | #1 | |
| test-doubles | 2 | Does each answer it gives name | #2 | |
| test-doubles | 3 | Change one answer of the double: | #3 | already an action, form aligned; restore added |
| test-doubles | 4 | Does each result say which sides | #4 | |

Old 72 items: 3 pointer lines replaced by 19 body questions; 4 Enough/Weak lines merged into the action they grade (api-and-contract 4, check-selection 2, impact-analysis 2, and requirements 4 kept inside its own item); test-case old 2 merged into #1; splits in check-selection body 2 and 6, test-case body 6. Result 87 lines.

## Forks (questions to the Lead; none decided here)

- F1. Outcome wording per line or in the head. Each line now names what to record and, where its subject can be absent, the tail "None in the work: not applicable"; the four outcomes (done, not applicable, unavailable, asked) are stated once in the head, not in each line. Options: (a) head carries the four outcomes, lines carry their own condition and record (recommended: keeps lines under about 350 characters; the hand-over command prints the head with every card); (b) every line spells all four outcomes (about 100 more characters a line, 87 lines). Rule 4 (each item read alone) leans to (b); the size cap leans to (a).
- F2. Verb first versus condition first. The brief's form asks for a line starting with a verb; rule 1 writes "If the work has X, ...". I put the verb first and the condition into the object ("each X the work has") plus the not-applicable tail. Options: (a) verb first, condition embedded (recommended, as drafted); (b) "If the work has X," first on the lines that need it.
- F3. Head lines. The plan rewrites `self_check_open`, `self_check_close` and `self_check_entry` for actions; the brief does not ask for them. Proposed text for the builder (not part of the counted items): open "Do these to your finished work before you pass it on, whatever asked for it; each ends in one outcome you record: done (where the evidence is), not applicable (why, what you looked at), unavailable (why, what would answer it) or asked (the question put)."; close "An action you could not carry out is recorded unavailable or asked, with why; it never counts as done." Options: (a) take these into node 1 (recommended); (b) leave the heads to a later card.
- F4. Readable-time default in manual-pass#3. The page body gives no number for "the time a person needs to read and act on it", and the brief forbids inventing beyond the nine rules. Options: (a) no number, as drafted (recommended: the body owns the measure); (b) a default such as "by default at least 5 seconds", which would be a new rule the owner has to give.
- F5. Line count. check-selection grows from 2 to 12 lines and test-case from 2 to 7 (the body questions become items, per plan revision 2 F1). The experiment's card per action grows accordingly (check-selection card about 3.5 KB). Options: (a) keep all 12 (recommended: every rule that matters is an item, W-578PGG as quoted in the architect answer); (b) merge to about 6 at the cost of longer lines over 350 characters.
- F6. Body sections. After the move the body sections "Self-check before you finish" of check-selection, test-case and impact-analysis duplicate the items. Plan revision 2 F1 says the body points to How checked; the brief's non-goal says page bodies are not rewritten. Options: (a) the builder of node 1 deletes those three body sections and leaves a pointer (recommended; owner of the zone: node 1); (b) keep the bodies, accepting two homes of one rule.
- F7. Length over the "about 350" form. stand#4, api-and-contract#1 and check-selection#2 run to about 370-400 characters because they carry an attached Weak/Enough line or a long condition list. Options: (a) accept (recommended: splitting would separate a grade from its action, rule 9); (b) split stand#4 into two lines.

Small choices closed by the designer (no design weight):
- "stand" in lines is written "running copy of the product"; the page id `stand` is unchanged.
- "id" of a record is written "key" where no data store is implied.
- Restore steps are added wherever an action alters the product or a double for a check (check-selection#2, test-code#1, test-doubles#3).

## Readers of the data this draft feeds (for the later node 1; this draft changes no file)

- factory/craft/*.md self-check sections: read by `factory/tools/pages_check/selfcheck.go` (needs a bullet line between the markers and no internal reference matched by its `internalReference` pattern; read here: no line of the draft carries such a token, by reading) -- unchanged rule, the lines change in node 1.
- `factory/data/craft-pages.yaml` keys `self_check_open`, `self_check_close`, `self_check_entry`: read by pages_check and the How checked generator -- changes in node 1 (fork F3).
- Critic criteria (`critic_criteria`, How checked block): reads each self-check line as a criterion -- unchanged mechanism, new text.
- Grep for `self_check_open|SelfCheckQuestions|self_check_entry` over the repo, case-insensitive: 13 files, of them one code file (`factory/tools/pages_check/selfcheck.go`) and one data file (`factory/data/craft-pages.yaml`); the rest are forge specs, reviews, recon and journals. Positive control: the same Grep found the known key in craft-pages.yaml. The full readers list over `READER_ROOTS` is the Lead's, with a shell (estimate, not verified).

## Trail

Read beyond `given`: factory/craft/*.md self-check and "Self-check before you finish" sections of all 20 pages by Grep; body lines of check-selection (server-written values, walked path), manual-pass (message read by a person), red-analysis (readings, neighbours), stand (safe to break, busy stand); `factory/tools/pages_check/selfcheck.go` (internal reference pattern, bullet check); forge/specs/20261215-free-road-architect-answer.md sections 3-6. Not read: measure/ (non-goal).

Measured by the designer: old item count per page by reading the Grep output between the markers: api-and-contract 4, automate 4, bug 4, check-selection 2, deep-look 3, exploration 3, impact-analysis 3, levels 4, manual-pass 4, questions-to-person 4, red-analysis 4, regression 3, report 4, requirements 4, stand 4, test-case 2, test-code 4, test-data 4, test-design 4, test-doubles 4; total 72, equal to the Lead's fact. Body questions: check-selection 10, test-case 6, impact-analysis 3.

similar: the critic criteria lines under "Where your work has a critic" (common to all pages) are also partly questions-free imperatives already; the "How checked" generated lines repeat the old self-check wording in critic form (for example manual-pass "a message shown to a person is judged as read") and will drift from the new actions unless node 1 regenerates them.
friction: the brief's FORM (verb first) and rule 1 ("If the work has X") pull in opposite directions (fork F2); no shell, so the DoD command was not run here -- the line form was checked by reading.
