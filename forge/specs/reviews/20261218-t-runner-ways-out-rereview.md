# Re-review: the free runner's ways out, fix round 1 (L-498LOQ, L-492LOQ)

Critic t-10442LOQ, 18.12.2026. Subject: the builder's commit ed3bda7b (diff 7b66d5a1..ed3bda7b; 7b66d5a1 is the merge of main, not judged) against the first verdict forge/specs/reviews/20261218-t-runner-ways-out-code-review.md, fixes 1-8. Size audit over the whole branch 45def67f..ed3bda7b.

verdict: blocker -- 2 blocking findings (A, C), both bounded test or local edits in N1's owns; failure_class: capability. Production fixes 1-8 hold by trace and by probes P1 and P3. The fix-2 proof row cannot see the defect it was written for (P2 survived).

## Verdict lines

- fix 1 (errcheck, GORACE init copy): fit -- testpkg/must.go::QuietRaceExit wraps `os.Setenv` in `Must(Panics, ...)`. Both inits (free/stub_test.go, host_adapter/launch_test.go) now call it. The duplicate is gone.
- fix 2 (savers' end check on claim ""): fit_with_fixes -- state.go::mayWrite is the one check, called by appendRow, run.go::saveOnce and run.go::doubtOnce. Traced equal to the old appendRow switch for both claim kinds. Its proof row is blind (A).
- fix 3 (b, c, d: retry kept over a gate, chain, without at waiting): fit_with_fixes -- run.go::carrier and run.go::afterClaim. (b) is killed by P1. (c) and (d) are traced red on a8506037: (d) went `takeover`, which wrote `dead` and a second stage_start. Cases 1-2 repeat entry's dispatch (C1).
- fix 4 (F6 rows): fit -- (a) run_test.go::TestTakeoverAtAKnowledgeOnlyGate kills P3, the first verdict's survivor (now killed). (b) next_test.go::TestAgentRoadOverAFailingGate covers leadOn -> takeover -> overGate.
- fix 5 (one ended predicate; one state-row guard): fit -- state.go::requestEnded is read by mayWrite, free.go::resume, entry.go::otherState and ask.go::saidQuestion. resume passes `row` to answerAt.
- fix 6 (struct realign churn): fit -- `cancel` is the last field. The branch diff of the runner struct is +1 line.
- fix 7 (spec test 5): fit_with_fixes -- the row is written, but it cannot go red (B).
- fix 8 (the stop's why): fit -- TestStopARunningRunner asserts "while it ran". By trace, a flip of endRow's `kindOf(row) != "dead_end" && kindOf(row) != "waiting"` prints "the person chose to stop", and the test goes red.
- new logic beyond the fixes: fit -- free.go::endRow is a pure extraction of answerAt's ending (old and new traced equal: done/debts, stopped with stage, stopped "while it ran"). It was done for go-crap. Nothing else is new.
- tests (Q5): blocker -- P1 and P3 killed, P2 survived (A). Test 5 has no killing power (B).
- one road: fit -- one write check (mayWrite) on all three roads, and one ended predicate.
- factory node (`project differs:` / `free agent:`): fit -- unchanged from the first verdict. The fix round adds no form and no person-facing text beyond the refusal it reuses.
- VARIETY: fit -- no axis read. An unknown claim shape in afterClaim falls to `takeover`, never to a block.
- architecture: fit -- I2 (mayWrite = holds + end) twins: the writers appendRow/saveOnce/doubtOnce and the reader `holds`. The commit names F2/F3.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- C1 (afterClaim re-dispatches what entry dispatches). Analog outside the diff: the three-word "no continue" list `done, dead_end, stopped` is written twice, at ask.go:203 and state.go:395 (status view). It predates the branch, so it is named for the Lead. Grepped `"stopped"` in free/*.go (non-test, 10 hits), `requestEnded|mayWrite(` (8), `r.once` (9).
- CODE QUALITY: fit_with_fixes -- every function is under 60 lines and 3 levels (afterClaim 19, carrier 8, endRow 9, mayWrite 7). The cuts are in C.
- seams: fit -- testpkg/must.go is additive. Note for the Lead: the first verdict put testpkg outside N1's owns. The builder edited it in this round. Whether the fix dispatch widened the owns is the Lead's to confirm.
- ratchets: not read -- the branch is not pushed, so there is no CI run.
- class completeness: walked mayWrite's three callers and both claim kinds. Walked carrier over a chain of 0, 1 and 2 dead claims, and the state row before the carrier (dead_end, waiting, other -> takeover). Walked afterClaim case 3 with the gate passed (once reset, the later stage keeps its relaunch) and failed. Walked the ended predicate's 4 sites and its 2-site analog.
- probe: P1 killed, P2 survived, P3 killed (Trail).

## Findings

**A (blocking, tests).** run_test.go::TestSaversRefuseAfterTheEnd cannot see fix 2. Probe P2 drops saveOnce's mayWrite and the test stays green. Why: the fixture's request is ended in the journal, so save.go::pathLine returns at `journal.Ended` and `pathLines` never moves. The happy save.json gives no new knowledge fact either. The only red the test can show is the refusal of the later `appendRow(saved)`, and that check existed before the fix. The first verdict asked for "the knowledge store and the collect files are unchanged".

Fix: before the loop, write rec.Dir/save.json with one new knowledge row (`{"knowledge":[{"text":"a fact only this run would write","source":"x"}]}`). Assert `len(knowledge.Texts(s))` is unchanged. Drop the dead `pathLines` comparison, or replace it with an observable doubt entry: collect.Doubt's file, given the plan has a Doubt. happy.json names a doubt; this is an estimate, not verified, and doubtOnce was not probed.

RULES Writing factory code asks for a case that fails without the fix, and the claim "" half is the agent-road row RULES Universality asks for. Proof: P2's mutant (`mayWrite(...)` -> `error(nil)` in saveOnce) is killed.

**B (not blocking, tests).** The spec test 5 block at the end of run_test.go::TestLostClaimStopsTheRunner has no killing power. By trace it is green with runStages' `!holds` dropped, and also with the base guard (last `running` == claim). The reason: entry -> afterClaim -> takeover, and its first `appendRow(dead)` is refused by mayWrite. The builder reports the same.

The guard carries load only where a side effect comes before the first appendRow: afterDeadEnd -> fresh -> feed.go::retireSaid (k >= 1), and goneWithout's said write. Rewrite it, in about the same 6 lines: `staged` with stage_start and dead_end of a checker at group 1. Write `checks/1.said.md`. Then `own := claim(running, {choice: retry, stage: <checker>})`, `claim(stopped)`, `runStages(own)`. Want: nil, rows unchanged, no `checks/1.dead.said.md`. If it does not fit in 8 lines, cut the block (it is weaker than every other row in the function).

**C (blocking, code quality / size).** Concrete cuts:
- C1 run.go::afterClaim, cases 1-2. They repeat run.go::entry's dead_end/waiting dispatch on (before, carrier). Replace both with `case st < c && before >= 0 && (kindOf(rs[before]) == "dead_end" || kindOf(rs[before]) == "waiting"): return r.entry(rs[:c], rs[c])`. entry then computes prev = before and calls afterDeadEnd or afterWaiting. afterDeadEnd's group walk over rs[:c] sees the same rows, since st < c. This cuts 2 lines and removes the second dispatch. Proof: TestTakeoverKeepsTheDeadRunnersRetry "claim only", "chain" and (d).
- C2 run_test.go::TestEndPrintAndSaversRunOnce: `paths := func() int { return pathLines(t, s) }` wraps a helper in a closure. Call `pathLines(t, s)` at its two sites.
- C3 state.go::mayWrite doc comment, 3 lines -> 1. The F2 history ("a stop landing in a `next` in flight left a knowledge row ...") belongs in the commit. The same goes for run.go::carrier's 2 lines and run.go::afterClaim's 3, each to 1 line.
- C4 run_test.go::TestSaversRefuseAfterTheEnd: the `pathLines` term in its condition is dead (A). Cut it, or replace it as A says.
- C5 run_test.go::TestLostClaimStopsTheRunner: spec test 5 block, rewrite or cut (B).

Audit of the rest, with no cut found. The branch is +210/-48 nonblank in production (run.go +105, free.go +32, state.go +30, launch.go +28, testpkg +9). Of the +210, 27 are whole-line comments. The over-estimate is behaviour the spec's estimate (~65 changed) did not price:
- CallCancel's kill road (F1, +19 net);
- F3 (b)-(d) from the first verdict (carrier + afterClaim, 27 lines);
- overGate's unread-`problems` rerun (spec ~20, actual 32).
No dead branch, unread result or second writer. `ErrCancelled` is read (launch_test.go errors.Is). `r.once = ""` after the case-3 takeover is load-bearing: stage() only clears once after a pass, so a later stage's first death would otherwise be an immediate dead end. Together C1-C3 remove about 10 lines. A cut that brings the branch near 80 would remove behaviour the spec and the first verdict required. No such cut is proposed.

## Seam and class notes

- ask.go:203 and state.go:395 hold the same `done, dead_end, stopped` predicate, outside this node. Proposed node, owner the Lead: one `stopsHere(word)` beside requestEnded.
- testpkg owns: see the seams line.

## Spot-checks

- mayWrite equals the old appendRow switch. claim != "" and holds -> the last state row is `running`, not ended -> nil. claim != "" and lost -> ErrClaimLost. claim "" and ended -> refusal. Same as a8506037's switch.
- afterClaim case 3, gate passed: once is set, takeover -> overGate -> left with no form -> afterGate (T2), then once is reset. A T2 death then relaunches once (stage() reads r.once). Correct.
- carrier walks over running rows only; any dead_end or waiting stops it. A claim with a choice always follows a dead_end or waiting (resume -> answerAt -> claim).

## Trail

- Read: the first verdict (whole); `git diff 7b66d5a1 ed3bda7b` (whole); `git diff 45def67f ed3bda7b` for production (whole); run.go 470-500, 550-615, 725-745; next.go 90-150; save.go 45-74, 152-170, 216-241, 276-285; feed.go 159-171; run_test.go 505-541, 876-920; staged; forge/tools/mutate_once.py; spec test 5 and the size line. factory/RULES.md read whole: Writing factory code (a fix ships with a case that fails without it: A, B) and Universality (a shared safety mechanism shown on the agent-led road: A's claim "" half is that row).
- Nonblank count: `git diff 45def67f ed3bda7b -- 'factory/*.go' ':!*_test.go'` gives +210 -48. Fix round alone (7b66d5a1..ed3bda7b) gives +89 -42.
- `cd factory && go test ./tools/free/... ./tools/host_adapter/... ./tools/testpkg/...` -> `ok factory/tools/free 36.446s`, `ok factory/tools/host_adapter 0.640s`, `? factory/tools/testpkg [no test files]`.
- Probes: `python3 -B forge/tools/mutate_once.py --root /home/user/wt/t-10442LOQ --package tools/free --target factory/tools/free/run.go ...`. `git status --porcelain` was empty before and after each. Each control run was green.
  - P1: afterClaim `r.once = "part_why_retry"` -> `r.once = ""`; TestTakeoverKeepsTheDeadRunnersRetry. Fail line: `gate failed: a takeover lost the retry: its plan still failed the form check after one return: p`. Outcome: killed.
  - P2: saveOnce `mayWrite(rs, r.claim, r.rec.ID)` -> `error(nil)`; TestSaversRefuseAfterTheEnd. PASS. Outcome: survived.
  - P3: overGate `form, know = split(form, kn)` -> `know = kn`; TestTakeoverAtAKnowledgeOnlyGate. Fail lines: `kept false: [running dead_end] launches 0` and `kept true: ...`. Outcome: killed.
