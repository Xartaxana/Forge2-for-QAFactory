# Spec: the test design techniques craft page (t-10119PKP, designer draft r0)

Brief: forge/specs/20261211-test-design-page-plan.md (v1, owner yes W-506PKP; decision W-505PKP). Recon t-10117PKP, t-10118PKP. Text in A-D is English ASCII, LF. Every OLD quote below hit once in its file before this draft (trail).

designer: this file (draft for Lead acceptance)
manifest-skip: none

## 1. Scope, nodes, invariants, variety

Goal: each test design technique is defined once, on the new page `factory/craft/test-design.md`; the pages that defined one keep a one-line pointer and their own use; the page reaches every stage set whose pages point to it.

Nodes (disjoint owns; one PR; N2's spec edits naming the page land in the commit that adds it or after -- A26 ORDER: no set names an absent page):
- N1 page and index. owns: /home/user/Forge2-for-QAFactory/factory/craft/test-design.md (new), /home/user/Forge2-for-QAFactory/factory/data/craft-pages.yaml, /home/user/Forge2-for-QAFactory/forge/specs/20261125-forge2-light-factory-spec-part2b.md (C2-1 map line). Text: A, C, D2.
- N2 five pages and sets. owns: /home/user/Forge2-for-QAFactory/factory/craft/{check-selection,requirements,deep-look,test-code,exploration}.md, /home/user/Forge2-for-QAFactory/forge/specs/20261125-forge2-light-factory-spec-part3.md (C3-2), /home/user/Forge2-for-QAFactory/forge/specs/20261126-forge2-light-factory-spec-part6.md (A26 C3-2 line). Text: B, D1, D3.
- N3 witness (the page critic, plan phase 4). owns: scratchpad/<task>-1/ only; produces the witness output over E.

DoD (each node): each OLD hits once with `grep -F` before the edit, 0 after; each E `present` key hits; craft-pages.yaml parses as JSON, 15 rows, ids unique (N1); no byte > 0x7F, no CR in a touched factory file; `wc -c factory/craft/*.md` before/after in the report. Invariants -> check: one home per rule (BOOT 2) -> E global counts; a path a role needs is given to it (RULES Contracts) -> D1/D3 sets hold the page wherever a page points to it; producer and readers in one commit (RULES Continuity) -> one PR, ORDER; every form a default (RULES Universality) -> E `read it fresh at each use`; expectation never from code (P20) -> E `never from what the code happens to do`; no id or forge reference in a page (W-496PKP) -> E `absent_re`; every-stage text added tersely (RULES Writing factory code) -> sizes reported.; AR-8 (context hands the stage its pages) -> D1/D3; AR-10 (every check in the stage's page before work) -> the row's criteria judge plan and tests, both sets hold the page (D1); base 630788d carries origin/main 4b44fcb: yes

test: (strongest first) witness over E, all touched files (N3) | expected from: this spec E, plan success 1-2. The live role run (plan phase 5) is outside this spec.

Checks added: E keys -- data (the witness), presence; the row's critic criteria (C) -- judgment (G3/G4 critic, accepted by the Lead), judgment (P27). Direction of error (advice to gate): toward a finding answered in a round; no code reads the page. Adversarial: two invalid values in one case as two attempts -> no finding; an edge on an enum -> finding; techniques with no occasion -> finding; table columns dropped unnamed -> finding.

Variety walk (frame 1): axes 1-11 and 13: variety: none -- techniques read no language, surface, runner, readiness, source route, destination, stand, host, stop, document language, grouping or onboarding state; examples (web, API) are marked a start. Axis 12: functional craft by explicit request (W-505PKP); the non-functional pages (L-409PKP) will point here.

project differs: a project's own technique list, checklist or test-idea catalogue -> its practice, found by the performer, read fresh at each use, each handed entry given an outcome; one against testing logic -> a question with the reason (A, How to use); the page's technique set and form -> n/a -- package-internal craft; examples -> a start, never a list (W-498PKP).
free agent: no -- a free agent has no such page; the page adds occasions, coverage rules, blind spots and mistakes a free agent tends to make (edges copied from text, several invalid values in one submit: survey section 4; `estimate, not verified` until plan phase 5).

Contradictions noticed in the brief:
- K1 "deep-look is in no set" (plan, recon Q3): A26 (part6) amends C3-2 with deep-look in `tests`, `reds` and the `explore` row; amends are read beside the card. -> F1.
- K2 "`test-case` dangles": A32 owns `test-case.md` and its row (TC-1a), unbuilt; what dangles is red-analysis sending the analyst to a page `reds` lacks. -> F2.
- K3 recon Q4 "needs an amend id": rows `exploration`, `regression` have `"statements": []` ("no digest row" in C2-1's map). -> F3.
- K4 brief "`Not generated yet.`": the pages' line is `Not generated yet: the rules your work is checked against will be listed here.`; A uses it.
- K5 plan success 1 "state transitions 3 -> 1": test-code's mention is a code pattern. -> F5.
- K6 plan "sets plan, cases and tests": requirements (`sources`) and deep-look (`reds`, `explore`) point to the page too. -> F6.
- K7 plan Price "reading does not grow": the sizes estimate growth per set. Reported.

## A. factory/craft/test-design.md (whole file, N1)

```
# Test design: choose the examples by technique, for a reason the story gives

## Outcome

Every example a check, a case, a test or a live try uses was chosen for a reason the story or the product gives. Each technique used names its occasion in the story; each class the story touches has an example or is set aside with a reason; each edge of an ordered range is taken with its three values or left with a reason; each invalid value is tried on its own; what the techniques used leave out is said. The techniques are prompts for judgment, never a list to finish.

## Craft

### How to use the techniques

- A technique earns its place by an occasion in the story: a range, a set of classes, combined conditions, a status, options that combine, an object with operations, a flow, a claim, an area that broke before. Name the occasion; a technique with no occasion is not used. Covering the list of techniques is never a goal, and neither is coverage of the code: it cannot see a requirement nobody implemented.
- Each technique says when it pays, its rule, what it misses and its common mistake. Combine them: one technique ruling your thinking is a blind spot.
- Any technique runs from a plan or while exploring, and each work uses it its own way: reading the requirements, what the text does not fix is a question; the plan chooses the examples, depth by risk; cases and tests take the values; a live run takes what to try next, where the product shows limits the text never named.
- Values come from the requirements and from the product itself (its field types, stored lengths, its own checks), never from a template and never from what the code happens to do.
- One invalid value per attempt: send each invalid value on its own, every other input valid, with its own assertion, so a first refusal never hides a missing second one; such attempts may live in one case. Valid classes may share one attempt when each outcome is observable and its failure distinguishable.
- The project's own technique list, checklist or test-idea catalogue is its practice: read it fresh at each use and follow it; each entry handed to you gets its outcome (used, or not applicable with why). A list that contradicts testing logic is asked about with the reason. A checklist stays short and grows from the bugs it missed.

### Equivalence classes

- Pays when inputs or outputs fall into groups the product treats alike: kinds of account, ranges of amounts, types of file, an empty, single or full result.
- Rule: one example per class that behaves differently, invalid classes included. Two inputs share a class only when the same Then holds for both; when a Then differs, split it. Inputs with the same steps that differ only in the value entered and expected are one check with a table of values.
- Misses: a bug inside a class at a value nobody chose; the edges between classes.
- Mistake: skipping the classes that end in an error message; classes drawn from the field's name, not from the outcome.

### Boundary values

- Pays when a class is an ordered range: a number, a length, a count, a date, a size, a position in a list.
- Rule: at each edge of the range, three values: just below, at and just above; name the class of each. Only an ordered range has edges: a set of names, a choice of kinds or the content of free text has classes, not edges. Edges and refusals are chosen by meaning and risk, not every edge of every field.
- Hidden edges: the edge the text names is one of several. Look for the product's own: the field's data type (the largest number it holds, a number that rolls over), the stored length (a column that cuts), time (a leap day, a month end, daylight saving, a far date), what the page checks against what the server checks, and what a system downstream accepts.
- Misses: a bug away from every edge; an edge nobody found.
- Mistake: an edge copied from a number in the text, plus and minus one, without learning the product's limits; edges on an unordered field; one fixed list of values for every field.

### Decision tables

- Pays when conditions combine and the combinations lead to different outcomes.
- Rule: write the table: each column is one combination, a branch of the requirement, with its outcome; an empty cell is a question, never a guess. The plan keeps columns by risk and names the columns left out. For a changed condition joined by and/or, take a pair of examples per condition where only that condition flips and the outcome flips.
- Misses: a condition nobody listed; the order of events.
- Mistake: a column merged into another because its outcome looked alike; columns dropped without a name.

### State transitions and the order of events

- Pays where a status, a mode, a retry, a resume or two writers of one thing make the result depend on order.
- Rule: model it before choosing examples: the start state, the events, the transition conditions and the property that must hold. Take each allowed move, the forbidden moves and a move from the end state; enumerate the orders inside the model's bound with the shortest sequence that would show a failure; check the fitting sequences with the project's own means; say what the model enumerated and which combinations stayed outside it. Reading the requirements, each arrow is a requirement and each missing arrow a question.
- Misses: a state the model left out; the data inside a state.
- Mistake: every state visited but not every move; a model too coarse to tell which move failed.

### Settings with a few states

- Pays when the change touches a toggle, a switch or another setting.
- Rule: check the changed setting in every state it can take.
- Mistake: only the state the story's text shows; the off path is the one nobody tests.

### Combinations of options

- Pays when three or more independent options combine (a role, a state, a setting, a platform) and a failure can be told from a pass.
- Rule: cover every pair of values; say that combinations of three or more stay unchecked; for the factors judged risky raise the strength (triples and up), not the full product unless it is small.
- Misses: a bug that needs three values at once; dependencies between options.
- Mistake: pairs taken as complete; pairs used with two factors, known dependencies or no way to judge the result.

### Create, read, update, delete

- Pays for every object the story writes or shows.
- Rule: for each object, is each of the four operations said, and tried, by each role that may do it; the unsaid one is a branch or a question.
- Mistake: create checked, update and delete forgotten.

### The negative of every rule

- Pays for every "can" and every "must" in the sources.
- Rule: for each "can", who cannot and what they see; for each "must", what happens when it is not met.
- Mistake: the refusal assumed from the success path.

### Flows and usage scenarios

- Pays when the story is a sequence of steps toward a goal, or crosses features.
- Rule: the main flow, then each alternate and exception flow from the same start; an alternate the requirements name that no check walks is a gap. A usage scenario is a long route a person takes through several features, crossing their seams, where state built in one feature meets another; invent it from this product's features.
- Misses: one input in depth.
- Mistake: only the main flow walked.

### Claims

- Pays when the product says something about itself: the story, its help text, its messages, its documents.
- Rule: each claim is a candidate check; where a claim and the story disagree, ask, quoting both.

### Error guessing

- Pays as a complement to every other technique, most where the area broke before.
- Rule: from the area's earlier bugs, the check's hypothesis and the places below: the input that broke before, the forgotten refusal, the double submit.
- Mistake: guessing alone, with no technique that covers the rest.

### Where bugs hide (a start for every technique, never a list to finish)

- Edges of input: the field's limits and the classes its type allows: empty, one character, spaces only, a value with a separator, a pasted value, a multi-digit value typed one key at a time.
- Partial input: a field that goes to the server or redraws the page on each key loses what was typed: "12" becomes "1", or the focus leaves.
- Empty, many, repeated, reordered: nothing, one, a page and a half; the same action twice; the steps in another order.
- The interrupted operation: cancel halfway, reload or back in the middle of a save, a second click before the first answer, the back button after submit: the change lost, applied twice, or shown as saved when it was not.
- The state after an error: a form that kept or cleared what was typed, a half-saved record, a retry that creates a second one, a stale message.
- Failure of a dependency: each request the flow makes can fail; the other parts must still show and the person be told in words what is missing.
- State held before sign-in and merged on sign-in (a guest basket, a draft): lost or doubled at the merge.
- Permissions and roles: a new action is checked for the role that asked and forgotten for the others; the refusal path is the test; roles come from the requirements and the product, never from the code.
- Time: what "today" and "after" mean moves at midnight, month ends, time zones, daylight saving.
- Silent loss: a saved value quietly trimmed, a second record overwritten, a notification never sent. Read the stored state back, not the screen that confirmed it.
- A value entered in one place and shown or used in others: a list, an export, a message, another role's view.
- Seams between features: where changed code hands data to code it did not change, such as a new field the old consumer ignores or a format the reader does not expect; two features nobody walked together.
- Shared mutable state: caches, singletons, counters, a record two screens edit; the bug appears only when two paths touch it.
- Concurrency and order: double submit, two tabs, a retry after a timeout, a background job racing the request.
- Migrations and old data: records written before the change meet the new code.
- Flags and configuration: each switch doubles the paths and the off path is the one nobody tests.
- The second time and the undo: running the flow twice, or undoing it, finds idempotency and cleanup bugs.
- What the flow leaves behind: data it creates (a draft, a file, a scheduled job) and never removes grows until a limit trips.
- Counts computed twice: totals, percentages and page counts built in two places drift apart by one.

## How checked

Not generated yet: the rules your work is checked against will be listed here.

## Examples

A made-up seat-booking form: 1 to 8 seats per booking, a seat class (economy, business, first), members and guests, a sale flag. The examples are a start, never a list.

- Boundary values. Weak: "seats 8 and 9." Good: "Seats is an ordered range 1 to 8: 0, 1, 2 and 7, 8, 9, each its own attempt with the rest valid. Hidden edge: the page caps the field at 8 and the API takes any number, so 9 and 99999 go to the API too: a page check is not a server check."
- Classes, not edges: "Seat class has three classes and no order: one booking each, and one unknown class sent to the API."
- One invalid value per attempt. Weak: "0 seats, an empty name and a past date in one submit: refused." The first refusal hides whether the other two are checked at all. Good: three attempts, each with one invalid value and the rest valid, each with its own expected refusal.
- A decision table: member or guest, total over 100 or not, sale or not: eight columns. The plan keeps the four where a discount applies or must be refused and names the four left out, with why: no discount rule reaches them.
- A state model: a booking is held, paid or cancelled. Allowed: held to paid, held to cancelled, paid to cancelled with a refund. Forbidden: pay a cancelled booking. From the end state: cancel it again. Outside the model, named and not checked: two tabs paying one held booking.
```

## B. The other pages: old/new pairs (N2)

Form: OLD is verbatim (in a double-backtick span, the text between the outer spaces). OLD SPAN: whole lines from the line starting with its first quote to the line starting with its last quote, both included, blank lines between included. REMOVE LINES: each whole line starting with a quote, each quote unique on its page. Untouched text stays byte-identical.

### Pair b1: check-selection.md, section Techniques

OLD SPAN: from `Choose examples by consequential outcomes: equivalence classes and boundaries first` to `- Error guessing: from the area's earlier bugs and the hypothesis:`
NEW:
```
The techniques of choosing examples are defined once on the `test-design` page, each with its occasion, its rule, what it misses and its common mistake. Here they choose the plan's examples.

- Choose examples by consequential outcomes: classes and edges first, meaningful combinations where conditions interact, deeper passes where a signal justifies them. Each technique the plan uses names its occasion in the story and the requirement it serves. An economical check with equivalent evidence is accepted; there is no prescribed number of inputs or cases.
- Depth follows risk: at critical depth take each technique the story gives an occasion for by its full rule; at normal and low depth take fewer examples, by the rule each technique gives for that, and say which were left and why.
```
(The bullets from `- One requirement per Then` to the section's end stay.)

### Pair b2: check-selection.md, section Where bugs hide

OLD: `### Where bugs hide (look for each while planning)`
NEW:
```
### Where bugs hide at planning

The places where bugs hide are listed once on the `test-design` page; look for each of them while planning. What some of them ask of a plan:
```
REMOVE LINES (13): `- Edges of input:`, `- Empty, many, repeated, reordered:`, `- The interrupted operation:`, `- Silent loss:`, `- Seams between features:`, `- Shared mutable state:`, `- Concurrency and order:`, `- Failure of a dependency:`, `- Migrations and old data:`, `- Flags and configuration:`, `- The second time and the undo:`, `- What the flow leaves behind:`, `- Counts computed twice:`.
OLD: `A new action is checked for the role that asked and forgotten for the others: check an access rule` NEW: `Check an access rule`
OLD (with the space before it): `` Time moves what "today" and "after" mean: midnight, month ends, time zones, daylight saving. `` NEW: nothing.
(Focus and partial input, Shared data, Order between checks, Look-alike outcomes, The changed branches, Appearance, A norm row stay.)

### Pair b3: check-selection.md, Self-check

OLD: `- Does the plan's declared technique show up in the data? Where a requirement has a limit, is there a check at it and beyond it; where it has classes, one of each?`
NEW: `` - Does the plan's declared technique show up in the data, by its rule on the `test-design` page: an ordered range with its three values at each edge, one example per class, each invalid value on its own? ``

### Pair b4: requirements.md, section Techniques

OLD SPAN: from `- Equivalence partitioning: split each input and condition into classes` to `- State transitions: for anything with statuses list states,`
NEW: `` - The techniques of choosing examples are defined on the `test-design` page. Read the text with each that fits: every class is a branch with its own expected result; an edge, a combination of conditions, a state's move or an operation on an object that the text does not fix is a branch or a question, never a guess; for each "can" ask who cannot, for each "must" what happens when it is not met. ``
REMOVE LINES (F4 (a)): `- Create, read, update, delete per object:`, `- The negative of every rule:`.
(The heading and Cause and effect, Requirement smells, Say it as a user story, A criterion written as one example, Work an example by hand stay.)

### Pair b5: deep-look.md, Craft, boundary bullet

OLD: `- Boundary values come from the field's ordered range in the requirements: one value inside, one at the limit, one beyond. Empty, long, pasted, zero and negative values are other classes: take those that fit the field's type. Where the requirements give no limit, ask, and try the values the field's type suggests. A silent clamp and a refusal in words are different behaviours: the oracle decides, never what the code happens to do.`
NEW: `` - Edges and classes are chosen as the `test-design` page says, one invalid value per attempt. A live run shows the product's own limits: a field that stops taking keys, a silent clamp, a value cut on save, a server answer that differs from the page's own check. Where the requirements give no limit, ask, and try the values the field's type suggests. A silent clamp and a refusal in words are different behaviours: the oracle decides, never what the code happens to do. ``

### Pair b6: deep-look.md, Craft, mission bullet (inside the line)

OLD: `Besides the mission, a usage scenario may lead the look: a long route a person takes through several features, crossing their seams, where state built in one feature meets another.`
NEW: `` Besides the mission, a usage scenario (the `test-design` page says what one is) may lead the look. ``

### Pair b7: deep-look.md, the live-flow list

OLD SPAN: from `Where bugs hide in a live flow, one place each:` to `- A value that is entered in one place and shown or used in others:` (the Error messages bullet after it stays).
NEW:
```
Where bugs hide in a live flow: the places are listed once on the `test-design` page; in a live run, look for each of them this way:
- A field whose value goes to the server on every change (a quantity, an amount): setting the whole value at once hides the loss; key it one character at a time, reading the value and the focus after each.
- A dependency that fails: one error boundary around the whole page takes it all down; set up the broken answer before the action, as above.
- Reload or back in the middle of a save: reload right after the action that saves.
- State held before sign-in and merged on sign-in: build it as a guest and sign in through the page, once plain and once with the merge request failing, then compare what the account holds with what you built. A merge that fails while the sign-in still says success loses the person's state without a word: a defect of impact even when no requirement names the merge.
- A value you entered: follow it to the places that later show or use it and compare.
- Two paths at once and the second time: two tabs, a double submit, a retry after a timeout; then run the flow twice, and undo it.
```

### Pair b8: deep-look.md, Examples

OLD: `- Keyed input: type 12 one character at a time, erase the whole value, paste it, type past the limit, try 0 and -1. The value is kept whole, focus stays, and a refusal is in words.`
NEW: `- Keyed input, each its own attempt from the same start: type 12 one character at a time; erase the whole value; paste it; type past the limit; try 0; try -1. Each time the value is kept whole, focus stays, and a refusal is in words.`

### Pair b9: test-code.md, Craft (a bullet inserted)

OLD: `- Each value an assertion depends on is set or named in the test itself; builders and fixtures supply only what no assertion reads.`
NEW (two lines):
```
- The values a test takes come from its check and the `test-design` page: at an edge of an ordered range its three values, each invalid value in its own case with the rest valid; several values through one setup and action are one parametrised test, as above.
- Each value an assertion depends on is set or named in the test itself; builders and fixtures supply only what no assertion reads.
```

### Pair b10: test-code.md, Examples (the edge shown whole)

OLD: `One setup and action, three cases, one parametrised test; each parameter id names its case, the count is asserted before unpacking, and the refusal check carries a control (a profile form whose display name has a length limit):`
NEW: `One setup and action, four cases, one parametrised test; each parameter id names its case, the count is asserted before unpacking, and the refusal check carries a control (a profile form whose display name takes 1 to 40 characters; the upper edge's three values and the empty class are shown):`
OLD: `    pytest.param("a" * 40, "accepted",  id="limit"),`
NEW (two lines):
```
    pytest.param("a" * 39, "accepted",  id="limit-minus-one"),
    pytest.param("a" * 40, "accepted",  id="limit"),
```

### Pair b11: exploration.md, Craft (inside the first bullet)

OLD: `` Test-design techniques and perturbations are not used here: they belong to the `deep-look` page. ``
NEW: `` Test-design techniques and perturbations are not used here: they belong to the `test-design` and `deep-look` pages. ``

Unchanged, answered (siblings axis 1, recon Q1): red-analysis (Look around uses neighbours, defines nothing; its `test-case` sentence: F2), bug (input shrinking, not a selection technique), manual-pass ("vary the start", shared with deep-look and red-analysis: an analog reported, another zone), report (names techniques used), levels and automate ("boundary" = execution or contract boundary).; requirements, Techniques for sources (Error guessing from history says where to search the area's earlier bugs while sources are collected, a reading use; Risk-based selection is reading depth, not a choice of examples); levels (its Merge example applies its own merge rule)

## C. craft-pages.yaml row (N1)

Insert after the `check-selection` row, in the neighbours' JSON form:
```
    {
      "id": "test-design",
      "file": "factory/craft/test-design.md",
      "title": "Test design: choose the examples by technique, for a reason the story gives",
      "stages": [],
      "statements": [],
      "critic_criteria": [
        "each technique a plan, case or test uses names its occasion in the story; a technique with no occasion, or a list of techniques covered for its own sake, is a finding",
        "a boundary check stands on an ordered range only, with the values just below, at and just above each edge it takes; an edge copied from the text with no look for the product's own limits is a note",
        "each invalid value is tried on its own, every other input valid; two invalid values in one attempt is a finding",
        "the decision-table columns the plan left out are named"
      ],
      "seeded_set": null
    },
```
`statements: []`: F3 (a). `stages: []` as all 14 rows (C2-1). `seeded_set: null`: S2.

## D. Spec edits

### Edit d1: part3, C3-2 (N2)

- OLD `| requirements, questions | G1.1-G1.4, D2` NEW `| requirements, questions, test-design | G1.1-G1.4, D2`
- OLD `| requirements, check-selection, levels, automate, regression, questions | G3.1-G3.5` NEW `| requirements, check-selection, test-design, levels, automate, regression, questions | G3.1-G3.5`
- OLD `| test-case, test-code, manual-pass, exploration, automate, questions, stand | G4.1` NEW `| test-case, test-design, test-code, manual-pass, exploration, automate, questions, stand | G4.1`
- OLD `| red-analysis, bug, questions, stand | G5.1` NEW `| red-analysis, bug, test-design, test-case, questions, stand | G5.1` (F2 (a))
- OLD `the thin pass's values: A27.` NEW `` the thin pass's values: A27; the `test-design` page in each set whose pages point to it for a technique (with A26's `explore` row), and `test-case` in `reds`, where the analyst writes cases (A26 STAGE 5; page by A32 TC-1a): W-505PKP; a set naming a page lands with the page or after it. ``

Deep-look's placement: no edit; A26 holds it (F1 (a)).

### Edit d2: part2b, C2-1 statement map (N1)

After the line `  - deep-look (C2-4, A26): refs:A20` insert: ``   - test-design (W-505PKP): no digest row; the techniques of `requirements`, `check-selection` and `deep-look` moved to one page `` (two leading spaces).

### Edit d3: part6, A26's C3-2 line (N2)

OLD `` the launch row `explore` (A36) = exploration, deep-look; `` NEW `` the launch row `explore` (A36) = exploration, deep-look, test-design (W-505PKP); ``

## E. Acceptance keys (witness, N3)

`present`: lowercase substring of the lowercased file; `gone`: exact case-sensitive substring absent; `absent_re`: Python regex, no match. Every touched factory file ASCII only, no CR. Global counts: `grep -ciE` over factory/craft/*.md.

```json
{
 "factory/craft/test-design.md": {
  "headings_in_order": [
   "## Outcome",
   "## Craft",
   "## How checked",
   "## Examples"
  ],
  "present": [
   "not generated yet: the rules your work is checked against will be listed here.",
   "just below, at and just above",
   "only an ordered range has edges",
   "what the page checks against what the server checks",
   "one invalid value per attempt",
   "names the columns left out",
   "a move from the end state",
   "cover every pair of values",
   "read it fresh at each use",
   "never from what the code happens to do",
   "never a list to finish",
   "counts computed twice",
   "a usage scenario is a long route",
   "compare them.",
   "check what is left once the flow ends",
   "- misses: what the product never claims.",
   "what each value must give comes from the requirements"
  ],
  "absent_re": [
   "[A-Z]+-[0-9]+",
   "forge/",
   "amend:"
  ]
 },
 "factory/craft/check-selection.md": {
  "present": [
   "defined once on the `test-design` page",
   "depth follows risk",
   "### where bugs hide at planning",
   "check an access rule per role",
   "- focus and partial input:",
   "the changed branches of the diff",
   "by its rule on the `test-design` page, and does each name its occasion",
   "the negative twin"
  ],
  "gone": [
   "Boundary value analysis:",
   "Equivalence partitioning:",
   "State transitions: for anything",
   "one partition per column the plan kept",
   "Pairwise: for options",
   "Use-case flows:",
   "Error guessing: from",
   "(see invalid values below)",
   "- Edges of input:",
   "- Seams between features:",
   "- Migrations and old data:",
   "Time moves what",
   "forgotten for the others: check",
   "a check at it and beyond it",
   "(look for each while planning)",
   "redraws the page on each key",
   "by the rule each technique gives",
   "A boundary the text is silent on"
  ]
 },
 "factory/craft/requirements.md": {
  "present": [
   "defined on the `test-design` page",
   "the text does not fix is a branch or a question",
   "- cause and effect:",
   "- work an example by hand:",
   "- limits and cases nobody wrote:"
  ],
  "gone": [
   "- Equivalence partitioning:",
   "at and just beyond each edge",
   "each column is a branch",
   "- State transitions:",
   "- Create, read, update, delete per object:",
   "- The negative of every rule:"
  ]
 },
 "factory/craft/deep-look.md": {
  "present": [
   "as the `test-design` page says, one invalid value per attempt",
   "a silent clamp and a refusal in words",
   "the places are listed once on the `test-design` page",
   "key it one character at a time",
   "each its own attempt from the same start",
   "- error messages: bring up each error message"
  ],
  "gone": [
   "one value inside, one at the limit, one beyond",
   "try 0 and -1. The value",
   "- Seams between features:",
   "- Shared mutable state:",
   "- Counts computed twice:",
   "may lead the look: a long route"
  ]
 },
 "factory/craft/test-code.md": {
  "present": [
   "id=\"limit-minus-one\"",
   "six cases, one parametrised test",
   "come from its check, which chose them by the `test-design` page",
   "a transition table with one executor",
   "id=\"lower-limit-plus-one\""
  ],
  "gone": [
   "One setup and action, three cases"
  ]
 },
 "factory/craft/exploration.md": {
  "present": [
   "belong to the `test-design` and `deep-look` pages"
  ],
  "gone": [
   "belong to the `deep-look` page."
  ]
 },
 "factory/data/craft-pages.yaml": {
  "json": {
   "pages": 15,
   "row": {
    "id": "test-design",
    "file": "factory/craft/test-design.md",
    "stages": [],
    "statements": [],
    "seeded_set": null
   }
  }
 },
 "forge/specs/20261125-forge2-light-factory-spec-part3.md": {
  "present": [
   "| requirements, questions, test-design |",
   "| requirements, check-selection, test-design,",
   "| test-case, test-design, test-code,",
   "| red-analysis, bug, test-design, test-case, questions, stand |",
   "the `test-design` page in each set"
  ],
  "gone": [
   "| requirements, questions | G1.1",
   "| requirements, check-selection, levels,",
   "| test-case, test-code,",
   "| red-analysis, bug, questions, stand |"
  ]
 },
 "forge/specs/20261126-forge2-light-factory-spec-part6.md": {
  "present": [
   "= exploration, deep-look, test-design (w-505pkp);"
  ],
  "gone": [
   "(A36) = exploration, deep-look;"
  ]
 },
 "forge/specs/20261125-forge2-light-factory-spec-part2b.md": {
  "present": [
   "- test-design (w-505pkp): no digest row"
  ]
 },
 "global_counts": {
  "boundary value": {
   "test-design.md": ">=1",
   "others": 0
  },
  "decision table": {
   "test-design.md": ">=1",
   "others": 0
  },
  "state transition": {
   "test-design.md": ">=1",
   "test-code.md": 1,
   "others": 0
  },
  "just below, at and just above": {
   "test-design.md": 1,
   "others": 0
  }
 }
}
```

## Readers (Lead's list from `dispatch.py context --all`, each answered)

- check-selection (13), requirements (10), deep-look (8), test-code (7), exploration (11): specs (records); by C2-1/C3-2 `context.py`, `pages_check.py`, `critic.py`, C2-6 sets -- none built; content changes in N2, readers unchanged.
- craft-pages.yaml (27): `forge/tools/carry.py` reads only the file's presence (`CRAFT`) -- unchanged; `forge/tests/test_carry.py` asserts that note -- unchanged; `forge/mechanisms.json` describes the pages_check mechanism -- unchanged; `pages_check.py` (unbuilt) page<->row both ways -- holds, N1 lands both.
- spec part3 (20): C3-2's builders (`stages.yaml`, unbuilt) -- changes in N2 (D1); `forge/refs.json` names the file only -- unchanged.
- part6, part2b (not listed): Grep `spec-part6|spec-part3` over READER_ROOTS less RECORDS: 3 non-record hits (forge/FACTORY.md, forge/refs.json, worklist-rows); FACTORY.md has no craft-set line (control `craft`: 3 hits) -- unchanged.
- test-design.md (new): Grep `test-design` -i over READER_ROOTS less RECORDS: 2 hits, check-selection (phrase "test-design techniques", unchanged), exploration (B11); control `deep-look|craft-pages`, same shape: 3 non-factory hits. Future readers: `context.py` per D1, `pages_check.py`, G3/G4 critics; blind spot: page ids inside pages (the Grep covers it); L-409PKP pages will point here.

## Forks (questions; the draft follows each recommendation)

- F1 deep-look's placement (K1). (a) no C3-2 edit, A26 holds it [recommended: one home]; (b) fold A26's set lines into the C3-2 table and drop them from A26 (rewrites an accepted amend card).
- F2 `test-case` (K2). (a) keep the name (A32 builds page and row); add `test-case` to `reds`, where red-analysis sends the analyst and A26 STAGE 5 writes cases; ORDER holds it until the page lands [recommended]; (b) drop the sentence from red-analysis until A32 lands (a second edit later; the analyst loses the case form); (c) nothing (a page the set never hands; RULES Contracts).
- F3 the row's `statements` (K3). (a) `[]` plus the map line "no digest row" (D2), as `exploration`, `regression` [recommended]; (b) `amend:A32`: claims an id whose other rules live on four other pages; no row lists an amend id today.
- F4 create-read-update-delete and the negative of every rule. (a) move both to the page (they choose examples at plan, cases and live run; survey: CRUD, violate constraints), requirements keeps their reading use in its pointer [recommended]; (b) keep both on requirements (no duplicate today; the page lacks two techniques); (c) move cause and effect too (a reading device, like the three the brief keeps).
- F5 test-code's "a transition table with one executor" (K5). (a) stays, a test-code pattern; success 1 counts test-design and test-code [recommended]; (b) reword to drop the phrase (fits the count, changes nothing).
- F6 which sets (K6). (a) `sources`, `plan`, `tests`, `reds` and A26's `explore` row: every set holding a pointing page [recommended: a path a role needs is given to it]; (b) `plan`, `tests` only: requirements and deep-look keep their technique text, two homes back.
- F7 the where-bugs-hide split. (a) shared places on the page; check-selection keeps what a place asks of a plan, deep-look what it asks of a live run (B2, B7) [recommended: plan "a pointer and what is specific"]; (b) all on the page, both pages a pointer only.

## Small choices closed

- S1 OLD SPAN and REMOVE LINES by unique line starts (cap); each start checked unique.
- S2 `seeded_set: null` as the 14 rows (C2-6 K1 owed by all alike; no set built).
- S3 from the survey: "Claims" added (HTSM); flows and scenarios one entry; exploratory testing an approach; checklists as practice; code coverage no goal (ISTQB 4.3).
- S4 test-code's example shows the upper edge's three values (it taught two; Fix the class).
- S5 deep-look's keyed-input example split into separate attempts (recon Q2).
- S6 pointers name no technique (global counts measure definitions); row after `check-selection`; H1 equals the title.
- S7 the row's criteria omit the common "live assumption" line (the sets' other pages carry it).

## Sizes (estimate, not verified: no shell; `wc -c factory/craft/*.md` before and after)

Before -> after: check-selection ~24.5 -> ~19.5 KB; requirements ~19.5 -> ~18.8; deep-look ~8.6 -> ~6.9; test-code ~17.6 -> ~18.0; exploration ~4.3 -> ~4.3; test-design 0 -> ~12.5. Per set: `plan` about +7 KB, `tests` +13, `reds` +11, `sources` +12 (K7).

## Reading trail

Read whole: the brief; recon t-10117PKP, t-10118PKP; factory/craft check-selection, requirements, deep-look, test-code, exploration, red-analysis, manual-pass; craft-pages.yaml; factory/RULES.md; part3 C3-1 head and C3-2; part2b C2-1, C2-6; part6 A26 amends; part10 A32. Grep: BOOT.md provisions; frame Variety walk; siblings.md axis 1; owner-words W-505PKP, W-506PKP; refs digest A8, A12, A15, A20; `boundar|equivalen|transition|decision table` over factory/craft (23 lines); bug.md; `test-design` (16 files; 2 in READER_ROOTS less RECORDS); `deep-look` over forge (61; control); `test-case` in spec parts (5); carry.py, mechanisms.json, test_carry.py, dispatch.py READER_ROOTS. Every OLD, span start and remove-line start: Grep regex with escapes, one hit each (check-selection 5 + 13 + 2, requirements 4, deep-look 5 + 1, test-code 3, exploration 1, part3 5, part6 1, part2b 1). Not run: `wc -c` (no shell).

## Amendments from the plan critic t-10120PKP (applied by the Lead, 11.12.2026)
Review: forge/specs/reviews/20261211-test-design-spec-review.md. Findings 1-12 apply as written there (each OLD/NEW pair or inserted line); where a finding and sections A-D overlap, the finding wins. Finding 13: the 'Unchanged, answered' line gains the review's text; the 'vary the start' analog goes to the work list as its own record. Finding 14: section 1's invariants gain the review's text. Finding 15: applied to section E above. No architecture change: the Lead checks the fixes (COORDINATOR, Critic gate), no repeat plan critic.

## Lead's rulings (11.12.2026, owner asleep: decided by the Lead, until the owner's word)
F1 (a), F2 (a), F3 (a), F4 (a), F5 (a), F6 (a), F7 (a): each recommendation taken. Plan success 1 counts definitions on test-design and the pointing pages; test-code's transition-table pattern is a code pattern (F5), not a second definition.
