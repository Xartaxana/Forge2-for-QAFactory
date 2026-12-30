# Code review: the Factory page (t-10937IMT, L-609IMT)

Reviewed: 3c980367..641d4b89, branch w/factory-page, tree clean before and after.

20261224-factory-page code: blocker -- 1 blocking (F1), failure_class: spec; F2-F7 are fixes of the same round, none blocks alone

Control numbers: the five problem cards, the hand-ins and every problem line agree with a separate script on all four runs. The sixth card (marathon agents) is wrong on live17: F1.

## Findings

F1. **Blocks. The red "Marathon agents" card counts agents that are not the factory's.** `factory.go:296 marathons`. On live17, All shows red "3 / general chat, 88 requests, [private]". Those three files (88, 88, 86 requests) are other workers of the same chat, from 21-22 Dec; the only request starts 24 Dec 02:18:52, and none of the three has a model request after it. The request's own tab names "general chat, 36 requests" as the longest, also no stage agent. The spec's words ("counted by session file in the captured rows") allow this, so the spec changes too.
Fix, spec card 6: "only a file that holds a request of some stage". Code, after the loop that fills `files`:
`maps.DeleteFunc(files, func(_ string, rs []Row) bool { return !slices.ContainsFunc(rs, func(r Row) bool { return r.Stage != "" }) })`
Tried in a scratch copy: package tests green; live17 then reads green "0 / free_execute, 12 requests, [private]" on both tabs. Test row: a subagent of 81 requests outside every stage gives "not measured".

F2. Fix before merge. **Three mutants of the rules survive `factory_test.go`.**
- `gateKey` without the group (`:65`): every test row has group 0. Two checkers are groups 1 and 2 of one stage, so the first one's gap would vanish. Row: gate check/1 `["a"]`, stage_start check/2, gate check/2 `[]` -> let through 1.
- `save_note` `path` never counted (`:160`): no row has a path note without a stop after it. Row: `save_note` path, then `done` -> not kept 1.
- the marathon figure without `partly` (`:324`): no row has an unmeasured line beside a subagent. Row in `TestFactoryMarathon`: one agent file unread -> "1 (unknown: ...)".

F3. Fix before merge. **A long text without spaces hides columns.** The page itself is not widened, but the section gets a sideways scroll, and Times, Requests and Last leave the view (`dash/fq-wide-all.png`). The All table of Testing does the same with a long name.
Fix, one rule beside `page.go:1362`: `.p-testing td[title],.p-factory td[title],.p-factory td:last-child{overflow-wrap:anywhere}`. Tried: `fq-v2-w.png`, `fq-v2-wt.png` (Testing), `fq-v2-k.png` (real run unchanged). Do not put it on every `td`: that breaks "free_onboa/rd" (`fq-walk-fixed.png`). Right-to-left text stays inside its cell and label.

F4. Fix before merge, the Lead's choice. **The time edge is not met.** 500 requests with 20 problems: today's page 1.8-2.8 s; the new one 3.6-4.9 s with alike reasons, 4.2-5.3 s with all different. That is about +1.7 to +2.9 s against the spec's +1 (one noisy run at 7.7 s left out). In the profile about 1.5 s is redaction of 10,000 texts, each needed on some tab. Proposed: change the edge to "+3 s"; `end_build_cap_s` is 60 and the largest real request had 7 returned problems. More code for speed is not worth it.

F5. Fix before merge. **The stage record is still read twice.** `testing.go:169 state` calls `journal.StageRows` again although `Span` now holds the rows (spec F8, "one read").
Fix: `state(sp *Span)` over `sp.Record`, `sp.Torn`, `sp.Unreadable`. It keeps "not recorded" or a "cannot be read" word for a missing file: check which, because `windows` turns a missing file into its own sentence.
In the same edit make the span a plain parameter of `windows` (`capture.go:651`): `keep ...*Span` exists only so that four test calls need not pass one.

F6. Fix before merge. **One reason stands as four rows on the real walk11 run**, because `knowledge.go:423` writes the cited source unquoted ("git remote and repository root file list is not a file or folder here"). The page follows the spec's rule.
Fix at the writer: put `inline(ref)` in backticks. Read the pins of that text first; not tried here.

F7. Fix before merge. **"Why work was returned" has no cap.** 10,000 different reasons are all listed, each with its full text in the title, on All and again on the tabs: an 18.8 MB page against 9.1 MB with alike ones. Fix: the newest-200 cut and "%d more, not listed" of `byLine`, for both tables.

## What can go

A shorter form was built and run: `C:/Users/i_mas/AppData/Local/Temp/claude/s/851190401379/scratchpad/t-10937IMT-1/short/tools/dashboard/`. `factory.go` 447 -> 413 lines, `testing.go` 820 -> 818, before the F1 lines. Package tests are green. Its pages are byte-equal to the branch's on the four runs, on 600 random records and on both 500-request projects; the 10,000-character project differed by one trailing space, put right since. Not checked: the cognitive-complexity bound of CI on the joined `row`.

| Goes | Lines, about | Lost |
|---|---|---|
| `gates`, `gateKey`, `readGates`, `stoppedAfter`, `walk`, `handIn`, `passed` -> `before` (last row of given kinds), `stopStage`, `overruled`, `sameGate`, `holds`, one `row` | 25 | nothing; a record is walked more than once, no slower in the timings |
| the summing loop of `kindRing`: pass `len(f.lines)` | 5 | nothing |
| `sent.reason`, `.text`, `.last`: embed the newest `problem` | 3 | nothing |
| the body of `state` in testing.go -> `before` | 2 | nothing (F5) |
| `mainStage`'s "general chat" fallback, if it counts stage rows only | 1 | nothing after F1 |

About 260 lines is not reachable without dropping something the spec asks for: the reasons table with its patterns is about 60 lines, the marathon card about 48, the ring about 18. Whether one goes is the owner's choice. About 70 of the 447 lines are comments and blanks.

## Verdict lines

- fit to the spec: fit_with_fixes -- F1, F4; every Source row and every "Not counted twice" rule holds
- tests: fit_with_fixes -- F2; expected values are counted by hand from the spec; no duplicate row found; the whole package runs in about 9 s
- one road: fit -- no harness, project or language named in the new code; the kinds are the record's own words
- factory node: fit -- the three answers stand in the spec; Codex and version 1.0.0 runs show "not measured"
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F5; `cut`, `requestNamed`, `plan`, `donut.add` are shared rather than copied; `marathons` collects subagent files as `page.go::subagents` does, but needs their rows, so no join is asked
- CODE QUALITY: fit_with_fixes -- F5 (variadic parameter), "What can go"; no function over 60 lines or 3 levels
- VARIETY: fit -- a torn, missing or timeless record gives a word, nothing blocks
- frame invariants: AR-27 and AR-28 are named in the commit; the new reader follows both except F1's false count
- ratchets: not judged -- the branch has no pull request, so no CI run exists; a draft PR is needed. Only the builder's local `ci.txt` was seen
- builder's `similar:` and `friction:`: not given to me, not checked
- class completeness: axes walked: group against stage, note with and without a stop, own and foreign agents, text length, direction and spaces, count of requests, of problems and of reasons; neighbours: Testing (F3, F5), Cost (width at 1240 and 600: no page overflow)

## Spot-checks

- Four runs, page = script (returned, gap, not kept, stopped, again; hand-ins): live17 1,0,0,0,0 of 5; upd 0,0,0,1,1; walk11 1,2,1,0,0 of 7; roads1 2,0,0,0,0 of 7.
- 600 random records, same script: 596 equal. The other 4 differ only where a stage is gated again with a problem that a dropped row of its earlier gate held; the page counts it as not kept only, which the spec's words allow.
- Marathons counted from the transcripts by message id: 88, 88, 86 and one of exactly 80. The page's 3 is right arithmetic over the wrong files.

## Probe

Runner `mutate_once.py --root` on a scratch clone at 641d4b89, control green each time, tree clean after:
- `gateKey` drops the group, TestFactoryRecords: `outcome: survived`
- path note never counted, TestFactoryRecords: `outcome: survived`
- marathon figure without `partly`, TestFactoryMarathon: `outcome: survived`

The limit of three runs per verdict is used; other rules were checked by the random records, not by mutants.

## Trail

Read whole: the spec, its review, factory.go, factory_test.go, the diff. In part: page.go, testing.go, capture.go, the writers in tools/free, journal.go::StageRows, knowledge.go, mutate_once.py. Of factory/RULES.md only the section "Universality across projects" and the lines on the dashboard.
Scripts in `scratchpad/t-10937IMT-1`: `lib.py`, `four.py` (counts), `fuzz.py`, `perf.py`, `marathon.py`, `width.py`; pictures `scratchpad/dash/fq-*`.
Timings: wall clock of the built program, home folder empty. My first runs used `printed:` session ids, which search the whole home folder; they were stopped and are not used.
