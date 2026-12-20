# Review t-10700LOQ: N4b page finish (builder t-10697LOQ), head 492e1eb1, base 974e38cd

Spec: forge/specs/20261220-dashboard-n4b-draft.md (r2); plan verdict t-10694LOQ. The diff is judged against N4b only (the base holds N5 round 2).

## Verdict lines
- N4b diff (whole): blocker -- F1 (a regression: the Active time cell goes blank), F2 (`read` branches on another package's wording, and test line 4 cannot see the file being dropped), F3, F4 (code quality, small); failure_class: capability. Blocking count: 4 (all fix before merge, about 20 lines in all).
- item 1 RECORD TIMES AND WAIT: fit_with_fixes -- (a), (b), (d), (e) built as written; (c) rewrote `activeCell` and caused F1.
- item 2 BEST: fit -- case-sensitive Grep `\.Best\b|Best +map|keepBest|math/big` over journal.go and capture.go = 0, control `validCost` = 3.
- item 3 TARIFF WORD: fit -- `none` / `unknown` / `unmeasured` as written; pinned in TestPageTariffUnits.
- item 4 VISUAL PARTS: fit_with_fixes -- tabs, placeholders, cards, ring and palette built; the ticket cards are unlabelled (F5, the spec's gap); the legend is an extra the builder named.
- item 5 FOUND IN REACH: fit_with_fixes -- (a) and (b) built; F2 is in (a)'s plumbing.
- test lines 1-12 and red-before: fit_with_fixes -- each line has a row; line 4 is weaker than written (F2); red-before reproduced: 13 assertion fails on base.
- markers AR-27/AR-28 on cards and wait view: fit -- the T1 walk covers the cards and `human_wait` (worlds A-E); F1 is a blank, not a false 0.
- numbers recomputed from the built page: fit -- see Spot-checks.
- size: fit_with_fixes -- net +330 nonblank product lines against an estimate of 250. The "+478" counts added lines only, so moved code counts twice. Cut F3 (about 12 lines) and F4 (4). Keep the rest: item 5's plumbing, which the estimate's "capture +90" did not budget.
- one road: fit -- caps from `dashboard.yaml` limits, who spoke from form rows. Grep `claude|codex|anthropic|isMeta|harness` over the added product lines = 0 (control: page_test.go added lines = 2, `testpkg.Profile(t, "claude-code", ...)`).
- factory node: fit -- the spec's section 1 carries `project differs:`, `free agent:` and the harness answer; the commit names the RULES headings and AR-27, AR-28.
- VARIETY: fit -- an unparsable time leads to `records with no time` or `stage unknown`; a missing form row leads to the person-split unit. No block, no silent default.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F3. `walkTickets` is extracted, not copied; `tenths` is the one share rule (hot share and arcs).
- CODE QUALITY: blocker -- F2, F3, F4; no new function over 60 lines or 3 nesting levels (awk over capture.go and page.go).
- Tests (Q5): fit_with_fixes -- 2 probes killed, 1 invalid; line 4 has a surviving traced mutant (F2); no duplicate row; no new file.
- class completeness: F1's surface is walked (every group a view builds with no member); F2's neighbours are walked (the other `HasPrefix` sites in capture.go are pre-existing journal id forms, not crossing a package).
- probe: 3 runs (1 invalid, 2 killed); see Trail.

## Findings

F1 (blocks; Measurement and money, a regression outside the spec). `page.go::activeCell`: `figure := ""; if untimed < len(g.rows) { figure = dur(...) }`. A group with no row and no unit (untimed 0, len 0) now gets figure "" and `partly` returns "". Base 974e38cd took the `untimed == 0` branch and printed `0s`. Input: `pricedWorld(overlap)`. by_ticket `no ticket`: base `<td>0</td><td>0s</td>`, head `<td>0</td><td></td>`. The blank cell shows in my screenshots at 1160 and 390. The same "" lands in a ticket card for a ticket whose requests hold no member (`<p class="v"></p>`). No test pins that row. Fix: `if untimed < len(g.rows) || len(g.rows) == 0`, plus one cell on an existing row (TestPageTime overlap: `<td>no ticket</td><td></td><td>0</td><td>0s</td>`).

F2 (blocks; One action one way, Continuity; test line 4). `capture.go::read`: `if why != "" && !strings.HasPrefix(why, "incomplete:")` decides whether a file was read by sniffing the text of `hostadapter.Read.Incomplete()`. That text belongs to N1's file (`transcript.go::Incomplete`, "incomplete: %d unread lines"). `readOne` already knows which case it hit (err, `Unmeasured`, `Incomplete`). Failure: `Incomplete()` is reworded (say "partly read: 1 unread lines"), and every file with an unread line drops out of `reads`. Its rows and waits disappear. Only the unit's line remains, and the counts go from `5 (unknown: ...)` to units alone. Traced, not run (the probe cap was spent): TestPageUnread stays green under that mutant. Its asserts are `has(view, line)` on four views, `not compared`, the QA-1 wait row `unknown: <line>` (units alone gives the same string) and the warnings count. None of them pins that the read lines still count. Fix: `readOne` returns `(Read, why string, read bool)` and `read` branches on the bool. Test line 4 as the spec wrote it ("QA-1's ticket and request lines ... with Complete `incomplete`") gets the pin: `row("QA-1", "", "5 (unknown: C: incomplete: 1 unread lines)")` (C's three read requests plus the child's two).

F3 (blocks, fix before merge; duplication, size). `capture.go::records` and `capture.go::untimed` walk the same three sources (`Requests`, `Humans`, `ToolAt`) with the same `parse`, one keeping the parsed times and one counting the rest. `rows` calls both on one Read, and `callerUnit` calls `records` again through `waits` for the same main file. The name `untimed` is also a package function shadowed by the local `untimed := 0` in `page.go::activeCell`. Fix: one `records(r) (timeline, int)`. That cuts about 12 lines and removes the shadow.

F4 (blocks, fix before merge; dead branch). `page.go::member.session` gained `case m.wait != nil` and `case m.heard != nil`. Its only callers are `sessionKeys` (over `b.members`) and `launches` (over `b.members`), and the type's own comment says wait and heard members "are never in b.members". Grep `.session()|sessionKeys` over the package gives 5 hits, none on wait members. Fix: drop the two cases (4 lines).

F5 (non-blocking; against the spec, Text shown to a person). Item 4 (c): "one card per ticket (its by-ticket line's price, active time and Complete cells)". The spec does not say whether the card names its cells, and the builder chose bare values. Shown at 1160 in world D: card `QA-2` reads `unmeasured: D: session not found / unknown / incomplete`. Nothing says the `unknown` is active time. The other cards each carry one value under their own label. Proposal (the Lead's or designer's to decide): each ticket card value is prefixed with its existing column label (`col_price`, `col_active`, `col_complete`). That adds no new label.

F6 (non-blocking; hand-back accuracy). The hand-back gives the lowest pair as `#2297F6 on #14171c 5.84`. No CSS rule draws `#2297F6` text on `#14171c`. The lowest pairs actually used are `nav a` `#2297F6` on `#101216` and the checked pill `#101216` on `#2297F6`, both 6.09. Every used text pair is at least 6.09, so the DoD holds.

## Seam and class notes
- Seam with N5 round 3: the template's body now nests nav and sections inside `.tabs > .panel.p-cost`. The refresh note and the disabled button stay after the tabs, at the end of the body, as the brief asked. A round-3 script that looks up `#refresh` and `#refresh-note` by id is unaffected. A script that rewrites `document.body` is affected; the Lead merges.
- Siblings walked: readers of `Captured` (page.go, capture_test, page_test, reconcile_test via `Recon`: unchanged). `journal.Account` and `Stage` (capture.go only; the positional `Stage{...}` literal at Accounting lost `Cost`). All nine views of page.go: `launches` gains the `unknown` row for untimed launch rows, and `launchKeys` returns unknown only for Stage "" rows, which only launched sessions reach (`launches` filters `b.launched`).
- Edge (named, no finding): a heard file of a caller session with no `free_start` (Started empty) gets no key and is in no wait-view row, only in the summary. It only ever says "0 from here", so dropping it never shows a false figure.

## Spot-checks
- Test line 1 from the built page (world W, my dump): human_wait `QA-1 | 3 | 1h5m0s | complete`, `QA-2 | 1 | 5m0s | complete`; summary Waiting `1h10m0s`; by_ticket QA-1 `4m12s`, QA-2 `2s`; summary Active `4m14s`. By hand: waits 1800 (10:00:02 to 10:30:02) + min(1801, 1800) (10:30:04 to 11:00:05) + 300 (c6 11:04:14 to 11:09:14, tail of r-1) = 3900 s; QA-2 300 s (c7 11:09:16 to 11:14:16); page 4200 s. Active c1 2 + c2 2 + c3 6 + c4 120 + c5 min(121, 120) + c6 2 = 252 s; c7 2 s; whole 254 s = 4m14s. All match.
- Donut from the built page: dasharray 6.7/93.3, 13.3/86.7, 20.0/80.0, 26.7/73.3, 33.3/66.7; offsets 0, -6.7, -20.0, -40.0, -66.7; centre `23.1%`. By hand `(p*2000/75+1)/2`: 67, 133, 200, 267, 333; `15*2000/65 = 461`, (461+1)/2 = 231. Match.
- Cards equal cells: priced world spend `$0.00000075`, QA-1 `$0.00000075 / 10s / complete`, tokens, `0s`, `agree` are each the summary's or by-ticket line's string.
- Red-before: the new page_test.go plus capture_test.go (less the Prev/Untimed row) on a base copy give 13 `--- FAIL` with assertion output, the 13 the hand-back names.
- Chromium (my run, not the builder's shots): at 1160 the six cards sit on one row; at 390 they wrap two per row (tops 149/149/413/413/631/631 on world D), `scrollWidth` 390 with no element overflowing outside `.wrap`. Clicking the Testing label hides `.p-cost` and shows "Testing figures come in phase 2." No console or CSP log entries.
- WCAG (formula over the CSS pairs): body 15.41, card value 14.77, th 13.43, tr.sub 11.75, pill 11.26, .note 8.40, card key 8.05, disabled button 7.32, nav and checked pill 6.09.
- Cyrillic in the 8 touched files and the commit body: 0 (control: the string "проверка" gives 8). `gofmt -l tools/dashboard tools/journal`: empty. `<script` in page.go 0, `<style` 1.
- CI: the head is not pushed (`git branch -r --contains 492e1eb1` is empty), so there is no run to read. The ratchets, go_checks and `rows walk` belong to CI.

## Trail
- Read whole: brief t-10700LOQ, builder brief t-10697LOQ, the hand-back digest, the spec r2, plan review t-10694LOQ, factory/RULES.md, the diff 974e38cd..492e1eb1 (8 files). Read in part: page.go 300-620 and 615-815; capture.go 436-515; transcript.go `Incomplete` and `ReadTranscript` (Grep).
- `cd /home/user/wt/t-10697LOQ/factory && go test -count=1 ./tools/dashboard/ ./tools/journal/` -> `ok factory/tools/dashboard 1.348s`, `ok factory/tools/journal 2.059s`; `git status --porcelain` empty.
- Built pages: a copy of the factory tree in scratch, `zz_critic_test.go` dumping three worlds (W, `pricedWorld(overlap)`, `pageWorld` + D); base page via `git archive 974e38cd factory`. Screenshots: scratchpad/t-10700LOQ-1/units-1160.png, priced-390.png, priced-1160.png (read); units-390.png (measured). Driver: scratchpad/t-10700LOQ-1/shot.mjs (CDP, `Emulation.setDeviceMetricsOverride`, 390 with `mobile: true`). Chromium stopped by `pkill -f t-10700LOQ-1/chrome-profile`, then 0 left.
- Nonblank counts (`git diff | grep '^+'`, blank lines dropped): capture +193/-43, page +257/-74, journal +15/-30, labels +13/-1, page_test +189/-16, capture_test +15/-1.
- Probes ran on a clean git copy of 492e1eb1 in scratch (`git archive` + `git init`, status empty), because the worktree is read-only for this role. Control in that tree: `go test -run '^(TestPageWait|TestPageTwoFiles|TestPageUntimed)$'` ok.
  1. page.go `total += min(to.Sub(from), limit)` -> `total += to.Sub(from)`, TestPageWait: `outcome: invalid` (build failed: `limit` unused).
  2. the same line -> `min(to.Sub(from), limit*1000)`, TestPageWait: `outcome: killed` (page_test.go:430, 431: QA-1 `1h5m0s`, summary `1h10m0s` missing).
  3. capture.go `timeline.before` `!tl[i].at.Before(t)` -> `tl[i].at.After(t)` (at or before), TestPageTime: killed. FAIL lines at page_test.go:246 (`10s`, `2m3s (...)`, `Active time 2m3s`). My `head -8` cut the `outcome:` line; status was clean afterwards.
- Not run: CI ratchets, go_checks, `rows walk --pilot` (CI's); the F2 mutant (traced by hand, probe cap reached).
