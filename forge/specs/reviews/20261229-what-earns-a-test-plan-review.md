what-earns-a-test spec: blocker -- its sentences contradict the page or lose tests; failure_class: spec

## Findings (1-4 block, 5-7 fix before merge)

1. Change 1 (planner): `person` for what "this stand cannot show". The page's step (5): "written but run by a person elsewhere"; `ByHand` (record/trace.go) asks no test of `person`, so none is written. "A check walked by hand that turns red..." can go: the tester's brief orders it. Use:
 "Give each check its `mode` by What to automate of your page on automation, and its reason in `mode_why`: for `auto`, which later change would turn it red, why code is cheaper, or who asked for it; for `manual`, why one look is enough or no test can; for `person`, what only they can judge, judge quicker, or see on a stand you lack, with what to look at in `what` and what counts as right in `then`. A test that can be written but not run here stays `auto`."
2. Change 2 (second reader): "automate everything" is overruled (section 3); "joins the regression" fits any check, so cannot be refuted; `planned_tests` serving other checks are lost. Use:
 "Hold each `mode` against What to automate of `%(task)s/pages/automate.md`, a requirement on an assumption like any other: an `auto` for which neither `mode_why` nor you can name a later change that would turn it red, a saving, or who asked for it becomes `manual`, and its `planned_tests` go or move to the check they still serve; what only a person can judge becomes `person`; a `person` check the tester could judge as cheaply becomes `manual`."
3. Change 3 (critic) drops tests the person approved (page: "is written") and those on assumptions (page: "not a reason to write a test"; the critic is not told otherwise). Use:
 "or, for one the person never saw in the plan, with why What to automate there does not earn it (an assumption is no such reason; a test that holds a bug stays)".
4. Page: "cheaper as code" is refused by its Outcome, third point ("at least one of these holds"), first How checked question and critic line. Add "or is cheaper as code even once" to all four. In the first point: "...is walked by hand by the agent, unless code is cheaper even once (many values, long set-up, an exact comparison)."
5. Can go: "Each check's reason says "regression: yes" or "regression: no"" and its tags in Examples. `mode_why` says: "why this way, by What to automate".
6. Change 4, measured: the report's brief does not name `person` checks, only each `not run` with its reason; the person's result has no road back. report.md: "Five kinds are each listed: a check only a person can judge (what to look at, what counts as right), a check not executable here, ...". Brief, at `questions_open`: "Checks marked `person` with no result are one entry together."
7. Plan stop (`part_stop`) hides work left to them: after "what is walked by hand," add "what is left to you to look at,".

## Notes

Old factory, missing here: quicker by a person; written, run elsewhere (finding 1).
Next story: the hand check's case stays; add that edge.
Mode changed by the tester (critic's question 4) and night run (`not run`, verdict waits): hold.
class completeness: story briefs, stop, schema, free request
Q6: one home, the page; restating it caused 1-3
Q12, harness: fit
otherwise: "automate everything", finding 2
replacement texts: 1-7 re-read
probe: none -- plan gate

## Trail
Every anchor of section 2 stands once. Counts (last row an id): thin5 as stated; thin6 now 42/11, growing.
