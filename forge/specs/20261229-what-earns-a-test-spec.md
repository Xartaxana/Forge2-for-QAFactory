# Spec: a story automates what earns a test (L-741CWD, W-964CWD)

designer: skip -- four sentences in one file and one data row, drafted by the Lead

## 1. What is wrong, measured

The owner's rule (W-964CWD, and before it the old factory's `automation-candidacy.md` and `tester-manifesto.md`): test code goes to what later stories will need as regression, to every bug, and perhaps to what is quicker and cheaper automated than looked at by hand; some checks only a person can make. `factory/craft/automate.md`, "What to automate", holds the rule and the five answers, a person's part included (subjective; quicker and cheaper by a person; a stand this run does not have).

Checks by `mode` in the records of three stories (last row of each check, ended ones not taken out): thin5-story-1 auto 48, manual 6, one row with no mode, of 55; thin5-story-2 auto 52 of 52; thin6-story-1 auto 37, manual 10 of 47; `person` 0 in all three. "regression: yes" or "regression: no", which the page asks of each check, stands in none.

Cause, by reading: the briefs `story_plan` and `story_plan_check` name of that page only "How many tests"; `story_check` too; `mode` in the record says "who does it" and has no place for why. Nobody applies the first half of the page.

What the numbers do not show: how many of the 137 automated checks should have been walked by hand. The next pass shows it.

## 2. The change

The texts are those of the plan critic (t-11617CWD, `forge/specs/reviews/20261229-what-earns-a-test-plan-review.md`, findings 1 to 7), taken word for word; the page is the one home of the rule, the briefs point to it.

`factory/craft/automate.md`:

- "What to automate", first point, its end: "...is walked by hand by the agent, unless code is cheaper even once (many values, long set-up, an exact comparison)."
- "or is cheaper as code even once" is added in the four places that would refuse it: the third point of the Outcome ("at least one of these holds"), that list itself, the first question of How checked, the critic's line.
- "Each check's reason says "regression: yes" or "regression: no"" goes, with its tags in Examples.

`factory/data/record-schema.yaml`, `checks`: a field `mode_why`, text, "why this way, by What to automate", after `mode`; not `shown`.

`factory/data/assignments.yaml`:

1. `story_plan`, step 5, before "Propose the tests in `planned_tests`": "Give each check its `mode` by What to automate of your page on automation, and its reason in `mode_why`: for `auto`, which later change would turn it red, why code is cheaper, or who asked for it; for `manual`, why one look is enough or no test can; for `person`, what only they can judge, judge quicker, or see on a stand you lack, with what to look at in `what` and what counts as right in `then`. A test that can be written but not run here stays `auto`."
2. `story_plan_check`, step 2, before "Join in `planned_tests`": "Hold each `mode` against What to automate of `%(task)s/pages/automate.md`, a requirement on an assumption like any other: an `auto` for which neither `mode_why` nor you can name a later change that would turn it red, a saving, or who asked for it becomes `manual`, and its `planned_tests` go or move to the check they still serve; what only a person can judge becomes `person`; a `person` check the tester could judge as cheaply becomes `manual`."
3. `story_check`, step 2, the answer `drop`, after "with the tests that already assert all it asserts": "or, for one the person never saw in the plan, with why What to automate there does not earn it (an assumption is no such reason; a test that holds a bug stays)".
4. `story_report`, at `questions_open`: "Checks marked `person` with no result are one entry together."
5. `part_stop` (the plan's stop), after "what is walked by hand,": "what is left to you to look at,".

`factory/craft/report.md`, the list of what is left: "Five kinds are each listed: a check only a person can judge (what to look at, what counts as right), a check not executable here, ..." (the other three as they stand).

## 3. Edges

| Case | What happens |
|---|---|
| the person or the project says "automate everything" or "no autotests" | their word decides; `mode_why` names who asked, and the second reader keeps it |
| the next story meets a check that was walked by hand | its case stays in the project's cases and is walked again |
| a check for a person in a night run | `not run`, named in the report, the verdict says what waits |
| the tester changes a `mode` after the first run | the critic's question on changes to the plan reads it, as today |
| a check walked by hand is red | its bug gets a test, by the page |
| a requirement on an assumption | its check is chosen by the same rule |
| the same look is needed after each fix in this story | cheaper as code: `auto` |
| all checks are regression (a small core feature) | all `auto`, each with its reason; no share is set |
| a story whose project has no test base | the page's own part on it, unchanged |
| a record written before the change | no `mode_why`: reads as today, nothing refused |

otherwise: `mode_why` -> any words are kept; `mode` -> a word outside the three is kept as today.
project differs: its own rule for what is automated is read by the page as the first reason ("the project's definition of tested"). free agent: no worse, a free request has the page as before. Harness: texts and a data row.

## 4. Proof and size

Live: the next story on this package gives the share of `auto`, `manual`, `person` with reasons, the number of tests, the time, and by the judge what was lost: no known root missed for being walked by hand.
estimate: 0 lines of code, 1 data row, 5 brief texts, 2 pages, golden briefs regenerated.
Waits for: t-11616CWD, which writes `assignments.yaml` too.
