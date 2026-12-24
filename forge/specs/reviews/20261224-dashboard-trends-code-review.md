# Code review: the dashboard's trends (t-10959IMT)

Reviewed: `w/dash-archive...w/trends` at a8830e37, against `forge/specs/20261224-dashboard-trends-spec.md`. Line numbers are of `factory/tools/dashboard/` at that head. All worlds, probes and trial folds ran in clones under `scratchpad/t-10959IMT-1`; the reviewed tree was only read.

## Verdict

- trends (whole diff): fit_with_fixes -- the numbers match my hand counts; five behaviours and three unguarded rules to fix in this round, none a blocker
- fit to the spec: fit_with_fixes -- F1 to F5
- tests: fit_with_fixes -- all three probes survived (F6); one row the spec asks is missing (F7)
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- S1 to S3
- CODE QUALITY: fit_with_fixes -- `unmeasured` nests 4 levels (trends.go:404-417); no function over 60 lines
- size: fit_with_fixes -- 65 lines net go with no change of behaviour (tried, green); 400 is not reachable under this spec
- one road: fit -- no language, project or harness name reaches the code; "no subagents" is read from the profile's `spawn_tools`
- factory node: fit -- the spec carries `project differs:`, `harness:` and `free agent:`; a profile with no `spawn_tools` row marks its weeks, it does not break
- VARIETY: fit_with_fixes -- F4: a fault of the side file costs the page
- otherwise: fit_with_fixes -- cases tried are listed under Seam and class notes
- class completeness: walked: week boundary, zone, turn of year, 12/13 weeks, no/0-byte journal, lost caller file, lost child, lost session over two weeks, range, two currencies, damaged/foreign/oversized/held weeks.json, change of harness. Left: none

## Findings

**F1. A whole kept week is passed over when an earlier session of a request that spans it is lost.** trends.go:481-485. Fix in this round; the rule is the spec's ("fewer model requests"), so the choice is the Lead's.
World: r1 works on 24 Nov (session A) and 8 Dec (session B, 2 rows), r2 on 8 Dec (session C, 1 row), $1.50 a row. Orchestrator, week of 7 Dec:
- all files there: `100 %, $4.50`, and weeks.json keeps it;
- A deleted: `100 %, $1.50; over 1 of 2 requests; incomplete: A: session not found`;
- A and B deleted: `100 %, $4.50; kept from 2026-12-19`.

So the week drops to a third and comes back, though nothing of it was lost at the second step and the file held it whole. Claude Code deletes oldest first, so every request over a week's end goes through this. Smallest fix, tried: also take the kept week when the counts are equal and the counted one is marked. Its price: such a week keeps its old rate after a rate correction.
Same root: an empty week inside r1's life (30 Nov) was known empty, is not kept, and becomes "incomplete" after the loss.

**F2. "over n of m requests" leaves out a request whose whole session is gone.** trends.go:428 (`M: len(w.of)` counts only requests that still have rows). Fix in this round.
World: one week, r1 whole (one caller row, one child row), r2's session gone, no kept week. The card says `50 %, $1.50; incomplete: C: session not found`; section 1 asks for "over 1 of 2 requests". With `m` also counting the ids in `gone` the words come out right (tried; trends_test.go:175 then needs its new words).

**F3. With no request journal, Testing and Factory have no trends block at all.** testing.go:191 and factory.go:204 return before `Trends` is set. Fix in this round.
No journal file: 1 block on the page (Cost). A 0-byte journal: 3 blocks. Section 2: "Always drawn ... with no data at all the card says 'no data yet'". TestTrendsEdges:217-222 looks only at the two Cost labels, so it does not show this.

**F4. A weeks.json that cannot be replaced costs the whole page.** cmd.go:100-102. Fix in this round.
weeks.json read-only, or held open by another program (Windows): `dashboard: not built: renameat ... weeks.json: Access is denied.; free the folder`. The page was built and index.html was free. At a request's end the same fault leaves "not built" in build-error.txt. Place the page first, then the weeks, and say the weeks' fault in words of its own.

**F5. The no-subagents hover contradicts the share.** trends.go:552. Fix in this round.
A week kept under one harness, then a profile with `spawn_tools: []`: `66.67 %, $3.00; kept from 2026-12-19; this harness starts no subagents: all of it is the orchestrator's`. Say it only when the part equals the whole.

**F6. Three load-bearing rules have no killing row.** Fix in this round, one row each:
- only a whole week is kept (trends.go:451): dropping `len(w.why) == 0` stays green, so a week missing a child file would be kept as whole and shown later with no mark;
- the current week is not kept (trends.go:477): `<` to `<=` stays green, because madeWorld has no row in the current week;
- the oldest finder gives the bug its week (trends.go:196): removing the sort stays green, because madeWorld's journal is already oldest first.

**F7. Tests against the spec.** The sums of the weeks against the Factory cards are asked and not written (By day is). TestTrendsCards archives a request and never shows it again; I checked that road, it holds. The spec says "rows in the existing test files"; the branch adds a 296-line file that builds madeWorld five times. TestTrendsMarks:290-295 builds a `builder` by hand to call `unmeasured`; the page reaches the same line when a session is known only by its end.

**F8. Small.**
- Section 1 quotes "from n requests"; the page says "requests counted: 1" (the pictures still show the old words). Better grammar, but the spec should then say so.
- A week of a known 0 looks exactly like a week with no data: in tr-factory.png the 0 % of 30 Nov and 7 Dec and the empty week of 26 Oct are the same blank. Section 1 says an empty slot means no data; only the hover tells them apart. A question for the Lead.

## Size

trends.go is 807 lines. I made the folds below in a clone: 807 to 737 lines, net -65 over both files; the whole package's tests stay green, and all my worlds print the same page, apart from the form of the amounts in weeks.json ("3/2" for "1.5"). The patch is `C:/Users/i_mas/AppData/Local/Temp/claude/s/851190401379/scratchpad/t-10959IMT-1/folds.diff`. Lines per item are estimates; the total is measured.

| # | What | Where | Saves |
|---|---|---|---|
| S1 | three copies of "the week's entry, made when missing" and two closures for "or an empty one"; one generic function does all | 166-174, 229-234, 391-396, 590-598, 646-651 | about 27 |
| S2 | amounts kept as text and parsed back; `*big.Rat` reads and writes itself in JSON, so `rat` and three copying loops go | 334-352, 429-431, 445-450 | about 18 |
| S3 | `sign` is a second copy of the lookup in `money` (page.go:383-386), plus the empty-currency case | 514-526 | about 6 |
| S4 | "no data" is decided in `figure` and again in `hover` | 750-755, 774-777 | about 6 |
| S5 | the clamp in `share` repeats what `percent` (testing.go:598) does; it matters only below one billionth | 568-575 | about 8 |
| S6 | `drawFactory` is only the second half of `factoryCards` | 641-650 | about 5 |

Not in the patch:
- `recorded`'s inner `in` (616-620) repeats the "no time or after now" rule of `week` (108-114): about 3 lines.
- No spec line asks for: the cap of three reasons in a hover (`whyShown`, 764-770, about 4 lines); the hover on the large figure (757); the journal's end as the last week when there is no record row (118). The mark for an unreadable plan (188-193) is not asked either, but it is the safe direction: keep it.
- Tests: TestTrendsThrownAway (18 lines) can be a step of TestArchiveDuringBuild, which already swaps the builder; lines 290-295 can go for a page row.

What is left, about 735 lines, is the spec's own scope: six cards, marks with reasons, a kept file and a drawing. A larger cut is a cut of the spec, the owner's to make: weeks.json costs about 75 lines, the "incomplete" marks about 50.

## Seam and class notes

- Archive seam: the trends read `captured`, the views read `cap`; archive two requests, show one again: all three blocks byte-equal each time.
- Two writers of the page: `page`, `page --end`, `archive` and `show` all go through `placePage`; weeks.json is written there only, under the page's lock.
- otherwise, cases tried: weeks.json `null`, `[]`, `{`, empty, over 1 MiB, a folder: warned and left as is; a key that is no week, a `null` week: ignored; no file: none kept; held or read-only: F4; no journal: F3; harness changed: F5; a request closed with no time: one warning, in no week; a severity word of no step: "other".
- Invariants AR-27 and AR-28 are named in both commits; F2 is the place where an unknown is not fully named.
- The mechanisms row `view:trends` is there. Universality scan on the head: no new site.

## Spot-checks (hand counts)

- Range: 6 plain tokens at $0.10 = 0.60; 9 write tokens = 0.90 (5m) to 1.80 (1h at $0.20); 1.50 to 2.40. With a split row of 2.00 in the same week: page `$3.50 to $4.40`. Right.
- Euro range at 0.01 and 0.03: 0.15 to 0.33. Right. Dollars and euros in one week: two spend cards, "two currencies: no share". Right.
- 6 Dec 23:59:59 and 7 Dec 00:00:00 fall in two weeks; 30 Nov 01:00+03:00 falls in the week of 23 Nov; 1 to 3 Jan 2027 in the week of 28 Dec; the 13th week is off the page. Right.
- Count tops: 0->2, 3->4, 5->6, 7->10, 11->20, 21->40, 61->100. Right.
- Oldest session gone: with a kept week `$1.50; kept from 2026-12-19`; without one `no data; incomplete: A: session not found`. Right, but for F1 and F2.
- A correction of the rate: the kept week with its file gone stays at $1.50, the week with files doubles. As the spec says.
- Six builds at once: no error, both weeks in the file, JSON whole. A build thrown away: no weeks.json (the branch's own row, read).
- Links: this machine refuses to make a symbolic link, so that case was not run; `ReadBounded` is the same confined read archive.json uses. Estimate, not verified.

## Trail

- Read: the spec; trends.go, trends_test.go, archive.go whole; the rest of the diff; the parts of capture.go, factory.go, testing.go, page.go, price.go, cmd.go and local/store.go it calls; the three pictures.
- Control: `go test ./tools/dashboard -run Trends -v`: 5 PASS, `ok 2.691s`.
- Probes, `mutate_once.py --root <clone> --target factory/tools/dashboard/trends.go --package tools/dashboard`, clean tree before and after, control PASS each time:
  - `len(w.why) == 0 &&` dropped, TestTrendsKeptWeeks: `outcome: survived`
  - `k < weekKey(t.current)` to `<=`, TestTrendsKeptWeeks: `outcome: survived`
  - the sort's compare to `return 0`, TestTrendsCards: `outcome: survived`
- My worlds: `e/factory/tools/dashboard/zz_critic_test.go` in the scratch folder (`go test ./tools/dashboard -run TestZ -v`).
- Folds: `go test .` in `f/factory/tools/dashboard`: `ok 11.302s`.
- Not judged: the ratchets. `w/trends` is not on origin and has no pull request, so there is no CI run to read. Needed: a draft pull request.
