# Brief: the free runner's ways out (L-498LOQ, L-492LOQ)

Author: the Lead, session 81af7cf6, 18.12.2026. Owner's word W-635LOQ («Доделывай всё по свободному запросу»): every open free-path record is finished before the story route starts.

## Two defects, one zone (factory/tools/free run.go, state.go, free.go)

1. **L-498LOQ: a takeover goes past a failing gate.** Today `run.go::takeover` calls `afterGate` when the last `gate` row is after the last `stage_start`. `afterGate` returns the next position whatever the gate row's `problems` hold. A runner that dies between a failing `gate` row and its `dead_end` or return therefore lets a failing plan or work go on after a takeover. T2-T4 debt rows can be lost the same way.
   - Read in code at 172ccf62 (`run.go::afterGate`): it never reads `problems`.
   - It has not been reproduced in a run. Step one of the spec is a test that reproduces it: a row sequence ending in a failing `gate` row with no `dead_end` after it, then `takeover`.
2. **L-492LOQ: a stopped row does not stop a live runner, and a running request has no sanctioned stop.**
   - `free.go::resume` accepts only `dead_end` and `waiting`. While the state is `running`, the person has no command that stops the request.
   - `state.go::appendRow` checks only that the last `running` row carries the runner's claim. A `stopped` or `done` row written after it (by any road) does not make the runner's next append fail with `ErrClaimLost`, so the runner goes on.
   - Fork F10 of `forge/specs/20261217-entry-command-spec.md` left this out of that round. factory/RULES.md says every state has a sanctioned way out.

## What the spec must settle

- **(a) Takeover after a gate row.** What happens per gate kind (T1-T4), and per what the row holds (problems or none, a return already used or not)? Write the invariant: no stage after a failing gate starts without a person's choice or the gate's own one return.
- **(b) When the claim is lost.** Is it lost when any state row (`stopped`, `done`, `resumed`, `dead_end`, `waiting`) follows the claim's `running` row? Which rows may follow `running` without ending the claim? Check every writer of rows.
- **(c) The person's stop of a running request.** What is the command or choice (a `stop` choice on a running state, or a separate `factory free stop`)? What does it write, and how and when does the live runner end: at its next append, or by killing the stage process? What does the person see? Name the existing parts it reuses (claim, stillAt, view).
- **(d) Edges:**
  - a runner dead with no `stopped` row;
  - a stop racing a stage end;
  - a stop on led and solo roads;
  - a stop twice;
  - a stop while waiting, which is today's road and must stay;
  - a takeover with a corrupt or missing gate row.
- **(e) Tests per item.** Production code stays small (RULES: Minimal code).

## Facts (measured)

- `afterGate` ignores problems | `sed -n 352,367p factory/tools/free/run.go` | `g := lastKind(rs, "gate") ... if r.table[i].GroupsMax > 0 { return pos{i, num(rs[g], "group") + 1}, nil } return pos{i + 1, 0}, nil`
- resume accepts dead_end and waiting only | `sed -n 377,380p factory/tools/free/free.go` | `if i < 0 || kindOf(rs[i]) != "dead_end" && kindOf(rs[i]) != "waiting" {`
- appendRow checks the last running row only | `sed -n 146,158p factory/tools/free/state.go` | `if i := lastKind(rows, "running"); i < 0 || str(rows[i]["claim"]) != claim { return ErrClaimLost }`

## Readers of touched files

Command: `python -B forge/tools/dispatch.py context --all --owns factory/tools/free/run.go factory/tools/free/state.go factory/tools/free/free.go`.

| file | readers outside owns |
|---|---|
| run.go | 1 (forge/mechanisms.json) |
| state.go | 0 |
| free.go | 0 |

## Not in scope

- The entry command.
- The host adapter.
- Stage texts.
- The race-time node L-501LOQ, which runs in parallel on the `_test.go` files: the spec's builder starts after it lands.
