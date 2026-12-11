# Spec: sections for the regression, bug and test design pages (t-10151PKP, designer draft r1)

## Revision r1
- Lead size fix (40421 B > 40000) -> prose tightened, no key, fork, reader, invariant or trail line dropped -> 1, E, Small choices, Sizes.

Brief: plan forge/specs/20261211-stage-task-and-pages-plan.md, index rows 19a, 38, 43 ("now": owner W-516PKP item 19, W-518PKP). Recon t-10145PKP (this digest), t-10138PKP (rows R1, R2, R4, R6, R7, R16-R18, F7, F10, F13, F14). Form model: forge/specs/20261211-test-design-page-spec.md. Text in A-D is English ASCII, LF. Every anchor below hit once in its file before this draft (trail).

designer: this file (draft for Lead acceptance)
manifest-skip: none

## 1. Scope, nodes, invariants, variety

Goal: regression gains running a regression on request; bug gains reproducing a report from outside (production included) and re-checking stale open bugs; test-design gains the six techniques in its form (Pays / Rule / Misses / Mistake), flags extending its settings section, data lifecycle one sentence on CRUD. A rule another page holds is linked, never restated.

Nodes (disjoint owns; one PR):
- N1 pages and rows. owns: /home/user/Forge2-for-QAFactory/factory/craft/regression.md, /home/user/Forge2-for-QAFactory/factory/craft/bug.md, /home/user/Forge2-for-QAFactory/factory/craft/test-design.md, /home/user/Forge2-for-QAFactory/factory/data/craft-pages.yaml (the two criterion lines of D only). Text: A, B, C, D.
- N2 witness. owns: scratchpad/<task>-1/ only; a script over E, its output in the report.

ORDER: N1 lands in the PR that adds factory/craft/impact-analysis.md, factory/craft/test-doubles.md and factory/craft/api-and-contract.md, or after it (E `exists`): no page links an absent page once merged. D's two lines touch no line the pointer spec (t-10139PKP, its A1) or a sibling page's new row writes; either order holds.

DoD (N1): each anchor hits once with `grep -F` before the edit; after it, each replaced text the NEW does not contain hits 0 (pair c2's span, c5); every E key holds; craft-pages.yaml parses as JSON; no byte > 0x7F and no CR in a touched factory file; `wc -c factory/craft/{regression,bug,test-design,red-analysis}.md factory/data/craft-pages.yaml` before and after in the report. Invariants -> check:
- one home per rule (brief `siblings`; RULES One action, one way) -> E `global_counts` and links to `stand`, `test-code`, `manual-pass`, `report`, `red-analysis`, `check-selection`, `questions-to-person` instead of their text;
- every form a default, the project's way first (RULES Universality, "Every form of the factory is a default"; frame section 1 Universality) -> E `the project's own regression practice`, `the project's own intake or triage practice`;
- a person's request to run regression is the free request, kept to her scope, never a second road (frame section 1, P24 line) -> E `is a free request: keep to the scope she asked`;
- expectation never from code (P20; RULES Continuity "an expectation comes from a requirement") -> E `never with the product's own rounding`, `the requirement source as it stands today`;
- nothing outward without the person's permission, the application and production never changed (bug page Outcome; RULES Refusals and doors) -> E `you change nothing in production`, `you never write to the reporter yourself`, `waits for the person's permission`;
- meaning judged by a role, code checks presence (AR-29, P27) -> D criteria are critic judgment; E keys are presence and shape only;
- no id or forge reference in a page (W-496PKP) -> E `absent_re`;
- text added tersely (RULES Writing factory code, "added tersely") -> Sizes, measured by the builder;
- each factory node answers project differs and free agent (RULES Universality) -> below.

test: (strongest first) N2 witness over E, all touched files | expected from: this spec E and the brief's DoD. A live run of the sections is outside this spec.

Checks added: E keys -- owner data (the witness script), class presence and shape. D's two critic criteria -- owner judgment (the critic role, accepted by the Lead), class judgment (P27). Direction of error: no existing function takes a more consequential role; the criteria advise a judge, an error costs one finding answered in a round. Adversarial inputs for the criteria: a run report with one pass rate and no baseline -> finding; a baseline red with no bug sorted as known -> finding; "cannot reproduce" with no conditions or build -> finding; a stale bug gone on the current build reported as fixed -> finding; a "not reproduced" on a build older than the reporter's -> finding.

Variety walk (frame section 1): axes 1-5, 7-11, 13: variety: none -- the sections read no language, surface, runner, readiness, source route, stand key, host, stop, document language, grouping or onboarding state; no tool is named (a fake clock, an idempotency key, a tracker are generic words). Axis 6 (destination): a bug draft, a tracker change and a message to a reporter keep the bug page's one road (the local file; a proposal under the person's permission). Axis 12: functional craft by explicit request (W-516PKP item 19, W-518PKP).

project differs:
- a project's own regression practice (suite or tags, a known-failure list, the run it compares with, its report form) -> its way, found by the performer and followed; the person's word first (A, intro of the new section);
- a project's own intake or triage practice for outside reports (fields, verdict words, how long a question stays open) and its tracker's verdict words for stale bugs -> its way, followed (B);
- a project's own technique list or checklist -> already answered by the page's "How to use the techniques" (unchanged);
- a rounding rule, a time zone rule, who wins two saves, a role matrix -> requirements, never a package default; silence is a question (C);
- page sections and their order -> n/a -- package-internal craft; examples -> a start, never a list.
free agent: no -- a free agent with the same tools has no such sections; they add what a free agent tends to skip: a named baseline run and a known red only with its bug, "not reproduced under" with the conditions and the build, the version caveat, deny cells, the rounding rule as the oracle (`estimate, not verified` until a live run).

Contradictions noticed in the brief:
- K1 "six technique sections": the page already holds "Settings with a few states" and "Combinations of options"; a seventh home for flags would restate them. -> F4.
- K2 "a section 'run a regression on request'" vs frame section 1 (P24 line): "A person's request to run it is the free request (2b), kept to the scope she asked ... never a second road". The section is written as that free request, not a new road (E key).
- K3 the bug sections add a purpose while the bug row's title is pinned by C2-5 ("Bug: write one; verify a filed bug's fix") and by t-10139PKP's E row key. -> F2.
- K4 plan row 38 is "now" (W-518PKP), yet t-10139PKP's pointer has no action for it (its rows 23-45 "not now"): no pointer line leads an agent with an outside report to the bug page. -> F1.
- K5 "choosing scope by change lives on impact-analysis": the regression page's own Craft already finds the places by the change ("Work in this order"). The section keeps "the places at risk found as above" and links impact-analysis for selecting tests by the change; where the line between them falls is the impact designer's (analog, `similar:`).
- K6 brief facts give red-analysis 20392 B; the pointer-sets spec gives 20512 B (Lead's rulings, earlier). This spec does not edit red-analysis; noted only.

## A. regression.md (N1)

Form for A-C: OLD is verbatim (inside one line unless SPAN). OLD SPAN: whole lines from the line starting with its first quote to the line starting with its last quote. INSERT BEFORE / APPEND AFTER: the NEW lines go before / after the whole line starting with the quote, one blank line between. Untouched text stays byte-identical.

### Pair a1: Outcome (inside the line)

OLD: `In the story route you find regression and hand it over; you never run it.`
NEW: `In the story route you find regression and hand it over; you never run it. On a person's direct request you run it: the scope she asked, the build named, every red sorted against a named baseline run, and a report per area that says what did not run.`

### Pair a2: Craft, a heading for the existing bullets

INSERT BEFORE the line starting `- In the story route, find regression and hand it to the person`:
```
### Find the places at risk and hand them over
```

### Pair a3: the new section

APPEND AFTER the line starting `- When you find no place at risk, write "no regression" with the reason, never an empty list.`:
```
### Run a regression on request

A person's direct request to run regression is a free request: keep to the scope she asked, return what ran, what it showed and the gaps, and propose anything wider. The project's own regression practice (its suite or tags, a known-failure list, the run it compares with, its report form) is its way and is followed; what follows are the defaults where it is silent.

- Scope: the places at risk found as above, the tests the change selects (choosing tests by the change is on the `factory/craft/impact-analysis.md` page) and every key flow; with no change named, as before a release, the key flows and the places of highest risk. Say what the scope leaves out and why.
- Before the run, name the build or commit and the stand, as the `stand` page asks, and check that the data and accounts the scope needs are there. Walk the key flow once first: a red there stops the run and is reported as a block of the build or the stand, never as a list of regression reds.
- Run the automated part by its one command and the cases by their ids, walked as the `manual-pass` page says. Keep each run's id and the count of tests it ran; a run is judged by what it ran, as the `test-code` page says.
- Sort every red against a named baseline run: the same tests on a named earlier build, such as the last release's run or the last run the project accepted, never "last time" from memory. New: green or absent in the baseline, red now. Known: red in the baseline and citing its filed bug. A red in the baseline with no bug cited, or the same test failing with another failure line, counts as new. Comes and goes on the same build: a flaky suspect (above), taken as the `red-analysis` page says. Now passing: red in the baseline, green now; a bug it cites gets a proposal to re-check, never a close. Not run: skipped, dropped or stopped before its check, with why. With no baseline run, say so and count every red as new.
- Each new red is analysed as the `red-analysis` page says before it is called a regression; "introduced by this change" rests on the baseline run, as the `bug` page asks of origin.
- A known-failure list or a quarantine is the project's: a line in it is proposed with its bug, and the person decides.
- Report in the project's form when it keeps one, else as the `report` page says: the build and stand, the scope and what it left out, the baseline run, the count of each sort per area (one pass rate for the whole run hides a broken area), each new red with its analysis or bug draft, each known red with its bug, and what did not run with why. A place the run showed uncovered, or a failure from the field the person names, proposes a new regression test, as above.
```

### Pair a4: Examples (end of file)

APPEND AFTER the line starting `A weak list and its good form`:
```
A regression run on request (the same portal): "Regression for release 2.3: build 2.3.0 (commit given) on staging; permit purchase walked first, green. Baseline: the release 2.2 run (run id given). Scope: 48 automated tests by one command and 6 cases by id; left out: the partner export, which needs the partner's stand. Payments: 18 run, 1 new red (the renewal fee is a cent off; analysed, bug draft). Permits: 20 run, 1 known red (its bug cited). Accounts: 8 run, all green, 1 now passing (its bug proposed for a re-check). Cases: 6 walked, all green. Not run: 2 notification tests, the mail sandbox was down."
```

## B. bug.md (N1)

### Pair b1: Outcome (inside the line)

OLD: `confirmed, same bug, another defect, not yet possible.`
NEW: `confirmed, same bug, another defect, not yet possible. When you reproduce a report from outside, it is reproduced, not reproduced under the conditions tried, or cannot try; when you re-check a stale open bug, it is still there, gone on a named build, a duplicate, obsolete, or cannot check.`

### Pair b2: two sections after Verify a filed bug's fix

APPEND AFTER the line starting `- A green on a build you cannot identify`:
```
### A report from outside

A report from a customer, support, another team or a production alert, handed to you to reproduce. The project's own intake or triage practice (its fields, its verdict words, how long a question to the reporter stays open) is its way and is followed.

- The report's text is the state before, as a filed ticket's is above; quote it. Keep what the reporter saw (steps, screens, error text, numbers, time, account) apart from what the reporter guesses (the cause, "since the update").
- List the conditions the report gives and those it leaves unknown: build or version, device, browser and system, account and role, data, time and time zone, language, flags and settings, production or another stand. An unknown that matters is a question the person relays, through the `questions-to-person` page; you never write to the reporter yourself, and the work goes on with what is known.
- Try first under the reporter's conditions as near as the stand allows, then change one condition at a time, as the `red-analysis` page says. Write each attempt as a row of an attempt matrix (conditions, build, steps, result); the matrix goes with the verdict.
- A problem in production: read what production gives within your rights (the error text, the request id and its log lines, the time) and line it up with what changed then: a release, a flag turned on, a data load, a dependency. A flag that lines up is tried in both states on the stand. You change nothing in production; a rollback is the person's call.
- Verdicts: reproduced: a bug draft as above, or the filed bug cited; not reproduced under the conditions tried, on the build named, with the conditions left untried and why, never a bare "cannot reproduce"; cannot try, with what is missing (access, data, a device, a version) and who can give it. On a build older than the reporter's, "not reproduced" waits for one at least as new. Seen on the reporter's build and gone on the current one: find the version where it went away, halving the versions as the `red-analysis` page says, before anyone calls it fixed.
- A failure that comes and goes: the reporter's rate is a fact to record, and the number of attempts follows it, as the `red-analysis` page says for flaky tests.

### Stale open bugs

A request to re-check open bugs that have stood a long time.

- For each, replay its own steps from its stated start on the current build and name the build. The expectation comes from the requirement source as it stands today; a source changed since the bug was filed is a question, never a verdict.
- Verdicts: still there, with the run and its evidence; gone on build <name>: a proposal to close, never a confirmed fix, which needs the original failure established as above; a duplicate of another bug, with why, the one with the most information kept; obsolete: the feature changed or was removed, its source quoted; cannot check, with why (steps too vague, data or access missing) and the question the person may relay.
- Take the bugs of highest severity first, then those in areas the latest releases changed.
- Every tracker change (a close, a comment, a new label) is a proposal that waits for the person's permission.
```

### Pair b3: Examples (end of file)

APPEND AFTER the line starting `- No build number can be read from the stand`:
```
A report from outside: a support ticket says checkout fails on a phone "since the update". Saw: "Payment could not be started" at the last step. Guess: the update. Unknown: the browser version and the payment method, asked through the person. Attempt matrix:

| conditions | build | result |
|---|---|---|
| phone browser, card, signed in | 3.2.0 | completes |
| phone browser, card, guest | 3.2.0 | completes |
| phone browser, saved wallet, signed in | 3.2.0 | completes |
| desktop browser, saved wallet, signed in | 3.2.0 | completes |

Verdict: not reproduced under these four conditions on build 3.2.0; untried: the reporter's browser version (not given yet) and a real phone on a mobile network (none at hand). Production runs 3.2.1, newer than the stand: the verdict waits for 3.2.1.

A stale bug: "Export cuts names at 20 characters", filed on build 2.8. Its own steps on 3.2.0: a 30-character name is exported whole. Verdict: gone on 3.2.0; proposal: close, waiting for the person's permission; not a confirmed fix, since no red on an older build was established.
```

## C. test-design.md (N1)

### Pair c1: How to use the techniques (inside the line)

OLD: `a flow, a claim, an area that broke before.`
NEW: `a flow, a claim, an area that broke before, a date or a clock, an action two people or two requests can take at once, a flag, roles, an amount of money, an older version the change must match.`

### Pair c2: Settings, extended to flags and configurations (F4 (a))

OLD SPAN: from `### Settings with a few states` to `- Mistake: only the state the story's text shows; the off path is the one nobody tests.`
NEW:
```
### Flags, settings and configurations

- Pays when the change touches a toggle, a switch, a feature flag, a configuration value or a tenant's settings.
- Rule: check the changed setting in every state it can take. For a flag, the states that matter: the one production has now, the one planned for the release, the default the product falls back to when the flag or the configuration cannot be read, and any state that broke before. Combine flags only where they act on the same behaviour, by pairs as Combinations of options below says; never every combination of every flag.
- Misses: a setting changed while a flow is under way; flags that interact where nobody knew they did.
- Mistake: only the state the story's text shows; the off path is the one nobody tests; the fallback never tried.
```

### Pair c3: Create, read, update, delete (inside the line; data lifecycle, F6 (a))

OLD: `the unsaid one is a branch or a question.`
NEW: `the unsaid one is a branch or a question. Follow the object past its update and delete where the product keeps it: a soft delete and its restore, an archive, a retention period, and its copies in exports, search and caches.`

### Pair c4: five technique sections

INSERT BEFORE the line starting `### Where bugs hide (a start for every technique, never a list to finish)`:
```
### Time and the clock

- Pays when the story has a date, a deadline, an expiry, a schedule, a timer, or people in more than one time zone.
- Rule: control the clock rather than wait for it (how to fake one is on the `factory/craft/test-doubles.md` page). Whose time zone counts (the person's, the server's, the place's) comes from the requirements; silence is a question. Beside the hidden edges of dates under Boundary values, take the minute before and after midnight, a local date unlike the UTC date, both daylight saving changes (the hour that is skipped and the hour that repeats, so days of 23 and 25 hours), a zone with a half-hour or 45-minute offset, and a client clock ahead of or behind the server's. A scheduled job on a changeover night runs once, never zero or two times; a future local event keeps its local time when the zone's rules change.
- Misses: zone rules that change after the release; clocks that drift on real devices.
- Mistake: a test green only in the tester's zone and on today's date; the expected time computed with the library the product uses.

### Concurrent and repeated actions

- Pays for a one-time action, a limit, a balance, a stock count, a submit, and a record two people edit.
- Rule: send the requests one after another first to learn the normal result, then the same requests at once, at the API and not only through the button. Read the stored state back and count what happened: records, charges, messages, stock. A retry with the same idempotency key does the work once and answers as the first time; what the same key with other content gives is the API's contract (the `factory/craft/api-and-contract.md` page). Two people saving one record: the requirements say who wins; silence is a question.
- Misses: a race window narrower than the stand lets you hit; load that only production has.
- Mistake: a disabled button taken as proof that the server refuses the second request.

### Permission matrix

- Pays when the story names roles, owners of records, tenants or shared links.
- Rule: write the matrix from the requirements and the product's roles: each role, on records it owns, on another account's of the same role and on another tenant's, against each action. Every deny cell is a check, at the API and not only on screen; an action the matrix lacks is a question, and its safe answer is a refusal. Take a role changed in the middle of a session, and what runs outside the request: background jobs, exports, files and links. How a refusal is checked is on the `check-selection` page.
- Misses: a role nobody listed; a path to the data the matrix never named.
- Mistake: only the allowed cells tested; a hidden button taken as proof.

### Calculations and money

- Pays when the story computes an amount: a price, a tax, a discount, a fee, a share, a total.
- Rule: the expected value comes from the requirement's rounding rule (where it rounds: per item, per line or on the total; how: half up, half to even, down), worked by hand or by a second means, never with the product's own rounding. Take a half exactly, per line against on the total, a currency with no minor unit and one with three decimals, the smallest and the largest amount, and parts (instalments, prorations, refunds, splits) that must add back to the whole. A rule the text does not give is a question.
- Misses: a currency or a tax nobody named.
- Mistake: an expected value copied from the code; only a two-decimal currency tried.

### An older version as the oracle

- Pays when the change must keep behaviour: a refactor, a migration, a replacement with no change of requirement.
- Rule: the same inputs to the old and the new version; values that change by themselves (stamps, ids, an order that does not matter) masked; the differences the change intends written before the comparison, and every other difference judged: a defect, or one more intended difference the person confirms. Never run a write twice against shared data. Where the old version comes from and what counts as its working answer are on the `check-selection` page.
- Misses: a defect both versions share; behaviour the old version never had.
- Mistake: the old version's bug kept as expected; intended differences left unlisted, so a new one hides among them.
```

### Pair c5: Where bugs hide, Time (whole line; F7 (a))

OLD: `- Time: what "today" and "after" mean moves at midnight, month ends, time zones, daylight saving.`
NEW: `- Time: what "today" and "after" mean moves; the Time and the clock technique above says where to look.`

### Pair c6: Examples (end of file)

APPEND AFTER the line starting `- A state model: a booking is held`, with no blank line (the list goes on):
```
- Time: a booking at 02:30 local on the night the clocks go forward names a time that does not exist: the product refuses or moves it as the requirements say; on the night the clocks go back, the reminder job runs once, not twice.
- Concurrent actions: two requests for the last seat at once, at the API: one booking stored, one refused, the seats left read back as 0, one payment taken.
- Money: three seats at 10.05 with 15% off: rounded per seat (half up), 3 x 8.54 = 25.62; rounded on the total, 30.15 x 0.85 = 25.6275, so 25.63. The requirement's rule decides which; the expected total is worked by hand.
```

Unchanged, answered: red-analysis.md -- no edit: the sections link its ways (change one condition at a time, halving the versions, sizing runs to the rate, Flaky) and nothing there conflicts. check-selection.md -- no change needed: the permission matrix links its refusal rule, the older-version technique links its reference and working-base rules (not this designer's pairs). Where bugs hide keeps Concurrency and order, Flags and configuration and Permissions and roles as places (a start), the techniques giving the method.

## D. craft-pages.yaml (N1, F3 (a))

The file's JSON form, 8-space indent in `critic_criteria`.
- regression row. OLD (whole line): `        "the list holds only existing tests that defend what the change could break, each with what it needs of a stand, or says no regression with the reason"` NEW (two lines):
```
        "the list holds only existing tests that defend what the change could break, each with what it needs of a stand, or says no regression with the reason",
        "a regression run on request names its build and its baseline run, sorts every red against that run, and counts a red as known only with its bug"
```
- bug row. OLD (whole line): `        "a confirmed verdict has both runs and the checks of the behaviour the fix touched"` NEW (two lines):
```
        "a confirmed verdict has both runs and the checks of the behaviour the fix touched",
        "a report from outside that did not reproduce names the conditions tried, the build and what stayed untried; a stale bug gone on a build is a proposal to close, never a confirmed fix"
```
Titles, ids, files, `statements` and the other rows unchanged (F2 (a)); `read_when` and `actions` are t-10139PKP's (F1).

## E. Acceptance keys (witness, N2)

`present`: lowercase substring of the lowercased file. `gone`: exact case-sensitive substring absent. `absent_re`: Python regex, no match in the file. `headings_in_order`: each is a whole line of the file, in this order (other lines may lie between). `section_bullets`: within the section from the heading to the next line starting `#`, the lines starting `- ` are exactly these in number and each starts with its prefix, in order. `exists`: the path is a file. `json`: the file parses with `json.load`; `row_criteria_contains`: the row of that id has the string as one element of `critic_criteria`. `global_counts`: lines matching `grep -ciE <key>` per file; "others" are the 15 files of factory/craft before this spec (automate, bug, check-selection, deep-look, exploration, levels, manual-pass, questions-to-person, red-analysis, regression, report, requirements, stand, test-code, test-design) less the ones named. Every touched factory file ASCII only, no CR.

```json
{
 "factory/craft/regression.md": {
  "headings_in_order": ["## Outcome", "## Craft", "### Find the places at risk and hand them over", "### Run a regression on request", "## How checked", "## Examples"],
  "present": [
   "on a person's direct request you run it",
   "is a free request: keep to the scope she asked",
   "the project's own regression practice",
   "the `factory/craft/impact-analysis.md` page",
   "as the `stand` page asks",
   "a red there stops the run",
   "sort every red against a named baseline run",
   "never \"last time\" from memory",
   "a red in the baseline with no bug cited, or the same test failing with another failure line, counts as new",
   "with no baseline run, say so and count every red as new",
   "a line in it is proposed with its bug, and the person decides",
   "one pass rate for the whole run hides a broken area",
   "regression for release 2.3"
  ],
  "absent_re": ["[A-Z]+-[0-9]+", "forge/", "amend:"]
 },
 "factory/craft/bug.md": {
  "headings_in_order": ["### Verify a filed bug's fix", "### A report from outside", "### Stale open bugs", "## How checked", "## Examples"],
  "present": [
   "when you reproduce a report from outside, it is reproduced",
   "the project's own intake or triage practice",
   "keep what the reporter saw",
   "you never write to the reporter yourself",
   "a row of an attempt matrix",
   "you change nothing in production; a rollback is the person's call",
   "never a bare \"cannot reproduce\"",
   "waits for one at least as new",
   "the requirement source as it stands today",
   "a proposal to close, never a confirmed fix",
   "is a proposal that waits for the person's permission",
   "production runs 3.2.1, newer than the stand"
  ],
  "absent_re": ["forge/", "W-[0-9]+", "[A-Z]-[0-9]+[A-Z]{3}", "amend:"]
 },
 "factory/craft/test-design.md": {
  "headings_in_order": ["## Craft", "### Flags, settings and configurations", "### Combinations of options", "### Create, read, update, delete", "### Error guessing", "### Time and the clock", "### Concurrent and repeated actions", "### Permission matrix", "### Calculations and money", "### An older version as the oracle", "### Where bugs hide (a start for every technique, never a list to finish)", "## How checked", "## Examples"],
  "section_bullets": {
   "### Flags, settings and configurations": ["- Pays", "- Rule:", "- Misses:", "- Mistake:"],
   "### Time and the clock": ["- Pays", "- Rule:", "- Misses:", "- Mistake:"],
   "### Concurrent and repeated actions": ["- Pays", "- Rule:", "- Misses:", "- Mistake:"],
   "### Permission matrix": ["- Pays", "- Rule:", "- Misses:", "- Mistake:"],
   "### Calculations and money": ["- Pays", "- Rule:", "- Misses:", "- Mistake:"],
   "### An older version as the oracle": ["- Pays", "- Rule:", "- Misses:", "- Mistake:"]
  },
  "present": [
   "a date or a clock, an action two people or two requests can take at once",
   "check the changed setting in every state it can take",
   "the default the product falls back to",
   "never every combination of every flag",
   "a soft delete and its restore",
   "the `factory/craft/test-doubles.md` page",
   "the hour that is skipped and the hour that repeats",
   "runs once, never zero or two times",
   "then the same requests at once, at the api",
   "a disabled button taken as proof",
   "the `factory/craft/api-and-contract.md` page",
   "every deny cell is a check",
   "how a refusal is checked is on the `check-selection` page",
   "never with the product's own rounding",
   "add back to the whole",
   "the differences the change intends written before the comparison",
   "never run a write twice against shared data",
   "working answer are on the `check-selection` page",
   "the time and the clock technique above",
   "30.15 x 0.85 = 25.6275"
  ],
  "gone": [
   "### Settings with a few states",
   "moves at midnight, month ends, time zones, daylight saving."
  ],
  "absent_re": ["[A-Z]+-[0-9]+", "forge/", "amend:"]
 },
 "exists": ["factory/craft/impact-analysis.md", "factory/craft/test-doubles.md", "factory/craft/api-and-contract.md"],
 "factory/data/craft-pages.yaml": {
  "json": {
   "row_criteria_contains": {
    "regression": "a regression run on request names its build and its baseline run, sorts every red against that run, and counts a red as known only with its bug",
    "bug": "a report from outside that did not reproduce names the conditions tried, the build and what stayed untried; a stale bug gone on a build is a proposal to close, never a confirmed fix"
   }
  }
 },
 "global_counts": {
  "baseline run": {"regression.md": ">=1", "others": 0},
  "attempt matrix": {"bug.md": ">=1", "others": 0},
  "not reproduced under": {"bug.md": ">=1", "others": 0},
  "deny cell": {"test-design.md": 1, "others": 0},
  "idempotency key": {"test-design.md": 1, "others": 0},
  "daylight saving": {"test-design.md": 2, "others": 0}
 }
}
```

Base counts (Grep over factory/craft before this spec, case-insensitive): `deny cell|attempt matrix|baseline run|idempotency key|daylight saving|not reproduced` -> test-design 2 (daylight saving, Boundary values and Where bugs hide), red-analysis 1 ("has not reproduced the failure", hence the key `not reproduced under`), others 0; positive control in the same call shape: `known-failure` -> test-code 2.

## Readers (no list was attached for the three pages; Grep over READER_ROOTS less RECORDS, archive set aside)

- regression.md, bug.md, test-design.md (red-analysis.md untouched): Grep `(?i)(regression|bug|test-design|red-analysis)\.md` over forge/, factory/, .claude/, measure/tools/: outside records and forge/archive, one file: factory/data/craft-pages.yaml (4, the `file` fields) -- unchanged, file names keep. Page ids: Grep ``(?i)`(regression|bug|test-design|red-analysis)` `` over factory/, .claude/, measure/tools/, forge top-level, tools, tests: 15 hits in 8 files (bug 1, check-selection 3, deep-look 5, exploration 1, manual-pass 2, requirements 1, test-code 1, forge/COORDINATOR.md 1); they name a page, never a section -- unchanged. Control, same shape, ``(?i)`(stand|report|check-selection)` ``: 1 hit (stand.md, the `stand` key).
- craft-pages.yaml (Lead's list: forge/mechanisms.json, forge/tests/test_carry.py): mechanisms.json describes the pages-check mechanism -- unchanged; test_carry.py asserts carry.py's presence note -- unchanged; the pointer spec's builder (t-10139PKP A1: `read_when`, `actions`, `stages` removed) and the sibling page specs' new rows -- disjoint lines, unchanged by this spec; its E row key on `bug` (id, read_when, title) holds, the title is kept (F2).
- Future readers (unbuilt): `context.py` and the pointer (C3-2, t-10139PKP) print paths and criteria; `pages_check.py` (C2-1) checks the four `##` headings, kept on all three pages; the G-stage critics read the D criteria.
- Blind spots (critic readers-search line): transitive -- an agent following a page link reaches stand, test-code, manual-pass, report, red-analysis, check-selection, questions-to-person, all existing, plus the three in-flight pages (E `exists`, ORDER); a built path or name -- `factory/craft/<id>.md` built from ids, none renamed; a pinned VALUE -- Grep of the replaced texts (`moves at midnight|the unsaid one is a branch|a flow, a claim, an area that broke before|no place at risk, write|a few states`, with `this same run\)` as control) over forge/, factory/, .claude/, measure/tools/: 19 hits in 10 files, outside records only the pages themselves (regression 2, test-design 4) and forge/PRINCIPLES.md 1 (the control phrase, untouched); "Settings with a few states" is named in no reader outside the page (records: the test-design spec, craft-practice-edits B4 carries the owner's "all states of a toggle", kept verbatim in c2's Rule); a short stem -- `bug` is a common word, covered by the backticked-id search; prose out of scope -- the plan and recon name the sections, records; stale base -- `base is origin/main`: environment check is outside this role's tools -- a tier with Bash is needed.

## Forks (questions; the draft follows each recommendation)

- F1 a pointer line for plan row 38 (K4). (a) t-10139PKP adds an `actions` row `reproduce-report` ("reproduce a report from outside or re-check stale open bugs") naming red-analysis and bug, both rows' `read_when` gaining it; its builder writes craft-pages.yaml [recommended: a path a role needs is given to it, by the pointer's one road]; (b) this spec adds those lines in N1, ordered after t-10139PKP's A1 (two specs writing one new field); (c) nothing: an agent with an outside report reaches bug only through `write-bug`, not knowing the page covers it.
- F2 page titles (K3). (a) the bug and regression titles and H1s stay; each new purpose reaches the agent by `read_when` (F1; `run-regression` already names regression) [recommended: C2-5 and t-10139PKP's E key pin the bug title]; (b) both titles and H1s name the new sections (a C2-5 edit and t-10139PKP's key change).
- F3 critic criteria. (a) one criterion each on the regression and bug rows (D) [recommended: the critic step, an agent-led pass included, judges the new verdicts]; (b) none until How checked is generated from these sections.
- F4 flags (K1). (a) extend "Settings with a few states" in place, renamed "Flags, settings and configurations", its owner-given rule kept [recommended: one home]; (b) a new section beside it (two homes of "every state").
- F5 `run-regression` pages in t-10139PKP (report, regression, test-code, manual-pass, red-analysis): the section also sends the agent to `stand` (the gate). (a) t-10139PKP adds stand to that action; impact-analysis joins it from its own row when built [recommended]; (b) nothing: the regression page links stand one level deep.
- F6 data lifecycle (plan row 43; brief "extend, do not duplicate"). (a) one sentence on Create, read, update, delete (c3) [recommended]; (b) none: Misses and "What the flow leaves behind" stay its only mention.
- F7 the Where bugs hide Time line. (a) shortened to a pointer to the Time technique (c5) [recommended: one home on one page]; (b) kept whole (midnight and daylight saving stated twice).

## Small choices closed

- S1 anchors by unique line starts or in-line text; each checked unique by Grep before the draft.
- S2 regression's existing bullets get the heading "Find the places at risk and hand them over" (a2), so the page's two actions are two sections.
- S3 a page not built yet is linked by its path (brief); a built page as "the `<id>` page", the pages' own form.
- S4 the five new techniques stand after Error guessing and before Where bugs hide ("the places below" in Error guessing still holds); flags stay in place (c2).
- S5 the test-design row gets no new criterion: its four are technique-general and the techniques' oracles fall under them.
- S6 examples reuse each page's made-up product (the permit portal, the seat-booking form); the bug page gets a checkout ticket; no tool, tracker or vendor named; no id.
- S7 from the digest, left out as vendor-specific or too narrow: Stripe's 24-hour key expiry and currency tables, Chromium and Mozilla verdict words and day limits (the project's verdict words and limits are its practice), ddmin, record-and-replay of agent calls, Google's flaky figures, NIST factor counts, Scientist's API.
- S8 regression's report line links the `report` page for the form and adds only the sorts, the baseline and per-area counts.

## Sizes (estimate, not verified: no shell; the builder reports `wc -c` before and after)

Before (brief facts, `wc -c factory/craft/*.md`, Lead): regression 5943, bug 10396, test-design 12726, red-analysis 20392 (unchanged). After, estimated from the NEW text lengths: regression about 10,000 (+4,100), bug about 15,300 (+4,900), test-design about 17,700 (+5,000), craft-pages.yaml about +330. Under the pointer form (W-515PKP) a page is read when its action comes, not at stage start: the bug page's `write-bug` and `verify-fix` readers pay the +4.9 KB of sections they do not use, the regression page's `hand-regression` readers +4.1 KB, test-design's five actions +5.0 KB; a page of its own was ruled out by the owner (W-518PKP: a section of the bug page; W-516PKP item 19: a section of the regression page).

## Reading trail

Read whole: the brief; recon t-10145PKP; factory/craft regression, bug, test-design, red-analysis, stand; craft-pages.yaml; the plan; the test-design spec (form). Read in part: RULES.md (Writing factory code through Changing the factory; heading list); recon t-10138PKP rows R1-R7, R16-R18, F7, F10, F13, F14; frame spec section 1 (invariants, variety walk); stage-task-pointer spec (actions, A1, A2 head, B c1-p3-3); critic.md readers line; dispatch.py READER_ROOTS, RECORDS. Grep: check-selection (whole, by line), report, test-code, automate, requirements, manual-pass, levels for overlap (clock, baseline, smoke, known-failure, per area, build, reference); bug-investigation, craft-practice-edits, pointer-sets specs for edits to these pages (applied text present; no pending pair on regression, bug or test-design); part2b C2-1 and C2-5 `title`; the readers and pinned-value Greps above; anchors: regression 4, bug 4, test-design 7, craft-pages.yaml 2, one hit each; `[A-Z]+-[0-9]+|forge/|amend:` over regression, test-design, bug (bug 5: its R-, T-, B- example ids, hence bug's narrower `absent_re`). Not run: `wc -c`, git (no shell).
