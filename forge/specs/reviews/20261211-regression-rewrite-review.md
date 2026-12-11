# Review: regression page rewrite (t-10089PKP, critic t-10095PKP)

overall: blocker -- one contradiction an agent hits on every small story (F1); failure_class: capability. Everything else is fix-before-merge text.

## Verdict lines

- owner's order (W-497PKP, W-499PKP): fit_with_fixes -- all four steps present and in order (Craft "Work in this order"), but step 4 (uncovered places listed) is folded into step 3's sentence, and the "no regression" rule is said three times (F4).
- nine additions: fit_with_fixes -- each present; overlaps or misreads in (1)/(5) F8, (3) F1, (7) F6, (9) F3.
- P24 rules: fit_with_fixes -- never run in the story route, direct request, existing checks only, real paths, one command, no repeats, stand needs, instability all kept; "one command" now sits over test cases too (F7).
- examples: fit_with_fixes -- none equates regression with tests; the fee example contradicts itself on the export job and shows no risk order (F2).
- duplication with automate.md / report.md: fit -- no rule copied; automate.md "project's regression" means the suite, no clash; report.md "Left with you" complements the list rule. Class analog outside owns: factory/craft/requirements.md (seam note S1).
- one-story agent readability: blocker -- F1; F2, F5, F6, F7 are misreads with replacement text.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- in-page repeats F4, F8; cross-page clash S1.
- CODE QUALITY: none found: text-only diff, no code.
- one road: fit -- the list form is stated as a default under the index's common rule; case store and tracker are read as the project holds them.
- factory node: fit -- builder's report carries `project differs: n/a` and `free agent: no` with reasons.
- VARIETY: fit -- an uncovered place is listed, never a block or a silent drop.
- class completeness: walked the sibling pages naming regression (`grep -n -i regression factory/craft/*.md`: automate, report, requirements, check-selection, questions); one clash found (S1); in-page neighbours walked line by line.
- probe: none -- docs-only page, no new behaviour to mutate.

## Findings

F1 (blocks merge) factory/craft/regression.md Craft, "Order the list by risk" bullet. "The project's key business flows are always on it" means the list is never empty, so the page's own "no regression" rule (Outcome, the last Craft bullet, the help-label example) can never fire, and "A check of an untouched area is not regression" contradicts it. Input: the help-label story. Agent A follows the key-flow line and lists every key flow. Agent B follows the example and writes "no regression". Both cite the page. Replacement (keeps "always in" as "always weighed, never dropped as unlikely"; how to read the owner's "always in" is the Lead's call):
"- Order the list by risk: how likely a break is and how costly. The project's key business flows are always weighed: every key flow the change can reach is on the list, however unlikely the break looks; a key flow it cannot reach is named in one line with why."
If the Lead reads "always in" literally instead, the last Craft bullet and the help-label example must both say "no regression beyond the key business flows". One of the two must land.

F2 (fix before merge) Examples, first paragraph. "(4) The export job ... Not seen by the search: the export job, found only through the configuration name" says the job is both a found place and an unseen one. The places are also not ordered by risk, though the Craft section orders the list by risk and gives each item a priority. Replacement:
"Places by risk (product: a parking permit portal). Change: the renewal fee rounding. (1) High: the export job reads the fee through a configuration name, so the code search did not show it; it was found by reading the configuration. It may keep the old rounding while the invoice uses the new one, and money leaves through it. Covered by nothing. To check: compare the export file for one renewal before and after the change, fee by fee. Proposed new test: the exported fee equals the invoice fee for amounts that round up, down and at a half. (2) High: the invoice stores the fee; it may total a cent off. Covered by the invoice test (path given), which needs a stand with the payment sandbox. (3) Medium: the month-end report sums fees; old months may no longer add up after the rounding changes. Covered by the month-end report test case (case id given), which needs a stand with a month of data. (4) Medium: the renewal screen shows the fee; it may show a different amount than is charged. Covered by the fee unit tests (path given), which need no stand. One command runs the existing automated tests. Not seen by the search: whether a partner system reads the export file outside the repository. Not regression: the permit PDF layout, because the change does not touch it."

F3 (fix before merge) Craft, "Each place on the list says" bullet. "why it may break" asks for a cause. The owner's step asks how the place may suffer, and the rest of the page says "how it may suffer". Replace "why it may break;" with "how it may suffer from this change;".

F4 (fix before merge) Craft, "Work in this order" bullet. The bullet repeats the no-regression rule, which the Outcome and the last bullet already state. It also leaves the owner's fourth step unmarked. Replacement:
"- Work in this order. First read the code change and the story's requirements. Then name the places connected to them that may break, each with how exactly it may suffer from this change. Then, for each place, look for what checks that it still works: automated tests and/or test cases in the project's case store. Last, list the places nothing checks, each with how it may suffer and how to check it (manual steps, or what a test would assert)."

F5 (fix before merge) Outcome. "we found no way to check a possible regression here and here" sits next to "stays on the list with how to check it". An agent may read that as "give no check". Replace the quoted sentence with: "the person is told "we found no existing test or case for a possible regression here and here", with how each may suffer and how to check it."

F6 (fix before merge) Craft, "An uncovered place that matters" bullet. "do not repeat it here" is a note to the page's author, and an agent can read it as an order. "that matters" is vaguer than the approved "critical". Replacement:
"- An uncovered place of high priority proposes a new regression test for the project's suite: what it would assert. Writing it is the automate page's craft."

F7 (fix before merge) Craft, "The covered part of the list" bullet. A test case has no path or command, so "real paths, and one command" no longer fits every covered check. The next sentence, "Instability between runs is not a regression defect", sits right after the flaky-test bullet, and an agent can read the pair as "a flaky test is fine as coverage". Replacement:
"- The covered part of the list holds only checks that already exist (none written in this same run): automated tests with real paths and one command for all of them that can be run on another machine, and test cases by their id, with no repeats. It is not cut to what this stand can do: the person may run it elsewhere, so each item names what it needs of a stand. A red that comes and goes between runs on the same build is not a regression defect, and the test behind it is not coverage (above)."

F8 (fix before merge) Craft, impact and schema bullets. "older app versions" (impact bullet) and "older clients" (schema bullet) state addition 5 twice. "is checked against" can read as "run it", which the story route forbids. Replace "(other services, mobile clients, older app versions)" with "(other services, mobile clients)", and replace the schema bullet with:
"- A change of schema or format names existing data and older clients among what may suffer, not only new ones."

F9 (not blocking; builder report) forge/specs/reports/20261211-regression-rewrite-report.md, `similar:` line. It says `grep -ril "regression" factory/craft` finds automate, report and regression. The same grep also hits requirements.md, check-selection.md and questions.md, and requirements.md holds the clash in S1.

## Seam and class notes

S1 factory/craft/requirements.md, "Linked bugs" bullet: "that bug's steps are the best regression check the story will get". The new page says "Re-checking a bug's fix is not regression" (addition 6, approved in W-499PKP). The file is outside this node's owns. It needs a sibling fix (for example "...the best check of the fix the story will get") with an executor the Lead names; this review does not decide it.
S2 Path: the header's owns names /home/user/wt/t-10095PKP/...; the Lead's message names the main-checkout path. Written at the main-checkout path as the message says.

## Spot-checks

- Old definition gone: the page no longer contains "The regression is the existing tests" (Read of the page; the witness checks the same string).
- Headings are unchanged (Outcome, Craft, How checked, Examples). The file is ASCII with LF line ends, as the base was (`file` on base and head).
- The witness is a substring check. It passes F1 to F8 because, for example, "fix" is satisfied by any word "fix" and "priority" by the example alone. Its PASS does not judge meaning.

## Witness

`python3 /tmp/claude-0/s/677096537136/scratchpad/regr-1/witness.py /home/user/wt/t-10089PKP` -> `PASS`

## Trail

- Read the dispatch header r-regr.txt lines 1-17.
- `git -C /home/user/wt/t-10089PKP diff --stat 235ae0b..71420a1`: regression.md 25 lines changed, plus the report. `status --porcelain` printed nothing.
- Read the full diff, factory/craft/regression.md (33 lines), and `git show 71420a1` (adds "(flaky)").
- forge/owner-words.yaml: grep W-497PKP and W-499PKP (words and asked fields read whole). forge/PRINCIPLES.md: read P24 and P27.
- `grep -n -i "regression|flaky|unstable|stand"` over automate.md and report.md; `grep -n -i regression factory/craft/*.md`: hits in check-selection, questions, requirements.
- Read the builder's report and the witness script.
