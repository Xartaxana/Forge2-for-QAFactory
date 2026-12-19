# Re-review t-10662LOQ: N4 PAGE fix round 1 (w/t-10656LOQ, `git diff 9c39f575..4c343118`)

Against review t-10659LOQ and the Lead's rulings (n4r2.given.md). Builder hand-back: n4r2.handback.md.

## Verdict lines
- page.go / cmd.go / capture.go seam (N4 PAGE, fix round 1): blocker -- 5 blocking findings (R1-R5); failure_class capability. R1 is the F1 class not closed: an unfound caller session still leaves the agent, model, day, no-ticket and top-tools sums saying `complete` or bare figures.
- knowledge Value / lookupKey (keys.go, cli.go): fit -- F8a and F12c done; one production reader (page.go:166), test updated.
- dashboard.yaml + forge/batteries.json: fit_with_fixes -- R4 (dashboard.yaml:34, stale view title). batteries.json is da58e940's file plus the one money row (diff below). It is additive.
- Tests (Q5): fit_with_fixes -- 2 of 3 mutants killed. M3 (union dropped) survived: R2. The F1 row covers ticket and summary only (R1 names the row to add).
- UI (both screenshots read): fit -- F6 done (see the F-table).
- One road: fit -- `vcs_marker` is gone. Every project gets `.gitignore` `*` with the folder (page.go:74-79), whatever its VCS. Spec text residual: R7.
- Factory node: fit -- the hand-back carries `project differs:`, `free agent:` and the harness answer.
- VARIETY: blocker -- R1. An unmeasured unit reads as a known `complete` sum in 4 views.
- Architecture: blocker -- AR-27/AR-28 are named in the commit. The producers `Unmeasured` + `Started` have one reader, `joins` (page.go:220-225), and it starves the agent/model/day/no-ticket sums (R1). `Captured.Best` still has no reader (moved N4b by ruling).
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- R3 (prompt-token sum cloned from price.go:306). There is also a second unit matcher in byAgent launches (page.go:467-471, see R1). The F8 items are closed.
- CODE QUALITY: fit_with_fixes -- R5 (string sort of times). No function is over 45 lines (awk over page.go). Nesting is at most 3 (timelines 303-324, byAgent 455-489).
- class completeness: surface "a sum word over Captured", walked one by one: summary, its 3 groupings, by ticket (ticket, request, tail, no ticket), agents, launches, by model, by day, composition, hot share, top tools, active time, request counts. Marked correctly: summary, groupings, ticket/request/tail, launches, composition, hot share. Not marked: agents, by model, by day, no ticket, top tools. Also not marked: the `0` / `0s` cells of a group that has no rows (R1).
- probe: 3 runs on mutate_once.py; 2 killed, 1 survived (Probe).

## Prior findings
- F1: not closed -- R1.
- F2: fixed. place writes `*` whenever it makes the folder, and a deleted one stays deleted. The unsafe page_test row is replaced. M2 killed.
- F3: cap fixed (`from = at - min(gap, active_gap_s)`, page.go:316-320) and union written (327-349). The union is untested (R2). "Record" is read as "model request" (R6).
- F4: fixed (`wait_why` in the view and in the summary `Waiting` row). The view title is stale (R4).
- F5 data: fixed. The tariff date reads `Total.Dates` (page.go:398-407). The hot share is shown, and each row has a Complete column. The visual items are moved to N4b, as ruled.
- F6: fixed. At 1160 the tail cell has `colspan="7"` and spans the table. At 390 no text is cut at the page edge: wide tables scroll inside `.wrap`, and Summary and Warnings wrap fully.
- F7: fixed. `Amount` (price.go:370-375) is shared with capture.go:689. The claim "18 places are exact" holds against numberMask price.go:34 (at most 12 decimals).
- F8 a-e: fixed (lookupKey keys.go:247-260; cmp.Or; Amount; loadConfig once, cmd.go:34; Stages on Captured).
- F9 a-c: fixed (cells comment; readLimits refusal at page.go:48-52, TestLoadConfigLimit; lang_other redacted).
- F10: fixed. Each of the 9 views has its own figures, and an empty list fails. The mechanisms rows now hold.
- F11: fixed. folderState sits in Build (page.go:130-132); TestPageNotBuilt calls Build directly.
- F12a, F12c: fixed. Positive control: `line_cap_bytes` is still found at claude-code.yaml:151 and transcript.go:76. F12b moved to N4b.
- F13: fixed. The hand-back has the harness, siblings and battery answers; the commit names AR-27, AR-28.
- price.go `Incomplete` comment: fixed (4 forms).

## Findings
R1 (blocks; F1 class, AR-27/28, money battery row "a part with no row at all ... marks every sum it belongs to"; ruling F1 names "agent" explicitly). `joins` (page.go:220-225) attaches a unit with `Request == ""` only to groups holding a row of its own session, or a request that session started. An unfound caller session has neither in the agent, model, day or no-ticket groups. Witness: a scratch copy, TestWitnessD, a complete priced world (C ok) plus `start(... "D", "r-00000002", "QA-2")`, with D having no transcript. Output:
- summary: `$0.0000003 (incomplete: D: session not found)`, `not compared`
- by_ticket: `no ticket | 0 | 0s | in 0, out 0, ... | none | complete`
- agents: `caller | 2 | 3s | in 2, out 4, ... | $0.0000003 | complete`
- by_model: `m1 | 2 | 3s | ... | complete`; by_day: `2026-12-19 | 2 | 3s | ... | complete`
- top_tools: no note.

D is a caller session, so its unread caller rows belong to the `caller` agent sum. Its rows outside its span are `no ticket` rows (label(), BOUNDS). Their model and day are unknown. Every row says `complete` while the page total says incomplete. The 1160 shot hides this: the agents and model rows there are incomplete only through C's child and L1.

Neighbours: in the same witness, QA-2 shows `0` model requests and `0s` active time. That contradicts tokens()'s own rule at page.go:271 ("no row and an unmeasured part is not a known 0"). The builder's siblings answer exempts top_tools as "counts" and active time as "not a sum". Both are figures over an unread transcript.

Fix:
- A unit with `Request == ""` whose session started requests (a caller session) joins the `caller` agent row and the `no ticket` row.
- by_model and by_day each carry the units whose model or day is unknown: every row marked, or one `unknown` row holding the lines.
- top_tools gets composition's `incomplete:` note.
- cells() prints the count and the time as `unknown` when the group has no rows and a `why`.
- byAgent's launch matcher (page.go:467-471) should be one rule with `joins`, not a second one.

Test row to add: the witness world above, asserting `incomplete` on the caller, no-ticket, model and day rows.

R2 (blocks merge; Q5, surviving mutant). `if from.Before(end) {` -> `if false {` (the union dropped, so overlapping intervals are summed) survives TestPageViews. Within one file the intervals are disjoint by construction (from >= prev), so the mutant is equivalent there. It is not equivalent across files: a caller and a child file overlapping in time get double-counted. The pageWorld child is absent, so no row has two files. The Lead's F3 ruling ("a ticket's time is the union over its rows") has no row. Add one: a present child file whose requests overlap the caller's, with the ticket's time counted once.

R3 (blocks merge; duplication). hotShare page.go:538 `prompt := sum["in"] + sum["cache_read"] + sum["cache_write"] + sum["cache_write_1h"]` re-implements price.go:306, the same formula and the same kind list (page.go:532). The spec closes "prompt tokens = in + cache read + both writes" as `estimate, not verified`, so when that is corrected two homes would drift. Extract one `promptTokens` / prompt-kind list in price.go and use it in both places.

R4 (blocks merge; a lying label, F4 neighbour). dashboard.yaml:34 `"title_human_wait": "Waiting between model requests"` is still the nav and section title (both shots). The view now says that idle time between model requests is NOT shown as waiting. Retitle it to the person's waiting, e.g. "Waiting for the person".

R5 (blocks merge; code quality). timelines sorts by the `At` string (page.go:314: `cmp.Compare(x.Req.At, y.Req.At)`), while parse is RFC3339Nano. Input: one file holding `...T10:00:09Z` and `...T10:00:09.500Z`. Since `.` < `Z`, 09.5 sorts first. The 09Z row then gets `from = at + 0.5s`, an inverted interval, and adds nothing. A `+02:00` offset misorders by hours. Sort by the parsed time, which the loop already computes.

R6 (does not block this round; spec fit, moved). 1b section 2 TIME says "gap to the previous record of the same file". The page measures from the previous model request, because Captured hands over no record times (`Read.Humans`, `ToolAt` stay in capture). In pageWorld, human 10:00:00 -> c1 10:00:02 adds 2 s under the spec, so the spec as written gives 2m9s and the test pins 2m7s. The deviation is not named in the hand-back. Proposed: extend node N4b's F4 handover item to "capture hands record times (person messages, tool calls) to the page; active time from the previous record" (owner: the Lead). Until then the page or hand-back names the deviation.

R7 (spec class, failure_class spec; for the Lead, not the builder). The 1b spec's `project differs:` line still says "another VCS or none -> nothing written for it, the place printed once", which contradicts the Lead's F2 ruling now in code. The fix belongs to the Lead in this round: edit the spec line to match the ruling.

## Tests (Q5)
- Killing power: M1 (F1 Started join) killed; M2 (F2 gitignore write) killed; M3 (F3 union) survived (R2).
- Expected-value sources: TestPageViews states its hand counts (5 requests; $0.000165 = 3 x 0.000055; 2m7s; 23.0%). The 2m7s source rests on the request-gap reading (R6). TestPageKnownSmallSum states 2 x 15 x 0.01 / 10^6 and 3 of 13.
- Red-before lines: read; each is an assertion FAIL on old code, not an import or collection error.
- A row per behaviour: missing rows are R1's world and R2's overlap. No duplicate rows (grep `func TestPage`: Views, KnownSmallSum, LoadConfigLimit, Place, NotBuilt, Language).
- World builds: TestPageKnownSmallSum adds a second, complete world. It is needed because pageWorld is incomplete on purpose. The count of world builds per file stays as review t-10659LOQ noted.
- Battery (money): the absent kind is in hotShare's unknown path and in price_test; the tier edge and the empty correction path are in price_test (n/a on the page); the missing rate is `m"1`; one unknown part is QA-2; the comparison is `not compared`; the new row is met only partly (R1).

## Seam and class notes
- capture.go (N2's accepted file) is touched additively. It adds `Row.File`, `Captured.Stages` and `Started`, and `started()`. `rows()` gains a parameter, and its 3 call sites are internal. Nothing is reordered.
- `knowledge.Value` changes its signature. It has one production reader (page.go:166); grep over factory finds no other.
- forge/batteries.json is new in this tree. It equals da58e940's file plus one money row (`diff` below). At merge, take main's file plus the row, as the hand-back says.

## Spot-checks
- Cyrillic: 0 in the 10 touched files and in the commit body (python `[\u0400-\u04ff]`; control "Вид" = 3). My first grep -P was miscalled (locale) and is discarded.
- CRLF: 0 in all touched files. `gofmt -l` over dashboard and knowledge printed nothing.
- vcs_marker, VCSMarker, col_gaps: 0 hits over factory .go/.yaml/.json. Control: line_cap_bytes hits 2.
- CI: no run read; the branch's ratchets are CI's.

## Probe
Before the first mutant, `git status --porcelain` printed nothing. The control was the DoD run in the tree, green (Trail), and the runner ran its own control (`ok`) before each mutant.
- M1 page.go:224 `return sessions[u.Session] || slices.ContainsFunc(...)` -> `return sessions[u.Session]`, TestPageViews: killed (page_test.go:106, by_ticket lacks the QA-2 row).
- M2 page.go:78 `return s.Create(folder+"/.gitignore", []byte("*\n"))` -> `return nil`, TestPagePlace: killed (page_test.go:207, no .gitignore).
- M3 page.go:339 `if from.Before(end) {` -> `if false {`, TestPageViews: survived.
- After the probe, status printed nothing.

## Trail
- Read: brief crn4b; n4r2.given.md; n4r2.handback.md; review t-10659LOQ; spec 20261213-dashboard-cost-capture-spec.md (project differs, TIME, N4 Delivers); the whole fix diff; transcript.go:175-205; price.go:28-34, 296-308, 365-375; both PNGs.
- Witness: /tmp/claude-0/s/381213511738/scratchpad/t-10662LOQ-1/factory/tools/dashboard/witness_test.go (TestWitnessD), output quoted in R1.
- batteries: `git show da58e940:forge/batteries.json | diff - <branch file>` shows one changed line (the money row and case added).
- DoD control (`cd factory && go test -count=1 ./tools/dashboard/ ./tools/knowledge/ ./tools/rows/ | tail -4`):
```
ok  	factory/tools/dashboard	0.417s
ok  	factory/tools/knowledge	0.509s
ok  	factory/tools/rows	0.652s
```
