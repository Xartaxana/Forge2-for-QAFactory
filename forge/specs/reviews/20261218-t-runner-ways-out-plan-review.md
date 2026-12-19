# Plan review: the free runner's ways out (L-498LOQ, L-492LOQ)

Critic t-10437LOQ, 18.12.2026. Subject: forge/specs/20261218-runner-ways-out-spec.md with section 9 (Lead rulings), at 1639e152. Brief: forge/specs/20261218-runner-ways-out-brief.md.

verdict: blocker (unfit in the dispatch's words) -- 2 blocking findings (F1, F2), each a bounded spec edit; failure_class: recon. The core design holds: `holds`, the end rule, `overGate`/`left`/`split`, 1b, and stop through `resume`.

## Verdict lines

- check 1, edges: fit_with_fixes -- T1-T4 takeover, claim loss per kind, the stop race, double stop and the waiting stop are decided correctly; the takeover after a claim that carries a choice is not decided (F3); the stop's end is weaker than claimed (F1, F2)
- check 2, siblings walk: fit -- 24 `appendRow`, 6 `claim` and 2 `writeRow` calls match section 5 row for row; store writes before a claimed row are named but left open (F2)
- check 3, invariants and tests: fit_with_fixes -- rows 1, 3, 4, 5 and 12 are red on the base (traced); test budget and rows: F5, F6
- check 4, minimal code / way out / estimate: blocker -- F1 (the `free agent:` answer) and F2; the estimate of about 65 production lines is plausible (+about 15 with F1-F3)
- check 5, Q1 ruling: fit_with_fixes -- consistent with W-627LOQ; the clause needs the safety wording of item 4 (F7)
- one road: fit -- one stop (`resume`) on the launched, led and solo roads; one leftovers step (`left`) for `gate` and `overGate`; F1's alternative keeps one kill road for the cap and the stop
- factory node (`project differs:` / `free agent:`): blocker -- F1
- VARIETY: fit -- no variety axis is read; an unreadable `problems` field takes the declared default "run again" (D4), never a pass
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F4 (a second builder of the "has ended" refusal); grepped `has ended`, `func refusal`, `lastKind(.*"running")`
- CODE QUALITY: fit -- no planned function is near 60 lines or 3 nesting levels
- class completeness: the takeover's inputs were walked (gate row, stage in flight, the dead runner's claim row: F3), and so was every writer that writes outside stages.jsonl before its claimed row (F2)
- probe: none -- plan gate, no diff

## Findings

**F1 (blocking; design fork D2, the decision is the Lead's).** After `stop`, the launched stage keeps acting for up to its `wall_s`, which is 2400 s for every free stage (factory/data/launches.yaml). It can go on editing the project and running commands on the stand after she said stop. Section 1.4 says a free agent "stops when she says stop" and that "this node removes both gaps", but it removes only the row gap. Under RULES Universality, "would the factory do this worse than a free agent -- a yes is not accepted". D2 rests on the premise that "a kill is per-OS machinery, no PID is recorded", and the code contradicts it: `host_adapter/launch.go::Call` already kills the child at the cap through `stop(cmd.Process, out)`, and with `holds`, `run.go::beats` sees `ErrClaimLost` within one Heartbeat (30 s). Alternative: Call takes a done channel that the runner closes when `beats` sees `ErrClaimLost`, and the cap's own `stop` ends the launch. That is one kill road for the cap and the stop. It has 2 production callers (run.go::call, adapter.go hello). The cost is about 10 lines and one test row, and owns widen by launch.go (the brief puts the host adapter out of scope, so the Lead lifts that line). Otherwise, an owner's word that accepts up to 2400 s is quoted with its carrier, and 1.4 and the why say so.

**F2 (blocking).** The why text ("nothing after it is gated or written") and the S5 bullet («дальше ничего не пишется») claim more than the code does. Scenario: the stop lands after the last gate row. `saveOnce` reads the rows with no claim check, then `r.save` -> `writeFact` -> `knowledge.Add` writes a KN row into the project store (save.go::writeFact). Only after that does `appendRow(knowledge_written)` return `ErrClaimLost`. The result is a knowledge row written by a stopped request that no row names, so the end print does not list it. `pathLine` (`collect.Path`, `journal.PathEnd`) and `doubtOnce` -> `collect.Doubt` write the same way. Section 5 rows 10 and 23 name this as `similar` but decide nothing. Fix: `saveOnce` and `doubtOnce` already read the rows. Each returns `ErrClaimLost` when `r.claim != "" && !holds(rs, r.claim)`, and returns the end refusal for claim "" on an ended request (2-4 lines). The spec names the remaining window (a stop between that check and the store write) in 1.6, and test 3 or a new row asserts no knowledge or collect write after the stop.

**F3 (fix in this round, or the Lead moves it out with an id).** The takeover ignores the dead runner's claim `choice`, which is a sibling of L-498 in the same function. answerAt copies `choice` into the `running` row it claims (free.go::answerAt `fields`).
- (a) T1 dead end, `retry`, and runner b dies before its `stage_start` (newRunner, granted, or a crash). `run` takes over, `overGate` re-handles the old gate, and the result is a second `dead_end` with `part_why_form`: her retry is lost and the why hides it.
- (b) The retry's own T1 gate fails and the runner dies before `dead_end`. The takeover's dead end says `part_why_form`, not `part_why_retry` (13.8, M8).
- (c) `without` at checker k, or `retry` at a T2 that died twice, and the runner dies before its launch. Then `j > g`, so a `dead` row is written for a launch never made, followed by `part_why_lost`. This is not new.
- 1b's `leadOn` likewise sets no `once` for a launched-road retry.

Fix: in `run.go::entry`, when the previous `running` row carries `choice` and no `stage_start` follows it, go through `afterDeadEnd(rs, de, rs[prev])`. When the choice is `retry` and the gate follows it, set `r.once`. That is about 5 lines plus a test row, and the edge table names the edge either way.

**F4 (fix).** The plan adds a second builder of the "has ended" refusal ("has ended (%s); see factory free status", in appendRow and in resume) next to `state.go::refusal`, which `run`, `next` and `agentLed` already use for done and stopped with the start door. RULES One action: "a refusal's lines are built once." Fix: both sites call `refusal(word, id)`. The TestResumeRetryAndRefusals row "resume on done" (run_test.go), which pins `factory free status --task`, is re-pointed to "has ended (done)". Tests 6 and 7 assert refusal's text.

**F5 (fix).** The test budget contradicts itself. Section 2 says the builder writes rows "until the test lines reach the code lines" (about 65), but section 3 says "Tests: about 130". At 65 lines rows 8-12 fall out. Row 11 is the door test that RULES Refusals and doors requires ("a test opens every door"), and row 12 is 1b's only row. Fix: state 130, or reorder as 1, 2, 3, 4+5, 6, 11, 12, 7, 9, 8, 10.

**F6 (fix).** Row 10 tests internals (`split`, `left`), and an internal boundary gets no test. The T1 knowledge-only takeover edge rests on that row alone. Fix: a door row through `runStages`: a T1 gate row with 2 knowledge-only problems and 1 `knowledge_dropped` written gives exactly 2 rows, then `free_execute` starts. "More debts than problems" becomes a variant of row 2(b). `overGate` also has no agent-road row, while RULES Universality says "a shared safety mechanism is shown working on the free request's agent-led road". Add row 1's cut on `bare(t, ...)` (road led) through `next`: want `dead_end` and no `free_execute` brief.

**F7 (fix, Q1 text).** The clause makes the go-between end the request on her free words, and `stopped` cannot be undone. Item 4 next to it says "never choose for her". Wording: "if she asks to stop the request, run `<factory> free resume --task <id> --choice stop` and show her what it prints; if her words may not mean stop, ask her in one line whether to stop it, and wait". That is consistent with W-627LOQ («человек уже не пишет команд а просто общается»): she talks and the go-between runs the command. The golden route exists (cmd/factory/project_test.go, UPDATE_GOLDEN), and D-71LOQ's allow row names the same golden, so regenerating it changes no allow row.

**F8 (fix, readers).** Section 4 misses two readers. cmd/factory/verbs_test.go::commandVerbProblems reads `command_text`; it stays true because `free resume` is shipped and `stop` is in Usage. cmd/factory/free_launch_test.go TestLaunchedStageReachesOnlyItsOwnAsk runs `resume --choice stop` on a request with no state row and expects a refusal. It stays true because cmd/factory/project.go::openStore refuses launch fields before `resume` runs. Base line: 9133a519 is not origin/main (origin/main is 6037c68a, an old line). The trunk origin/claude/happy-mccarthy-po17om (423f2068) contains it and HEAD. factory/tools/free and craft-pages.yaml are unchanged from 9133a519 to HEAD. project_test.go changed (L-494LOQ), and the golden route still stands.

## Seam and class notes

- N1 starts after L-501LOQ, which is still open in forge/worklist.yaml.
- F1's alternative touches host_adapter, whose other caller (adapter.go hello) passes no channel.
- Fixture churn is checked: run_test.go:255 claims through `claim`/`writeRow`, so the end rule does not touch it. ask_test.go `appendRow(done)` has no row after it, so no widening.

## Spot-checks (claim -> carrier)

- Item 1, step 3: `strs([1])` returns ok=false and `strs("x")` returns nil, false, so both count as unread. `null` counts as read with no leftovers. A passing gate row is `null` because `slices.Clone(nil)` is nil (gates.go::strs, run.go::texts). Confirmed.
- T1-T4: FACTORY.md «Один возврат на ворота» names only the plan gate as a dead end, so C1 holds. With the count skip, `left` writes the missing debts once. `afterGate` then gives `pos{i,k+1}` or `pos{i+1,0}`. Traced correct, including T4 (past the table -> savers -> `done`).
- Claim loss per kind after `running`: the runner's own `dead_end`, `waiting` and `stopped` are followed by `errStop`, and its `done` is its last append. `resumed` follows only `dead_end` or `waiting` (answerAt on led or solo, endWaiting). A new `running` is a takeover. Beats are no state row, so `stillAt(i)` at `running` is not broken by them. `holds` is correct for every kind.
- Stop race: `resume` reads unlocked, and `claim` re-checks with `stillAt` under the lock, so both orders hold. Test 8 uses the existing 300 ms pattern of TestResumeRetryAndRefusals.
- Led and solo: `next` appends with claim "" and gets the end rule. `agentLed` refuses after `stopped` through `refusal`.
- Waiting stop: `offeredAt` waiting branch, answerAt's stop branch unchanged, `unattendedFirst` returns nil for stop. It keeps working.
- Double stop and stop at `done`: refused by the new `resume` check.
- 1b: rows gate T1, dead_end, running(retry), stage_start T1 (no brief), road led. Today `leadOn` calls `afterGate`, which gives `free_execute`, so row 12 is red today. The new code gives T1.
- Row 1 is red on the base: `afterGate` goes to T2, which either launches or fails `readPlan` ("cannot be read after its gate"); both are red. Row 3 is red twice over: resume at `running` is refused, and the old claim rule writes `dead` after `stopped`. Rows 4 and 5 kill the "claim only, not kind" mutant and the old `runStages` check.

## Trail

- Read whole: the spec, the brief, factory/RULES.md, run.go, state.go, free.go, next.go, entry.go, ask.go.
- Read in part: save.go 40-89 and 160-285; host_adapter/launch.go 380-432; cmd/factory/project.go 50-75; verbs_test.go 34-66; free_launch_test.go 1-80; run_test.go 155-170, 250-260 and 620-690; entry_test.go 105-116; ask_test.go 225-234; state_test.go 30-45 and 130-145; FACTORY.md 159-214; craft-pages.yaml 10-29; owner-words W-627LOQ and D-71LOQ; launches.yaml free rows; gates.go strs, leftover and droppedKnowledge.
- `grep -n "appendRow(" <non-test free/*.go>` -> ask 3, free 3, next 1, run 14, save 3 (24). Positive control: the definitions `func appendRow`/`claim`/`writeRow` in state.go are among the hits. `claim(s`: 6 calls. `writeRow(`: 2 callers.
- `grep -rniE "stages\.jsonl|rowsFile" factory --include=*.go` outside the package: only cmd/factory/free_launch_test.go (fixtures). Positive control: 31 hits in the package.
- `grep -n "afterGate("` -> next.go:121 and run.go:293. `lastKind(r*, "running")` -> run.go:99, state.go:153 (claim checks), free.go:267, run.go:750 (grant_sha256).
- `git merge-base --is-ancestor 9133a519 origin/main` -> no. The same check against HEAD -> yes. `git diff --stat 9133a519 HEAD -- factory/` -> 4 files, none in free or craft-pages.
