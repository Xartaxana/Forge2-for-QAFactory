# Re-review t-10709LOQ of builder t-10707LOQ fix round 1 (diff e0deb77c..413b0ffc, verdict t-10708LOQ, spec L-544LOQ)

verdict: fit_with_fixes -- 0 blocking, 1 fix before merge (N1, a residual of the F4 class the first verdict missed)

## Fix lines

- F1 fixed: page.go::launches -- every launchList key and unknownKey is deleted from `by`, each remaining key (`r|stage open, until X|S|`) prints its own row (sorted), unknown last; TestPageStages s5 at :35 asserts the row `stage open, until 2026-12-19T10:00:30Z 1` and the S sum 5. Probe 1 killed.
- F2 fixed (Lead): spec section "Universality (review t-10708LOQ F2)" carries project differs / free agent / harness.
- F3 fixed: page_test.go::TestPageStages appends the second `stage("10:00:30", "S", "r-00000001", "check", nil)`; expectations kept. Probe 2 (the probe that survived last round) now killed.
- F4 fixed: page.go::requestsCard counts stages and launches from `b.runsOf` over `b.cap.Spans`; `stageRuns/launchCount` gone; TestRequestsCardWithoutView cuts the by_request row from the shipped yaml (fatal if the row is not found) and asserts "2 stages, 3 launches".
- F5 fixed: (a) page.go::tokenTotal + summary row `sum_tokens_total`, the Tokens card repeats `cardOf["tokens_total"]`, breakdown as sub line; unitsOnly -> `unknown`, an unknown kind or a unit -> `<n> (incomplete: <reasons>)`. Probe 3 killed. (b) `card_ticket: "%s list price"`, value = bare price cell. (c) `card.Long` set in Go at > 24 runes, `.card.long .k+.v{font-size:11px;font-weight:400}`; TestEveryViewMarksUnfound case A asserts it on the spend card; `cardRe` takes `( long)?`.
- F5 deviation `<n> (incomplete: <reasons>)` instead of `<n> (incomplete)`: fit -- the summary-row rule of TestEveryViewMarksUnfound (a sum holding a unit carries its line, re-review t-10682LOQ T1) is the stronger rule; my "<n> (incomplete)" was an example and would hide the unit. Probe 3 shows the rule is enforced by the summary row (A/B/C fail), not by the card loop (the card's second value already holds the line).

## Verdict lines

- tests (Q5): fit -- 3/3 probes killed; one new test function, one world; changed expectations of TestPageStages (request 6, outside stages 2, $0.0000009) follow from s5 by hand: c1+s1..s5 = 6 x $0.00000015; s5 after the last launch is "outside stages" by byRequest's own doc. TestPageCards "75" = 5+10+15+20+25.
- one road (Q12): fit -- no language, project or harness branch; three new rows in the package's own dashboard.yaml.
- factory node: fit -- answers now in the spec (F2).
- DUPLICATION AND CONSISTENCY: none found: grepped `range kinds` over factory/ (13 sites): page.go::ring sums the kinds for shares only (never shown), tokenTotal is the one shown total; `utf8.RuneCount` over tools/ (1 hit, the new site = positive control); requestsCard reuses runsOf, no second walk.
- CODE QUALITY: fit -- tokenTotal 20 lines, nesting 1; launches 35 lines, nesting 2; no dead branch. `by[k].rows[0]` cannot be empty: a unit's launchKeys come only from stagesOf, i.e. launchList keys, all deleted before the loop; index() adds rows and units only.
- VARIETY: fit -- an unknown kind, a unit, units only never print a bare token number (probe 3).
- AR-n: AR-27 (never a bare number for an incomplete sum) touched by tokenTotal, kept; producer `capture.labelled` stage-open label and its reader `launches` walked both ways (F1).
- ratchet rows: none; hygiene: CRLF 0/0 in the 3 files at e0deb77c and 413b0ffc; Cyrillic 0 in the diff (positive control: 1 hit in the spec, same grep).
- class completeness: walked the launches table (leftover keys, unknown, duplicate events) and every card: Requests (F4), Project spend, ticket cards, Tokens, Waiting, Three groupings (Long loop over all cards; Values[0] exists for each). Found N1 below.

## Findings

N1 (fix before merge, not blocking; capability -- residual of my own F4 class walk) -- page.go::Build reads `b.cardOf` and `b.tickets`, which only page.go::summary and page.go::byTicket set; both views are data rows of dashboard.yaml exactly as by_request was. Input: a dashboard.yaml without `{"id": "summary"}` -> cards Project spend, Tokens (both values), Waiting for the person and The three groupings render `<p class="v"></p>` (cardOf is `map[string]string{}`, an absent key reads ""); without `{"id": "by_ticket"}` no ticket card is shown and nothing says so. A blank where a sum stands (RULES: an unknown is a word, never blank). Pre-existing since 492e1eb1; the fix diff extends it by `cardOf["tokens_total"]`. Traced, not run (a scratch test would be a write outside the handoff). Fix (smallest, no second computation): in page.go::Build, after the `c.Rows` loop and before `p.Cards`, call `b.summary()` and `b.byTicket()` (results discarded) when their id is not in `c.Rows`, so each side effect runs exactly once; extend page_test.go::TestRequestsCardWithoutView to cut the `summary` and `by_ticket` rows too and assert `<p class="k">Project spend</p><p class="v">$` and `<p class="k">QA-1 list price</p>`. Lead's alternative: move it out as a node with an id and the dashboard builder as owner.

## Seam and class notes

- Diff stat: dashboard.yaml (+3 keys, additive), page.go, page_test.go; capture.go, price.go, serve.go untouched.
- New keys have no code default: `text.f` returns the key on a miss (page.go::text.f), which drops its arguments (e.g. the ticket name of `card_ticket`) -- the same behaviour every formatted key has; the shipped file holds all three. Noted, not a finding.
- By request puts s5 under "outside stages"; the launch table shows it as `stage open, until ...` under r-00000001. Counts agree (both hold it once); the labels differ by each view's spec text.

## Spot-checks

- Demo (page.html in scratchpad t-10707LOQ-2): Tokens card `[private]` = [private]+[private]+[private]+0+[private] = [private] (python); summary `Tokens total` [private]; ticket card `LOCAL-1 list price` / `$[private]`; Requests `5 stages, 11 launches`; no `stage open` row in this demo (grep 0), so F1 is witnessed by the test only; screenshot top.png read: large values fit, no long class needed here.
- Builder witness re-run: matches.

## Trail

- Read: verdict t-10708LOQ; spec sections Universality and Fix round 1; the whole fix diff; page.go Build 185-222, groups/merged/index/launchKeys/launchKey 340-485, tokens/tokenTotal/complete 515-560, runsOf/byRequest 735-795, launches 898-930, composition/ring 965-1030; capture.go stageUnit 500-525, SumTokens/addKinds 651-675; page_test.go TestEveryViewMarksUnfound 170-230.
- `git -C /home/user/wt/t-10707LOQ status --porcelain` -> empty before each probe and after the last; HEAD 413b0ffc.
- `cd factory && gofmt -l tools/dashboard; go vet ./tools/dashboard/ && go test ./tools/dashboard/ -count=1` -> gofmt empty, vet clean, `ok factory/tools/dashboard 2.437s`.
- probe 1 (F1): `mutate_once.py --root /home/user/wt/t-10707LOQ --target factory/tools/dashboard/page.go --old 'row(first.Request, first.Stage, first.Session, "", "", by[k])' --new '_ = first' --package tools/dashboard --test TestPageStages` -> control PASS; mutant FAIL `launch rows [plan 2 plan 1 check 1] (sum 4), want [... stage open, until 2026-12-19T10:00:30Z 1] (sum 5)` -- outcome: killed.
- probe 2 (F3): `--old 'if seen[k] { // two events' --new 'if false && seen[k] { // two events' --test TestPageStages` -> control PASS; mutant FAIL `launch rows [plan 2 plan 1 check 1 check 0 ...]`, `by_request row 2: 2. check|S|2|24 s|...`, `the Requests card` -- outcome: killed.
- probe 3 (F5 a): page.go::tokenTotal `if len(why) == 0 {` -> `if true {`, `--test TestEveryViewMarksUnfound` -> control PASS; mutant FAIL `A absent child: view summary: row holds the unit true, marked false ...: Tokens total | 75 |` (B, C alike) -- outcome: killed.
- `grep -rn "range kinds" --include=*.go factory` (13 hits), `grep -rn utf8.RuneCount factory/tools` (1 hit); `git log -S'cardOf'` -> introduced 492e1eb1.
- CRLF: `grep -c $'\r'` on the 3 files at base (git show) and head -> 0/0; Cyrillic `grep -cP '\p{Cyrillic}'` diff 0, spec 1.
- probe: 3 run, all killed; tree clean after.
