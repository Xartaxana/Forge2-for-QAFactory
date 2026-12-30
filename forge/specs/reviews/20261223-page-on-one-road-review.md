verdict: blocker
failure_class: spec (item 4 says "skipped" and does not say that the skipped work must be named as unknown)

# t-10835IMT: review of node t-10829IMT, `fe9795ce..20c49b62 -- factory`

Findings: 9. Blocking: F1, F2, F3, F9. F4-F8 do not block and are due in the same round.

- window rule (capture.go::windows, stageAt): fit_with_fixes -- right on ordered records; F3 on a clock step
- stage rows and sums (page.go::stageRows, stageTable): blocker -- F1, F2
- unreadable record: fit_with_fixes -- never an error of the page, but F4
- journal.go (old lines skipped, StageRows): fit -- the skip itself is right; its effect on the page is F1
- `free status` (state.go::view): fit -- the line is as specified; F7 names a leftover
- data (dashboard.yaml, rates.yaml): fit -- no unused label; the rates parse and price
- tests: fit_with_fixes -- F6
- one road: fit -- no harness, project or language name in the rule; Codex takes the same path
- factory node: blocker -- F9
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F8
- CODE QUALITY: fit_with_fixes -- F7; no new function over 60 lines or 3 levels
- VARIETY: fit_with_fixes -- nothing stops a stage; F1, F2 and F4 give a silent known value on an unknown
- architecture: AR-27 and AR-28 (an unknown is never a known 0) are touched, and no commit names them
- less code: fit -- without tests 277 lines added, 761 removed
- class completeness: axes walked: launched stages, second session (readable, missing), two requests in one session, absent child, clock step, torn / over 1 MiB / folder / missing record, waiting and resumed, open window. Neighbours: By ticket, Summary, cards, `free status`

## Findings

**F1. Old 1.0.0 records show a known 0. Blocks.** capture.go::stages, journal.go::parseLines.
The builder's "0 requests, not unknown" is not acceptable: RULES, Measurement and money, "An unknown is never reported as a fact".
Input: a copy of `roads1-launched`, page built by this head:

    free_execute | 2 | 0 | 0 | 0 | 0s | 2m45s | none | (check)
    free_check   | 6 | 0 | 0 | 0 | 0s | 5m41s | none | (check)
    Sum          | 11 | 0 | 12 | [private] | ... | [private] | (check)
    The rows add up to the total | agree

The same project's journal holds 11 launches with [private] tokens (free_execute [private], free_check [private]). None of them is on the page, and the warnings do not mention them. By ticket, Summary and Project spend all show [private] as whole, and the three groupings "agree". `roads2-launched`: [private] shown, [private] launched.
Smallest fix: no reader comes back. `stages.jsonl` itself holds the `stage_session` rows (11 here). When a record has one, `stages` adds one `Unmeasured{Request: id, Why: "launches of version 1.0.0 are not read", Agent: "subagent"}`. The existing machinery then marks every stage row, the ticket, the sums and the check (seen working on an absent child file). One test row.

**F2. Work done in a second session gives a stage a known 0. Blocks.** page.go::stageRows, capture.go::callerUnit.
Input: r-1 starts in session C (plan :10-:20). The person goes on in session X, where check is handed 10:05:10 and gated 10:05:20, and the journal's `path_end` names X.
- X readable, with two requests inside the check window: `check | 1 | 0 | 0 | 0 | 0s | 10s | none | (check)`, "agree". The two requests go to `no ticket`.
- X's transcript missing: the same check row. In the request's own tab the Sum is also complete and says "agree". Only the All tab and the warnings name X.
The labelling of X's rows is older than this diff; showing it as a stage's known 0 is new. A session with no mark in the journal (neither start nor end) gives the same result with no warning at all.
The same zero comes from two requests in one session: r-2 is started at :30, r-1's check window is :40-:50, and a request at :42 is counted to r-2's `general chat`, though only r-1 has a window there. Item 1 of the spec gives it to r-1's check.
Smallest fix: in `stageRows`, a stage of a request with no row and no unit gets a `why` ("no model request found in its hand-outs"), so it reads unknown and its sum is not compared. This covers every case above, and stages with no caller request in F1. It does not catch a stage split between two sessions; that needs the window asked before the journal label (item 1 as written), which is the Lead's choice.

**F3. A clock step gives a negative stage time shown as known. Blocks.** capture.go::windows.
Input: `stage_start` check at 10:05:00, `gate` at 10:01:00. Output: `check ... | -4m0s | none | (check)`, Sum `-3m50s`, "Nothing unmeasured", "agree".
Smallest fix: a row whose time is before the previous window row's returns the existing named error ("rows out of time order"). One condition, one test row.

**F4. An unreadable record reads as "0 stages".** page.go::requestsCard, stageTable. Not blocking: the warnings name it, as the ruling asks.
Input: a torn third line, a file over 1 MiB, or a folder in the file's place. Output: card `0 stages`, Sum `Handed out 0`, `Stage time 0s`, data complete.
Smallest fix: keep the error on the Span; the card and those two Sum cells print the page's `unknown` when a request has it.

**F5. The subagent count hides an absent child file.** page.go::subagents. Not blocking: the row is marked incomplete.
Input: c1 spawns tuA (file read), c2 spawns tuB (file absent). Output: Subagents `1`, bare, beside `3 (unknown: ... file absent)`.
Smallest fix: `return b.partly(fmt.Sprint(len(files)), g)`, as `count` does.

**F6. Tests.** capture_test.go::TestStageWindows. Not blocking.
No row covers a window row with no usable time or a `stage_start` with no stage, though both are load-bearing refusals in `windows`. Add one row for each; F1, F2 and F3 need one row each. `TestCaptureEdges` and `TestEveryViewMarksUnfound` still say "a launch" / "each launch" in their comments.

**F7. What can still go.** Not blocking.
- page.go, template CSS: `.rq tr.sub td:first-child{font-weight:400}`; the stage tabs have no sub-rows now.
- page.go::member.session: a `switch` with one case; an `if`.
- page.go::stageNames plus the two loops in stageRows: one walk over the windows gives the names, counts and times; `stageNames` stays only for the card.
- state.go::timing: the 1.0.0 branch (`duration_s`) prints "stage time" by another method than the page's column of the same name (launch durations add up to 674 s, the page says 11m17s). Removing it leaves one figure.

**F8. A second reader of the record.** capture.go::windows, stagesBound. Not blocking.
The parser is shared, but the path `free/<id>/stages.jsonl`, the 1 MiB bound and the missing-file rule are written again beside free/record.go::read and gates.go::maxRecord. Smallest fix: one function in `journal` that reads and parses the record; both callers use it and `stagesBound` goes.

**F9. The spec lacks two required answers. Blocks by the rule; two lines.** forge/specs/20261223-page-on-one-road.md.
RULES, Universality, asks every node that writes `factory/` for `project differs:` and `free agent:`. Neither is there. The harness answer is ("The rule knows no harness").

## Seam and class notes

- **waiting and resumed.** Placed as the spec says: requests between the two rows, and after `resumed` with no new `stage_start`, are `general chat`. The page does not mislead in practice: `next` writes `resumed` and then a new hand-out or the gate in one call. In walk11-claude the only `resumed` without a new hand-out is 1.04 s from its gate.
- **Double counting.** None found. Each row has one label and one stage; overlapping windows take the first.
- **Item 6.** No profile holds a usage scope or a result-line usage source at the base (grep of factory/data; `message.usage` hits are the control).
- **Active time over stage time** (1m10s against 1m9s) is a request running past its gate; not a defect.

## Spot-checks

- walk11-claude: stage rows 17+7+12+56+21, general chat 14, Sum 127; "agree" holds.
- walk11-codex: every stage has its time and hand-outs, the rest `unknown` or `unmeasured`, "not compared".
- roads2-led opens; 180 requests, Sum agrees.
- Unused labels: none (control `col_stage_time` found).

## Trail

- Read: the spec, RULES.md, capture.go and page.go (stage, sum and card parts), journal.go diff, free/state.go, next.go, ask.go, all test diffs.
- Runs in my own clone and project copies in scratch; the originals were not touched.
- Probe (mutate_once.py, `--root` = my clone, control green each time):
  1. stageAt `t.Before(w.To)` to `!t.After(w.To)`, TestStageWindows: killed.
  2. stageRows drops `why: lost[...]`, TestPageStagesNoTranscript: killed.
  3. windows without the "no time" condition: invalid (build failure). F6 rests on reading the tests, not on this mutant.
- Input probes: a temporary test in the clone, kept as scratchpad `t-10835IMT-1/zz_probe_test.go.txt`; the clone was clean before the mutants.
- Not checked: the page of the base commit (a hook refused that checkout; the journal's counts served instead); CI (`gh` printed no run and no PR for this branch); the free package; Linux and macOS.
