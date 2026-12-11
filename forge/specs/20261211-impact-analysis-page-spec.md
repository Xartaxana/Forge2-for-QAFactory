# Spec: the impact analysis craft page (t-10148PKP, designer draft r0)

Brief: Lead dispatch t-10148PKP; plan forge/specs/20261211-stage-task-and-pages-plan.md (index row 3; "now" list approved, W-518PKP). Recon: forge/specs/recon/20261211-t-10141PKP-impact-analysis-practice.md (digest A1-A16). Model of form: forge/specs/20261211-test-design-page-spec.md. Text in A-C is English ASCII, LF. Every OLD below hit once in its file before this draft (trail).

designer: this file (draft for Lead acceptance)
manifest-skip: carry -- the dispatch says skipped (craft-page spec, no card carry).

## 1. Scope, nodes, invariants, variety

Goal: impact analysis as an action -- what a change touches, by what evidence, what it could break, said as people see it -- has one home, the new page `factory/craft/impact-analysis.md`, read whether a person asks for it on its own or a story needs it. The radius rules of `check-selection` ("Ground the change") move to it, `check-selection` and `requirements` point to it, and `regression`'s radius lines move to it by the sections designer (F1).

Nodes (disjoint owns; one PR; N2 lands in N1's commit or after it, so no page names an absent page):
- N1 page and index. owns: /home/user/Forge2-for-QAFactory/factory/craft/impact-analysis.md (new), /home/user/Forge2-for-QAFactory/factory/data/craft-pages.yaml; with F2 (a) also /home/user/Forge2-for-QAFactory/forge/specs/20261125-forge2-light-factory-spec-part2b.md (C2-1 map line, C2-3 grounding line) and /home/user/Forge2-for-QAFactory/forge/specs/20261126-forge2-light-factory-spec-part10.md (A32 L16, K4); with F6 (a) also /home/user/Forge2-for-QAFactory/forge/mechanisms.json (the craft-pages row's `cost`). Text: A, C, D.
- N2 two pages. owns: /home/user/Forge2-for-QAFactory/factory/craft/check-selection.md, /home/user/Forge2-for-QAFactory/factory/craft/requirements.md. Text: B.
- N3 witness. owns: scratchpad/t-10148PKP-<n>/ only; runs `python3 -I /tmp/claude-0/s/677096537136/scratchpad/td-1/witness.py <root> forge/specs/20261211-impact-analysis-page-spec.md` (the test-design spec's witness, unchanged: reads the first json block of section E).

DoD (each node): each OLD hits once with `grep -cF` before the edit and 0 after; witness PASS over E; craft-pages.yaml loads with `json.load`, 16 rows, ids unique; no byte > 0x7F and no CR in a touched factory file; `wc -c factory/craft/*.md factory/data/craft-pages.yaml` before and after in the report.

test: (strongest first) witness over E, all touched files (N3) | expected from: this spec E; the brief's DoD. A live role run on the page is plan success 3 (C4-7), outside this spec.

Invariants -> check:
- One home per rule (BOOT; siblings axis 1) -> E `gone` and global counts; regression's lines by F1 (E2 keys given there); the page links, never restates, the rules of `check-selection` (the plan's answer to a scope difference, the changed branches), `regression` (coverage, hand-over), `test-design` (seams), `levels` (contract check), `requirements` (removed code) and `questions-to-person`.
- A path a role needs is given to it (RULES Contracts) -> the row's read-when (section C, F3) and the `plan` set (F5).
- Every form a default (RULES Universality) -> E `defaults under the index's common rule`, `read it fresh at each use`, `tools named on this page are examples, never conditions`.
- Expectation never from code (P20) -> the page sets no expected value; a difference between asked and built is a question (E `becomes a question`).
- No id or forge reference in a page or criterion (W-496PKP) -> E `absent_re`.
- Text read at every stage is added tersely (RULES Writing factory code) -> sizes below; under the pointer spec the page is read only when its action comes.
- Producer and readers in one commit (RULES Continuity) -> page and row in N1; pointing pages in N2, same PR; Readers.
- Universality answers below; P27: a difference the change shows and nobody asked for goes to the person.

Checks added: E keys -- owner data (the witness), class presence; the row's four critic criteria (C) -- owner judgment (the critic that reads the page, accepted by the Lead), class judgment. Direction of error (advice becomes a judged criterion): toward a finding answered in a fix round; no code reads the page. Adversarial: a radius given as file and function names -> finding; "no regression, CI is green" -> finding; a dependency map used with no check against the code now -> finding; a statement with no tool output on a project with no tools, naming code, configuration, history and people as its method -> no finding; a developer's estimate taken as the radius with no trace -> finding.

Variety walk (frame section 1): axes 1-11 and 13: variety: none -- the page reads no language, surface, runner, readiness, source route, destination, stand, host, stop, document language, grouping or onboarding state; tools (graphs, tracers, selection tools) are examples, never conditions. Axis 12: functional craft by explicit request (W-518PKP "now" list).

project differs: the statement's form, fields and order -> a default: the project's own impact form, change template, risk matrix or service map is its practice, found by the performer and read fresh at each use, the person's word above both (the index's common rule); the tools a practice names -> examples; a practice against testing logic -> a question with the reason (A, The project's own way); page id, row, read-when -> n/a -- package-internal.
free agent: no -- a free agent reads a diff and names callers; the page adds what it tends to miss: changes outside the code diff, old data and older clients, deployed consumer versions, stale maps, a green build taken as a bound, places named by internal names, the direction of its error (`estimate, not verified` until plan success 3).

Edges: a project's own practice -> its form wins (A, The project's own way); no tools -> code, configuration, history and people, named; overlap with a page -> a link (Invariants); absent pages (test-case, onboarding) -> not named on the page (E `absent_re`); asked before any code -> an estimate from intent, redone when the code exists; a fix's touched behaviour (`bug`, verify a fix) -> read-when row 18 (F3).

Contradictions noticed in the brief:
- K1 "the line form comes from t-10139PKP (in flight), do not invent it": that spec's r0 is in the repo with action ids and texts; section C cites them and invents none. Its E pins `impact` to `check-selection` and `regression` and the index at 15 rows -> F3, F4.
- K2 "regression (places, coverage, what the search could not see)": places and blind spots are impact analysis; coverage, the hand-over and "no regression" stay regression's -> F1 names the split.
- K3 "pairs on check-selection only" vs the specs that fix check-selection's grounding text: C2-3 (part2b) quotes it as the page's content, A32 L16 and K4 (part10) pin "a file beyond the ticket's subject" to `check-selection`, and the C2-1 map has no row for a new page -> F2.
- K4 DoD row fields "id, file, title, statements, critic_criteria": the shipped rows also hold `stages` and `seeded_set` -> S2.
- K5 forge/mechanisms.json's craft-pages `cost` says "all 15 pages" -> F6.

## A. factory/craft/impact-analysis.md (whole file, N1)

```
# Impact analysis: what a change touches, by what evidence, and what it could break

## Outcome

A person can read in a few minutes what a change touches and what it could break: the change said as behaviour, then the places it may reach, ordered by risk, each named as a user, an operator or a partner sees it, with how it may suffer, the evidence that ties it to the change and what checks it today. What the search could not see is named, a difference between what was asked and what was built is a question, and "touches nothing else" comes with its reason. The work is asked on its own (what does this change, release or planned change affect) or inside a story, where its places feed the requirements, the plan and the regression list. Forms named here (the statement, its fields, its order) are defaults under the index's common rule.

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
- With no place at risk, say "touches nothing else" with the reason, never an empty list: an empty list cannot be told from no look.

### Say it as people see it

- Name each place as a user, an operator or a partner sees it: a screen, a flow, a channel, a report, an export, an alert. The person decides about areas they know; an internal function or class name tells them nothing and is given only as evidence.
- Map each changed part to the features and flows that use it, then to the channels and partners they reach, then to what checks them, so no flow is skipped between the code and the person.
- Every key business flow the change can reach is on the list, however unlikely a break looks, because a break there costs most; a key flow it cannot reach is named in one line with why.
- Ask the developer what they think the change affects, and which channels and partners it reaches: they know the intent and the shortcuts. Their estimate is evidence with its source, not the answer; where it and your trace disagree, ask. A question to a person follows the `questions-to-person` page.

### Rank and choose what to re-check

- Order the places by how costly a break is and how likely it is, because checks are limited. A break costs more on money, access, data loss, a key flow or a hard rollback. It is likelier close to the change (few hops of dependency), where the touched files changed often or were fixed again and again (the tracker, the version history), and where many people changed the area lately. An unknown cost stays unknown, never low.
- Depth follows the change: a shared helper, a migration or a wide refactoring earns a wide search and a full run of what exists; a local change a narrow one. Say which and why. "Run everything" is not an analysis: it hides what was weighed.
- What checks each place today, and what the person gets to run, is found and handed over as the `regression` page says; the checks of new behaviour are chosen as the `check-selection` page says.
- Choosing tests by the change (a selection tool, a coverage map) sees only what its map holds. A file kind it cannot reason about (a template, a style sheet, a setting) means run everything; trust a selection only after it was compared with a full run's failures, and keep a full run on a schedule. Selection by failure history pushes rarely failing tests down, and those may be the ones that defend this change.

### The project's own way

- A project's own impact form, change template, risk matrix or service map is its practice: read it fresh at each use, answer each field it asks, and use its maps as evidence with their date. A practice that contradicts testing logic ("re-check only the ticket's screen") is asked about with the reason.
- Tools named on this page are examples, never conditions. Without a dependency graph, a tracer or a selection tool, the search is code, configuration, history and people, and the statement says which were used.
- When a place the analysis missed breaks later, write what was missed and why into the project's knowledge, so the next analysis looks there.

### The statement

The default form: one line for the change as behaviour; then each place by risk, with what a user, operator or partner sees there, how it may suffer, its evidence, what checks it today or "nothing", and its priority; then what the search could not see and which way the method errs; then the questions, each with the default you go on with. Asked on its own, it goes to the person as it is. Inside a story the same places feed the understanding's "what else may be affected", the plan and the regression list; they are not worked out twice.

### Self-check before you finish

- Is each behaviour change listed, and does each place name its evidence and the way a person sees it?
- Is every key flow the change can reach on the list, and is what the search could not see named?
- Did each difference between what was asked and what was built become a question?

## How checked

Not generated yet: the rules your work is checked against will be listed here.

## Examples

A parking permit portal; the examples are a start, never a list.

- Weak: "Changed: reminders.py and the settings file. Affected: the reminder service." Files and an internal name: nothing a person can act on.
- Good: "Change: renewal reminders go out 14 days before expiry instead of 30, through a settings default. The ticket asked it for monthly permits only; the default moves yearly permits too: a question. (1) High: yearly permit holders are reminded later and some may lapse unpaid; evidence: the reminder job reads the default for every permit type; checked by nothing. (2) High: permits 15 to 30 days from expiry on release day get no reminder at all, because the job picks permits exactly 14 days out; evidence: the job's query; checked by nothing. (3) Low: the help page still says 30 days; evidence: the help text. Not seen: whether the partner text-message service reads the same setting; the developer thinks not, the settings file names it: asked."
- A schema rename (the plate column gets a new name): data written before it, the export job that reads the old name, the mobile app version still installed, and the old portal version running beside the new one during release. Checked: backfilled values all present and equal, the old version reading and writing on the new shape, a rollback until the old column is dropped.
- Asked before any code: "What does removing guest checkout affect?" From the product and its traffic: the share of purchases made as a guest, by channel; the kiosk app that has only guest checkout; the partner that books for customers without accounts. Stated as an estimate from intent, to redo once the change exists.
- A selection tool picks 40 tests for a change to a shared date helper and a page template. It cannot read the template, so everything runs, and the 40 are compared with the full run's failures before the selection is trusted next time.
```

## B. The other pages: old/new pairs (N2)

Form as the test-design spec: OLD verbatim (in a double-backtick span, the text between the outer spaces). OLD SPAN: whole lines from the line starting with its first quote to the line starting with its last quote, both included. REMOVE LINE: the whole line starting with the quote. Untouched text stays byte-identical.

### Pair c1: check-selection.md, Ground the change, its first two bullets

OLD SPAN: from `- Ground the blast radius in actual dependencies:` to `- Before a full run compare the implemented scope`
NEW:
```
- What the change touches is worked out once on the `impact-analysis` page: its behaviour changes, its radius with the evidence for each place, what the search could not see, and how what was built differs from what was asked. Here that work grounds the plan.
- Before a full run, report the important missing or extra behaviour it found and ask the person whether to return it, test the agreed subset or accept a clarified scope: one critical question, or shown at the nearest stop, never a stop of its own.
```

### Pair c2: check-selection.md, Ground the change, the craft bullet (inside the line)

OLD: `check that each requirement is implemented and working, ground the radius beyond a code grep, and ask whether`
NEW: `check that each requirement is implemented and working, and ask whether`

### Pair c3: check-selection.md, Ground the change

REMOVE LINE: `- A file beyond the ticket's subject` (the rule is on the page, Read the change as behaviour).
(The bullets on a contradiction the late code shows, several environments and a free request stay; so do Where bugs hide at planning, with The changed branches of the diff.)

### Pair r1: requirements.md, Where bugs hide in the sources, The data path (inside the line)

OLD: `then follow the data to who reads and who changes it.`
NEW: ``then follow the data to who reads and who changes it, as the `impact-analysis` page traces a change outward.``

### Pair r2: requirements.md, Examples, the understanding (inside the line)

OLD: `6. What else may be affected. 7.`
NEW: ``6. What else may be affected: the places by risk, as the `impact-analysis` page states them. 7.``

Unchanged, answered (one home): requirements' Neighbouring changes, Two readers of one value, Requirements in disguise, Deleted code, Configuration and environment, "All" and "every", Risk-based selection, Error guessing from history -- reading a story's sources, linked from the page where it needs them; check-selection's Outcome sentence (the stage's outcome, no rule), The changed branches of the diff (the plan's gate rule, kept); test-design's seams, migrations and flags places (where bugs hide when choosing examples; the page links); levels' contract line (t-10147PKP's page; the page links); automate's "a migration in the radius" (a risk signal for automation); bug's "checks of the behaviour the fix touched" (sections designer's page: analog, F3 row 18).

## C. craft-pages.yaml row and read-when (N1)

Insert after the `report` row, before `check-selection`, in the neighbours' JSON form:
```
    {
      "id": "impact-analysis",
      "file": "factory/craft/impact-analysis.md",
      "title": "Impact analysis: what a change touches, by what evidence, and what it could break",
      "stages": [],
      "statements": [],
      "critic_criteria": [
        "each place is named as a user, an operator or a partner sees it, with how it may suffer and the evidence that ties it to the change; a place with no evidence is labelled a guess, and a list of files or function names given as the places is a finding",
        "what the search could not see is named; a radius drawn only from a code search, a green build or a map not checked against the product now is a finding",
        "every key business flow the change can reach is listed, and 'touches nothing else' gives its reason",
        "a difference between what was asked and what the change does became a question"
      ],
      "seeded_set": null
    },
```
Read-when (plan index rows, English words): row 3, work out what a change touches and what it could break; row 18, verify a filed bug's fix (the behaviour the fix touched); row 19, find the regression to hand over with the story; row 19a, run a regression on request. Later rows, when their pages and action rows exist: 29 (choose tests by the change), 39 (check a release, a rollback, a dependency update). The line form is t-10139PKP's: in its r0 (not accepted) these are the action ids `impact`, `verify-fix`, `hand-regression`, `run-regression`. The builder writes the row in the index's form at build time: `"stages": []` while the other rows hold it; once the pointer spec has landed, `"read_when"` with these ids in its place (F4).

## D. Spec edits (N1, only with F2 (a))

- d1 part2b C2-1 map. After the line ``  - test-design (W-505PKP): no digest row; the techniques of `requirements`, `check-selection` and `deep-look` moved to one page`` insert ``  - impact-analysis (W-518PKP): no digest row; the change grounding of `check-selection` (A8, A32 L16) and the radius lines of `regression` moved to one page`` (two leading spaces).
- d2 part2b C2-3 grounding line. OLD ``Ground blast radius in actual dependencies: callers, consumers, shared state and contracts, using code, configuration or observations appropriate to the project. Compare implemented scope with requested scope before a full run.`` NEW ``The blast radius in actual dependencies (callers, consumers, shared state and contracts, by code, configuration or observations appropriate to the project), the comparison of implemented with requested scope and the refactoring-or-changed-outcome distinction live on the `impact-analysis` page (W-518PKP), which this page points to; before a full run it uses that comparison.`` -- OLD `` Distinguish refactoring evidence from a changed user outcome. This rule carries W-220`` NEW `` This rule carries W-220`` -- OLD ``a blast radius grounded beyond a code grep, `` NEW ``a blast radius grounded beyond a code grep (the `impact-analysis` page), ``.
- d3 part10 A32. OLD ``| L16 | PA-398 | C | `check-selection` (A8): a file beyond`` NEW ``| L16 | PA-398 | C | `impact-analysis` (W-518PKP; was `check-selection`, A8): a file beyond`` -- OLD ``K4 `check-selection` holds L14, L16 and L17 beside`` NEW ``K4 `check-selection` holds L14 and L17, `impact-analysis` holds L16, beside`` (L16's anchor `widens the story` is on the page).

## E. Acceptance keys (witness, N3)

`present`: lowercase substring of the lowercased file; `gone`: exact case-sensitive substring absent; `absent_re`: Python regex, no match; `json`: row count, unique ids, one row's fields. Every touched factory file ASCII only, no CR. Global counts: lines matching the key as a case-insensitive regex in each factory/craft/*.md. The `part2b`/`part10` entries apply only with F2 (a): drop them from the block if the Lead rules otherwise.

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
   "\"touches nothing else\" with the reason",
   "as a user, an operator or a partner sees it",
   "every key business flow the change can reach",
   "ask the developer what they think the change affects",
   "an unknown cost stays unknown, never low",
   "\"run everything\" is not an analysis",
   "means run everything",
   "compared with a full run's failures",
   "read it fresh at each use",
   "tools named on this page are examples, never conditions",
   "they are not worked out twice",
   "the `check-selection` page",
   "the `regression` page",
   "the `test-design` page",
   "the `levels` page",
   "the `requirements` page",
   "the `questions-to-person` page"
  ],
  "absent_re": ["[A-Z]+-[0-9]+", "forge/", "amend:", "test-case", "onboarding"]
 },
 "factory/craft/check-selection.md": {
  "present": [
   "### ground the change",
   "what the change touches is worked out once on the `impact-analysis` page",
   "before a full run, report the important missing or extra behaviour it found",
   "check that each requirement is implemented and working, and ask whether",
   "- a contradiction the late code shows",
   "- the changed branches of the diff:"
  ],
  "gone": [
   "Ground the blast radius",
   "ground the radius beyond a code grep",
   "A file beyond the ticket's subject",
   "Distinguish refactoring evidence",
   "Before a full run compare"
  ]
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
 "factory/data/craft-pages.yaml": {
  "present": [
   "\"id\": \"report\"",
   "a place with no evidence is labelled a guess",
   "a map not checked against the product now is a finding",
   "'touches nothing else' gives its reason",
   "became a question\"\n      ],\n      \"seeded_set\": null\n    },\n    {\n      \"id\": \"check-selection\""
  ],
  "json": {
   "pages": 16,
   "row": {
    "id": "impact-analysis",
    "file": "factory/craft/impact-analysis.md",
    "title": "Impact analysis: what a change touches, by what evidence, and what it could break",
    "statements": [],
    "seeded_set": null
   }
  }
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
  "`impact-analysis` page": {"check-selection.md": 1, "requirements.md": 2, "regression.md": ">=0", "others": 0}
 }
}
```

Key notes: the row's place (after `report`, before `check-selection`) is pinned by the last craft-pages `present` key; the `json` key leaves `stages`/`read_when` out so it holds in either index form (F4); `regression.md` ">=0" lets F1 land before or after.

## Readers (the Lead's list answered, then the blind spots)

- factory/data/craft-pages.yaml (Lead: `dispatch.py context --all --owns factory/data/craft-pages.yaml` -> forge/mechanisms.json, forge/tests/test_carry.py): mechanisms.json's row `cost` says "all 15 pages" and its bytes -> changes with F6; test_carry.py (fixture `pages: []`, reads no field) -> unchanged. In flight: t-10139PKP's E pins `"pages": 15` and `impact` -> `check-selection`, `regression` -> F3, F4. Unbuilt: `pages_check.py` (page<->row: N1 lands both), `context.py` pointer (read-when, C) -> change in their cards when built.
- check-selection.md, requirements.md: Grep `craft/requirements\.md|craft/check-selection\.md|craft-pages` -i less forge/specs, forge/archive, logs: 14 hits, 6 files -- craft-pages.yaml 3, mechanisms.json 1, test_carry.py 1, owner-words.yaml 1 and worklist.yaml 2 (RECORDS), measure/runs/.../prompt.md 6 (outside READER_ROOTS, a record) -> unchanged. Readers of the moved text: Grep `Ground the blast radius|ground the radius beyond|A file beyond the ticket|Distinguish refactoring|What else may be affected|who reads and who changes it` -i less logs: 21 hits, 16 files; part2b C2-3, part10 A32 L16 -> F2; part3 C3-5 (section name "What else may be affected") -> unchanged, r2 keeps it; archive, reviews, recon -> history. The test-design spec's keys on both pages -> untouched by B.
- factory/craft/impact-analysis.md (new): Grep `impact-analysis|impact analysis` -i over the repo: 19 hits in 5 files, none in READER_ROOTS less RECORDS (owner-words.yaml is RECORDS); positive control, same shape, `check-selection` -i less forge/specs: 209 hits in 58 files. Readers after the PR: check-selection, requirements (B), regression (F1); future: `context.py` by read-when, `pages_check.py`, the critic of the sets that hold it (F5).
- Blind spots (critic.md readers line): page ids inside pages are covered by the Grep above; no factory/tools exist (the test-design spec's Glob, not re-run); the C2-1 statement map and the C3-2 `plan` set name pages by id -> F2, F5; stale base: environment check is outside this role's tools -- a tier with Bash is needed.

## Forks (questions; the draft follows each recommendation)

- F1 regression.md (sections designer's page). The page takes the radius; regression keeps coverage, the hand-over and "no regression". (a) the sections designer, in its spec, edits: the order-of-work bullet "First read the code change ... how exactly it may suffer from this change." -> "First work out the places this change may break, each with how it may suffer and its evidence, as the `impact-analysis` page says."; removes "Look for places beyond the code search: ...", "Use the defect history: ...", "A change of schema or format names existing data and older clients ..."; "Order the list by risk: ... with why." -> "Order the list by the risk the impact analysis gave each place."; "Say what the search could not see (...). A tool's own output ... no reason." -> "Carry what the impact analysis could not see into the list; repeating a tool's sentence is no reason." (its last sentence stays); keys E2: `gone` "Look for places beyond the code search", "Use the defect history", "key business flows are always weighed", "names existing data and older clients", "(dynamic calls, routes"; global counts after both land: `dynamic calls`, `older clients`, `beyond the code search`: impact-analysis.md 1, others 0 [recommended: one home, the brief's "becomes the home"]; (b) regression keeps them and the page links (the page loses its tracing core; two pages state the radius); (c) both state them until a later round (two homes now).
- F2 the spec texts that fix check-selection's grounding (K3). (a) N1 owns part2b (d1 map line, d2 C2-3 line) and part10 (d3 L16, K4) with this spec's texts [recommended: a producer and its readers in one commit; the card that says what the page holds stays true]; (b) a work-list item to the next spec round (the cards stay stale meanwhile); (c) keep L16 and the A8 grounding on check-selection, the page links (no pair c1-c3; the page is no home of its core rules).
- F3 read-when (plan rows). (a) rows 3, 18, 19, 19a; `impact` names impact-analysis alone, `check-selection` and `regression` drop `impact` (they point to the page) [recommended: one page per action where one is the home; row 18: the behaviour a fix touched is a radius]; (b) rows 3, 19, 19a, and `impact` keeps all three pages (t-10139PKP r0 as is plus this page). Owner of the edit: t-10139PKP's next round or its builder (its E pins `impact`).
- F4 order against t-10139PKP (both pin the index). (a) whichever lands second updates the other's pinned count (15 -> 16 pages) and writes this row in the then-current form (C) [recommended]; (b) this spec waits for the pointer spec.
- F5 the `plan` craft set (C3-2), which names the pages the plan and its critic are judged by. (a) add `impact-analysis` to `plan` (the plan grounds the change and names the regression) by the set owner, t-10139PKP or its successor [recommended: its criteria reach the plan critic]; (b) no set; the page is read by the pointer only and its criteria judge nothing.
- F6 forge/mechanisms.json craft-pages `cost` ("all 15 pages", bytes). (a) N1 re-measures it with `wc -c` and the row count in its commit [recommended: Fix the class]; (b) left to t-10139PKP's A3 re-measure.

## Small choices closed

- S1 Row after `report`, before `check-selection`, so the page comes first on any pointer line it shares with them (index order).
- S2 `stages: []`, `seeded_set: null` as the other rows; `statements: []` with the map line "no digest row" (d1), as `test-design`.
- S3 The page avoids "impact" as a risk word (check-selection defines `impact`, low to unknown); it ranks by "how costly a break is and how likely".
- S4 Anchor kept: "widens the story" (A32 L16's anchor) stands on the page.
- S5 From the digest, dropped: vendor names and numbers (TAP's 10 edges, the 0-100 PR score, Facebook's 99.9%), the authorship score (A15), "mocks that do not reflect the change" (the automate page's and the test-doubles designer's zone: reported in similar).
- S6 Examples on the parking permit portal, as check-selection, regression and levels.

## Sizes (estimate, not verified: no shell; `wc -c` before and after)

impact-analysis.md 0 -> ~12.3 KB; check-selection 16888 -> ~16.8 KB; requirements 21017 -> ~21.1 KB (Lead's `wc -c`); craft-pages.yaml +~1.1 KB. No set holds the page today (F5).

## similar / friction

similar: test-doubles designer (A12 "mocks that do not reflect the change give false passes": not on this page); api-and-contract designer t-10147PKP (the page links `levels` for the contract check: retarget if that line moves to api-and-contract); sections designer (F1; bug.md's "behaviour the fix touched" is a radius, F3 row 18).
friction: every new page collides with t-10139PKP's pinned index (15 pages, fixed action-to-page lists) (F4); the shared witness reads only the first json block, so keys that wait on another designer (E2) cannot sit beside E.

## Reading trail

Whole: the brief, recon t-10141PKP, the plan, the test-design spec, craft-pages.yaml, factory/RULES.md, check-selection, regression, requirements, levels, td-1/witness.py. In part: t-10139PKP spec; part2b C2-1, C2-3; part10 A32; part3 C3-2 `plan`; bug.md Verify a fix; frame Variety walk; dispatch.py READER_ROOTS; mechanisms.json, test_carry.py lines. Greps: radius words over factory/craft; each B and D OLD and the map anchor (one hit each, `-o`); the global-count terms (7 lines); readers patterns above. Size: Grep `[\s\S]{250}` multiline count. Not run (no shell): wc -c, git, the witness.
