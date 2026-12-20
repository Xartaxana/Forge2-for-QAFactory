# Re-review t-10701LOQ: N4b fix round (builder t-10697LOQ), 492e1eb1..67ad0874

Scope: the fix diff only (capture.go, page.go, page_test.go). It is judged against verdict t-10700LOQ F1-F5 and the Lead's ruling on F5.

## Verdict lines
- F1 (blank Active cell): fit -- `activeCell` reads `if untimed < len(g.rows) || len(g.rows) == 0`, as prescribed. A memberless group prints `0s` in the table and in the card. The prescribed cell is on TestPageTime overlap; probe 2 kills it.
- F2 (read by sniffing wording): fit -- `readOne` returns `(r, why, read bool)`, `read` branches on `!ok`, and the `HasPrefix` test is gone. The prescribed pin `row("QA-1", "", "5 (unknown: "+line+")")` is in TestPageUnread. Probe 1, a mutant that drops files with an unread line, kills it.
- F3 (twin walk): fit -- one `records(r) (timeline, int)`, and the package function `untimed` is removed. That ends the shadow. Behaviour matches the old pair case by case (Spot-checks).
- F4 (dead cases): fit -- the `wait` and `heard` cases are dropped. Both callers (`sessionKeys`, `launches`) are over `b.members`.
- F5 (card labels, the Lead's ruling): fit -- each ticket card value is `col_price: `, `col_active: `, `col_complete: ` plus the line's own cell. No new label key. Readable at 390 and 1160.
- whole: fit_with_fixes -- 0 blocking, 2 non-blocking (N1, N2).
- No new logic: fit -- the only behaviour change from 492e1eb1 is F1's restored `0s`. F2, F3 and F4 hold behaviour for every text the current `Incomplete()` returns.
- Tests (Q5): fit -- 2 load-bearing mutants killed, 1 invalid. No new file. No duplicate row: the F1 cell is a new string on an existing row, and the F2 pin is one row in an existing loop.
- DUPLICATION AND CONSISTENCY: fit -- the fix removes a twin (F3). None found: Grep `readOne(|records(|untimed(` over the package gives 1, 2 and 0 call sites. The new `": "` join follows the existing `"; "` in `partly`.
- CODE QUALITY: fit -- no function grows. `records` is 22 lines with 2 nesting levels.
- class completeness: `readOne` has one caller. `activeCell` reaches every view through `cells`, so F1 covers table rows, sub-rows and ticket cards. The other cards keep their own labels.
- one road / VARIETY: fit -- no name of a language, harness or project enters. An unread file is still marked through `bad`, so nothing blocks or defaults silently.
- probe: 3 runs (2 killed, 1 invalid).

## Findings
N1 (non-blocking; hand-back accuracy). The claim "F2 pin red with the old HasPrefix branch restored" cannot hold as worded. `Incomplete()` returns "incomplete: %d unread lines" (transcript.go), so the old branch keeps the file read and the pin stays green. It goes red only if `Incomplete()` is reworded too. Traced, not run: the probe cap was spent. Probe 1 shows the pin's killing power, so the code needs no change. Fix: the hand-back names the mutant it ran.

N2 (non-blocking; hand-back accuracy, AR naming). The claimed net product of +299 against 974e38cd does not reproduce. My count is +311 (460 added, 149 removed, nonblank, non-test, mechanisms.json included). The 67ad0874 body names no AR-n, though F1 and F2 touch AR-27/AR-28; 492e1eb1 names both. No reader is starved. Fix: the merge or squash commit body names AR-27, AR-28.

## Seam and class notes
- F2 equivalence: a file was skipped when `why` was set without the `incomplete:` prefix. Now it is skipped on `err` or `Unmeasured`. `bad[p]` is still set from `why`.
- Style, not a finding: in `records`, `else if !ok || !bounds` is always true where reached (a plain `else`).
- The callerUnit -> waits -> records reparse that F3 noted remains. The prescription did not ask for it to go.
- Battery: the fix adds no input surface. Its empty case is F1 (a memberless group), now pinned.

## Spot-checks
- F1, pages built on 67ad0874. Priced overlap world: `<td>no ticket</td><td></td><td>0</td><td>0s</td>`. World E (QA-2's session D holds only a person message): table `<td>QA-2</td><td></td><td>0</td><td>0s</td>`, card `List price: none / Active time: 0s / Complete: complete`.
- F5: world D card `List price: unmeasured: D: session not found / Active time: unknown / Complete: incomplete`. Priced card `List price: $0.00000075 / Active time: 10s / Complete: complete`. Keys from data/dashboard.yaml.
- F3 trace:
  - request or human: a parsed time goes to the timeline, an unparsed one counts as untimed;
  - an id call: the same;
  - an id-less call: untimed whatever its time, and never in the timeline.
- Chromium:
  - 5 cards at both widths;
  - the QA-2 card is 180 px wide at 390 and 216 px wide at 1160;
  - scrollWidth equals the viewport;
  - no `p.v` overflows;
  - 0 console entries.
- Cyrillic is 0 in the fix diff and in the commit body (control "проверка" = 8). `gofmt -l` is empty, and the diff has 0 CR. 67ad0874 is on no remote branch, so there is no CI run to read.

## Trail
- Read: brief, verdict t-10700LOQ, and the fix diff, whole. Read in part:
  - capture.go 205-402;
  - page.go `member`, `partly`/`activeCell`, `walkTickets`/`byTicket`, `launches`;
  - page_test.go TestPageUnread, TestPageTariffUnits, `buildPage`;
  - transcript.go `Incomplete`;
  - base `activeCell`.
- DoD in the worktree: `cd factory && go test -count=1 ./tools/dashboard/ 2>&1 | tail -3` -> `ok  factory/tools/dashboard 1.338s`. Worktree status is 0 lines.
- Probe tree scratchpad/t-10701LOQ-1/tree (`git archive 67ad0874` plus git init, status 0 lines). Control: TestPageUnread, TestPageTime and TestPageCards PASS. Runner: `mutate_once.py --root . --package tools/dashboard`. Status was 0 lines after each run.
  1. capture.go `if !ok {` -> `if !ok || why != "" {`, TestPageUnread: killed (page_test.go:497: by_ticket lacks `...5 (unknown: C: incomplete: 1 unread lines)`; the mutant shows `unknown`).
  2. page.go `|| len(g.rows) == 0` dropped, TestPageTime: killed (page_test.go:246 wants the `no ticket ... 0s` cell).
  3. capture.go `add(at, id != "")` -> `add(at, true)`, TestPageUntimed: invalid (build failed: `id` unused).
- Pages: tree2 with `zz_critic_test.go` dumped out/priced.html, worldD.html and worldE.html.
- Shots: driver shot.js (`require('playwright')`, deviceScaleFactor 1, `browser.close()` in `finally`; `pgrep` gave 0 after). I read worldD-card-390.png, worldD-card-1160.png and worldE-card-390.png. All are under scratchpad/t-10701LOQ-1.
- Not run: CI ratchets and go_checks (they belong to CI), and the builder's restore mutant (N1).
