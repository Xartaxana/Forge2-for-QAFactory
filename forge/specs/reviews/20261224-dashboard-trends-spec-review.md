# Review of two plans: the dashboard's trends, and the archive after its rework (t-10941IMT)

Reviewed as saved 24.12.2026 19:54:07 (one page, no boxes, the Orchestrator card), against w/factory-page at 054deffa.

## Verdicts

- **trends spec: blocker** -- failure_class: spec; T1-T5 block.
- **archive spec: blocker** -- failure_class: spec; A1 and A2 block. The new form is much simpler and right; 13 of the 14 old findings are closed, F2 only in part.

## Trends: findings

**Blocking**

1. **T1. Lost work has no week, so a week is silently too low or its share too high** (section 2, last line; the Orchestrator rule). An unmeasured line carries a request or a session, never a time (`capture.go` `Unmeasured`). Measured:
   - three requests in three weeks, the oldest transcript gone: that week loses all its rows, and nothing ties "session not found" to it; spend shows 0;
   - one subagent file gone: the caller holds 2 of 2 rows instead of 2 of 4, so the orchestrator's share reads 100 %.

   Fix: such a line marks every week from the start of its request (with a session only: of each request in `Started`) to that request's last record row; a line with neither is said once under the card. A marked week with no known part is empty, never 0.
2. **T2. Past bugs shrink when they are fixed** (row 1). `bugList` is fed newest first and drops rows whose file is gone. Measured: an older request found b1 (critical) and b2 (major), a newer one names b1 twice as low. The older week gets 3 bugs, b1 as low; once b2's file is deleted, 2. And a bug whose first finder is still open has no week. Fix, no second join: feed the same `bugList` the closed requests by their end, oldest first; `requests[0]` gives the week, its own rows and words count, gone rows too. Tried: b1 critical, b2 major.
3. **T3. "At least" is false for three cards.** A rate with a missing part can move either way. Gaps too: a record torn after a gate shows 1 gap, the whole record 0 (a later gate overruled it); returns read 0 of 1 instead of 1 of 3. Fix: "incomplete: <why>" (the label exists) everywhere.
4. **T4. "0 or empty" is a guess.** "Any work of the page in it" and "hold data" have no meaning per card. Fix: Testing -- a request that tested the product ended that week; Cost -- a row of that week; Factory -- a record row of that week; else empty. "Holds data" = not empty, the current week not counted.
5. **T5. Money has two open choices** (Edges). "Each its own card or ... the same words" is no decision. A price can also be a range (a cache write with no split; measured 0.00005 to 0.000059); the lower end is a silent smaller sum. Fix: one Spend card a currency, the bar at the upper end, the hover in `money`'s words; a week with a range or two currencies has no orchestrator share.

**Not blocking, fixed in the same round**

6. **T6. The Orchestrator card.** The definition fits the capture: `Agent` = caller, `Request` not empty, and it matches the old "cost share".
   - One unpriced row empties the whole week. 13 of 49 real pages (many are copies of one run) hold such a request. Better: leave whole *requests* out of both parts and say "over n of m requests"; that is still no share of a part, and it needs no weeks from T1.
   - Section 2's general rule ("the value is what is known") contradicts this card's own. Say which wins.
   - On a harness with no subagents the share is always 100 %: say so in the hover.
7. **T7. Numbers with no function to come from.** `runRates` returns finished cards; `found` counts hand-ins without a time. Each should give its numbers, read by today's card and the trend. "This request tested the product" (inside `testing()`) becomes one function; the archive needs it too.
8. **T8. No `runs.jsonl` is not "could not be read".** Older requests have none, so their weeks would all be marked. Fix: hover "n of m requests recorded launches"; only an unreadable file or an uncounted line marks the week.
9. **T9. A count without the amount of work does not say better or worse** (W-763IMT): 3 bugs from 1 request and from 10 look alike. Fix: "from n requests" under the figure of the two count cards. It is not an average.
10. **T10. Two pale marks, and a point has no top edge.** Fix: current week pale; incomplete week a dashed outline.
11. **T11. Small gaps.**
    - The last full week is empty: the figure says "no data".
    - "Future" = after `now`.
    - On Factory: above the ring, which also stands between cards and tables.
    - The trends run before `warnings`, or their lines are lost.
    - `trend_weeks` joins `readLimits`.
    - Tops for counts are even (2, 4, 6, 10, 20...), or the middle line is a half.
    - Weeks are UTC: the clock-change edge goes.

## Archive: findings

**Blocking**

1. **A1. Archiving brings another request back** (section 1 rule 3 with section 4). A request archived by word frees its place among the five. Traced by a small model of the rules:
   - ticket with requests 5 and 6, `archive LOCAL-7`: 5 is stored; 6 is dropped, because the rule already archives it; then 6 moves up and stands on the page. The command says "moved", the ticket is still there;
   - archive number 3: number 6 comes back.

   Fix: a request archived by word keeps its place in the five; only `show` takes none. The same model then gives 1-4, and 1, 2, 4, 5.
2. **A2. The whole build under the lock can stop the dashboard for good** (section 4, Order). `Store.Locked` waits 10 s and never breaks a lock left behind. Measured: a process that ends inside the lock leaves it; the next command fails after 10 s with "delete ...page.lock". The end build is ended just so at its 60 s cap, and the first review measured 42-125 s here. A command that meets a running build would tell the person to delete a live lock. Fix: lock only the change of the map; build outside; then lock again, and if the map differs from the one the build used, build once more, else write.

**Not blocking, fixed in the same round**

3. **A3. Names.** The Testing name function gives a setup request "not recorded". Use the Factory tab's (`factoryTab`), which says "project setup".
4. **A4. With nothing archived, work before the first request is cut** and today's sums change. Fix: nothing archived -- nothing cut. Say again that a wait under no request goes by the time it starts.
5. **A5. All archived plus one bad journal line:** `testing()` and `factoryPage()` read "no spans and a journal note" as "no readable journal" and return 0 cards, 0 tables, so the trends vanish too. Fix: ask the whole capture.
6. **A6. The equality test cannot hold as written:** trends and most warnings still speak of the whole. Exclude them.
7. **A7. "The day it closed"** is blank for "Not closed": say so.

Old findings: F1 and F3-F14 are closed in the text (F7: see A4). F2 went with the second page; its lock became A2.

## The seam

Archive first, trends second. `Build` calls `Capture` once; the trends read **that whole capture, before the archived requests are taken out** and before `index()`. So the archive node must:

- take requests out of a copy in `Build`, never inside `Capture`;
- leave one function giving a request's `closed` and its end time, and one for "tested the product"; the trends call both.

Both touch `limits`, `readLimits` and `rows`: additions only.

## A smaller design

- **Bars for all six.** A rate is a bar from 0 to 100 %, a missing week an empty slot: one drawing function; line, points and breaks go. She saw lines in the sketch, so show her.
- Drop rounded tops, 2 px gaps and the two-week rule.

## Every value by week: in or out

| value | in | why |
|---|---|---|
| bugs, first-attempt rate, returned, let through | yes | the factory's own work |
| spend, orchestrator | yes | W-768IMT; the old page had both |
| waiting | out | W-768IMT |
| requests a week | as words | T9 |
| duplicate runs, flaky rate | out | same file as the first-attempt rate; next candidates |
| current pass rate, verdicts, open questions | out | about the product, or a state |
| tokens, model requests, active time | out | follow spend; active time is a union |
| not kept, stopped, started again, marathons | out | rare; the table lists each |

The spec is silent on this; one line is enough.

## Question: old weeks of the Cost cards

The old page kept daily snapshots; this one reads transcripts anew. Spend and Orchestrator of old weeks live only while the harness keeps its files. 11 of 22 Claude sessions of forge 2 since 27.11 have no transcript on this computer (why: not established), and Claude Code runs a clean-up of its own (`.last-cleanup`). "They will grow by themselves" is not certain for these two. Either keep each finished week's amounts in `<work>/dashboard/weeks.json` while the week is whole, or say on the card that old weeks can disappear. The choice is the Lead's.

## Standing questions

- One road: fit. No project, language or harness is named.
- Factory node: fit_with_fixes. The answers are there; trends `project differs:` omits the 12 weeks and Monday.
- Variety: blocker by T1.
- Duplication: fit_with_fixes (T2, T7). Code quality: fit.
- Tests: fit_with_fixes; add rows for T1, T2, A1 and a build cut inside the lock.
- Class completeness: walked every card against its function, lost, torn, unpriced and open requests, week edges, both writers of the page.
- probe: none -- plans, no code.

## Trail

Read: both specs (twice), the first archive review, `page.go`, `testing.go`, `factory.go`, `capture.go`, `price.go`, `end.go`, `cmd.go`, `dashboard.yaml`, parts of `journal/`, `free/`, `local/store.go`, `RULES.md`, W-763 to W-769IMT, the sketches. Worktree clean.

Ran in `scratchpad/t-10941IMT-1` (copy of the package; `zz*_test.go`, `sim.py`, `lk.exe`):

```
A gone="A.jsonl" rows by week map[2026-12-07:2 2026-12-14:2] unmeasured [{Session:A Why:session not found}]
V child lost=true rows map[caller:2] (lost=false: caller:2 subagent:2)
C whole: gaps 0, returned 1 of 3 | torn: gaps 1, returned 0 of 1
B both files there: 3, b1 low | b2 deleted: 2, gone 1
X oldest first: b1 critical, b2 major gone true
E USD 0.00005 0.000059
V nothing shown, one bad journal line: 0 cards, 0 tables
archive a ticket with requests 5 and 6 -> stored {5} shown [1, 2, 3, 4, 6]
next after 10s err: record busy ... lock ...page.lock is held
```
