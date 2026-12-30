# Re-review t-10715LOQ of builder t-10711LOQ, fix round 1 (diff 05c0097a..9830886d)

verdict: blocker
failure_class: capability (one new nesting level in page.go::stageRows; every fix and owner item of the round is in place)

## Fix and owner-item lines

- F1: fixed: page.go::stageTable `switch`, `case b.complete(a) != complete || b.complete(e) != complete -> not_compared` before the equality, so it is the summary() rule, checked on both sides. TestEveryViewMarksUnfound carries `^The rows add up ` in by_request cases A-D. The unknown edge is in the spec's Fix round 1 section.
- F2: fixed: mergeStages is deleted. All = `b.stageRows(b.runsWhere(all), b.members)`, the same walk as a request tab, over launchList, which is the journal order. The rest is the members in no launch. TestStageTabs has the interleaved world (r-1 plan :10 / build :50, r-2 plan :20 / check :30) and expects `[plan check build]`. Probe 3 kills it.
- F3: fixed: page_test.go::TestStageTabs `lone` world. The unit X ends with no start. The test expects it in All's general chat row, not in QA-1's, and All's check says `not compared`. The old probe-1 line is gone: All's rest is now the members in no launch, not a ticket-key union.
- F4: fixed: TestStageTabs reads QA-1's rows 4-8: plan, two agent sub-rows, build, Sum.
- F5: fixed: cut at the producer. capture.go::notMeasured (5 returns) and ::verdict (3 returns plus the `differs:` head) lose `second sum: `. 14 pins in reconcile_test.go and 2 in capture_test.go are updated. There is no TrimPrefix copy. The sibling, the launch table's Second sum cells, comes from the same producer through page.go::second, its only reader (grep `Recon` / `.Verdict`). Fixed with the rest.
- F6: fixed: the `<script` clause is gone from TestStageTabs. TestPageTabs keeps the page-wide check.
- owner `general chat`: fixed: dashboard.yaml `outside_stages: "general chat"`. Its only reader is page.go::stageTable (grep `outside_stages`, 1 code hit), so the label shows on every tab.
- owner Agents column and sub-rows: fixed with fix 2 below: the column follows Stage on every tab. The count is `len(r.subs)`, the distinct sessions. It is empty on general chat. The Sum shows the distinct sessions over all rows. Sub-rows (`trow{Sub:true}`) appear only when `subRows && len(r.subs) > 1`, that is, only on a request tab. They are labelled `agent %d (%s)`, in first-launch order, and are never added to the Sum. Their figures add up to the stage row because both are built from the same launches by `group.with` (probes 1-2 kill; screenshot rq-1: free_check [private] = [private] + [private], $[private] = $[private] + $[private], 6 = 3 + 3).

## Verdict lines

- tests: fit -- 3 probes, 3 kills. The expected values are worked out by hand in comments (sub-rows 15 + 15 = 30). The rows the spec asks for are there: agents on All and on a request tab, sub-rows, and their sum. No duplicate row. No new file.
- DUPLICATION AND CONSISTENCY: fit -- the find-or-append loop now exists twice instead of three times. `named` (page.go:787) serves both stage rows and sub-rows. runsWhere keeps its own loop over `*run`, keyed by stage+session, a different type and key. grepped: `slices.IndexFunc` in page.go.
- CODE QUALITY: blocker -- fix 1 (nesting).
- one road: fit -- new texts go through `b.t.f` (`col_agents`, `agent_sub`). No branch on language, project or harness.
- factory node: fit -- the spec's answers stand (n/a / no / unchanged). The diff reads capture output only.
- VARIETY: fit -- an unknown sum now says `not compared` and blocks no stage. A session id of unknown form goes to fix 2.
- seams: fit -- capture.go is touched only in its verdict literals, which the spec's fix round allows. runsOf keeps its signature for requestsCard.
- class completeness: the F5 sibling (launch table) is fixed with the producer. Readers of the old `second sum:` literal: 0 in factory/ (grep `-i 'second sum'`). The hits left are comments and forge specs, prose that records history. Positive control: the same grep finds `col_second_sum` in dashboard.yaml.

## Findings

1. (blocking, code quality) page.go::stageRows, lines 806-814: nesting is now 4 levels (`for runs` / `for launches` / `for x` / `if v != ""`). Before the round it was 3, and the cap is 3. Fix: add a method `func (r *stageRow) add(g group, v string) { r.launches++; r.g = r.g.with(g); if v != "" { r.second = addOnce(r.second, v) } }` and in stageRows replace the inner `for _, x := range ...` with `row.add(g, v); named(&row.subs, r.session).add(g, v)`. Behaviour stays the same, and TestStageTabs keeps it.
2. (non-blocking, spec fit) page.go::stageTable, line 846: `s.name[:min(8, len(s.name))]` cuts BYTES, but the spec asks for "the first 8 characters of the session". A session id with a multi-byte character before byte 8 is cut mid-rune and renders as invalid UTF-8. The journal does not restrict a session to ASCII (journal.go::safeEvent checks only the `printed:` prefix). Fix: `r := []rune(s.name); string(r[:min(8, len(r))])`.

## Seam and class notes

- The yaml key `outside_stages` now holds `general chat`. The spec names the key, so this is kept and is no finding.
- All now lists the launches of every journal stage event, including a request that has no span. Before, those launches were not shown, and their members went to the rest. The Sum is a union either way, so no figure changes.

## Spot-checks

- Builder errcheck claim: page_test.go:621-624 checks the Atoi error now (read).
- Screenshot rq-1 read: Agents 1/1/2/1 and the Sum's 5. The sub-rows have empty Agents cells and are not bold. The check says `agree`.
- CI: 9830886d is not pushed (`git branch -r --contains` is empty; the REST check-runs call answers 422 `No commit found`), so there is no CI ratchet run to read.

## probes (forge/tools/mutate_once.py --root /home/user/wt/t-10711LOQ, --package tools/dashboard, --test TestStageTabs; each control PASS)

1. stageTable `sessions[s.name] = true` changed to `sessions[s.name], launches = true, launches+s.launches`, so the sub-rows go into the Sum. Mutant FAIL `row 8 [Sum 3 6 3], want [Sum 3 3 3]`. outcome: killed.
2. stageTable sub-row `s.g` changed to `r.g`. Mutant FAIL `row 5 [agent 1 (S1)  1 2]` and `sub-rows do not sum to the stage row`. outcome: killed.
3. byRequest `b.runsWhere(func(journal.Stage) bool { return true })` changed to `append(b.runsOf("r-00000001"), b.runsOf("r-00000002")...)` (the old request-by-request order). Mutant FAIL page_test.go:773 `All in the order [plan build check]`. outcome: killed.

## Trail

- Read: the review (F1-F6); the spec's whole text, Fix round 1 included; the whole diff 05c0097a..9830886d.
- Read page.go: complete (572), summary (713-750), runsWhere/named/stageRows/stageTable/byRequest (752-885), second (1022), index/launchKeys/keyOf (400-498). Also journal.go safeEvent/validID.
- Greps: `second sum` (factory, forge), `Recon|.Verdict`, `outside_stages|general chat`, `agent_sub|col_agents`.
- Control: `git status --porcelain` printed nothing. `GOWORK=off go test -count=1 -run '^(TestStageTabs|TestPageStages|TestEveryViewMarksUnfound|TestPageViews|TestPageTabs|TestReconcile|TestCaptureEdges)$' .` gave `ok factory/tools/dashboard 0.196s`. `gofmt -l .` and `go vet .` printed nothing.
- After the probes, `git status --porcelain | wc -l` gave 0.
