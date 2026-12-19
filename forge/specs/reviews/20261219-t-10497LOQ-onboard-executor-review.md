# Review t-10503LOQ of t-10497LOQ (onboarding runs only the executor), head 9d010b95

critic: t-10503LOQ; reviewed: w/t-10497LOQ f67866aa..9d010b95, tree /home/user/wt/t-10497LOQ; node L-512LOQ; owner's word W-653LOQ.

## Verdict lines

- onboarding road (run.go onboardPlan, stages, planBefore, readPlan): blocker -- F1: the bare synthetic plan starves the onboarding's saver, so no path line is written and the journal request is never closed (failure_class: recon)
- tests (Q5): blocker -- F2: probe 2 survived (the agent road's gate of free_onboard has no row); F3 duplicate world builder; probe 1 killed; red-before reproduced
- ordinary request unchanged: fit -- every changed condition reduces to HEAD's when `r.onboard` is false; onboardPlan returns nil for a non-onboarding start row
- T1 refuses route onboard for an ordinary request: fit -- onboard.go:294-295 unchanged, TestOnboardRouteCheck green
- question cap counts every ask: fit -- ask.go questionCap logic untouched (comment and a parameter rename only)
- comment batch (F1 of t-10494LOQ): fit -- three comments say what the code does; `ids` renamed `lines`; W-654LOQ cited, a `word` row in forge/owner-words.yaml
- craft/onboarding.md: fit -- names no planner before it; no edit was needed
- one road: fit -- the route comes from the table's onboarding row (onboardRow, `onboarding: true`, `runs_on`), the planner is table row 0 as roleOf already reads it; no name branch
- factory node (project differs / free agent): fit -- `project differs: none` (package-internal route) and `free agent:` are both answered in the dispatch; the change brings the factory closer to the free agent
- VARIETY: fit_with_fixes -- F4: a silent pick of `runs_on[0]` (not blocking)
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F3 (run_test.go:1369-1377 copies setup run_test.go:162-182); production code reuses isOnboarding and onboardRow, nothing re-implemented
- CODE QUALITY: fit -- onboardPlan 13 lines, nesting 1; the stages condition is correct under Go precedence; no dead branch (see Spot-checks 3)
- architecture: fit -- no AR-n applies to factory/tools/free (grep `AR-[0-9]` over factory/RULES.md and forge/FACTORY.md: 0 hits; positive control, same grep over forge/specs: 10 files); producer/reader walk is in the class line; one producer removed with a reader left (F1)
- class completeness: walked every reader of a Plan field and of table[0] for an onboarding request: Route (run.go:166, save.go:20 ok); Actions (save.go:130 planSteps, starved: F1); ExecutorPages (save.go:287 pathLine starved: F1; brief.go:199 ok, the stage page is added); Checks (no checker on route onboard); Targets (brief.go:244, now empty: the onboarding brief has no scope block; state.go:472 prints nothing); Knowledge/Scope (brief.go:379 not reached, onboarding=true returns first; state.go:561 `handed` line now empty); Doubt (not reached); table[0] (run.go:239 skipped, brief.go:189 and gates.go:338/347 T1 only)
- probe: 3 runs through forge/tools/mutate_once.py --root /home/user/wt/t-10497LOQ, each with a green control first: 1 killed, 1 survived, 1 killed (a witness for F1)

## Findings

F1 -- blocker (blocks merge), failure_class: recon. save.go:287-293 with run.go:101.
For an onboarding request the plan is now `&Plan{Route: "onboard"}`. The saver still reads the planner's fields: saveOnboard calls `r.pathLine(r.planSteps())` (save.go:106). planSteps ranges over `r.plan.Actions` (nil), and pathLine's `handed` comes from `ExecutorPages` and `Checks` (nil). So `pathSteps` returns nothing and `if len(steps) == 0 { return nil }` (save.go:292) returns early. collect.Path and journal.PathEnd never run.
Input: any onboarding under a real session that reaches `done`. Wrong output: no path line, and no `path_end` for the request. The requests listing reads it `open` (journal/commands.go:351). collect's CLI, which calls PathEnd with no request id, would end this request as the session's open one (journal.go:379, 424). closeAnswer's comment (save.go:166-168) says the other routes close the request when their path line is written. At HEAD, T1 required `actions` on route onboard (gates.go:401, onLater), so the line was always written.
Witness: probe 3 put a panic in that early return. TestOnboardingRunsOnlyTheExecutor died in `pathLine({0x0,0x0,0x0})` called from `saveOnboard`.
TestOnboardRouteSaves (onboard_test.go:16, 21) hides the gap: it still saves an onboarding over a planner's plan that has `actions:[learn-project]` and `targets`, and production no longer produces that world.
The dispatch's siblings line named only plan.Route and table[0], and the starved readers read Actions and ExecutorPages.
Fix (the shape is the Lead's decision):
- (a) onboardPlan also seeds `ExecutorPages` from the onboarding row's own `page` (table data). pathSteps then writes one `other: across the request` step reading it. brief.go:200 already skips a page that is named twice.
- (b) saveOnboard closes with a file-less PathEnd, as closeAnswer does, when it has no steps.
Either way, add one row: the onboarding run under a real session (as saver() sets `s.Session`, save_test.go:29) ends with `journal.Ended` true. Also bring onboard_test.go's `onboardPlan` world into line with production.

F2 -- blocks merge (tests). run.go:529-531 is not covered on the agent road.
Probe 2 turned `if r.onboard {` in runner.readPlan into `if false {`, and TestNextOnboardingHandsTheExecutorFirst stayed green. The guard carries load on the agent road's second `next`. lead -> leadOn -> gateHanded with free_onboard at i=1>0 calls r.readPlan (next.go:156-158). Without the guard it reads the absent plan.json and returns "free: the plan cannot be read after its gate". The onboarding could then never pass T5 on `led`/`solo`. goneWithout (run.go:513) reads it too.
Edge (1) says "both roads", but the new next row covers only the first hand-out.
Fix: carry TestNextOnboardingHandsTheExecutorFirst (next_test.go:363-371) through the return. Write onboard.json, run a second `next`, and expect `done` with no free_plan stage_start. That row kills probe 2.

F3 -- fix before merge (duplication). run_test.go:1369-1377.
The `onboarding` helper repeats setup (run_test.go:162-182) step for step: journal.Start, Open, a start row and a road row, then a `running` claim. It only adds `onboard`/`onboard_version` and a road argument. The diff should have extended setup instead, for example a variant that takes the start row and road, which setup then calls. setup has 17 callers, and they all stay as they are.

F4 -- not blocking (VARIETY). run.go:97-101.
`routes[0]` is taken silently when the onboarding row's `runs_on` lists more than one route, and onboardRoute (onboard.go:281-293) accepts any of them. A table with two onboarding routes would get a silent default that the run never names (RULES Universality: "a default is silent unless it is declared in data and the run says it was taken"). The shipped row has one route.
Fix: refuse `len(routes) != 1` with the same PackageDefect as the empty case.

## Seam and class notes

- newRunner now returns a non-nil runner together with onboardPlan's error. Both callers check err before using it (run.go:118-121, next.go:40-43). The new struct field is additive, and the stages condition is edited in place without reordering.
- Behaviour that changed beyond the stages, named here so the Lead sees it (no finding): the onboarding executor's brief loses the `part_scope` block (the planner's targets), and `free status` prints no "knowledge handed" line for an onboarding. Its brief hands every row through ContextWithIDs anyway.
- Analogs outside owns: none. save.go, brief.go and state.go are outside the builder's owns, so F1's fix (b) needs save.go added to the owns. Fix (a) stays inside run.go.

## Spot-checks

1. Red-before: probe 1 dropped `i == 0 && r.onboard` and printed `launches [free_plan free_plan] ... dead_end`. That is the builder's claimed red at HEAD, reproduced in the probe.
2. Ordinary request: TestStartRunsStages (5 stage_start rows, 1 doubt file, so free_plan ran) is green in the DoD run.
3. onboardRoute's `case onboarding && !in` (onboard.go:292) is not dead. A record that was handed free_plan before this change still reaches it: next.go gateHanded i=0 -> gate -> problems -> onboardRoute.
4. Readers of `.Route` and `table[0]` (grep over factory/tools, `-v _test`): 14 hits. All were walked in the class line. The positive control is that the same grep matched the diff's own run.go:166.
5. Mechanical layer: the builder's DoD tails (gofmt, go-crap, errcheck, dead) reached this dispatch only as a summary and were not attached verbatim. This is a request to the Lead; I did not run them. Ratchets: the branch is not pushed, so there is no CI run to read.
6. No test was rewritten or deleted (the diff only adds to test files).

## Trail

- Read: c9.brief.md, t-10497LOQ.brief.md, `git diff f67866aa..9d010b95` (6 files, +76 -12), run.go:40-260, 266-540, 660-800; next.go:24-176, 295-316; save.go:15-200, 276-360; brief.go:60-260, 340-420; gates.go:295-440; onboard.go:118-135, 228-250, 279-305; state.go:465-478, 552-580; journal/journal.go:355-445; journal/commands.go:335-360; onboard_test.go:1-60; run_test.go:83-121, 162-182; free-stages.yaml rows; forge/owner-words.yaml W-653LOQ, W-654LOQ.
- `git status --porcelain` in the tree before probe 2 and after probe 3: empty.
- `go test ./tools/free/ -run 'Onboard|Next|Start|Ask'`: `ok factory/tools/free 8.403s`. The two new tests, run alone with -v: both PASS.
- Probe 1, run.go `i < from.idx || i == 0 && r.onboard ||` -> `i < from.idx ||`, TestOnboardingRunsOnlyTheExecutor: control PASS; mutant `run_test.go:1397: launches [free_plan free_plan], planner gate at 7, rows [start road running stage_start stage_session stage_start stage_session gate dead_end]`; `outcome: killed`.
- Probe 2, run.go `if r.onboard {` (readPlan) -> `if false {`, TestNextOnboardingHandsTheExecutorFirst: control PASS; mutant PASS; `outcome: survived`.
- Probe 3 (F1 witness), save.go `return nil` under `len(steps) == 0` -> `panic("witness: the path line has no steps")`, TestOnboardingRunsOnlyTheExecutor: control PASS; mutant `panic: witness: the path line has no steps` at `(*runner).pathLine({0x0, 0x0, 0x0})` <- `saveOnboard` <- `save` <- `saveOnce` <- `stages`; `outcome: killed`.
