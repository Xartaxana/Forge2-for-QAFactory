# Review t-10708LOQ of builder t-10707LOQ (diff d1ff4225..e0deb77c, spec L-544LOQ dashboard-requests-style)

verdict: blocker -- 2 blocking findings (F1 capability, F2 spec), 3 fix-before-merge (F3-F5)
failure_class: capability (F1), spec (F2)

## Verdict lines

- item 1 launch split (capture.go::stageUnit, page.go::launchKey/keyOf/launchKeys/index/launches): fit_with_fixes -- the key and the dedup are right; the item's invariant fails for a row after the last launch (F1)
- item 2 by_request (page.go::runsOf, byRequest): fit -- request row = union of its sub-rows, every member exactly once, units deduped by `with`
- item 3 Requests card (page.go::requestsCard): fit_with_fixes -- right figures, but they are a side effect of the by_request view (F4)
- item 4 neutral wording (dashboard.yaml wait_note, page.go::wait, free/entry.go::openOthers): fit
- item 5 old look (page.go::pageTemplate, markPrice, card.Class): fit_with_fixes -- CSP, no script, contrast and 700px rule hold; long card values (F5, the Lead's fix, agreed with changes)
- tests (Q5): fit_with_fixes -- 2 of 3 probes killed; the duplicate-event edge has no row (F3); test edits hide nothing
- one road (Q12): fit -- no language, project or harness branch; views stay a data row in dashboard.yaml
- factory node (project differs / free agent / harness): blocker -- the spec carries none of the three answers (F2)
- DUPLICATION AND CONSISTENCY: none found: grepped session shorteners (`min(8|[:8]|func short`, hits only the new site = positive control), row parsers in page_test.go (`regexp.MustCompile(\`<t[rd]`: the old inline walk joins cells to text, cellsOf splits them, different shape), the launch key (one `launchKey`, `keyOf` wraps it)
- CODE QUALITY: fit -- byRequest page.go 730-770 is about 40 lines, nesting 3 (spans, runs, launches); no dead branch; `stageRuns/launchCount` written by a view and read by a card (F4)
- VARIETY: fit -- an unknown value (untimed row, unit with no launch, Request "") never blocks: it lands under `unknown` / "outside stages" with its unit line
- AR-n naming: the commit names none (`axes: not a mechanism`); touched: AR-27/AR-28 (unknown never a known 0) -- kept, probe 3 killed; producer `capture.labelled.launchAt` and its reader `launchKeys` walked both ways
- ratchet rows: none in the diff; hygiene: no CRLF before or after in the 3 touched non-test files, no Cyrillic in the factory diff
class completeness: siblings walked -- the launches table (by_agent_launch), By ticket (same `ticketKeys` group as the request row: identical member set), the Requests card, the ticket cards (F5); neighbour in the same artifact: rows after the last launch (F1)

## Findings

F1 (blocking, capability) -- page.go::launches drops rows after a session's last launch. A row later than the last stage event is labelled `stage open, until <At>` with zero LaunchAt (capture.go::stageUnit), key `r|stage open, until X|S|`. launches() prints only `keyOf(st)` for each launchList event and `unknownKey`; this key is neither, so the row is in no launch row. Input: session S with `plan` at 10:00:10 and a model request at 10:00:15 (the shape of capture_test "stages of the resumed session by next event"); output: the plan launch row shows its rows, the :15 request is in By session and in by_request "outside stages" but in no launch row -- the spec item 1 invariant "per launched session, the launch rows plus unknown hold each row once; their sum equals the session's sum" fails, and the two tables of one page disagree (RULES "One packet shown to a person does not contradict itself"). Reachable: stage At is `now()` at append (journal.go `appendEvent(... At: now(), Duration ...)`), i.e. a launch's end, so a page built while a stage runs has such rows. Pre-existing before the diff, but the invariant is this node's. Fix: in page.go::launches, after the launchList loop, print every remaining key of `by` except `unknownKey` (sorted) as a row of its own: request, stage (the `stage open, until ...` label), session from `g.rows[0]`, empty duration and second sum; extend TestPageStages with a request at 10:00:35 (after `check` at :30) and assert a launch row `stage open, until 2026-12-19T10:00:30Z 1` and that the S launch rows sum to the S row count.

F2 (blocking, spec) -- the spec has no `project differs:`, `free agent:` or harness answer (grep -i of the spec: 0 hits; the earlier dashboard node 20261212-cost-per-ticket-spec carries both lines). Fix (Lead, forge/specs/20261220-dashboard-requests-style.md, a section after Non-goals): `project differs: n/a -- package-internal (the view list, card set and look are the package's own report on the factory's spend, rows in factory/data/dashboard.yaml)`; `free agent: no -- a free agent shows no spend by stage; outside a flow the free request gets its stages and launches on the same page`; `harness: transcripts come through hostadapter; a harness no package file names leaves a session-not-found unit that marks every sum it is in, unchanged here`. The Lead decides the wording.

F3 (fix before merge) -- the edge "two stage events with the same request, stage, session and At are one launch" has no row: probe 2 (dedup removed) survived; grep of every `stage(` call in page_test.go and capture_test.go shows no duplicated event. Fix: page_test.go::TestPageStages, append a second `stage("10:00:30", "S", "r-00000001", "check", nil)` to `j` and keep the expectations (`2. check|S|1|...`, launch rows `plan 2, plan 1, check 1`, card "2 stages, 3 launches"). On (c): deduplicating the launches column and the launch table by (request, stage, session, At) is exactly the spec edge -- fit.

F4 (fix before merge) -- page.go::requestsCard reads `b.stageRuns, b.launchCount`, which only page.go::byRequest sets. The view list is a data row: without `by_request` in dashboard.yaml rows the card prints "N requests" with "0 stages, 0 launches" (a known 0 for an uncounted figure). Fix: requestsCard computes both from `b.runsOf(sp.Journal.ID)` over `b.cap.Spans` (len of runs, sum of len(run.launches)) -- the same helper, no second arithmetic -- and the two builder fields go.

F5 (fix before merge; the Lead's fix, agreed with three changes) -- the screenshot shows `List price: $[private]` and the whole token breakdown at 24px. Agreed: ticket card value = the bare price cell, sub lines active time and complete; Tokens card value = a total, breakdown as a sub line. Changes: (a) the total is a new figure, and card is "the strings of the cells it repeats, never a second computation": add it once (page.go, a `tokenTotal(g group) string` beside `tokens`, also printed as a summary row, e.g. `sum_tokens_total`) and the card repeats that cell; when `SumTokens` reports an unknown kind or `g.why` is non-empty it says so (`unitsOnly` -> `unknown`, else "<n> (incomplete)"), never a bare number (AR-27). (b) The bare price loses its column name, which review t-10700LOQ F5 asked for: the label should be a yaml format, e.g. `card_ticket: "%s list price"`. (c) CSS cannot measure a string's length: the safety net has to be a class set in Go, e.g. `card.Long` when `utf8.RuneCountInString(Values[0]) > 24`, plus `.card .v.long{font-size:11px;font-weight:400}`. It carries weight: the spend card's price with an unmeasured unit reads `$0.000165 (incomplete: r-00000001 C: child: ...)`. Test: one row in TestEveryViewMarksUnfound's card loop (case A) asserting the long class on the spend card, and the regex `cardRe` updated to the new markup.

Note (no finding), (d) stage-run order: launchList is journal order, the spec says order of first launch. A stage event's At is `now()` at append, so journal order is At order unless the clock steps back; both orders follow launch end. Not a finding; noted.

## Seam and class notes

- serve.go, end.go, price.go untouched (diff stat: 5 files). capture.go change is additive (one field, one struct field, one assignment).
- markPrice marks the column by its head text `col_price`; the Summary's List price row is a `col_value` cell and is not amber -- consistent with the old page, which colours price columns.

## Spot-checks

- (a) a row at an At: `!st.At.Before(t)` includes equality; TestPageStages s2 at :10 counts in the first plan (`plan 2, plan 1`). Row after the last launch keeps its own key -- and is dropped from the launch table (F1). Untimed row -> `unknownKey`.
- (b) request row: `all` = union of run groups + `merged(by)` after `delete` of each run's keys; every member of `inRequest[id]` has at least one key (`groups` puts a keyless unit under `unknownKey`), so `all` = the By ticket request group. A unit under two launches is one line (`with` -> `addOnce`). A caller row (Stage "") -> unknown -> outside stages, once. A unit with Request "" -> `stagesOf[S|""]` empty -> outside stages of every request its session started, as By ticket (the spec edge). Probe 1 (no delete) killed: request 9 rows, outside 5.
- Demo control values (screenshot): sub-rows 6+27+33+28+6+7 = 107 = summary; prices [private]+[private]+[private]+[private]+[private]+[private] = [private]; free_check 526997d5 launch rows 21+7+5 = 33, $[private]+$[private]+$[private] = $[private] (the old repeated sum, now split); launch rows sum 100 = agent `launch` 100, $[private]; outside 7 = agent `caller` 7, $[private]. Harness duration 188 s vs launch rows 181+8 = 189 s: sums of unrounded seconds, as specified.
- (e) CSP line byte-equal in the diff, test asserts it; no `<script`. Contrast, measured by WCAG formula (python, trail): on #14171c -- #e6e9ef 14.77, #8b929c 5.72, #c9ced6 11.36, #c7cdd9 11.26, #FDB022 9.76, #98a1ab 6.86, #2297F6 5.84; on #101216 -- #8b929c 5.97, #2297F6 6.09 (nav), #e6e9ef 15.41: all >= 4.5. `@media(max-width:700px)`: padding 12px, cards `flex:1 1 140px`.
- (f) row count 10 = dashboard.yaml rows (10 ids); `cardRe` only adds `a\d`; the Requests card skip is right (counts, no sum, no unit line); buildPage strips the exact attribute ` class="money"` only, and TestPageStages reads the raw file for the amber cell -- nothing hidden.
- Cyrillic: 0 hits in the factory diff; positive control 1 hit in the spec (same grep). CRLF: 0/0 in page.go, dashboard.yaml, entry.go at base and head.

probe 1: page.go byRequest, `delete(by, keyOf(st))` removed, TestPageStages: control PASS, mutant FAIL (`by_request row 0: r-00000001|QA-1|2|9|$0.00000135`) -- outcome: killed
probe 2: page.go index, `if seen[k]` -> `if false && seen[k]`, TestPageStages: control PASS, mutant PASS -- outcome: survived (F3)
probe 3: page.go byRequest, `len(rest.rows) > 0 || len(rest.why) > 0` -> `len(rest.rows) > 0`, TestEveryViewMarksUnfound: control PASS, mutant FAIL (`D units only: view by_request shows figures and no marker`) -- outcome: killed

## Trail

- Read: the spec (whole); factory/RULES.md headings and sections Text shown to a person, Measurement and money, Writing factory code, Universality, One action one way; the diff (all 5 files); page.go 290-470 (groups, with, merged, index, ticketKeys, launchKeys), 655-700, 820-900 (byTicket, launches); capture.go 480-530 (stageUnit); journal.go Stage struct, 575-592, the `stage_session` append (`At: now()`); the demo screenshot.
- `git -C /home/user/wt/t-10707LOQ status --porcelain` -> empty before, between and after probes; HEAD e0deb77ca1cc.
- `cd factory && gofmt -l tools/dashboard tools/free; go vet ./tools/dashboard/ && go test ./tools/dashboard/ -count=1` -> gofmt empty, vet clean, `ok factory/tools/dashboard 2.438s`.
- `python -B forge/tools/mutate_once.py --root /home/user/wt/t-10707LOQ --target factory/tools/dashboard/page.go --old ... --new ... --package tools/dashboard --test <T>` x3 -> killed, survived, killed.
- `python -B forge/tools/universality.py --root /home/user/wt/t-10707LOQ --base d1ff4225` -> `not judged here: python 3.13, basis 3.12 ... CI judges it on push`; the branch's CI run was not available to read.
- `grep -n 'stage("' page_test.go capture_test.go` -> no test with two equal events.
- Contrast: python WCAG relative-luminance script over the 10 palette and text colours on #101216 and #14171c.
