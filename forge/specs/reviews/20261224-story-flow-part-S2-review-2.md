# Re-review: part S2 of the story flow, revision r3 (t-11008CWD)

Read at e3787575 (fix diff 4b37c084..e3787575). Code read at `origin/w/story-flow` = 70f772a5. Nothing was built or run. "S2:n" is a line of the part file.

## Verdict

- part S2: fit_with_fixes -- all fifteen findings are fixed; five text fixes remain (X1 to X5), wording below. None needs a ruling. X1 should be in before step 2 is dispatched
- N1: fit_with_fixes -- X1, X4
- the `exit check` verb: fit_with_fixes -- X2
- N2: fit_with_fixes -- X3, X5
- N3: fit -- unchanged
- N4: fit_with_fixes -- X3
- the move to the later file: fit -- no thin node lost a text it needs

## 1. The first verdict, finding by finding

| finding | state |
|---|---|
| B1 unread record | fixed: S2:116, 118, 124, 129, 165, 235; equal to Q17 and S1-4 |
| B2 `IsFinal`, empty `required` | fixed: S2:103, 107; equal to Q16 and S1-1 |
| B3 the five rows | fixed: S2:72; `debt` and `protects` match X1 on the branch word for word |
| B4 place and words of a mirrored row | fixed: S2:161, 162, test at S2:167; S1-2 says the same |
| B5 reply numbers | fixed otherwise (own key `bug_answer`, not a union): holds, it is Q25; `consumed` reads both keys, test at S2:188 |
| F1 diagnostics, `met` | fixed: S2:104, 105, 111, 116 |
| F2 `part_why_gate` | fixed: S2:114; S1 enters it at step 2 |
| F3 (a) to (d) | fixed: S2:177, 179, 180 |
| F4 (Q4) | fixed: S2:129, 167 |
| F5 (Q10) | fixed: S2:96, 100, 155 |
| F6 (Q6) | fixed: later file N6; S2:211, 254 |
| F7 (Q5) | fixed: later file N11 |
| F8 | fixed: S2:211; the rows `gate:X1` and `gate:X7` exist in `forge/mechanisms.json` |
| F9 | fixed: S2:182; S1-5 leaves the slot's content to N4 |
| F10 | fixed: S2:264 |
| section 7, five `otherwise` rows | fixed: S2:234 to 238 |

Other reviews: S1 B3 fixed (S2:114, 163, 183); C N3 fixed; P F12 fixed (later N6, N10); D F14 taken in half: X1.

## 2. Fixes

**X1 (Q26; S2:111, 112, 122, 129, 256). Does not block: the seams file wins, but the part file still says the opposite.** Input: a story's `save.json` with a `verdict` and `"path": []`. By S2:256 T4 passes it; by Q26 it is a problem.

One premise is wrong and must not enter the message. S2:256 says `pathLine` then returns before the journal's end. `save.go::pathSteps` adds a step "other: across the request" for handed pages no step named, and S1-4 hands it the `craft` ids. So an empty `path` still gives one step, and the end is written. Q26 stands as ruled; what is lost is the record of the stages led and the gap. The Architect may correct the reason in Q24, Q26 and D-1.

- S2:111, replace "For a story whose exit is T4 it adds `noVerdict`." by:

> For a story whose exit is T4 it adds `noVerdict` and `noStoryRow`.

- S2:112, replace "and the gate asks for no plan id, as a story has no plan." by:

> and the gate asks for no plan id, as a story has no plan. A `path` with no row whose `action` is `story` is a problem of `exitProblems`, returned and then a dead end as any other (Q26). `gateSave` does not change, so a free request's empty `path` passes as today.

- S2:120, add after "`exitProblems` for a story.":

> Beside it stands `noStoryRow(doc, name)`, called by `exitProblems` alone: "`path` of `<name>` has no row with `action` `story`; way out: write the one row {\"action\": \"story\", \"steps\": [the stages led], \"pages\": [the craft pages you opened], \"gap\": \"none\"}". It says nothing when `save.json` does not read or `path` is no list: those are `gateSave`'s problems.

- S2:129, replace "a `save.json` with Q24's `path` row passes T4" by:

> a `save.json` with Q24's `path` row passes; with `path` `[]`, or with rows of other actions only, it is returned, then a dead end, never `done`; a free request's `path` `[]` passes as today

- S2:256, replace the paragraph by:

> r3's question 1 is ruled: `exitProblems` names a missing `story` row (seams file, Q26), in N1.

- S2:53 and 60: about 5 lines more, code and test each (estimate, not verified).

**X2 (Q17; S2:136). Does not block.** Input: the step in flight is `report`, the record is damaged. `ExitCheck` calls `problems(st, k)`, which at `report` reads `save.json` alone, so it prints "nothing is missing", code 0; then `next` refuses, since S1-4 opens the record first. Q17 says code 2. Add after "so the report's step shows T4's.":

> It opens the record first at every stage, `report` included, as `next` does: one that does not open is the refusal of N1, code 2.

**X3 (Q7, Q25; S2:158, 181). Does not block.** S2:158 promises that S1-4's files are not opened again, but neither part gives the hooks' signatures, and nobody is named to put `r.bugs` into the `extra` map that `next.go::hand` builds. An empty hook that returns nothing would have to be reopened at step 3. Add to S2:158:

> Their forms, fixed at step 2: `mirror(s, rec, out) error`, which prints its one line to `out`; `bugDoor(s, rec) (string, error)`; `(r *runner) bugReplies(st leadStage) (string, error)`, whose text fills the slot `open_bug`. The runner's field `bugs` is there too, and `hand` adds `bug_answer` to `extra` when it is not empty. What step 3 still opens is what N4 names: `free.go` (the flag, `Usage`) and, in `ask.go`, `ask`, `partition`, `openNums`, `saidNext`, `readQuestion` and `consumed`.

**X4 (S2:129). Does not block.** "three hand-outs: again after the cut, the return, the dead end" counts the dead end, which hands nothing. By `next.go` the three are the first, the cut and the return. Replace the bracket by:

> (a missing `save.json` gives three hand-outs, the first, the one after the cut and the return; then the dead end)

**X5 (seam with D-1; S2:167). Does not block step 2; it would stop step 3.** D-1's second test (part D, line 95), built at step 2, holds the record byte-equal over the report's end. From step 3 `mirror` writes an `exits` row for the report's `gate` row, so that test turns red. Add to S2:167:

> From this step D-1's test of the report's end holds that the record gains the one `exits` row of `report` and nothing else.

Part D, line 95, takes the same: "the record file is byte-equal before and after (from step 3: but for the one `exits` row of `report`)". Owner: the Architect, in this round.

## 3. Seams

- Q16, Q17, Q25: agree with S1-1 and S1-4, but for X2.
- Q26: X1.
- Q21: nothing in the thin part contradicts it. S2.1 reads presence alone, `trace.go` gives diagnostics only, the later N5 states the rule. The thin check of `quote` is P2's.
- S1 r3, shared names: `Family`, `Check`, `IsFinal`, `notLed`, `deadEnd` with the group, `AddTool` beside `Add`, the fields of `questions` and `exits`, `part_why_gate` (step 2), `part_ask_bug` (step 4; live and comparison, not night), the three places of `mirror`: equal. Open: X3.
- P2: starts after N2 and leaves its functions as found; fixture form equal.

## 4. Standing lines

- new decisions nobody ruled: none found. The refusal of `--bug` beside `--ban` and the words of `saidNext` are the review's.
- one road: fit -- branches hang on the story's stage type; `story` in X1 is a word of the file's form, ruled by Q24.
- otherwise: fit -- tried: `path` no list, `save.json` torn, a second row beside `story` (passes), a reply beside an answer turn, a record damaged at `report` (X2).
- VARIETY: fit -- an unknown is refused or returned, never a pass.
- factory node answers: fit -- S2:224 to 228 cover the thin nodes.
- DUPLICATION AND CONSISTENCY: none found: `noVerdict` and `noStoryRow` read against `wordProblems` and `pathProblems`.
- CODE QUALITY: fit -- a plan; nothing to measure.
- tests: fit_with_fixes -- X1, X4, X5.
- class completeness: unread record walked at `next`, `ask`, `gate`, `handCut`, `exit check` (X2 found there); T4's fields walked: `answer`, `verdict`, `path`.

probe: none -- a plan gate, no code.

## Trail

- Whole: the part file, its later file, the first verdict, the seams file, part S1. By grep: parts C, D, P; D-1 and P2 read as sections.
- Script: each nonblank line of r2's N5 to N13 looked up in the later file: five differ, all in N6 and N10, all from F6 or P's F12; N5 and N11 only gained lines.
- Branch code: `next.go`; `run.go` from `overGate` on; in part `ask.go`, `gates.go`, `save.go`, `state.go`, `trace.go`, `record/edit.go`, `record/story.go`; `exit_check/{check,result,predicates}.go`; `gate-rules.yaml`; `forge/mechanisms.json` by grep.
- Not checked: line estimates; the other parts' own findings.

part S2: fit_with_fixes
