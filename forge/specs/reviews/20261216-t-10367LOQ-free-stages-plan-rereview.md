# Re-review t-10367LOQ: plan rev. 5, free request as stages started by code

Critic (fresh), 16.12.2026. Plan `forge/specs/20261216-free-stages-plan.md` at 7f15caa; fix diff `git diff 3e73b92 HEAD`. Plan gate: "the diff" means "the plan".

## Verdict lines

plan: blocker -- findings 1 and 2 block part B; failure_class: spec (the fix brief F1 ruled "design on the existing tables", so the alternative of a table of its own was never put to the Architect) and capability (E1's rows and readers are underdetermined)
schema extensions E1-E10: blocker -- E1-E4 are the price of the story tables, E6-E10 are needed in either design, and E2, E4, E5 are served by existing fields (findings 1-3)
one road (Q12): fit_with_fixes -- one launcher holds; but E1 puts a second form of stage row inside `stages/1`, and every reader must branch on it (finding 1)
factory node (project differs / free agent): fit -- section 8 answers both; the no-launch road states the measured result
VARIETY: fit_with_fixes -- the walk is present; a project's `parallel_max` key silently changes the checkers' measured order (finding 4)
readers: fit_with_fixes -- the 27-file count reproduces; the `context` readers and the `arm.py` hit do not (finding 7)
premises: C5 reproduced (`rows.go::checkHandoff`, `checkRouteStages`); C2 reproduced (`hook-points.yaml` row `launch`, `floor: agent_path`)
DUPLICATION AND CONSISTENCY: fit_with_fixes -- `feed` states the same fact as the `feed_first`/`feed_next` rows (finding 3); `craft` on a free stage duplicates the index (finding 2)
CODE QUALITY: none found: a plan with no code
class completeness: walked every implied rule (X1, X7; grep `"implied": true` gives 2), every reader of `stages/1` that the walk calls (`checkRouteStages`, `checkHandoff`, `checkLinks`, `DueExit`, `DueRuleLines`, `walkCraft`, `bindRules`, `record/contract.go`), the collect step against the planner's action form, the key table against the new key, and the RULES lines that define a free request
probe: none -- plan gate, no new behaviour to mutate

## The first review, F1-F13

F1: fixed in form -- rows have new ids, the table is present, X1/X7 each have a line, the cap's one home is `launches.yaml` `wall_s`, and `groups_max` is given with its why. New defects: findings 1, 2, 4.
F2: fixed -- `by: session`, the mapping onto `action`/`read`/`gap`, `note` stays out of collect, and `doubt` is a new kind with an owning node. The mapping introduces a new defect: finding 5.
F3: fixed -- `read` comes only from pages code handed; pages named by no action go to `other: across the request`.
F4: fixed -- section 2 has the first `result` line, summed durations, and the largest cost per session; a test row is in `nodes owe:`.
F5: fixed -- C1 keeps RULES "binds no model" above the brief's ruling and names the contradiction. Tool config is E7, the environment is stripped by E6, the baseline is on the same model, and spend goes to E8. New defect: finding 6.
F6: fixed -- `free agent:` carries result.md section 4; `context --free` and the `free` row are replaced with an owning node; no-resume is decided, labelled `new, unmeasured`, and N7d is named. New defect: finding 8.
F7: fixed -- N4a/N4b/N4c with the waiting, answer, resume and `wait --cap` rows.
F8: fixed -- the sixteen checks agree with `stages.py::gate_plan` one for one, (17) is labelled, all checks block, and the group edges are decided.
F9: fixed -- the briefs are unchanged; on `work` the save comes from `work.json` by code.
F10: fixed -- Fork 1 is gone; the launcher is a decision.
F11: fixed -- r38-r43, route-set-2, `hook-points.yaml`.
F12: fixed -- C6, `secret_rows`, FACTORY.md 2/5/6, and the labels are present.
F13: fixed -- the feed restarts at page 1; `checks/<n>.dead.said.md` is kept and not carried.

## Extensions E1-E10, one by one

E1 `record: task`: needed only by the story-table design. As drafted it is wrong, because its readers are incomplete and the rows it allows are unwritten (finding 2).
E2 `ends`: an existing field serves. Once E1 lifts `checkHandoff` for task stages, the C5 ground for E2 ("a one-stage route cannot exist") is gone. Three `routes.yaml` rows serve: `free_answer=[free_plan]`, `free_work`, `free_checked`. The runner picks the row by the planner's word, which it has to read either way.
E3 `groups_max` (+ `group_pages_advice`): needed as drafted if the rows stay on `stages/1`; `parallel_max` is stand concurrency (`craft/stand.md`). `group_pages_advice` has one reader, a brief slot, so it is a brief constant, not a schema field.
E4 `feed`: an existing field serves. The presence of `feed_first`/`feed_next` assignment rows for the stage already states page-per-turn. Two carriers can disagree (finding 3).
E5 slots and kinds: an existing field serves. `validatedAssignment` accepts any identifier kind and any non-blank `text` (`rows/assignments.go`), so `feed_first`, `feed_next` and `gate_return` load today. Slot filling is the runner's. The "readers that change: `rows/assignments.go`" column is wrong.
E6 `launch` object: needed as drafted; today the profile field is a status string.
E7 `launch_tool_config`: needed, but wrong as drafted on the source of the key (finding 6).
E8 `stage_session`: needed as drafted. `journal.go::safeEvent` refuses any kind outside `free_start`, `free_refile` and `path_end`, and `event` has no stage or cost.
E9 `doubt`: needed as drafted (W-593LOQ `open`; `collect.go::parseArgs` has `path` and `words` only).
E10 predicates: needed as drafted. `pages_check/due.go::gatePairs` is closed at three pairs. E10 is needed in either design.

## Findings

1. **blocks (spec)**: the design choice behind E1-E4 is not put as a choice. Fork E says "recommended as drafted, each the smallest field found", with no alternative. The friction line says it: "`stages/1` binds stages to the story record (C5)". Judgement for the Architect:
   - Of the ten extensions, E6-E10 are the same in either design: host launch, project key, journal, collect, gate predicates. The real choice is E1-E4 on the story tables against one table of the free request's own (`free-stages/1`: stage id, gate rule id, feed, group cap, route words) read by the runner.
   - E1 is a tag that switches off nearly all of a `stages/1` row's meaning for a task stage. It switches off record-section `reads`/`leaves`, the first/last handoff rule, the no-exit refusal, the implied X1/X7, and the cumulative `DueExit`. What stays shared is id, craft and the joins to `launches.yaml` and `assignments.yaml`. Those joins work from any table that names the stage id.
   - Readers changed, `estimate, not verified`:
     - Story-table design: `rows.go` (Stage, `checkRouteStages`, `checkHandoff`, `checkDefinition`), `walk.go` (`walkStages`, `walkCraft`), `walk_data.go::checkLinks`, `rows/due.go::DueExit`, `pages_check/due.go::DueRuleLines`, `record/contract.go` and `story.go`, and their tests. That is about 7 production files, all of them guards of the story pilot (C3-2).
     - Table-of-its-own design: one new reader; `walk_data.go::checkLaunches` (its `known` set takes the free ids, so `launches.yaml` stays the cap's one home); `walk.go::walkRules` (binding T1-T4, so they are not "orphan"). That is about 3.
   - Safety: under E1, any stage row with `record: task`, a story one included, escapes `checkHandoff` and the implied X1 `row_or_empty` by one data value. Nothing in E1 refuses the tag on route `story`. A table of its own opens no exemption path in the story's checks.
   - Growth: every future reader of `stages/1` (`run_stage`, C4-1; the story launcher) must remember the tag. A reader that forgets it treats free stages as story stages: `allStages` and `record/contract.go` already list every route.
   - One road: the launcher, briefs (`assignments`), caps (`launches`), gates (`gate-rules`) and journal stay single in both designs. Only the stage list differs. A second table for a thing with different semantics is not a second road. A tagged union whose tag disables the table's checks is a second form inside one road.
   - RULES (Writing factory code: "a request in chat stays a free request unless its goal and scope match a whole flow") keeps its meaning if `free` stays off `routes.yaml`.
   - My judgement: the table of its own is smaller and safer.

   Fix: Fork E gets option (b), a table of its own, with the reader lists above. The decision is the Architect's.
2. **blocks (capability, if the story tables are kept)**: section 3's rows cannot pass the walk as written, and E1's reader list misses two readers.
   - Section 3 gives `reads` only for `free_plan` (`[]`) and `free_final` (`["*"]`), which is record-section language. E1 says a task stage's reads and leaves "are task-record files". `Leaves.addTo` requires non-empty `required` identifiers, so `plan.json` fails `^[a-z][a-z0-9_]*$`, and no `leaves` are given for any free stage.
   - `pages_check/due.go::DueRuleLines` appends every implied rule for every stage. Its only caller, `walk.go::walkStages`, would put X1 and X7 on each free stage. E1's readers name neither it nor `rows/due.go::DueExit`, which carries T1 forward to later stages.
   - `craft` = "pages each may be handed" has no reader in the free design: T1 checks pages against the index. It would be a copy of the index that goes stale with every new page.
   - Node 1 of `nodes owe:` ("the walk green on the shipped data") cannot be met.
3. **major**: `feed: page_per_turn` (E4) and the `feed_first`/`feed_next` rows (E5) carry one fact twice. A stage with `feed` and no `feed_next` row, or the reverse, has no stated behaviour. Keep one carrier: the rows.
4. **major**: `free_check` `parallel_max: 1` is the carrier of "checkers run in turn, checker 2 named checker 1's file" (section 2). `craft/stand.md` and the key `parallel_max` (`knowledge-keys.yaml`, "absent_means: stage default") let a project raise it for its stand. Input: project key `parallel_max: 2` -> both checkers start at once -> checker 2's brief names a `checks/1.md` that does not exist yet, and the measured order is lost silently. The order is the mechanism's and must not sit in an overridable field.
5. **major**: section 5 item 8, "`action` = each plan action id". The planner brief allows `"<action id from the index, or other>"` (`stages.py` PLAN). `collect.go::resolveAction` accepts an index id or text, or `other: <words>` only, and `normalize` refuses the whole line on one bad step. Input: action `{"id":"other","what":"read the HTML report"}` -> `unknown action "other"` -> no path line for the request. T1 checks action pages, not action ids. Fix: `other` -> `other: <what>`, and an id not in the index is either a T1 check (`new, unmeasured`) or mapped the same way; test in `nodes owe:`.
6. **major**: E7 `launch_tool_config` adds tools to every stage's launch, which is a right. Section 1 says knowledge is "data to verify, never a right", and the `free` row says knowledge "grants no rights". The key's `source_must_be` is not stated. Rights keys (`access_scope`, `verified_targets`, `raise_permission`) are `person`. Fix: `source_must_be: person`, and the node tests that a `found:` row of this key is not used.
7. **minor**: section 10.
   - "1 in `measure/tools` (`arm.py`)" does not reproduce: my grep without the quoted words over `measure/tools` gives 0; the same grep over `forge/tools` gives `size_ratchet.py`. `arm.py` names `START.md` (its line "run the profile step of START.md"), not the tables.
   - The `context` removal misses three readers:
     - `cmd/factory/project.go` (`s.TicketDetails = context.TicketDetails`), a production reader;
     - `journal/journal.go` (refusal door "use the id printed by factory context --free", which becomes a door nobody can use: RULES Refusals and doors);
     - `host_adapter/adapter_test.go`.
   - `knowledge-keys.yaml` names reader `context` on ten keys, and `walkPending` makes each one an "unknown reader" once the package goes.
   - `nodes owe:` F6's grep-zero test catches the text, but not `TicketDetails` or the readers.
8. **minor**: C3 names FACTORY.md only. RULES itself defines the free request as stageless:
   - Universality: "what the node gives an agent outside a flow (a free request, no stages)".
   - Writing factory code: the free/flow line quoted in finding 1.
   W-604LOQ moves the mechanism, so these lines are readers of the change. They need an edit proposal or a named node (RULES is the owner's text, so a proposal, not an edit).

## Seam and class notes

What part B must not inherit:
- E2, E4 and E5 as schema fields;
- `parallel_max` as the order carrier;
- `craft` on free stages as a second index;
- `action` copied raw into collect;
- E1's reader list as complete;
- an E7 key a `found:` row can set.

If the Architect keeps the story tables, the data node owes:
- the `leaves`/`reads` form of a task stage;
- a refusal of `record: task` on route `story`;
- the `DueRuleLines`/`DueExit` changes.

## Spot-checks

- C5: `checkRouteStages` refuses `Exit` outside preview ("expected no stage-specific gates"); `checkHandoff` requires `reads` empty only at i==0 and `["*"]` at the last stage. Read directly.
- Only two implied rules: `gate-rules.yaml` rows X1 and X7 (`implied: true`); W1 is `ci`.
- The 16 mock checks: `stages.py::gate_plan` lines read; the order and conditions match section 2's (1)-(16).
- E5: `validatedAssignment` has no kind list (control: the shipped kinds `cases`, `fix_round`, `explore` and `delivery` appear in no Go switch; grep for `"fix_round"|"explore"` over `factory/tools` hits only `delivery` as a record section).
- Section 10's count: 27 files reproduced.

## Trail

Read: the plan whole; the first review and the fix brief whole; `factory/RULES.md` whole; `stages.yaml`, `routes.yaml`, `launches.yaml`, `gate-rules.yaml` whole; the `assignments.yaml` rows summarised by a script; `knowledge-keys.yaml` (cut at 230 columns); `hosts/*.yaml`; `rows.go`, `walk.go`, `walk_data.go`, `assignments.go`, `rows/due.go` whole; `pages_check/due.go` (`DueRuleLines`); `exit_check/check.go`; `record/contract.go`; `journal.go` (event, `safeEvent`); `collect.go` (`step`, `normalize`, `resolveAction`, `validGap`); `context/local_stage.go` head; `version_test.go` lines 40-60; `stages.py` lines 23-50 and 279-330; W-588LOQ, W-604LOQ, W-606LOQ.

Ran:
- the section 10 pattern over `factory` -> 27;
- without the quoted words over `forge/tools`, `measure/tools`, `.claude`, `.github` -> `size_ratchet.py` only;
- `grep -rn 'context --free' factory` -> `START.md`, `craft-pages.yaml`, `version_test.go`, `journal.go`, `journal_test.go`, `adapter_test.go`, `context.go`;
- importers of `factory/tools/context` -> `main.go`, `project.go`;
- `parallel_max` readers -> `stand.md`, `knowledge-keys.yaml`, `stages.yaml`, `rows.go`, `rows_test.go`;
- callers of `DueRuleLines|DueExit` -> `walk.go` only.
