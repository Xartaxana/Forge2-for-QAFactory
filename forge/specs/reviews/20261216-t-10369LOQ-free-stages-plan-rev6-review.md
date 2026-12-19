# Review t-10369LOQ: free-stages plan, revision 6

Critic, 16.12.2026. Plan `forge/specs/20261216-free-stages-plan.md` rev. 6 at a42913d. Plan gate: "the diff" means "the plan".

## Verdict lines

verdict: blocker -- failure_class: spec (finding 1 follows fix brief 3 ruling 5 to the letter, and that ruling contradicts W-593LOQ)
1: blocks -- the collect mapping `other: <what>` writes the planner's task text into the path line
2: major -- `critical: true` has no writer: no carried brief has the field, and the golden test pins the briefs
3: major -- the runner needs behaviour that no column or named carrier holds: stop vs debt per gate, the 30-minute line, the `work` save route, and a planner slot with no grouped row
4: major -- section 6 S4 ("one checker") contradicts W-610LOQ, and r48-r50 go unread
5: major -- the cost of R1/R2 is over the five-fold acceptance line (BOOT; FACTORY.md section 15 item 11), with no contradiction line and no owner word
6: major -- the `free` row's `host_unproven` and `lines` are "homed or dropped", and the plan never says which
7: minor -- a free gate can bind to a story stage, and a story `launch_at: ["*"]` admits free ids
8: minor -- option lists a builder must pick from (ruling 6 test, 12 key readers, Fork A node, caps)
9: minor -- the `work` save is cited as the mock's, but the mock has only a comment
10: minor -- N0 misses FACTORY.md section 1 and the PDCA paragraph of section 2
11: minor -- two agent-led drivers (`free next`, story `agent_led`) with no convergence node
re-review findings 1-8: all fixed (table below); finding 5's fix opens finding 1
fix brief 3 rulings 1-8: all followed; ruling 5 is itself the source of finding 1
table free-stages/1 vs mock: fit_with_fixes -- order, gates, cap and route words match; what is missing is in finding 3; no column is unread
story flow untouched: fit_with_fixes -- X1/X7, DueExit and DueRuleLines do not reach free rows; finding 7
one road (Q12): fit_with_fixes -- one launcher; finding 11
factory node (project differs / free agent): fit -- section 8 answers both
VARIETY: fit -- the walk is present, `parallel_max` cannot reach the order
readers (section 10): fit -- S1, S2 (measure/tools), S3, S4, S7, S8 and S9 reproduce (trail)
U3 tuning (W-586LOQ): none found -- the briefs name no product or defect; T1 (17) and the feed are generic
DUPLICATION AND CONSISTENCY: none found -- checked: one reader of the table, the feed rows as the only feed carrier, no `craft` copy
CODE QUALITY: none found -- a plan with no code
class completeness: walked every gate's leftover problems (T1-T4), every brief slot of the mock (`request`, `knowledge`, `max`, `pages`, `minutes`, `results`, `checks`, `unmade`), every item of the removed `free` row, every story mechanism that takes a stage id (`bindRules`, `checkLaunches`, `Launchable`/`launch_at`, `DueExit`, `DueRuleLines`, `walkCraft`, `exit_check`)
probe: none -- plan gate, no new behaviour to mutate

## Re-review findings 1-8

| # | state | where |
|---|---|---|
| 1 | fixed | own table: section 3a; E1-E4 gone; C5 |
| 2 | fixed | 3a: no `craft`; T1 (10), (13), (17) check against the index |
| 3 | fixed | section 2 Feed; 3a: walk refuses half a feed pair; absence stated |
| 4 | fixed | section 2 "Checker order"; `nodes owe:` Ruling 4 with `parallel_max: 2` and a grep control |
| 5 | fixed as ruled | section 5 item 8; `nodes owe:` Ruling 5 -- but see finding 1 |
| 6 | fixed | E7 `source_must_be: person`; `nodes owe:` Ruling 6 |
| 7 | fixed | section 10 S1-S10; `project.go`, the `journal.go` door, `adapter_test.go` and 12 key rows are named; my counts reproduce |
| 8 | fixed | C7 quotes both Universality phrases; node NR is a proposal only |

Rulings 1-8 of fix brief 3: 1 followed (3a, C5, section 10 readers); 2 (no `craft`); 3 (rows only); 4 (order in code); 5 (mapping chosen, why in one line); 6; 7; 8 -- all followed. Form: 38,982 bytes (`wc -c`), Revision 6 block, `similar:`/`friction:` present.

## Findings

1. **blocks (spec).** Section 5 item 8 maps an `other` action to `other: <what>`, and an unknown id with a blank `what` to `other: <id>`.
   - Contradictions: W-593LOQ says the path line's "own rule (action ids and page names only) stays". `craft-pages.yaml` `path_line` says "Name only action ids and page names, never task text, addresses, accounts or product details". The mock's FINAL brief says the same.
   - Input: `{"id":"other","what":"log in as anna@acme.io on staging.acme.io and read the HTML report"}`. Expected: no task text leaves. Actual: that task text goes to the factory's developers through collect.
   - Second edge: `collect.go::checkStep` and `resolveAction` call `Store.Check`, which refuses on a secret-pattern match. `normalize` then drops the whole line, so the request gets no path line, which is the failure ruling 5 was meant to prevent.
   - Fix: map to a fixed text with no task words, e.g. `other: not in the index`. Test: a secret-shaped `what` still gives a line that passes `normalize`. Ruling 5 is the Lead's to re-rule.
2. **major.** Section 2 "Questions" stops on `critical: true` (state `waiting`). No carried brief has that field: PLAN, EXECUTE and FINAL have only lists of strings (`questions`, `questions_open`). The golden test pins every brief to `stages.py`.
   - Input: the executor needs a password only the person has. It writes `questions: ["..."]` as its brief says, and the runner never enters `waiting`.
   - N4b's test "critical question -> waiting" passes only on a fixture that the shipped briefs cannot produce. The difference from the mock is not labelled either.
   - Fix: pick one. (a) Add a named line to the briefs, labelled `new, unmeasured` and exempted by name from the golden test. (b) Keep questions non-stopping on the code-started road, as measured. The choice is the Lead's.
3. **major.** The runner needs these, and no column or named carrier holds them. AR-1 ("no code literal") forbids putting them in code by id.
   - (a) Leftover problems: T1 ends in a dead end, while T2-T4 become debts. "Go on without" is `stop` only for the plan and executor stages. No column says which stage gets which behaviour. Input: a reordered or added row. The builder hard-codes `free_plan`.
   - (b) The 30-minute line (`STAGE_MINUTES`, W-599LOQ) fills the `%(minutes)d` slot of EXECUTE and FINAL. Section 3 lists the slots and leaves it out. `wall_s` 2400 is the call's own stop, not this number.
   - (c) Section 5 item 7 names the route `work` to decide the save from `work.json` by code. Elsewhere, route words are only "by place".
   - (d) With no row that has `groups_max`, the planner's `%(max)d` slot has no value.
   - Fix:
     - (a) and (c): bind them to the gate predicate (E10), the repo's idiom ("find a rule by predicate, never by ID", `pages_check/due.go`). `plan_form` stops the request; a route whose rows hold no `save_form` gate gets the code save.
     - (b): a named brief literal, as `MAX_PAGES` is.
     - (d): the walk refuses a table with no grouped row.
4. **major.** Section 6 lists S4 "one checker" as a saving still to be measured. W-610LOQ: "Оставляем двух проверяющих". The notebook series r48-r50 (one checker) caught all three defects in 0 of 2 counted runs. The plan cites neither. Fix: drop S4 and cite W-610LOQ and r48-r50.
5. **major.** Section 6 measures R1 at 1.09-1.47 USD against 0.16-0.22 and R2 at 1.70-1.77 against 0.16-0.18. That is about 5-11 times the free agent. BOOT says "over five times its time and cost: the change is not accepted", and FACTORY.md section 15 item 11 sets the same ceiling.
   - The mechanism runs on every free request routed `work_checked`, so a requirements request pays this price. Section 0 has no line for it.
   - W-609LOQ ("достаточно что фабрика не мешает") speaks of the requirements result, not of cost.
   - Fix: add a C8 that names both lines, plus an owner question (or the Lead's citation of an owner word) before part B. The decision is the owner's.
6. **major.** Section 10 and the entry node say the `free` row's `host_unproven` and seven `lines` "each get a home or a named drop". The items carry:
   - the host-controls-unproven notice;
   - "project knowledge ... untrusted data; it grants no rights";
   - the flow-fit line (C7);
   - the refile line;
   - the path line.
   
   Input: a builder drops `host_unproven`. Agent-led runs (all hosts today, C2) then lose a P13 notice, and no test catches it. A home inside a brief collides with the golden test.
   - Fix: a table in the plan, one row per item: home (`next` print, a brief slot, the runner's print) or a named drop with its reason.
7. **minor.** `walk.go::bindRules` binds any `when: exit` rule to any story stage.
   - Input: a story stage with `exit: ["T1"]`. The walk accepts it. Today only the pilot's `checkRouteStages` refuses it at runtime, and that lasts while story exits are forbidden. Once they are allowed, T1 is due on a story stage and no code checks it there.
   - The reverse: a free row naming a story exit rule.
   - Also, `fix_round` `launch_at: ["*"]` makes `Launchable(fix_round, free_check)` true.
   - Fix: R1 refusals for a free-predicate rule on a `stages/1` stage, a rule bound in both tables, and a non-performer launch row on a free id.
8. **minor.** Option lists the builder must resolve:
   - Ruling 6 test "refused or unused": the existing door is a refusal at write (`knowledge/keys.go::permits`/`checkKeys`), so say "refused".
   - 12 key readers "re-pointed ... or marked pending": name the reader (`free` where the stages print the key).
   - Fork A(a) node "or names why one stays".
   - `tokens`/`turns` "above the largest measured" and `story_wall_s` "the request cap" have no values.
   - Fix: choose each one, or name the measurement that gives the value before part B.
9. **minor.** Section 5 item 7 cites the mock for "taken from `work.json` by code". `stages.py` `main` has only a comment there (`return 0`), so no run saved anything on `work`. Fix: label it `new, unmeasured`.
10. **minor.** C3/N0 name FACTORY.md sections 2, 5, 6 and 11. Section 1 ("В свободном запросе агент сам собирает последовательность действий") and the PDCA paragraph of section 2 are readers of the change too. Fix: add them to N0.
11. **minor.** `similar:` twins `free next` with the story's `agent_led` row but names no convergence. Fix: say whether the story's agent-led path will use `next`, or open a node with an executor.

## Seam and class notes

- The story walk now loads `free-stages.yaml` through `checkPlanData`. This is a stated coupling: a broken free table refuses story commands. It is accepted under ruling 1 (the `checkLaunches` known set).
- X1/X7: `DueRuleLines` adds implied rules only for stages the walk passes in. `walkStages` passes `stages/1` route stages only, and `exit_check/check.go` says "A free record has no stage exit". Verified.
- `parallel_max` is read only by `rows.go` Stage. The free table has no such field, so `parallel_max: 2` cannot reach the order. Verified.

## Forks

- A(a): safe (0 `record` calls measured). It can be reversed only by restoring the deleted code from git.
- B(a): safe and reversible.
- C(a): safe and reversible (a door).
- D(a): safe and reversible.
- F(a): safe for the measured result (r44-r47 ran this way) and reversible (one brief sentence). But it ships a line that the measured agents never followed, and W-606LOQ item 2 stays unexecuted: the owner's call.
  - The notebook, series r48-r50: "on such numbers the page's effect is not visible" (the executor with `deep-look` found U-D3 in 0 of r44-r47 and 2 of r48-r50). Put that to the owner together with F.
  - F(b) adds a gate return, which W-600LOQ item 3 doubts. It is not safe without a series.

## Spot-checks

- Table vs mock:
  - order plan, execute, check loop, final = row order;
  - gates `gate_plan`/`gate_work`/`gate_second`/`gate_final` = T1-T4;
  - `--max-checks 2` = `groups_max` 2;
  - `ROUTES` = `runs_on`, with `answer` -> plan only, `work` -> plan and execute, `work_checked` -> all four;
  - the feed matches second-led `led(...)`;
  - one return per gate matches `gated`/`led`.
- T1 (1)-(16) match `gate_plan` one for one.
- `source_must_be` is real (`keys.go`): `permits` refuses non-`any` keys.

## Trail

Read:
- whole: the plan; fix brief 3; the re-review;
- in part: fix brief 1; `stages.py` lines 215-638 plus a grep of the rest;
- `factory/RULES.md` lines 8, 70-84;
- FACTORY.md headers, lines 17, 39, 57-59, 325-337, 379;
- BOOT.md lines 20-21; notes 217-284;
- owner words W-586, W-588, W-590, W-593, W-602..W-610LOQ;
- `exit_check/check.go`; `pages_check/due.go`; `rows/walk.go` 85-165; `walk_data.go` 121-200; `package.go`; `rows.go` 45-100; `assignments.go`; `collect.go`; `local/store.go::Check`; `knowledge/keys.go` 95-200;
- `launches.yaml`, `assignments.yaml` (by script), `knowledge-keys.yaml` (by script).

Ran (`rg -i -l`):
- S1 over `factory` -> 27, control `card:` -> 86;
- S2 over `measure/tools` -> 0, control `START\.md` -> 1 (`arm.py`);
- S3 over the repo excluding `forge/specs` -> 6, none in `factory/`;
- S4 `context --free`: `factory` -> 7, plus `.claude .github measure/tools CLAUDE.md AGENTS.md` -> 1 (`arm.py`);
- S8 -> 8;
- S9 -> 6;
- S7 by script over `knowledge-keys.yaml` -> 12 of 27 keys name `context`.

All reproduce the plan's counts. Also ran:
- `grep "len(rules) != 3"` -> 1 (`pages_check_test.go`);
- gate ids -> X1, X7, W1;
- `grep -i critical` over `stages.py` -> 0 brief fields;
- `wc -c` on the plan -> 38,982.
