reviewed:800229ad
verdict: blocker

One finding blocks by the dispatch's own rule ("a secret that reaches a print"): F1, a one-line fix. `failure_class: spec` (neither S2 nor the builder's dispatch says how the verb prints words of `save.json`). The rest of the leg is sound: no writer into another step, no write by `exit check`, free road unchanged.

## Findings

**F1, blocks. `tools/free/story_gate.go::sayFound` prints a secret.** At `report`, problems quote words of `save.json`. Input: `tests[0].level` = an AWS-shaped key with `passed: -1`, and `defects[0].file` = the same key. `factory exit check` printed "`passed` of `tests` level AKIA..." and "defect file 'AKIA...' ... is not a file here" to stdout. `project()` masks only the error, not `out`; `free status` on the same request printed it masked. The gate also puts the raw words into the brief and the `gate_return` row (leg B2's code, the free road's way), but the new verb is what puts them on the terminal.
Fix: print each problem and each `r.seen` line through `knowledge.Redacted(r.s, ...)`; one row in `TestExitCheck` at `report`. Equality with `gate_return` then holds but for a masked secret.

**F2, fix before merge. `cmd/factory/record_cli.go::runRecord`: the group's way from `StepOf` to `record.Add` has no test.** Mutant `group = ""` before `writeRecord` survived `TestRecordCLI`; that test never leaves `sources`. The code is right today (probe: rows at `tests` land in `login`, then `sign\nup`). S1-2 also asks for a dead end, an answer turn and a cut step through the verbs; only "no step yet" and "stopped" are written.
Fix: one row in `TestRecordCLI`: lead to `tests`, `record add`, assert `group` in the loaded row; at a dead end call `refused()`. So yes, the command row for edge 3 is owed.

**F3, not blocking. `tools/free/state.go::stoppedNote` loses the group at a ceiling.** With `stages` max 4 and groups `login`, `signup`, the ceiling stops before `signup` is handed; status says `stopped at: tests`, in comparison and after a live `stop`. `ceiling.go::stopAtCeiling` calls `deadEnd` with no group, so the row has none. The stage is right, the group is missing, and `login` was already done.
Fix: in `run.go::deadEnd`, for a story only (`flowOf(rs) != ""`), keep `st.Label` in the row and let `stoppedNote` print it when present; `ceiling.go` stays closed. Or the Lead rules the bare stage enough for a step never handed.

**F4, not blocking. Duplicate: `story_gate.go::sayFound` copies the "Seen, not owed" block of `run.go::giveBack`** (`linesRow(r.items, "gate_return", 1)`, `Lines[0]`, join).
Fix: one helper `(r *runner) seenText() (string, error)` for both; F1's mask then has one place.

**F5, not blocking. `state.go::waitingWord` has a name that no longer holds**: `stoppedNote` gives it `stopped`, `dead_end` and `stage_start` rows. `waitingGate` also calls it inside the loop, scanning the rows once per problem.
Fix: rename to `groupWord(s, rs, row)` with its comment; call it before the loop.

**F6, not blocking. `record_cli.go::parseRecord` and `::runRecord`: siblings refuse differently.** `record add` without `--file` is code 2; `record stale` without `--id` or `--reason`, and `revise` without `--id`, parse and end with code 1 (with no step in flight, a refusal about the step). Older than the leg, but Q36 gives missing arguments code 2 and the table is new here. Also the comment "the three verbs that write take the stage and the group" is untrue of `stale`, which only needs a step.
Fix: required flags per action (stale: task, id, reason; revise: task, file, id); correct the comment.

## The builder's edges

1. Fit. Verbs read `StepOf`; `--stage` and `--group` are code 2; `load` does not call it.
2. Fit. Before the first step, at a dead end and after a stop: refused, no row, door named. Answer turn, cut and parked step hold (probed). Test gap: F2.
3. Fit in code, F2 for the test.
4. Fit. Six lines equal to the following `gate_return`; the whole project folder byte-equal before and after, at `tests` and `report`.
5. Fit. 0, 1 and 2 seen as Q36 says; an unread record gives 1 with the file and `factory record load`.
6. Fit. All three refused.
7. Fit. Required sections named before the first row; T4's problems at `report`; the record opened first.
8. Fit. An emergency stop refuses `exit check` and `record add`; a byte order mark is read.
9. Fit. A record with the old `mode` field: "expected a readable record/2" from `load`, `next`, `exit check`. No shipped fixture or road writes it: the only `mode` left in `record-schema.yaml` is the field of `checks`; `free.go` writes it to the `start` row alone.
10. Fit. `FACTORY_MODE=rehearsal` is refused and no folder made. The `start` row keeps the word (Q34).
11. Fit. The skip is gone; `unnamedVerbs` runs with no allow rows.
12. Fit. `TestBriefCommandsParse` reads real briefs and has a positive control of six commands.
13. Fit. See the secret line below.
14. Fit. `gateFinds`, `waitingGate` and the comment.
15. Fit. The way out is named and works.
16. Fit. `sign\nup` prints as one line in status, question and stop. All `ledLabel` and `named` callers were walked; `ceiling.go::stageLabel` reads free rows only.
17. Fit but for F3. A free request's status is unchanged.

## Verdict lines

- R4: fit -- no road found that writes a row outside the step in flight. `StepOf` and `record.Add` take two locks, so a `next` between them could file a row under the step just closed; `free ask` has the same window; milliseconds, no fix asked.
- exit check: fit_with_fixes -- F1, F4.
- Secret check: fit for add, revise, stale and load. 25 probes: field, `\u`-escaped key, section, field name, empty word, `from`, path, ref, non-string, raw text, `--id`, `--reason`, `--section`, `--file`, `--task`. None reached the file or a print from the store. One prints: a secret typed as a flag name (`--AKIA... x`) is echoed by the argument parser, which has no secret table before the project opens; the old parser echoed the same, no fix asked.
- Free request: fit -- the same nine commands on binaries of 0ecdc1fe and 800229ad: prints, codes and rows equal after masking ids, times and hashes; no free golden or free test file in the diff.
- Tests: fit_with_fixes -- F2; one world per file, no duplicate row found; expected values name their source.
- One road: fit -- no language, project or profile word; `universality.py` printed only `default:` and `listed:` rows in its tail, none from this diff's code.
- Factory node (`project differs`, `free agent`): fit -- both answered in the dispatch; the group word is the plan's own; no harness named.
- otherwise: fit -- tried: unknown action, unknown flag, repeated flag, empty value, unknown request, unknown mode, group word with a line break, old record, no step, damaged record. Each ends at a door. At a dead end the named `next` leads to `resume`, as the edge asks.
- VARIETY: fit -- no new block of a stage on an unknown value.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F4, F6. record and exit share the flag table, `project(..., false)` and `local.Usage`. Only `record` checks that the person's secret patterns read before it writes; `exit` writes nothing, so that difference is right.
- CODE QUALITY: fit_with_fixes -- F5; no new function over 60 lines or 3 levels.
- class completeness: surface of F1 is "words of a request's file on a terminal"; neighbours walked: `status`, `next`, `resume` (masked or not printed), the refusal line (masked), `record load` (a record holding a secret does not open).

## Size audit

Code +219 -78, net 141, against an estimate of 180; tests +243 -45. No code that no edge asks for. By file: record_cli 58/49, story_gate 63/0, state 35/12, exit_cli 27/0, story 25/2, the rest 11/15. The excess is the shared parser (Q37 asks for it) and `stoppedNote` (edge 17). Cuts, about 12 lines, `estimate, not verified`:
- F4's helper: about 5.
- `recordArgs` and the two copy lines in `parseRecord`: carry the map `parseAction` returns: about 6.
- F6's table with required flags removes the `if` that builds `need`: about 1.

## The split I would make

- `next.go::next`: move the block `if flowOf(rs) != ""` into `story.go::openStory(s, rec, rs, out) error` (return nil for a free request; `storyRecordOf`; `mirror`). Three branches and the nesting leave `next`.
- `next.go::hand`: move everything from `door, err := r.door(...)` to the checker's-reply line into `(r *runner) doorText(rs, st, k, page, name, returned) (string, error)`. `hand` keeps ceiling, brief file, row, print.

## What the later steps must know

Step 3 (mirror, `--bug`):
- `mirror` runs in `next`, `ask` and after a gate row, where there may be no step in flight; it must take stage and group by S1-2's own rule, never through `StepOf`.
- `exit check` does not call `mirror`. Once `mirror` adds rows, a gate that runs after it can see rows the check did not. Edge 4's equality needs a test then, or a statement that mirrored rows meet no exit rule.

Step 4 (texts):
- A secret in a field is refused as "text: expected text; door: check record-schema.yaml": the field is named, the cause is not. P2 owns these texts; until then an executor may retry blindly.
- A step may take back rows of a group whose gate has passed: from `signup`, `revise --id RES-1` moved `login`'s only `results` row to `signup`, and `stale --id CASE-1` ended `login`'s `cases` row; nothing judges `login` again. The library's rule from step 1, not this leg's. The Architect should rule whether a gated group's required rows may go; at the least the `tests` brief says to correct only one's own group's rows.
- A worker of a closed step who is still alive writes into the step now in flight; the brief should tell him to end once his turn is taken over.

## Trail

- Read: both dispatches, the diff whole, seams section 11 (Q32 to Q46), S1-2, S2's verb section; at 800229ad `free/{story,story_gate,story_rows,state,next,run,lead,mode}.go` and parts of `ask`, `entry`, `free`, `ceiling`, `gates`; `record/*.go`; `cmd/factory/{main,project,record_cli,exit_cli,verbs_test}.go`. Leg B2's re-review: not opened.
- DoD: `go build ./... && go vet ./... && go test -count=1 ./...` in the tree: every package `ok` (free 25.810s, cmd/factory 2.850s). Tree clean before and after, HEAD 800229ad.
- Mutants: `mutate_once.py` on a clean clone in the scratch folder, not `-overlay`. Three runs, the role's cap, each with a green control:
  - `runRecord` group emptied, `TestRecordCLI`: `outcome: survived` (F2)
  - `sayFound` `> 0` to `> 1`, `TestExitCheck`: `outcome: killed`
  - `stepInFlight` by `inFlight` alone, `TestExitCheck`: `outcome: killed`
  - Not mutated, probed by command instead: no-write, the secret check per field.
- Probes with a built binary on installed projects: scratch `p1.py` (steps, groups, answer turn, stop), `p2.py` (secrets, old record, modes, free, emergency stop, report, dead end), `p3.py` (ceilings, cut, rows of a passed group), `p4.py` (free road, old against new).
- Not run: CI (the branch is not pushed), go-crap and go-cognitive.
