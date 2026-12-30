# Review t-10731LOQ of t-10729LOQ (L-551LOQ, L-552LOQ, W-679LOQ): price 2 decimals, k/M tokens, Data column

Diff `e508c435..f32bec36` in /home/user/wt/t-10729LOQ (page.go, page_test.go, data/dashboard.yaml). Critic, read-only on the tree.

## Verdict lines

- price (2 decimals half up, display only, exact title, `<$0.01`, `$0.00`, unknown text unchanged, sums and agree on exact): fit -- big.Rat floor(x*100 + 1/2) is half up exactly. Probe and demo below.
- tokens (as is under 1000, k one decimal, M two decimals, 999950 -> 1.00M, exact title, composition shares): fit_with_fixes -- F3 (the spec is silent from 999,995,000 up: `1000.00M`), F4 (no page row reaches a k/M figure or a token title).
- Data column (header `Data`, ✅, ❌ with a hover naming what is missing, every table with the column): fit -- all 6 tables and the ticket card. `missing()` is true exactly when the old `complete()` said incomplete (same four conditions).
- 0x1f separator inside cell strings: blocker -- F1. A cell struct is owed now.
- test helper `buildPage` stripping titles: fit_with_fixes -- F4: it hides the weakened TestPageStages cross-check and the missing token-title rows.
- tests (Q5): fit_with_fixes -- F4. Probes P1 and P2 killed; P3 was invalid.
- siblings (every price, token count and complete word): fit -- see the Seam notes.
- DUPLICATION AND CONSISTENCY: blocker -- F2 (the composition copies the ring's whole-total rule).
- CODE QUALITY: none found beyond F2. I checked the new functions (fig, showOf, titleOf, shownAmount, tok, missing, done): every one is under 15 lines and under 3 nesting levels.
- one road: fit -- every price goes through `money` -> `shownAmount`, every token count through `tok`, every cell through `fig` and the template's `show`/`title`. The road is in-band, which is F1.
- factory node: blocker -- F5 (the commit gives no harness answer).
- architecture / invariants named: fit_with_fixes -- F6 (not blocking: no reader is starved).
- VARIETY: fit -- on an unknown token kind or an unmeasured unit the page keeps the existing words, adds a ❌ with its reason and never blocks. A negative value cannot reach `shownAmount`: price.go:258 refuses a rate under 0, and host_adapter/transcript.go:149 marks a negative count not OK.
- hygiene: fit -- LF in base and head (CR count 0 in all three files).
- overall: **blocker**, failure_class `capability`. Blocking findings: 3 (F1, F2, F5).

class completeness: walked the surface "a figure shown to a person". Axes walked: magnitude (sub-cent, half cent, 999.995, 1e-12, negative, 999949/999950/9995000/999,995,000/1e12 tokens), encoding (0x1f in data text, a `"` in a model id, which is already covered by TestPageViews `m&#34;1`), empty or unknown (`none`, `unmeasured`, unknown kinds). Neighbours walked: cards, summary, by_request, by_ticket with its tail line, by_model, by_day, composition with the ring, human_wait. Second sum is out of scope (dispatch non-goal); see the Residual.

## Findings

F1 (blocks merge; page.go:100-110 `titleSep`/`showOf`/`titleOf`, template page.go:1295-1296 and :1341). A separator carried inside the same string as data text can be forged by the data. Transcript text is JSON, and `\u001f` is legal JSON. Measured in a scratch copy: a world whose model id is `mA\x1fHIDDEN` and whose tool name is `tool\x1fT` renders as follows.
- by_model shows `<td title="HIDDEN">mA</td>`. Two models `mA\x1fX` and `mA\x1fY` would show as two rows both named `mA`.
- top_tools shows `<td title="T">tool</td>`.
- Every price cell shows `unmeasured: no rate for mA`, and the rest of its reason line (`HIDDEN; r-00000001 C: child: unmeasured: file absent`) moves into the hover. So a visible unknown line is cut silently, which goes against Measurement and money ("an unknown is never reported as a fact") and VARIETY (no silent default).
- `titleOf` keeps any later separators, so 9 raw 0x1f bytes reach the HTML in the ❌ title attributes (`...no rate for mA\x1fHIDDEN">❌</td>`).

HTML escaping itself holds: html/template escapes both the text and the attribute, and the demo page has 0 raw 0x1f bytes. Before this diff the same name showed whole, so this is a regression this diff introduces.

Fix: a comparable cell type `struct{ Show, Title string }` for `tbl.Cells` and `card.Values`. The compare sites `b.price(a) == b.price(e)`, `b.tokenTotal(a) == b.tokenTotal(e)` and summary `same` stay `==` on structs, so they remain exact. The template reads `.Show` and `.Title`. An unforgeable separator (an invalid UTF-8 byte) would also work, but file names reach the reason lines, so the struct is the safe road.

F2 (blocks merge; page.go:1106-1111 and :1119 against :1160-1164). `composition` recomputes the ring's `total` loop and restates the ring's condition negated (`len(unknown) == 0 && len(all.why) == 0 && total > 0` against `len(unknown) > 0 || len(all.why) > 0 || total == 0`). The inline comment itself says "the ring's own rule". This is a second copy of one rule (RULES "One action, one way"): if one copy changes and the other does not, the table shows shares while the ring draws nothing, or the reverse. Fix: one helper, e.g. `wholeTotal(all, sum, unknown) (int64, bool)`, read by both.

F3 (finding against the spec; does not block alone; page.go:127-136). The edges name k and M only. From 999,995,000 tokens `tok` prints `1000.00M`, and 1e12 (journal MaxTokens) prints `1000000.00M`. This is the same class as the `1000.0k` the spec ruled out. It is reachable on a long project: the demo has [private] cache_read for 107 requests. The value is the Lead's to fix in the spec (e.g. `B` with two decimals, or "M without limit" written down).

F4 (Q5; fix in this round, not blocking alone):
(a) page_test.go:626/651. TestPageStages reads `cellsOf` from `buildPage`, which strips the titles. Its T1/T2 cross-check (`rows[3][7]` equals the Summary's List price; `rows[8][7]` equals the by_ticket request row) now compares `&lt;$0.01` with `&lt;$0.01`. Every sub-cent value in that world is equal, so the check proves nothing about prices any more (before the diff it compared `$0.0000009` exactly). The raw regexes at :665 and :669 pin the QA-1 row and some Sum row, not the Summary or r-00000001 sides. Fix: compare those cells on `rawPage` (cell plus title), or price the world at or above a cent.
(b) Every page-test request is 15 tokens (capture_test.go `model`), so no page row ever reaches `k`, `M` or a token hover title. The edge "exact count in a title" and the exactness of `tokenTotal` in the stage agree check have only the demo as a witness. Fix: one row in TestPageFigures over a world with one large usage line, asserting `title="<exact>">x.xxM` on Tokens total and on the composition.
(c) TestFigureWords covers half-up at 0.005 only. 0.015 and 2.675 are right by my probe (scratch, below) but have no row. Adding them is optional; the 0.005 row already kills P1.
buildPage hides no live defect beyond (a) and (b). The `[^"]*` regex is safe because html/template writes `"` as `&#34;`, and the template has no other `title=` attribute.

F5 (blocks merge; commit f32bec36 message). RULES (Universality) and the factory-node line ask for a harness answer: does it work on a harness no package file names (W-662LOQ)? The message has `project differs:` and `free agent:` but no harness line. The answer is probably "yes: the page reads only the adapter's counts and dates, so any harness whose adapter yields them shows the same words; an unmeasured kind keeps `unknown`". It has to be written. Fix: amend the commit text.

F6 (not blocking; commit message). The diff touches, without naming them: AR-27 (no ring or share over a part not there: the new composition shares), Text shown to a person (one packet: the cards repeat the cell strings, titles included), and Measurement and money (an unknown is never a fact: `<$0.01` rather than `$0.00`). Fix: name them in the same amend as F5.

Residual (proposed node, owner the Lead): card L-551LOQ lists "second-sum texts" among the prices to round, but this dispatch makes Second sum a non-goal. Closing L-551LOQ on this diff would leave its own named item open. Proposal: the Lead either amends L-551LOQ (Second sum keeps exact figures, with the reason) or opens a node for the capture.go Recon text after L-548LOQ. The decision is the Lead's.

## Seam and class notes

- Price sites: `money` (page.go:328-356) is the only producer. It feeds b.price for cells(), stageTable, summary, the spend card, the ticket card (c[4]), the tail line and sum_by_*. All of them render through fig or show/title. The builder's enumeration matches the code.
- Token sites: tokensOf, tokenTotal (cells, stageTable, summary, cards), composition, tail. The hot share and the ring centre are percents. b.count counts requests, not tokens.
- Complete sites: complete() (cells, stageTable), done() (waitCells, both branches), the ticket card `Data: ` prefix. A prefix before a fig string keeps the separator, so the card's ❌ still gets its title.
- TestEveryViewMarksUnfound used to match `incomplete` and now matches `❌`. The money `(incomplete: ...)` arm it dropped is still caught by `lined`, because the reason is the marker.

## Spot-checks (empirics first)

- Demo render of HEAD f32bec36 (recipe as given): `107` present. `title="$[private]">$[private]` 9 times, plus 3 summary rows `107, $[private]`. `title="[private]">[private]` 4 times. `in [private], out [private], cache_read [private], cache_write 0, cache_write_1h [private]` with its exact title 5 times. Composition `[private] — 1.2%` and `[private] — 94.1%`. `<th>Data</th>` 6 times, `<td>✅</td>` 22 times, `Data: ✅` on the card. Raw 0x1f bytes: 0. The after screenshot matches.
- Scratch probe (copy under t-10731LOQ-1, never the tree): shownAmount 0.005 -> `$0.01`, 0.015 -> `$0.02`, 2.675 -> `$2.68`, 0.0049999999 -> `<$0.01`, 999.995 -> `$1000.00`, 1e-12 -> `<$0.01`. A negative value would print `$-3.48` for -2.524, but it is unreachable (VARIETY line). tok: 999949 `999.9k`, 999950 `1.00M`, 994999 `995.0k`, 9995000 `10.00M`, 999995000 `1000.00M`.
- Negative control for F1: the same scratch test without 0x1f in data is the demo, with 0 raw bytes and names whole.

## Probes (forge/tools/mutate_once.py --root /home/user/wt/t-10729LOQ; status empty before each)

- P1, rounding: `n.Add(n, big.NewRat(1, 2))` -> `big.NewRat(1, 3)`, test TestFigureWords. Control PASS. Mutant FAIL `page_test.go:868: got "<$0.01", want "$0.01"`. outcome: killed.
- P2, k/M boundary: `n >= 1000 && k < 10000` -> `k <= 10000`, TestFigureWords. Control PASS. Mutant FAIL `got "1000.0k", want "1.00M"`. outcome: killed.
- P3: dropping tokenTotal's exact title (`fig(tok(n), fmt.Sprint(n))` -> `fig(tok(n), "")`) with a `--test` regex. outcome: invalid (`--test must name one Go test or subtest`). The 3-run cap is used up, so F4(b) rests on reading: no page world exceeds 999 tokens.

## Trail

- `git -C /home/user/wt/t-10729LOQ status --porcelain`: empty (before P1, P2, P3 and after P3). HEAD f32bec3671b5.
- `git diff e508c435..f32bec36` read whole. page.go read at 560-575, 778-821, 895-960, 1030-1200, 1290-1345. page_test.go read at 20-60, 140-168, 610-670, 860-885. capture_test.go 22-30. price.go 384-387. factory/RULES.md read whole. Worklist rows L-551LOQ and L-552LOQ read.
- Searches with a positive control: `%d\.%[0-9]*d[kM]` over factory Go (only page.go:129/132, which is the control). Half-up/FloatString(2) helpers: none besides page.go:116. Negative guards: price.go:258, transcript.go:149.
- Scratch tests: /tmp/claude-0/s/381213511738/scratchpad/t-10731LOQ-2/probe_test.go, copied into the t-10731LOQ-1 archive (TestCriticProbe, TestCriticProbe2), output quoted above.
- `cd factory && go test ./tools/dashboard/ -count=1` in the worktree: `ok factory/tools/dashboard 2.534s`.
