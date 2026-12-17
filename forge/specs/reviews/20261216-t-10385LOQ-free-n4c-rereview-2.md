# Re-review 2 t-10385LOQ -- N4c fix round 2 (base de81385c, head 0ab29534)

Critic t-10385LOQ, 17.12.2026. Under re-review: `20261216-t-10385LOQ-free-n4c-rereview.md` (findings A, B). The fix diff is next_test.go only, +12 -1.

## Verdict lines

- N4c fix round 2: fit -- A and B are fixed. No new finding.
- A: fixed: next_test.go:98-100. `if c.subagents == "unknown" { continue }` comes after the road/notice check (next_test.go:95-97). `unknown` keeps its own behaviour row: road `solo` and the `part_solo_unknown` notice at `start`. It no longer runs the route walk twice. The comment's premise holds: `next` reads the road through `lastRoad` (next.go:39, 60), and `Grep -i subagents` gives next.go 0 and feed.go 0 (control: run.go 2).
- B: fixed: next_test.go:262-264 plant the dead launch's page-1 reply through the real `said` door (`reply`, next_test.go:73) after the dead rows and before `next`. next_test.go:271-275 assert that `checks/1.said.md` no longer holds it and that `checks/1.dead.said.md` does. That is the behaviour of `fresh` -> `retireSaid` (run.go:279, feed.go:148). Probe 2 rerun: killed at next_test.go:274.
- tests (Q5): fit -- the owner asked whether every test is needed. A removes the one redundant walk. B adds no row, only a plant and an assertion inside the existing takeover row. It does not duplicate run_test.go:764: that row covers the runner's own restart through `fresh`, and B covers `lead`'s branch in `next`. No second world is built, and there is no new file.
- one road: fit -- unchanged; this is a test-only diff.
- factory node: fit -- unchanged; this is a test-only diff, and the commit names its invariants (Refusals and doors, One artifact one writer).
- VARIETY: fit -- unchanged. `unknown` is still checked at `start`, where the road is decided.
- DUPLICATION AND CONSISTENCY: none found: the diff adds no helper. It reuses `reply`/`say`/`appendRow`.
- CODE QUALITY: none found: +12 -1. The nesting does not grow, and both assertions are read.
- ratchets: none added or raised.
- class completeness: I walked both tests' rows that the fix touched. For A, the `no` case still walks the `solo` road, so the `solo` walk is still covered. For B, the live and dead said files are both asserted.

## Spot-checks

- Cyrillic in the diff plus the commit message: 0 with LC_ALL=C.UTF-8 (control: "Привет" -> 1). CR bytes: 0 in the diff, and 0 in next_test.go at both base and head, so the line endings are kept.
- The diff stat is 1 file, +12 -1, as claimed.

## Probes (forge/tools/mutate_once.py --root clone; `git status --porcelain` was empty before and after)

2. next.go `err = r.fresh(grp(rs[j]))` -> `err = nil`, test TestNextTakesOverARunnersRequest. The control was green (PASS 0.37s), then:
```
    next_test.go:274: the dead reply was not set aside: live "### Checker 1 after page levels\n\nthe dead launch's reply\n", dead ""
--- FAIL: TestNextTakesOverARunnersRequest (0.36s)
outcome: killed
```

## Trail

Read: the re-review whole; `git diff de81385c 0ab29534`; next_test.go 60-140 and 215-276; run.go 275-300; the commit message of 0ab29534.
Greps: `fresh(` (next.go:92), `dead.said` (feed.go:148,156; run_test.go:764-775), `-i subagents` in next.go, feed.go, run.go.
DoD run in the clone (HEAD 0ab29534, tree clean, before the probe):
```
ok  	factory/tools/free	22.062s
ok  	factory/tools/collect	0.120s
ok  	factory/tools/rows	0.501s
ok  	factory/cmd/factory	0.555s
```
