# Dashboard: requests and their stages, launch rows split, neutral note, the old look (L-544LOQ)

Owner 20.12.2026, on the example page of run n7-20 (one free request, 107 model requests): "по дашборду вообще не вижу сколько было запросов и какие у каждого были этапы"; fix the launch rows that repeat a resumed session's sum and the wait note's "her"; "Возьми стили оформления из старого дашборда".

Drafted by the Lead (designer skipped: the node extends accepted views N4/N4b, the facts below were measured this turn, the owner is waiting).

## Measured facts

- Launch rows repeat: `capture.go::stageAt` labels a row with the stage name of the first journal stage event whose `At` is not before the row's time; `page.go::launchKey` is `request|stage|session`, so every journal stage event of one stage in one session (a resumed session: free_plan x2, free_execute x2, free_check x3 in two sessions) reads the same group. Demo: three free_check rows of session 526997d5 each show 33 requests and $0.826244; the summary's 107 / $2.5248388 is right.
- Old look: `qafactory/qa-factory/scripts/factory_dashboard.py` (repo Xartaxana/QAFactory, the CSS block of `main`'s page string, `<style>` of "Test Factory Metrics"); a clone is at `/home/user/qafactory`. A render of it on its own fixture: `/tmp/claude-0/s/381213511738/scratchpad/dash-old/old.html` and `old-0.png`..`old-2.png` (Testing, Cost, Factory).
- The new page: `factory/tools/dashboard/page.go::pageTemplate`; demo render `/tmp/claude-0/s/381213511738/scratchpad/dash-demo/taf/.light-factory/dashboard/index.html`.

## Items

1. Launch rows split by launch (capture.go, page.go). A row is labelled with the launch it falls into: the first stage event (sorted by `At`) whose `At` is not before the row's time, as today, and the label also keeps that event's `At` (new field on `Row`, e.g. `LaunchAt time.Time`, zero when untimed or after the last launch). `launchKey` gains the launch's `At` (RFC3339 UTC). A unit (Unmeasured) whose stage is known but whose launch is not goes under every launch of that request, stage and session (it marks each incomplete, as a unit with no stage does today). Invariant: per launched session, the launch rows plus `unknown` hold each row once; their sum equals the session's sum in By session.
2. A view `by_request` (a new row in `factory/data/dashboard.yaml` views, second after `summary`; title "By request and stage"). One row per free request in the journal's order of first start: request id, ticket, end state (the same word By ticket prints), stages (count), model requests, active time, tokens, list price, complete. Under it, sub-rows (class `sub`), one per stage run = one (stage, session) pair, in the order of its first launch: "<n>. <stage>", session (first 8 characters), launches (count of journal stage events), harness duration (sum of their `DurationS`), model requests, tokens, list price, complete. One more sub-row "outside stages" holds the request's members that belong to no launch (the caller's own model requests, keyed to the request by `ticketKeys`); shown only when non-empty. Invariant: a request row's figures equal the sum of its sub-rows (the same `group.with` sums, no second arithmetic). A request with no stage events has only its request row (and "outside stages" when it has members).
3. A card "Requests" first among the cards: the number of free requests, and a second line "<k> stages, <m> launches" (stage runs and journal stage events over all requests). Zero requests: "0".
4. Neutral wording: `dashboard.yaml` `wait_note`: "Waiting for the person is a gap that ends at the person's message, each counted up to %d s. Idle time between model requests is not shown as waiting." Comments `page.go::wait` doc line and `free/entry.go::openOthers` doc line: "her message/answer" -> "the person's message/answer". Nothing else in `factory/` changes for this item (the rest of the class is a record for the owner, not this node).
5. The old look (page.go `pageTemplate` CSS and markup only; no script, the CSP stays `default-src 'none'; style-src 'unsafe-inline'`). Take from the old CSS: body font 14px/1.5 `-apple-system,'Segoe UI',Arial,sans-serif`, padding 26px, max-width 1160px, `color-scheme:dark`; each view `section` a box (`#14171c`, border `#262a31`, radius 12px, padding 16px 18px, margin 14px 0, `overflow-x:auto`); `h2` 12px uppercase, letter-spacing .08em, muted grey; `h3` 13px; cards: flex wrap, each card a box with `border-top:3px solid <palette colour by card index, a0..a4 cycling>`, radius 10px, the first value `.val` 24px bold tabular-nums, the label `.lbl` 10px uppercase letter-spaced muted under it, further values `.sub` 11px; tables: `th` 10.5px uppercase muted with letter-spacing .06em, `td` 12.5px tabular-nums, row borders `#262a31`; pill tabs as the old `.tab` (box `#14171c`, border `#262a31`, muted text; the checked one: border blue `#2297F6`, text light; keep the radio-and-label mechanism and its focus outline); price cells coloured amber `#FDB022` (class `money`). Keep the palette `#101216 #14171c #2297F6 #2dd4a0 #FDB022 #F9303C #C084FC`; every text and background pair stays at least 4.5:1 (WCAG), each pair measured in the hand-back. Keep the narrow-screen rule (a media query near 700px: smaller padding, cards wrap).

## Edges

- A row exactly at a launch's `At` belongs to that launch; a row after the last launch keeps today's "stage open, until ..." label and its own key; an untimed row stays `unknown`.
- Two stage events with the same request, stage, session and `At` are one launch.
- A launch with no rows and no units: its row shows empty tokens and price, as today.
- A request whose end is unknown keeps the state word By ticket prints ("end unknown: ..."); a request with zero model requests prints 0 and "none" for price, as By ticket does.
- A unit whose request is empty (`Request == ""`, seam S1) goes nowhere in `by_request` except through `ticketKeys`, as By ticket does; the request row's "complete" shows it.
- The new view and card read only what `index()` already reads: no new file read, no new error path.

## Tests (page_test.go, capture_test.go)

T1 two stage events of one stage in one session, rows before each: each launch row carries only its own rows; their sum equals the session sum. T2 a row exactly at the first `At`: first launch. T3 a unit with stage known, launch not: under both launches, both marked incomplete. T4 `by_request` with two requests, one with two stages and an "outside stages" member: request row equals the sum of its sub-rows (tokens, price, model requests); stage numbering 1., 2. in first-launch order; launches column counts events. T5 a request with no stage events. T6 the Requests card: 2 requests, "<k> stages, <m> launches"; zero requests "0". T7 the wait note has no "her". T8 the page carries the CSP unchanged and no `<script`. The table-driven row walk over every view (N4 round 3) includes `by_request`.

## Non-goals

No change to money arithmetic (`price.go`), to the transcript reader, to serve.go or end.go, to the Testing and Factory tabs' content, to other `factory/` texts with "her"/"she".

## Universality (review t-10708LOQ F2)

- project differs: n/a -- package-internal: the view list, the cards and the look are the package's own report on the factory's spend, rows in factory/data/dashboard.yaml; no project format is read or written.
- free agent: no -- a free agent shows no spend by request and stage; outside a flow the free request gets its stages and launches on the same page.
- harness: transcripts come through hostadapter; a harness no package file names leaves a session-not-found unit that marks every sum it is in, unchanged here.

## Fix round 1 (review forge/specs/reviews/20261220-t-10707LOQ-dashboard-requests-review.md)

F1, F3, F4 and F5 as the review writes them, F5 with its changes (a)-(c); the ticket card's label format `card_ticket: "%s list price"`.
