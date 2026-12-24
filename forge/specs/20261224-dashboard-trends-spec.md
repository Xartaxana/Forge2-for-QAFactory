# The dashboard's trends (L-440AMX)

Owner's words: W-782IMT (the old page's trends were lines); W-768IMT (the orchestrator's price in place of the waiting); W-765IMT (the trends are built now, in 1.3.0); W-764IMT (sums are over what a page shows, only the trends over the whole project); W-763IMT (whether the factory works better or worse is the trends' matter; no average price while requests have no size); W-755IMT (the page in English). The old page's trends: small cards with a line of daily snapshots, "gaps break the series", shown from two points on, never filtered. The sketch the owner was sent on 24.12.2026: `scratchpad/dash/Mock-trends-testing.html`, `Mock-trends-others.html` (made-up numbers).

project differs: nothing of a project but its severity words, which the page already sorts into four steps.
harness: none is named.
free agent: it keeps no record; no page.
Not in it: warnings by threshold, estimates against fact, averages a request, forecasts.

## 1. Where and what

The trends read the capture before the archived requests are taken out of it (20261224-dashboard-archive-spec.md, section 2); the Archive tab has none. A block "Trends" with the note "By week, the last 12 weeks, over the whole project, the archive included." It stands on the All tab of Testing and of Factory between the cards and the tables, and in Cost as a view `trends` after the cards.

Bugs are bars stacked by severity; the other five are lines with a point a week (W-782IMT, section 3). A slot is empty when the week holds no data; a known 0 is a point on the base line.

| Tab | Card | A week's value | The week of | The week holds data when |
|---|---|---|---|---|
| Testing | Bugs found, stacked by the four severity steps and "other" | the bugs whose first finder ended that week | that request's end | a request that tested the product ended in it |
| Testing | First-attempt pass rate, 0-100 % | 100 * sum(first_passed) / sum(first) of the launches that count | the request's end | a launch that counts |
| Cost | Spend, one card a currency | the price of all rows, those under no request too; the point is the upper end of a range, the hover says it in `money`'s words | the row's time | a row |
| Cost | Orchestrator, 0-100 % of the spend on requests | 100 * the price of the caller's rows / the price of all rows, both over rows of requests, upper ends; the card and the hover give the money too: "34 %, $12.40" | the row's time | a priced row of a request |
| Factory | Hand-ins returned for rework, 0-100 % | 100 * returns / hand-ins | the row's time | a record row |
| Factory | Let through with something missing | the count of today's card | the row's time | a record row |

- **Bugs.** The same `bugList`, fed the closed requests by their end, oldest first, so the first finder gives the week, the words and the count; a bug whose file is gone counts. No second join.
- **Orchestrator** is the chat's agent that leads a request (`Agent` = caller), the old dashboard's cost share (W-768IMT). A request with an unpriced or unmeasured part in that week is left out of both parts, and the hover says "over n of m requests", m counting every request with a row or an unmeasured part in that week. Two currencies in a week: no share. On a harness with no subagents it is always 100 %, and the hover says why; a kept week of another harness, whose share is less, does not say it.
- **Numbers come from where today's cards take them:** `runRates` and `found` give their numbers, read by the card and the trend; "tested the product" and "closed, its end" are the archive card's functions. An open request counts in no Testing trend.
- The count cards say "requests counted: n" under the figure (no average, W-763IMT).

Not shown by week, and why: waiting (W-768IMT); current pass rate, verdicts, open questions (a state of the product, not the factory's work); tokens and active time (follow the spend); duplicate runs, flaky tests, marathons, stops (rare, each stands in its table).

## 2. The weeks

- A week begins on Monday, UTC. 12 weeks (`limits.trend_weeks`, read by `readLimits`), the last is the current one: pale, its hover says "so far".
- The large figure is the last full week, under it "week of 8 Mar; the week before: 5"; with no data there: "no data".
- Always drawn, with no request journal too, empty slots included; with no data at all the card says "no data yet".
- **Incomplete** (the page's own word, with the why in the hover, three reasons at most and the count of the rest): a dashed outline of a bar, a hollow point on a line, a dashed frame when no part is known; never "at least". An unmeasured line marks each week from the start of its request (with a session only: of each request that session started) to that request's last record row; one with neither is said once under the card. A record not read whole marks the weeks of its request on the Factory cards. A marked week with no known part is empty, never 0. Requests with no record of launches (older ones) mark nothing: the hover says "n of m requests recorded launches"; a launches file that cannot be read marks the week.
- **Old weeks of Cost stay.** A harness deletes its session files after a time (Claude Code by itself), and a page built from them alone would lose its past. So a build keeps every finished week of the two Cost cards that is whole, a known empty one of the twelve too, in `<work>/dashboard/weeks.json`: the week, the number of its model requests, the amounts per currency (lower and upper), the orchestrator's and the requests' part, n and m. When a later build finds fewer model requests for that week than the file holds, or as many and marks the week incomplete, the file's week is shown (at the rates of its day), with "kept from <day>" in the hover; else the newly counted one, so a corrected rate reaches every week whose files are still there. Written after the page is placed, under the same lock; a file that cannot be written costs no page: the command says so in words of its own; damaged, a link or over `journal.MaxRecord`: named in Warnings, not used and not written over.

## 3. The form

SVG drawn by the page's Go code, one drawing function for all six, no library, no script. Two cards in a row, one on a narrow window. One axis from 0, three grid lines; for a count the top is even (2, 4, 6, 10, 20...), for a share 100 %; dates under every second week. One colour a series, the page's severity colours for bugs, with a legend. Text in text colours. On a line: a filled point for a whole week, a hollow one for the current or an incomplete week; neighbouring weeks with a value are joined, by a dashed piece when either point is hollow; a week with no value breaks the line; no area under it. Each week has a native hover (`title`) with the week and its values, so every number can be read without the picture. On Factory the block stands above the ring.

## Edges

- 0 requests, 1 week, 13 weeks; a year's gap between two requests; the turn of the year.
- A time after `now` or none: counts in no week, one line in Warnings (the trends are built before the warnings are).
- All values 0; one value a thousand times the others (still drawn, at least 1 px).
- Severity words of the project; none given: "other".
- A request goes to the archive and back: no value changes. A bug found again by a later request, or whose file is gone, stays in its first week.
- A lost session of the oldest week, with and without a kept week; a lost subagent file: the orchestrator is never 100 % because of it.
- A price range; a week with two currencies; a week with no priced row.
- A kept week whose rate was corrected; `weeks.json` damaged; two builds at once.

## Tests

`trends_test.go`, each value with a hand count: every card over three made weeks with an empty one between; the edges above; the sums of the weeks against the whole of `By day` and of the Factory cards when all work fits 12 weeks. A picture of a made project of 12 weeks in the hand-back, looked at in a browser.
