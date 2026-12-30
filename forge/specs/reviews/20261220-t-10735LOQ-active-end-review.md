# Review t-10736LOQ of t-10735LOQ (L-555LOQ, the page part of L-556LOQ)

Diff `5b203d24..e86a488f` in /home/user/wt/t-10735LOQ. The commit touches transcript.go, transcript_test.go, page.go, page_test.go and data/dashboard.yaml. capture_test.go is in the dispatch's list but not in the diff.

## Verdict lines
- active interval runs to the request's last record (L-555LOQ): fit -- the demo figures are reproduced from the raw transcripts by an independent script (Spot-checks 1-2)
- lead capped as today, a one-record request unchanged: fit -- `from` is untouched; End == At for one record; TestPageWait page_test.go:448 still passes
- no time counted twice: fit -- inside any one cell, active() unions the intervals, and the union total is the same as with disjoint intervals (Spot-check 4); the cross-row attribution is in the class line
- `Launch time` header: fit -- dashboard.yaml col_harness; the re-rendered page shows it
- incomplete form, never 0s: blocker -- F1: a row whose launches all lack duration_s reads `0s (incomplete: ...)`
- general-chat row's empty cell kept: fit -- page.go `outside_stages` line still passes ""; the re-render shows `general chat|...|3m58s||`
- tests (Q5): fit_with_fixes -- F2, F3 (non-blocking); both mutants were killed
- one road: fit -- End is read through the profile's one `at` path in the one transcript reader; there are no names of a harness, language or project
- factory node: fit -- the commit carries `project differs: n/a -- package-internal`, `free agent:` and `harness: all`; for a harness with one record per request End == At, so nothing changes there
- DUPLICATION AND CONSISTENCY: fit -- harnessCell reuses the page's `tokens_incomplete` form (dashboard.yaml `tokens_incomplete`) and the shape of tokenTotal (page.go tokenTotal). Note N1 (non-blocking, for the Lead): `launch N of M` now numbers two spaces in one row. Searched: `gave no counts|launch %d of %d|tokens_incomplete` over tools/dashboard and data
- CODE QUALITY: none found -- searched: harnessCell is 17 lines; stageTable is 42 lines (page.go stageTable) at nesting 3, as before; keep() has no dead branch; the `End` field name says what it holds
- VARIETY: fit -- an End that does not parse or is not later leaves At, so nothing blocks; note N2 (non-blocking)
- architecture: fit -- the commit names RULES Measurement and money and Continuity (producer End and its reader page.go timelines in one commit); duration_s's producer is host_adapter/launch.go `res.DurationS = time.Since(t0).Seconds()` (a float, never 0 for a real launch), and free/run.go writeOwed writes 0 = unknown, so `secs <= 0` means no time, as the comment says
- class completeness: fit_with_fixes -- F4: capture.go `end` (open, until) and capture.go `records` (timeline) still use only At; fix of this round
- overall: blocker (1 blocking: F1); failure_class: capability

## Findings
F1 (blocks merge; page.go harnessCell). The figure is built unconditionally: `figure := dur(...)`. When every launch of a row has no duration_s, the cell still reads 0s. Input: one stage `plan` with two stage_session rows that have no duration_s (old data, the very case the form exists for). Output, rendered in a scratch copy of e86a488f: `plan|0s (incomplete: launches 1, 2 of 2 have no time)` and `Sum|0s (incomplete: launches 1, 2 of 2 have no time)`. The card says "a launch with no duration_s never reads 0s". The page's own rule for a figure with an unknown share (page.go `partly`, used by activeCell) shows the names alone when nothing is known. Fix: when `len(noTime) == launches`, return the launch names alone, without a figure (for example `b.t.f(key, ...)` with no `0s`), and add that row to TestLaunchTimeIncomplete. The card is silent on a row where nothing is known; this is the safe reading. The Lead decides whether `0s (incomplete...)` passes as "the known sum".

F2 (non-blocking; page_test.go TestActiveRunsToLastRecord, row "1 record"). It duplicates TestPageWait at page_test.go:448 (`row("QA-2", "", "1", "2s")`: a one-record request 2 s after a person message), and it costs a second buildPage. Cut it. The 3-record row carries the new behaviour.

F3 (non-blocking; page_test.go TestStageHarnessDuration comment and error text). It still says "Harness duration (cell 6)" and "harness duration cells"; that column is now Launch time. Reword it in the round.

F4 (fix of this round; capture.go `end` and capture.go `records`, outside owns). `end` builds "open, until <t>" from `parse(r.Req.At)`, so an open request's until stops one answer short. That is the same defect as L-555LOQ, now one line from fixed because Request.End exists. Measured size: up to 20 s in the demo; on 33,439 real requests under /root/.claude/projects, the largest inner gap is 163.5 s, and 37 requests are over 120 s. Its twin is `records`, which puts only `q.At` on the timeline. Then a later request's Prev can be an earlier request's first record, so B's interval can start inside A's tail. In one cell the union absorbs this (Spot-check 4). When A and B of one file fall in different rows (a stage boundary in the main chat), the overlap counts in both rows. The demo has 0 such overlaps (script below). Proposal: the Lead widens t-10735LOQ owns to capture.go: `end` reads `r.Req.End`, `records` also adds `q.End`, and one capture_test row covers it. Otherwise the Lead opens it as a node with an executor. The decision is the Lead's.

## Seam and class notes
- N1: Second sum, capture.go noCounts (`launch %d of %d gave no counts`, hard-coded in code), numbers a session's launches. The new Launch time numbers the stage row's launches, and in Sum it numbers the table's launches. In a stage row with two sessions (free_check, 6 launches), "launch 1 of 3" and "launch 4 of 6" can name the same launch. They do not contradict each other, but the page shows no launch numbers to map them to. The capture.go text lives in code, not in data. Pre-existing; this is a proposal for the Lead, not a fix of this diff.
- N2: keep() takes End from the last record in file order, even when that record's time is "" or does not parse. Then the earlier tail records' times are dropped, End falls back to At, and nothing names it. On real data the file order always matched the time order (0 of 33,440 keys out of order), and I found no record without a time. Non-blocking.
- Seams: transcript.go adds a field and changes keep() locally; the Tools merge is unchanged (the existing larger-out row passes). page.go: stageRow gains noTime, harnessCell becomes a method, and every call site is updated (3 sites, grep). Nothing is reordered.
- Ratchets / CI: no CI run was named in the dispatch; none was read.

## Spot-checks
1. Empirics (indep.py, my own reading of the raw jsonl: group by requestId, interval = lead from the latest first-record/person/tool_use time before the first record, capped at 120 s, up to the last record; union):
   - 526997d5: union 4m18.674s, tail sum 106.6 s
   - 79921825: union 2m47.512s, tail sum 69.5 s
   - free_check therefore 7m6.19s = page 7m6s, launch time 7m6s; the agent rows read 4m19s / 2m48s; the card's 107 + 69 s holds
   - all six demo files: union 11m49.087s = page 11m49s (the probe-project file 430ac838 is not in the page; with it the union is 11m50s)
   - general chat cfe64e51: 3m57.6s, so 3m58s
2. Re-render of e86a488f by the recipe gives the same rows as the builder's after-page (Trail).
3. Is the uncapped tail a waiting person? On 33,439 local real requests the inner record gap has p99 27.3 s and max 163.5 s. That looks like the model writing, not a person (the factory's 1800 s wait cap). Positive control: the same script finds the demo's multi-record keys (19/27, 29/33, ...).
4. Union: active() sorts by `from` and clips each interval at the running end. A = [a0, A.End], B = [max(B.At-120, P), ...] with P <= A.End. The union is continuous whenever B.At-120 <= A.End, and otherwise starts at B.At-120. Both match the disjoint form with P = A.End, so a cell's total is the same.
5. Dedupe winner: 0 of 33,440 real keys have a later record with a larger `out`, so At is always the first record, as the edge says.
6. `secs <= 0` premise: launch.go DurationS is time.Since, a float; free/run.go writeOwed writes 0 for unknown. Holds.

## Probes (forge/tools/mutate_once.py --root /home/user/wt/t-10735LOQ; tree clean before and after, `git status --porcelain | wc -l` = 0)
- M1: transcript.go `st.reqs[i].End = q.End` -> `_ = q.End`, test TestTranscript. Control green. Outcome: killed, by `TestTranscript/End_is_the_last_record_of_the_key: got "[x2 x2 x4 x4]", want "[x2 x3 x4 x4]"`. Run twice (the second run only to see the FAIL line), killed both times.
- M2: page.go `to = end` -> `to = at`, test TestActiveRunsToLastRecord. Control `ok`. Outcome: killed (by_ticket lacks `...<td>42s</td>`, shows 2s).
- 3 runs used, the cap.

## Trail
- Read: the diff; transcript.go (add, tools, request, keep); page.go (timelines, active, activeCell, partly, tokenTotal, stageRow, add, stageRows, stageTable, harnessCell); capture.go (records, before, end, noCounts site); data/hosts/claude-code.yaml transcript form; data/dashboard.yaml; page_test.go (TestPageWait, TestStageHarnessDuration, the new tests); factory/RULES.md whole; the after screenshot.
- `go test ./tools/dashboard/ ./tools/host_adapter/ -count=1` in the worktree: `ok factory/tools/dashboard 2.621s`, `ok factory/tools/host_adapter 1.253s`; the two new tests pass on -run.
- Scripts: /tmp/claude-0/s/381213511738/scratchpad/t-10736LOQ-1/indep.py (output: per-file unions above, `ALL union 0:11:49.087000`, overlaps 0 in every file).
- Re-render: /tmp/claude-0/s/381213511738/scratchpad/t-10736LOQ-2/page.html (`free_check|2|6|61|[private]|7m6s|7m6s|...`, `Sum|5|11|107|[private]|11m49s|11m26s|...`).
- F1 witness: scratch-only test t-10736LOQ-2/factory/tools/dashboard/zz_critic_test.go (output quoted in F1).
- probe: M1 killed, M2 killed (above).
