# Regression: find the places at risk and hand them over

## Outcome

The story's result carries a regression list the person can act on: the places of the product that this change may break, each with how it may suffer, what checks it today (an automated test or a test case) and what that needs of a stand; a place nothing checks stays on the list with how to check it. Or "no regression" with the reason the change touches nothing else. A regression is a place or function that may break because of this story's change; existing tests and cases are only how we check it. No test for a place does not mean no risk: the person is told "we found no existing test or case for a possible regression here and here", with how each may suffer and how to check it. In the story route you find regression and hand it over; you never run it. On a person's direct request you run it: the scope they asked, the build named, every red sorted against a named baseline run, and a report per area that says what did not run. Forms named here (the list, its place, the report line) are defaults under the index's common rule.

## Craft

- In the story route, find regression and hand it to the person; never run it yourself. On a person's direct request ("do regression testing of this change") do the work, outside the story's route, as an agent with the factory's knowledge. A regression run is never part of a feature run.
### Find the places at risk and hand them over

- Work in this order. First work out the places this change may break, each with how it may suffer and its evidence, as the `impact-analysis` page says. Then, for each place, look for what checks that it still works: automated tests and/or test cases in the project's case store. Last, list the places nothing checks, each with how it may suffer and how to check it (manual steps, or what a test would assert).
- Order the list by the risk the impact analysis gave each place.
- A found test that is disabled, skipped or unstable (flaky) is not coverage: the place counts as uncovered, and the item says why.
- Re-checking a bug's fix is not regression. When the story fixes a bug, both are needed; a green check of the fix says nothing about the rest.
- An uncovered place of high priority proposes a new regression test for the project's suite: what it would assert. Writing it is the automate page's craft.
- Each place on the list says: how it may suffer from this change; what covers it (test path, case id, or nothing); what it needs of a stand; its priority; and, for an uncovered place, how to check it.
- The covered part of the list holds only checks that already exist (none written in this same run): automated tests with real paths and one command for all of them that can be run on another machine, and test cases by their id, with no repeats. It is not cut to what this stand can do: the person may run it elsewhere, so each item names what it needs of a stand. A red that comes and goes between runs on the same build is not a regression defect, and the test behind it is not coverage (above).
- Carry what the impact analysis could not see into the list; repeating a tool's sentence is no reason. A check of an untouched area is not regression.
- When you find no place at risk, write "no regression" with the reason, never an empty list.

### Run a regression on request

A person's direct request to run regression is a free request: keep to the scope they asked, return what ran, what it showed and the gaps, and propose anything wider. The person's word comes first; then the project's own regression practice (its suite or tags, a known-failure list, the run it compares with, its report form) is its way and is followed; what follows are the defaults where both are silent.

- Scope: the places at risk found as above, the tests the change selects (choosing tests by the change is on the `impact-analysis` page) and every key flow; with no change named, as before a release, the key flows and the places of highest risk. Say what the scope leaves out and why.
- Before the run, name the build or commit and the stand, as the `stand` page asks, and check that the data and accounts the scope needs are there. Walk the key flow once first: a red there stops the run and is reported as a block of the build or the stand, never as a list of regression reds.
- Run the automated part by its one command and the cases by their ids, walked as the `manual-pass` page says. Keep each run's id and the count of tests it ran; a run is judged by what it ran, as the `test-code` page says.
- Sort every red against a named baseline run: the same tests on a named earlier build, such as the last release's run or the last run the project accepted, never "last time" from memory. New: green or absent in the baseline, red now. Known: red in the baseline and citing its filed bug. A red in the baseline with no bug cited, or the same test failing with another failure line, counts as new. Comes and goes on the same build: a flaky suspect (above), taken as the `red-analysis` page says. Now passing: red in the baseline, green now; a bug it cites gets a proposal to re-check, never a close. Not run: skipped, dropped or stopped before its check, with why. With no baseline run, say so and count every red as new.
- Each new red is analysed as the `red-analysis` page says before it is called a regression; "introduced by this change" rests on the baseline run, as the `bug` page asks of origin.
- A known-failure list or a quarantine is the project's: a line in it is a proposal with its bug, and it reaches the project only after the person approves.
- Report in the project's form when it keeps one, else as the `report` page says, where the work keeps its results (on a flow, the story record): the build and stand, the scope and what it left out, the baseline run, the count of each sort per area (one pass rate for the whole run hides a broken area), each new red with its analysis or bug draft, each known red with its bug, and what did not run with why. A place the run showed uncovered, or a failure from the field the person names, proposes a new regression test, as above.

## How checked

Ask these of your own result before you pass it on, whatever asked for the work; they need nothing beyond this page:

- Does each place on the list say how it may suffer, what checks it today and what that needs of a stand, and does a place nothing checks stay on the list with how to check it?
- Is "no regression" given with its reason?
- On a run: does it name its build and its baseline run, or that there is none, sort every red against that run, count a red as known only with its bug, and say what did not run?

A question you cannot answer from your work is said, with why and what would answer it; it never counts as checked.

Where your work has a critic, it also reads your work against these:

- an empty list (no findings, no questions, nothing_beyond) is a claim: take the riskiest requirement and look for the author's attempt to break it in the tried list or the rows; none found is a finding
- name what you did not look at and why, in the critic's note (the note alone sends nothing back); name the one fact that, if false, voids the author's approach, and look for it; read what the author doubted (an open question, an unverified row, a cannot-tell) and check the work goes on safely
- answer each How checked criterion, weighed or rejected, in the critic's note
- on check-selection, each self-check line is a criterion for whoever judges the plan; on test-code and on the case author's page, each self-check line is a criterion for the critic
- a file that will not open is never guessed and never approved
- quote, do not paraphrase: a return that cannot quote the line has not located the defect
- the list holds only existing tests that defend what the change could break, each with what it needs of a stand, or says no regression with the reason
- a regression run on request names its build and its baseline run or says there is none, sorts every red against that run, and counts a red as known only with its bug

## Examples

Places by risk (product: a parking permit portal). Change: the renewal fee rounding. (1) High: the export job reads the fee through a configuration name, so the code search did not show it; it was found by reading the configuration. It may keep the old rounding while the invoice uses the new one, and money leaves through it. Covered by nothing. To check: compare the export file for one renewal before and after the change, fee by fee. Proposed new test: the exported fee equals the invoice fee for amounts that round up, down and at a half. (2) High: the invoice stores the fee; it may total a cent off. Covered by the invoice test (path given), which needs a stand with the payment sandbox. (3) Medium: the month-end report sums fees; old months may no longer add up after the rounding changes. Covered by the month-end report test case (case id given), which needs a stand with a month of data. (4) Medium: the renewal screen shows the fee; it may show a different amount than is charged. Covered by the fee unit tests (path given), which need no stand. One command runs the existing automated tests. Not seen by the search: whether a partner system reads the export file outside the repository. Not regression: the permit PDF layout, because the change does not touch it.

No regression, with its reason: "Change: a label text on the help page. Nothing reads it, no other page, job or consumer uses that label, and no data or contract changes. The key business flows (permit purchase, renewal, payment) do not reach the help page. No regression."

A weak list and its good form: weak, "run the whole suite". Good, a short list ordered by risk, each place with how it may suffer, what covers it (a named test with its path, a case id, or nothing), what it needs of a stand, and for the uncovered place how to check it, plus one command for the existing tests.

A regression run on request (the same portal): "Regression for release 2.3: build 2.3.0 (commit given) on staging; permit purchase walked first, green. Baseline: the release 2.2 run (run id given). Scope: 48 automated tests by one command and 6 cases by id; left out: the partner export, which needs the partner's stand. Payments: 18 run, 1 new red (the renewal fee is a cent off; analysed, bug draft). Permits: 20 run, 1 known red (its bug cited). Accounts: 8 run, all green, 1 now passing (its bug proposed for a re-check). Cases: 6 walked, all green. Not run: 2 notification tests, the mail sandbox was down."
