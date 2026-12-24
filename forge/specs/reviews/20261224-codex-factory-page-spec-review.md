# Plan review: the Codex price and the Factory page (t-10929IMT)

Base read: the working tree at 3c980367, `git status --porcelain factory` empty. Real data: 46 Codex session files; 60 `stages.jsonl` files (37 distinct requests). No text of them is copied here.

20261224-codex-price-spec: blocker -- 4 blocking (C1-C4), failure_class: spec; each has its fix text, buildable once they are in
20261224-factory-page-spec: blocker -- 4 blocking (F1-F4), failure_class: spec; each has its fix text, buildable once they are in

## Findings, Codex price

C1. **Blocks. A price too low with no word.** N2.2 counts children against spawns, but not every child was spawned. One of the 28 child files is a reviewer the harness started itself (`source.subagent.other`, session ...214b: 0 spawn calls, 1 child). In a session with one such child and one missing agent file, 1 spawn = 1 child and nothing is said.
Fix, N1.6: "Transcript field `child_depth`, a dotted path in the child's first record (Codex: `payload.source.subagent.thread_spawn.depth`); `Child.Depth` is its value, 0 when absent." N2.2: "Only a child with `Depth` 1 or more answers a spawn; one with 0 is counted and priced and answers none." True of all 27 spawned children.

C2. **Blocks. No person's message would be found.** `transcript.go::marked` compares `person_origin` itself (`fmt.Sprint(v) != Origin.Equals`), not through `holds`. A list prints as `[user.text]`, so all 28 person messages read as the harness's: chat after a request's end stays charged to it, and the waits read 0.
Fix, replace N1.2: "`marked`: `person_origin` holds when the value, or any item of a list value, reads as `equals`. `Neutral.holds` is unchanged." Then drop both `not_person` pairs from N3: `person_origin` alone parts 28 from 46, and a message of mixed kinds stays the person's. Leaving `holds` alone also keeps a list from passing `price_neutral` because one item fits.

C3. **Blocks. Active time comes out about 28 % short, and "Top tools" is empty.** Codex writes the call before the usage record of the same request (function_call directly before it 214 times). `capture.go::records` puts that call on the timeline, so `Prev` is the request's own call and the interval is milliseconds. With the page's 120 s cap over the 46 files: 11,234 s as specified, 15,523 s without this. `Request.Tools` stays empty too, since the usage record holds no block.
Fix, new N1 item: "When `content` is one object, a call read outside a usage record waits for the file's next request: its name joins that request's `Tools`, its `ToolAt` becomes that request's `at`. A call with no request after it keeps its own time." Claude Code's list form never enters it.

C4. **Blocks N1.4 only. The service tier was never seen with another value.** The page's faster rates for the same models are at least double (16/80 against 8/40), and 44 of 48 settings records name no tier. "A path never seen is no gap" is then a silent default.
Fix: "Before the build, one short Codex run with the fast tier on. Write in Measured which record names it, and whether a child's file does. If it is recorded, build `price_sticky` on that record. If not, drop the field and the Cost tab says once: 'the harness does not record the service tier; Standard is assumed'."

C5. Fix before merge. `unpriced` needs no counter. Fix, N1.5: "A record that holds a pair makes the next request (the last, when none follows) `incomplete: <field>=<value>`, by the same waiting state as C3." Add `image_generation_call` and the top-level record type `compacted` to its rows. Neither stands in the 46 files, so whether their cost reaches a usage record is an estimate, not verified.

C6. Fix before merge. `transcript.go::blocks` is also read by `incomplete` (`item_type`). With objects allowed, a Claude `iterations` that is one object of type "message" turns from a gap into a pass. Fix, N1.1: "only `tools` and `holdsPrinted` take one object as one block; `incomplete` and `textOf` keep lists."

C7. Fix before merge. N1.6 is silent on a main file with no root id (an older version) or an unreadable first record: its children are unknown and nothing says so. Fix: "The file found is then the main one, with one child whose `Why` is 'unknown: no root id in the first record'." The existing `nameless` road prints it. Two files for the root id: `ambiguous: <n>`, as today.

C8. Fix before merge. "Refused at load beside the check of `kinds`": there is no such check at load. It is `profile_check_test.go::Transcript.check`, a package test. Fix: "refused by `Transcript.check` in `profile_check_test.go`", for `in_includes` and for `root` beside `children`.

C9. Fix before merge. `server_tools` names a path that does not exist, only to silence "profile names no server_tools". Fix: "`request`: no gap for an absent `server_tools` when the form has `unpriced`", and drop the row.

C10. Fix before merge. A `printed:` id would read every Codex file whole (25 MB here) and answer "session not found", though shell calls (`custom_tool_call`, 783) are never looked at. Fix, Edges: "a profile with `root` answers a printed id at once: 'unknown: printed ids are not searched'."

C11. Fix before merge. Drop the "last written before" rule: the 46 first lines are 1 MB, read in 4 ms.

C12. Fix before merge. N2.1: a child with an unread line and no request has no "first request's time". Fix: "its label is '', so every request of the session carries the word." Readers to name: `transcript_test.go:129` pins the old word "no rollout read (N8)".

Fields: `root`, `in_includes` needed; `price_sticky` only if C4 finds the record; `unpriced` with no count of its own; `not_person` and `server_tools` rows not needed; `child_depth` added by C1.

## Findings, Factory page

F1. **Blocks. One problem counted twice, and called "let through" when it was stopped.** In `run.go::planLeft` a plan that fails twice writes a `gate` row with the problems, then `dead_end` (or `stopped`) with the same problems in `why`. Three problems give "Let through 3" in red plus "Stopped 1", and nothing was let through. A dropped knowledge id also stands twice: in `gate.problems` and in `knowledge_dropped.problem`.

F2. **Blocks. A problem fixed later still counts.** A stage may be gated again after an answer; the end print skips the earlier debts (`state.go::judgedAgain`). The spec does not.
Fix for F1 and F2, the table row "let through": "`problems` of the LAST `gate` row of each stage and group. Not counted: a gate row followed by `dead_end` or `stopped` of that stage before any later `stage_start`; a text that a `knowledge_dropped` row holds. Plus each `debt` whose `problem` stands in no `gate` row of its stage and group." Tests: a plan failed twice; a dropped id; a stage gated twice.

F3. **Blocks. "Started again" is wrong on real records.** The rule finds 13 rows; 5 are true. The other 8 are checkers of version 1.0.0, whose rows have no `page` and whose launches end with `stage_session`. Also, a `resumed` row has no `group`, so "`resumed` of that stage and group" never matches a checker. The writer already marks the case (`next.go::startRow`, `cut: true`), and all 5 true rows carry it.
Fix: "started again | `stage_start` with `cut` true | the stage's name only." No look-back; pages, answers and returns need no exception.

F4. **Blocks. One stop counted twice or three times.** After a dead end the person's "stop" writes `stopped` too, and `save.go::closeEnded` writes a `save_note` `path` just before it.
Fix: "`stopped` is not counted when the last state row before it is `dead_end`; a `save_note` `path` directly before a `stopped` row is part of the stop." All 4 real `stopped` rows are the person's own stop while a stage ran.

F5. Fix before merge. No `stage` on `knowledge_dropped`, `knowledge_not_written`, `save_note`, nor on a `stopped` written while a stage ran (4 of 4). Fix: "Stage: `knowledge_dropped` takes the gate row's before it; `stopped` with none, the last `stage_start`'s; the savers' rows show 'after the stages'." Show `place` after `reason` for `knowledge_not_written`, as `state.go::placeOf` does.

F6. Fix before merge. "Marathon agents" gives a low count with no word when some agent files are unread. Fix: "through `partly`, with the unmeasured lines of the tab; 'not measured' only when no subagent row is there. On All a file counts whole, on a request's tab by that request's rows, so All may exceed the tabs. The longest is named by the stage holding most of its requests, with its price (`b.price`), as the old card had."

F7. Fix before merge. Taking out everything in backticks joins different reasons: `gates.go:576` writes "needs `<field>`", and only that field tells them apart. Fix: "a backticked word of lower-case letters, digits and `_` stays."

F8. Fix before merge. One read: `capture.go::windows` already reads these rows. Fix: "`Span` keeps the rows and the line of a torn record; `factoryPage` reads them there. Rows out of time order are not unreadable here; a row with no time shows 'unknown' and sorts last."

F9. Fix before merge. Tab labels: a request with no plan (each project setup) would read "<ticket> · not recorded". Fix: "with `onboard` true in its `start` row the name is 'project setup'."

F10. Fix before merge. Both real `debt` rows say the changed files could not be shown, for want of a starting point. Nothing unfinished was let through. Fix: name the card and kind "Let through with a gap".

F11. Fix before merge. The two proof runs hold one `gate_return` each and no other kind of the table. Fix, Proof: add `upd-1.2.0/work/upd` (`cut`, `stopped`), `walk11-codex` (`debt`, `knowledge_not_written`), `roads1-launched` (version 1.0.0). No real record has a gate problem, `dead_end`, `save_note` or `knowledge_dropped`: tests only. `page_test.go:561` pins the placeholder.

F12. Fix before merge, the spec's text. "No request records findings about the factory today" is too wide. `collect/paths` holds a gap word per step (no page, partial, ...; 81 steps, one gap set) and `collect/doubt` the planner's doubts. Also recorded and not shown: `carried` (11 rows: work went on without an answer) and hand-outs per request for the old "retries n of m". Fix: list these three under "left out", or add them; the choice is the Lead's.

## Verdict lines

- one road: fit -- fields are form data and no harness is named in Go; C9's row fakes a path and goes
- factory node: fit -- both specs carry the three answers; a harness no file names shows "not measured"
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F8 (second read of the rows), F2 (`judgedAgain` is the existing rule), C5 (second counter)
- CODE QUALITY: fit_with_fixes -- C5, C11, F3 remove code
- VARIETY: fit_with_fixes -- unknown kept as a word except C1, C4, C7, F6
- tests: fit_with_fixes -- add rows for C1, C2, C3, F1-F4; a Claude Code row for C3 and C6 with today's numbers
- frame invariants: AR-27 and AR-28 (an unknown is never 0 and never passes) are touched by both specs and named by neither; name them in the commits
- class completeness: both ways to children (exact id, subagent's id, printed id, join by main file, missing root, forked child, link outside); every reader of `blocks`, `holds`, `ToolUseID`, `Spawns`; all row kinds written by run, save, changes, state, next, ask, free; versions 1.0.0 and now
- probe: none -- a plan gate, no code

## Spot-checks

- Reproduced: 46 files, 1079 requests, one usage place, no repeated id across files; the sum of `total_tokens` equals the harness's own running total in all 46.
- Root id, spawn calls against children: equal in every session except C1's. 10 of 28 children were given work again, so labelling by the row's own time (N2.1) is right.
- Joining by main file holds: both ids give the root's path from one pattern.
- Rates: the pricing page read today gives 8/40/0.40/10 and, over 272,000, 16/60/0.80/20 for gpt-6.3-astra; for gpt-6.2-astra I saw the short rates only: the builder reads its long row before writing it. The tier is per request, cached input included.
- `cache_write` and `cache_write_total` on one path: `price.go::cacheSplit` gives a 12-hour rest of 0, no false gap.

## Trail

Read whole: both specs, transcript.go, capture.go, price.go, adapter.go, profile_check_test.go, both profiles. In part: page.go, testing.go, the writers in tools/free, collect.go, journal.go::StageRows, RULES.md, the old factory_dashboard.py. Counting scripts cx1-cx4 and st1-st4 are in the session scratchpad.
