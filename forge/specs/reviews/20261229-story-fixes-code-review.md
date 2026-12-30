# Code gate: the story fixes N1, N2, N4, N3 as one piece (t-11571CWD, 29.12.2026)

Tree read: `C:/QAFactory/forge2-wt/story-road`, diff 6345ee3c3..14ee1e56e. All runs were made in scratch copies.

## Verdict lines

- N1, the second reading: fit_with_fixes -- the states S1 to S6 hold when run; F5 is a shorter form.
- N2, the stops: fit_with_fixes -- a list whose entries were split or joined reads "the same" and is not shown (F1).
- N4, words while a step works: fit_with_fixes -- the hand-over holds at every state tried; one print names a worker who is not there (F2), one page is silent (F3).
- N3, the numbers: fit_with_fixes -- the count is right by the spec, its line hides that a join counts as added (F4).
- Seams: fit -- one request walked with words at each of six steps, two returns, a repeat and the count: nothing lost, nothing handed twice.
- Q1 fit to the spec: fit_with_fixes -- F1 breaks 4.2 ("reads differently is shown").
- Q2 silent points: fit -- cut repeat, lifted repeat and older rows go the safe way.
- Q3 other nodes' files: fit -- additive; N3 changed no line of N1's decisions.
- Q4 class: fit_with_fixes -- F1 covers every shown list: `then`, `planned_tests`, `instead_of`.
- Q5 tests: fit_with_fixes -- the limit of returns is killed by a probe; whose words count as "read" is guarded by no test (F6). Expected values come from the spec; no duplicate row found; the four nodes hold 433 code lines against 435 of tests (comments aside), the whole branch not counted.
- Q6 duplication: fit_with_fixes -- `record/story.go::reads` walks the shown fields a second time beside `Line` (F1); `back.go` hands a whole brief in two places (F5); `saidNow` asks `inFlight` where `state.go::stepOut` is the reader (F2). Else none found: grepped `inFlight`, `lastPage(`, `.Shown`, `story.Load(`.
- Q7 code quality: fit -- the longest function touched is `checkReturn`, 42 lines; no dead branch found.
- Q8 hygiene: fit -- LF in index and tree for the two files checked.
- Q9 ratchets: not answered -- no ratchet file is in the diff, but no CI ran (R1).
- Q10 architecture: fit -- `returns`, `rows`, `add_only` each have writer and reader; `instead_of` is only printed, as the spec says. VARIETY: no unknown value stops a step.
- Q11 judgment in code: fit -- code reads fields and counts, no wording.
- Q12 one road: fit -- a free request takes the same road for words; no language or project name.
- project differs / free agent / harness: fit -- all in the commits; sending to a subagent is never needed.
- otherwise: fit -- tried: `returns` absent (one return, no reading), `check_return` with no `rows` (report names all), `stage_start` with no `replies` (old words, no turn), night (the stop carried, "no number"), a ceiling at the reading, a defect with no file (skipped, left to the form of save.json).
- class completeness: walked: when words come (each step, ceiling, after go_on), whose question (stop, repeat, own), mode (live, night), age of the record, a value's shape (text, list, number).

## Findings

**F1. A split or joined list is not shown. Fix before merge. failure_class: capability.** `record/story.go::reads` compares `%q` of `fmt.Sprint(list)`, which puts blanks between entries. Input: a check with `then: ["sum is 5 tax is 1"]` and `planned_tests: ["a b"]`, agreed to; then revised to `["sum is 5", "tax is 1"]` and `["a", "b"]`. Wrong output: `stands` gives true, so no repeat, though the stop prints `then: sum is 5 | tax is 1` and there are now two expected results and two tests. Consent covers what they did not see. Mend: compare what is printed, with one walk for both; it is 4 lines shorter. In place of `reads` and `Line`:

```go
// reads is what a person reads in a row: its shown words as a stop prints them. The ids it names are left out, so another
// source for the same words is no change, but that it rests on an assumption is kept.
func (d Story) reads(id string) string {
	row, _ := d.row(id)
	out := d.shown(row, false)
	if row.Fields["assumption"] != nil {
		out = append(out, "assumption")
	}
	return strings.Join(out, "\n")
}

// Line is a row as a stop shows it: the id and the fields the schema marks shown, on one line.
func (d Story) Line(row Item) string {
	return flat(strings.Join(append([]string{row.ID}, d.shown(row, true)...), "; "))
}

// shown is a row's shown fields as printed, in the order of names; refs: with those that name other rows.
func (d Story) shown(row Item, refs bool) (parts []string) {
	if row.None != "" {
		parts = append(parts, "none: "+row.None)
	}
	fields := d.table.Sections[row.section].Fields
	for _, name := range slices.Sorted(maps.Keys(fields)) {
		f, v := fields[name], row.Fields[name]
		if !f.Shown || v == nil || !refs && strings.HasPrefix(f.Type, "ref") {
			continue
		}
		if list := row.List(name); list != nil {
			v = strings.Join(list, " | ")
		}
		parts = append(parts, fmt.Sprintf("%s: %v", name, v))
	}
	return parts
}
```

Test row: in TestAChangeIsShownByItsWords, a check whose one `then` entry becomes two is shown.

**F2. "Send the text to the subagent at work now" when nobody is at work. Fix before merge. failure_class: capability.** `free/ask.go::saidNow`. Input: a ceiling met before part 2, `resume --choice go_on`, then words before `next`. The last state is `resumed`, `inFlight` is true, so the print sends the agent to a worker who has ended. The words are not lost: the next brief ends with them. Mend: `if _, ok := stepOut(rs); !ok || state == "waiting" || stopsHere(state) {`; then the print is `the step that asked is passed: every brief from the next on carries these words`, which is true. TestStopLiftedByTheirWord ("and this") pins the present print at such a state (`waiting carried resumed`) and changes back to `every brief from the next on carries these words`.

**F3. The free request's page is silent. Fix before merge. failure_class: spec.** Commit 985637c57 names `story.md` and `START.md` in `docs:`, but a free request now gets the extra turn too (TestWordsWhileAStepWorks, last row). Add to `docs/free-request.md`, after the table that holds the row "A question a stage asked":

> When you add words to an ordinary question after its stage has passed, the stage at work gets them: at once where your harness can send a message to a working subagent, and otherwise before that stage is closed. A permission and the question about changed files take only the offered answers.

**F4. A join is counted as added and the line does not say so. Fix before merge. failure_class: spec.** `back.go::addedLine` follows `Current` alone. Input: REQ-1 and REQ-2, both agreed to, are ended and REQ-3 is added with `instead_of` both. By reading, not run: the brief says `1 of 1 (REQ-3)`, and the report tells the person of an added requirement where two became one. The spec names a split, not a join. No code is needed; the line `lines[0]` of `part_report_counts` becomes:

> %(n)s of %(total)s (%(ids)s), counted from the list of question %(question)s, the stop after %(stage)s; one that was only reworded is not among them, one that took the place of others (its `instead_of` names them) is: call it that, not new.

**F5. What of N1 and N2 could go. Not blocking the behaviour; take it with F1.** N1 is 196 lines of code and 20 of comment, N2 102 and 21. Little is surplus; the estimates were low. The shorter forms, compiled and run, take 11 lines from `back.go` and 4 from `story.go`:
- `withReturn` loads the record once, after its `st.Flow == ""` test, and passes `d` to `countSlots`; `againSlots` becomes two lines in its `case`.
- `handMend` and the `mended` case of `checkReturn` share one helper:

```go
// handWhole hands a step, or its checker k, that was handed its parts before: the whole brief at once.
func (r *runner) handWhole(st rows.FreeStage, k int) error {
	text, err := r.brief(st, k)
	if err != nil {
		return err
	}
	return r.hand(st, k, r.lastPage(st, k), text, false)
}
```

  with `return r.handWhole(st, len(st.Checkers))` and `return r.handWhole(r.table[back], 0)`.
- `sentLines`: drop `line` and `answered`; `answers += "; answered in " + row.ID + ": " + knowledge.OneLine(r.s, row.Text("text"))`, then `out = append(out, "- "+id+": "+knowledge.OneLine(r.s, sent)+cmp.Or(answers, "; no answer is recorded"))`.

What stays, and why: `heldBy`, `writeStop`, `showOn`, `carryStop` are one road for the first stop, the repeat, the cut and the lifted stop; `backProblem` is a split of a long switch; `mark` is needed for older records; the test in `countSlots` on the last return's ids equals "anything unread" at `returns: 2` but not at 3, and the number lives in data.

**F6. A probe survived: nobody guards who read a mend. Fix before merge. failure_class: capability.** `back.go::unread` counts only rows of the checking step. With that filter gone, TestCheckReturn stays green; then a tester's own answer that names the finding in `about` would pass as a reading, and the report would hide that nobody read the mend. No new row: in `back_test.go`, `mend` writes `rec{"text": "redone", "answers": ids, "about": ids}`. `unread` as it stands is green with it (run in the mended copy); the mutant was not run again, the cap was used.

**R1. A request, not a finding of the code.** Pull request 344 is a draft in conflict and shows no check, so no CI has run on this head; no builder's layer (staticcheck tail) came with the dispatch. Merge main in and read the run before the accept.

replacement texts: F1, F2 and F5 compiled, vetted and run; F3, F4 re-read in place, not rendered; not re-read: none. Inputs traced: a list split, the same words with another source, an assumption gained, a number (`checker`), a row with `none`; `said` at work, waiting, at a ceiling, after go_on.

## Seam and class notes

- A repeat carried at once, then words to it: they reach the next step's part 2, and later words the checker, the mend, the second reading, the second mend and the report, one turn each; `replies` grows by one each time.
- A repeat beside the step's own open question: printed once; words to it wait and go with the answer in one turn (`answer [2 3]`); a change after that is shown again as a new repeat.
- The second return: the mend's part, the reading's part and the report's part each stay in the extra turn made by words. A ceiling at the reading: `go_on` hands the reading, with the words said at the ceiling.
- The count is taken from the corrected list, question 2, not from the first look answered in words.

## Spot-checks

- "Words may reach a step twice, never not at all": held in 6 steps of one request.
- "A record of an older package keeps today's road": `replies` cut out of the rows: the old print, no extra turn, the report reached.
- Callers of `looks`, `returnOpen`, `openStop`, `asked`: read, none outside the four nodes' files but `changes.go` (`asked`).

## Probe

Run by `mutate_once.py --root` on a clean clone of the branch in scratch (the dispatch's tree is read-only); the runner's control was green each time. Three runs, the cap.

- `checkReturn`, `!left ||` dropped (a third reading): TestCheckReturn, `outcome: killed` ("still wrong after the first mend", "a reply to the open list").
- `unread`, the filter by step dropped: TestCheckReturn, `outcome: survived` (F6).
- `partition`, `!closed &&` dropped: `outcome: invalid`, since `closed` is then unused and nothing compiles. It says nothing of the test.

## Trail

Read: the c spec, the b spec, the earlier re-review and `factory/RULES.md` whole; `back.go`, `stop.go`, `ask.go`, `next.go` (to `said`), `run.go` whole; `flow.go`, `story_gate.go`, `record/story.go`, `trace.go`, `fields.go`, `state.go`, `free.go::closeList` in part; the test diff but for a few lines; the shared parts and `story_report`, `critic` of `assignments.yaml`. Not opened: `dashboard`, part A's craft texts.

Scratch: `scratchpad/t-11571CWD-1`, `factory/` (with the mends), `base_tools` (as is), `clone`.

```
unchanged, named tests of the four nodes:  ok factory/tools/free 49.471s
F1 as is: shown [CHK-1] stands true     mended: stands false
F2 as is: state resumed "Send the text below"     mended: "the step that asked is passed"
mended: ok factory/tools/record 13.653s
mended, free, the wide narrow set: FAIL TestStopLiftedByTheirWord alone (F2), 157.853s
after the test changes of F2 and F6, TestCheckReturn, TestStopLiftedByTheirWord, TestAChange...: ok 16.593s
night: "no number: the person agreed to no list in this request and was shown none corrected"
```
