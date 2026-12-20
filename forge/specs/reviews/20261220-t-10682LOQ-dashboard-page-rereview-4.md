# Re-review t-10682LOQ (logic, round 4 of 4): N4 PAGE fix round (w/t-10656LOQ, `git diff cd009986..d13b9417`)

This review checks the fix diff against verdict t-10678LOQ F1-F5 and the Lead's rulings in brief t-10682LOQ: F1, a unit's agent key is the chain kind its rows would carry, and the Q1 stage key is withdrawn; F2, units-only composition shows `unknown`; F3, one form `<figure> (unknown: <line>)`; F4, the test walks rows; F5, the duplicate is removed. Builder material: the commit body of d13b9417 and scratchpad/t-10656LOQ-4/red-before.txt. This is the card's last round, so each finding says whether it is test-only, wording-only, or logic (logic goes to the Architect).

## Verdict lines
- page.go / capture.go (N4 PAGE, round 4): fit_with_fixes -- 0 blocking. One test-only fix (T1). One question for the Architect that would add logic (Q1). One wording note outside the diff (W1).
- F1 (unit agent key = the chain kind): fit. Every producer of `Unmeasured` now sets `Agent` to the same literal its own rows carry: capture.go:162 and :283 `caller` (rows :299); :318 `subagent` (rows :351); :369, :374 and :393 `launch` (rows :397). `agentKeys` (page.go:341) returns that value, or nothing (which means the unknown row). The stage key is gone. In witnesses A/B/C the subagent row and the launch rows are now `incomplete` and name the unit. No `build` or `plan` agent row appears.
- F2 (units-only composition): fit. World D prints `in | unknown` ... `cache_write_1h | unknown`. A mixed page keeps its per-kind figures plus the view note, which ruling L-532LOQ 2 allows.
- F3 (one form): fit. `partly` (page.go:501-512) is the one rule behind `count` and `activeCell`. World G prints `4s (unknown: 1 requests with no time; unknown: r-00000001 C: child: unmeasured: file absent)`. The launch table's count uses the same rule.
- F4 (test walks rows): fit_with_fixes -- T1. The row walk is exact in both directions for the rows it lists. But the view-level guard from ruling L-532LOQ 4 ("a tenth view cannot forget the rule") was dropped, not kept beside the walk.
- F5 (duplicate): fit. The `named` list is gone. TestPageViews by_ticket (page_test.go:95) is now the only exact pin of the `QA-2` cells.
- Builder's call on "Tariff date" and "Free requests": fit, with one question (Q1). "Free requests" is `len(b.cap.Spans)`, a count of journal spans that the journal fully knows; it is not a sum over the member set. "Tariff date" lists the rate-row dates behind the price figure shown, and the price line beside it carries the unit's marker (witnesses A and F). On a units-only page it reads `none` (world D), which is the same word an empty page shows. See Q1.
- Tests (Q5): fit_with_fixes -- T1. 3 own mutants, 3 killed. The red-before is a real assertion red on cd009986 for A, B, C and the D composition, with no import or collection failure. Expected values are traced to P18 (a) and AR-27/28 in the comment at page_test.go:163-168. No duplicate row. The rewritten table stays in the existing file and runs in 0.03 s.
- One road: fit. The diff adds no language, project or host branch. The labels `unknown` and `untimed` come from rows of dashboard.yaml.
- Factory node: fit. The `project differs:`, `free agent:` and harness answers are unchanged from t-10662LOQ. The diff names no harness.
- VARIETY: fit. An `Unmeasured` with an empty Agent goes to the agent view's `unknown` row. Nothing blocks, and nothing defaults to a known key.
- Architecture: fit. The commit names AR-27 and AR-28, which are the invariants it touches. The producer `Unmeasured.Agent` and its reader `agentKeys` change in the same commit. The positive control is the same-shape grep `Unmeasured{` (6 producers, all set Agent). No second key form remains.
- DUPLICATION AND CONSISTENCY: fit. none found: grepped `tokens_unknown` (page.go:409, :412, :503, :734) and `unmeasured"` (page.go:206, :393, :583). The unit line in `partly` and in `tokens` is the same data row (`tokens_unknown`), not a second form. The kind literals sit in the same function as the rows they mirror (callerUnit, children, stageUnit), and M1/M3 show that a mismatch is killed.
- CODE QUALITY: fit. `partly` is 12 lines, `activeCell` 19 and `agentKeys` 9, with nesting at most 2. The test function has the same depth as at the base (for/for/for/if). gofmt -l printed nothing and go vet printed nothing. No dead state: `launched` and `stagesOf` are still read (page.go:358, :647).
- class completeness: surface "a figure over the member set". Every view of Build was walked over worlds A-E (by the builder's row walk and my witness) and F/G (my witness). In F, three units of three kinds (subagent, launch, caller) each mark only their own agent row; QA-1 carries the subagent and launch lines; QA-2, r-00000002 and `no ticket` carry D; and the summary carries all three. Neighbours: no-date / untimed rows (G), the launch table (B, C, F), top tools (D). Not marked by design: Free requests and Tariff date (Q1).
- probe: 3 runs on mutate_once.py, all killed (Probe). Tree status was empty before and after.

## Findings
T1 (test only; does not block merge; fix before merge recommended). page_test.go:197-208. The walk puts a row in `holds` only when `sums[v.ID]` or `w.rows[v.ID]` lists it, and a row outside `holds` must carry no marker. So a view missing from both lists, such as a new tenth view that groups members and drops units, shows only unmarked rows and passes. The old per-view check (`figure && !marked`, at cd009986 page_test.go:179-181) caught that case, and this diff removed it. A trace by hand shows it: for such a view `holds` is false on every row, so line 205 reduces to `lined || unknown || incomplete`, which is false on an unmarked row. Fix: add back, beside the row walk, a per-view check: `w.marker != "" && figure && !strings.Contains(sec, w.marker) -> error`. It is one condition and adds no logic.

Q1 (logic, to the Architect; does not block; not a regression, since the base gives the same in world D). page.go:581-590 `tariff`. On a units-only page the summary reads `Tariff date | none` next to `List price | unmeasured: D: session not found`. `none` is also the word for a page with no members at all. So an unknown is shown in the same words as a known absence, the same class as F2. The rows behind the missing price would have a tariff date. Proposal: when `g.unitsOnly()`, `tariff` prints `unknown`, the rule `count` follows. For a mixed group I judge the builder right: the dates describe the price figure shown, and that line carries the marker.

W1 (wording only; outside this diff; base the same). page.go:206 wraps `unmeasured: %s` around capture.go:416's Why `unmeasured: no date`. World G's `no ticket` row prints `unmeasured: unmeasured: no date`. Smallest fix: capture.go:416 Why `no date`. Its row capture_test.go:280 (`[unmeasured: no date]`) changes with it.

## Seam and class notes
- capture_test.go:362, :365: two expected strings gain ` caller`. That is the new field in the struct print, so the change is additive, and no row's meaning changes.
- CI: no run exists for d13b9417. The remote `w/t-10656LOQ` is at 4c343118, and its run 50637407839 is red on `refs`: in 8 files the `// card:` line names a task id (t-10619LOQ, t-10656LOQ, t-10571LOQ) instead of a card. That is outside this diff, but acceptance needs a green run on the pushed head.
- The out-of-class gap `stage open, until ...` from t-10678LOQ is unchanged (non-goal).
- The builder's `similar:` / `friction:` lines are not in the manifest material (commit body, red-before), so they were not checked.

## Spot-checks
- Witnesses A-E were re-run at d13b9417 (scratchpad/t-10682LOQ-1/wAE.txt). A: `subagent | 2 (unknown: r-00000001 C: child: unmeasured: file absent) | 4s (unknown: ...) | ... | incomplete`, and `caller | 3 | 8s | ... | complete`. B: `launch | 1 (unknown: ... launch killed ...) | ... | incomplete`. C: `launch | 1 (unknown: r-00000001 L2x: session not found) | ... | incomplete`. D: every cell is `unknown`, composition included. E: the no-unit control is byte-equal to the cd009986 output (`diff` of E.new.html vs E.d13.html printed nothing).
- World F (three kinds), by_agent: `caller | 3 (unknown: D: session not found)`, `launch | 1 (unknown: ... launch killed ...)`, `subagent | 2 (unknown: ... file absent)`. Each row names only its own unit. by_model: `m1 | 6 | ... | complete`, and `unknown` holds all three.
- Battery: empty and one (D, E); nesting (a child unit keyed `subagent` in caller and launch sessions alike, capture.go:318); broken input (G, unparsable time). Encoding, links, redactor and limits do not apply: the diff changes no parser or path, and active_gap_s is untouched.
- Cyrillic: 0 in the diff and 0 in the commit body (control `Вид` = 1). CRLF: 0.

## Probe
Clone scratchpad/t-10682LOQ-1 at d13b9417. Before the probes, `git status --porcelain` printed nothing. Control: TestEveryViewMarksUnfound and TestPageViews passed (ok 0.031s). The runner also ran its own control before each mutant.
- M1 capture.go:318 `l.stage, why, "subagent"}` -> `"caller"}` (producer's Agent). Killed at page_test.go:206, A: the caller row is lined but not held, and the subagent row reads `complete`.
- M2 page.go:502 `partly`, `if len(g.why) > 0 {` -> `if false {`. Killed at page_test.go:206: in the summary of A, B and C, `Model requests | 5` and `Active time | 8s` are unmarked. Only the summary rows kill it, because in a view row the tokens cell carries the marker for the whole row.
- M3 capture.go:393 `Agent: "launch"` -> `Agent: "plan"`, which puts the withdrawn stage key back. Killed at page_test.go:206, C: `launch ... complete` and `plan ... incomplete`.
- After the probes the sha256 of capture.go and page.go equals `git show HEAD:` and status printed nothing. The witness files were added only after the probes.

## Trail
- Read: brief t-10682LOQ; critic.md; verdict t-10678LOQ; the whole diff (4 files); page.go 220-590 and 590-794; capture.go 140-429; page_test.go 163-212; red-before.txt; the commit body of d13b9417; dashboard.yaml labels (`sum_requests` "Free requests", `sum_tariff` "Tariff date", `untimed`, `tokens_unknown`).
- Greps: `Unmeasured{` over factory (6 producers, all with Agent); `Unmeasured` (no other producer: transcript.go:197 is a different field); `launched|stagesOf` (still read).
- Witness: scratchpad/t-10682LOQ-1/factory/tools/dashboard/witness_test.go (A-E, copied from t-10678LOQ-2) and witness2_test.go (F, G). They were run at d13b9417 and, for F/G, at cd009986 (W1 and Q1 are the same at the base).
- CI: `gh run list --branch w/t-10656LOQ` shows run 50637407839 (4c343118), failure; `--log-failed | trim.py` shows `refs: red, 8 findings`.
- DoD (`cd /home/user/wt/t-10656LOQ/factory && go test -count=1 ./tools/dashboard/ ./tools/knowledge/ ./tools/rows/ 2>&1 | tail -4`):
```
ok  	factory/tools/dashboard	0.421s
ok  	factory/tools/knowledge	0.419s
ok  	factory/tools/rows	0.507s
```
