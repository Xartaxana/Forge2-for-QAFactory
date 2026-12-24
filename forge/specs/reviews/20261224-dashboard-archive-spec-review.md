# Review of the plan "The dashboard's archive" (t-10940IMT, L-638IMT)

Reviewed: `forge/specs/20261224-dashboard-archive-spec.md` as saved 24.12.2026 19:40, after the owner's word W-764IMT, against branch w/factory-page (read at 49a0fabf; it moved to 054deffa meanwhile, and nothing named here changed). Code paths are under `factory/tools/`.

**Verdict: not_fit** -- failure_class: spec. Four findings block (F1-F4), each closed by a few lines of the plan. The new section 2 is much better than the first text: the capture is split once and the same builder runs on each part, so no view needs its own filter and every sum follows its page.

| part | verdict |
|---|---|
| 1 Which requests are shown | fit_with_fixes -- F5, F6 |
| 2 The two pages | blocker -- F1, F2, F3; also F7, F8, F9 |
| 3 Tables that grow | fit_with_fixes -- F10 |
| 4 The person's word | fit_with_fixes -- F11, F12, F13 |
| Tests | blocker -- F4 |

## Answers to the coordinator

- **"No ticket" from the start of the earliest shown request:** right, and worth its few lines. Without it the main page keeps all chat work since the first day. Three gaps, in F7.
- **The 14-day limit of "By day":** not needed. The table follows its page. One old open request makes it long again, and sending that request to the archive is the person's way out.
- **Folding by month:** works without a script (the buttons are one radio group, and nested blocks keep the rule that shows a panel). It is worth having: without it the archive is the same wall of buttons. Gaps in F8.
- **Do the two pages add up?** Requests, model requests, tokens, price and waits: yes, once F1 and F7 are fixed. Active time: no, it is a union, and work that overlaps in time counts on both pages. Bugs: no, a shared one is on both. Say so in the plan.

## A smaller design

With the capture split once, the second page costs little, so I do not propose dropping it. The alternative is one page with a closed list of archived requests; it saves the second file and F2, and loses the tabs of an archived request until `show`. What can go from the plan:

- the ticket form of `<id>`: she said "any request", and it brings spelling and ambiguity rules (`journal.ResolveTicket`). Lost: one command for a whole ticket;
- removing an old `archive.html`: always write it, even when empty.

## Findings

**Blocking**

1. **F1. A lost transcript is charged to the wrong page, and the archive shows a false zero** (section 2, "names no request stand on `index.html`"). A session that is not found carries no request id (`dashboard/capture.go` callers); its requests are known only through `Started`. I built the rule as written in a scratch copy:
   - archive: request r-00000001 reads `0 | 0s | in 0, out 0 | none`, with a green check, though nothing of it was measured; the archive's "Project spend" is "none";
   - main page: its first cost card is 16,510 characters, the names of all 500 lost sessions, 485 of them of archived requests.

   Fix: such a line, and a `Heard` file, goes to every page that holds a request its session started; to `index.html` only when there is none. A line may then stand on both pages: it is a mark, not an amount, so "stands on one page" is said of rows only. With this fix the card is 505 characters and `index.html` 404 KB instead of 876 KB.
2. **F2. A request can be in neither page** (Edges, "neither page is half written"). The page is one rename today (`cmd.go` placePage); two files are not one step.
   - `index.html` lands without r-1, then `archive.html` fails or the cap cuts: r-1 is in neither, while `build-error.txt` says "the previous page is kept".
   - An end build and an `archive` command that overlap can leave files of two builds.
   - `local.Store` has no remove, so "an old `archive.html` is removed" has no door.

   Fix: under one lock read `archive.json`, render both pages, then write `archive.html` first and always, `index.html` second. A cut then leaves a request in both, never in neither.
3. **F3. The labels still speak of the whole project** (`data/dashboard.yaml`). "Project spend", "Bugs of the project" and "no request has tested the product yet" become false on a page of a part: five closed questions on the main page and forty tested requests in the archive give "no request has tested the product yet". A critical bug of an archived request also leaves "Bugs of the project" unfixed. Fix: "Spend", "Bugs of these requests", "none of these requests tested the product"; the plan lists the changed labels.
4. **F4. The acceptance measure cannot show the change.** In the made project all 500 requests have no state row and the journal holds 500 starts and no end: none is closed by rule 2, nothing is archived, the page stays 9 MB. "Not more than 1.5 times today's" is not decidable either: the same input took 125, 42 and 46 s with this machine's home folder and 3.5-3.8 s with an empty one. Fix: 490 requests get a `done` row, some tickets hold two requests, some chat work has no request; time is the median of three with an empty home folder; name a size `index.html` must stay under.

**Not blocking, fixed in the same round**

5. **F5. Five questions empty the Testing tab.** A request that only asks also ends `done` (`free/run.go` stages, `free/save.go` closeAnswer) and takes one of the five places, though Testing does not list it. Decide and write it down; my proposal: the five latest that tested the product plus the five latest of the rest.
6. **F6. "Closed" needs exact words.**
   - "No readable record" has three candidates in code: `Failed`, `Torn`, `Unreadable`. Name `unread(sp)`: a record with rows out of time order is still read whole.
   - A readable record with no end while the journal has one: say "shown".
   - A last row with no usable time: say "the oldest".
   - **Home of the shared rule:** `journal/account.go`, beside `StateKinds`. Both packages import `journal`, and `free` imports `dashboard`, so it cannot stay in `free`. Not under the name `Ended`: `journal.Ended` already means the journal's end line.
7. **F7. "No ticket", three gaps.** Nothing is shown: all of it goes to `index.html`. A row with no usable time: `index.html`. A wait under no request goes by the time it starts.
8. **F8. Months, three gaps.** An open request sent to the archive has no month of ending: give it a block "not closed", first. The number in a heading counts the buttons of that view, since Testing has fewer. "By request and stage" lists oldest first today: say newest first.
9. **F9. A split ticket shows a part of its price** as "LOCAL-7 list price". By W-764IMT the sum is right, but the label is not. Fix: the split also hands over the tickets that stand on both pages, and their row and card say "part in the archive".
10. **F10. Warnings.** They are plain strings with no request, so "its own part of the capture" is not decidable for them. Say: the record-unreadable line is made from the page's own requests, the rest stand on `index.html`, journal lines on both. The page's own lines (damaged `archive.json`, rates) come first, or the cut at 200 hides them. The notes of Factory's All tab, one line per record not read whole, need the same limit on the archive.
11. **F11. The command leaves gaps.**
    - `place(s)` must run before the lock: the lock itself makes the folder, and `place` then skips its `.gitignore`.
    - A journal that cannot be read is exit 1 with its error, not "unknown id".
    - If the build fails after the word is written: say the word is kept.
    - `shown_closed` joins `readLimits`, or a missing one reads as 0. The read bound is `journal.MaxRecord`.
    - The refusal text must keep `dashboard page [--end]` (`cmd_test.go` TestRemovedVerbs).
12. **F12. `show` pins a request for good:** after `archive` by mistake and `show`, it never leaves the page by itself. Fix: store a word only when the rule alone would say otherwise, else drop the entry.
13. **F13. With nothing archived "the page is as today"**, so nobody learns the command, just when stale open requests are the ones to send away. Fix: put the sentence into `refresh_note`, always shown.
14. **F14. The end build has 60 s; the cold run here took 125 s.** Each session searches all project folders again (`host_adapter/transcript.go` candidates; 804 folders here). Not caused by this plan, but the archive then stops refreshing itself. Fix: list the place once per build, here or as its own node under L-440AMX (executor: Lead).

## Every list and every sum

| place | main / archive | verdict |
|---|---|---|
| Buttons of the three views | shown / archived by month | F8 |
| Testing: cards, requests table, notes | own part each | F3 |
| Testing: bugs | own part, a shared bug on both | F3 |
| Cost: total cards, Summary, By model, composition, tools | own part each | F1 |
| Cost: ticket cards | shown / left out | F9 |
| Cost: By request, By ticket | own part each | F1, F9 |
| Cost: By day | own part each | ok, no limit needed |
| Cost: Waiting | own part each | F1 (`Heard`), F7 |
| Cost: Warnings | 200 rows | F10 |
| Factory: cards, ring, two tables, notes | own part each | F1 (marathon card), F10 |
| "no ticket" | split by time | F7 |
| "unknown" rows | the plan says main only | they follow their unmeasured line, so the archive has them too; correct the sentence |

## Standing questions

- One road: fit -- no language, project or harness is named.
- Factory node: fit_with_fixes -- `project differs:` is silent on the limits 5 and 200; name `show` as the person's road past the five.
- Variety: blocker -- F1 turns an unknown into a known zero.
- Duplication and consistency: fit_with_fixes -- reuse `rest`, `before`, `local.DecodeJSON`; the ended rule moves, it is not copied.
- Code quality: fit -- one split, one builder.
- Class completeness: walked sums, lists, notes, marks, labels, both writers of the page and its reader in `free status` (`free/state.go`, "cost: see"), which names `index.html` for an archived request too; the link there answers it.
- probe: none -- a plan, no code.

## Spot-checks

- "500 buttons, 9 MB, 501 rows": reproduced (9,060,555 bytes; 501 rows).
- "The three groupings agree on each page": holds by construction, all three group the page's own members.
- "Survives an install": holds; install replaces `factory` only (`install/install.go`, `swap.go`).
- How many real transcripts vanish over months: estimate, not verified. The made sessions never existed.

## Trail

Read: the plan (both texts); `page.go`, `testing.go`, `factory.go`, `capture.go`, `cmd.go`, `end.go`, `cmd_test.go`; parts of `journal/`, `local/store.go`, `free/`, `host_adapter/transcript.go`, `install/`; `dashboard.yaml`; `RULES.md`; W-688IMT, W-763IMT, W-764IMT.

Ran in `scratchpad/t-10940IMT-1`: a copy of same-short, 490 requests given a `done` row, with a program built from the worktree; for F1 a scratch copy of the source with the split added (`factory-src/tools/dashboard/split_proto.go`). The prototype splits requests and unmeasured lines only.

```
made project: last state row Counter({'none': 500}); journal Counter({'free_start': 500})
own home: 124.89 s, 42.41 s, 45.93 s; empty home: 3.76, 3.68, 3.54
index,   as written: 875990 bytes, spend card 16510 characters
index,   F1 fixed:   403600 bytes, spend card 505
archive, as written: r-00000001|open, until ...|0|0s|in 0, out 0|none|(green check)
archive, F1 fixed:   r-00000001|open, until ...|unknown|unknown|unknown: s-r-00000001: session not found|unmeasured: ...|(cross)
```
