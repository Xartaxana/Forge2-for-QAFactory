branch w/t-11616CWD at 1761a32f5: fit_with_fixes -- 8 small fixes before the merge, none blocks

node L-740CWD (6f6043c9d): fit_with_fixes -- 1, 2, 5, 6
node L-741CWD (1761a32f5): fit_with_fixes -- 3, 4, 7, 8

## Findings (each: fix before merge, not blocking)

1. `data/assignments.yaml:17`, `free_execute`. The new sentence parts "names at least one file" from "Where you kept none": "none" now reads as no source, and a row with no file loses its order. A behaviour no source asks for has no honest `result`. Use: "Each row of `done` names at least one file that shows its result. Where you kept none, look at the result once and save what you see under `%(task)s/evidence/`; copy there a file kept outside the project. Where you tested a product, each expected behaviour you checked, passed ones too, has a row of its own, and its `result` names the source that asks for it, or says that none does."
2. `data/assignments.yaml:419`, `story_report` step 2. Probe: evidence deleted or emptied later still prints `passed | ... | shown by: old.png`. The page leaves such a pass off and names it; the brief calls that print the list. End: "...the report names it and does not copy it; a pass there whose file is missing or empty is named in the report as not proven."
3. Same brief, `questions_open`: "`person` with no result" is never true: the gate (`askResults`) wants a row, the tester's brief orders `not run`. Use: "Checks marked `person` and still `not run` are one entry together."
4. `craft/automate.md:13`: a subjective check is "unverifiable" here, "handed to a person" in the ladder and Examples, and the planner now picks by it. Use: "Without that it is walked by hand (a one-off, or it depends on a non-deterministic third party), handed to a person (subjective) or unverifiable (nothing to observe)."
5. `tools/record/trace.go`, `shownBy`. Probe: a pass on RUN-3 with evidence of RUN-1 prints only RUN-1's file. The spec allows it. In the loop:
```go
		run := c.d.ids(row.List("run"))
		own := run == "" // something shown comes from the result's own run, or from no run
		for _, evidence := range c.d.standing(row.List("evidence")) {
			mine = append(mine, evidence.List("files")...)
			from := evidence.List("run")
			own = own || len(from) == 0 || c.d.names(from, run)
		}
		if !own {
			mine = append(mine, c.d.words(row.List("run"), "output")...)
		}
```
Run on: other run (now `old.png, full.log`); same run, look alone, run alone, look beside a run (as before); TestChain green.
6. `craft/bug.md:37`: "by hand or by its test" lets 0 of 3 by hand and 5 of 5 by the test become `5 of 8`; title and severity rest on that difference. Use: "by hand and by its test apart".
7. `person` also means quicker, or on another stand (planner's brief); three places say less. `craft/report.md:38`: "a check left to a person (what to look at, what counts as right)". `docs/story.md:31`: "you for what only you can judge, judge quicker or can see on your stand". `craft/check-selection.md:124`: "whether it is automated, walked by hand or left to a person".
8. `data/assignments.yaml:506`, `part_answer_list`: no move for a person's own result. After "with the answer as the reason;" add: "what they looked at themselves gets its result, with the answer's file as its evidence;". Probe: the record takes it.

Could go: ", each passed result too," in `craft/report.md:66`; "each claim" covers it.

## Verdict lines

Spec (Q1): fit -- texts in place
Silent choices (Q2): fit
Seams (Q3): fit -- additive
Class (Q4): fit_with_fixes -- 7
Tests (Q5): fit -- rows at the chain's door, no duplicate; the red-before is an assertion, the kills below cover its unreached rows
DUPLICATION AND CONSISTENCY (Q6): fit -- `standing`, `words`, `once` reused; `similar:` holds
CODE QUALITY (Q7): none found: both functions read
Hygiene (Q8): fit
Ratchets (Q9): none raised in `factory/`; no CI run: the branch has no PR
Architecture (Q10): fit_with_fixes -- `mode_why` has writer and readers; 1761a32f5 names no invariants: name them in the merge text
VARIETY: fit -- nothing blocks on an unknown
Judgment (Q11): fit -- roles judge, code prints
One road (Q12): fit -- no language, project or runner named
project differs: fit -- its forms and rules win
free agent: fit_with_fixes -- 1
harness: fit -- texts, a data row, a print; no picture tool: "say so"
otherwise: fit -- a fourth `mode` word is kept and asked for a link or why; no cause: `not established`; no tries: `not tried`; no critic's row: `not known`
docs: fit_with_fixes -- 7

class completeness: evidence (missing, empty, deleted, other run), tries (none, one, two ways), who checks (auto, manual, person, unknown word, no result)
replacement texts: 1-8 re-read; not re-read: none

## Spot-checks

- Person check with no row: chain `no result`, the gate asks.
- Old record: `mode_why` is in no `needs`; nothing refused.
- Bug tried once: `1 of 1`.
- Missing or empty file at add: refused, both tried.

## Probe (scratch clone; control green)

- `!tested &&` dropped: invalid (no compile); as `(!tested || true) &&`: killed
- `len(mine) == 0` to `!= 0`: killed

## Trail

Read: specs, both reports, RULES.md (5 headings), FACTORY.md (by search), the diff, seven briefs, three pages, `trace.go`, `fields.go`, `story_gate.go`.
`go test -count=1`: rows, pages_check, record, host_adapter ok.
Not looked at: `tools/free` tests on 1761a32f5 (the builder's ran on 6f6043c9d).
Request: a draft PR, so that CI reads the branch.
