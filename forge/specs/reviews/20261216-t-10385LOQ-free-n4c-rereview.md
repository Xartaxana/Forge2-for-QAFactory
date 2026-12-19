# Re-review t-10385LOQ -- N4c fix round 1 (base 6ae6ddaa, head de81385c)

Critic t-10385LOQ, 16.12.2026. Under re-review: `20261216-t-10385LOQ-free-n4c-review.md` (findings 1-7, rulings, Test audit).

## Verdict lines

- N4c fix round: blocker -- findings 1-7 are fixed. Two new test findings (A, B) block, each a 2-line fix (failure_class: capability).
- tests (Q5): blocker -- 2 of 3 probes killed. Probe 2 (`fresh` dropped) survived (B). The audit's merge of the `unknown` walk is claimed done but is not (A).
- one road: fit -- `agentRoad` (run.go) is now the one `subagents` -> road rule, read by `start` and `led`. `agentLed` is the one precondition of `next` and `said`. No exclusion stays.
- factory node: fit -- unchanged from the review. The fix commit names its invariants.
- VARIETY: fit -- an unknown road is still refused by `unknownRoad`, now inside `agentLed` and so for `said` too. Nothing defaults silently.
- DUPLICATION AND CONSISTENCY: fit -- `saidPages`, `saidHeader` and `pageText` are each the one copy. `Grep "Subagents("` over `factory/` gives launch.go:184 (the definition) and run.go:537, nothing else. `Grep "runner leads"` gives next.go:63 only. `Grep "feed_next|part_said_header"` gives feed.go and rows/walk.go:208 (the walker's data read, not a second composition).
- CODE QUALITY: fit -- `lead` is 38 lines (next.go:75-112), `gateHanded` 26, `saidPages` 37, all at 3 levels or fewer. A note, not a finding: `writeSaid` now reads assignments.yaml twice (once itself, once through `saidPages`).
- ratchets: none added or raised.
- class completeness: I walked the writers of a `stage_start` row: next.go::hand always sets `brief`, and run.go:590 (`call`) never does, so `brief` tells a handed row from a runner's launch. I walked the runner's switches to `led` (run.go:575, 577, 584, all inside `call`, so a switch can happen mid-feed, after `writeSaid` of page 1, at feed.go:22). I walked every caller of the three new feed.go helpers.

## Findings 1-7

1. fixed: next.go:89-97. `lead` takes the j > g branch to `gateHanded` only when `rs[j]["brief"]` is set. Otherwise it goes on from `afterGate(rs)` (run.go:262, shared with `takeover`'s j < g branch, run.go:246) and calls `fresh(k)`. Probe 1 killed. The test row is there. **Ruling on briefs/4: correct.** `hand` names a brief by the count of all `stage_start` rows + 1 (next.go:148). The runner wrote 2 such rows (plan, execute), the test appends a third (the runner's checker 1), so `next` writes the 4th. The review's "briefs/3" missed the appended row, and the bytes are still asserted equal to `expected`. Residual: B.
2. fixed: next.go:57-71 `agentLed`, called by `next` (next.go:32) and `said` (next.go:222-228). **Ruling: the test asserts the intended refusal.** next_test.go:242 requires `factory free wait --task <id>` in the error. Probe 3 (the check dropped from `said`) was killed with `free: no plan to say it against`, which is the builder's "different refusal text". So the text leg carries this row. Its "nothing written" leg is vacuous in this world: with no plan, `said` cannot write either way. That is not a finding, because the text leg kills the mutant.
3. fixed: feed.go:46 `pageText` is used by `feed` (feed.go:31, 34) and `handPage` (next.go:200). feed.go:64 `saidPages` is used by `writeSaid` (feed.go:134) and `needSaid` (next.go:209). feed.go:99 `saidHeader` is the one header render. Traced behaviour: `feed` keeps p (0-based index of the next page) -> `pageText(p+1)` -> `pages[p]`, n=p+1, the same as before. The resume branch passes no brief, so it gets the bare `feed_next` text, the same as before. `TestNextPagesAndSaid` (page-2 brief byte-equal to the runner's launch stdin) is green.
4. fixed: run.go:534 `agentRoad`, called by free.go:131 and run.go:545.
5. fixed: assignments.yaml `part_done_led`/`part_done_solo`, listed in amend-rows.txt, and `rows` green (TestPartRows).
6. fixed: testdata/stub/answer.json plus the row `{"answer","live","answer","done",2}` (next_test.go:189) with the done line asserted (next_test.go:210). Its load is carried by `count(rs, "done")`: a broken route filter would hand `free_execute` in turn 2 and never reach done. A note, not a finding: the `briefs/2-free_plan.md` stat clause is implied by that count, since `hand` ends a turn and so no brief and `done` share a turn.
7. fixed: stub_test.go TestMain no longer sets the profile; run_test.go:263 has `t.Setenv`. The suite is green, so no other test relied on it.

## Audit items

- `unknown` walk merged to start-only: **not fixed** -- finding A.
- `answer` row added: fixed (finding 6).
- TakesOver knowledge gap (`added` plus a `patched` KN id): not fixed, as the builder states. It was an audit gap, not a finding, so it does not block.

## New findings

A. **blocking -- next_test.go:85 (TestNextWalksTheRoute table) and 85-136: the `unknown` case still walks the whole route.** The builder's claim "unknown walk now start-only" does not reproduce: the fix diff leaves the walk untouched (`git diff 6ae6ddaa de81385c -- next_test.go` has no hunk there), and there is no `continue` after the road check (next_test.go:95-97). After `start`, `unknown` and `no` both hold road `solo`, and `next` reads only `lastRoad`, so the walk runs the same code twice (one world, about 0.4 s). This merge was the cost the review set against the `answer` row, and the owner asked that every test be needed. Fix: after the road/notice check, `if c.subagents == "unknown" { continue }`.

B. **blocking -- next_test.go:254-262 (TestNextTakesOverARunnersRequest): `fresh(k)` in lead's new branch is unguarded. Probe 2 survived.** It is load-bearing. Scenario: the runner's feed writes checker 1 page 1 (feed.go:22). The page-2 `call` reads a changed grant and writes road `led` (run.go:575). That leaves `stage_start{free_check,1}` with no brief and a page-1 block in `checks/1.said.md`. Without `fresh`, `next` hands checker 1's page-1 brief. A later `next` with no `said` then finds the stale block through `needSaid` and gates the dead launch's reply as the new one. The test plants no said block, so the mutant passes. Fix: before that `next`, write a page-1 block for checker 1 (`writeSaid` with the plan, as the feed does). After `next`, assert that `checks/1.said.md` holds none (`saidPages` empty) and that `checks/1.dead.said.md` exists.

## Spot-checks

- No Cyrillic in the diff or the commit message: 0 hits. Control: the same `grep -cP` with LC_ALL=C.UTF-8 on "Привет" -> 1. CR bytes in the diff: 0. Control: Latin lines -> 432.
- Size claim: `git diff --numstat` gives code (feed, free, next, run) +174 -104 and tests +25 -8 (answer.json and amend-rows.txt counted), against the claimed +153 -98 and +20 -8. The counting rule differs. The owner accepts the size.
- The commit message names its invariants (One action one way, One artifact one writer, Refusals and doors, Universality).

## Probes (forge/tools/mutate_once.py --root clone; the control is the full DoD run green at de81385c; `git status --porcelain` was empty before and after each probe)

1. next.go `if j > g && str(rs[j]["brief"]) == "" {` -> `if false && ...`, test TestNextTakesOverARunnersRequest: `outcome: killed` (next_test.go:260 "checker 1 page 1 has no reply yet").
2. next.go `err = r.fresh(grp(rs[j]))` -> `err = nil`, same test: `outcome: survived` (finding B).
3. next.go said `if err == nil {\n\t\terr = agentLed(rs, rec.ID)` -> `if false {...`, same test: `outcome: killed` (next_test.go:243 "no plan to say it against").

## Trail

Read: the review under re-review, whole; `git diff 6ae6ddaa de81385c` for every file; next.go 70-230, run.go 238-300 and 560-600, feed.go 14-145; next_test.go 66-140 and 186-262; the fix commit message.
Greps: `"stage_start"` (writers: next.go:152, run.go:590), `"brief"`, `r.led(`, `Subagents(`, `runner leads|lastRoad(`, `feed_next|part_said_header|agent_done`.
DoD run in the clone (HEAD de81385c, tree clean, before the probes):
```
ok  	factory/tools/free	23.433s
ok  	factory/tools/collect	0.163s
ok  	factory/tools/rows	0.646s
ok  	factory/cmd/factory	0.690s
```
