# Re-review t-10726LOQ of t-10721LOQ fix round 1: gate returns kept (W-675LOQ, L-549LOQ)

Diff `87047999..f5055967` in /home/user/wt/t-10721LOQ (3 files, +69 -13). Earlier verdict: forge/specs/reviews/20261220-t-10721LOQ-gate-return-review.md (F1-F4). `git status --porcelain` printed nothing before and after the probes. run.go's sha256 matches HEAD after the probes: bca247e9...5fdb8.

## Verdict lines

- diff t-10721LOQ fix round 1: blocker -- F5: the guard's reset branch (`case "stage_start": return false`) decides whether a genuine second return is kept. That case is reachable in an existing world (probe 3), and a mutant that drops the reset survived (probe 2). failure_class: spec -- my round-1 F1 fix text asked only for the re-entry row, though it named this branch in the same paragraph
- F1 (second row and file on agent re-entry): fit -- `returnKept` before both writes. The re-entry row cuts the rows back to the gate_return row and runs one more turn. It ends with 1 row and 1 file. By trace, the cut leaves `stage_start(brief, no returned)`, then `gate_return`, with no gate row (the gate row comes after giveBack). `lead` then takes gateHanded, then gate, then giveBack, so the row reaches the guard. The builder's forced-on probe matches this trace (not re-run: probe cap)
- F2 (collect failure never stops the request): fit -- TestGateReturnCollectFailureKeepsRequest: a plain file at `collect/return`, `drive` fails the test on any error, one `gate_return` row, one `save_note{what: gate_return}`, and a debt row as the second gate pass going on. The world is a new `host` world, not one shared with TestGateReturnIsKept. That is justified: both of TestGateReturnIsKept's worlds assert one file, and this row asserts none (0.41 s)
- F3 (copied mask step): fit -- `clean(s, v)` is the one mask, redact and check step (collect.go clean). Doubt's output is unchanged: on success the same value is assigned, and on error `"", err` comes back either way (before, `*v` was assigned and then discarded). `go test ./tools/collect/` green
- F4 (test worlds, problem text): fit -- the F1 row rides the agent world. `kept` now requires one problem ending ``work.json` is missing``. That text comes from gateWork's `readObject(root, record, "work.json")` problem, the nowork gate's own line. The dropped 3-turn `agent` check is still covered: 2 rows there would survive the cut and fail `count == 1`
- edge one row and one file per return, both roads: blocker -- F5
- edge Doubt's output unchanged: fit (F3)
- edge a collect failure never stops the request: fit (F2)
- tests: blocker -- probe 1 is an equivalent survivor (why below); probe 2 survived on reachable new behaviour (F5); no duplicate row; budget: +0.41 s for one world
- DUPLICATION AND CONSISTENCY: fit -- none found. Grepped the same shape `for i := len(r..) - 1; i >= 0` over factory/tools: deaths (run.go), afterDeadEnd (run.go) and lastKind (state.go) each have their own predicate. No existing helper takes the last row of a stage and group among kinds. The positive control is lastKind's own hit. `emailRe` mask: one use site now (clean)
- CODE QUALITY: fit -- returnKept is 16 lines with nesting 2. giveBack's new block reaches nesting 3 (if, if, if), at the bound and not over it. The comment (run.go giveBack, "Once per send, as doubtOnce") now matches the code
- one road: fit -- both roads still pass through giveBack, the one site; collect.Return is the one writer; the guard reads only rows
- factory node: fit -- the commit carries `project differs: n/a`, `free agent: no`, `harness: none named`; the guard reads no harness or profile name
- VARIETY: fit -- no variety axis read. A collect failure becomes a row, never a block
- architecture: fit -- `AR-27: n/a` named. No producer is removed, and the readers are still the later collect skill and dashboard
- hygiene: fit -- 0 CR in all 3 files; 0 Cyrillic in the diff and the commit text (python scan, control "Проба" 5/5)
- Doubt sibling (DoD question): not owed in this round. The untested branch (`save.go` doubt, `r.note("doubt", ...)`) predates this node; it is not new behaviour of the diff, and save.go is outside the node's files. It leaves by the Fix-the-class exit as a proposed node. Proposed node: "row: Doubt's collect refusal is a save_note and the request goes on", one row in a doubt world (TestGateReturnDeathAndDoubt's doubt world shape: host "happy", a plain file at `collect/doubt`), executor a builder of factory/tools/free. The Lead's tool assigns the id, and the Lead opens the node. It needs its own world, because the existing doubt worlds assert one file
- class completeness: walked the guard's three branches (stage_start reset, gate_return skip, none) against every giveBack road: resume, agent, the agent re-entry, the fresh relaunch after a dead return (`pass` resets `r.returned`), and the retry after a dead end. Also the neighbour backward scans in run.go and the sibling Doubt note
- probe: 3 runs through `forge/tools/mutate_once.py --root /home/user/wt/t-10721LOQ`, each with a green control -- survived (equivalent), survived (F5), killed (a reachability probe for F5)

## Findings

**F5 (blocking, run.go returnKept `case "stage_start"`; test run_test.go TestGateReturnDeathAndDoubt).** `pass` sets `r.returned = false` on each fresh launch. So in the world "one return death" (bad(1): plan, a return that dies, a fresh relaunch, its return, 4 launches), giveBack runs twice for free_plan, and the second return is a genuine one over a new run. Probe 3 proves it is reached: the test panicked at the probe's "a second return passes a fresh stage_start" after 0.06 s, in the first world. Correct code writes 2 `gate_return` rows and 2 files there (`create` numbers names inside one second). Probe 2 removes the reset, so the scan walks past the fresh stage_start to the first return. That drops the second return's row and file, and the reason the owner wants counted, and it survived. Fix: in the "one return death" case add `count(rs, "gate_return") != 2` and 2 `collect/return/*.json` files to its condition. Expected value source: W-675LOQ (each return kept), 4 launches = 2 stage launches + 2 returns (that case's own `len(launches) != 4`). No new world.

## Seam and class notes

- Probe 1 (the group filter dropped) survived. It is an equivalent mutant on reachable rows: a stage's groups run in sequence (stageGroups), and a `(stage, k)` gate always follows its own `stage_start`. The last stage_start or gate_return of the stage is therefore always group k's. The stage filter is equivalent in the same way. Both are defensive, matching `deaths`. No finding.
- The `granted` switch to led after the row (round-1 seam note) still stands as a spec property; the guard lets the agent's fresh relaunch return through, as intended.

## Spot-checks

- Builder: "returnKept skips both writes when a gate_return stands after the last stage_start of that stage and group". I read run.go returnKept; it holds.
- Builder: "F2 reuses the host nowork world". This is a new `host(t, "nowork")` world of the same kind, not a shared one. It is justified (see F2 line).
- Builder: "Doubt's output is unchanged". Holds by reading and by the collect tests.
- Builder: "one sibling left unwidened". Confirmed, with no row: grep `collect", "doubt"` gives 3 test hits (run_test.go x2, save_test.go), all asserting files, none a refusal.

## Trail

- Read: the round-1 verdict; the diff and commit text; run.go giveBack, returnKept, gate, stage, pass, deaths, afterDeadEnd, owed, doubtOnce; next.go hand; save.go doubt; collect.go clean, Return, create; gates.go gateWork; run_test.go TestGateReturnIsKept, TestGateReturnCollectFailureKeepsRequest, TestGateReturnDeathAndDoubt, drive; next_test.go TestNextReturnsOnceThenDeadEndsDebtsAndDrops.
- Control (the dispatch command): `ok factory/tools/collect 0.099s`; free with `-run 'Gate|Return|Collect'`: 15 PASS including `TestGateReturnIsKept (0.79s)` and `TestGateReturnCollectFailureKeepsRequest (0.41s)`, `ok factory/tools/free 10.455s`; `errcheck: 0 findings`.
- Probe 1: `--old 'if row["stage"] != stage || num(row, "group") != k {' --new 'if row["stage"] != stage {' --package tools/free --test TestGateReturnIsKept` -> control PASS 0.78s, mutant PASS 0.78s, `outcome: survived`.
- Probe 2: `--old 'case "stage_start":' --new 'case "stage_start_never":' --test TestGateReturnDeathAndDoubt` -> control PASS 0.71s, mutant PASS 0.64s, `outcome: survived`.
- Probe 3: `--old 'case "stage_start":' --new` the same case plus `if lastKind(rs[:i], "gate_return") >= 0 { panic("probe: a second return of the stage passes a fresh stage_start") }`, `--test TestGateReturnDeathAndDoubt` -> control PASS 0.68s; mutant `--- FAIL (0.06s)`, `panic: probe: a second return of the stage passes a fresh stage_start`; `outcome: killed`. Not an import or collection failure.
- After the probes: `git status --porcelain` empty; `sha256sum run.go` = `git show HEAD:factory/tools/free/run.go | sha256sum` = bca247e9114d26b81104bdbd030d7480fd777a0620bd55b208e0c2214da5fdb8.
