# Review t-10713LOQ of builder t-10711LOQ: the stage table with a tab per request (diff 69abdf28..05c0097a)

verdict: blocker
failure_class: spec (Item 2's check-row sentence has no unknown edge; the builder took the literal, unsafe reading)

## Verdict lines

- page.go::stageTable (check row): blocker -- says `agree` over sums with an unknown part; the Summary's own check says `not compared` (F1).
- page.go::byRequest + mergeStages (All rows): fit_with_fixes -- the order goes request by request, not by first launch; mergeStages repeats stageRows' find-or-append (F2).
- page.go Sum row, request tabs (a): fit -- Sum is `group.with` over the rows above, with no second arithmetic. A request tab's expected total is `ticket[id]`, the same member set as `inRequest[id]`, so the check there holds by construction.
- canon comparison (b): fit -- Money is big.Rat, which is exact. canon only reorders rows and `why` lines, so equal strings mean equal row multisets and equal `why` sets. The comparison could miss only a missing or doubled row with 0 tokens and $0. Count, time and complete are not compared, as the spec says.
- All membership (c): fit in code, fix in tests -- rows carry a span id or "", and units go through `request()` or under `unknown`. All = every request's rows and rest + `ticket[noTicket]` + `ticket[unknownKey]`. Units are deduplicated by line in `with`. Probe 1 survived (F3).
- Stage run twice (d): fit on a request tab by trace. Probe 2 survived, so T3 does not check it (F4).
- CSS tabs (e): fit -- no script. The CSP line is untouched (TestPageTabs checks it page-wide). Ids `rq-{{$i}}`; the label is a text node escaped by html/template; `checked` only when `eq $i 0`; `:focus-visible` outline; `flex-wrap` with the panels at `flex:0 0 100%`; one group name `rq`.
- Deviations (f): fit -- T5's emptied journal is a legitimate no-request world. Testing only `&` is accepted, since the journal refuses `<` and `"` in a ticket (this claim was not re-run). The index-only id is checked (`id="rq-2"` beside the `A&amp;B` label).
- Second-sum prefix (Lead observation): agree, fit_with_fixes (F5).
- tests: fit_with_fixes -- 1 kill and 2 survivors in 3 probes; expected values are hand-derived (comment on TestStageTabs, TestPageStages tab rows); no new file; one duplicate negative check (F6).
- DUPLICATION AND CONSISTENCY: F2 (find-or-append three times: runsOf, stageRows, mergeStages) and F1 (a second reconciliation verdict with a rule that differs from summary()).
- CODE QUALITY: none found beyond F2. No function over 60 lines or 3 nesting levels (stageTable 25 lines, byRequest 18). The removed text keys have no reader left (grep below).
- one road: fit -- no language, project or harness branch. Texts go through `b.t.f`, except the separator ` · `, which carries no language.
- factory node: fit -- the spec answers `project differs: n/a`, `free agent: no` and `harness: unchanged`. The diff reads only capture output.
- VARIETY: F1 is the unknown-value case: an unknown sum turns into a pass word. Nothing blocks a stage.
- seams: fit -- the shared table markup moved verbatim into `{{define "table"}}`, plus an additive `else if .Total`. Every view still renders through it, and TestPageViews passed in the control run.
- class completeness: walked the siblings named in the dispatch. Summary totals: summary() sum_same vs stageTable check (F1). By ticket request rows: walkTickets covers spans + no ticket + unknown, the same set as All. Page tabs CSS: the `.pills` page tabs are unchanged, and `.panel{display:none}` is shared with no clash because the selectors are scoped by `.rq`. The launch table's Second sum column carries the same prefix (F5).

## Findings

F1 (blocking). page.go::stageTable sets `verdict = agree` whenever `tokenTotal` and `price` strings match. That includes sums with unmeasured parts.
- Input: world D of TestEveryViewMarksUnfound (units only, `D: session not found`).
- Wrong output: All's Sum shows tokens `unknown` and price `unmeasured: ...`, and whole() gives the same strings, so the check row says `agree`.
- On the same page, summary() says `not compared` for these figures ("a sum with an unknown part is never said to agree").
- So an unknown becomes a pass, and two verdict rules apply to one figure. The test walk does not catch it, because the check row's text matches no pattern and `agree` is not a mark.
- Fix: in page.go::stageTable, before the comparison, set `if b.complete(all) != b.t.f("complete") { verdict = b.t.f("not_compared") } else if <equal> { verdict = agree }`. This is the summary() rule.
- Add a row in TestEveryViewMarksUnfound: add `"^The rows add up "` to the `by_request` patterns of cases A-D, so the check row must carry `not compared`.
- The spec owner should add the unknown edge to Item 2.

F2 (blocking, code quality and spec fit). page.go::byRequest builds All by `mergeStages(allRows, rows)` request by request.
- Item 2 asks for "the order of its first launch" on every tab.
- Input: r-1 launches plan at :10 and final at :50; r-2 (started later) launches plan at :20 and check at :30.
- Wrong output: All shows plan, final, check. The right order is plan, check, final.
- mergeStages also re-implements stageRows' find-or-append loop (page.go stageRows and mergeStages, the `slices.IndexFunc ... append(&stageRow{name})` pair).
- Fix: build the All rows with the same walk:
  - give page.go::stageRows a run list (`stageRows(runs []*run, members []member)`);
  - have runsOf accept "" for every request (or add an `allRuns()` over b.launchList);
  - call `b.stageRows(allRuns, b.members)` for All and delete mergeStages.
- The rest is then the members in no launch (no ticket, unknown, and every request's outside rows), as Item 2 says.
- Add an order row to TestStageTabs with two interleaved requests.

F3 (non-blocking, tests). Probe 1 (`allRest := ticket[noTicket]`, dropping `unknown` from All) survived TestEveryViewMarksUnfound. No world has a member under the ticket key `unknown`, for example a caller unit (capture.go Unmeasured with no Request) whose session started no request.
- Fix in page_test.go::TestStageTabs, T5 world: add such a unit and assert that its line is in All's Sum cell. After F1 the check row says `not compared`.

F4 (non-blocking, tests). Probe 2 (`return x.name == r.stage` changed to `return false` in stageRows) survived TestStageTabs. The test reads only the All tab, where mergeStages merges the two `plan` rows again, so T3 is not checked on the request tab.
- Fix in page_test.go::TestStageTabs: also assert the QA-1 tab's first rows, `[plan 2 2] [build 1 1]` (`rows[4..5]`, after All's 4 rows).
- After F2, All no longer re-merges, so this row would also kill the mutant on All.

F5 (non-blocking). The Second sum cells repeat the column head, e.g. `second sum: not measured: resumed session` (seen in the probe 3 output). The same rule applies to by_agent_launch, whose head is also `col_second_sum` ("Second sum").
- The cut belongs at the one producer: capture.go::notMeasured and ::verdict (9 `"second sum: ..."` returns). Their only reader is page.go::(*builder).second, and both tables get it.
- This touches 16 pins (reconcile_test.go 14, capture_test.go 2), and capture.go is a non-goal of the spec, so widening the owns is the Lead's call.
- Fallback within the owns: `strings.TrimPrefix(r.Verdict, "second sum: ")` in page.go::second. That is a second copy of the producer's literal, so it should carry a node for the producer cut.

F6 (non-blocking, tests). page_test.go::TestStageTabs checks `strings.Contains(sec, "<script")`, which duplicates the page-wide check in page_test.go::TestPageTabs. Cut that clause.

## Seam and class notes
- By ticket and the All tab now share one membership set, walkTickets' (spans, no ticket, unknown). F2's single walk keeps it, because the members in no launch fall out as the rest.
- TestPageTabs now expects ` checked` twice. A later view with its own tabs must update that count; the test's comment names the reason.

## Spot-checks
- Rows outside a span carry Request "" (capture.go::rows sets `row.Request = ""` when it finds no span). So ticketKeys never yields a non-span id for a row, and (c) holds for rows.
- runsOf order is launchList order, which is journal order (index dedups one At). On a request tab, stageRows' name merge keeps the first-launch order. Traced, plus the QA-1 tab in the probe 3 output: plan, check, outside stages, Sum.
- Removed keys col_stage_run, col_ticket_session, col_state_launches, col_stages_duration: grep over the tree found 0 hits. Positive control, same grep shape: col_stage, col_launches, stage_sum and tab_all are found.
- Builder witness: gofmt shows no output, and the narrow run is green (control below). The branch is not pushed (`git branch -r --contains` is empty), so there is no CI run for the ratchets to read.

## Probes (forge/tools/mutate_once.py --root /home/user/wt/t-10711LOQ, package tools/dashboard; tree clean before and after)
1. page.go byRequest `allRest := ticket[noTicket].with(ticket[unknownKey])` changed to `allRest := ticket[noTicket]`, test TestEveryViewMarksUnfound: control PASS, mutant PASS, `outcome: survived` (F3).
2. page.go stageRows `return x.name == r.stage })` changed to `return false })`, test TestStageTabs: control PASS, mutant PASS, `outcome: survived` (F4).
3. page.go byRequest `allRest.with(rest)` changed to `allRest`, test TestPageStages: control PASS. Mutant FAIL at page_test.go:634 (All Sum `3 4 60`, check `differ`), `outcome: killed`. This was an assertion failure, not an import error.

## Trail
- Read: the spec 20261220-dashboard-stage-tabs.md (whole) and the whole diff.
- Read page.go: group, with, groups, merged, index, whole, ticketKeys, launchKeys, price, tokenTotal and complete (lines 310-600); summary and runsOf (713-770); walkTickets, byTicket, launches, second (905-1035).
- Read capture.go: rows (540-570) and notMeasured (690-716). Read page_test.go lines 200-240 and 578-592.
- Read price.go: the Money and Rat types (grep).
- factory/RULES.md: read for the universality questions only (one road, factory node); not re-read whole.
- Control: `git status --porcelain` printed nothing; `GOWORK=off go test -count=1 -run '^(TestStageTabs|TestPageStages|TestEveryViewMarksUnfound|TestPageViews|TestPageTabs)$' .` gave `ok factory/tools/dashboard 0.057s`; `gofmt -l .` printed nothing.
- After the probes, `git status --porcelain | wc -l` gave 0.
