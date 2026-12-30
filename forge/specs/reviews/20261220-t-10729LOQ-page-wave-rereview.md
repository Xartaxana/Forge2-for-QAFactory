# Re-review t-10734LOQ of t-10729LOQ fix round (L-551LOQ): F1-F6 of review t-10731LOQ

Fix diff `f32bec36..3b6adf43` (one commit, page.go and page_test.go) in /home/user/wt/t-10729LOQ. Critic, read-only on the tree. The Lead's ruling of this round is applied as given: a data byte keeps its own bytes in cell text and title, and only html/template escaping applies.

## Verdict lines

- F1 cell struct: fit -- `type cell struct{ Show, Title string }` now backs `trow.Cells`, `card.Values` and `cardOf`. `titleSep`, `showOf`, `titleOf` and the template FuncMap are gone (grep: 0 hits in the package). The compare sites stay `==` on structs: summary `b.price(x.g) == b.price(all)` and stageTable `b.tokenTotal(a) == b.tokenTotal(e) && b.price(a) == b.price(e)`. Data text sits only in `Show` (`plain(name)`, `plain(label)`, `plain(tt.f("unmeasured", ...))`), so it can never move into a title.
- F2 one share rule: fit -- `wholeTotal` is read by `composition` and `ring`. The second loop and the negated condition are gone. Probe P2 killed.
- F3 B from 999,995,000: fit -- `tok(999994999)` gives `999.99M`, `tok(999995000)` gives `1.00B`, half up (`(n+5e6)/1e7`). Rows are in TestFigureWords.
- F4 test rows: fit_with_fixes -- (a), (b) and (c) are all answered, and P1 kills the case that was invalid last round. Two non-blocking fixes: N1 and N2.
- F5 harness answer: fit -- the commit has `harness: yes -- ...`. Its claim holds: page.go names no harness (case-insensitive grep for claude|codex|anthropic|gemini: 0 hits; positive control `cache_read`: 2 hits).
- F6 invariants named: fit -- the commit names AR-27 (wholeTotal), Text shown to a person (the cards repeat the cells, titles included) and Measurement and money (`<$0.01`; a reason line no longer cut).
- tests (Q5): fit_with_fixes -- N1, N2. P1 and P2 both killed.
- siblings (every cell producer listed): fit -- see the Seam notes. None builds a cell by joining text with a separator.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- N1 (test helper clone). Production code: none found. I grepped `titleSep|showOf|titleOf|x1f` (0 hits in page.go) and every `.Show`/`.Title` reader (page.go: the Long check, sum_by_*, the tail line, `behind`, the template).
- CODE QUALITY: fit -- the new functions are `plain`, `fig`, `behind`, `plains` and `wholeTotal`, each under 10 lines and one nesting level. No dead branch: `fig`'s `title == shown` drop is live (composition `228`).
- one road: fit -- every figure still goes through `money` -> `shownAmount`, through `tok`, and through `fig`/`plain` to one template road (`.Show`, `.Title`). The in-band road is gone.
- factory node: fit -- the commit carries `project differs:`, `free agent:` and `harness:`.
- VARIETY: fit -- an unknown kind or unit still keeps its word and a ❌ with its reason, and nothing blocks.
- hygiene: fit -- CR count 0 in both files at 3b6adf43. Cyrillic count 0 in the commit message and the diff (the regex control `проверка` gave 8).
- overall: **fit_with_fixes**. Blocking findings: 0. Non-blocking fixes: 2 (N1, N2), to do in this round.

class completeness: I walked the surface "a figure shown to a person", in two parts.
- Encoding: 0x1f in a model id and in a tool name, with the struct removing the class (every cell has two fields, so no separator can be forged). A `"` in a model id is still covered by TestPageViews `m&#34;1`.
- Magnitude: 999,994,999, 999,995,000 and 1e12. 1e12 gives `1000.00B`. The Lead's spec says "from 999,995,000 as B" and sets no upper bound, so this follows the spec as written. It is not reachable in practice (the demo has [private] tokens for 107 requests), so it is not a finding.
- Neighbours walked: cards (requests, spend, ticket, tokens, wait, same), summary, stageTable with its check row, by_ticket with its tail, by_model, by_day, composition and ring, top_tools, wait, warnings.

probe: P1 killed, P2 killed (below).

## Findings

N1 (not blocking; fix in this round; page_test.go `cellsWithTitles`, new, against `cellsOf` just above it). `cellsWithTitles` copies `cellsOf`: the same row regex and the same loop. Only the cell regex differs, with one title capture added. If one of them changes (e.g. a `<th>` first cell), the two drift apart. Fix: keep one helper. Either `cellsOf` is `cellsWithTitles` with the `title|` prefix cut, or one helper takes a flag.

N2 (not blocking; fix in this round; TestPageStages). The test renders the same world twice: `buildPage(t, w)` and then `rawPage(t, w)`. Each call runs `page()` and writes index.html again. Fix: render once with `raw := rawPage(t, w)` and derive the stripped page from it, `html := titled.ReplaceAllString(raw, "")`.

Seen and accepted, not findings:
- TestPageDataWithSeparatorByte checks `Count(html, 0x1f) == Count(model) + Count(tool)` over the whole page. That is stronger than its comment ("into any attribute"), so the comment does not over-claim. It reads the Lead's ruling as given.
- No red-before line was attached for that row. By the measurement of review t-10731LOQ F1, f32bec36 rendered `<td title="HIDDEN">mA</td>`, so the row's first want, `<td>mA\x1fHIDDEN</td>`, fails on the old code. That is a real red, not an import error.

## Seam and class notes

- Producers that return `cell`: `money`, `price`, `tokens`/`tokensOf`, `tokenTotal`, `complete`, `done`. Producers that stay plain strings wrapped by `plain`: `count`, `activeCell`, `partly`, `hotShare`, `tariff` and the verdicts. `cells`, `stageTable` `line`, `waitCells`, `summary.add`, `requestsCard`, `byTicket` (`line`, the ticket card through `behind`, the tail) and `composition` all build `[]cell`. `topTools`, `warnings` and the stage-check row use `plains`. All of these compile against `[]cell`, so no string cell is left.
- Title joins that remain are title content, not separators. In `money` the exact parts are joined by `, `. In the tail line, the price title and the tokens title are joined by `; `, with empty ones dropped. `behind` keeps the title behind a prefix ("Data: ✅" on the ticket card).
- The `Long` check reads `Values[0].Show`, the same shown text as before.

## Spot-checks

- Demo page /tmp/claude-0/s/381213511738/scratchpad/t-10729LOQ-3/page.html. It was built from page.go with sha256 54852f6a..., which equals HEAD 3b6adf43's page.go. Counts:
  - `<td>107</td>`: 7
  - `title="$[private]">$[private]`: 9
  - `107, $[private]`: 3
  - `title="[private]">[private]`: 4
  - `<th>Data</th>`: 6
  - composition `cache_read</td><td title="[private]">[private] — 94.1%`
  - raw 0x1f: 0; `.00B`: 0; CR: 0

  The first card shows `1`. That is the free-request card (spans), not the 107 model requests. These match the controls the dispatch gave.
- Screenshot dashboard-full.png: the cards read 1, $[private], $[private] with `Data: ✅`, [private], 0s and agree. The stage table Sum row reads 107 / [private] / $[private] ✅. The ring is at 95.2%. The composition shows shares beside the ring, which is the one wholeTotal rule visibly agreeing with itself.
- The B branch, worked by hand: 999,995,000 + 5,000,000 = 1,004,995,000, and /1e7 = 100, which prints `1.00B`. For 999,994,999 the k branch is skipped (k = 9,999,950 >= 10000), and m = (999,994,999 + 5000)/10000 = 99,999, which prints `999.99M`. Both agree with the rows.
- The TestPageLargeTokens share: ([private]*2000/[private] + 1)/2 = (1999 + 1)/2 = 1000, which prints `100.0%`, as the row says.

## Probes (forge/tools/mutate_once.py --root /home/user/wt/t-10729LOQ; `git status --porcelain` empty before and after each)

- P1 (F4b, the token title): `return fig(tok(n), fmt.Sprint(n))` -> `return fig(tok(n), "")` in tokenTotal, `--package tools/dashboard --test TestPageLargeTokens`. Control: `--- PASS: TestPageLargeTokens`. Mutant: `page_test.go:940: page lacks "title=\"[private]\">[private]</td>"`, `--- FAIL`. outcome: killed.
- P2 (F2, the one share rule): `return total, len(unknown) == 0 && len(all.why) == 0 && total > 0` -> `return total, len(unknown) == 0 && total > 0` in wholeTotal, `--test TestPageViews`. Control: `--- PASS: TestPageViews`. Mutant: `page_test.go:121: view token_composition lacks "<td>out</td><td>10</td>"` (and the `cache_write_1h` row), `--- FAIL`. outcome: killed.

## Trail

- Read: the review 20261220-t-10729LOQ-page-wave-review.md; the commit message of 3b6adf43; `git diff f32bec36..3b6adf43` whole. page.go at 621-645 (tokenTotal) and its `.Show`/`.Title`/producer greps. page_test.go at 28-75 (rich, buildPage, rawPage), 86-121 (TestPageViews), 603-662. factory/RULES.md read whole this round: Text shown to a person (one packet), Measurement and money (unknown never a fact), Writing factory code (0x07/0x08/0x0b/0x0c only; 0x1f is data, not a file byte), Universality (node answers), One action one way (F2) and Changing the factory (invariants named) are kept. The screenshot and page.html in scratchpad t-10729LOQ-3.
- `go test ./tools/dashboard/ -count=1 -run '^(TestPageDataWithSeparatorByte|TestPageLargeTokens|TestFigureWords|TestPageStages)$' -v`: all four `--- PASS`, `ok factory/tools/dashboard 0.027s`.
- `cd factory && go test ./tools/dashboard/ -count=1` in the worktree: `ok  	factory/tools/dashboard	2.585s`.
- HEAD 3b6adf436fab on branch w/t-10729LOQ. Status was empty at the start and after P1 and P2.
