# Code re-review: the Factory page after its fixes (t-10938IMT, L-609IMT)

Reviewed: 641d4b89..7a03bce0, branch w/factory-page, against F1-F7 of `20261224-factory-page-code-review.md`.

20261224-factory-page code, round 2: blocker -- 1 blocking (R1: CI is red on the new `row`), failure_class: capability; R2-R4 are fixes of the same round, none blocks alone

F1-F4, F6 and F7 are fixed. F5 is fixed with a regression (R2). The new record walk gives the same lines as the old one on every record the factory can write; R3 is a crash on a damaged one.

## Findings

R1. **Blocks. CI fails: `tools/dashboard/factory.go::120:row cyclomatic 18 > 15`** (pull request 165, run 51641564871, job go-cover, step go-crap; every other matrix job is green). The joined `row` came from the first review, which named this bound as not checked.
Fix: move the three "not kept" kinds out of `row` (`factory.go:134-146`) into a method `kept(rs, i)`; `row` keeps one case, `"knowledge_dropped", "knowledge_not_written", "save_note"`, that returns it.
Tried in a scratch copy: the finding is gone, package tests green, output unchanged.

R2. Fix before merge. **A missing stage record on the Testing tab now says "cannot be read: free/r-00000001/stages.jsonl is missing"; before it said "not recorded".** `testing.go:171`. The Testing spec (20261223, Edges) says a missing file is "not recorded". Cause: `state` reads `Unreadable`, where `windows` has already replaced the "file does not exist" error with a sentence of its own. No test holds this.
Fix: `Span` keeps the read error itself (`sp.Record, sp.Torn, sp.Failed = rs, bad, err` at `capture.go:653`). `state` then has `case sp.Failed != nil: return b.why(sp.Failed)`, and `unread` (`factory.go:160`) becomes `sp.Torn > 0 || sp.Failed != nil`. This also removes the three-part condition that `state` and `unread` each spell out.
Test row: a request with a plan and no `stages.jsonl` shows "not recorded" in the state column.

R3. Fix before merge. **One damaged row brings the whole page down.** `factory.go:100 sameGate` compares raw JSON values with `==`. Two `gate` rows with `"group":[1]`, or a `gate` and a `debt` with `"stage":{"id":"a"}`, give `panic: comparing uncomparable type []interface {}`; nothing in the package recovers. The old `gateKey` compared text and did not crash. The factory's own writers put only a text and a number there, so it takes a damaged or hand-edited record. But `stages` promises "never an error of the page", and one such request hides all the others.
Fix: `return x != nil && fmt.Sprint(x["stage"], "/", x["group"]) == fmt.Sprint(y["stage"], "/", y["group"])`. The `x != nil` also restores the old answer for a `knowledge_dropped` row with no gate before it.
Test row: two gates with `"group":[1]`; the later one's problem is the one gap.

R4. Fix before merge, one line of the spec. The page's title changed from "Testing and cost" to "Factory dashboard" (`dashboard.yaml:24`). The commit names it, but it is in none of F1-F7 and the spec does not mention it. Add it beside the `no_verdict` line of the spec.

The code of R1-R3 together, as tried: `C:/Users/i_mas/AppData/Local/Temp/claude/s/851190401379/scratchpad/t-10938IMT-1/proposed.diff` (the new field `Failed` still needs its place and comment in `Span`).

## F1-F7

- F1: fixed -- the proposed filter is in, spec card 6 says it, and a test gives "not measured" for agents outside every stage. live17 was not run again: the line is the one the first review tried there
- F2: fixed -- three rows added, all three mutants now killed
- F3: fixed -- the proposed rule stands as written at `page.go:1363`; no new screenshot taken
- F4: fixed -- the spec's edge is now "plus three seconds"
- F5: fixed_with_regression -- one read, `windows` takes a plain span; see R2
- F6: fixed -- the place stands in backticks; knowledge tests green, and `is not a file or folder here` is pinned only for `PlaceProblem`, which did not change
- F7: fixed -- both tables end at 200 through one helper, `rest`; 201 reasons give 200 rows and "1 more, not listed"

## Verdict lines

- fit to the spec: fit_with_fixes -- R2, R4; each "Not counted twice" rule was traced in the new walk and holds
- Testing's state column: fit_with_fixes -- missing: wrong word (R2); empty: "open"; torn at line 1 and line 3: the line is named; a folder in its place, over the size limit: "cannot be read: <why>"; rows without times: the state still shows
- tests: fit_with_fixes -- the new rows kill their mutants, with no duplicates; missing are the rows of R2 and R3
- one road: fit -- no harness, project or language named in the diff
- factory node: fit -- the spec's three answers are unchanged
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- the same "record was not read" condition is written in `state` and in `unread` (R2 joins them); `before` now serves both tabs
- CODE QUALITY: blocker -- R1; no function over 60 lines or 3 levels
- VARIETY: fit_with_fixes -- R3: an unexpected value stops the page
- frame invariants: AR-27 and AR-28 named in the commit; an unknown is never 0 in any case tried
- ratchets: blocker -- go-crap red (R1); the diff raises no ratchet row
- class completeness: axes walked: record missing, empty, torn, unreadable, oversized, without times; stage and group missing, empty, text, number, list, object; problems as list, text, number, null; 200 against 201 rows; neighbours: Testing's state column

## Spot-checks

- Old walk against new, 300,000 random records in one process, about 851,000 lines: 326 records differ, and the three printed ones all have a gate with neither stage nor group, which the factory never writes. With the fix of R3: 0 differ, also after the split of R1.
- The new walk is slower on a long record, since each row scans the others: 300 rows 10 ms, 3,000 rows about 1 s, 10,000 rows about 9 s. live17's record has 20 rows, so no fix is asked.

## Probe

`mutate_once.py --root` on a scratch clone at 7a03bce0; control green, tree clean after:
- `sameGate` without the group, TestFactoryRecords: `outcome: killed`
- a path note never counted, TestFactoryRecords: `outcome: killed`
- the marathon figure without `partly`, TestFactoryMarathon: `outcome: killed`

## Trail

Read: the fix diff, the first review and the spec whole; factory.go and most of factory_test.go; in part capture.go, testing.go, journal.go::StageRows, knowledge.go. Of factory/RULES.md only a search for "dashboard".
Control run on the clone: `ok factory/tools/dashboard 9.003s`, `ok factory/tools/knowledge 2.676s`. The proposed code: `ok factory/tools/dashboard 6.125s`. The complexity check was repeated locally with the repo's own `go_metrics` on this package alone.
CI ran on c2265f37, which is 7a03bce0 with main merged in; the merge changes only forge files and the journal. It landed while this review was running; the probes used the clone and were not affected.
Scripts: `scratchpad/t-10938IMT-1` (`gen.py` old against new, `fix.py`, `split.py`). The branch's worktree was not written to and is clean.
