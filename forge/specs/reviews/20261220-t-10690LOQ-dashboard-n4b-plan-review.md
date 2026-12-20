# Plan review t-10694LOQ: N4b draft (t-10690LOQ) at 7245ff8c, code w/dash-int f037e145

## Verdict lines
- N4b plan (whole): blocker -- F1 (a false premise behind Q3 (a)) and F2 (the wait cell rule contradicts two pinned values); failure_class: recon (F1), capability (F2). Blocking count: 2.
- ruling Q1 (a): fit -- drafted on it; in W, pageWorld and overlap no tool-result record exists, so 1b TIME as written and as amended give the same figures.
- ruling Q2 (a): fit -- test line 1 pins (a); the (b) figures 1h0m0s / 10m0s re-derived.
- ruling Q3 (a): blocker -- F1.
- ruling Q4 (a): fit_with_fixes -- F6 (donut rounding).
- test line 1 figures: fit -- recomputed by hand (Spot-checks).
- test line 11 rewrites: fit_with_fixes -- 2m9s, 10s, 2m3s right; the wait pins conflict (F2), two pins unnamed (F2).
- markers AR-27/AR-28 on cards and wait view: blocker -- F2, F3.
- dropped fields' readers: blocker -- no reader outside the dashboard, but `keepBest` is left dead (F1).
- edges and battery: fit_with_fixes -- F5, F9, F10.
- one road: fit -- caps from `dashboard.yaml` limits, who spoke from form rows, nothing branches on a harness, project or case name.
- factory node: fit -- `project differs:`, `free agent:` and the harness answer present; look `n/a -- package-internal` as 1b section 1 ruled.
- VARIETY: fit -- an absent form row reads `unmeasured`, an unparsable time `unknown`; no block, no silent default.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F6 (a second share formatter), F7 (one line twice).
- CODE QUALITY: fit -- plan gate; the wait view "reuses the by-ticket layout": the builder extracts `byTicket`'s line/order loop, never copies it.
- Tests (Q5): fit_with_fixes -- rows per behaviour, no duplicate; fixture shape of test line 5 unnamed (F4); test line 4 pins a row the grouping cannot mark (F5).
- class completeness: fit_with_fixes -- 5 (b)'s class walked to the launch side: `stageAt` sibling (F8).
- RULES walk: Measurement and money (F2, F3), Text shown to a person (cards one source: fit; F7), Writing factory code (fit), Universality (fit), One action one way (F6), Continuity (F1), Changing the factory (fit: AR-27, AR-28 named).
- probe: none -- plan gate, no new behaviour built.

## Findings

F1 (blocks; Continuity, go-dead). Draft section 2 owns: "`keepBest` and `bestCosts` stay for `Spend`"; item 2: "`keepBest` stays (`Spend` reads it)"; section 5: "Transitive: `free status` -> `journal.Spend` -> `keepBest` (unchanged)"; test line 12 control `keepBest` > 0. Not reproduced: `keepBest` has one call, journal.go:605 inside `Accounting`, filling `a.Best`; `Spend` (journal.go:248) calls `bestCounts`; `bestCosts` does not exist. Failure: the builder drops `Account.Best` as told, `keepBest` loses its only caller, CI job `go-dead` (forge/ci-jobs.json row `go-dead`, `deadcode -test ./cmd/factory`) reports it, or the builder keeps a call into a throwaway map; the DoD control passes on a dead definition. Fix: Q3 (a) also drops `keepBest` and the Account doc's "(`keepBest`)" clause (journal.go:565) and Stage's "harness cost" (journal.go:556); `validCost` stays (journal.go:209 reads old lines); the control becomes `validCost` > 0. Also stale: NM is already merged on w/dash-int (worklist L-516LOQ, Lead 20.12 01:13; journal.go:214 "never written now"), so "Serial: `journal.go` with NM" is void; the strike of NM's clause stays a Lead text edit.

F2 (blocks; AR-27). Item 1 (e): "Every cell follows `partly` ... and a group of units alone reads `unknown`". Test line 3: "wait QA-2 `unknown: D: session not found`". Test line 11: "`0s (unknown: D: session not found)`". Trace pageWorld + D: C.jsonl's only person message (10:00:00) is its first record, so no wait; the wait members are D's caller unit (the absent child is `subagent`, excluded). The whole wait group is {no wait, D's line}, the same shape as QA-2's group in world D. By (e) both read `unknown`; the pins want `0s (unknown: ...)` for one and `unknown: <line>` (not bare `unknown`) for the other. No rule over {waits, why} gives both, because the difference is whether a caller file was read. Fix: a caller main read whole with the split is a member of the wait set (keyed as its caller unit: `Started` + `no ticket`); "units alone" = no such member; name the units-alone form (`unknown: <line>` or bare `unknown`) once; define the Complete cell of a wait group; name the new values of the two pins that `wait_why`'s removal breaks (TestPageViews `summary` and `human_wait` "unmeasured: the page holds no message times").

F3 (fix before build; AR-27, the draft's own section 1 line "an untimed record -> a named word, never `0s`"). Item 1 (c) "k is the untimed records of the group's files"; 1 (d) Wait is "{Request, Session, From, To}". A wait carries no File, and a group with no wait has no files. Input: C with start r-1 10:00:01, c1 10:00:02, a person message with no `timestamp`, c2 10:05:00. No timed person message, so no Wait; QA-1's wait line and the summary Waiting read `0s`, unmarked, while a wait of unknown length stands in C. Fix: the F2 member carries its file's untimed count, so every wait group holding that file names `unknown: <k> records with no time`.

F4 (fix before build; test line 5). Item 1 (b) counts "records of that set" (requests, `Humans`, `ToolAt`). `ToolAt` is per call id (transcript.go:382), so one timeless assistant record with usage and a tool_use is an untimed request and an untimed tool call: k = 2 - 1 = 1, and the cell says `unknown: 1 requests with no time; unknown: 1 records with no time` for one record; two id-less timeless calls share key "" and count once. Test line 5's `2 records with no time` holds only for a usage-less call record (capture_test.go `call`). Fix: name that fixture, and name the double count in Direction of error (over, never under), or count per record in the reader (owns widen to transcript.go).

F5 (fix before build; test line 4). "QA-1's request, ticket, `caller`, model and day rows `incomplete`". A unit has no model or day key (`rowKeys`, page.go:369-376) and goes under `unknown` (page.go:262-265; TestEveryViewMarksUnfound `by_model: ^unknown`). A builder pinning the m1 row adds a second matcher (ruling L-532LOQ 1) or writes a red test. Fix: "model and day: the `unknown` row".

F6 (fix before build; one share rule). Test line 9 pins 6.7, 13.3, 20.0, 26.7, 33.3 (rounded) beside centre `23.0%`; `hotShare` truncates (page.go:738-739: 15000/65 = 230, rounded would be 23.1%). Reusing the helper gives 6.6 and 26.6; matching the pins means a second formatter. Fix: one share formatter for both, its rule named; pins follow it.

F7 (fix before merge; Text shown to a person). Item 5 (a) "The warnings line keeps its line." capture.go:212-214 appends `C: incomplete: 1 unread lines`; `warnings` (page.go:784-786) adds every unit line, and the caller-main unit's `Line()` (capture.go:45-47, Request and Stage "") is the same text: shown twice. Fix: the unit replaces the warning append.

F8 (fix in this round; class). 5 (b) fixes only the caller side. `stageAt` (capture.go:383-387) returns `labelled{}` for an unparsable time, so a launched session's untimed request, and through `spawnLabel` its child with an untimed spawn, go to `no ticket` though the launch's request `req` is known; 5 (b)'s line "counted under no ticket" would then state a wrong attribution as accepted. Fix: keep `req`, name the stage unknown, the warnings line says so.

F9 (non-blocking). Section 1 adversarial "a person message at the same instant as a request (gap 0 -> wait 0s)" against 1 (d) "an earlier record" and Prev "strictly before": strictly, the same-instant request does not start the gap. Fix: "the latest other record at or before it", and a row or the claim dropped.

F10 (non-blocking). Battery row "encoding: not UTF-8, BOM, CRLF | each is an unread line": `readCappedLine` trims "\r\n" (transcript.go:284), so CRLF is read. Fix: CRLF "read, N1's row, no effect here".

F11 (non-blocking). Axis 8 names `human wait: unmeasured: profile names no <row>`; test line 2 and capture.go:283 use `person split: not measured: profile names no human`. One word.

F12 (non-blocking; error direction under Q1 (a)). Tool results are no record (transcript.go:357: a result is never `Humans`, its time not kept), so a person message sent during a tool run starts its wait at the tool call: the run counts as waiting, up to 1800 s. Name it beside "a missed record".

## Seam and class notes
- Q3 (a) answers the seam of money review t-10670LOQ F6 (L-532LOQ history): old lines' cost is not shown; say so in item 2.
- page.go is serial with N5's fix round (section 6); T1 guard's wait-view exception for A-C is test-only and by rule.
- Sibling map walked: Captured, journal.Account, journal.Stage readers (Spot-checks); views of page.go: all nine named in section 5.

## Spot-checks
- Test line 1, records sorted: P 10:00:00, c1 :02, P 10:30:02, c2 :04, P 11:00:05, c3 :11, c4 11:02:11, c5 11:04:12, c6 :14, P 11:09:14, c7 :16, P 11:14:16. Active: c1 2, c2 2, c3 6, c4 120, c5 121->120, c6 2 = 252 = 4m12s; c7 from P = 2s. Waits: 1800, 1801->1800, 300 (start c6, tail r-1: path_end 11:04:13, no person since) = 3900 = 1h5m0s; 300 QA-2; page 1h10m0s. Q2 (b): P 11:09:14 at its own time: last bound path_end, person spoke, next start 11:09:15 unspoken -> r-2: 3600 / 600. Red-before: 0+120x4+2 = 8m2s; c7 302->120 = 2m0s. All match.
- Test line 11: pageWorld 3+4+0+120 = 2m7s, +2 = 2m9s; overlap [02,10] = 8s -> [00,10] = 10s; order 120+0.5 (c2, c4 from c3) +2 = 122.5 -> 2m3s (Go Round half away), base 120.5 -> 2m1s. Match.
- Donut: 5,10,15,20,25 of 75 rounded as pinned; 15/65 truncated 23.0%.
- Readers outside the dashboard: grep `Captured|dashboard\.Capture\b|journal\.Account\b|journal\.Accounting` over factory minus tools/dashboard = 0; control inside: capture.go 8, page.go 1, capture_test.go 1. `\.Best\b|Best +map` -> journal_test.go:1029, capture.go:58,89, capture_test.go:219 only. `.Cost` hits outside journal are hostadapter `Result.Cost`/`Launch.Cost` and the free stub: no `journal.Stage.Cost` reader. Python: 0 for `\.Best\b`.
- Section 0 items 5, 6 reproduced: capture.go:212-214 (warnings only), 351-358 (`at("")`).
- Palette: each listed colour on #101216 and #14171c is 4.72 to 10.19; white on #2297F6 is 3.08, which the DoD's per-pair list must catch.
- Pinned-value count: 11 lines in page_test.go, as the draft says.

## Trail
- Read whole: the brief, the designer brief, the draft; reviews t-10659LOQ F4-F12, t-10662LOQ R6, t-10682LOQ Q1 (grep); 1b sections 2 (TIME, READ, DEDUPE), N4; factory/RULES.md.
- Worktree f037e145 (`git status --porcelain` empty): capture.go 1-440; page.go 200-817; page_test.go whole; capture_test.go 20-64; transcript.go 180-501; journal.go 240-270, 555-609; dashboard.yaml labels; go_checks.py `dead`; forge/ci-jobs.json:15.
- `grep -rn --include=*.go -E "keepBest\(|bestCosts" factory` -> journal.go:336 `func keepBest`, journal.go:605 `keepBest(a.Best[e.Request], e)`; nothing else.
- `grep -n "func human\|func model" capture_test.go` -> 22, 50; `grep -c ... page_test.go` -> 11.
- Contrast: scratchpad/t-10694LOQ-1/wcag.py (WCAG 2 formula), output lowest `#14171c #F9303C 4.718`.
