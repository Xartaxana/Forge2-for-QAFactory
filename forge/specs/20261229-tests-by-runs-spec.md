# Spec: the critics judge test runs, not test names (sixth pass, tests needed)

Ground: `forge/specs/reviews/20261230-thin-pass-6-tests-needed.md` (B6, Cause) and the note on `questions_open` in `forge/specs/reviews/20261230-thin-pass-6-stage2-rows8-10.md`.
The rule itself ("Lists are not multiplied", "A shared rule is tried once") stands on the page `automate`, How many tests, and gets no second home. What is missing is the unit the critics answer by: a grid of nine runs under one name got one `keep`.

designer: skip -- four sentences in one data file, their wording is the work
variety: none -- no language, runner or project is named; the page on automation keeps deciding, and a number the person or the project sets still wins there

All four stand in `factory/data/assignments.yaml`. `->` separates what stands from what replaces it.

**T1**, `performer` of `story_plan_check`, step 2:
Join in `planned_tests` what `%(task)s/pages/automate.md`, How many tests, lets be joined.
-> Join in `planned_tests` what `%(task)s/pages/automate.md`, How many tests, lets be joined. Judge the runs, not the names: where one name makes several (places by faults, roles, moments, values), each run names the work of its own in the product, or the class, that it alone tries; one that can name neither becomes a step or a value of a run that stays. Where the list held such a name, one `findings` row says how many runs it held and holds now, and what keeps each that stays.

**T2**, `performer` of `critic`, question 2, two places:
Hold each new test against How many tests of the page on automation and answer one word with its reason:
-> Hold each new test, run by run where one name makes several, against How many tests of the page on automation and answer one word with its reason:
One `findings` row holds the answer for each new test, a few words each.
-> One `findings` row holds the answer for each new test, a few words each; where one name makes several runs, it names those that stay and what each alone would show.

**T3**, `part_check_again`, step 3, at its end:
and is what it proved still proved?
-> and is what it proved still proved; and does each test or run the repair added earn its place by How many tests of the page on automation, or does it join one that was there?

**T4**, `part_final_again` of `story_report`:
What stays open keeps its "number" in `questions_open`; nobody is asked again.
-> What stays open keeps its "number" in `questions_open`, also when the reply left it undecided and an assumption stands for it meanwhile: every question the report still names as open is there; nobody is asked again.

Not touched: the pages; the tester's own brief (it joins further already); the record's schema (`planned_tests` already asks for the number of runs); a free request (it has no plan critic, and its report was in line).
Edges: a plan with no name of several runs -> nothing to say, no row; a run only the person's or the project's words ask for -> it stays, the page says so; places with work of their own -> their runs stay, the number is no goal; a repair that adds a run for a bug -> the page's exception for a bug holds.
project differs: a project whose rules want a run a value or a place keeps them: the page asks the project first. free agent: it has no such list; the person sees fewer rows in the plan to agree to.
Proof: the texts' own tests; the effect by the next story runs (the second project), counted by the same table.

## Revised after the critic (t-11654CWD, 29.12.2026)

The verdict was a blocker; where this section and a text above differ, this section wins. All replacement texts F1, F2, F4 to F7 and the cuts C1 to C11 of `forge/specs/reviews/20261229-tests-by-runs-review.md` are in, word for word. T1 no longer has a measure of its own: a place is a step and a value is data, a run apart stays by a line of the page or for who asked for it.

F3 is mended at its source and not by the critic's text. Step 5 of the report's brief said a question put to the person before the report and left undecided "is no entry"; now it is an entry of `questions_open` after all the others, with `"asked": true`. `openEntries` (`factory/tools/free/ask.go`) leaves such an entry out of the list put to the person, so nobody is asked twice, and the closing print, `save.json` and the page show it. With that the last turn's old sentence is enough and T4 is taken back. This also closes the case the critic left over: a report that asks nothing keeps the open question too.

- estimate: 3 lines of code, 1 row of a test widened.
- harness: words of briefs and one field of a file the factory reads; they name no program and work on any harness.
- otherwise: a run apart for a reason nobody named stays by a line of the page or for who asked for it; `asked` that is anything but true is a question like any other and is asked, so that slip asks once too often; `"asked": true` on a question nobody was asked keeps it out of the list, and it shows only as open in the closing print and on the page. The free request's last two briefs carry the same mark (re-review t-11657CWD, R4).
- start load, code points against main: `story_plan_check` +298, critic +87, second reading +135, `part_check_return` +73, `story_plan` +17, report -121, its last turn -37; together +452. Accepted by the Lead: the judge counted 13 and 20 tests nobody needed, each written, run and read by a critic.
