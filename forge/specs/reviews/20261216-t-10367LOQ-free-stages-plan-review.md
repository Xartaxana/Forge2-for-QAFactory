# Review t-10367LOQ: plan rev. 4, free request as stages started by code

Critic, 16.12.2026. Plan `forge/specs/20261216-free-stages-plan.md` at 3e73b92 (as the designer returned it). Plan gate: "the diff" below means "the plan".

## Verdict lines

plan: blocker -- findings 1, 2, 3 block; failure_class: spec (the plan was drafted on a base that had lost 56 factory files, so its data design misses the existing stage, launch and gate tables) and capability (N5 and duty 8 as written)
mechanism carried whole (result.md section 2 items 1-8): blocker -- item 5's collect path is changed into a false read claim (F3); item 6's plan gate loses four mock checks without saying so (F8); the per-stage cost and reply rules of the runner are left out (F4)
nodes buildable: blocker -- N5 cannot run on the base (F2); N4 is too large and has no test for the waiting path (F7); N2 and N3 aim at a stage schema that does not exist (F1)
forks real and recommendations sound: fit_with_fixes -- Fork 1 is settled by fact, Fork 2(b) is a rule breach and so not a real choice (F10); Fork 3(a) changes briefs that were measured (F9); Fork 12(a) sends a host to a road that also has no page feed (F6)
edges: fit_with_fixes -- every edge is named; the one-page and over-three groups, a group emptied by unknown ids, and a stage that dies mid-feed are not decided (F8, F13)
one road (Q12): blocker -- `context --free` and the `free` row of `assignments.yaml` stay as a second free road with no node owning them; the per-call cap gets a third home beside `launches.yaml` (F1, F6)
factory node (project differs / free agent): fit_with_fixes -- `free agent:` leaves out the measured fact that the agent-led road found no more than the free agent (F6)
growth / minimum code: fit_with_fixes -- a new `factory/tools/free` package with its own record, gates and stage rows sits beside `record`, `exit_check`, `gate-rules.yaml` and `stages.yaml` and does not reuse them (F1)
VARIETY: fit_with_fixes -- the axis walk is present; axis 8 (host) does not answer for the no-resume host or for the default case where no host is confirmed (F6)
readers: blocker -- section 10 is stale after the restore and misses `launches.yaml`, `stages.yaml` (read by `factory/tools/rows`), `gate-rules.yaml`, `assignments.yaml` and `factory/tools/context` (F1, F6)
premises: C2 reproduced (both profiles say `launch` unknown; the mapping to `agent_path` lives in `factory/data/hook-points.yaml` row `launch`, not in `adapter.go::floors`); C1 is superseded by the restore
DUPLICATION AND CONSISTENCY: blocker -- `launches.yaml` (per-stage `wall_s`, `tools`, `stand`); `stages.yaml` `grouped`/`parallel_max: 2` against `max_checkers: 2`; `context.go::pointer` and the `## Outcome` section reader in `pages_check/selfcheck.go` against a new index printer; `knowledge.Context`; the journal as the store of spend (RULES, Measurement and money) against `stages.jsonl` (F1, F5)
CODE QUALITY: none found: a plan with no code; node sizes in F7
class completeness: the walk covered the restored-base axis (every plan statement that leans on main, listed in Seam notes), the collect and knowledge writer interfaces, the launch, stage and gate data tables, and the cost and reply rules of the result line; residuals carry nodes in F1-F13
probe: none -- plan gate, no new behaviour to mutate

## Findings

1. **blocks**: the restore makes the data design stale and it collides with the existing tables. Section 3 says "Routes and stages in ... `routes.yaml` and `stages.yaml` (rows added if main has them)". Both files now exist. Problems on the files as they are:
   - `stages.yaml` already has a stage `id: "plan"` (the story's test plan), and `launches.yaml` has a row `stage: "plan"`. The route `free-work = [plan, execute]` would name the story's stage.
   - `stages/1` rows hold `reads`, `leaves`, `craft`, `exit`, `critic`, `stop`, `grouped` and `parallel_max`. They have no brief, gate id or capability field.
   - `gate-rules.yaml` rows X1 and X7 are `implied: true`. X7 requires "one live finding" per knowledge entry, the kind of form-filling the spike measured as filled in formally (notes, r1 entry). A free stage row would inherit both rules. That changes the measured mechanism without saying so.
   - `launches.yaml` already gives each stage `wall_s`, `tools` and `stand`. The plan puts a per-call cap of 2400 s in the stage rows and again in the host `launch` object, so the cap has three homes.
   - `grouped`/`parallel_max: 2` is the existing form of "at most two"; the plan adds `max_checkers: 2` beside it.

   Fix: section 3, N2 and N3 restate the design on `stages/1`, `launches/1` and `gate-rules/1`, or name each extension. Asking for an extension of the stage schema is the Architect's question.
2. **blocks**: N5 cannot be built as written.
   - "knowledge rows go in through the knowledge package's own writer (`add`, `--source found:<source>`, `--by free-final`)": `factory/tools/knowledge/cli.go::runAdd` refuses any `--by` other than `session` ("free request writer must be session").
   - "path rows go to collect": the `collect.go` step has only `action`, `read` and `gap`, with no `note`. `validGap` refuses the mock's `"none"`, so section 9's "the `note` field (F8, F9) stays" does not hold.
   - "route doubt to collect": collect has only `path` and `words`, and W-593LOQ's `open` calls this "a new kind of collect entry".

   N5 owns only `save.go`. Fix: N5 owns the collect and knowledge changes, or maps each field onto the existing interface, with tests.
3. **blocks**: section 5 item 8 says "the pages per action are built by code from what it handed (checkers) and what the plan named (executor), so the agent claims no read". Collect's field is `read`. The mock's own planner brief says an executor "may not open the page at all", so code would write a read claim for pages the executor never opened. That is the false path line W-584PGG forbids, now built in by construction. It also changes result.md item 5 (the last stage wrote `path`) without saying so, and section 9's "Collect line built by code: stays" carries this unmeasured change. Fix: code builds `read` only from pages it handed; the executor's pages come from its own report or are marked as named, not read.
4. **major**: cost and reply rules of the result line are missing. Section 2 (4) writes "a stage row: ... cost", and section 6 adds the rows up per ticket. On a resumed session `total_cost_usd` is cumulative (notes, entry "Серия на ведомом исполнителе («j»)"; the r37-r43 entry: "цена этапа = наибольшее число его строк"). Summing a checker's page turns therefore over-counts, and the N7 cost criterion depends on this sum. The mock also keeps the first `result` line as the reply and sums durations when one call returns several lines (`Runner.run`). The plan says nothing on this, so a builder who takes the last line would carry the wrong reply. Fix: N4 tests for both.
5. **major**: N7 cannot be compared with its baseline.
   - The mock ran with `--model claude-sonnet-5-5` and `--mcp-config` (the browser), with credential variables stripped from the environment. The plan's `launch` object lists only argv, prompt channel, resume, result fields and cap.
   - U-D4 is found only by checkers in the browser (result.md section 3).
   - RULES, Writing factory code: "the yardstick is the free agent on that same model". N7 must state the model and use a [private] USD / 152 s baseline taken on that same model.
   - RULES, Measurement and money: "spend is the sessions its own journal names". The runner should name its sessions in the journal; `stages.jsonl` should not be a second carrier.
6. **major**: the road for a host with no launch.
   - Section 8 says "on a host without launch it gets the same briefs and gates through `next`". By C2 this is today's default road on every host. One agent running the stages as passes is the variant that result.md section 4 measured as finding no more than the free agent, and `free agent:` must say so.
   - Fork 12(a) routes a host without resume to the agent-led road, which has no page feed either.
   - `factory context --free` and the `free` row of `assignments.yaml` (`record start`, `collect path`) remain as a second free road. Section 9 says "Entry `context --free`: changes", but no node owns `factory/tools/context` or `factory/data/assignments.yaml`.
7. **major**: N4 has six subcommands, the launcher, the feed, the carry, relaunch, dead ends, waiting and the agent-led road. Section 2 says the critical question is "accepted by tests and a hand pass", but N4's test list has no row for `waiting`/`answer`/resume or for `wait --cap`, and N7c covers only the agent-led road. `decomposable:` N4a launcher, feed and carry; N4b states, questions and wait; N4c `next`/`said`.
8. **major**: the plan gate and the group edges.
   - The carried set includes "`work_checked` without [checks]" and "more than two checkers" with no runner move. The first silently drops the only stage that carries U-D4; the safe direction is blocking, as in the mock and the planner's "take the heavier".
   - The mock's checks for empty `goal`, empty `route_why`, a checker with no `pages` and `route_doubt.between` are dropped without a word.
   - Not decided: a group that becomes empty after unknown ids are dropped; the one-page group ("page 1 of 1" works) and the over-three group (advice, no gate).
9. **major**: Fork 3(a) has "the last stage of every route" write `save`. That puts save instructions into PLAN and EXECUTE, against section 3's "word for word ... with four slot changes". The planner brief is the one N8's 16/18 and 7/8 were measured on (notes, route-set-2). The recommendation must name the brief change and that N7 and N8 re-measure it.
10. **minor**: Fork 1 is settled by fact. Fork 2(b) is described by the plan itself as "a spec defect by the one-road rule", so it is a decision (BOOT provision 9; FACTORY.md section 2), not a fork.
11. **minor**: section 8's "2 of 3 runs in four series (r31-r43)" is wider than the evidence. The mechanism as carried (W-601..W-604) ran only in r38-r43; r31-r36 had another last stage and no checker knowledge. N8's thresholds are attributed to W-592LOQ, but they come from notes route-set-2. C2's carrier is wrong (see premises).
12. **minor**: the list of invariants touched misses RULES' start-load line ("factory text added to a role's start load removes at least as much"). The existing `factory/tools/secret_rows` reader is not named. N0 edits FACTORY.md sections 2 and 6 but not section 5, which still says two relaunches and two fix rounds against "one return per gate". The dead-stage relaunch and the debt lines under the answer are new and unmeasured, but are not labelled as such.
13. **minor**: a checker that dies after page 2 of 3: "one relaunch, fresh, same brief" does not say whether the feed restarts at page 1 or what happens to replies already carried.

## Seam and class notes

Statements the restore made stale: C1 whole; Fork 1; section 1 "shared with `context --free` if main has it"; section 3 "rows added if main has them"; section 9 "the command count was on main"; section 10 "`START.md` (absent here)" and "`routes.yaml`, `stages.yaml`: absent here"; N5 "depends: collect on the base (Fork 1)"; N6 "`factory/START.md` (on the base)"; "Not measured: main's state"; the `friction:` line. `START.md` "Work on one request" describes the old PDCA road and is a reader N6 must rewrite, not "text only".

Siblings (section 9): the marks agree with result.md section 4 (hook road goes, led executor goes, ABBA becomes a series of three) except three: "Collect line built by code: stays" (F3), "`note` field stays" (F2), and F7 "one return" without the FACTORY.md section 5 edit (F12).

Readers answered: the 5 hits for `craft-pages` and 3 files for `hosts` agree with the plan. Added: `launches.yaml` with `factory/tools/rows/walk_data.go` and `rows.go`; `stages.yaml` with `rows`; `assignments.yaml` with `context.go::readAssignment`. `base 3e73b92 is origin/main: no` (session branch; `git diff --stat 6037c68 HEAD -- factory` shows only `manual-pass.md` and `craft-pages.yaml`).

## Spot-checks

- The restore holds: `main.go::commands` has 11 rows, including `context`, `record`, `collect` and `exit_check`. Positive control: the same grep lists `version`.
- deep-look was in a checker group in every run from r27 to r43: confirmed in the notes tables (r27-r43 rows).
- The hang cost "390-719 s in four of six runs": confirmed in notes (the r37-r43 summary).
- `entry_line` names `context --free`: confirmed.
- The manual-pass wording is landed: `grep -c "the person the product is made for"` gives 1.

## Trail

Read: the plan and the brief whole; result.md whole; `stages.py` lines 20-79 and 180-628; RULES lines 1-107; BOOT lines 1-54; FACTORY.md sections 2 and 5-7; the Architect's answer sections 2-4; notes lines 199-211 plus a grep for deep-look and the hang; `owner-words.yaml` W-581PGG, W-587/588/590/592/593/599/600/602/603LOQ; `routes.yaml`, `launches.yaml`, `stages.yaml`, the head of `gate-rules.yaml`, `hook-points.yaml`, `assignments.yaml` lines 80-92, `START.md`; `context.go` lines 54-245; `collect.go` lines 24-36 and 228-275; `knowledge/cli.go` lines 148-172.

Ran: `grep -n '^\s*{"' factory/cmd/factory/main.go` (11 rows); `grep -n '"launch"' factory/data/hosts/*.yaml` (2 unknown); `grep -n '"plan"' stages.yaml launches.yaml` (both hit); `git diff --stat 6037c68 HEAD -- factory` (2 files); `ls forge/tools/refs.py` (exists).
