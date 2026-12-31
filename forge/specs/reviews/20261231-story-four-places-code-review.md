# Code review: the story's four places (t-11809CWD, L-767CWD)

Commit 9421896e34ad on `w/t-11808CWD`, cut from 678761eef. Spec: version 3, sections 1 to 4.

story-four-places code: fit_with_fixes -- 0 blocking; 5 fixes before merge (C1-C5): one test gap, two cuts, two docs sentences

## Findings

**C1. A case row with both a path and a reason is not held by a test. Medium, fix before merge.** `factory/tools/record/trace_test.go`, `TestChainNoCase`. The schema allows both fields in one row. The code is right: the file is printed. But no test row has both, so with the `path` test taken out of `noCase` every row still prints the same and the tests stay green, while a real case file with a note would print as `none, reason 1`. Fix, no new line:
```go
file := row("cases", f{"checks": "CHK-1", "path": "full.log", "name": "3", "why": "no steps"})
```
No `want` changes.

**C2. `noCase` is not needed. Low, fix before merge.** `factory/tools/record/trace.go`. 8 lines fewer with the same print:
```go
// uncased is why there is no case, each reason once, in the order of the case rows: of those with no file whose checks print
// a line. One reason repeated on every line filled the report of a story (L-767CWD).
func (d Story) uncased() (out []string) {
	for _, row := range d.Live("cases") {
		prints := func(check Item) bool { return len(check.List("then")) > 0 }
		if why := flat(row.Text("why")); why != "" && row.Text("path") == "" && slices.ContainsFunc(d.standing(row.List("checks")), prints) {
			out = append(out, why)
		}
	}
	return once(out)
}
```
In `cased`:
```go
if i := slices.Index(c.whys, flat(row.Text("why"))); where == "" && i >= 0 {
```
Take it together with C1: the `where == ""` here is what C1 holds.

**C3. A duplicate test row. Low, fix before merge.** The first row of `TestChainNoCase` (`nil`, no case rows) repeats the `none :=` world of `TestChain`, which compares the whole print with no case rows. Cut the row and the `if c.cases != nil` around `must`. The row with only a file stays: it is E1's second half.

**C4. A docs sentence is narrower than the code. Low, fix before merge.** `factory/docs/story.md`, row of `story_report`: "but the place of a result, when the list of requirements gets a file of its own". The gate `six_results` also tells this step to revise any `delivery` row whose place holds no file. Replace the end with:
> it changes no other step's rows but the place of a result, when the list of requirements gets a file of its own or a place holds no file

**C5. Two docs sentences say more than the code. Low, fix before merge.** `factory/docs/story.md`.
- "Files there are not asked about as changes." A deleted one is (E6; the page says so itself under "Where results go"). Replace:
> New and changed files there are not asked about; a deleted one is.
- "Where a check has no case file, its line says `case: none`". With no case row at all the line says `case: -`. Replace the first clause:
> Where a case row gives a reason in place of a file, the line says `case: none`,

## Edges

1. E1: right; the print is byte for byte the old one on every real record whose case rows all have a path, or that has none. E2: right, tested whole (flat, once, own number, a reason with no line left out). E3: right, tested. E4: right by reading: `askDelivery` asks only that each of the six is named, `askSixResults` only that a file is there; no test of it, as the spec says. Broken E1 to E3 would show, but for C1.
2. 40 added code lines (6 of them comments) against 14: the estimate missed the filter by printed lines and the numbering, both asked by E2. C2 takes 8 off, C3 three test lines. No other needless code.
3. All 17 quoted texts of sections 1 to 4 stand once, word for word, at their anchors; the inline changes (Outcome of two pages, the disposition bullet, How checked of `automate.md`) too. With them taken out, nothing else in the four pages and 86 rows compared differs. Left out: only section 5, on purpose.
4. C4, C5; the rest of both pages agrees with code and briefs.
5. One reason shared by two rows, one of whose checks prints no line: printed once, by the row that prints. Path and why: the file wins, the reason is not listed (C1).
6. An ended case row gives no reason and no `none`; a reason only it had leaves the head. Right.
7. Readers: the briefs lean on the first line and the words of the requirements, both unchanged; none quotes `case:`. No code parses the print. `record_cli_test.go` has no case row. `report.md` allows a named file for the list.

Siblings: `event-driven.md` (bare sleep), `performance.md` (a pause on purpose: "a need other than waiting"), `record-schema.yaml` ("by hand" is enough: the reason of a main place goes into `findings`) agree. None left.

## Verdict lines

- Tests: fit_with_fixes -- expected values come from the spec and are compared whole; the builder's red-before is a real red (old print), not an import error. One gap (C1), one duplicate row (C3). 34 test lines to 43 of code: within the budget.
- fit to spec: fit
- silent points: fit -- an empty reason prints as before, no blank line
- seams: fit -- additive, nothing reordered
- one road: fit -- no language, project or case in a shared mechanism
- factory node: fit -- harness, `project differs:` and `free agent:` answered in spec and commit
- otherwise: fit -- tried: a `delivery` word nobody knows (kept, its place counts), a case row with neither field filled (`-`), a pause for a call limit (stays, named), a main place no test can see (by hand, with why)
- VARIETY: fit -- no unknown value stops a step
- Architecture: fit -- no gate or field changed; producer and reader of the `evidence` row: the plan or tester, `storyPlan`
- DUPLICATION AND CONSISTENCY: none found: searched `reason %d`, `no case`, `once(` over `factory/tools` and `factory/cmd`; `once` is reused
- CODE QUALITY: fit_with_fixes -- C2; no function over 60 lines or 3 levels
- judgment into code: none
- ratchets: no row added or raised; no new `default_of` or allow row
- docs: fit_with_fixes -- C4, C5
- class completeness: axes walked: briefs, pages, docs, schema, gates, print readers; leftovers: none
- replacement texts: C1-C5 re-read; C1 to C3 run in a copy, inputs: path only, path and why, why only, shared why, ended row, ended check; not re-read: none
- probe: none -- three runner calls, all `invalid`: I gave `--package` with a leading `factory/`, so no mutant was tested; the cap of three is spent. C1's survival is by reading, not by a run.

Named, not a finding: RULES.md asks that text added to a role's start load removes as much; the builder says it is not met. Added characters: `part_ask` 676 (every step), plan 723, critic 460, report 387, tester 270, sources 174, second reader 125. No threshold is set.

For the proof: on the `ao3-story-1` record the print falls from 14,841 to 11,762 words. The rest of the promised cut rests on the texts.

## Trail

- Read: the seven given files, the plan re-review (not the first review), `story_gate.go`, `changes.go`, `edit.go`, `story.go` in part, `record-schema.yaml` in part.
- Text comparison by script over parsed rows and pages, base against commit.
- Copies of 20 real records (13 load; 7 are refused alike by both versions, "record.yaml was changed outside factory record") and 60 random worlds: old, new and C2 forms printed; new and C2 identical; an own count of reasons, numbers and cells agrees on 60 of 60, 36 rows with path and why, 26 ended rows.
- `go test -count=1 -run 'Chain|Trace' ./tools/record`: ok; with C1 and C3, and with C2 too: ok. `staticcheck`: 0 findings.
- Not run: the full set (CI after this review; the branch is not pushed).
