# Spec: the impact analysis craft page (t-10148PKP, designer draft r2)

Brief: Lead dispatch t-10148PKP; plan forge/specs/20261211-stage-task-and-pages-plan.md (index row 3; "now" list, W-518PKP). Recon: forge/specs/recon/20261211-t-10141PKP-impact-analysis-practice.md (digest A1-A16). Form: forge/specs/20261211-test-design-page-spec.md. Review: forge/specs/reviews/20261212-impact-analysis-page-review.md. Rulings: forge/specs/20261212-page-specs-lead-rulings.md (R1-R9). Pointer: forge/specs/20261211-stage-task-pointer-spec.md r1. Text in A-C is English ASCII, LF.

designer: this file (r2, full rewrite: section 1 changed)
manifest-skip: carry -- the dispatch says skipped (craft-page spec, no card carry).

## Revision r3
- I1 (forge/specs/reviews/20261212-page-specs-r2-review-b.md) -> page `absent_re` gains the three id forms -> E.

## Revision r2

- 1 -> row in `read_when` form (`impact`, `verify-fix`, `hand-regression`, `run-regression`, action order); S2, K4, F4 note gone; `gone` `"stages"` -> C, E
- 2 -> d-a, d-b drop `impact` from check-selection and regression; OLDs start after `factory/craft/` (a leading quote hits 0); pointer keys as readers -> D, E, Readers
- 3 -> part3 owned; d-c inserts the page in the `plan` cell after `requirements` (R5) -> 1, D, E
- 4 -> no count or cost in E (R5); N1's DoD re-measures `cost` by command -> 1, E
- 5 -> regression pairs g1-g4 exact, in N2 (R6) -> 1, B, E
- 6 -> example place (2): the critic's traced text -> A
- 7 -> criterion 2: the critic's text; key follows -> C, E
- 8 -> unknown cost links check-selection; "never an empty list": regression's line stays (t-10151PKP's append anchor), the page links it -> A, E
- 9 -> "The breadth of the search follows the change" -> A
- 10 -> c1 "that comparison found" -> B, E
- 11 -> card-token regex and five `present` keys (the knowledge one reworded by R9) -> E
- 12 -> pointer r1 pins no count; base per the critic; P24 line answered -> 1, Readers
- R1 third landing, OLDs re-grepped -> 1; R2 no new action -> C; R4, R8 no stage word, no story record assumed -> A; R6 test-data's check-selection pair stays there, disjoint -> B; R7 no seam here; R9 a project write waits for approval -> A

## 1. Scope, nodes, invariants, variety

Goal: impact analysis as an action -- what a change touches, by what evidence, what it could break, said as people see it -- has one home, the new page `factory/craft/impact-analysis.md`, reached by the pointer before its four actions and judged with the `plan` set. The grounding rules of `check-selection` and the radius lines of `regression` move to it; `check-selection`, `requirements` and `regression` link it.

Nodes (disjoint owns; paths from /home/user/Forge2-for-QAFactory; one PR; R1: third page landing, after the pointer spec, test-case and test-data):
- N1 page, index, sets, cards. owns: factory/craft/impact-analysis.md (new), factory/data/craft-pages.yaml, forge/mechanisms.json, forge/specs/20261125-forge2-light-factory-spec-part2b.md, forge/specs/20261125-forge2-light-factory-spec-part3.md, forge/specs/20261126-forge2-light-factory-spec-part10.md. Text: A, C, D.
- N2 three pages. owns: factory/craft/check-selection.md, factory/craft/requirements.md, factory/craft/regression.md. Text: B. Lands in N1's commit or after it (no page links an absent page).
- N3 witness. owns: scratchpad/t-10148PKP-<n>/ only; `python3 -I /tmp/claude-0/s/677096537136/scratchpad/td-1/witness.py <root> forge/specs/20261211-impact-analysis-page-spec.md` (reads E's first json block).

DoD: each OLD of B and D hits once with `grep -cF` against the tree the earlier landings left, and 0 after; witness PASS over E; craft-pages.yaml loads with `json.load`, ids unique; no byte > 0x7F and no CR in a touched factory file; forge/mechanisms.json: after N1's edit re-measure the craft-pages `cost`, replacing only its numbers -- nonblank lines (`grep -c .`), bytes (`wc -c`), N in "all N pages'" (rows by `json.load`) and the figures scaling with N; `wc -c` of every touched page before and after in the report.

test: (strongest first) witness over E (N3) | expected from: this spec E; the brief's DoD; the review's findings. A live run on the page is plan success 3 (C4-7), outside this spec.

Invariants -> check: one home per rule (BOOT; siblings axis 1) -> E `gone`, global counts; the page links `check-selection` (scope difference, changed branches, unknown consequence), `regression` (coverage, hand-over, "no regression"), `test-design` (seams), `levels` (contracts), `requirements` (removed code), `questions-to-person`. A path a role needs is given to it (RULES Contracts) -> `read_when` (C), the `plan` cell (d-c). Every form a default (RULES Universality) -> E `defaults under the index's common rule`, `read it fresh at each use`, `examples, never conditions`. P20 -> no expected value on the page; a difference is a question. W-496PKP -> E `absent_re`. Terse every-stage text (RULES Writing factory code) -> read by action only; sizes. RULES Continuity -> page, row, cell, cards in N1, links in N2, one PR. P32, R4, R8, R9 -> no stage word, no story record assumed, a project write waits for approval.

Checks added: E keys -- owner data (the witness), class presence and xref (the row's ids are `actions` rows, the cell names an index page); the row's four critic criteria (C) -- owner judgment (the plan critic through the `plan` set, accepted by the Lead), class judgment. Direction of error (advice becomes a judged criterion): toward a finding answered in a fix round; no code reads the page. Adversarial: file and function names as places, "the build is green" as the bound, an unchecked map, a developer's estimate as the radius -> finding; no tools but code, configuration, history and people named, or a narrow change searched narrowly with configuration and data named -> no finding.

Variety walk (frame section 1): axes 1-11 and 13: variety: none -- the page reads no language, surface, runner, readiness, source route, destination, stand, host, stop, document language, grouping or onboarding state; tools are examples, never conditions. Axis 12: functional craft by explicit request (W-518PKP).

project differs: the statement's form, fields and order -> a default: the project's own impact form, change template, risk matrix or service map is its practice, found by the performer and read fresh at each use, the person's word above both (the index's common rule); tools a practice names -> examples; a practice against testing logic -> a question with the reason; page id, row, `read_when`, set cell -> n/a -- package-internal.
free agent: no -- a free agent reads a diff and names callers; the page adds what it tends to miss: changes outside the code diff, old data and older clients, deployed consumer versions, stale maps, a green build taken as a bound, internal names instead of places, its method's direction of error (`estimate, not verified` until plan success 3).

Edges: own practice -> its form wins; no tools -> code, configuration, history, people, named; overlap -> a link; absent pages (test-case, onboarding) -> not named (E); before any code -> an estimate, redone later; a fix's touched behaviour -> `verify-fix`.

Contradictions in the brief (r0): K1 line form -> pointer r1's ids, no count pinned (C); K2 regression's split -> g1-g4; K3 cards fixing check-selection's text -> D; K5 the `cost` page count -> N1's DoD.

## A. factory/craft/impact-analysis.md (whole file, N1)

```
# Impact analysis: what a change touches, by what evidence, and what it could break

## Outcome

A person can read in a few minutes what a change touches and what it could break: the change said as behaviour, then the places it may reach, ordered by risk, each named as a user, an operator or a partner sees it, with how it may suffer, the evidence that ties it to the change and what checks it today. What the search could not see is named, a difference between what was asked and what was built is a question, and "touches nothing else" comes with its reason. The work is asked on its own (what does this change, release or planned change affect) or as part of larger work, where its places feed the requirements, the checks chosen and the regression list. Forms named here (the statement, its fields, its order) are defaults under the index's common rule.

## Craft

### Read the change as behaviour

- Before reading tests or writing any, list each behaviour the change alters: what a person or another system will see or get differently. A list of files tells nobody what may break; a list of behaviours does.
- Tell a refactoring from a changed outcome: a refactoring claims the same behaviour and is checked against the before; a changed outcome needs its requirement. Mixing them checks the wrong thing.
- Compare what was asked (the ticket, the request) with what the change does. A difference the request does not explain is a suspected regression and becomes a question; a fix nobody asked for counts too, because someone may rely on the old behaviour. How a plan answers such a difference is on the `check-selection` page.
- A change is more than its code diff: configuration and its defaults, feature flags, infrastructure, data and schema, a dependency's version, a prompt or a rule set read at run time. Read each as a change with its own radius, because a search of the code never shows them. Removed code is a change too; the `requirements` page records it with its before and now.
- A file beyond the ticket's subject (a shared helper, a migration, a configuration default) widens the story: name it with the requirement or place it touches, or ask, because the ticket's text does not show who else uses it.
- With only a ticket or a planned change and no code yet, draw the radius from the intent and the product as it is, call it an estimate, and redo it when the code exists: nothing can be traced yet.

### Trace outward

- Ground the blast radius in actual dependencies: callers, consumers, shared state and contracts, using code, configuration, run-time traces and logs, or people, as fits the project. A code search finds what the code names; other evidence finds the rest.
- Look beyond the code search, because a change reaches places nobody named there: shared data (tables, migrations, caches, files other jobs read), configuration and feature flags, API contracts and their consumers (other services, mobile clients, partners), shared interface components, background and scheduled jobs, roles and permissions, and what leaves the product (exports, reports, messages, analytics). The seams where changed code hands data to code it did not change are on the `test-design` page.
- A change of schema or format reaches existing data and older clients, not only new ones, because they meet the new shape unchanged: data written before the change, an older version of the application still running during the rollout, a client that keeps the old shape. Check that backfilled data is complete and right, that the old version works on the new shape, and that a rollback stays possible until the old shape is removed.
- A configuration or flag change: list both the configuration that will go live and the one it falls back to, since the fall-back is the path nobody tests. A change that is hard to roll back (a database upgrade, a name or address change, a region's settings) widens the radius whatever its size, because a mistake there stays.
- An API change is judged against the consumer versions actually deployed, not the latest code of each consumer, because the deployed ones are those that break; with no record of what is deployed, say so. Checking the change against the project's contracts is on the `levels` page.
- Some behaviour is in no diff at all: a setting read at run time, a prompt, an updated dependency. Read what the system actually does (logs, traces, recorded sessions, the product itself) beside what the code says.
- Partial rollout bounds traffic, not shared effects: a background job or a migration acts on all data at once. Walk the radius along each dimension that applies: users and roles, channels (web, mobile, API, partner), regions, data, dependencies, time (a monthly job, a date window), privilege.

### Evidence and its limits

- Three sets: what the change names (its files, its ticket), what analysis adds, and what really changed, known only once checks run. Two errors: a place listed that the change does not reach costs checks; a place reached and not listed is an escaped regression. Say which way your method errs, so the person knows what it may have missed.
- Each place carries its evidence, so the person can weigh it: a line of code, a configuration entry, a trace, a contract, a person's word. A place with no evidence is a guess and is labelled one; a tool's output is evidence for the places, never the list of them.
- A map (a dependency graph, a service catalogue, an architecture document, an ownership file) is only as fresh as its last update: consumers appear after it was drawn, and an old map gives false confidence. Check it against the code or the traffic now, and name its date or gap.
- Name what the search could not see (dynamic calls, routes and names built at run time, a user interface calling a service, code in another language or repository, consumers outside it), so the person knows where the list may be short. A static search misses run-time paths; a trace misses the paths nobody used.
- A green build does not bound the radius: it says what was built and run, not what a consumer outside the repository does.
- With no place at risk, say "touches nothing else" with the reason, as the `regression` page asks of "no regression": an empty list cannot be told from no look.

### Say it as people see it

- Name each place as a user, an operator or a partner sees it: a screen, a flow, a channel, a report, an export, an alert. The person decides about areas they know; an internal function or class name tells them nothing and is given only as evidence.
- Map each changed part to the features and flows that use it, then to the channels and partners they reach, then to what checks them, so no flow is skipped between the code and the person.
- Every key business flow the change can reach is on the list, however unlikely a break looks, because a break there costs most; a key flow it cannot reach is named in one line with why.
- Ask the developer what they think the change affects, and which channels and partners it reaches: they know the intent and the shortcuts. Their estimate is evidence with its source, not the answer; where it and your trace disagree, ask. A question to a person follows the `questions-to-person` page.

### Rank and choose what to re-check

- Order the places by how costly a break is and how likely it is, because checks are limited. A break costs more on money, access, data loss, a key flow or a hard rollback. It is likelier close to the change (few hops of dependency), where the touched files changed often or were fixed again and again (the tracker, the version history), and where many people changed the area lately. An unknown cost is weighed as the `check-selection` page weighs an unknown consequence.
- The breadth of the search follows the change: a shared helper, a migration or a wide refactoring earns a wide search and a full run of what exists; a local change a narrow one. Say which and why. "Run everything" is not an analysis: it hides what was weighed.
- What checks each place today, and what the person gets to run, is found and handed over as the `regression` page says; the checks of new behaviour are chosen as the `check-selection` page says.
- Choosing tests by the change (a selection tool, a coverage map) sees only what its map holds. A file kind it cannot reason about (a template, a style sheet, a setting) means run everything; trust a selection only after it was compared with a full run's failures, and keep a full run on a schedule. Selection by failure history pushes rarely failing tests down, and those may be the ones that defend this change.

### The project's own way

- A project's own impact form, change template, risk matrix or service map is its practice: read it fresh at each use, answer each field it asks, and use its maps as evidence with their date. A practice that contradicts testing logic ("re-check only the ticket's screen") is asked about with the reason.
- Tools named on this page are examples, never conditions. Without a dependency graph, a tracer or a selection tool, the search is code, configuration, history and people, and the statement says which were used.
- When a place the analysis missed breaks later, say what was missed and why where the work keeps its results, so the next analysis looks there; a change to the project's own documents waits for the person's approval.

### The statement

The default form: one line for the change as behaviour; then each place by risk, with what a user, operator or partner sees there, how it may suffer, its evidence, what checks it today or "nothing", and its priority; then what the search could not see and which way the method errs; then the questions, each with the default you go on with. Asked on its own, it goes to the person as it is. As part of larger work the same places feed the requirements' "what else may be affected", the checks chosen and the regression list, kept where the work keeps its results (on a flow, the story record); they are not worked out twice.

### Self-check before you finish

- Is each behaviour change listed, and does each place name its evidence and the way a person sees it?
- Is every key flow the change can reach on the list, and is what the search could not see named?
- Did each difference between what was asked and what was built become a question?

## How checked

Not generated yet: the rules your work is checked against will be listed here.

## Examples

A parking permit portal; the examples are a start, never a list.

- Weak: "Changed: reminders.py and the settings file. Affected: the reminder service." Files and an internal name: nothing a person can act on.
- Good: "Change: renewal reminders go out 14 days before expiry instead of 30, through a settings default. The ticket asked it for monthly permits only; the default moves yearly permits too: a question. (1) High: yearly permit holders are reminded later and some may lapse unpaid; evidence: the reminder job reads the default for every permit type; checked by nothing. (2) Medium: permits 15 to 30 days from expiry on release day already got the 30-day reminder and get a second one at 14 days; evidence: the job's query picks permits 14 days out and reads no record of a reminder sent; checked by nothing. (3) Low: the help page still says 30 days; evidence: the help text. Not seen: whether the partner text-message service reads the same setting; the developer thinks not, the settings file names it: asked."
- A schema rename (the plate column gets a new name): data written before it, the export job that reads the old name, the mobile app version still installed, and the old portal version running beside the new one during release. Checked: backfilled values all present and equal, the old version reading and writing on the new shape, a rollback until the old column is dropped.
- Asked before any code: "What does removing guest checkout affect?" From the product and its traffic: the share of purchases made as a guest, by channel; the kiosk app that has only guest checkout; the partner that books for customers without accounts. Stated as an estimate from intent, to redo once the change exists.
- A selection tool picks 40 tests for a change to a shared date helper and a page template. It cannot read the template, so everything runs, and the 40 are compared with the full run's failures before the selection is trusted next time.
```

## B. The other pages: old/new pairs (N2)

OLD verbatim (in a double-backtick span, the text between the outer spaces). OLD SPAN: whole lines from the line starting with its first quote to the line starting with its last quote. REMOVE LINE / OLD LINE: the whole line starting with the quote. Untouched text stays byte-identical. Each OLD is re-grepped against the page as test-case and test-data left it (R6).

### Pair c1: check-selection.md, Ground the change, its first two bullets

OLD SPAN: from `- Ground the blast radius in actual dependencies:` to `- Before a full run compare the implemented scope`
NEW:
```
- What the change touches is worked out once on the `impact-analysis` page: its behaviour changes, its radius with the evidence for each place, what the search could not see, and how what was built differs from what was asked. Here that work grounds the plan.
- Before a full run, report the important missing or extra behaviour that comparison found and ask the person whether to return it, test the agreed subset or accept a clarified scope: one critical question, or shown at the nearest stop, never a stop of its own.
```

### Pair c2: check-selection.md, the craft bullet (inside the line)

OLD: `check that each requirement is implemented and working, ground the radius beyond a code grep, and ask whether`
NEW: `check that each requirement is implemented and working, and ask whether`

### Pair c3: check-selection.md, Ground the change

REMOVE LINE: `- A file beyond the ticket's subject` (on the page, Read the change as behaviour).
(The bullets on a contradiction the late code shows, several environments and a free request stay; so do Where bugs hide at planning with The changed branches of the diff, and test-data's own pair on "Shared data:" and "Data and accounts", R6.)

### Pair r1: requirements.md, The data path (inside the line)

OLD: `then follow the data to who reads and who changes it.`
NEW: ``then follow the data to who reads and who changes it, as the `impact-analysis` page traces a change outward.``

### Pair r2: requirements.md, Examples, the understanding (inside the line)

OLD: `6. What else may be affected. 7.`
NEW: ``6. What else may be affected: the places by risk, as the `impact-analysis` page states them. 7.``

### Pair g1: regression.md, the order-of-work bullet (inside the line)

OLD: `First read the code change and the story's requirements. Then name the places connected to them that may break, each with how exactly it may suffer from this change.`
NEW: ``First work out the places this change may break, each with how it may suffer and its evidence, as the `impact-analysis` page says.``

### Pair g2: regression.md, three lines

REMOVE LINE: `- Look for places beyond the code search:`
REMOVE LINE: `- Use the defect history:`
REMOVE LINE: `- A change of schema or format names existing data and older clients`

### Pair g3: regression.md, the ranking bullet

OLD LINE: `- Order the list by risk:`
NEW: `- Order the list by the risk the impact analysis gave each place.`

### Pair g4: regression.md, the blind-spot bullet (inside the line)

OLD: `Say what the search could not see (dynamic calls, routes, a user interface calling a service, code in another language, consumers outside the repository). A tool's own output is evidence for the places, not the list of them, and repeating its sentence is no reason.`
NEW: `Carry what the impact analysis could not see into the list; repeating a tool's sentence is no reason.`
(Its last sentence "A check of an untouched area is not regression." stays; so does `- When you find no place at risk, write "no regression" with the reason, never an empty list.`, the anchor t-10151PKP appends after.)

Unchanged, answered (one home): requirements' source-reading bullets (Neighbouring changes, Two readers, Requirements in disguise, Deleted code, Configuration, "All" and "every", Risk-based selection, Error guessing); check-selection's Outcome, changed branches, unknown consequence; test-design's seams, migrations, flags; levels' contract line; automate's "a migration in the radius"; bug's "behaviour the fix touched" (`verify-fix`).

## C. craft-pages.yaml row (N1)

Insert after the `report` row, before `check-selection`, in the neighbours' JSON form (R1: `read_when` form only):
```
    {
      "id": "impact-analysis",
      "file": "factory/craft/impact-analysis.md",
      "read_when": [
        "impact",
        "verify-fix",
        "hand-regression",
        "run-regression"
      ],
      "title": "Impact analysis: what a change touches, by what evidence, and what it could break",
      "statements": [],
      "critic_criteria": [
        "each place is named as a user, an operator or a partner sees it, with how it may suffer and the evidence that ties it to the change; a place with no evidence is labelled a guess, and a list of files or function names given as the places is a finding",
        "what the search could not see is named; a radius drawn from a code search alone with no word on configuration, flags, data or consumers outside it, a green build taken as its bound, or a map not checked against the code or the traffic now is a finding",
        "every key business flow the change can reach is listed, and 'touches nothing else' gives its reason",
        "a difference between what was asked and what the change does became a question"
      ],
      "seeded_set": null
    },
```
The ids are the pointer spec's `actions` rows (plan rows 3, 18, 19, 19a), in their order; none is added (R2). Later actions (plan rows 29, 39) name this page when their rows are built.

## D. Edits (N1)

- d-a craft-pages.yaml, the `check-selection` row. OLD `check-selection.md",\n      "read_when": [\n        "impact",\n        "choose-checks"` NEW `check-selection.md",\n      "read_when": [\n        "choose-checks"` (`\n` a newline, 2-space indent as the pointer left it; the OLD starts after `factory/craft/`, as the pointer's E keys do).
- d-b craft-pages.yaml, the `regression` row. OLD `regression.md",\n      "read_when": [\n        "impact",\n        "hand-regression",` NEW `regression.md",\n      "read_when": [\n        "hand-regression",`.
- d-c part3 C3-2, the `plan` set: add `impact-analysis` to the `craft` cell of set `plan`, after `requirements` (locator, 1 hit: `| requirements, check-selection, test-design,` -> `| requirements, impact-analysis, check-selection, test-design,`).
- d1 part2b C2-1 map. After the line ``  - test-design (W-505PKP): no digest row; the techniques of `requirements`, `check-selection` and `deep-look` moved to one page`` insert ``  - impact-analysis (W-518PKP): no digest row; the change grounding of `check-selection` (A8, A32 L16) and the radius lines of `regression` moved to one page`` (two leading spaces).
- d2 part2b C2-3 grounding line. OLD ``Ground blast radius in actual dependencies: callers, consumers, shared state and contracts, using code, configuration or observations appropriate to the project. Compare implemented scope with requested scope before a full run.`` NEW ``The blast radius in actual dependencies (callers, consumers, shared state and contracts, by code, configuration or observations appropriate to the project), the comparison of implemented with requested scope and the refactoring-or-changed-outcome distinction live on the `impact-analysis` page (W-518PKP), which this page points to; before a full run it uses that comparison.`` -- OLD `` Distinguish refactoring evidence from a changed user outcome. This rule carries W-220`` NEW `` This rule carries W-220`` -- OLD ``a blast radius grounded beyond a code grep, `` NEW ``a blast radius grounded beyond a code grep (the `impact-analysis` page), ``.
- d3 part10 A32. OLD ``| L16 | PA-398 | C | `check-selection` (A8): a file beyond`` NEW ``| L16 | PA-398 | C | `impact-analysis` (W-518PKP; was `check-selection`, A8): a file beyond`` -- OLD ``K4 `check-selection` holds L14, L16 and L17 beside`` NEW ``K4 `check-selection` holds L14 and L17, `impact-analysis` holds L16, beside`` (L16's anchor `widens the story` is on the page).
- mechanisms.json: the `cost` re-measure of N1's DoD (no OLD: numbers by command).

## E. Acceptance keys (witness, N3)

`present`: lowercase substring (`\n` a newline); `gone`: exact substring absent; `absent_re`: regex, no match; factory files ASCII, no CR; global counts: lines matching the key, case-insensitive, per factory/craft/*.md.

```json
{
 "factory/craft/impact-analysis.md": {
  "headings_in_order": ["## Outcome", "## Craft", "## How checked", "## Examples"],
  "present": [
   "# impact analysis: what a change touches, by what evidence, and what it could break",
   "not generated yet: the rules your work is checked against will be listed here.",
   "defaults under the index's common rule",
   "list each behaviour the change alters",
   "tell a refactoring from a changed outcome",
   "a fix nobody asked for counts too",
   "becomes a question",
   "a change is more than its code diff",
   "widens the story",
   "call it an estimate, and redo it when the code exists",
   "ground the blast radius in actual dependencies",
   "look beyond the code search",
   "existing data and older clients",
   "the one it falls back to",
   "consumer versions actually deployed",
   "partial rollout bounds traffic, not shared effects",
   "say which way your method errs",
   "a place with no evidence is a guess",
   "only as fresh as its last update",
   "name what the search could not see (dynamic calls",
   "a green build does not bound the radius",
   "\"touches nothing else\" with the reason, as the `regression` page asks",
   "as a user, an operator or a partner sees it",
   "map each changed part to the features and flows",
   "every key business flow the change can reach",
   "ask the developer what they think the change affects",
   "weighs an unknown consequence",
   "the breadth of the search follows the change",
   "\"run everything\" is not an analysis",
   "choosing tests by the change",
   "means run everything",
   "compared with a full run's failures",
   "pushes rarely failing tests down",
   "read it fresh at each use",
   "tools named on this page are examples, never conditions",
   "say what was missed and why where the work keeps its results",
   "waits for the person's approval",
   "they are not worked out twice",
   "is every key flow the change can reach on the list",
   "the examples are a start, never a list",
   "already got the 30-day reminder and get a second one at 14 days",
   "the `check-selection` page",
   "the `test-design` page",
   "the `levels` page",
   "the `requirements` page",
   "the `questions-to-person` page"
  ],
  "gone": ["get no reminder at all", "Depth follows the change", "stays unknown, never low"],
  "absent_re": ["[A-Z]+-[0-9]+", "\\b(A[0-9]+|C[0-9]-[0-9]+|G[0-9]\\.[0-9A-Z]+|P[0-9]+)\\b", "forge/", "amend:", "test-case", "onboarding", "\\bstage", "\\bt-[0-9]{4,}", "\\bP[0-9]+\\b", "\\b[A-Z][0-9]+-[0-9]+\\b"]
 },
 "factory/craft/check-selection.md": {
  "present": [
   "### ground the change",
   "what the change touches is worked out once on the `impact-analysis` page",
   "before a full run, report the important missing or extra behaviour that comparison found",
   "check that each requirement is implemented and working, and ask whether",
   "- a contradiction the late code shows",
   "- the changed branches of the diff:"
  ],
  "gone": ["Ground the blast radius", "ground the radius beyond a code grep", "A file beyond the ticket's subject", "Distinguish refactoring evidence", "Before a full run compare"]
 },
 "factory/craft/requirements.md": {
  "present": [
   "who changes it, as the `impact-analysis` page traces a change outward.",
   "6. what else may be affected: the places by risk, as the `impact-analysis` page states them. 7.",
   "- two readers of one value:",
   "- neighbouring changes:"
  ],
  "gone": ["to who reads and who changes it.", "affected. 7."]
 },
 "factory/craft/regression.md": {
  "present": [
   "first work out the places this change may break, each with how it may suffer and its evidence, as the `impact-analysis` page says.",
   "- order the list by the risk the impact analysis gave each place.",
   "carry what the impact analysis could not see into the list; repeating a tool's sentence is no reason. a check of an untouched area is not regression.",
   "- when you find no place at risk, write \"no regression\" with the reason, never an empty list.",
   "- a found test that is disabled, skipped or unstable"
  ],
  "gone": ["Look for places beyond the code search", "Use the defect history", "key business flows are always weighed", "names existing data and older clients", "(dynamic calls, routes"]
 },
 "factory/data/craft-pages.yaml": {
  "present": [
   "\"id\": \"impact-analysis\",\n      \"file\": \"factory/craft/impact-analysis.md\",\n      \"read_when\": [\n        \"impact\",\n        \"verify-fix\",\n        \"hand-regression\",\n        \"run-regression\"\n      ],",
   "check-selection.md\",\n      \"read_when\": [\n        \"choose-checks\"",
   "regression.md\",\n      \"read_when\": [\n        \"hand-regression\",",
   "a place with no evidence is labelled a guess",
   "a map not checked against the code or the traffic now is a finding",
   "'touches nothing else' gives its reason",
   "became a question\"\n      ],\n      \"seeded_set\": null\n    },\n    {\n      \"id\": \"check-selection\""
  ],
  "gone": ["\"stages\"", "check-selection.md\",\n      \"read_when\": [\n        \"impact\",", "regression.md\",\n      \"read_when\": [\n        \"impact\","]
 },
 "forge/specs/20261125-forge2-light-factory-spec-part3.md": {
  "present": ["| requirements, impact-analysis, check-selection,"]
 },
 "forge/specs/20261125-forge2-light-factory-spec-part2b.md": {
  "present": ["- impact-analysis (w-518pkp): no digest row", "live on the `impact-analysis` page (w-518pkp)", "beyond a code grep (the `impact-analysis` page)"],
  "gone": ["Ground blast radius in actual dependencies", "Distinguish refactoring evidence"]
 },
 "forge/specs/20261126-forge2-light-factory-spec-part10.md": {
  "present": ["| l16 | pa-398 | c | `impact-analysis` (w-518pkp;", "`impact-analysis` holds l16"],
  "gone": ["| L16 | PA-398 | C | `check-selection` (A8)", "holds L14, L16 and L17"]
 },
 "global_counts": {
  "blast radius": {"impact-analysis.md": 1, "others": 0},
  "tell a refactoring from a changed outcome": {"impact-analysis.md": 1, "others": 0},
  "beyond the ticket's subject": {"impact-analysis.md": 1, "others": 0},
  "beyond the code search": {"impact-analysis.md": 1, "others": 0},
  "older clients": {"impact-analysis.md": 1, "others": 0},
  "dynamic calls": {"impact-analysis.md": 1, "others": 0},
  "unknown, never low": {"check-selection.md": 1, "others": 0},
  "`impact-analysis` page": {"check-selection.md": 1, "requirements.md": 2, "regression.md": ">=1", "others": 0}
 }
}
```

Key notes: no count or `cost` pinned (R5): the witness's `json` branch always compares a row count, so the row is checked by `present` (unique ids by the DoD's `json.load`); the last craft-pages key pins the row's place; `regression.md` ">=1" lets t-10151PKP add links.

## Readers (the Lead's list answered, then the blind spots)

- factory/data/craft-pages.yaml (Lead: `dispatch.py context --all --owns factory/data/craft-pages.yaml` -> forge/mechanisms.json, forge/tests/test_carry.py): mechanisms.json's `cost` names "all N pages'" and bytes -> re-measured in N1 (DoD); test_carry.py (fixture `pages: []`, reads no field) -> unchanged. The pointer spec's E keys `check-selection.md ... "read_when": [ "impact", "choose-checks" ]` and `regression.md ... [ "impact", "hand-regression", "run-regression" ]` -> outdated by d-a, d-b; that spec has landed before this one (R1), its witness is not re-run after. Unbuilt `pages_check.py` (K7: each id an `actions` row -- all four are), `context.py` (the `impact` line now prints this page alone) -> change in their cards when built.
- The three pages: Grep `craft/requirements\.md|craft/check-selection\.md|craft-pages` -i less specs, archive, logs (r0): 14 hits, 6 files; outside RECORDS only craft-pages.yaml, mechanisms.json, test_carry.py, a measure/runs record -> unchanged. Moved text: Grep `Ground the blast radius|ground the radius beyond|A file beyond the ticket|Distinguish refactoring|What else may be affected|who reads and who changes it` -i less logs (r0): 21 hits, 16 files; part2b C2-3, part10 A32 -> D; part3 C3-5 (the section name) -> unchanged; the rest history. The page-sections spec (Grep of regression's moved phrases and this page's id): its append anchor (the "no regression" line) -> kept byte-exact; its link to "choosing tests by the change" -> E key; its "places at risk found as above" -> true after g1. Sibling keys on check-selection (test-design, test-data) -> untouched by c1-c3.
- impact-analysis.md (new): Grep `impact-analysis|impact analysis` -i (r0): no hit in READER_ROOTS less RECORDS; control `check-selection`: 209. After the PR: the three pages, t-10151PKP's section, `context.py` by `read_when`, the plan critic by the cell.
- part3 `plan` cell -> `context.py`/`stages.yaml` (unbuilt); test-data appends at its end before this, later specs anchor on fragments -> d-c's locator holds.
- The frame's P24 line "determine blast radius and hand over the affected existing regression" -> unchanged, names no page.
- Blind spots: ids inside pages -> the Grep above; no factory/tools; base: the critic's `git diff --stat ba01a61a HEAD` over the owned files was empty; the landing re-greps (DoD).

## Forks

None open. Rulings carried: F1 (a) as g1-g4 here (R6); F2 (a) D; F3 (a) d-a, d-b, `verify-fix` included; F4 by R1; F5 (a) d-c; F6 (a) N1's DoD.

## Small choices closed

S1 row after `report`. S3 no "impact" or "depth" as risk words (check-selection's); cost, likelihood, "breadth". S4 anchor "widens the story" (A32 L16) on the page. S5 dropped: vendor names and numbers, the authorship score, stale mocks (test-doubles' zone). S6 the parking permit portal. S7 `absent_re` `\bstage` (R4).

## Sizes (estimate, not verified: no shell; `wc -c` before and after)

impact-analysis.md 0 -> ~12.4 KB; check-selection 16888 -> ~16.8 KB; requirements 21017 -> ~21.1 KB; regression 5943 -> ~5.3 KB (Lead's `wc -c`); craft-pages.yaml +~1.2 KB.

## similar / friction

similar: test-doubles designer (mocks that miss the change give false passes: not here); t-10147PKP (the page links `levels` for contracts: retarget if that line moves); t-10151PKP (its regression section appends after a line g1-g4 keep, and links this page).
friction: the shared witness's `json` branch always compares a row count, so an R5-clean block cannot use it; each page spec re-greps OLDs against an index other specs edit first.

## Reading trail

r0: as r0's trail (brief, recon, plan, pages, cards). r2: review and rulings whole; pointer r1 sections 1, 2, A, E; api-and-contract readers; test-data x3; page-sections lines (Grep); craft-pages.yaml `read_when|"stages"` (15 `stages`: pointer not landed here). Greps: g1-g4 OLDs one hit each; the global-count terms over factory/craft (5). Size: Grep `[\s\S]{250}` count. Not run (no shell): wc -c, git, the witness.
