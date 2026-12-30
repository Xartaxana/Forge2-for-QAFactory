verdict: fit_with_fixes

# t-10839IMT: re-review of node t-10829IMT, `2708beaf..7b013baf -- factory`

F1-F9 are closed. Three new findings, none blocking. Do not drop N1.

## The nine findings

- F1: fixed: capture.go::stages. Copy of roads1-launched: free_execute and free_check read `unknown`; every sum in Summary, By ticket and both tabs is marked; `not compared`.
- F2: fixed: page.go::stageRows. Second session readable, second session missing, two requests in one session: check reads `unknown`, its Sum `not compared`. See N2.
- F3: fixed: capture.go::windows. The -4m0s input gives `rows out of time order`, Handed out and Stage time `unknown`. No false alarm on the 9 mybooks-runs records.
- F4: fixed: Span.Unreadable, page.go::stageTable, requestsCard. Torn, over 1 MiB and folder read; missing by TestPageStagesNoTranscript.
- F5: fixed: page.go::subagents, `1 (unknown: ... file absent)`.
- F6: fixed: five rows and both comments.
- F7: fixed: all four items gone.
- F8: fixed: journal.go::StageRows is the one parser and bound; the free road's error texts are unchanged.
- F9: fixed: the spec's section "Answers RULES.md asks for".

## New findings

**N1. A torn 1.0.0 record still shows the F1 picture.** capture.go:615-625. Does not block; fix this round.
Input: the roads1 copy with one torn line appended. Output: Spend [private], [private] tokens, Sum subagents `0`, Data complete, `agree`. The record's launches ([private] tokens by the first review) are missing. The warning says only `stage record unreadable: line 62 is not a JSON object`, not that spend is missing.
Smallest fix (not run): StageRows returns the rows before the bad line, and `launched` is computed before the `bad > 0` return. One test row. A missing, oversized or folder record keeps only the warning: its version cannot be known.

**N2. The page contradicts itself on F2.** page.go:859-861. Does not block.
Input: F2, second session readable. The stage says `unmeasured: ... no model request found in its hand-outs`; Warnings says `Nothing unmeasured.`
Smallest fix: capture.go::stages adds a warning for a handed-out stage that got no row.

**N3. Sibling of F3 in `free status`.** state.go:524-532 (timing). Older than this diff. Does not block.
Input: `waiting` 10:05, `resumed` 10:01: `waiting for the person: -240 s`. With no time on `resumed`: `-9223372037 s`.
Smallest fix: when either time is absent or the step is negative, print `unknown`.

## The two leftovers

1. Torn 1.0.0 record: worse than it sounds, N1.
2. All tab: slightly wider than named. With r-2 torn, the row `check | 1 | 0 | 1 | 15 | 12s | 10s` has Data complete, so every figure of the row omits r-2, not only the handed count. No money is lost: r-2's requests are in general chat and the Sum. It may be dropped.

## Verdict lines

- tests: fit -- three mutants killed; one row per ruling; no new file
- one road: fit -- no harness, project or language name added
- factory node: fit -- both answers present
- DUPLICATION AND CONSISTENCY: fit -- none found: grep of `stages.jsonl`, `rowsFile`, `RowsFile` in factory/tools
- CODE QUALITY: fit -- no function over 60 lines
- VARIETY: fit_with_fixes -- nothing stops a stage; N1 is a silent known value
- architecture: fit -- AR-27, AR-28 named in the commit
- less code: fit -- without tests the node adds 326, removes 782; this round +87, -64
- class completeness: walked launched, torn, oversized, folder, missing, clock step, no time, absent child, second session, interleaved; Summary, By ticket, Warnings, cards, `free status`

## Trail

- Read: the fix diff with tests, spec, first review, RULES.md (Universality), capture.go, page.go, free/state.go in part.
- Own clone at 7b013baf and project copies in scratchpad/t-10839IMT-1; originals not written.
- Input probes: temporary tests in the clone, removed before the mutants (status empty before and after). Pages of the copies were built by calling `page`.
- walk11-claude (127 requests) and roads2-led (180): sums agree, no false unknown.
- Mutants (mutate_once.py, `--root` = the clone, control green each time):
  1. `if launched` off, TestPageStagesNeverAKnownZero: killed.
  2. F2 condition off, same test: killed.
  3. `at.Before(last)` off, TestStageWindows: killed.
- Control: dashboard green; journal red only by TestStoriesAndUnwritable.
- Not checked: CI (`gh run list` printed no run for the branch), the free package, Linux, macOS, walk11-codex.
