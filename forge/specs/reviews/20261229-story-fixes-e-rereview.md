# Re-review: the fix round of the story fixes, part E (t-11581CWD, 29.12.2026)

**Verdict: fit_with_fixes.** All 16 points of the spec are in. Four new findings, none a blocker: one door a refusal names does not open (G1), two gaps in the texts on joining tests (G2, G3), one cut (G4).

Tree: `C:/QAFactory/forge2-wt/t-11578CWD` at 30111eee7, base 67c2509d8, clean before and after. Runs were made in clones of my own.

## Verdict lines

- code, E1 to E8: fit_with_fixes -- G1, G4
- texts, E9 to E16: fit_with_fixes -- G2, G3
- Q1 fit to the spec: fit -- each point stands; the replacements of the texts verdict and F3, F4 of the code verdict were searched as exact strings: all found, and the four old phrases looked for are gone
- Q2 silent points: fit -- a file holding a tracker's key and a `BUG-n` refuses, the loud side; G1 gives it a text
- Q3 other nodes' files: fit -- local changes
- Q4 class: fit_with_fixes -- G2 (value beside role), G3 (whose account)
- Q5 tests: fit -- three probes killed; expected values come from the spec; no duplicate row. Lines without blanks and comments: this round 143 of tests to 118 of code, the whole branch over main 2589 to 3080
- Q6 duplication: fit_with_fixes -- `free/back.go::reading` tells a live row by itself, beside `record/story.go::live` (G4)
- Q7 code quality: fit_with_fixes -- one condition that cannot be false (G4); no function over 60 lines or 3 levels among those changed
- Q8 hygiene: fit -- LF in the three files checked; no Cyrillic in an added line
- Q9 ratchets: not answered -- no CI run on this head (R1)
- Q10 architecture: fit -- `ended` has its writer (`checkReturn`) and reader (`since`) in one commit. VARIETY: an absent or misshapen `ended` prints no line and stops nothing
- Q11 judgment in code: fit -- code reads ids and fields
- Q12 one road: fit -- no language, runner or project name; the `BUG` prefix comes from the schema
- project differs / free agent / harness: fit -- in the commit; the role rule reaches a free request by the same pages
- otherwise: fit_with_fixes -- tried: a defect with no id, a number as id, a lower-case id, a tracker project called BUG, two bugs in two files (G1), a role with no account, an account not made for the test (G3)
- docs: fit -- the added sentences of `docs/story.md` and `docs/free-request.md` agree with the code
- class completeness: walked: state of a row (live, revised, ended, ended before the border), age of the record (no `rows`, no `ended`, fewer rows than the mark), files of bugs (one, several), form of an id, role, value, state, account

## 1. The earlier fixes

| fix | state |
|---|---|
| code F1 (E1) | fixed: `record/story.go::shown`, one walk for `reads` and `Line` |
| code F2 (E2) | fixed: `ask.go::saidNow` asks `stepOut`; the test has its old text back |
| code F3 (E16) | fixed: `docs/free-request.md` |
| code F4 (E8) | fixed: `part_report_counts` |
| code F5 (E7) | fixed: one load, `handWhole`, `sentLines` |
| code F6 (E4) | fixed: `mend` writes `about`, and `unread` reads live rows of a closed reading |
| texts F1 (E9) | fixed word for word; its new words opened G2 |
| texts F2, F3, F5 (E10) | fixed word for word; F2 is closed only for an account made for the test (G3) |
| texts F4, F6 (E11) | fixed |
| texts F7 to F11 (E12) | fixed, all five |
| other vendor, bugs by id (E6) | fixed for bugs of one file; G1 |
| other vendor, the chain after a late bug (E14) | fixed: `story_report`, steps 1 and 6 |
| other vendor, a withdrawn closing (E3) | fixed |
| other vendor, a finding only mentioned (E4) | fixed as marked: a cut reading leaves all unread |
| other vendor, two answers that disagree (E14) | fixed: step 3 |
| other vendor, a check the repair took away (E5) | fixed: `ended` in the row, the brief and its point 3 |
| other vendor, tests seen red (E13, E14) | fixed: point 6 and "last closing row" |
| other vendor, a worker cut off; words before the first question (E15) | fixed: `START.md`; `status` does name the brief |
| other vendor, `option:` said in words (E2) | fixed: `late` |
| other vendor, a place that fails stops the rest (E9) | fixed |
| other vendor, the count of runs (E12) | fixed: `planned_tests` |

## 2. The role rule, applied

- **Guest, member, admin; the same steps.** One test, three rows, on every page: `check-selection` (one check, a row a role), `automate`, `test-code`, `test-design` ("rows of one test"). The control of the guest's row and a row known red have one answer. A leak is missed in one common case: G3.
- **A role with no account.** One answer: the row stays, its result is "not run" with what would give it. The admin's account is asked of the project or the person (`test-data`). In the suite the row fails at setup and names the variable (`test-code`, on credentials); the two do not clash, since one speaks of the code and one of the result.
- **One place, several faults.** "Sold out" and "the cart holds the full stock" are two tests: right. An empty name and one too long, each with a message of its own, get two answers: G2.

## 3. Findings

**G1. The refusal names a door that does not open. Fix before merge. failure_class: spec.** `free/story_gate.go::listed` (lines 305 to 321). The refusal says "or name it in the id of the defect that says it too", but a defect of another file is skipped before its `id` is read. One bug with its own file is what the tester's brief asks, so this is the usual case. Input: BUG-1 in `a.md`, BUG-2 in `b.md`, one defect `{"id": "BUG-1, BUG-2", "file": "a.md"}`. Output: `BUG-2 (b.md) is not in defects: ... or name it in the id of the defect that says it too`. The author did just that and is refused again. Mend, the comment and the function:

```go
// listed: some defect names the bug in `id`, whatever its file, for an id may name two; or one of the bug's file says it, and
// none of that file names a row of bugs. A tracker's key names none.
func (in askIn) listed(defects []any, bug story.Item) bool {
	root := in.r.s.Project
	at, _, _ := paths.Place(root, bug.Text("file"))
	found, byID := false, false
	for _, defect := range defects {
		ids := in.bugsNamed(str(obj(defect)["id"]))
		if slices.Contains(ids, bug.ID) {
			return true
		}
		if p, _, ok := paths.Place(root, str(obj(defect)["file"])); ok && paths.Same(p, at) {
			found, byID = true, byID || len(ids) > 0
		}
	}
	return found && !byID
}
```

Test row, in TestStoryAsks after the last `six_results`:

```go
		// two bugs, each with a file of its own, are joined by the id of one defect too
		{"six_results", "story_report", 0, func(t *testing.T, r *runner) {
			write(t, r.s, "other.log", "all")
			for _, file := range []string{"full.log", "other.log"} {
				tell(t, r, teller, draft("bugs", rec{"title": "t", "file": file, "rests_on": "REQ-1", "severity": "low", "proof": "CHK-1"}))
			}
			delivery(t, r, nil)
			defects(t, r, "BUG-1")
		}, []string{"BUG-2 (other.log) is not in defects"}, func(t *testing.T, r *runner) { defects(t, r, "BUG-1, BUG-2") }},
```

The brief never says that an id may name two, and it allows the key alone, which is refused when another defect of that file bears a `BUG-n` (run: `AB-7` beside `BUG-2`). In `story_report`, step 5 (`assignments.yaml`), `<BUG-n or the tracker's key>` becomes:

> `<BUG-n or the tracker's key, both where several bugs share one file; a defect that says two bugs of the record names both: BUG-1, BUG-2>`

**G2. A wrong value: one test or two? Fix before merge. failure_class: spec.** `craft/automate.md`, "Lists are not multiplied" (line 22). The old exception held value, role and state; the new text gives back the role alone. Input: a name field, empty ("required") and 41 characters ("too long"). By "those with different ones are different tests, also at one place" that is two tests; by the values bullet and the example of `test-code` it is one, and the critic's line on the same page calls the second a finding. In place of "The same steps taken by several roles are one test whatever each role gets, as the `test-code` page says.":

> A wrong value entered is a value and not a fault of this kind: the same steps with several values, or taken by several roles, are one test whatever each is to get, as the `test-code` page says.

**G3. With an account not made for the test a leak passes in silence. Fix before merge. failure_class: spec.** `craft/test-code.md`, role bullet (line 42), its last sentence. `test-data` takes the project's own account first, so the member's account is often not the test's. Input: the product shows the member's records and some with no owner. The first record is there, the other account's is not, and "nothing else is in the list" is asked only of an account made for the test: green, and nobody is told. In place of the last sentence, from "Where the member's account was made":

> Where the member's account was made for this test, its row also asserts that nothing else is in the list; where it was not, that every record shown is the member's own, by the owner the product or a second route names, and where nothing names an owner, the result says that only the other account's one record was looked for. No row asserts a list or a count that others on the stand change.

**G4. What can go. Take it with G1.** The 121 lines are those of f3eade4cd; 30111eee7 adds 13. Of the 134, 16 are comment, and `shown`, `handWhole`, `unseen` and the mend's slots are mostly old lines moved; 74 went, so the growth is 60. The estimate left out the comments, the moved lines and the reading of an id. With G1 and the forms below it is 48, all in `record/story.go` and `free/back.go`:

- `reading` finds live rows by itself. One reader in `record`, used by `Since` too.
- `endedSince`: `d.next[row.ID] == ""` is always true there: `own` lets nobody end a replaced row or replace an ended one, and `cascade` walks live rows.
- nil against empty is told twice, in `since` and in `endedSince`; `strs` tells it already.

```go
// LiveFrom is Live at place n and after; rows are only appended, so a count taken earlier is a true border, where a time is
// not: rows hold none.
func (d Story) LiveFrom(section string, n int) []Item {
	return slices.DeleteFunc(d.Live(section), func(row Item) bool { return d.at[row.ID] < n })
}

// Since is a line per section of the live rows from place n on. Under it, when the ids of the rows ended at that border were
// kept, those ended meanwhile.
func (d Story) Since(n int, ended []string, kept bool) (out []string) {
	for _, name := range slices.Sorted(maps.Keys(d.table.Sections)) {
		var ids []string
		for _, row := range d.LiveFrom(name, n) {
			if row.Replaces != "" {
				row.ID += " (for " + row.Replaces + ")"
			}
			ids = append(ids, row.ID)
		}
		if ids != nil {
			out = append(out, name+": "+strings.Join(ids, ", "))
		}
		if gone := d.endedSince(name, ended); kept && gone != nil {
			out = append(out, name+", ended: "+strings.Join(gone, ", "))
		}
	}
	return out
}

// endedSince is each row of a section that is ended and not in `ended`, with why.
func (d Story) endedSince(section string, ended []string) (out []string) {
	for _, row := range d.Rows {
		if row.section == section && row.Ended != "" && !slices.Contains(ended, row.ID) {
			out = append(out, row.ID+" ("+flat(row.Ended)+")")
		}
	}
	return out
}
```

```go
// since is what the record took, and ended, after the return of row.
func since(d story.Story, row Row) string {
	ended, kept := strs(row["ended"]) // an older package kept none
	return strings.Join(d.Since(mark(row, d), ended, kept), "\n")
}

// reading is the live rows a checking step wrote from place n on: a row revised or ended says nothing any more.
func reading(d story.Story, step string, n int) []story.Item {
	return slices.DeleteFunc(d.LiveFrom("findings", n), func(row story.Item) bool { return row.Step != step })
}
```

In TestSeenAndSince the call becomes `Since(border, now.ended, now.ended != nil)`. Nothing else to cut: `closes` serves two gates, `bugsNamed` needs its prefix (a tracker's `TST-1` would else name a test), and `unseen` is the split the check on complexity asked for.

**R1. A request.** The last CI run of pull request 344 is on 67c2509d8, before this round, and red (`go-cover`; `quick-c` by go-cognitive on `stopShown`). Push the round and read its run before the accept. No staticcheck tail came with the dispatch.

replacement texts: G1, G2, G3, G4 re-read in place; not re-read: none. All were put into a clone together and run green. Inputs traced for `listed`: one file and two, one id naming both, a key alone, a key beside a `BUG-n`, no id, a revised bug, a wrong file; for `since`: `ended` absent, null, empty, a text, a mark past the end; for G2: empty and too long, sold out and full stock, three roles; for G3: a made account, a given one, a list that names no owner.

## Seam notes

- A closing row of the first reading that the critic revises in the second one closes the second: run, seen. The brief asks for a new row, so it matters only when the critic is cut right after such a revise. No change asked.
- A tracker project called BUG may share a key with a row (`BUG-2`): the gate may then refuse once, and an id that names both passes.
- In the reading's brief a row both added and ended by the repair stands among the ended: true, and harmless.

## Spot-checks

- `story_report` may end no bug of the tester (`add_only`), so a join by id is its only way to say two bugs are one: that is why G1 matters.
- "An older record keeps its road": with no `rows` and no `ended`, `since` gives nothing; the test row that cuts `ended` out is green.
- Callers of `Since` in `record`: `back.go::since` alone (grep `Since(` over `factory/tools`; the control finds the tests and `changes.Since`).

## Probe

`mutate_once.py --root` on a clean clone of 30111eee7, three runs, the cap; status empty after.

- `back.go::reading`, `row.Ended == ""` dropped: TestCheckReturn, `outcome: killed`
- `story_gate.go::listed`, `!byID` dropped: TestStoryAsks, `outcome: killed` (`want "BUG-2 (full.log) is not in defects"`)
- `ask.go::late`, `q.Stop &&` dropped: TestWordsWhileAStepWorks, `outcome: killed`

## Trail

Read whole: the spec, the three verdicts, `RULES.md`, the fix diff (rows of `assignments.yaml` by sentence), `automate`, `test-code`, `test-data`, `back.go`, `record/story.go`, `record/edit.go`; `check-selection` from line 20; the briefs of the critic, the report and the second tester. In part: `story_gate.go`, `ask.go`, `state.go`, the briefs of the plan and the tester, the tests. Search: `role|parametri|same steps|same action|cells of` over `craft/`. Not opened: `dashboard`, but for a grep of `defects`.

Scratch: `scratchpad/t-11581CWD-1`: `clone` (all mends in place, `mended.diff` beside it), `clean` (as reviewed).

```
as reviewed: TestCheckReturn, TestStoryAsks, TestStopLiftedByTheirWord, TestWordsWhileAStepWorks, TestAChangeIsShownByItsWords: ok free 37.306s
as reviewed: TestSeenAndSince, TestWritersAndLine, TestReportOnlyAdds: ok record 1.345s
G1 as reviewed: "BUG-2 (b.md) is not in defects: ..."      mended: []
G4 alone with G1: the five tests above and TestStoryStep: ok free 82.838s
all mends: ok rows 4.430s, ok pages_check 4.970s, ok record 9.545s
all mends: TestStoryAsks, TestStoryStep, TestCheckReturn, TestShippedStoryWalk, TestFactoryPartInEveryBrief: ok free 38.124s
```
