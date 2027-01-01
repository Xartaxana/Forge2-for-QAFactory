# Impact analysis: what a change touches, by what evidence, and what it could break

## Outcome

A person can read in a few minutes what a change touches and what it could break: the change said as behaviour, then the places it may reach, ordered by risk, each named as a user, an operator or a partner sees it, with how it may suffer, the evidence that ties it to the change and what checks it today. What the search could not see is named, a difference between what was asked and what was built is a question, and "touches nothing else" comes with its reason. The work is asked on its own (what does this change, release or planned change affect) or as part of larger work, where its places feed the requirements, the checks chosen and the regression list. Forms named here (the statement, its fields, its order) are defaults under the index's common rule.

## Craft

### Read the change as behaviour

- Before reading tests or writing any, list each behaviour the change alters: what a person or another system will see or get differently. A list of files tells nobody what may break; a list of behaviours does.
- Tell a refactoring from a changed outcome: a refactoring claims the same behaviour and is checked against the before; a changed outcome needs its requirement. Mixing them checks the wrong thing.
- Compare what was asked (the ticket, the request) with what the change does. A difference the request does not explain is a suspected regression and becomes a question; a fix nobody asked for counts too, because someone may rely on the old behaviour. How a plan answers such a difference is on the `check-selection` page.
- A change is more than its code diff: configuration and its defaults, feature flags, infrastructure, data and schema, a dependency's version, a prompt or a rule set read at run time. Read each as a change with its own radius, because a search of the code never shows them. Removed code is a change too; the `requirements` page records it with its before and now. So is a test the change took out of the run, and product code that answers a test apart: both are read as the `test-code` page says.
- A file beyond the ticket's subject (a shared helper, a migration, a configuration default) widens the story: name it with the requirement or place it touches, or ask, because the ticket's text does not show who else uses it. A ticket that puts such a place out of scope does not know that the change reached it: look there all the same, unless the person says to skip it.
- With only a ticket or a planned change and no code yet, draw the radius from the intent and the product as it is, call it an estimate, and redo it when the code exists: nothing can be traced yet.

### Trace outward

- Ground the blast radius in actual dependencies: callers, consumers, shared state and contracts, using code, configuration, run-time traces and logs, or people, as fits the project. A code search finds what the code names; other evidence finds the rest.
- Look beyond the code search, because a change reaches places nobody named there: shared data (tables, migrations, caches, files other jobs read), configuration and feature flags, API contracts and their consumers (other services, mobile clients, partners), shared interface components, background and scheduled jobs, roles and permissions, and what leaves the product (exports, reports, messages, analytics). The seams where changed code hands data to code it did not change are on the `test-design` page.
- A change of schema or format reaches existing data and older clients, not only new ones, because they meet the new shape unchanged: data written before the change, an older version of the application still running during the rollout, a client that keeps the old shape. Check that backfilled data is complete and right, that the old version works on the new shape, and that a rollback stays possible until the old shape is removed.
- A configuration or flag change: list both the configuration that will go live and the one it falls back to, since the fall-back is the path nobody tests. A change that is hard to roll back (a database upgrade, a name or address change, a region's settings) widens the radius whatever its size, because a mistake there stays.
- An API change is judged against the consumer versions actually deployed, not the latest code of each consumer, because the deployed ones are those that break; with no record of what is deployed, say so. Checking the change against the project's contracts is on the `api-and-contract` page.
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

Ask these of your own result before you pass it on, whatever asked for the work; they need nothing beyond this page:

- Ask each question under Self-check before you finish, above.
- Enough evidence for a place: a reference, a call path, a configuration or a record that ties it to the change. Weak: a name match or a guess, and then it is labelled a guess.
- Does "touches nothing else" give its reason, and is the way the method errs named?

A question you cannot answer from your work is said, with why and what would answer it; it never counts as checked.

Where your work has a critic, it also reads your work against these:

- an empty list (no findings, no questions, nothing_beyond) is a claim: take the riskiest requirement and look for the author's attempt to break it in the tried list or the rows; none found is a finding
- name what you did not look at and why, in the critic's note (the note alone sends nothing back); name the one fact that, if false, voids the author's approach, and look for it; read what the author doubted (an open question, an unverified row, a cannot-tell) and check the work goes on safely
- answer each How checked criterion, weighed or rejected, in the critic's note
- on check-selection, each self-check line is a criterion for whoever judges the plan; on test-code and on the case author's page, each self-check line is a criterion for the critic
- a file that will not open is never guessed and never approved
- quote, do not paraphrase: a return that cannot quote the line has not located the defect
- each place is named as a user, an operator or a partner sees it, with how it may suffer and the evidence that ties it to the change; a place with no evidence is labelled a guess, and a list of files or function names given as the places is a finding
- what the search could not see is named; a radius drawn from a code search alone with no word on configuration, flags, data or consumers outside it, a green build taken as its bound, or a map not checked against the code or the traffic now is a finding
- every key business flow the change can reach is listed, and 'touches nothing else' gives its reason
- a difference between what was asked and what the change does became a question

## Examples

A parking permit portal; the examples are a start, never a list.

- Weak: "Changed: reminders.py and the settings file. Affected: the reminder service." Files and an internal name: nothing a person can act on.
- Good: "Change: renewal reminders go out 14 days before expiry instead of 30, through a settings default. The ticket asked it for monthly permits only; the default moves yearly permits too: a question. (1) High: yearly permit holders are reminded later and some may lapse unpaid; evidence: the reminder job reads the default for every permit type; checked by nothing. (2) Medium: permits 15 to 30 days from expiry on release day already got the 30-day reminder and get a second one at 14 days; evidence: the job's query picks permits 14 days out and reads no record of a reminder sent; checked by nothing. (3) Low: the help page still says 30 days; evidence: the help text. Not seen: whether the partner text-message service reads the same setting; the developer thinks not, the settings file names it: asked."
- A schema rename (the plate column gets a new name): data written before it, the export job that reads the old name, the mobile app version still installed, and the old portal version running beside the new one during release. Checked: backfilled values all present and equal, the old version reading and writing on the new shape, a rollback until the old column is dropped.
- Asked before any code: "What does removing guest checkout affect?" From the product and its traffic: the share of purchases made as a guest, by channel; the kiosk app that has only guest checkout; the partner that books for customers without accounts. Stated as an estimate from intent, to redo once the change exists.
- A selection tool picks 40 tests for a change to a shared date helper and a page template. It cannot read the template, so everything runs, and the 40 are compared with the full run's failures before the selection is trusted next time.
