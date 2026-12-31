# Brief: the plan answers "does the request ask to test a product", T1 holds the page (W-630LOQ, L-497LOQ)

Lead, 17.12.2026, for a designer draft. Intent came from session «Фабрика баги расхождение» and the owner's word W-630LOQ («Да, строй и проверяй вариант 2»); her earlier question there: «А как код поймёт что задание на тестирование?» -- so the planner judges, code holds the consequence.

## Why
The free_plan text already says: "A request that asks to test or check a product always has the page `deep-look` in two places, whatever else you choose: with the executor (in `executor_pages`) and among the pages of one checker, not both." (factory/data/assignments.yaml, row kind free_plan). Nothing holds it. Measured over the 9 plans of n7-5e..n7-13 (`plan.json` of each run, command in facts): `deep-look` in executor_pages 8 of 9, in a checker group 3 of 9. In n7-13 no checker had manual-pass or deep-look and U-D4 was missed; the road mock lost runs the same way (measure/runs/phase4/free-path/road/notes.md, r30, r32, r44-r46, r50).

## Intent (the draft decides form and forks)
1. A new plan field the planner answers: does the request ask to test or check a product (boolean). The free_plan text gains the field and ties the existing `deep-look` sentence to it; the rest of the measured text is untouched (byte-equal outside the edited sentence and the field's description).
2. T1 (`factory/tools/free/gates.go::checkPlan`): the field is required on routes with an executor and must be a boolean; on `true` and a route with checkers, the required page is in `executor_pages` and in exactly one `checks` group; otherwise the usual one return to the planner with the list. T1 never judges the answer's meaning (W-598LOQ).
3. The page id is not in code: which page `true` requires, and where, is a package data row (factory/RULES.md universality); today `deep-look`.

## Edges to decide explicitly
field absent or not boolean; `true` on route `work` or `answer`; `true` with groups_max 0; the page absent from the craft index; the pair with part_checkers "Checkers on requirements" (one group: it holds the page); the led road (`free next`) uses the same T1; a plan that passed T1 before the package update is not judged again; a plan with `false` on a testing request (not judged: meaning is the planner's).

## Non-goals
No word about forms, messages or timing; manual-pass is not part of the rule (W-586LOQ); no change to checker, executor or final texts; no new stage.

## Check by measurement (BOOT: behaviour is accepted only by a run)
1. Cheap: the planner alone on the route-set requests (`measure/free-path/route-set/`): field answered right, no page forced on a non-testing request, T1 return fires and the planner fixes it.
2. Three full U3 runs as n7-11..n7-13 on the new build: field value, executor_pages, checker groups, T1 return or not, U-D1/U-D3/U-D4, cost per session plus chat, time against five times the free run's price and 760 s.

## Facts
- deep-look placement in n7 plans | `for d in /home/user/mybooks-runs/n7-*/free+factory/test-automation-framework/.light-factory/free/r-*/plan.json; do python3 -c "..."` (executor_pages contains deep-look; count of checks groups with it) | executor 8 of 9 (n7-8p: exploration); checker groups 1 in n7-12, n7-5e, n7-8p, 0 in n7-6e, n7-7, n7-9, n7-10, n7-11, n7-13
- T1 entry | `grep -n "func checkPlan" factory/tools/free/gates.go` | `func checkPlan(p Plan, answer []byte, answerBig string, index []string, table []rows.FreeStage) []string`
- Plan struct | `grep -n "type Plan struct" -A 10 factory/tools/free/gates.go` | Goal, Route, RouteWhy, Malformed, Actions, Risks, Checks, Doubt, ExecutorPages, Knowledge, KnowledgeOK
- free-stages rows | `head factory/data/free-stages.yaml` | free_plan runs_on [answer, work, work_checked] exit T1; free_check groups_max 2
