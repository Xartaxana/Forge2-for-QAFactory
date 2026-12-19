# Brief: the spend of a killed launch (L-503LOQ, code task t-10444LOQ)

The designer drafts the spec. The Lead wrote two specs inline in dispatches, and both were rejected on spec. So this re-spec goes to an independent context (COORDINATOR, Escalation: two `failure_class: spec` rejects on one task).

## Goal

A free request's `spend:` line never reports a number that leaves out a launch the factory did not measure. A launch it did measure is never reported as unread either. This is RULES Measurement and money: an unknown is never reported as a fact.

## What exists (read, do not re-derive)

- The defect: forge/specs/reviews/20261218-t-runner-ways-out-code-review.md, note 9.
- Round 1, e2c93038:
  - call writes a journal `stage_session` event with cost `unknown` and the id `killed:<stage>/<group>/<attempt>` when CallCancel returns ErrCap or ErrCancelled.
  - Review: forge/specs/reviews/20261218-t-killed-spend-code-review.md (F1-F5, E1-E3).
- Round 2, 1675a0f6 on w/t-10444LOQ:
  - one writer `killedLaunch`;
  - the stop road `killInFlight` (free.go answerAt);
  - takeover writes unconditionally.
  - Re-review: forge/specs/reviews/20261218-t-killed-spend-code-rereview.md (R1-R4, the seam note on the call:828 / call:833 window).
- Code: factory/tools/free/run.go (call, takeover, killedLaunch, attemptEnv), factory/tools/free/free.go (answerAt, killInFlight), factory/tools/journal/journal.go (StageSession, Spend, bestCosts), factory/tools/free/ask.go::consumed (a related in-flight reading).
- Rules: factory/RULES.md, whole.

## What the spec must decide

1. The one in-flight predicate. Given the rows, define which `stage_start` is a launch whose spend no journal event will ever carry. Use it on every road: cap and cancel in call, the stop in answerAt, and the takeover of a dead runner. It must cover:
   - a session row already written;
   - a dead row already written;
   - a gate row after it;
   - the window between call's journal event and its session row (the re-review seam note).
2. Whether call keeps its own write or the predicate alone serves it. A measured duration is only available in call.
3. The order on the stop road: the stop's own print must already count the killed launch (F1).
4. Test rows with killing power and no timing race (R2). Each row names the mutant it kills. Pin exact Spend strings (R3). Use one small helper for the copied `wall_s` block (R4).
5. Edges: every limit, empty or absent input, and conflicting pair, each with its invariant. Examples: a journal write refused on each road; the same killed id written twice; a resumed launch; an attempt read as int or float64.

## Bounds

- No change to host_adapter, journal.go, Spend's text, the record rows or the dead row.
- No record-side `stage_session` row for a kill.
- No cost guess from transcripts.
- Owns for the code round: run.go, free.go, run_test.go. Name any other file the spec needs, as a fork.
- `project differs:` none -- this is factory journal data. `free agent:` it prints no spend, so an honest unknown is not worse.
- Readers of the touched files: `python -B forge/tools/dispatch.py context --all --owns factory/tools/free/run.go factory/tools/free/free.go factory/tools/free/run_test.go` gives 3 hits:
  - run.go: forge/mechanisms.json;
  - free.go: none;
  - run_test.go: factory/tools/free/ask_test.go.
- Estimate for the code round: about 30 nonblank production lines on top of b510ad24.
