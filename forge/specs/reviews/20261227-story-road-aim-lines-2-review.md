# Review 2: the shared aim and the free request's five lines (t-11232JHC)

Under review: `git show c8801f7fa`, part C (`{AIM}`, "2.7 The free request's rows") and part A (`flowSlots`). Code read on `w/story-road` at 9e64c021b.

verdict: blocker -- F1, F2, F3 (3 blocking, 5 to fix before the build)
the slot aim: blocker -- F1: filled as written, every onboarding brief is refused
the aim's text: blocker -- F2: only its first sentence was widened; the second still orders a test of everything
free_plan: fit_with_fixes -- F4: a second measure of what matters, beside the row's own
free_execute: blocker -- F3: it promises product behaviour and a verdict to requests that have neither
free_check: fit_with_fixes -- F5: leaves out half of the row's work, what was written
free_final: fit_with_fixes -- F6: no word for work done or left undone
free_onboard: fit_with_fixes -- F7: the line is right; the reason for leaving out the aim no longer holds
the story's six rows with the new first sentence: fit -- read in each; nothing contradicts it, with F2's text too
readers of the rows: fit_with_fixes -- F8: part C says `golden.json` does not change; nine of its cases do
failure_class: spec
class completeness: axes walked: cases only, a question, a test changed, one narrow thing, a list to look at, the onboarding, a plan with no checker, a slot unnamed, a row missing, later turns; neighbours: the answer, list, return and final-again texts
one road: fit_with_fixes -- one home for the text is right; F1 gives it one filler, F7 takes the one row left outside
factory node: fit_with_fixes -- plain text, works on any harness; `project differs:` and `free agent:` of section 9 cover the story's rows, 2.7 says neither for the request's: n/a (no path, format or limit is fixed) and "no: measured by the fourth pass" would do
otherwise: blocker -- F2; cases tried at "a product was tested": "rename these tests", "what does this status mean", "write the cases, run nothing"
VARIETY: blocker -- F1 stops a stage
duplication and consistency: fit_with_fixes -- F1: two entries for one slot, where `fill.shared` already serves both roads
code quality: none found: no code in the diff
tests: fit -- no new row owed: `TestRepeatOnboardingSeesAll` goes red on F1 as it stands, `golden.json` holds the texts
probe: none -- texts of a spec, no behaviour to break
replacement texts: F1-F8 re-read; not re-read: none

## Findings

**F1. Blocks. Part A line 116: "node A6 adds the same entry to `slots` of the free request", as `language`.** `slots` ends in `rows.RenderBrief(row.Text, f.out)`, which refuses a slot the row does not name ("unused slots [aim]"); only `flowSlots` has `onlyNamed`. `free_onboard` "gets its line alone", so its row does not name the slot. Input: any `free start --onboard`. Result: no brief, and no project can be got to know. The same entry would also make D-161CWD's way back (take the text out of the request) a code change.

Fill it where the slots taken by naming are filled for both roads, `fill.shared` in `free/brief.go`:

```go
	if strings.Contains(text, "%(aim)s") { // the aim of the whole work: one home for both roads (D-161CWD)
		f.out["aim"] = f.part("part_aim", "", nil)
	}
```

Part A, in place of the bracket after `aim`: "(the row `part_aim`; node A6 fills it in `fill.shared`, for a row that names it, as `need` is, so a story and a free request take it from one place, D-161CWD)".

Traced: a free row that names it is filled; one that does not gets no entry and renders; a story row is filled, then passes `onlyNamed`; a `moment` row drops it by `onlyNamed`; named with no `part_aim` row: "brief: no part_aim row", refused before anyone gets a brief.

**F2. Blocks. The aim's second sentence.** "when a product was tested" governs only the end of sentence one. "For that, every requirement in the scope they gave is collected, and checked or named as unchecked with why; ... real bugs are found" binds every request. Against it in the rows: `free_plan`, "`answer`: a question you can answer from what you read, with no action on the product"; "`work`: ... carries no judgement of the product". Input: "rename these tests by our rule". The planner reads that every requirement must be checked, and his row says "In doubt between two routes take the heavier": a small job gets checkers. The executor fills `not_done` with requirements nobody asked about.

```
The aim of the whole work: the person can act on its result without doing it again. For that, all they asked for is done, or named as not done with why. When they asked to test or check how a product behaves, they can also decide from the result whether what was tested may be delivered: every requirement in the scope they gave is collected, and checked or named as unchecked with why; every pass and every failure has its proof; real bugs are found and none is invented. The person's words and every limit or ban come before this aim. Where the text below leaves a choice within your step, choose what serves the aim. The aim gives you no new permission and no other step's work.
```

The condition uses the planner's own words for `tests_product`, so the two cannot part. In a story it always holds, unless the person asked for less; then the step's own text says what to collect.

**F3. Blocks. `free_execute`.** "how the product really behaves: the verdict rests on it before anything else" against `free_plan`, "`work`: ... carries no judgement of the product for anyone to rely on" (one executor, no last stage), and `free_final`, "A verdict is given once ... always when the request asks to test the product ...; else where the request asks for one". Input: "write the cases, run nothing": the line tells him his step is there to show the product.

```
Your step is there to do what was asked and to show, with proof another can open, what came of it and, where a product is tested, how it really behaves.
```

**F4. Before the build. `free_plan`.** "the work goes where a failure would hurt most" against "At least one target is `main`, the part or parts the person named as mattering most, else the one the request leans on most". Input: the person says the export matters most; by the line the planner marks payments.

```
Your step is there so that nothing the person asked for is lost on the way, and the most care goes to what matters most to them.
```

**F5. Before the build. `free_check`.** "a missed bug or a false pass ... not after delivery" against step 1, "For a page about writing (tests, cases, bugs, a report), look at what the first tester wrote by it". Input: a request for cases: no bug, no pass, no delivery; yet a checker is always sent.

```
Your step is there so that what the first tester missed or got wrong, on the product or in what they wrote, is found here and not by the person later.
```

**F6. Before the build. `free_final`.** This stage also closes requests for cases, tests or a cause, where the news is what was done. The row has "a look that stays unmade is named".

```
Your step is there so that the person sees at once what came of the request: what is done or proven, what is broken, and what is left undone or unproven.
```

**F7. Before the build. `free_onboard`, "gets its line alone, for it tests nothing".** The aim was widened exactly for work that tests nothing. D-161CWD: "a brief of either tells its executor the same two things", asked about "the request's five briefs". And the docs line of 2.7, "every brief tells its performer the aim of the whole work", would be false. The aim of F2 reads rightly there: a topic is `done`, `asked`, `not_applicable` or `unavailable` with why. Its line stays as written. Proposed text of 2.7: "Each of these rows gets one paragraph after its first: the slot `%(aim)s`, a space and its own line." To keep the exception instead is the Architect's to say; the docs line then names it. With all five rows naming the slot the onboarding no longer breaks, but F1 stays: one filler, and a row the text is taken out of again needs no code.

**F8. Before the build. Part C against itself, and A6's files.**
- C1: "`golden.json` does not change: it proves that no free text moved", and section 14, "`golden.json` ...: the files do not change", against 2.7. Text for C1: "`golden.json` changes only in its nine performer cases, by the aim and the line of 2.7; every other byte of them, and the other cases, stay: that proves no other free text moved."
- Section 1: "the package gains no code": now three lines in `brief.go`.
- C1's list for `amend-rows.txt` lacks `part_aim`; without it `TestPartRows` is red.
- "2.7" stands twice; the new one is 2.8.

## What A6 must touch

| file | what |
|---|---|
| `factory/data/assignments.yaml` | the row `part_aim`, stage null; five free rows |
| `factory/tools/free/brief.go` | F1; in no owns of A6, N4 or C1 today |
| `factory/tools/rows/testdata/briefs/golden.json` | nine cases: PLAN 3, EXECUTE 3, CHECK_K 2, FINAL 1; each gets the slot `aim` from `part_aim` and a new `want`; not in owns |
| `factory/tools/rows/brief_test.go` | the comment that lists the edits to the golden texts; not in owns |
| `factory/tools/rows/testdata/briefs/amend-rows.txt` | `part_aim` |
| `factory/docs/free-request.md` | the docs line; already A6's by the page table |

Follow by themselves: `free/next_test.go`, `ask_test.go` (they build what they expect through `slots`), `onboard_test.go`, `flow_test.go` (its fixture rows do not name the slot), `feed.go` and `flow.go` (`onlyNamed`), `walk_check_test.go`.

## Seam and class notes

- **A list to look at.** `part_scope`: "The list is the least you look at, never a limit", and its shares. The aim says the same of requirements and leaves the order of looks alone: fit.
- **One narrow thing.** "in the scope they gave" and "limits come before this aim" hold it.
- **No checker.** Route `work`: only F3's line spoke of a verdict nobody gives.
- **An answer, the list, final again.** `part_answer`: "Finish what rests on it, then end"; `part_answer_list`: "do only what it changes", "work beyond this request: do not do it"; `part_final_again`: "If no row changed anything, look at nothing". All stand after the aim and leave no choice open; "every limit" settles the pull: fit.
- **A return.** There is no row `part_return`; the text is `gate_return`: "Repair only what is named below, then finish". Same answer: fit.
- **An old request resumed.** Each new brief is made from the rows of the package that runs, so its next brief carries the aim; one already written keeps its text. Neither needs the other.
- **The story's rows.** In 2.1 and 2.2 nothing is tested yet, so "was tested" read oddly; F2's condition is about what was asked and has no such trouble.

## Bytes a brief gains

The aim, a space, the line, two line ends; counted by script.

| row | row now | as in the commit | with the texts above |
|---|---|---|---|
| `free_plan` | 9,120 | 696 | 812 |
| `free_execute` | 5,311 | 729 | 836 |
| `free_check` | 2,497 | 663 | 834 |
| `free_final` | 11,662 | 704 | 837 |
| `free_onboard` | 2,721 | 134 | 816 |

The aim: 567 bytes, with F2 681. A checked request with two checkers: 3,455 as in the commit, 4,153 with these texts. A story's brief gains 114 more, ten hand-outs 1,140.

## Spot-checks

- F1: `RenderBrief` read; control `go test ./tools/rows -run 'TestRenderBriefRefusals|TestGoldenBriefs|TestPartRows'` in the branch's tree: all three PASS, the case "unused" (`unused slots [y]`) among them. That an onboarding fails is traced, not run.
- `brief.go` in no owns of A6, N4, C1: the three lists read; positive control: it stands in A2's.
- Nine golden cases: counted by script, `kind` = `performer`; none is `free_onboard`.

## Trail

Read: the commit; part C sections 1, 2, 9 to 15; part A line 116 and section 10; the first review; the five free rows whole, `part_scope`, `part_answer`, `part_answer_list`, `part_final_again`, `gate_return`, `part_need`'s use, `part_language`; D-161CWD; `brief.go` whole, `flow.go` 140-205, `rows/brief.go` 23-56, `brief_test.go` of `rows`; `free-stages.yaml`. `factory/RULES.md` by search. Not opened: the frame spec, `forge/FACTORY.md`. The branch's tree was not changed.
