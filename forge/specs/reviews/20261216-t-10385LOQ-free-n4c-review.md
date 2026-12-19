# Review t-10385LOQ -- N4c `next` and `said` (base b2a4d221, head 6ae6ddaa)

Critic t-10385LOQ, 16.12.2026. Spec: part B N4c, part C's N4c delta and 13.1, 13.6, M1, M6, C-7; seams P-NS4 and `droppedKnowledge`.

## Verdict lines

- N4c diff: blocker -- findings 1-6 block (failure_class: capability); 7 does not.
- tests (Q5): fit_with_fixes -- 3 of 3 probes killed; one spec row missing (6), one walk is a duplicate (Test audit).
- one road: fit -- `subagents` is a profile data row read by its key; any other word (no profile, an unknown word) -> `solo` with `part_solo_unknown`. No exclusion stays. A second copy of that rule exists (finding 4).
- factory node (`project differs:` / `free agent:`): fit -- both are in the commit (S8P axis 8 and `subagents`, S8F plus the node line).
- VARIETY: fit -- an unknown road is refused by `unknownRoad` with its door. An unknown `subagents` word goes the safe way, said plainly. Nothing stops silently.
- DUPLICATION AND CONSISTENCY: blocker -- findings 3, 4, 5.
- CODE QUALITY: fit_with_fixes -- `lead` 49 lines, 3 levels (next.go 66-114); `gate` 58 lines; nothing over the 60-line or 3-level caps. The findings are 1 and 3.
- ratchets: none added or raised. CI was not read: `w/t-10385LOQ` is not on origin (`git ls-remote origin` lists 36 `w/` heads, none of them this one).
- class completeness: the surfaces walked were the readers of `stage_start` (next.go:67, run.go:244, 285, 605), the writers of `said.md` (feed.go::writeSaid; next.go::said; retireSaid) and the readers of the last road row (next, said, start, runner.led).

## Findings

1. **blocker -- next.go::lead (66-108): a stage the runner had in flight is gated, not taken over.** Part C N4c says `next` takes over "through the same function `run` goes on with: the last gate row and the row after it on the route". Instead, `lead` gates whatever the last `stage_start` after the last gate row names, and it never asks who wrote that row. Traced failure: a runner's checker 1 dies once (rows `stage_start{free_check,1}`, `dead`). `fresh` empties `checks/1.said.md`. The relaunch's `call` reads a changed grant, and `led` writes road `led` before any new `stage_start` (run.go:559-565). `next` then takes the j > g branch and calls `needSaid(1,1)`. It refuses with "checker 1 page 1 has no reply yet; give it: factory free said ...", which is a door to a reply no checker ever gave. For a non-checker such as `free_execute`, the dead launch's partial files get gated as the stage's work. Fix: take the j > g branch only when `rs[j]["brief"]` is set (a row `next` handed). Otherwise go on from the row after the last gate row, the way `takeover`'s j < g branch does: factor that branch out as `afterGate(rs)` and call it from both, and add `fresh(k)` for a checker. Test row in `TestNextTakesOverARunnersRequest`: after `runStages`, append with the runner's claim `stage_start{free_check,1}` and `dead{free_check,1}`. `next` should then write `briefs/3-free_check.md`, the same bytes as now. Today it refuses.
2. **blocker -- next.go::said (199-231): not refused on road `launched` (the builder's snag, confirmed).** The writeSaid comment (feed.go:49-52) and N4b's edges allow one writer per file: "the runner's feed, or the person's session through `said`". `said --checker` on a launched request writes while the runner's feed writes, and a lost block leaves FINAL without a checker's reply, silently. Fix: `said` reads the rows and takes the same precondition as `next`: road `led`/`solo` and last state none, `running` or `resumed`. On `launched` it is refused naming `factory free wait --task <id>`, with nothing written. Put that precondition in one function (`agentLed(rs, id) error`) called by `next` (next.go:32-41) and `said`. Test row: in `TestNextTakesOverARunnersRequest`, before the switch, `said` should be refused naming `wait`, with no `checks/1.said.md`. NQ's `said --question` (C-3, runner claim) is a separate verb form and stays NQ's.
3. **blocker -- next.go::needSaid (189-196) and ::handPage (170-186): a second reader and a copy (RULES One action, one way).** `needSaid` looks for a page block by its rendered header, as writeSaid's inline block finder does (feed.go:83-104). `handPage` repeats feed.go:36-41 (the `feed_next` slot map, then `brief+"\n\n"+said+"\n"+next`). The builder disclosed the second one. Today they agree (the page-2 brief is byte-equal, checked in `TestNextPagesAndSaid`), but a change on one side breaks the other. Fix in feed.go: `saidPages(s, rec, table, plan, n) (map[string]string, error)` as the one block reader, used by writeSaid and needSaid, and `pageText(st, k, brief, p)` used by `feed` and `handPage`. **The fix round takes `factory/tools/free/feed.go` into owns.** That is additive on part C's `feed.go N4a -> N4b -> NQ` line, since N4c comes before NQ.
4. **blocker -- free.go::start (131-134): `subagents` -> road is computed a second time.** The rule "`yes` -> `led`, else `solo`" already lives in run.go::led (529-533, base). Fix: one function, `agentRoad(s) (road, word string)`, in run.go, called by `start` and `led`.
5. **blocker -- assignments.yaml `agent_done_led`/`agent_done_solo`: these kinds sidestep the id-list check.** Part C R1's edge: "the text the mock lacks is exactly the listed rows" (`amend-rows.txt`, read by `rows/brief_test.go::TestPartRows`, which tests only `part_` kinds). These two rows are text the mock lacks, and the builder named them outside `part_` precisely so they would not be listed. Fix: rename them `part_done_led`/`part_done_solo` (next.go:60 builds `"part_done_"+r.road`) and add both ids to `factory/tools/rows/testdata/briefs/amend-rows.txt`. **The fix round takes that file into owns.** It sits on part C's R1 -> NP line, and NP has already landed, so the append is additive.
6. **blocker -- tests: the spec row "`answer` route -> done after T1" is not written.** The reason given, "no stub script", does not hold: `free/testdata/stub/` is in owns. This row is the only one where `next` reaches `done` with no stage handed after T1 (the route filter in `stages`, savers on `answer`, the done line). Fix: add a stub script `answer.json` (the happy plan with `route: answer` plus `answer.md`). Add a row `{"answer","live","answer","done",2}` to the `TestNextReturnsOnceThenDeadEndsDebtsAndDrops` table, asserting the `led` done line and that no `briefs/2-*`. Its cost is paid by cutting the duplicate `unknown` walk (Test audit).
7. **non-blocking -- stub_test.go::TestMain (31-33): a global `FACTORY_HOST_PROFILE=claude-code`.** It is hidden state for every test in the package: a later test of the no-profile path (Subagents -> `unknown`) would quietly run on claude-code. The one reader is `run_test.go::TestStartRefusalsLedAndStubSteps`. The other `fixture(t,"")` tests do not call `start`; I grepped this, not run it (`estimate, not verified`). Fix: `t.Setenv("FACTORY_HOST_PROFILE", "claude-code")` at the top of that test, and drop the TestMain line. **The fix round takes `run_test.go` into owns.** One line, done in the same round as 3.

## Rulings on the deviations and the snag

- TestMain profile: accepted only as a stopgap, to be moved (finding 7). Yes: take `run_test.go` into owns.
- `handPage` repeats feed.go: not accepted; it is fixed in feed.go (finding 3). Yes: take `feed.go` into owns.
- Snag, `said` on `launched`: a real defect, fixed in N4c's own file (finding 2).
- `agent_done_*` instead of `part_`: not accepted (finding 5). Take `rows/testdata/briefs/amend-rows.txt` into owns.
- Size 304 vs 160: accepted as the owner ruled. Findings 3 and 4 shrink it a little.

## Test audit (each function and row group: the spec row it guards -> keep / merge / drop)

- `TestNextWalksTheRoute`. Case `led` (B: brief byte-equal per row, `part_next_led` relative path, no launch, done line `led`; P-NS4 doubted/saved points): keep. Case `no` (B: `part_solo` + `part_solo_no`, `solo` walk, `part_next_solo`, `solo` done line only): keep. Case `unknown`: its only own behaviour is the `start` notice (`part_solo_unknown`); the walk after it runs byte-for-byte the same code as `no`. **Merge**: assert road and notice after `begin`, then `continue`. That saves one world and about 0.4 s and pays for finding 6. Group "a checker with no reply refused, no row" (C(a), lead's `needSaid`): keep. Group "the last stage with a reply missing" (B: last stage refused naming it): keep, since probe 1 killed on it. Residual weakness: it moves the whole said file aside, while the row says "page 2". A `handOut` loop that checked only page 1 would pass (`estimate, not probed`, cap of 3). Not a finding.
- `TestNextPagesAndSaid`. Pages one per `next` + page-2 brief equal to the runner's launch stdin (A 2 feed_next): keep; its oracle is independent (the runner's launch log). `said` empty / over 1 MiB / at the cap (B edges): keep, as junction rows. `said` blocks equal to the runner's feed (B, one form): keep.
- `TestNextReturnsOnceThenDeadEndsDebtsAndDrops`. `dead end` (B: T1 twice -> `part_dead_end` "planning"; resume retry -> the planner's brief again; 13.8 `part_why_retry`): keep (probes 2 and 3 killed here). `comparison` (B): keep. `debt` (B: T2 twice -> debt): keep. `dropped` (part C [KN-999] twice -> `knowledge_dropped`, no dead end): keep. Add `answer` (finding 6).
- `TestNextTakesOverARunnersRequest`. Launched -> refused naming `wait`, no row (B edge): keep. Grant withdrawn after T2 -> `next` hands `free_check`'s brief, never launches (part C C-7 row): keep. Gap: `happy` has no `knowledge` ids, so "with the plan's chosen rows" is not exercised. Cheap to close: `added` plus a `patched` KN id, as the `dropped` case does. Add the rows from findings 1 and 2 here.
- Helper `expected` (next_test.go:31-51) renders through the same `Slots`/`RenderBrief` that `r.brief` calls. It is a weak oracle (it guards `hand`'s write, not the rendering), acceptable because `TestNextPagesAndSaid` holds the independent one. Keep.
- Spec rows, part B N4c: all present except `answer` (finding 6). Part C N4c: both present. "launched-road tests stay green": the suite is green.
- File: 3 parameterised tables and about 10 world builds over Q5's one-table form. 3.7 s for the file is under the 10 s budget. After the merge above, every remaining world is a distinct row, so the extra tables are not cut further.

## RULES pass (factory/RULES.md, by heading)

Minimal code: fit. Refusals and doors: fit (each refusal of `next`/`said` names a usable command; `said` and `resume`, the doors, are opened by tests), apart from finding 1's door to a reply that does not exist. Text shown to a person: n/a, no question added. Contracts: fit. Identity and evidence: no new state. Delivery and reporting: the done line states the pass as not independent, fit. Measurement: n/a. Writing factory code: fit, no CR bytes. Universality: fit. One action, one way: findings 2, 3, 4, 5. Continuity: `said`'s stdin read states empty and over-cap with tests; a read error is returned. Changing the factory: the commit names its invariants in words. Its "one writer per file" claim is false until finding 2 is fixed.

## Seam and class notes

- `droppedKnowledge` (gates.go): it is equivalent to the removed `knowledgeLeft` (same `indexEmpty` short cut, the same sentence per id, "field" on a bad form), and `checkKnowledge` keeps its signature. Done.
- P-NS4: `next` reaches the savers only through `r.stages` (`doubtOnce` after T1, `save` + `saved` before `done`); the walk asserts the order and a single `saved`. Done.
- state.go::refusal: an additive refactor. The default text changed from "cannot be run" to "cannot be continued here". `Grep "cannot be run"` over the clone's `factory/` and the part B/C specs: 0 hits (control: "cannot be continued here" -> state.go:266).
- No second driver: `next` uses `stages`, `stage`, `gate`, `takeover`, `afterDeadEnd`, `deadEnd`, `brief`. `lead` is a small entry switch next to `entry`, and finding 1 brings its j > g branch back to `takeover`'s rule.

## Spot-checks

- Builder claims checked: road `led`/`solo` with its why and notice (free.go:131-140; walk test); launched refused, nothing written (next.go:34-35; test lines 233-238); never launches (`r.agent` short cut before `call`, run.go:353; walk asserts no launch log); one return (`returned` flag, run.go:474; probe 2); retry why (probe 3); 1 MiB cap is `maxRecord = 1 << 20` (gates.go:24), with `> maxRecord` refused and `== maxRecord` accepted (tested). The claimed "4 test functions, one drive per spec row" is false for `unknown`, which is a duplicate drive.
- Cyrillic in the diff and commit message: 0 (control: Latin found). CRLF in the diff: 0.

## Probes (forge/tools/mutate_once.py --root clone; control: the full DoD green in the same tree, `git status --porcelain` empty before and after)

1. next.go handOut `if st.ID == ...` -> `if false && ...`, test TestNextWalksTheRoute: `outcome: killed` (next_test.go:106 "the last stage with a reply missing: <nil>").
2. run.go gate `(r.agent && !r.returned || ` -> `(r.agent || `, test TestNextReturnsOnceThenDeadEndsDebtsAndDrops: `outcome: killed` (next_test.go:215, no dead end reached).
3. next.go lead `r.once = "part_why_retry"` -> `r.once = ""`, same test: `outcome: killed` (next_test.go:222, why was `part_why_form`'s).

## Trail

Read: part B N4c, N4a, N4b, Common, revisions r2-r4; part C r2 C-7, 13.6, the R1 and N4a deltas, the N4c delta, section 4 order; factory/RULES.md whole; the diff whole; run.go 120-648, feed.go 15-128, state.go 330-369, rows/brief_test.go 72-100, stub_test.go 140-205, run_test.go 262-285; host_adapter/launch.go::Subagents; data/free-stages.yaml; journal rows 286-290 (builder owns).
DoD run in the clone (after the probes, HEAD 6ae6ddaa, tree clean):
```
ok  	factory/tools/free	23.188s
ok  	factory/tools/collect	0.164s
ok  	factory/tools/rows	0.626s
ok  	factory/cmd/factory	0.638s
```
N4c tests -v: TestNextWalksTheRoute 1.32s, TestNextPagesAndSaid 0.81s, TestNextReturnsOnceThenDeadEndsDebtsAndDrops 1.20s, TestNextTakesOverARunnersRequest 0.37s.
