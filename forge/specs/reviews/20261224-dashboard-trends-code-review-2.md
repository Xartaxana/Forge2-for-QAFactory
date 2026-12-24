# Code review 2: the dashboard's trends, the fix round (t-10963IMT)

Reviewed: `237dc6a8..57e379cc` of `w/trends` only, against the amended `forge/specs/20261224-dashboard-trends-spec.md`. Line numbers are of `factory/tools/dashboard/` at 57e379cc. Worlds, probes and trial fixes ran in clones under `scratchpad/t-10963IMT-1`; the reviewed tree was only read.

## Verdict

- fix diff: fit_with_fixes -- F2 to F6 closed, F1 closed for the weeks it names but not for its empty week, F7 but for one clause; four new findings, 0 blocking, all for this round
- fit to the spec: fit_with_fixes -- N1, N2
- the lines: fit -- every asked shape drawn as section 3 says (table below)
- tests: fit -- the three mutants that survived before are killed now
- DUPLICATION AND CONSISTENCY: fit -- S1 to S6 are applied; none found new: `signOf` and `inWeek` each replace the copies they stand for
- CODE QUALITY: fit_with_fixes -- N4
- one road: fit -- no language, project or harness name in the diff
- factory node: fit -- the spec's three answers are unchanged by the diff
- VARIETY: fit -- no unknown value stops a page now; a fault of weeks.json costs only itself
- otherwise: fit_with_fixes -- weeks.json read-only, held, a folder, damaged, foreign, old form; no journal; other harness. The one without a door on its usual road is N1
- class completeness: the three callers of `placePage` and every reader of build-error.txt walked; left: none

## The first review's fixes

| | State | What I ran |
|---|---|---|
| F1 | closed, but for its empty week (N2) | r1 over two weeks, its first session deleted: the week of 7 Dec stays `$4.50; kept from 2026-12-19` (was $1.50). Both sessions deleted: the same |
| F2 | closed | r2's only session gone, never kept: `50 %, $1.50; over 1 of 2 requests; incomplete: C: session not found` |
| F3 | closed | no journal file: 3 blocks; a 0-byte journal: 3 blocks; each card "no data yet" |
| F4 | closed (its message: N1) | weeks.json read-only, then held open by another handle: page placed, exit 0, `weeks.json is not written: ... Access is denied.` Two builds at once, one failing to write: both pages placed, one says so, both weeks kept |
| F5 | closed | a kept week of 66.67 % under a harness with no subagents: no such words; the 100 % week has them |
| F6 | closed | the three mutants: killed, killed, killed |
| F7 | closed but for one clause | the sums and "archived, then shown again" have rows, the hand-built builder is gone. The spec still says "Rows in the existing test files"; the new file is 378 lines. Smallest: change that sentence of the spec |
| F8 | closed | the spec has the page's words; a known 0 is a point |

## New findings

**N1. On the usual road nobody sees that weeks.json is not written.** cmd.go:60-64 and 81-84. Not blocking; fix in this round.
The usual page is the end build's. It empties build-error.txt before it builds, so the line the last one left is gone before the next page is made. World: weeks.json read-only, two end builds one after another: the second page's Warnings have nothing, though the fault stands both times. Only a page made by hand (`page`, `archive`, `show`) shows it. The weeks are then lost with no word when the harness deletes its sessions, which is what the file is for.
The line also outlives its truth: after the fault is gone, `page` writes weeks.json, and that page and each later one still say "weeks.json is not written" until the next end build. The comment at cmd.go:81 says "true until the next end build empties it"; it is not.
Smallest fix, tried (about 6 lines): leave this one line in place before the build and empty it after a build that kept its weeks; word it in the past: "an earlier end build placed its page; weeks.json was not written: ...". The second end page then shows it, and it is gone one page after the fault ends. Three expected strings in TestTrendsUnkept change; add two end builds in a row to it. The comment of `buildError` (page.go:355-356, "a cut or failed end build") then needs the third case.

**N2. A week known to be empty turns "incomplete" when an old session is deleted.** trends.go:466-476. Not blocking; the rest of F1.
World of F1: the week of 30 Nov, between r1's two, has no row and every build saw so. After the first session is deleted it reads `no data; incomplete: A: session not found`, on Orchestrator `over 0 of 1 requests`, with a dashed frame, while both weeks beside it are kept. Every request with a pause of a week goes this way, since the oldest files go first. Section 2 says "every finished week ... that is whole" is kept; an empty one is not.
Smallest fix, tried (5 lines): in `costWeeks`, keep each finished week of the window that has neither row nor mark, with 0 model requests, when no unmeasured line is without a week. It then reads `no data; kept from 2026-12-19`. Two checks of TestTrendsKeptWeeks (the week of 14 Dec absent, line 154; nothing counted, line 166) need new words. If the Lead prefers the frame, section 2 should say that an empty week is not kept.

**N3. A weeks.json of the head before is refused, for good.** trends.go:321-329, 347. Not blocking.
That head wrote `"caller":{"USD":"3"}`, a word; this one reads a pair. The file gives "weeks.json cannot be used (not JSON of weeks)", is never written over, and a lost week it held is "no data". Amounts as "4.5" inside the new form are read well (`66.67 %, $3.00; kept`), so it is the shape, not the number. `origin/main` has no weeks.json, so no released page wrote one; no reader of the old form is owed. Smallest: delete the file in the projects where the earlier head was tried, and say so in the commit.
With it: the comment at trends.go:319 says "amounts in exact decimals"; the file now holds "3/2". Say "exact fractions".

**N4. `unmeasured` still nests 4 levels.** trends.go:400-413 (for, for, if, for); named in the first review, not changed. Not blocking for behaviour; fix before the merge. Smallest, tried: `life` returns nothing for a nil request, and the `if` goes.

The trial of N1, N2 and N4 together is `C:/Users/i_mas/AppData/Local/Temp/claude/s/851190401379/scratchpad/t-10963IMT-1/trial.diff` (18 lines in, 8 out). With it the package fails only in TestTrendsKeptWeeks and TestTrendsUnkept. TestTrendsKeptWeeks stops at its first check, so its later lines were not run against the trial.

## The lines

| World | Drawn |
|---|---|
| first and last week | a filled point at the left, a hollow one at the right, no piece |
| one point alone | one filled point |
| every week incomplete | hollow points, dashed piece between; a frame where nothing is known |
| the current week the only value | one hollow point; the figure "no data", as section 2 asks of the last full week |
| a known 0 beside a gap | a point on the base (y 112), no piece over the gap, a solid piece to the next value |
| all values 0 | points and a piece on the base, axis $0 to $2 |
| bugs, 0 in the current week | a hollow grey point on the base, beside bars; never joined |
| bugs unreadable | a dashed frame, not 0 |
| 100 % | y 8, the top line; the point's 3.5 radius stays inside the picture |

Above the top by rounding: not reachable. `top` returns only a value at or over the largest; 0.1, 0.3, 54, 61 and 1000.5 checked. A return is counted as a hand-in at the same time (factory.go:185), so that share is at most 100 % in any week; two returns after a week's edge give `66.67 %; 2 of 3`.

## Seam and class notes

- `placePage`: `page` and `move` say the fault on their output, `pageEnd` in build-error.txt; a page that cannot be written is "not built" in all three and leaves no weeks.json.
- build-error.txt has two readers: `Build` (page.go:302) and `pageEnd` itself (cmd.go:60). A failed end build after an unkept one replaces the line with its own; the next good end build empties it. Ran.
- The page and weeks.json are written under one lock, page first; a stop between them loses only this build's weeks, which the next build counts again.
- Invariants AR-27 and AR-28 are named in the commit.
- The pictures tr2-*.png agree with section 3.

## Trail

- Read: the fix diff, trends.go and trends_test.go whole, cmd.go, the parts of page.go, testing.go and factory.go it touches, the first verdict, the amended spec, the three pictures.
- Control: `go test ./tools/dashboard -run "Trends|Archive" -v` in the clone at 57e379cc: 16 PASS, `ok 5.645s`.
- Probes, `mutate_once.py --root <clone> --target factory/tools/dashboard/trends.go --package tools/dashboard`, clean tree before and after:
  - `len(w.why) == 0 &&` dropped, TestTrendsKeptWeeks: `outcome: killed` (trends_test.go:167)
  - `k < weekKey(t.current)` to `<=`, TestTrendsKeptWeeks: `outcome: killed` (trends_test.go:167)
  - the sort's compare to `return 0`, TestTrendsLostSession: `outcome: killed`
- My worlds: `scratchpad/t-10963IMT-1/zz/` (the first review's file and `zz2_test.go`).
- CI: pull request 169 (draft) at 57e379cc, read with `gh`; no job there is red.
- Not run: a symbolic link as weeks.json (this machine refuses to make one).
