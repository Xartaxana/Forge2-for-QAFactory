# Re-review t-10720LOQ of t-10718LOQ fix round 1 (L-546LOQ, owner W-671LOQ): dashboard trim

Diff: `git -C /home/user/wt/t-10718LOQ diff daf76e24..cc12083e` (page.go, page_test.go; +36/-38) and the commit message of cc12083e. Earlier verdict: 20261220-t-10718LOQ-dash-trim-review.md (F1-F5). Critic: t-10720LOQ.

## Verdict

verdict: blocker -- 4 findings (R1-R4), all small and all fix before merge; failure_class: capability

- F1, tokensOf replaces the clone: fit -- with one Q5 hole (R4). `tokens(g)` is now `tokensOf(g, kinds)` (page.go:532). `kinds[:2]` is gone, so F1(a) is fixed. The card lists unknown kinds in SumTokens order, the same order as the Summary row, so F1(b) is fixed.
- F1 deviation, first-seen order instead of "the order of ks": sound. The dispatch's two clauses conflict. If unknown kinds were sorted in ks order, `tokens()` with ks = `kinds` would reorder the Summary's `unknown:` list from first-seen to kinds order (capture.go addKinds/addOnce). That breaks the edge "tokens() output is byte-identical". My F1 also asked for "unknown filtered to ks in its own order" (unknown's order). The measured parts still follow ks, so the card keeps `in`, then `out`.
- F2, the unread `cardOf["tokens"]`: fit -- the key is dropped. The comment at page.go:181 lists the five keys that page.go:233-235 reads.
- F3, by_request in TestPageUnread: fit -- page_test.go:499. The control run is green.
- F4, the pin comments: blocker -- R1. (a) and (b) are fixed in text. The (c) comment is fixed, but its pin is still not scoped to the row, and the (a) pin lost its target in this round (R2).
- F5, the factory node answers: fit -- cc12083e carries `project differs: n/a`, `free agent: no`, `harness: none named` and `AR-27`, as proposed.
- sibling, markPrice walks Tabs: blocker -- R2, R3. The Tabs loop works: mutant 3 is killed by the new Sum pin. Two gaps remain. The By ticket half of markPrice is no longer pinned (R2). The Sum price the pin names renders white (R3).
- tests (Q5): blocker -- R1, R2, R4.
- DUPLICATION AND CONSISTENCY: fit -- none found. I grepped `SumTokens(|tokens_unknown` in non-test files of tools/dashboard. One builder, tokensOf, remains for the in/out cell. The other SumTokens callers (tokenTotal, page.go:585, ring) were there before this diff and are outside it.
- CODE QUALITY: fit -- tokensOf (page.go:537-559) has 23 lines and depth 3. No result goes unread. `slices.Clone(v.Tables)` keeps v.Tables from aliasing on the append. Row writes reach the shared Rows arrays, which is the old behaviour.
- one road: fit -- no language, project or harness name is in the diff.
- factory node: fit -- see F5.
- VARIETY: fit -- the card names an unknown in or out kind (TestTokensInOut row 2). Nothing blocks and nothing defaults to 0.
- architecture: AR-27 is named in cc12083e. There is still one producer (page.go:757) and one reader (page.go:234).
- edges: `tokens()` is byte-identical (traced: the filter over `all` ⊆ `kinds` is the identity, and the parts loop is unchanged); the card keeps in, then out (ks order); an unknown in or out keeps its word (TestTokensInOut).
- hygiene: page.go and page_test.go are LF before and after (0/0 CR). The commit message is English.
- class completeness: the axes walked were each pin the sibling's change could satisfy twice (R2), each pin that is not scoped to its row (R1), the CSS cascade over the money class (R3) and the filter's killing power (R4). `forge/siblings.md` has no dashboard axis (round 0, T2 of the earlier review).
- probe: 3 runs: mutants 1 and 2 survived, mutant 3 was killed (Trail).

## Findings

R1 (fix before merge; Q5, residual of F4c). page_test.go:532 pins `<td>general chat</td>` and `<td>2s (unknown: 1 requests with no time)</td>` as two separate substrings of the view. The Sum row carries the same cell (observed, Trail T3), so the pin passes wherever the untimed request lands. If it were sent to plan, the general chat row would still exist (C's own request), and the Sum would still print the cell. Fix: one row-scoped string, `row("general chat", "", "", "2", "30", "2s (unknown: 1 requests with no time)")` (the helper is at page_test.go:425). That string matches only the general chat row (T3).

R2 (fix before merge; Q5, a pin this round emptied). The page_test.go:650 comment says the `<td class="money">$0.0000009</td>` match is "By ticket's QA-1 row". markPrice now also marks the by_request Sum, whose price cell is the same string (the regex at page_test.go:654 matches it). If page.go:133 `tables := slices.Clone(v.Tables)` became `var tables []tbl`, By ticket, Summary and the other table views would lose their amber. Line 650 would still pass on the Sum cell, and every other test strips the class (page_test.go:68). I traced this and did not run it, because the probe budget was spent. Fix: anchor line 650 on the QA-1 row of by_ticket, as line 654 anchors on `tr class="total"`. Read index.html once for both pins.

R3 (fix before merge; fit to the dispatch). The builder's note holds. The template prints `<td class="money">` on the Sum (page.go:1220), but `tr.total td{font-weight:700;color:#e6e9ef}` (page.go:1243, specificity 0,1,2) overrides `.money{color:#FDB022}` (page.go:1236, specificity 0,1,0). So the Sum's $2.5248388 is bold white in the dashboard-request-tab image, while every stage and agent row is amber. The dispatch's words are "the stage table's prices are amber". The new pin (page_test.go:652-653, "carries the amber cell") pins the one row that is not amber on screen. This is within this round's reach: the CSS is in page.go, which the diff already touches, and the row is the sibling's own. Fix (one rule): add `tr.total td.money{color:#FDB022}` after the `tr.total td` rule. The alternative is for the Lead to keep totals white on purpose. Then the pin moves to a stage row and the comment says the Sum stays white. The choice is the Lead's. The dispatch's words point to amber.

R4 (fix before merge; Q5, a surviving mutant in new behaviour). The `slices.Contains(ks, k)` filter in tokensOf (page.go:540) is what keeps the cache kinds off the card. Mutant 1 replaced it with `k != ""` and survived both TestTokensInOut and TestPageCards. In every world those tests use, all three cache kinds are measured. Failure scenario: a request with `cache_read` unmeasured and in/out measured. The card prints `in 7, out 9` today, and the mutant prints `in 7, out 9, unknown: cache_read`. That is the cache breakdown the owner removed (W-671LOQ), coming back as a word. Fix: one more case in TestTokensInOut (page_test.go:691-701). Set `full["cache_read"] = hostadapter.Count{}` with in and out present, and want `in 7, out 9`. This uses the same world and the same table.

## Seam and class notes

1. Earlier Seam note 2 (the stage-table money class) is absorbed by this round's sibling. No node is owed.
2. In the image, the check row ("The rows add up to the total") is also `tr.total`, and its price cell is empty. R3's CSS rule changes nothing visible there.

## Spot-checks

- S1, byte-identity of `tokens()`: the old body (`git show daf76e24:…/page.go`) and the new `tokensOf(g, kinds)` are the same, line for line, apart from the filter. addKinds appends only members of `kinds` (capture.go:660-667), so the filter keeps every element of `all` in order. The negative claim "no other card or test reads the Tokens card" has a positive control: `grep -n "Tokens</p>" *_test.go` hit page_test.go:554 only.
- S2, the cascade: Read page.go:1236 and 1243. The image shows the Sum price white and the sub rows amber. `tr.sub{color}` is set on the tr, so `td.money` wins there, as expected.

## Trail

- T1 control: `go test ./tools/dashboard/ -count=1` printed `ok factory/tools/dashboard 2.526s`; `python -B forge/tools/go_checks.py errcheck` printed `errcheck: 0 findings`; `git status --porcelain` was empty at cc12083e before and after every probe.
- T2 probes (`python -B forge/tools/mutate_once.py --root /home/user/wt/t-10718LOQ --target factory/tools/dashboard/page.go --package tools/dashboard`; each run had a control PASS beside it):
  - mutant 1: `if slices.Contains(ks, k) {` became `if k != "" {`, `--test TestTokensInOut`, `outcome: survived`.
  - mutant 2: the same mutant, `--test TestPageCards`, `outcome: survived`.
  - mutant 3: `tables = append(tables, t.Table)` became `_ = t`, `--test TestPageStages`. It printed `page_test.go:655: the by_request Sum price cell is not amber` and `outcome: killed`.
- T3 observation, not a probe: a copy of factory/ in /tmp/claude-0/s/381213511738/scratchpad/t-10720LOQ-1 with one logging test of TestPageUntimed's launch world. by_request shows `<tr><td>general chat</td><td></td><td></td><td>2</td><td>30</td><td>2s (unknown: 1 requests with no time)</td>…` and `<tr class="total"><td>Sum</td><td>1</td><td>1</td><td>2</td><td>30</td><td>2s (unknown: 1 requests with no time)</td>…`. The plan row shows 0 requests. The review tree was not touched.
- T4 read: the earlier review; the diff and cc12083e message; page.go:128-148, 181, 220-235, 528-560, 757, 1220, 1236, 1243; page_test.go:415-425, 545-560, 645-656, 685-701; capture.go:651-672; price.go:28; the image dashboard-request-tab.png.
- T5 greps: `SumTokens(|tokens_unknown` and `"in", "out"` (non-test); `class=\"money` in the tests (lines 68, 650, 654); CR counts of both files; Cyrillic in the added lines: 0.
- CI ratchets: not read. They are the batch canon's.
