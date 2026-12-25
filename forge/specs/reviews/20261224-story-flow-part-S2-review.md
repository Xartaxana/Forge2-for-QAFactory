# Plan gate: part S2 of the story flow, revision r2 (t-10998CWD)

Read at a3bc204a. Code read at `origin/w/story-flow` = 70f772a5 (`free:run.go` = `factory/tools/free/run.go`, and so on). Nothing was built or run.

## Verdict

- part S2: blocker -- five text fixes (B1 to B5), all inside N1, N2 and N4; no ruling and no architecture has to change. `failure_class: capability`
- N1: blocker -- B1, B2, B3
- the `exit check` verb: fit_with_fixes -- F1
- N2: blocker -- B4
- N3: fit -- `rows/schema.go::addEmpty` takes a second kind for a section
- N4: blocker -- B5
- N5 to N13: fit_with_fixes -- only N6 and N11 differ from section 9 (F6, F7)

## 1. The five items

1. N1, N6: done as ruled. T4 for `report`, no G6, `verdict` owed, dead end after T4, group edge moved to N12. The `verdict` line sits in `exitProblems` through a shared `noVerdict`, not in `wordProblems`: done otherwise, and it holds.
2. N2, N10: done as ruled; the stage and group of a tool's row are not said (B4).
3. `Input`, signature, map, verb: done as ruled; `Answered` is overtaken by Q10 (F5).
4. N5, N8: done as ruled.
5. Forks, section 7: done as ruled.

## 2. Findings that block

**B1. An unreadable record: S1 and S2 rule opposite behaviour inside one change.** N1's edge: "a problem naming `factory record load --task <id>`, then a dead end". S1 section 7: "a damaged record: `next` stops with the refusal, no brief". S2's road cannot run: a problem goes to `giveBack` -> `sendBack` -> `r.brief` (`free:run.go`, `free:next.go`), and S1's `storyText` fills `record` with live-row counts, so the return's brief needs the record that does not open. `handCut` reads it earlier still. Replace the edge:

> The record cannot be read: `next` stops with the refusal, which names the file and `factory record load --task <id>`; no row, no return, no brief, since the return's brief is itself made from the record. `next` can be run again; `factory free resume --task <id> --choice stop` still ends the request. `exit check` ends with code 2. Invariant: a gate never passes on what it could not read.

In the tests, "an unreadable record" becomes "an unreadable record: `next` refuses, the rows file is byte-equal, no brief".

**B2. `IsFinal` and S1-1's condition contradict.** S1-1: `Check` answers "Cannot resolve the stage" for an empty list "only when `snapshot.IsFinal(stage)` is false". N1 redefines `IsFinal` as the last stage that requires a section, so `IsFinal("report")` is false and an empty `required` is refused exactly where S1-1 meant to accept it. Add to N1, at `check.go::Check`:

> This replaces S1-1's condition on `IsFinal` in `check.go`: `Required(stage) == nil` is an unknown stage, a non-nil empty list owes nothing. That only the last stage may have an empty list is checked by the reader of `stages.yaml` (S1-1), not here.

**B3. The five gate rows as listed are refused by their own reader.** `due.go::problems` refuses a row with a blank `protects` or `origin`; N1 lists neither, and `debt` is only described. Replace "`debt` says what the next stage would miss, `door`: ..." by:

> On all five rows `debt` and `protects` are X1's on the branch, word for word ("Each required section needs a live row from this stage or a declared empty outcome."; "the next stage reads data that exists"); `door`: "Add the missing row, or the section's empty word where this brief lists one."; `origin`: "story flow S2 N1; X1". T1 to T5 keep their `debt` and `door`, since S1-5's slot `exit` prints T4's at `report`; only `implied` leaves their rows.

(The old door offers an empty outcome for every section; `sources` and `requirements` have `never` rows.)

**B4. N2 does not say which stage and group a mirrored row gets, nor how `exits.verdict` is chosen.** `AddTool` takes both, and S1-2 refuses a missing group on a grouped stage and a group elsewhere. A question file keeps `stage` but no group. When `next` was cut between the `gate` row and the mirror, the next `mirror` runs with no step in flight. No verdict word is mapped; ban, changes and list questions have no `form`. Add to `mirror`:

> An `exits` row takes the stage and the group of its `gate` row. A question's row takes the question's stage and the `group_name` of the last `stage_start` of that stage. A reply or a carry takes those of the last `stage_start` row, in flight or not. `verdict` is `met` when the `gate` row's `problems` are empty, else `stopped`; `went_on` is written only from N7 on. `returns` counts the `gate_return` rows of that stage and group since its previous `gate` row; `rounds` is "0" and `critic` `none` until N8. `form` is `bug` for a `--bug` question and `question` for every other one the thin pass has, the permission, the changes and the list included. An empty list field is left out, since the record refuses an empty list.

Test to add: a `next` cut between the `gate` row and the mirror, in group 2, gives an `exits` row of `tests` and group 2 on the next `next`.

**B5. N4: the reply numbers overwrite an answer turn's.** N4 sends them "as `answer` through the extra fields of `startRow`"; S1-4 merges `extra` into the row, and `startRow` already sets `answer` from `r.answers`. Input, live mode: an ordinary question 1 and a `--bug` question 2 are both answered before `next`. `answerTurn` sets `r.answers = [1]` and calls `brief`; `bugReplies` adds 2; the merge leaves `answer: [2]`. `consumed(1)` is false, so the next `next` runs the same answer turn again (a whole step). Replace from "the numbers go as `answer`" to "to the old worker":

> `bugReplies` keeps the numbers in a runner field of its own, `r.bugs`; `startRow` writes `answer` as the union of `r.answers` and `r.bugs`. They never enter `r.answers`: `hand` reads that as an answer turn and sends the brief to the old worker.

Test to add: an ordinary and a `--bug` question answered together: one answer turn, both numbers in its row, neither handed again.

## 3. Findings that do not block

- **F1. The way of "Seen, not owed", and who sets `met`** (N1, verb). `problems` returns lists of debts only; `giveBack` and `ExitCheck` need the diagnostics too. No code on the branch ever sets `Verdict` to `met` (`result.go` only reads it). Add: "`storyProblems` returns the problems and, apart, the diagnostics; `exitProblems` keeps the latter in `r.seen`, which `giveBack` and `ExitCheck` print. `Check` sets `met` when there is no debt and no unknown. `ExitCode`, `Unreadable` and the JSON tags of `result.go` go when their last caller goes. `leavesFilled` compares stage and group with `in`."
- **F2. `part_why_gate`** (N1). `RenderBrief` refuses an unfilled slot, so the conditional part cannot stand in `text`. Say: "`text`: 'after one return this is still missing or wrong: %(problems)s'; `lines[0]`: '; groups of checks not led: %(groups)s', rendered and appended when `r.notLed` names any." S1-5 still calls the row `part_dead_end_story`; Q7's name wins.
- **F3. N4, four small guesses.** (a) "every door the leader prints": say "`next.go::hand`, after its door, and `ask.go::park`, after its questions; through `knowledge.Redacted`". (b) `--bug` with `--ban`: "refused together: a permission does hold work". (c) `saidNext`'s "goes into the next brief" is false while `report` is in flight; use "recorded; it goes into the next brief, or, when none follows, it is named at the end". (d) `free.go::Usage` gains `[--bug]`.
- **F4. Q4 is missing.** Add to the tests of N1 and N2: "fixture rows of `runs`, `evidence` and `results` have P2's form (a saved file per run), so that P2 refuses none at step 4."
- **F5. Q10.** In N1, the comment of `Answered` becomes "by a `questions` id or `answer:<task>/<n>`; entered with the first later predicate that reads it"; "`Answered` by N2" goes; "the two functions answer an error and no" becomes "`Hash` answers an error". In N2, "; `Input.Answered` reads this" goes.
- **F6. Q6.** N6's "Rows in the same form", its count paragraph, section 5's "later section 9, question 1" and section 9's "Question 1": replace all by "One row per predicate with a cell `stages`, about 37 rows against the ceiling of 50 (seams file, Q6); N6 is redrafted on this form. G1 to G5 and the rule for their ids do not change."
- **F7. Q5.** Add to N11: "A check written into a group after that group's last hand-out leads the group again, once; one that comes later is named in the report as not run." (S1-4 builds the repeat in the thin pass, without "once": S1's draft.)
- **F8. Register the rows.** `size_ratchet.py` counts each gate row as `gate:<id>`. Section 5 names `mechanisms.json` with no action. Add: "step 2 puts `gate:G1` to `gate:G5` there in place of `gate:X1` and `gate:X7`, and mends the text of the `gate-rules.yaml` row."
- **F9. The slot `open_bug`.** S1-5 fills it with the open and the newly answered questions, N4 with replies, and open ones only at the report. Add to N4: "the slot holds the new replies at every stage, the open questions at the last stage alone."
- **F10. Section 10, last bullet, is out of date.** Replace by: "Checked at 70f772a5: `exit_check`, `record`, `pages_check`, `gate-rules.yaml`, `run.go` and `next.go` are the same as at 779925c7; X1, X7, `implied`, `debt` and `door` are there."

## 4. Section 9 of the seams file

Q6: differs, F6. Q7: conforms (rows, comparison mode, empty hooks at step 2). Q8: conforms, with B2. Q10: differs, F5. Q4: silent, F4. Q5: silent, F7. Q9: conforms (N5 keeps an unknown word; closed lists stay only where code writes). The rest: nothing of S2.

## 5. Thin nodes: the named risks

- **T4 for `report`:** holds. `predicate` finds the row by id, `Gates[save_form]` ignores the stage, `ownFile` gives `save.json`. With no `plan.json`, `wordProblems` adds no `verdict` line, so `noVerdict` is not doubled. The order is: handed again (cut), return, dead end; the test should expect three hand-outs for a missing `save.json`.
- **A tool's rows at load:** holds. `checkItem`, `writerDoor` through `body`, and `Stale` are the refusing places, and all are named; so are `revision` and `liveSet`.
- **Dead end after the return:** holds. The `gate` row, then `dead_end` or `stopped`; `overGate` repeats `left`. After `retry` the step again gets one return, as the free planner does.
- **Dead end in a group:** holds with S1's `notLed`, `group` on the row and `lead`.
- **GateRule premise:** holds: `debt` and `door` are in the merged struct and rows; main alone dropped them.

## 6. Seams

- Gate function against S1-4: same functions and split; breaks are B1, B2, B5.
- Writers against S1-2: `AddTool(s, request, stage, group, batch)` matches `Add(s, id, stage, group, batch)`; the fields of `questions` and `exits` are equal in S1-6. S1's `questions` optional at `sources` agrees with N2.
- R8: names and placements of C.1 to C.5, P.1 to P.4, D.1, D.2 agree with the four drafts. "P at three stages, 12" is 10 by P4's table (P.3 and P.4 stand at two); it goes with F6.

## 7. RULES.md and the standing lines

- one road: fit -- every branch hangs on the story's stage type or a data row; no language, project, case or stage id reaches shared code.
- factory node answers: fit_with_fixes -- `project differs:`, `free agent:` and `harness:` stand once for the part, not per node; they cover N1 to N4.
- otherwise: fit_with_fixes -- tried: a section with a `never` row (B3); an unread record (B1); a question of a kind not listed (B4); a reply when no brief follows (F3); `--bug` beside `--ban` (F3); an unknown reason or cause (kept); a mode outside three (refused at the start). Add the first five to section 6's table.
- VARIETY: fit -- an unknown is returned, then asked; never a pass.
- Refusals and doors: fit_with_fixes -- B3's door.
- Continuity, producer and reader: fit_with_fixes -- `Answered` has a reader line and no thin reader (F5).
- Minimal code: fit -- of the growth from 195 to 395 lines, `Input` (R8), T4 (R1), the load of tool rows (R6), the verb (R5) and `liveSet` (section 4) are ruled. Not asked for: `Answered` (F5) and "Seen, not owed", a few lines, worth keeping since the trace is no gate. The estimate itself: not checked.
- DUPLICATION AND CONSISTENCY: none found: `sees`, `Family`, `noVerdict`, `AddTool` compared by reading with `owns`, `RuleFor`, `wordProblems`, `Add`; each extends or replaces the existing one.
- CODE QUALITY: fit_with_fixes -- F1's dead code.
- tests: fit_with_fixes -- a row per behaviour in every thin node; add those of B1, B4, B5.
- invariants: AR-19, AR-23, AR-24 are named; N2 walks both twins, write and load.
- class completeness: axes walked: absent, unreadable, cut, grouped, late, two at once, live and comparison and night. Neighbours: S1-1, S1-4, S1-5, P4, C7, D-7. Left to S1's draft: F2's row name, F7.

## Spot-checks

- "Main has no X1, X7, implied, debt, door": true: grep of main's `gate-rules.yaml` and `due.go` gave T1 to T5 only; control: the same grep on the branch gave all.
- "`IsFinal` is read by `trace.go` alone": true, two call sites; control: its definition was hit.
- `changes.Change` exists: `tools/changes/changes.go`.
- Not checked: line estimates, times and prices; whether `exit_check` importing `changes` compiles; owner's words in the registry.

probe: none -- a plan gate, no code.

## Trail

- Whole: the draft, the seams file, S1's draft; code: `run.go`, `next.go`, `ask.go`, `due.go`, `exit_check` without its tests, `record/{edit,fields,history,story,storage,contract,files,trace}.go`, `exit_cli.go`, `assignments.go`, the stage, gate, empty-outcome and free-stage tables.
- In part: `state.go`, `gates.go`, `free.go`, `changes.go`, `save.go`, `schema.go`, `record-schema.yaml`, `record_test.go`, `RULES.md`, the frame, the second seams review; drafts P, C, D and `forge/FACTORY.md` by grep. The first seams review was not opened.
- `git diff --stat 779925c7 origin/w/story-flow -- <story paths>`: 8 files, all in `free` or `rows/testdata`; `ask.go` 6 lines, `gates.go` 5 (the `verdict` line), `free.go` 32, `state.go` 28.
- `git merge-base --is-ancestor df0f884f origin/w/story-flow`: yes, main's removal of the story code is merged and the branch kept its own files.
