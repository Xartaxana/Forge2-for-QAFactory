branch w/t-11616CWD at 02cc233a4 (fix diff from 1761a32f5): fit_with_fixes -- 7 small fixes before the merge, none blocks

## Findings

1. `craft/bug.md:15`. "a place in the code only when you met it; else `not established: <why>`": "else" hangs on the code place. A tester who knows the step but read no code writes `not established`, against W-966CWD. Use:
> the step that breaks (without it, or with another value there, the fault does not come), or `not established: <why>`; a place in the code only when you met it;
2. `data/assignments.yaml`, `story_report` step 3. The admin's export is missing, the requirement's check walked only the customer's: "all passed", so the gap is left out. A row the person answered, or nobody reached, has neither "its bug" nor "what was checked". Use:
> `Not built:` and `Beyond the story:` rows stand in a part of their own, each with its bug, what was checked or the person's answer, or a word that there is none of these; a `Not built:` is left out only when a passed check saw the very thing it calls missing.
3. Same file, `story_plan_check`, first question. The second reader is not told the two prefixes the report collects by: a difference only he finds is lost there. Use:
> or a difference between the change and the requirements that no row names (it gets a `Not built: ...` or `Beyond the story: ...` row)?
4. `craft/bug.md:37`. No move for a fault that cannot be tried again; the old `not tried: <why>` went. After "in how many tries." add:
> When it cannot be tried again (the stand or its data is gone, another try would do harm), write `not repeated: <why>`.
5. `tools/record/trace.go::evidence`. The `if` comparing a row's word with `rows[0]`'s is always true: `Outcomes` keeps only the deciding word. Use (TestChain, TestNoPassHidesAFail green):
```go
	for _, row := range rows { // all of the deciding word: Outcomes
		ran = ran || len(row.List("run")) > 0
		files = append(files, c.shownBy(row)...)
	}
```
6. `docs/story.md:31`. No page tells of the new question on built against asked. After "records the targets," add:
> what the change lacks or adds against the requirements, where it can be read,
7. `story_report` step 2: "through its cases and asserts" describes the old print. Use "through its cases and evidence".

## Verdict lines

Spec (Q1): fit -- earlier fixes 2-5, 7, 8 in
Silent choices (Q2): fit_with_fixes -- 2, 4
Seams (Q3): fit
Class (Q4): fit_with_fixes -- 3
Tests (Q5): fit -- five rows at the chain's door, no duplicate
DUPLICATION AND CONSISTENCY (Q6): none found: `trace.go` read
CODE QUALITY (Q7): fit_with_fixes -- 5
Hygiene (Q8): fit
Ratchets (Q9): not known: no CI run seen
Architecture (Q10): fit -- the commit names no AR id: add to the merge text
VARIETY: fit -- nothing blocks on an unknown
Judgment (Q11): fit
One road (Q12): fit
project differs: fit -- own review tool, bug form, mutation tool first
free agent: fit -- free briefs equal 594afcc11; `report.md` asks the list "in a testing request"
harness: fit -- texts, one print; no version control: diff or release note
otherwise: fit_with_fixes -- 2, 4; tried `unknown`
docs: fit_with_fixes -- 6

class completeness: outcomes, evidence (live, replaced, ended, other run, over three), tries (one, sometimes, impossible), differences (lacking, extra, unreadable, answered)
replacement texts: 1-7 re-read; not re-read: none

## Edges, printed in the scratch clone

- Pass by run with test, fail by hand: `by hand; cut.log`.
- Both pass or both fail: the test alone.
- `not run`, beside a pass or a linked test: `none`.
- Evidence replaced: the new file, once; all ended: `no result`, `none`.

Read only: the plan's stop shows a "beyond" requirement and `addedLine` counts it; `red-analysis` owes three reruns only to a suspected flaky test.

## Probe (scratch clone, control green)

- `ran &&` made always true: killed
- `"not run"` to `"no run"`: killed

## Trail

Read: the given files (RULES.md, FACTORY.md in part), diff, story briefs, named pages, `trace.go`.
Leftovers in `craft`, `data`, `docs` (tries, reproduce, cause, shown by): none; control: `bug.md:37` found.
`go test -count=1` record, rows, pages_check: ok. Not run: `tools/free`.
