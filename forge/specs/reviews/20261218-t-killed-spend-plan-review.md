# Plan review t-10449LOQ: spec 20261218-killed-spend-spec (L-503LOQ, code task t-10444LOQ)

Scope: the spec as a whole, with section 14's rulings, read against the code at /home/user/wt/t-10444LOQ (1675a0f6). The questions: is it right, is it complete, and is it proportionate. Plan gate: no code.

## Verdict lines

- section 0: fit.
- section 1 (invariants, variety, node): fit_with_fixes -- P4. The frame spec exists. AR-25 and AR-27/28 are not named.
- section 2 (owed): fit -- I traced all four brief cases and the "last stage_start" argument against call, takeover, stage, pass and gate.
- section 3 (call row-first): fit_with_fixes -- P2.
- section 4 (stop order): fit_with_fixes -- P3. The direction is right. The cost of a refused stop is not stated, and E22 is too narrow.
- section 5 (cards): fit -- the code compiles as read. The takeover insert sits before the dead row, and `slices` is still used in resume.
- section 6 (tests): fit_with_fixes -- P1 and P6.
- section 7 (edges): fit_with_fixes -- E9 and E22 (P3), E13 (P1, P2). The other edges hold.
- section 8 (forks): fit -- Q3's four axes are confirmed at ask.go::consumed. Q4/E21 is confirmed: r.led runs only in granted, before call's stage_start.
- sections 9, 13, 14: fit.
- section 10 (estimate): fit -- proportionate (see "Proportion").
- section 11 (DoD): fit_with_fixes -- add P1's row and mutant, and AR ids in the commit line (P4).
- section 12 (readers): fit_with_fixes -- P5.
- class completeness: fit -- walked:
  - every stage_session row reader (ask.go:96, free.go:468, owed);
  - every `dead` writer (takeover, died);
  - the ending roads (stop on launched, led, solo or unknown road; `done` on the last stage);
  - the takeover entries (afterClaim, its retry branch, leadOn);
  - call's error kinds (ErrCap, ErrCancelled, ErrHostLaunch, a Wait error, no result line).
- one road (Q12): fit -- spend is read only through journal.Spend. There is one predicate for both rows-reading roads and one writer per event form, and call keeps its own reading with a stated reason. No project or host branch.
- factory node: fit -- both answers are present and plausible.
- DUPLICATION AND CONSISTENCY: fit -- killInFlight is deleted, takeover's write goes through owed, and consumed stays a different question. None found beyond that: grepped `"stage_session"` and `lastKind(rs, "stage_start")` over free/*.go.
- CODE QUALITY: fit -- owed is about 15 lines and writeOwed about 12, nesting 2 each. No dead branch.
- VARIETY: fit -- no axis is read. An unknown session value goes to the killed fallback, never to a block for good.
- tests: fit_with_fixes -- P1 and P6. Sources are named, and each named mutant was traced.
- probe: none -- plan gate, no code.

Overall: fit_with_fixes, 0 blocking findings.

## Proportion and the one-line alternative

The re-review's fix (takeover calls killInFlight) closes R1 in one line. It leaves four windows open:
- (a) The takeover's write stays after the dead row. A refused write is then lost for good, because the next takeover sees `dead` and skips the launch.
- (b) The event-then-row seam stays. A stop or takeover in it adds a phantom unknown beside a known session, which is against the brief's second goal.
- (c) killInFlight has no `brief` test. A stop on a led or solo road writes `killed:` for the agent's own stage, which turns a right number into `unknown (k of n+1)`. This is a defect in round 2, and the spec found it (M6).
- (d) Stop first loses the event when both the stop's write and the runner's write are refused, and a number is then printed.

The spec is about +40 net on 1675a0f6, and each piece maps to one of these windows. Dropping the row-first order reopens (b). Dropping the fallback turns P2's row into an ending blocked for good. I found no simpler design that keeps every invariant.

## Findings

P1 (fix before merge, not blocking the plan; sections 6 and 11). writeOwed's input-refusal fallback is the only branch that keeps an ending or a takeover from being refused for good once a refused row stands (E13). No row kills it. Mutant M14: `return err` for any non-nil sessionEvent error. M14 survives T1-T8, because every session in those worlds passes safeSession.

Fix: add a T1 case `refused row`:
- World: stage_start free_plan/0/1 plus stage_session {free_plan, 0, session "unknown", cost "0.5", duration_s 2}.
- Expect: `spend: unknown (0 of 1 known)`.
- Expected from: journal.go safeSession refuses "unknown", and the fallback writes `killed:free_plan/0/1`.
- On M14: the stop is refused, and `state: stopped` is red.

Add M14 to the hand-back probes.

P2 (does not block; section 3, Q1 (a)). Input: a result line with a reply and no session key. launch.go results leaves `res.Session` empty with a nil error. Trace of the spec's call:
1. `killed:` is written.
2. The launch is not dead, because Reply is not empty.
3. A stage_session row with session "" is appended.
4. sessionEvent is refused as input (safeSession), so call returns an error and the runner exits.

Spend is right. The error exit is the same as on 1675a0f6, but the spec says nothing about it.

The sibling on the same surface: the row now precedes the journal's input checks. writeRow runs no `s.Check`, while journal safeText does. So a session or cost the journal refuses now lands in stages.jsonl: control characters, over 256 bytes, a secret-rule match, or a cost such as "NaN".

Fix: name both as E24. Then either skip sessionEvent when `res.Session == ""` (one line) or state the exit. The Lead picks.

P3 (does not block; E9, E22). The weighing:
- "Acting is never hindered" is not a RULES line. `grep -i hinder factory/RULES.md` gives one hit, in Minimal code. What applies:
  - Refusals and doors: "never leaves it without a move" and "the worst allowed is unplanned spend";
  - Identity and evidence: a sanctioned way out;
  - "An unknown is never reported as a fact".
- Under the spec, a stop waits up to s.Wait for the journal lock. A crashed holder's lock is never broken (store.go Locked). Every stop is then refused until someone deletes the lock file. The claim is not lost, so the launch runs to its wall cap (free_plan wall_s 2400). That spend is bounded to one launch, because the runner's own next journal write fails and it exits. The ErrBusy text names the lock and "delete".
- Stop-first ends the spend at once, but it can print a false number with no repair.

The spec takes the direction RULES allows. The fixes:
- E9 should state that cost and the door.
- E22 should cover every runner row write, not only beats. While the ending holds the rows lock, call's stage_start or row append, or a gate row, can expire at s.Wait with ErrBusy (not ClaimLost). The runner then exits and leaves a stale claim for a takeover. The direction is still unknown-safe: no row means no event, so owed writes `killed:`.

The trade stays the Lead's.

P4 (does not block; sections 1 and 11; claim not reproduced). "Frame spec not found (Glob `*frame*`)" is wrong. The frame spec is forge/specs/20261125-forge2-light-factory-spec.md, section "1. Frame and invariants". A case-insensitive Grep for "frame and invariants" over forge/ gives 4 files; the Glob misses it because the name has no "frame". The section carries AR-27/AR-28 (an unknown never passes), AR-25 (every stage state has a move) and P18. The RULES lines the spec walks hold the same content. Fix: name AR-25, AR-27 and AR-28 in section 1 and in the commit line.

P5 (does not block; section 12).
- (a) Stale base, measured: `git merge-base --is-ancestor b510ad24 origin/main` exits 1. The merge-base is 6037c68a, which is local origin/main (not fetched; the remote is `estimate, not verified`). No commit past it touches free, journal or local (empty log). Line: `base b510ad24 is origin/main: no -- ahead; no overlap`.
- (b) A reader of the changed row order is not named: ask.go::consumed reads a stage_session row as "her words reached a session". The row now stands even when its event was refused. The meaning stays true. Line: `consumed -- unchanged: the row still means the launch returned`.
- (c) The `unknown \(` grep misses numeric pins. My grep of `Spend(\|spend: ` hits run_test.go:105, 394 and 904. All three are happy or cost worlds, which no Q1 path reaches, so they are unchanged.

P6 (does not block; T1 `gated`). No factory writer produces "stage_start + gate, no session":
- pass reaches gate only after call returned with its session row;
- a gate after a sessionless start follows only a `brief` start, which owed settles first.

Fix: build `gated` as stage_start + stage_session {s-w, 0.5} + gate, and expect `unknown` (nothing rewritten). M5 then goes red at `0.5` on a reachable shape.

## Seam and class notes

- Lock order: verified. The journal's locked bodies call only appendEvent, which appends to the journal file. free start releases the journal lock before Open and appendRow. No site takes the rows lock inside the journal lock. Every Locked call has a timeout, so a cycle would end in ErrBusy, never a hang; this also makes T2, T3 and T5 safe.
- A stale-but-alive old runner after a takeover: its row is refused with ErrClaimLost, so it writes no event, and the takeover's `killed:` counts the launch once (the E7 analogue).
- M13 stays a named gap, and its reason holds.

## Spot-checks

- journal.go locked returns nil, ErrBusy, an input error, or ErrUnwritable. Anything else is wrapped by unwritable(). Confirmed.
- Mutants by trace:
  - T1: M1 gives `unknown`. M2 gives `unknown (0 of 1 known)`. M3 gives `unknown`. M4, M5 and M6 each give `unknown (0 of 1 known)`. The trailing `"\n"` makes `unknown` exact.
  - M7: the hash changes. M8: count 0. M9: `unknown (5 of 6 known)`. M3 in takeover: `1.3` (expected 0.5 + 1.3 = 1.8). M10: one dead row.
  - M12: die exits 1 with no result line, and CallCancel returns `res, nil`.
  - All red. M11 has no code form; name it.
- Red-before on 1675a0f6:
  - T1 is red through measured, gated and resumed. Its stale-running case is green there.
  - T2-T5 and T8 are red.
  - T6 and T7 are pins.
- T3: nothing in runStages writes the journal before free_plan's event (journal writes in free: run.go:829 and 847, and save.go after the stages).
- Negative "no killInFlight reader outside free.go": 0 hits in this tree. Positive control: the same grep on t-10444LOQ hits free.go.

## Trail

- Read whole: the spec, the brief, both reviews, and RULES (grep plus the sections walked).
- Read in part at 1675a0f6:
  - run.go 55-160, 244-360, 550-620, 690-720, 790-910;
  - free.go 150-215, 370-473;
  - state.go 78-256, 377-430;
  - ask.go 84-110, 290-316;
  - next.go 1-140;
  - journal.go 60-310;
  - launch.go 380-500;
  - store.go 30-60, 155-258;
  - run_test.go 153-175, 548-580, 684-822, 1109-1183;
  - stub noreply.json and die.json;
  - mechanisms.json, the free row.
- Commands:
  - merge-base checks (exit 1; 6037c68a);
  - `grep '"stage_session"'` (journal plus 3 free sites);
  - `grep 'Spend(\|spend: '` over tests (8 hits);
  - `grep '"stage_start"'` (writers run.go:807, next.go:186).
- Scenarios traced: E1-E23; T1-T8 with M1-M13; the reply with no session; a stuck journal lock; a takeover over a stale-alive runner; `without` on the last stage.
