# Spec: sections for the regression, bug and test design pages (t-10151PKP, designer draft r2)

## Revision r3
- P1 (review forge/specs/reviews/20261212-page-specs-r2-review-b.md) -> E keys run by td-1/witness.py (`exists`, `section_bullets`, `json` replaced; legend cut; the two `exists` mentions follow) -> 1, E, Readers.

## Revision r2 (full rewrite: section 1 changes)
Review forge/specs/reviews/20261212-page-sections-review.md; rulings forge/specs/20261212-page-specs-lead-rulings.md (R1-R9).
- 1 -> rulings carried: owns D lines and mechanisms.json, ORDER (R1), E action and ids, pointer keys as readers; received pairs stay with their specs (R6) -> 1, D, E, Readers.
- 2, 3 -> critic's NEW -> c4. 4 -> critic's NEW -> b2. 7 -> critic's NEW -> c2. 8 -> critic's NEW -> b3.
- 5 -> retry links `api-and-contract` (R7); E count moved; "others" over the landing tree -> c4, E.
- 6 -> the person's word first; the project's verdict words -> a3, b2, E.
- 9 -> `<id>` link form; keys renamed -> a3, c4, E, S3. 10 -> criterion text -> D, E. 11 -> new anchor -> a2.
- 12 -> `absent_re` widened; the siblings' regexes a node for the Lead -> E.
- R4 -> action text -> D. R5 -> nothing pinned; cost re-measured -> 1, D. R7 -> refusal links -> c4. R8 -> results place -> b4, a3. R9 -> store after approval -> a3, b2.

Brief: plan forge/specs/20261211-stage-task-and-pages-plan.md, index rows 19a, 38, 43 (owner W-516PKP item 19, W-518PKP). Recon t-10145PKP, t-10138PKP (R1, R2, R4, R6, R7, R16-R18, F7, F10, F13, F14). Form model: forge/specs/20261211-test-design-page-spec.md. A-D text: English ASCII, LF.

designer: this file (draft for Lead acceptance)
manifest-skip: none

## 1. Scope, nodes, invariants, variety

Goal: regression gains a run on request; bug gains a report from outside (production included) and stale open bugs; test-design gains six techniques in its form, flags extending settings, data lifecycle on CRUD. Other pages' rules linked, never restated; the content brings its pointer line (R2).

Nodes (disjoint owns; one PR):
- N1 pages, rows, cost. owns: /home/user/Forge2-for-QAFactory/factory/craft/regression.md, /home/user/Forge2-for-QAFactory/factory/craft/bug.md, /home/user/Forge2-for-QAFactory/factory/craft/test-design.md, /home/user/Forge2-for-QAFactory/factory/data/craft-pages.yaml (D only: one `actions` row, three `read_when` ids, two criteria), /home/user/Forge2-for-QAFactory/forge/mechanisms.json (the craft-pages row's `cost`). Text: A-D.
- N2 witness. owns: scratchpad/<task>-1/ only; `python3 -I /tmp/claude-0/s/677096537136/scratchpad/td-1/witness.py <root> forge/specs/20261211-page-sections-spec.md`, its output in the report.

ORDER (R1): the pointer spec's N1, then test-case, test-data, impact-analysis, api-and-contract, test-doubles, then this N1; E's three file keys hold at landing. Anchors re-grepped on the pages as earlier landings leave them (R6); impact-analysis's regression.md pairs and test-data's bug.md pair touch none (`- Work in this order.` survives).

DoD (N1): each anchor hits once with `grep -F` before the edit; after it, each replaced text the NEW does not contain hits 0 (c2's span, c5, b4); every E key holds; craft-pages.yaml parses as JSON; mechanisms.json's craft-pages `cost` re-measured (`grep -c . factory/data/craft-pages.yaml`, `wc -c`), the command in the commit; no byte > 0x7F and no CR in a touched factory file; `wc -c` of the three pages and craft-pages.yaml before and after in the report. Invariants -> check:
- one home per rule (brief `siblings`; RULES One action, one way; R7) -> E `global_counts` and links to `stand`, `test-code`, `manual-pass`, `report`, `red-analysis`, `check-selection`, `questions-to-person`, `impact-analysis`, `test-doubles`, `api-and-contract`;
- every form a default, the person's word first, then the project's way (RULES Universality "Every form of the factory is a default"; frame section 1 Universality) -> E `the person's word comes first; then the project's own regression practice`, `the project's own intake or triage practice`, `the project's own words for these verdicts`;
- a person's request to run regression is the free request, kept to her scope, never a second road (frame section 1, P24 line; P32) -> E `is a free request: keep to the scope she asked`;
- expectation never from code, an unsettled one a gap (P20; RULES Continuity) -> E `never with the product's own rounding`, `its expected result open until answered`, `unanswered stays a gap`;
- nothing outward without the person's approval; the application and production never changed (bug Outcome; RULES Refusals and doors; R9) -> E `you change nothing in production`, `you never write to the reporter yourself`, `only after the person approves`;
- a page never assumes a story record (R8, P32) -> E `where the work keeps its results`, bug `gone` "under the story folder";
- meaning judged by a role, code checks presence (AR-29, P27) -> D criteria are critic judgment; E keys presence and shape only;
- every field read has a producer (RULES Continuity) -> the `reproduce-report` row lands with the two rows naming it (C2-1 K7);
- no id or forge reference in a page (W-496PKP) -> E `absent_re`;
- text added tersely (RULES Writing factory code) -> Sizes;
- each factory node answers project differs and free agent (RULES Universality) -> below.

test: (strongest first) N2 witness over E, all touched files | expected from: this spec E and the brief's DoD. A live run of the sections is outside this spec.

Checks added: E keys -- data (witness), presence/shape. D criteria -- judgment (critic, accepted by the Lead), P27. D ids and action -- data (C2-1 K7, unbuilt), xref. Direction of error: none more consequential; a criterion costs one finding, a pointer line one page read. Adversarial (-> finding): one pass rate, no baseline; a red with no bug sorted known; bare "cannot reproduce"; a stale bug gone reported fixed; "not reproduced" on an older build.

Variety walk (frame section 1): axes 1-5, 7-11, 13: variety: none -- the text reads no axis value and names no tool. Axis 6: drafts, tracker changes, reporter messages keep the bug page's one road (results place; store after approval, R9). Axis 12: functional craft by request (W-516PKP item 19, W-518PKP).

project differs: regression practice (a3), intake/triage practice, stale-bug verdict words and staleness rule (b2) -> the person's word, then the project's way, then the default; a technique checklist -> the page's "How to use" (unchanged); rounding, time zone, who wins two saves, a role matrix -> requirements, silence a question (c4); sections, order, the action row -> n/a -- package-internal.
free agent: no -- adds what a free agent skips: a named baseline, known reds only with bugs, "not reproduced under" with conditions and build, deny cells, the rounding rule as oracle (`estimate, not verified`).

Contradictions (r0, closed): K1 six sections vs settings/combinations -> F4; K2 vs P24 free request -> E; K3 pinned bug title -> F2; K4 row 38 no action -> F1; K5 scope by change -> impact-analysis F1 (R6); K6 red-analysis bytes differ, not edited.

## A. regression.md

Form: OLD verbatim, in one line unless SPAN (whole lines, first quote's to last quote's). INSERT BEFORE / APPEND AFTER the whole line starting with the quote, one blank line between. The rest byte-identical.

### Pair a1: Outcome (inside the line)

OLD: `In the story route you find regression and hand it over; you never run it.`
NEW: `In the story route you find regression and hand it over; you never run it. On a person's direct request you run it: the scope she asked, the build named, every red sorted against a named baseline run, and a report per area that says what did not run.`

### Pair a2: Craft, a heading for the hand-over bullets

INSERT BEFORE the line starting `- Work in this order.`:
```
### Find the places at risk and hand them over
```

### Pair a3: the new section

APPEND AFTER the line starting `- When you find no place at risk, write "no regression" with the reason, never an empty list.`:
```
### Run a regression on request

A person's direct request to run regression is a free request: keep to the scope she asked, return what ran, what it showed and the gaps, and propose anything wider. The person's word comes first; then the project's own regression practice (its suite or tags, a known-failure list, the run it compares with, its report form) is its way and is followed; what follows are the defaults where both are silent.

- Scope: the places at risk found as above, the tests the change selects (choosing tests by the change is on the `impact-analysis` page) and every key flow; with no change named, as before a release, the key flows and the places of highest risk. Say what the scope leaves out and why.
- Before the run, name the build or commit and the stand, as the `stand` page asks, and check that the data and accounts the scope needs are there. Walk the key flow once first: a red there stops the run and is reported as a block of the build or the stand, never as a list of regression reds.
- Run the automated part by its one command and the cases by their ids, walked as the `manual-pass` page says. Keep each run's id and the count of tests it ran; a run is judged by what it ran, as the `test-code` page says.
- Sort every red against a named baseline run: the same tests on a named earlier build, such as the last release's run or the last run the project accepted, never "last time" from memory. New: green or absent in the baseline, red now. Known: red in the baseline and citing its filed bug. A red in the baseline with no bug cited, or the same test failing with another failure line, counts as new. Comes and goes on the same build: a flaky suspect (above), taken as the `red-analysis` page says. Now passing: red in the baseline, green now; a bug it cites gets a proposal to re-check, never a close. Not run: skipped, dropped or stopped before its check, with why. With no baseline run, say so and count every red as new.
- Each new red is analysed as the `red-analysis` page says before it is called a regression; "introduced by this change" rests on the baseline run, as the `bug` page asks of origin.
- A known-failure list or a quarantine is the project's: a line in it is a proposal with its bug, and it reaches the project only after the person approves.
- Report in the project's form when it keeps one, else as the `report` page says, where the work keeps its results (on a flow, the story record): the build and stand, the scope and what it left out, the baseline run, the count of each sort per area (one pass rate for the whole run hides a broken area), each new red with its analysis or bug draft, each known red with its bug, and what did not run with why. A place the run showed uncovered, or a failure from the field the person names, proposes a new regression test, as above.
```

### Pair a4: Examples (end of file)

APPEND AFTER the line starting `A weak list and its good form`:
```
A regression run on request (the same portal): "Regression for release 2.3: build 2.3.0 (commit given) on staging; permit purchase walked first, green. Baseline: the release 2.2 run (run id given). Scope: 48 automated tests by one command and 6 cases by id; left out: the partner export, which needs the partner's stand. Payments: 18 run, 1 new red (the renewal fee is a cent off; analysed, bug draft). Permits: 20 run, 1 known red (its bug cited). Accounts: 8 run, all green, 1 now passing (its bug proposed for a re-check). Cases: 6 walked, all green. Not run: 2 notification tests, the mail sandbox was down."
```

## B. bug.md

### Pair b1: Outcome (inside the line)

OLD: `confirmed, same bug, another defect, not yet possible.`
NEW: `confirmed, same bug, another defect, not yet possible. When you reproduce a report from outside, it is reproduced, not reproduced under the conditions tried, or cannot try; when you re-check a stale open bug, it is still there, gone on a named build, a duplicate, obsolete, or cannot check.`

### Pair b2: two sections after Verify a filed bug's fix

APPEND AFTER the line starting `- A green on a build you cannot identify`:
```
### A report from outside

A report from a customer, support, another team or a production alert, handed to you to reproduce. The person's word comes first; the project's own intake or triage practice (its fields, its verdict words, how long a question to the reporter stays open) is its way and is followed.

- The report's text is the state before, as a filed ticket's is above; quote it. Keep what the reporter saw (steps, screens, error text, numbers, time, account) apart from what the reporter guesses (the cause, "since the update").
- List the conditions the report gives and those it leaves unknown: build or version, device, browser and system, account and role, data, time and time zone, language, flags and settings, production or another stand. An unknown that matters is a question the person relays, through the `questions-to-person` page; you never write to the reporter yourself, and the work goes on with what is known.
- Try first under the reporter's conditions as near as the stand allows, then change one condition at a time, as the `red-analysis` page says. Write each attempt as a row of an attempt matrix (conditions, build, steps, result); the matrix goes with the verdict.
- A problem in production: read what production gives within your rights (the error text, the request id and its log lines, the time) and line it up with what changed then: a release, a flag turned on, a data load, a dependency. A flag that lines up is tried in both states on the stand. You change nothing in production; a rollback is the person's call.
- Verdicts: reproduced: a bug draft as above, or the filed bug cited; not reproduced under the conditions tried, on the build named, with the conditions left untried and why, never a bare "cannot reproduce"; cannot try, with what is missing (access, data, a device, a version) and who can give it. On a build older than the reporter's, "not reproduced" waits for one at least as new. Seen on the reporter's build and gone on the current one: find the version where it went away, halving the versions as the `red-analysis` page says, before anyone calls it fixed.
- A failure that comes and goes: the reporter's rate is a fact to record, and the number of attempts follows it, as the `red-analysis` page says for flaky tests.

### Stale open bugs

A request to re-check open bugs that have stood a long time. The person's word comes first; the project's own words for these verdicts and its rule for when a bug counts as stale are its way and are followed.

- For each, replay its own steps from its stated start on the current build and name the build. The expectation comes from the requirement source as it stands today; a source that changed since the bug was filed gives the verdict obsolete when it removed or replaced the behaviour, quoted, and is a question when it leaves unclear whether the bug still breaks it.
- Verdicts: still there, with the run and its evidence; gone on build <name>: a proposal to close, never a confirmed fix, which needs the original failure established as above; a duplicate of another bug, with why, the one with the most information kept; obsolete, with the changed source quoted; cannot check, with why (steps too vague, data or access missing) and the question the person may relay.
- Take the bugs of highest severity first, then those in areas the latest releases changed.
- Every tracker change (a close, a comment, a new label) is a proposal and reaches the tracker only after the person approves.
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

Verdict: none yet. Not reproduced so far under these four conditions on build 3.2.0; untried: the reporter's browser version (not given yet) and a real phone on a mobile network (none at hand). Production runs 3.2.1, newer than the stand: "not reproduced" waits for 3.2.1.

A stale bug: "Export cuts names at 20 characters", filed on build 2.8. Its own steps on 3.2.0: a 30-character name is exported whole. Verdict: gone on 3.2.0; proposal: close, after the person approves; not a confirmed fix, since no red on an older build was established.
```

### Pair b4: where a bug is kept (results place ruling)

- OLD: `else in the default form under the story folder.` NEW: `else in the default form where the work keeps its results (on a flow, the story record).`
- OLD (whole line): `- The default place is under the story folder. When the project's bug place is a folder under a product root, write the bug under the story folder until the person says yes to that folder.` NEW: `- The default place is where the work keeps its results (on a flow, the story record). When the project's bug place is a folder under a product root, write the bug in that default place until the person says yes to that folder.`
- OLD: `(this story's bugs, the project's tracker)` NEW: `(the bugs this work already drafted, the project's tracker)`

(The Examples' "this story's bugs" stays: that example is a flow.)

## C. test-design.md

### Pair c1: How to use the techniques (inside the line)

OLD: `a flow, a claim, an area that broke before.`
NEW: `a flow, a claim, an area that broke before, a date or a clock, an action two people or two requests can take at once, a flag, roles, an amount of money, an older version the change must match.`

### Pair c2: Settings, extended to flags and configurations (fork four, a)

OLD SPAN: from `### Settings with a few states` to `- Mistake: only the state the story's text shows; the off path is the one nobody tests.`
NEW:
```
### Flags, settings and configurations

- Pays when the change touches a toggle, a switch, a feature flag, a configuration value or a tenant's settings.
- Rule: check the changed setting in every state it can take. For a flag, the states that matter: the one production has now, the one planned for the release, the default the product falls back to when the flag or the configuration cannot be read, and any state that broke before. Flags that act on the same behaviour are combined: two in all their joint states, three or more as Combinations of options below says; never every combination of every flag.
- Misses: a setting changed while a flow is under way; flags that interact where nobody knew they did.
- Mistake: only the state the story's text shows; the off path is the one nobody tests; the fallback never tried.
```

### Pair c3: Create, read, update, delete (inside the line; fork six, a)

OLD: `the unsaid one is a branch or a question.`
NEW: `the unsaid one is a branch or a question. Follow the object past its update and delete where the product keeps it: a soft delete and its restore, an archive, a retention period, and its copies in exports, search and caches.`

### Pair c4: five technique sections

INSERT BEFORE the line starting `### Where bugs hide (a start for every technique, never a list to finish)`:
```
### Time and the clock

- Pays when the story has a date, a deadline, an expiry, a schedule, a timer, or people in more than one time zone.
- Rule: control the clock rather than wait for it (how to fake one is on the `test-doubles` page). Whose time zone counts (the person's, the server's, the place's) comes from the requirements; silence is a question. Beside the hidden edges of dates under Boundary values, take the minute before and after midnight, a local date unlike the UTC date, both daylight saving changes (the hour that is skipped and the hour that repeats, so days of 23 and 25 hours), a zone with a half-hour or 45-minute offset, and a client clock ahead of or behind the server's. A scheduled job on a changeover night runs once, never zero or two times; a future local event keeps its local time when the zone's rules change.
- Misses: zone rules that change after the release; clocks that drift on real devices.
- Mistake: a test green only in the tester's zone and on today's date; the expected time computed with the library the product uses.

### Concurrent and repeated actions

- Pays for a one-time action, a limit, a balance, a stock count, a submit, and a record two people edit.
- Rule: send the requests one after another first to learn the normal result, then the same requests at once, at the API and not only through the button. Read the stored state back and count what happened: records, charges, messages, stock. A retry is checked as the `api-and-contract` page says for a repeated call. Two people saving one record: the requirements say who wins; silence is a question.
- Misses: a race window narrower than the stand lets you hit; load that only production has.
- Mistake: a disabled button taken as proof that the server refuses the second request.

### Permission matrix

- Pays when the story names roles, owners of records, tenants or shared links.
- Rule: write the matrix from the requirements and the product's roles: each role, on records it owns, on another account's of the same role and on another tenant's, against each action. Every deny cell is a check, at the API and not only on screen; an action the matrix lacks is a question, its expected result open until answered; meanwhile an access the product grants there is reported as a risk, never as a pass. Take a role changed in the middle of a session, and what runs outside the request: background jobs, exports, files and links. How a refusal is checked is on the `check-selection` page, and its control on the `test-code` page.
- Misses: a role nobody listed; a path to the data the matrix never named.
- Mistake: only the allowed cells tested; a hidden button taken as proof.

### Calculations and money

- Pays when the story computes an amount: a price, a tax, a discount, a fee, a share, a total.
- Rule: the expected value comes from the requirement's rounding rule (where it rounds: per item, per line or on the total; how: half up, half to even, down), worked by hand or by a second means, never with the product's own rounding. Take a half exactly, per line against on the total, a currency with no minor unit and one with three decimals, the smallest and the largest amount, and parts (instalments, prorations, refunds, splits) that must add back to the whole. A rule the text does not give is a question.
- Misses: a currency or a tax nobody named.
- Mistake: an expected value copied from the code; only a two-decimal currency tried.

### An older version as the oracle

- Pays when the change must keep behaviour: a refactor, a migration, a replacement with no change of requirement.
- Rule: the same inputs to the old and the new version; values that change by themselves (stamps, ids, an order that does not matter) masked; the differences the change intends written before the comparison, and every other difference judged against the requirements: a defect of the new version, an old defect the new one fixed, or one more intended difference the person confirms; one the requirements do not settle goes to the person, before and now shown, and unanswered stays a gap. Never run a write twice against shared data. Where the old version comes from and what counts as its working answer are on the `check-selection` page.
- Misses: a defect both versions share; behaviour the old version never had.
- Mistake: the old version's bug kept as expected; intended differences left unlisted, so a new one hides among them.
```

### Pair c5: Where bugs hide, Time (whole line; fork seven, a)

OLD: `- Time: what "today" and "after" mean moves at midnight, month ends, time zones, daylight saving.`
NEW: `- Time: what "today" and "after" mean moves; the Time and the clock technique above says where to look.`

### Pair c6: Examples (end of file)

APPEND AFTER the line starting `- A state model: a booking is held`, with no blank line (the list goes on):
```
- Time: a booking at 02:30 local on the night the clocks go forward names a time that does not exist: the product refuses or moves it as the requirements say; on the night the clocks go back, the reminder job runs once, not twice.
- Concurrent actions: two requests for the last seat at once, at the API: one booking stored, one refused, the seats left read back as 0, one payment taken.
- Money: three seats at 10.05 with 15% off: rounded per seat (half up), 3 x 8.54 = 25.62; rounded on the total, 30.15 x 0.85 = 25.6275, so 25.63. The requirement's rule decides which; the expected total is worked by hand.
```

Unchanged, answered: red-analysis.md and check-selection.md text -- linked, no conflict. Where bugs hide keeps its places; techniques give the method.

## D. craft-pages.yaml and mechanisms.json (builder node; forks one, three, five)

The file as the earlier landings leave it (pointer form: `read_when` after `file`, an `actions` list; 2-space JSON indent). A `read_when` list holds its ids in the `actions` order.
- d1 `actions`: append after the last `actions` row, in the neighbours' form: `{"id": "reproduce-report", "text": "reproduce a report from outside or re-check stale open bugs"}` (plan row 38; R4).
- d2 the `bug` row's `read_when`: add `reproduce-report` as its last id; the `red-analysis` row's `read_when`: the same.
- d3 the `stand` row's `read_when`: add `run-regression` after the ids of earlier actions and before any id of a later one (on the pointer's rows: after `walk-by-hand`, as the last id).
- d4 criteria. regression row: after the line `        "the list holds only existing tests that defend what the change could break, each with what it needs of a stand, or says no regression with the reason"` (gaining a comma) add `        "a regression run on request names its build and its baseline run or says there is none, sorts every red against that run, and counts a red as known only with its bug"`. bug row: after `        "a confirmed verdict has both runs and the checks of the behaviour the fix touched"` (gaining a comma) add `        "a report from outside that did not reproduce names the conditions tried, the build and what stayed untried; a stale bug gone on a build is a proposal to close, never a confirmed fix"`.
- d5 forge/mechanisms.json, row `factory/data/craft-pages.yaml`: the `cost` line and byte figures (and any action count or pointer size) re-measured on the landed file (`grep -c .`, `wc -c`), the command in the commit (R5); nothing else changes.
Titles, ids, files, `statements`, other rows unchanged (F2 (a)).

## E. Acceptance keys (witness node)

`present`: lowercase substring of the lowercased file; `gone`: exact substring absent; `absent_re`: regex, no match; `headings_in_order`: whole lines in this order; `global_counts`: `grep -ciE` lines per file, "others" every factory/craft/*.md at landing less the named. Nothing pinned (R5). ASCII, no CR.

```json
{
 "factory/craft/regression.md": {
  "headings_in_order": ["## Outcome", "## Craft", "### Find the places at risk and hand them over", "### Run a regression on request", "## How checked", "## Examples"],
  "present": [
   "on a person's direct request you run it",
   "is a free request: keep to the scope she asked",
   "the person's word comes first; then the project's own regression practice",
   "the `impact-analysis` page",
   "as the `stand` page asks",
   "a red there stops the run",
   "sort every red against a named baseline run",
   "never \"last time\" from memory",
   "a red in the baseline with no bug cited, or the same test failing with another failure line, counts as new",
   "with no baseline run, say so and count every red as new",
   "it reaches the project only after the person approves",
   "where the work keeps its results",
   "one pass rate for the whole run hides a broken area",
   "regression for release 2.3"
  ],
  "absent_re": ["[A-Z]+-[0-9]+", "forge/", "amend:", "\\bt-[0-9]{4,}", "\\bP[0-9]+\\b", "\\b[A-Z][0-9]+-[0-9]+\\b"]
 },
 "factory/craft/bug.md": {
  "headings_in_order": ["### Verify a filed bug's fix", "### A report from outside", "### Stale open bugs", "## How checked", "## Examples"],
  "present": [
   "when you reproduce a report from outside, it is reproduced",
   "the project's own intake or triage practice",
   "the project's own words for these verdicts",
   "keep what the reporter saw",
   "you never write to the reporter yourself",
   "a row of an attempt matrix",
   "you change nothing in production; a rollback is the person's call",
   "never a bare \"cannot reproduce\"",
   "waits for one at least as new",
   "the requirement source as it stands today",
   "gives the verdict obsolete when it removed or replaced the behaviour",
   "a proposal to close, never a confirmed fix",
   "reaches the tracker only after the person approves",
   "production runs 3.2.1, newer than the stand",
   "verdict: none yet.",
   "the default place is where the work keeps its results",
   "the bugs this work already drafted"
  ],
  "gone": ["under the story folder"],
  "absent_re": ["forge/", "W-[0-9]+", "[A-Z]-[0-9]+[A-Z]{3}", "amend:", "\\bt-[0-9]{4,}", "\\bP[0-9]+\\b", "\\b[A-Z][0-9]+-[0-9]+\\b", "[A-Z]{2,}-[0-9]+"]
 },
 "factory/craft/test-design.md": {
  "headings_in_order": ["## Craft", "### Flags, settings and configurations", "### Combinations of options", "### Create, read, update, delete", "### Error guessing", "### Time and the clock", "### Concurrent and repeated actions", "### Permission matrix", "### Calculations and money", "### An older version as the oracle", "### Where bugs hide (a start for every technique, never a list to finish)", "## How checked", "## Examples"],
  "present": [
   "a date or a clock, an action two people or two requests can take at once",
   "check the changed setting in every state it can take",
   "the default the product falls back to",
   "two in all their joint states",
   "never every combination of every flag",
   "a soft delete and its restore",
   "the `test-doubles` page",
   "the hour that is skipped and the hour that repeats",
   "runs once, never zero or two times",
   "then the same requests at once, at the api",
   "a retry is checked as the `api-and-contract` page says for a repeated call",
   "a disabled button taken as proof",
   "every deny cell is a check",
   "its expected result open until answered",
   "on the `check-selection` page, and its control on the `test-code` page",
   "never with the product's own rounding",
   "add back to the whole",
   "the differences the change intends written before the comparison",
   "unanswered stays a gap",
   "never run a write twice against shared data",
   "working answer are on the `check-selection` page",
   "the time and the clock technique above",
   "30.15 x 0.85 = 25.6275",
   "### flags, settings and configurations\n\n- pays",
   "### time and the clock\n\n- pays",
   "### concurrent and repeated actions\n\n- pays",
   "### permission matrix\n\n- pays",
   "### calculations and money\n\n- pays",
   "### an older version as the oracle\n\n- pays"
  ],
  "gone": ["### Settings with a few states", "moves at midnight, month ends, time zones, daylight saving.", "its safe answer is a refusal"],
  "absent_re": ["[A-Z]+-[0-9]+", "forge/", "amend:", "\\bt-[0-9]{4,}", "\\bP[0-9]+\\b", "\\b[A-Z][0-9]+-[0-9]+\\b"]
 },
 "factory/craft/impact-analysis.md": {},
 "factory/craft/test-doubles.md": {},
 "factory/craft/api-and-contract.md": {},
 "factory/data/craft-pages.yaml": {
  "present": [
   "\"id\": \"reproduce-report\",\n      \"text\": \"reproduce a report from outside or re-check stale open bugs\"",
   "bug.md\",\n      \"read_when\": [\n        \"write-bug\",\n        \"verify-fix\",\n        \"reproduce-report\"\n      ]",
   "red-analysis.md\",\n      \"read_when\": [\n        \"analyse-red\",\n        \"write-bug\",\n        \"run-regression\",\n        \"reproduce-report\"\n      ]",
   "stand.md\",\n      \"read_when\": [\n        \"first-look\",\n        \"prepare-stand\",\n        \"walk-by-hand\",\n        \"run-regression\"\n      ]",
   "a regression run on request names its build and its baseline run or says there is none, sorts every red against that run, and counts a red as known only with its bug",
   "a report from outside that did not reproduce names the conditions tried, the build and what stayed untried; a stale bug gone on a build is a proposal to close, never a confirmed fix"
  ]
 },
 "global_counts": {
  "baseline run": {"regression.md": ">=1", "others": 0},
  "attempt matrix": {"bug.md": ">=1", "others": 0},
  "not reproduced under": {"bug.md": ">=1", "others": 0},
  "deny cell": {"test-design.md": 1, "others": 0},
  "idempotency key": {"test-design.md": 0, "api-and-contract.md": ">=1", "others": 0},
  "daylight saving": {"test-design.md": 2, "others": 0}
 }
}
```

Base counts (Grep -i, factory/craft): the six phrases -> test-design 2, red-analysis 1 ("not reproduced the failure"), others 0; control `known-failure` test-code 2. Sibling specs: only `idempotency key` (api-and-contract).

## Readers (Grep over READER_ROOTS less RECORDS, archive set aside)

- regression.md, bug.md, test-design.md: by file name only craft-pages.yaml's `file` fields (Grep `(?i)(regression|bug|test-design|red-analysis)\.md`: 4 non-record hits) -- unchanged. Page ids (Grep ``(?i)`(regression|bug|test-design|red-analysis)` ``: 15 hits in 8 files: bug 1, check-selection 3, deep-look 5, exploration 1, manual-pass 2, requirements 1, test-code 1, forge/COORDINATOR.md 1; control ``(?i)`(stand|report|check-selection)` `` 1 hit) name a page, never a section -- unchanged. Earlier writers of these pages (R1, R6): impact-analysis's regression.md pairs, test-data's bug.md pair -- disjoint anchors, re-grepped at landing.
- craft-pages.yaml: forge/mechanisms.json -- changes in N1 (d5); forge/tests/test_carry.py (carry.py's presence note) -- unchanged; the pointer spec's E `present` keys on the `bug.md`, `red-analysis.md` and `stand.md` `read_when` bytes -- hold at the pointer's landing, read differently after this N1 (d2, d3): the pointer witness is run at its own landing, not after later ones; the Lead names any re-run; C2-1 K7 (unbuilt) -- `reproduce-report` is named by two rows, holds; `context.py` and the pointer (unbuilt) print one more line and `stand` on `run-regression`'s line.
- forge/mechanisms.json: size_ratchet.py reads each row's six keys non-empty (`ROWS, KEYS`) -- `cost` stays non-empty; forge/tests/test_budgets.py builds its own rows -- unchanged.
- Blind spots (critic readers line): transitive -- a page link reaches stand, test-code, manual-pass, report, red-analysis, check-selection, questions-to-person (built) and impact-analysis, test-doubles, api-and-contract (E file keys, ORDER); a built path or name -- `factory/craft/<id>.md` from ids, none renamed; a pinned VALUE -- Grep of the replaced texts (`moves at midnight|the unsaid one is a branch|a flow, a claim, an area that broke before|no place at risk, write|a few states`, control `this same run\)`) over forge/, factory/, .claude/, measure/tools/: 19 hits in 10 files, outside records only the pages themselves and forge/PRINCIPLES.md 1 (the control phrase); "Settings with a few states" in no reader outside its page (craft-practice-edits B4's "all states of a toggle" kept in c2's Rule); the bug title (pinned by C2-5 and the pointer's E) kept; `under the story folder` (b4): Grep over the same roots outside records: bug.md only; a short stem -- `bug` is common, covered by the backticked-id search; prose out of scope -- plan and recon, records; stale base -- `base is origin/main`: environment check is outside this role's tools -- a tier with Bash is needed (the critic: HEAD b8c9b69c, no factory change since 809951e4).

## Forks (all ruled; options not taken in brackets)

- F1 a pointer line for plan row 38 -> (b) by R2: this spec adds `reproduce-report` and both ids (d1, d2) [(a) the pointer spec adds it; (c) nothing].
- F2 titles -> (a) kept; purpose by `read_when` [(b) titles and H1s renamed, C2-5 edited].
- F3 critic criteria -> (a) one each on regression and bug (d4) [(b) none until How checked is generated].
- F4 flags -> (a) "Settings with a few states" extended in place (c2) [(b) a new section beside it].
- F5 `stand` on `run-regression` -> by R2: this spec adds it (d3) [(b) the link only].
- F6 data lifecycle -> (a) one sentence on CRUD (c3) [(b) none].
- F7 Where bugs hide Time -> (a) a pointer to the technique (c5) [(b) kept whole].

## Small choices closed

- S1 anchors by unique line starts or in-line text, each checked unique by Grep.
- S2 the heading "Find the places at risk and hand them over" before `- Work in this order.`; the direct-request bullet stays above it for both sections.
- S3 every page linked as "the `<id>` page" (R1: all exist at landing).
- S4 the five techniques after Error guessing, before Where bugs hide; flags in place.
- S5 the test-design row gets no new criterion: its four are technique-general.
- S6 examples on each page's made-up product; no tool, vendor or id. S7 vendor specifics of the digest left out.
- S8 the report line links `report`, adding sorts, baseline, per-area counts, place. S9 `reproduce-report` appended last in `actions`.

## Sizes

Before (Lead, wc -c): regression 5943, bug 10396, test-design 12726. r1 applied (critic): 9491, 14907, 18394; r2 about +250, +550, +450 (estimate). Per action (W-515PKP): bug readers +5 KB, `hand-regression` +3.8 KB, test-design +6 KB; own pages ruled out (W-518PKP, W-516PKP item 19).

## Reading trail

r0: read whole the brief, recon t-10145PKP, factory/craft regression, bug, test-design, red-analysis, stand, craft-pages.yaml, the plan, the test-design spec; in part RULES.md, recon t-10138PKP rows, frame section 1, the pointer spec, critic.md readers line, dispatch.py READER_ROOTS; Grep for overlap over check-selection, report, test-code, automate, requirements, manual-pass, levels; the readers and pinned-value Greps; all anchors (regression 4, bug 4, test-design 7, yaml 2), one hit each; `[A-Z]+-[0-9]+|forge/|amend:` over the three pages (bug 5). r2: read whole the review and the rulings; the pointer spec r1 (section 1, 2, d1, E); P32 in forge/PRINCIPLES.md; impact-analysis spec F1, F3 and its keys; test-data spec F5, its action row and masking pair; the other sibling specs for pairs on these pages (none); mechanisms.json `cost` lines; size_ratchet.py, test_budgets.py on mechanisms.json; test-code's refusal control. Grep r2: b4's three OLDs and `- Work in this order.`, one hit each; the six count phrases over the five sibling specs (only `idempotency key`, api-and-contract); size by `[\s\S]{100}` multiline count (control: regression.md 59, wc 5943). Not run: `wc -c`, git (no shell).
