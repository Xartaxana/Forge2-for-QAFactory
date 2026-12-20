# Dashboard: the stage table with a tab per request (L-544LOQ, part 2)

Owner 20.12.2026, on the old dashboard's By agent table: "Вот типо такой таблицы и у нас должно быть. Те же столбики по этапам. Разные запросы табами над таблицей. Первая таба All сумма всего".

Drafted by the Lead (designer skipped: one view of an accepted node changes its form; the owner is waiting). Part 1: forge/specs/20261220-dashboard-requests-style.md, landed f2121ccc.

## The old table (measured)

`qafactory/qa-factory/scripts/factory_dashboard.py::agent_table`, render /tmp/claude-0/s/381213511738/scratchpad/dash-old/old-by-agent2.png: one row per agent (orchestrator first, then each agent), columns Agent, Calls, Turns, Tokens, Transcripts at catalogue rates, The CLI's charge, Price, Records; then a row "Sum of orchestrator + agents" and a row "The rows add up to the price (check)".

## Item

The view `by_request` (id kept, title "By request and stage") becomes one tabbed table; its part-1 tree table goes.

1. Tabs above the table, pure CSS (no script, the CSP unchanged), the pattern `input.tin[type=radio] + label + div.panel` inside one flex-wrap box, labels in a row, panels full width below; `input:checked + label` styled as the page's checked pill, `input:checked + label + .panel` shown. Ids `rq-<n>` (n from 0), one radio group name per page. Tab 0 "All" is checked; then one tab per free request in the journal's order of first start, labelled "<ticket> · <request id>" (the ticket the By ticket view prints).
2. Each tab holds one table, the same columns: Stage, Launches, Model requests, Tokens (the `tokenTotal` cell), Active time, List price, Second sum, Complete. Rows:
   - one row per stage NAME, in the order of its first launch; a stage run more than once (two check runs) is one row, its launches and figures summed (`group.with`, no second arithmetic);
   - "outside stages" (the members in no launch: the main chat's own requests; on All also every member of no request) when non-empty;
   - "Sum" (class `total`): the union of the rows above;
   - "The rows add up to the total": `agree` when the Sum row's tokens and price cells equal the tab's own total (All: `whole()`, the Summary's figures; a request: its By ticket request group), else `differ`.
   Second sum: the distinct `second()` verdicts of the stage's launches joined by "; ", empty when none.
3. All sums every request plus no ticket: its Sum equals the Summary's tokens and list price.

## Edges

- No request: only the All tab, rows from the members (outside stages), Sum and the check row.
- One request: All and one tab, the same figures.
- A request with no launches: its tab has outside stages, Sum and the check row.
- A unit (unmeasured) marks every row and the Sum it is in, as today; units-only shows `unknown`, never 0.
- Many requests: the tab row wraps; 1000 requests make 1001 tabs (no cap, no truncation).
- A request id or ticket holding `<`, `"` or `&`: html/template escapes it in the label; the input id uses only the index.

## Tests (page_test.go)

T1 All's Sum equals the Summary's tokens and price; the check row says agree. T2 a request tab's Sum equals its By ticket request row. T3 two runs of one stage make one row, launches summed, in first-launch order. T4 tab order and labels; tab 0 checked; ids rq-0..rq-n. T5 no request: one tab. T6 the table-driven row walk and TestEveryViewMarksUnfound read every tab's table. T7 no `<script`, CSP unchanged.

## Universality

- project differs: n/a -- package-internal report of the factory's spend.
- free agent: no -- a free agent shows no spend by stage.
- harness: unchanged (transcripts through hostadapter).

## Non-goals

The launch table (by_agent_launch), other views, cards, money code, capture.go.

## Fix round 1 (review forge/specs/reviews/20261220-t-10711LOQ-stage-tabs-review.md) and the owner's answers

- F1-F6 as the review writes them; F5 is cut at the producer (capture.go::notMeasured and ::verdict, their pins in reconcile_test.go and capture_test.go), no TrimPrefix copy. Item 2's edge added: a Sum or total with an unknown part makes the check row `not compared` (the Summary's rule), never `agree`.
- Owner 20.12.2026: "это работа основного чата - так и назови: дженерал чат": the row `outside stages` is labelled `general chat` (dashboard.yaml `outside_stages`), on every tab and wherever the label shows.
- Owner 20.12.2026 asked how to tell two checkers from one ("А как тогда узнать два проверяющих было или один?"); decided by the Lead: a column `Agents` after Stage on every tab = the number of distinct sessions of the stage's launches (free_check 2), empty on general chat, the Sum row's Agents = the distinct sessions of all its launches; on a request tab a stage with more than one session gets one sub-row (class `sub`) per session under it, labelled `agent <n> (<first 8 characters of the session>)` in first-launch order, each with its own launches and figures; sub-rows are not part of the Sum (the Sum stays the union of the stage rows). Tests: the agents count on All and on a request tab, the sub-rows and that their figures sum to the stage row.
