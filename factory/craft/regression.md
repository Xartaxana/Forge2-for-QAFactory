# Regression: find the places at risk and hand them over

## Outcome

The story's result carries a regression list the person can act on: the places of the product that this change may break, each with how it may suffer, what checks it today (an automated test or a test case) and what that needs of a stand; a place nothing checks stays on the list with how to check it. Or "no regression" with the reason the change touches nothing else. A regression is a place or function that may break because of this story's change; existing tests and cases are only how we check it. No test for a place does not mean no risk: the person is told "we found no existing test or case for a possible regression here and here", with how each may suffer and how to check it. In the story route you find regression and hand it over; you never run it. Forms named here (the list, its place, the report line) are defaults under the index's common rule.

## Craft

- In the story route, find regression and hand it to the person; never run it yourself. On a person's direct request ("do regression testing of this change") do the work, outside the approved route, as an agent with the factory's knowledge. A regression run is never part of a feature run.
- Work in this order. First read the code change and the story's requirements. Then name the places connected to them that may break, each with how exactly it may suffer from this change. Then, for each place, look for what checks that it still works: automated tests and/or test cases in the project's case store. Last, list the places nothing checks, each with how it may suffer and how to check it (manual steps, or what a test would assert).
- Look for places beyond the code search: shared data (tables, migrations, caches), configuration and feature flags, API contracts and their consumers (other services, mobile clients), shared UI components, background jobs, roles and permissions.
- Use the defect history: where the tracker or the git log of the touched files shows repeated fixes, rank the place higher.
- Order the list by risk: how likely a break is and how costly. The project's key business flows are always weighed: every key flow the change can reach is on the list, however unlikely the break looks; a key flow it cannot reach is named in one line with why.
- A found test that is disabled, skipped or unstable (flaky) is not coverage: the place counts as uncovered, and the item says why.
- A change of schema or format names existing data and older clients among what may suffer, not only new ones.
- Re-checking a bug's fix is not regression. When the story fixes a bug, both are needed; a green check of the fix says nothing about the rest.
- An uncovered place of high priority proposes a new regression test for the project's suite: what it would assert. Writing it is the automate page's craft.
- Each place on the list says: how it may suffer from this change; what covers it (test path, case id, or nothing); what it needs of a stand; its priority; and, for an uncovered place, how to check it.
- The covered part of the list holds only checks that already exist (none written in this same run): automated tests with real paths and one command for all of them that can be run on another machine, and test cases by their id, with no repeats. It is not cut to what this stand can do: the person may run it elsewhere, so each item names what it needs of a stand. A red that comes and goes between runs on the same build is not a regression defect, and the test behind it is not coverage (above).
- Say what the search could not see (dynamic calls, routes, a user interface calling a service, code in another language, consumers outside the repository). A tool's own output is evidence for the places, not the list of them, and repeating its sentence is no reason. A check of an untouched area is not regression.
- When you find no place at risk, write "no regression" with the reason, never an empty list.

## How checked

Not generated yet: the rules your work is checked against will be listed here.

## Examples

Places by risk (product: a parking permit portal). Change: the renewal fee rounding. (1) High: the export job reads the fee through a configuration name, so the code search did not show it; it was found by reading the configuration. It may keep the old rounding while the invoice uses the new one, and money leaves through it. Covered by nothing. To check: compare the export file for one renewal before and after the change, fee by fee. Proposed new test: the exported fee equals the invoice fee for amounts that round up, down and at a half. (2) High: the invoice stores the fee; it may total a cent off. Covered by the invoice test (path given), which needs a stand with the payment sandbox. (3) Medium: the month-end report sums fees; old months may no longer add up after the rounding changes. Covered by the month-end report test case (case id given), which needs a stand with a month of data. (4) Medium: the renewal screen shows the fee; it may show a different amount than is charged. Covered by the fee unit tests (path given), which need no stand. One command runs the existing automated tests. Not seen by the search: whether a partner system reads the export file outside the repository. Not regression: the permit PDF layout, because the change does not touch it.

No regression, with its reason: "Change: a label text on the help page. Nothing reads it, no other page, job or consumer uses that label, and no data or contract changes. The key business flows (permit purchase, renewal, payment) do not reach the help page. No regression."

A weak list and its good form: weak, "run the whole suite". Good, a short list ordered by risk, each place with how it may suffer, what covers it (a named test with its path, a case id, or nothing), what it needs of a stand, and for the uncovered place how to check it, plus one command for the existing tests.
