# Brief: whole-scope look (L-500LOQ, W-631LOQ, W-632LOQ)

The Lead's intent brief to the designer. Road: the same as L-497LOQ (brief, designer, plan critic, builder, code critic, three U3 runs); the owner approved the four rules and the verification herself (W-632LOQ), so no separate goal document (decided by the Lead).

## End state

A free request's testers cover the whole scope the request names, not the first target they meet: the plan lists the scope's targets with one main target, every listed target gets a first look before any target gets a second, the main target gets about half of the looks, and each tester's account closes by the list (looked, with evidence, or "not looked: why"). The list is a floor, never a fence.

## The owner's words (verbatim carriers)

- W-631LOQ: the problem (a tester spends the whole look on one page and skips or skims the others; "pages are only an example: the agent must check the whole needed area, not a part, and then assume the rest is the same").
- W-632LOQ: the go-ahead with her correction: agents are not limited to the targets of their plan; the plan is the minimum to look at; going deeper is no problem.
- The four rules she approved, verbatim: `forge/specs/recon/20261217-whole-scope-look-relay.md` ("WHAT I PROPOSED AND SHE APPROVED", items 1-4, her correction (2), "CODE", "Edges").

## Rules the spec must keep

1. Targets are what the request's scope consists of in this product (screens, server calls, roles, scenarios); each is main or ordinary; the planner writes the list from the request; the executor and checkers add what they find; a person's named priority is the weight.
2. Breadth first: each listed target gets its first look before any gets a second; a finding in progress is finished (red-analysis page) before moving on.
3. Shares are counted in looks (rows), never time: main about half, the others the rest equally; the next look goes to the target furthest behind its share. Shares steer the next choice, they cap nothing.
4. The account closes by the list: each target has its rows or "not looked: why"; "the same there" with no look is written as not looked; not-looked targets reach the person in the final answer.
5. Floor, not fence: no sentence of a stage text or a gate may read as "look only at the listed targets"; an added target is never a problem.
6. Code checks form only (W-598LOQ): every listed target has rows or an explicit not-looked reason in the stage's record; no listed target vanishes silently. Code never judges importance, sufficiency or meaning, nor a reason's truth.
7. Not tuned to U3 (W-586LOQ): no word about a form, a message, a delay or a named screen; the measured stage texts change as little as the rule needs. Universality: the rule speaks of targets of any kind (a CLI command, an API call, a report section), not of web pages.
8. One home per rule: the breadth/share/account rule lives in one place the executor and checkers both receive (a craft page or one shared stage-text part, the designer's fork with a recommendation), not copied into four stage texts.

## Facts (measured now by the Lead)

| claim | carrier | result |
|---|---|---|
| free stages are free_plan, free_execute, free_check, free_final, texts in one data file | `factory/data/assignments.yaml` rows with `stage` free_* | free_plan 5789 chars, free_execute 1618, free_check 1536, free_final 3021, plus parts (part_exec_pages, feed_first, feed_next, part_earlier, part_without, ...) |
| the executor's record is `work.json` with `done` (action, result, evidence), `not_done` (what, why), changed_in_plan, questions, learned | free_execute text, item 3 | as stated |
| a checker's record is markdown `checks/<n>.md`, one row per look, ending with "what you left unlooked and why" | free_check text, item 3; `feed_next` | markdown, no machine form |
| T2 (`gateWork`) checks evidence paths exist and that done/not_done are not both empty; T3 (`gateCheck`) checks each `checks/<n>.md` exists | `factory/tools/free/gates.go::gateWork`, `::gateCheck` | form only today |
| T1 (`gatePlan` -> `checkPlan`) reads `plan.json` through `readPlan` into `Plan`; tests_product (L-497LOQ) is checked there by `testingProblems` | `gates.go::readPlan`, `::checkPlan`, `::testingProblems` | the new list would be read the same way |
| the deep-look page asks "before the look, write its mission in one sentence" and "are what slowed or blocked you and what was left unwalked said?" | `factory/craft/deep-look.md` | as stated |
| the led road (`factory free next`) hands the same stages and gates to an agent that leads | `factory/tools/free/next.go::next`, `::gateHanded` | same gate table |
| U3 n7-14, n7-15: the deep-look checker spent its look on reset-password, never opened forgot-password | `measure/runs/20261217-plan-test-field/notes.md` N2.2 | 2 of 3 runs |

## Readers of the touched files (`python -B forge/tools/dispatch.py context --all --owns <file>`)

- `factory/data/assignments.yaml`: 15 outside: factory/START.md, factory/cmd/factory/project.go, factory/tools/collect/collect_test.go, factory/tools/exit_check/check_test.go, factory/tools/free/brief_test.go, factory/tools/free/free.go, factory/tools/free/run_test.go, factory/tools/free/state_test.go, factory/tools/rows/assignments.go, factory/tools/rows/assignments_test.go, factory/tools/rows/package.go, factory/tools/rows/rows_test.go, factory/tools/rows/walk.go, forge/archive/reviews/20261215-selfcheck-actions-plan-review.md, forge/mechanisms.json.
- `factory/tools/free/gates.go`: 2 outside: factory/tools/free/brief.go, factory/tools/free/record.go.
- `factory/tools/free/next.go`: 0 outside.
- `factory/craft/deep-look.md`: 2 outside: factory/data/craft-pages.yaml, forge/archive/pass3-drafts/20261209-fold2-M-draft.md.
- `factory/tools/rows/testdata/briefs/golden.json`: 2 outside: factory/tools/free/brief_test.go, factory/tools/rows/brief_test.go.
A new craft page or data row adds its own readers; the draft lists them.

## Edges to decide (each with its invariant)

One-target scope; routes without a checker (work); the answer route; who holds the list for a checker (the same list, first looks where the first tester's rows are thinnest against the weight); a plan written before the package update (no list: old record); the led road under the same gate; the relation to tests_product and to the deep-look page's mission and "left unwalked" lines; a checker's record being markdown (how code reads "rows per target" without judging meaning: a machine-readable line or block, the designer's fork); an added target; a target named twice; an empty list on a route that needs one; a list too long to look at in the stage's time (the floor is the list: what is not reached is "not looked: why", never silence).

## Verification (spec part N2)

Three full U3 runs on the new build in the n7-14..n7-16 set-up (`measure/runs/20261217-plan-test-field/series.sh`, new ids). Per run: the list with weights; looks per target for the executor and each checker; listed targets with no look and the reason; targets added beyond the plan; gate returns; U-D1, U-D3, U-D4; cost and time against five times the free run's price and 760 s. Main measure: the share of listed targets with at least one look with evidence, read by the Lead from the rows. Expected price told to the owner: about 6-7.5 USD for the three runs (estimate, not verified).

## Non-goals

No change of route choice, of tests_product, of the checker limit, or of craft pages beyond the one home of this rule; no time budget per target; no judgement of a reason by code.
