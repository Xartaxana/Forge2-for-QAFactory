# The dashboard and the spend on the one road

## Why

The walk of 1.1.0 (23.12.2026) ended two requests in two harnesses. On both pages: "0 stages, 0 launches", every model request under "general chat", the columns Launches, Launch time and Second sum empty; `factory free status` prints `spend: unknown` for every request. The reason: these figures come from the journal's `stage_session` events, and the only writer of them, the stage runner, left with PR 137. The owner's word: less code (W-688IMT, W-699IMT).

## What to build

1. **A stage's work is found by time.** The request's own record `.light-factory/free/<id>/stages.jsonl` says when a stage was handed out (`stage_start`) and when it ended (the request's next `gate`, `gate_return`, `waiting`, `stage_start` or `done` row, whichever comes first). A model request of the request's sessions, the chat's own or a subagent's, whose time lies in that window belongs to that stage; any other stays `general chat`. The rule knows no harness.
2. **A stage's time** is the sum of its windows. It is known in every harness, a transcript or not, and the page shows it there too. A window with no end (the stage still runs, or was dropped) has no time and says so.
3. The view "By request and stage" has one row per stage with: stage, times handed out, subagents, model requests, tokens, active time, stage time, list price, data. A stage of a harness with no transcript shows its stage time and handed-out count, and unknown for the rest.
4. **What left with the runner leaves here too:** the `stage_session` events' reader and everything only it feeds: `journal.Stage`, `Account.Stages`, `Used`, `Spend`, `SumLaunches`, `firstUnscoped`, `Tokens` if nobody else reads it, the launch units of `capture.go` (`stageUnit`, `verdict`, `kindDiffs`, `skippedKinds`, `money`, `promptTierGuess`, `unknownCompared` and the like), the columns Launches, Launch time, Second sum, the "0 launches" figures, their data rows and their tests. An old journal line of that kind stays readable: it is skipped, never counted as an invalid line and never an error.
5. `factory free status`: the line `spend: ...` goes. In its place one line that names the page: `cost: see .light-factory/dashboard/index.html (factory dashboard page builds it again)`.
6. Whatever a host profile holds only for launches' counts (a usage scope, a usage source of a result line) goes with it, if nothing else reads it.

## Rulings

- No second way to bind a request to a stage (no subagent name matching, no brief path search).
- A stage row that cannot be read, or a record folder that is gone: the request's requests stay under `general chat`, and the page says the record is unreadable. Never an error of the page.
- Two requests in one session never share a window: each window belongs to its own request's record.
- A subagent's request after the window's end (it ran on past the gate) is `general chat`; nothing is stretched.
- No new file format, no new journal event, no new setting.
- Less code is part of the result: the diff without tests must remove more than it adds.

## Checks

- One table-driven test of the window rule: inside, before, after, between two stages, the same stage handed out twice, an open window, a record that is missing.
- One test of the page for a harness with a transcript and one for a harness with none.
- The pages of the two finished projects, built with the new program into copies: `C:/QAFactory/mybooks-runs/walk11-claude` and `walk11-codex` (copy the folder to your scratch first; never write in the originals). The stage rows' sum equals the request's sum; the hand-back quotes the "By request and stage" rows of both.
- An old 1.0.0 record: `C:/QAFactory/mybooks-runs/roads2-led` or a sibling with `stage_session` lines opens without an error.

## Answers RULES.md asks for

- project differs: nothing here reads the project; the record and the times are the factory's own, and a harness with no readable transcript still gets its stages and their times.
- free agent: it sees no such page; the page reads files already written, so a request's work costs nothing more.

## Fix round 1 (review 20261223-page-on-one-road-review.md, rulings of the Lead)

Invariant over all of it: an unknown is never shown as a known 0 (AR-27, AR-28).

- F1: a record of version 1.0.0 (its `stages.jsonl` holds a `stage_session` row) adds one Unmeasured unit to its request: `launches of version 1.0.0 are not read`. No reader of their counts comes back.
- F2: a stage with no model request and no unit reads unknown, `no model request found in its hand-outs`, and its sum is not compared. The label of a session's rows by the journal stays as it is: a stage worked in two sessions shows what was found, a known limit, named in the code's comment.
- F3: a window row earlier than the window row before it makes the record unreadable: `rows out of time order`.
- F4: the unreadable record's error stays on the Span; the requests card and the Sum's Handed out and Stage time print `unknown`.
- F5: the subagent count goes through `partly`, as `count` does.
- F6: test rows for a window row with no time and a `stage_start` with no stage; one row each for F1, F2, F3; the two old comments.
- F7: all four items go, the 1.0.0 branch of `free status` timing too: an old record prints the waiting time only.
- F8: one function in `journal` reads and parses a request's stage record with its bound; the free road and the page both call it. If the free road's error texts would have to change for it, stop there, keep them, and say so.
- Estimate: 40 added lines without tests; the node's total still removes more than it adds.

# Second node: the launch limits' table leaves

`factory/data/launches.yaml` holds tokens, wall, turns, tools and stand rights of a launch per story stage. Code only checks its form; nothing reads a value, and nothing will: the factory launches nothing (D-89IMT).

1. Out: the file, its row in `package.go::bindings`, `walk_data.go`'s launch part (`launch`, `walkLaunches`, `checkLaunches`, `checkDeclaration`, `validTools`), `launchable`, the `launch_at` field of assignments with its expansion and check, the parameter `preview` of `checkPlanData` if it is left with no use, their tests and test rows, the row of `forge/mechanisms.json`.
2. What stands: every stage of `stages.yaml` has its assignment (kind `performer`, that stage). If only `checkLaunches` said it, one short check says it now, with one test row.
3. An assignment row whose kind existed only to be launched and that no code renders: name it in the hand-back with the search that shows it, do not remove it (the story flow may brief it).
4. The diff only removes, but for item 2.
