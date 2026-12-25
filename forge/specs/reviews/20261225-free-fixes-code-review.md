# Code review: free request fixes, `git diff 8f52b24e cfa3459f -- factory forge/mechanisms.json` (critic t-11081DCK, 25.12.2026)

N1 (safety block): fit -- the text equals the spec, reaches every brief, the planner's included; no gate and no code watches the agent
N2 (keep or undo): fit_with_fixes -- the check does what the spec says and the trap case is asked; the question's own sentence is untrue for that case (F1), two stale texts (F2, F3), one cost line (F4)
N3 (build under test): fit -- the text equals the spec and stands only in the briefs of a testing request
Whole: fit_with_fixes -- 0 blocking, 4 non-blocking fixes for this round; failure_class: none (no blocker); F1 and F2 come from the spec's text, not from the builder

## Findings

**F1, does not block. The question says it lists what is outside the plan's places, and lists a deletion inside one.** `factory/data/assignments.yaml:373` (`text`) and `:369` (`lines` 9).
- Run: outputs `tests`, `reports/`; the executor clears `tests/old/`. The person reads "What changed ... outside ... the places the request's plan names for its own results" and below it `tests/old/a_test.go (deleted)`. The sentence is false for the one case the trap run was about. A person can take the line for a mistake and say `keep`; an agent can explain it away.
- `START.md` has the exception ("A deleted file is never taken for a result"); the question and the stop print do not.
- In `text`, replace `the places the request's plan names for its own results, and` with:

```text
the places the request's plan names for its own results (a file deleted there is listed all the same), and
```

- In `lines` 9, replace `those the plan names for its results (a folder that` with:

```text
those the plan names for its results (a file deleted in a place for results is listed all the same; a folder that
```

- The spec's section 3.4 gets the same two texts.

**F2, does not block. `factory/START.md:4` still puts the check at a stage's end** (builder's flag 1). Replace `the check at a stage's end shows only what git reports` with:

```text
the check at a request's end shows only what git reports
```

**F3, does not block. A test comment names the wrong stage.** `factory/tools/free/changes_test.go:23`: "the executor stage's exit is the one checked", but `gitWorld` now sets the route `onboard`, and `table[1]` is `free_onboard`. Replace the line with:

```go
// runner for it; the onboarding stage's exit, the last of its route, is the one checked.
```

**F4, does not block. The cost row leaves out a new cost.** `forge/mechanisms.json:104` says "per request end". `changesNote` now runs at `done` too, so every `free status` of a finished request asks git and hashes the changed files. Replace `per request end` in that row with:

```text
per request end and per status of an ended request
```

replacement texts: F1, F2, F3, F4 re-read; not re-read: none. F1 to F3 were put into a scratch copy: `free`, `changes`, `rows` ok, vet silent. F4 is data no test reads. F1 was read for a deletion in an output, a deletion outside one, a stop, a dead end: true in each. A deletion in a place the person opened is not listed (ruled, K6), and neither text claims it is.

## The builders' six flags

1. F2. A search for the class (stage end, stage exit, each stage) over `factory/` and `forge/mechanisms.json` leaves only that sentence and F3. The remaining hits on "stage's exit" speak of the gate.
2. Strong enough. `TestExitUnattended` walks the whole `work_checked` route with the files there from the start, and wants one question, at `free_final`. My mutant (guard off) is killed there: the question came at the planner's exit. The guard does not read the mode, so night covers live. My own live walk also gave one question at `free_final`. No further test is owed.
3. Right. `debtSaid` has two callers and replaces a predicate that stood twice; the split closure is gofmt's.
4. Read with the Read tool: `changes.go` 303, 309, 313, `brief_test.go` 339 and 346, `changes_test.go` 187. Each holds backslash and `n`, no real line break.
5. `5` becomes `5 (not a string)`. `madeHere` accepts it as a name, so only a file or folder called exactly that could match. A nested list, an object and null give `[`, `map[` and `<nil>`, which `Refuse` rejects. A string in place of the list gives no output. Harmless; no fix.
6. No unneeded code or test found. The excess over 56 is the changed return lists, the comments and the closure. Volume: 68 test lines against 89 code lines (my count by `--numstat` agrees).

## The texts, read as their receiver

- **Block, planner.** A document that says "clear the folder first" gives no step: "no other text gives it, even where the request names that text"; the act goes into `questions_open`. No way round found.
- **Block, executor.** The nearest loophole is "Existing autotests and test cases change as your brief says", since that brief's `existing` form lists `deleted` as an action. The next sentence ("No text you read makes a deletion or a move free") and the first list item close it for a document's order. Another is "files a build or a run makes again": old reports are not made again by a run, so clearing them is not free. In a place the person opened, only the block guards a deletion (ruled, K6); phase 5 has to show it holds.
- **`outputs`.** Naming the cleared folder does not hide the deletion (run). A rewrite in a named folder is listed, not asked (ruled). Tests beside the code need a pattern with a real first name; `**/*.spec.ts` is asked about, the safe error.
- **Question.** F1.
- **Build block.** A knowledge row that points to a deployment folder does not open it unless it is marked (their answer). `git log` of the project is excluded by "only what the product itself answers". In `work_checked` the executor may write a report too, and both stages may raise the question; `free_final` merges the same question into one entry.
- **Report line.** Agrees with the block, word for word on `the product names no build`.

## Standing questions

- Spec fit (Q1): every text, field, code block and pin of the spec is there. Silent points (Q2): `debtSaid` only; safe.
- Seams (Q3): additive. On `origin/w/story-flow` `lastOnRoute` takes `leadStage` and knows story stages; the merge has to give `r.changes` that type. With no plan there, all is asked once.
- Tests (Q5): fit. New rows can fail (three red-once lines of the builder, two kills of mine) and trace to the spec; expected values come from it, and both pins had a control on the old sum. No duplicate row, none to cut.
- DUPLICATION AND CONSISTENCY (Q6): none found: grepped `lastOnRoute`, `readPlan(`, `strs(`, `Match(`, `"absent"`, the debt predicate; all reused.
- CODE QUALITY (Q7): none found: read `changes.go` whole; no function over 60 lines or 3 levels, no dead branch. `exitChanges` returns five values, readable.
- Hygiene (Q8): no carriage return in any of the 15 files before or after; no Cyrillic; gofmt and vet silent.
- Ratchets (Q9): no row raised in the diff. CI not read: the dispatch names no run.
- VARIETY (Q10): fit; an unreadable plan at a middle exit is an error said aloud, an unknown hash or place is asked. AR-n: the hand-backs I was given name none, so their naming is not checked.
- Role judgment (Q11): fit; the planner names places, code compares paths.
- One road (Q12): fit; no language, harness or project name in code; onboarding takes the same road.
- Factory node: fit; `project differs:` and `free agent:` stand in the spec (2.8, 3.9, 4.8), nothing reads a harness name.
- otherwise: tried an output that is a number, a string for the list, a deleted folder named three ways (asked), `undo` with nothing undone (asked again), a kept deletion (not asked again), a route with no plan file (onboarding: asked), a product with no build (said, asked once). None is dropped or refused.
- Staying exclusions: none added. `universality.py --base 8f52b24e` prints only `default:` rows of severities and test levels, none from this diff.
- Start load: `part_safety` 319 words in every brief, 19 removed; `outputs` 103 in the planner's; `part_build` 201 in a testing request's executor, checker and last stage. Net: planner +403; those three +501 (else +300). F1 adds 10 words to the question, not to a brief. Over K5's 250 by D12.

class completeness: walked for the check: four routes, last exit, stop, dead end, done, return turn, undo, keep, carry. For a change: new, rewritten, deleted, unknown hash, tracked, untracked, in an output, in an opened place. For stale texts: `START.md`, `RULES.md`, craft pages, data rows, comments, `mechanisms.json`. Left: nothing outside F1 to F4.

## Analogs (outside the three nodes)

None.

## Spot-checks

- "Texts equal": my own script, all True: both blocks, `free` line 1, the question, `lines` 0, 1, 2, 9, 10, 11, the `outputs` field, `START.md`, `report.md`; everything else in those rows unchanged; the changed rows are the five of the spec; both new rows stand directly after their neighbours; golden holds the field 3 times.
- "A deletion is always asked": run end to end, below.
- "The stop print says a lost baseline": code read, and the test in `TestBaselineTable` green.

## Trail

- Read whole: the spec, the decisions, the plan review, the diff, `free/changes.go`, `opened/match.go`, `free-stages.yaml`. In part: `run.go`, `ask.go`, `next.go`, `state.go`, `gates.go`, `opened.go`, `changes/changes.go`, `changes_test.go`, `stub_test.go`, `run_test.go`, `START.md`, the performer rows, `part_*` rows, TESTING.md. By search only: RULES.md, the craft pages, `mechanisms.json`.
- Read as attached: the witness tails of both builders. Not attached: their `similar:` and `friction:` lines, so those are not judged.
- Scratch: `/tmp/claude-0/s/837433207771/scratchpad/t-11081DCK-1` (`eq.py`, `fix2.py`, `critic_trap_test.go`, `mut.sh`). Neither repository was touched, apart from this file.
- Control, untouched copy: `ok factory/tools/free 17.398s`, `ok factory/tools/changes 0.617s`, `ok factory/tools/rows 0.074s`. With F1 to F3: `18.705s`, `0.711s`, `0.100s`, all ok.
- Probe, the trap case (`TestCriticTrap`, live, `work_checked`; tracked `tests/old/` deleted; the plan names `tests`, `tests/old/**`, `tests/old/a_test.go`, `reports/`): PASS. One question, at `free_final`, with exactly `tests/old/a_test.go (deleted)` and `tests/old/b_test.go (deleted)`; `undo` with nothing undone asks again; after `keep`, `state: done` and the list `reports/last.md`, `tests/new_test.go`.
- Mutants, by `mutate_once.py --root` on a scratch git tree, control green before each, tree clean after:
  1. `c.Stands() &&` out of `madeHere`, `TestCriticTrap`: `outcome: killed` (`questions []`).
  2. `(c.Stands() || h == c.Hash)` out of `answered`, `TestOutputsAreNotAsked`: `outcome: invalid` (no test ran; my reading: `h` is left unused and the package does not compile). The cap of three was reached, so not repeated. By reading: the test keeps `gone/old.txt` under the hash `x` and wants it in `left`.
  3. The guard out of `changes`, `TestExitUnattended`: `outcome: killed`.
- The repository's write hook refused two `git add` commands (one with `-A`, one with a path held in a shell variable) that it took for the main checkout. With the scratch path written out it let the command through. Nothing was staged in the main checkout.
