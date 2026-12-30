# The story after the fifth pass, part B: the code of points 3, 4 and 7 (t-11552CWD)

Card L-698CWD. Plan: `forge/specs/20261229-story-after-pass-5-plan.md` v2. Base: branch `w/story-road`, head 9d1f75236; every present behaviour below is read from there. The designer has no shell: nothing was run, the code blocks were not compiled, and a count marked `estimate` has its command in section 10.

manifest line: `designer: forge/specs/20261229-story-fixes-b-code-spec.md`

## 1. Success, frame, variety

Built when: what the tester mended is read once by the critic; at most one more mend follows; what nobody read is named to the report by code; a corrected list shows only what a person would read differently; a bug of `save.json` with no row comes back before the report goes out; the number of added requirements is printed with its list. A story where nothing is sent back is handed the same steps as today.

Owner served, by check: "read again" and "what stands" -- judgment (the critic); the limit of returns, the closing row, bugs against `save.json`, add-only -- data (code), class xref/presence; the stop -- intent (the person).

Invariants touched and how kept:
- RULES Refusals and doors: every line a gate gives back names a command its reader has (`factory record add`), and the schema is changed in the same node so that the door opens.
- RULES Every choice has an otherwise: section 8.
- RULES Closed variety lives in data: the number of returns is the key `returns` of the stage row; who only adds is the key `add_only` of the section.
- RULES Continuity: the new field `rows` of the `check_return` row has its writer and readers in one node.
- RULES One artifact, one writer: `stages.jsonl` through `appendRow` alone; the record through `story.Add` alone.
- RULES A gate does not decide on an unknown: a `check_return` row with no mark (an older package) is not guessed at, the report names it.
- Frame spine 1 and 4 (one leader, a gate at the exit): unchanged. The frame's "two returns" (spine 4) becomes true.
- `docs/story.md` says today "never a second": changed in N1 with the code.

variety: none -- no path, format, language, tool or level of a project is read by the new code; places compared are those the project's own rows name, through `paths.Place` and `paths.Same`.

project differs: N1 `n/a -- package-internal` (rows of the request's own folder). N2: evidence kept in the project's own place is known by the row that names it; a place no row names is asked about, as today. N3: bugs kept all in one file are counted, not only looked up; bugs kept in a tracker have a copy in the project (the schema's rule today), so `defects` names that copy; another form of `save.json` is the present gate's matter.
free agent: N1 no worse: a free agent's mend is read by nobody; the price is one reading, about a quarter of a free run, and one more mend with it about 1.4 to 1.8 free runs (the plan review's estimate, not verified). N2 no worse: fewer stops. N3 no worse: one number and one comparison it does not make. Outside a flow the three nodes change nothing: no free row holds `back`, `stop` or a record.
harness: works where no package file names the harness: a brief file is handed on by the chat's agent; with no subagent the agent reads it itself, and `part_done_led` already says that the check was then not independent.

## 2. Contradictions met in the brief

1. "The free request's checkers and its one return use back.go." They do not. `rows/free_stages.go::flowRowProblem` refuses `back` on a row with no flow, so `run.go::returnDue` never calls `checkReturn` there. The free request's one return is the gate's (`run.go::giveBack`), shared by both roads and not changed here. The free checkers' findings go to `free_final`, which mends them itself. See fork F1.
2. "A row changed by the person's answer is shown and waited for as today" and "a row whose text is unchanged is not shown again" meet where their answer only confirms a row: the row gets the answer as its source and keeps its words. By the second rule it is not shown. This draft follows the second; the stop's last line says so to the person.

## 3. Point 3: check, mend, reading again, at most one more mend

### 3.1 States and moves

`n` is the number of `check_return` rows, `max` is `returns` of the row (absent: 1). "Last gate" is the last `gate` row.

| # | state in `stages.jsonl` | what happens | who lifts it |
|---|---|---|---|
| S1 | last gate is the last checker's, no finding to send | the report is handed | `next` |
| S2 | last gate is the last checker's, findings not sent before | a `check_return` row with `findings`, `problems`, `rows`; the tester's step is handed | the tester, then `next` |
| S3 | `check_return` after the last `stage_start` (cut, ceiling) | the tester's step is handed again, no new row | `next`; at a ceiling the person's `go_on` or `stop` |
| S4 | the mend in flight | its gate, with its own one return; then S5 or S6 | the tester |
| S5 | last gate is the mend's, `n < max`, the row has `rows` | the last checker of the row is handed for a second reading | the critic, then S1 or S2 |
| S6 | last gate is the mend's, `n >= max`, or the row has no `rows` | the report is handed; its brief names what nobody read | the report's author |
| S7 | the reading in flight asked the person | `waiting`; then the answer turn of the same checker, whose brief holds the reading's part again | the person: words or `without` |
| S8 | the reading ended with no closing row of its own (cut) | the gate gives it back once, then a debt; then S1 or S2 | the critic |
| S9 | an answer came after the report (`reopened`) | the tester, then the report; no reading, no return | `next` |

A third return cannot start: S5 asks `n < max`, and only a reading leads to S2.

### 3.2 Functions

**`rows/free_stages.go`**. `FlowKeys` gets `Returns int` with `json:"returns"`: "how often the findings go back (0: once); while one is left, the last checker reads the mend". `none()` adds `&& k.Returns == 0`. In `flowRowProblem`, after the `back` case: `case row.Returns < 0 || row.Returns > 0 && row.Back == "": return "returns is a number from 1 beside back"`. Its refusal for a row with no flow names `returns` too. Callers: `freeData` alone. Data: in `free-stages.yaml` the row `story_check` gets `"returns":2` after `"back":"story_test"`.

**`free/back.go::checkReturn`**. Now: sends all send-backs once and never again. New: the table above. Caller: `run.go::returnDue` (unchanged); `run.go::afterGate` stays as it is, since after a mend's gate it already leads to the row after the check, where this function decides. Whole:

```go
func (r *runner) checkReturn(i int, rs []Row) error {
	st, c, left := r.table[i-1], lastKind(rs, "check_return"), len(kindRows(rs, "check_return")) < max(1, r.table[i-1].Returns)
	switch {
	case r.reopened(rs): // answers after the report: its author looks at them himself
		return nil
	case c > lastKind(rs, "stage_start"): // written and never handed: a cut, a ceiling
		return r.handMend(rs[c])
	case mended(rs):
		if !left || rs[c]["rows"] == nil { // no mark: an older package wrote it, and what came after it cannot be told
			return nil
		}
		k := len(st.Checkers)
		text, err := r.brief(st, k)
		if err != nil {
			return err
		}
		return r.hand(st, k, r.lastPage(st, k), text, false)
	}
	d, err := story.Load(r.s, r.rec.ID)
	if err != nil {
		return fmt.Errorf("free: %w", err)
	}
	var was, ids, said []string
	for _, row := range kindRows(rs, "check_return") {
		sent, _ := strs(row["findings"])
		was = append(was, sent...)
	}
	for _, f := range d.SendBacks() {
		if !slices.Contains(was, f.ID) {
			ids, said = append(ids, f.ID), append(said, f.Text("send_back"))
		}
	}
	if ids == nil || !left {
		return nil
	}
	row := Row{"kind": "check_return", "stage": st.Back, "from": st.ID, "findings": ids, "rows": len(d.Rows)}
	if err = r.keepReturn(row, st.ID, 0, said); err != nil {
		return err
	}
	return r.handMend(row)
}
```

`handMend(row)` is the present tail: `r.at(str(row["stage"]))`, `r.brief(st, 0)`, `r.hand(st, 0, r.lastPage(st, 0), text, false)`.
`mended(rs) bool`: `c, g` the last `check_return` and `gate`; `c >= 0 && g > c && rs[g]["stage"] == rs[c]["stage"]`.
`mark(row Row, d story.Story) int`: `num(row, "rows")` when the key is there, else `len(d.Rows)`; also never more than `len(d.Rows)` (a record restored from an older copy).

The hand-out of the reading needs nothing in `next.go`: `door` gives a fresh subagent, since the last `stage_start` is another step's; `replyNote` asks for no reply to a last part; `core` names the pages' files.

**`free/back.go::withReturn(rs, st, text)`**, a new parameter. A row with no flow returns the text first; the record is loaded only after that (a free request has none). Now: adds `part_check_return` while the return is open. New: one of three parts, else the text as it is. Caller: `run.go::withList`, which has `st`.
- `returnOpen(rs)` -> `part_check_return`, slots `findings`, `reader`, `task`, `task_id`. `reader` is line 0 of the row while a return is left after this one and the `check_return` row has `rows` (an older package's has none, and no reading follows it), else line 1 (`linesRow(r.items, "part_check_return", 2)`).
- `mended(rs)` and `st.ID` is the row's `from` -> `part_check_again`, slots `findings` (`sentLines` of the row's ids), `rows` (`strings.Join(d.Since(mark(row, d)), "\n")`), `task`, `task_id`. It holds in the first brief, the answer turn and the gate's return of the reading alike, since its own gate is not written yet.
- `st.Flow != ""` and `st` is the last row of `r.table` -> `part_report_counts`, slots `unread` and `rows` (3.3), `added` (5.3, comes with N3), no other: `rows/brief.go::RenderBrief` refuses a slot the text does not name, as it refuses one nobody fills.

**`free/back.go::sentLines(d, ids) string`**, new. A line an id: `- FND-4: <its send_back>; answered in FND-9: <text>`, one `; answered in` for each live `findings` row whose `answers` leads (by `d.Current`) to the row that stands at the id; with none `; no answer is recorded`. Texts through `knowledge.OneLine`.

**`free/back.go::unread(d, rs) []string`**, new: the sent ids no reading speaks of. For each `check_return` row: `read` is every row (by `d.Current`) that `about` names in a row of `d.Rows[mark(row, d):]` whose `Step` is the row's `from`; an id whose current row is not in `read` is unread. After the last mend no such row exists, so all its findings are named; a finding the critic passed over is named too.

**`record/story.go::Since(n int) []string`**, new: a line a section, in the order of names, of the live rows at place `n` and after: `results: RES-12 (for RES-4), RES-13`, `(for X)` from `Replaces`. Why a place and not a time: rows are only appended (`Story.add`; `Stale` marks in place), so the count at the return is a true border.

**`free/story_gate.go::askClosed`**. Now: any live closing row of this step and checker passes, so a second reading cut half way would pass on the first one's row. New: only rows from the mark on are looked at. `askIn` gets `mark int`; `storyAsks` fills it: `rs, err := readRows(r.s, r.rec)`, then for the last `check_return` row whose `from` is `st.ID`: `mark(row, d)`; none: 0. The test: `slices.ContainsFunc(in.d.Rows[in.mark:], func(row) bool { return row.Ended == "" && row.Step == in.st.ID && row.Checker == in.k && row.Text("closes") != "" })`. A row that was replaced has its successor in the same tail. Callers: `storyAsks` for the gate and `StoryOpen` (`load --open`), so the critic sees it before he ends. A record with no rows file gives no rows and mark 0.

### 3.3 What the report is given

`unread` = `sentLines(d, unread(d, rs))`. `rows` = `d.Since(mark(last))` when `unread` holds an id of the last `check_return` row, else empty. No `check_return` row: both empty. The report's author puts it into words; code never reads the report.

### 3.4 Texts, word for word (`assignments.yaml`)

**critic**, two sentences. Replace `there is one return, and taste is not worth it.` by `a return costs a whole turn of the tester, and taste is not worth one.` Replace `though nothing of yours rests on it: the tester has one return left, and it takes findings and answers together.` by `though nothing of yours rests on it: the report is written once, after their answers.` The next sentence ("When the reply comes, write what it changes as findings with `send_back` ...") stays.

**part_check_return**: replace `Nobody reads your repair after you, so repair with care:` by `%(reader)s`. Add:

```json
"lines": [
  "The critic reads your repair once, by the rows you write and the evidence they name, and may send something back one last time. What came back now:",
  "Nobody reads this repair after you, and the report will say so. Repair with care what came back:"
]
```

**part_check_again**, new, `stage` null, after `part_check_return`:

> ## Your second reading
>
> The story was read once by its critic, and findings went back to the tester, who has answered them. This reading is of the repair alone: the five questions above were answered by the first reading, do not go through them again. You read evidence and files; you do not test the product, and the second tester does not look again, so a finding of the second tester is judged by the new evidence.
>
> What was sent back, with the answer to each:
> %(findings)s
>
> The rows written since then, by section; `A (for B)` says that A stands in place of B; a row that was only ended is not here:
> %(rows)s
>
> 1. Load these rows and those they name (`factory record load --task %(task_id)s --id <ids>`), then `--trace`, whose lines `was failed` show each fail that went. Open the files and the evidence.
> 2. Each finding sent back: was done what it asked for, and does the evidence show it? Where the answer is that nothing was done: does the reason hold?
> 3. The repair itself: does a check or a test ask for less than before, does a changed test still fail when the product breaks (question 3 above, on changed tests alone), is a result corrected or ended with a reason that holds?
> 4. Write one `findings` row for each finding sent back: `about` its id, and `text` that says closed and what shows it, or what is still wrong. Give it `send_back` when it is still wrong, and write one more row with `send_back` for what the repair broke. Write new rows; do not revise one that was sent back. The tester gets these once more, and after that nobody reads: send back what would change a result, a bug or the verdict. What you cannot decide is said without `send_back`; the report names it as open.
> 5. Take the live `findings` rows that begin `Open question:`, were not put to the person yet and could change a result, a bug or the verdict: ask them now as one question, as said above. This is the last time before the report.
> 6. Close with one new row whose `closes` says what you opened and what you did not; the closing row of the first reading does not count. Files of yours stand under `%(task)s/checks/`.

**part_report_counts**, new, `stage` null (the third part comes with N3):

> ## What the record itself counts
>
> Sent back by the check and read by nobody after it was repaired (nothing stands here when there is none):
> %(unread)s
>
> The rows of that last repair, by section:
> %(rows)s

**story_report**, step 3: replace `When work was repaired after the check, say in one line that nobody but its maker has seen the repair.` by `What the end of this brief lists as read by nobody stands in the report, in the project's words: what was to be put right, what the tester says was done, and that nobody else has looked at it; one with no answer is open.`

`part_answer_list` and `part_final_again` keep their words on this point: after the report the checkers do not look again, and the report's author opens the evidence.

### 3.5 `docs/story.md` and `README.md`

- Heading `## The check and the one return` becomes `## The check, the return and the second reading`. Its first paragraph becomes:

> A checker may send a finding back: it names what the testing is to put right. Before the return you are asked, in one message, the questions left open so far whose answer could change the result. After the last checker's gate the findings that name it go to the step that did the testing, in a fresh subagent that reads the record and the files it names: by then the first one's long context would have to be paid for again. `next` gates it as usual, and it has its own one return for what the gate finds missing. Then the critic reads what was repaired: the findings, the answers to them and the rows written since. He reads evidence and does not test, and the second tester does not look again. Questions still open may be put to you once more here. What he sends back is repaired once more, and the report follows; nobody reads that last repair, and the report says which findings it was made for. When no finding is sent back, the report follows the check at once. The number of returns is `returns` of the row `story_check` in `factory/data/free-stages.yaml`; a request that sent findings back under an older version keeps its one return, and the report names what nobody read.

- "What it does not do": replace `the checkers look once, and the tester's repair is read by nobody. There is one return after the check, never a second.` by `the second tester looks once, the critic reads the first repair, and a second repair is read by nobody. There are at most two returns after the check.`
- `README.md`: `T4["Two checkers, one return to the tester"]` becomes `T4["Two checkers, at most two returns to the tester"]`; `after the check it has one return to the tester, never a second` becomes `after the check it has at most two returns to the tester`.

## 4. Point 4: questions and confirmations

### 4.1 The order

Check, the critic's questions, return, mend, reading again with the questions left, report. Present code already holds a step until its question is answered (`ask.go::asked`), so the order follows from 3.2 and the critic's texts; no code of its own. Questions that stay for after: one born in a second mend, one born in a mend whose reading was left out, whether to send something out, "keep or undo". An answer after the report keeps its road (`part_answer_list`, unchanged).

### 4.2 A row whose words did not change

**`record/story.go::Seen(ids []string) []string`**, new: `ids`, and for each chain of replacements the row that stands now when it reads the same as the last of `ids` in that chain.

```go
func (d Story) Seen(ids []string) []string {
	last, out := map[string]string{}, slices.Clone(ids)
	for _, id := range ids {
		if now, ok := d.Current(id); ok && (last[now.ID] == "" || d.at[id] > d.at[last[now.ID]]) {
			last[now.ID] = id
		}
	}
	for now, id := range last {
		if d.reads(id) == d.reads(now) {
			out = append(out, now)
		}
	}
	return out
}
```

`reads(id) string`: the `none` text and, over the section's fields in the order of names, `name: value` of each field that is `Shown` and whose type is not `ref` or `refs`; and the word `assumption` when `Fields["assumption"]` is set. So a requirement whose source was replaced by another source reads the same and is not shown; one that became an assumption, or stopped being one, reads differently and is shown. It compares with the version the person saw, not with the one before: a row changed to B, shown, and changed back to A is shown.

**`free/stop.go::stands`**. Now: any replaced id opens the stop again. New: `seen := d.Seen(shown)`; for each shown id, `now.Ended != ""` or `now.ID` not in `seen` -> false; the live rows are looked for in `seen` and not in `shown`. Caller: `openStop`.
**`free/stop.go::stopShown`**. Now: shows each live row whose id was not shown. New: `seen = d.Seen(seen)` before the sections are walked; and a fresh row that stands in place of one they saw says so at its end: `REQ-2; sources: SRC-1; text: a total with tax; in place of REQ-1`. The old id is the last id of the stops' `Shown` whose `d.Current` is this row. Callers: `openStop`, one test. `ids` stays every live row, so the next consent holds for the new ids.

### 4.3 A new row that names the row it replaces

`revise` already does it. A row added with `add` in place of one that is then ended (a split, a join) had no way: data only, in `record-schema.yaml`, the sections `requirements`, `checks`, `assumptions` get

`"instead_of": {"type": "list", "says": "of a new row that takes the place of others you end: their ids", "shown": true}`

`Story.Line` prints it as `instead_of: REQ-3 | REQ-4`; the ended ones follow in the same list with their reasons, as today. It is no reference type on purpose: `refs` takes only live rows and `askRefs` would hold the step for naming an ended one. An unknown id is printed as written.

### 4.4 "Keep or undo" and the factory's own evidence

**`free/flow.go::storyPlan`**. Now: `Plan.Outputs` is the places of `delivery`. New: also each file that a live row names as evidence or as a run's output:

```go
for section, field := range map[string]string{"evidence": "files", "runs": "output"} {
	for _, row := range d.Live(section) {
		r.plan.Outputs = append(r.plan.Outputs, row.List(field)...)
	}
}
```

Readers of `Outputs`: `changes.go::madeHere` alone. `findings.files` is left out on purpose: such a row names product code too. Direction of error: a product file that somebody changed and recorded as evidence is not asked about, but it is printed at the end among the files the request made (`changesNote`); a deleted file is still asked about (`Stands`); an evidence file no row names is still asked about, unless `delivery` names the place (section 9, for part A).

### 4.5 A repeat is shown and nobody is waited for (W-953CWD, 29.12.2026)

The owner's word: a list changed after they looked is shown, and the work goes on. It replaces W-894CWD on the waiting, not on the showing. The first look of each stop waits, as today. (Written by the Lead over the designer's draft, with the ruling of F2.)

**`free/stop.go::openStop`**. Now: a repeat is an open question that the step waits on. New (the plan critic's F1 and F2, run by it on five cases):

```go
// in openStop, in place of the condition on last
if last.open() && len(stops) > 1 { // a cut left a repeat open
	return r.showOn(rs, st.ID, last)
}
if last.Carried != "" && last.Carried != shownOn || last.Carried == "" && !last.passed() && !consumed(rs, last) {
	return r.liftStop(rs, st.ID, last)
}
// the check of what still stands
if (last.passed() || last.Carried == shownOn) && stands(d, st.Stop, last.Shown) {
	return nil
}
// before the last statement
if len(stops) > 0 {
	return r.showOn(rs, st.ID, Q{N: n, Text: r.s.RedactText(text)})
}

// showOn prints a repeat and carries it: nobody is waited for (W-953CWD).
func (r *runner) showOn(rs []Row, stage string, q Q) error {
	if unattended(rs) || knowledge.StopLifted(r.s, stage) {
		return r.liftStop(rs, stage, q)
	}
	if _, err := fmt.Fprintf(r.out, "question %d\n%s\n", q.N, q.Text); err != nil {
		return err
	}
	return r.carryStop(stage, q.N, shownOn)
}
```

The first two `if` stand inside `if len(stops) > 0`. `carryStop(stage, n, why)` is the tail of `liftStop` (append `carried`, read the rows, `endWaiting`); `liftStop` ends by it too.
`const shownOn = "a change shown again; it asked nothing"`. `text` is rendered from the row `part_stop_again` when `len(stops) > 0`, from `part_stop` otherwise, with the same slots.
**`looks`**, same file: `|| q.Carried == shownOn` in the case that fills `agreed`, or the second stop would show the whole list again.
A person who only said words at the first look and never `go_on` is not asked for it again: the corrected list is shown and the next step starts.
Where nobody is asked at all, or the stop is lifted for good, `showOn` leaves it to `liftStop` and `asked`, in today's words.
An open repeat of an older package is shown and carried too.
Words said to a repeat, or to any stop already passed: 4.7.
Direction of error: an answer read wrongly goes on, but in sight of the person, and their correction reaches the work.

### 4.6 Texts

`part_stop` (the row with `stage` null), `lines[1]`: `The rest stands as you saw it. A row whose words are the same is not repeated, also when another source is now named for it.`
**part_stop_again**, new, `stage` null, after `part_stop`:

> The list you looked at was worked on once more. The work goes on; you need not answer.
>
> For the agent only: if this print reached you cut, the whole text is the field `text` of `%(task)s/questions/<n>.json`; show the person all of it; if the way on after this print was cut too, factory free status --task %(task_id)s names the brief.
>
> %(shown)s
>
> Still open by the factory's own check of the form (nothing stands here when all is in place):
> %(problems)s
>
> The whole of it: %(record)s
>
> When something here is not what you meant, say it in your own words, at any time: a step that has already begun takes them up too.
> For the agent only: show the person this word for word, without the lines that begin `For the agent only:`, and go on with what stands after it, without waiting. When they say something to it: write it word for word to `.light-factory/reply.md` and run factory free said --task %(task_id)s --question <n> --file .light-factory/reply.md  (<n> is this question's number)

`part_stop`, three rows, the promise of another look:
- `stage` null: `this step corrects it and shows you what changed. The factory: one more turn. You: one more look.` becomes `this step corrects it, shows you what changed, and the next step starts. The factory: one more turn. You: nothing more.`
- `story_sources`: `it is corrected and you see only what changed.` becomes `it is corrected, you see what changed, and the work goes on.`; `if an answer changes the list you see that change once more.` becomes `if an answer changes the list you see that change too.`
- `story_plan_check`: `the plan is changed and you see only what changed.` becomes `the plan is changed, you see what changed, and testing starts.`. And `Below are the requirements you have not agreed to yet, if any (the new and the reworded, or all of them when you agreed to no list before; when this stop is shown again, only what changed), and` becomes `Below are the requirements you have not seen in these words, if any (all of them when you gave no answer to the first list), and`.

`docs/story.md`, "The two stops", replace `and you are asked again with what changed, also when your words said to go on.` by `and you are shown what changed, and the work goes on.`

`docs/story.md`, "The two stops", replace `When, before the work goes past the stop, a row you saw is replaced or ended, or a new row appears in those parts, other than your own answer taken in as a source, the program stops again and shows the new rows and the ended ones.` by `When, before the work goes past the stop, a row you saw gets other words or is ended, or a new row appears in those parts, other than your own answer taken in as a source, the program shows the new rows, each with the row it stands in place of, and the ended ones, and goes on without waiting; what you say while a step works is passed to it at once where your harness allows, and otherwise before that step is closed. A row that only names another source is not shown again; one that became an assumption, or is one no more, is.`
Same file, "Where results go", after its second sentence: `Nor does it ask about files the record names as evidence or as the output of a run.`

### 4.7 Words of the person while a step works (W-955CWD)

Stands whole in `forge/specs/20261229-story-fixes-c-midwork-spec.md`; built as a node of its own, N4, after N2.

## 5. Point 7: the numbers of the report

### 5.1 The reverse check

**`free/story_gate.go::askSixResults`**. Now: a live bug whose file no defect names is given back. New: also a defect the record has no row for, by count, so that three defects over two rows of one shared file are seen. After the present loop over bugs, with `have` the live rows of `bugs` that are no `none`:

```go
for _, defect := range list(doc["defects"]) {
	p, _, ok := paths.Place(root, str(obj(defect)["file"]))
	if !ok || str(obj(defect)["file"]) == "" {
		continue // the form of save.json is its own gate's
	}
	if i := slices.IndexFunc(have, func(bug story.Item) bool { at, _, _ := paths.Place(root, bug.Text("file")); return paths.Same(p, at) }); i >= 0 {
		have = slices.Delete(have, i, i+1)
	} else {
		extra = append(extra, pyq(str(obj(defect)["title"]))+" ("+str(obj(defect)["file"])+")")
	}
}
```

Its line: `line("", extra, " is in defects of save.json and has no row of its own in bugs: add it with factory record add (bugs: title, file, rests_on, severity, proof; and a reds row when an expected result failed for it), or take it out of defects when a row there already says it")`.
It is given back once with the report's other gaps, before the list of questions and before anything is handed to the person; after that it is a debt, and the request goes on. The present forward check stays by file alone, or a right report with two rows of one cause would come back. In a shared file the defect named may be the wrong one of its neighbours: the line gives title and file, the author compares.
Callers: the ask `six_results` of `story_report`.

### 5.2 The report step may add a bug

- `rows/schema.go::Section` gets `AddOnly []string` with `json:"add_only"`: "of steps, those that add rows here and change only their own".
- `record-schema.yaml`: `bugs` and `reds`: `"steps": ["story_test", "story_report"], "add_only": ["story_report"]`. `Form` prints both sections to the report step from `steps`; no code there.
- `record/edit.go::own`. Now: only `findings` belong to their writer. New case before the one on `findings`: `case slices.Contains(d.table.Sections[row.section].AddOnly, w.Step) && row.Step != w.Step: return row, fmt.Errorf("%s is a row of %s; %s only adds here: add a row of your own, and say in a findings row what is wrong with this one", id, row.Step, w.Step)`. Its own row it may correct or end, or a slip would have no door. Callers: `replace`, `Stale`, `Dangling` (a dangling bug of the tester is then not asked of the report step, which could not put it right).
- What the row needs: `file`, a bug file at the place `delivery` names for bugs, or a copy in the request's folder; `rests_on`, a requirement or a source that is there; `proof`, a run, an evidence row or a test that is there, else a `findings` row of the step's own with `files` (`proof` takes any live row). It does not write evidence, runs or results: it tests nothing.
- Without a `reds` row the chain cannot call a requirement broken; that is why `reds` opens too. A bug beside a result that passed changes no word of the chain: the report says it.

### 5.3 The number of added requirements

**`free/back.go::addedLine(st, rs, d) (string, error)`, `st` the report's row**, new, the slot `added` of `part_report_counts`. The list is the first stop the person agreed to: `_, agreed := looks(qs, st.ID)` (the report step has no stop, so `agreed` is every agreed stop, oldest first), `agreed[0].Shown`. A live requirement with no `none` whose id no `d.Current(shown)` gives is added; one that was only reworded is not; a part split off is. It renders line 0 of the row with `n`, `total`, `ids`, `stage`, `question`; with no agreed stop line 1 as it stands, with no slots given. The row comes from `linesRow(r.items, "part_report_counts", 2)`; `stage` is `stageLabel(r.table, agreed[0].Stage)`. Caller: `withReturn`. The report step cannot write `requirements`, so the number is right as long as the brief is in use; the second report has a brief of its own.

`part_report_counts` gets at its end:

> Requirements added after the first list the person agreed to, or was shown once corrected:
> %(added)s

and `"lines": ["%(n)s of %(total)s (%(ids)s), counted from the list of question %(question)s, the stop after %(stage)s; one that was only reworded is not among them.", "no number: the person agreed to no list in this request and was shown none corrected, so say that instead."]`

With none added `ids` is `none`.

### 5.4 Texts

**story_report**:
- step 3: replace `Requirements added after the first stop are named as such.` by `Requirements added after the first list are named as such; their number and the list it is counted from are given at the end of this brief, and you count no other.`
- step 1, at its end: ` A row of the record that says otherwise than a bug you report is not passed over: say in the report which of the two holds and why.`
- step 5, before `` `scale` is the step of the common scale``: `A bug you found yourself while reading the proof is one too: look first whether bugs holds it already, from a turn of yours that was cut; write its file by %(task)s/pages/bug.md, add its row to bugs, and to reds when an expected result failed for it; what stands there of other steps you do not change.`
- a new step 6, after the paragraph that ends `%(need)s` and before `%(runs)s`: `6. Last of all, after every row you added and every answer you took in, print the requirements once more over their file, by step 2: a print made earlier is behind the record.`

**part_final_again**: replace `` Bring the report, the two results of step 2 (they are written already) and `%(task)s/save.json` in line, whole, with`` by `` Bring the report, the questions of step 2 and `%(task)s/save.json` in line, and print the requirements anew over their file, last of all; `%(task)s/save.json` is whole, with``.

`docs/story.md`: "The record and its links", in the second paragraph replace `the report needs a verdict and every place it names must hold a file or a reason.` by `the report needs a verdict, every place it names must hold a file or a reason, and its list of defects and the bugs of the record must name the same bugs.` In the table of the six steps, row `story_report`: `the report writer brings the results together and gives one verdict; it may add a bug it found while reading, and changes no other step's`. After the table of results: `The report's author gets from the program the number of requirements added after your first go_on, with the question it is counted from. The words of the report are not read by the program.`

### 5.5 What part A asks of this part (its section 6; ruled by the Lead)

1. With A (its AS-4): `run.go::brief` gives `part_safety` the map `task`: `r.rec.Rel`; `next_test.go::expected` the same. Built in node A, not here.
2. In N2: `stop.go::stopShown` prints in the section `checks` the line `autotests proposed: <n>`, the sum of the entries of `planned_tests` over the live checks, whenever that section prints a line; 0 too. One test row.
3. In N2: `part_stop` of `story_plan_check`: `what becomes an autotest and what is walked by hand` becomes `what becomes an autotest and by which tests, what is walked by hand`; and, before `The whole of it:` of every `part_stop` row and of `part_stop_again`, the line `The mark a line begins with is its number in the record: name it when you speak of that line.`
4. In N3: `story_report`, step 3, after the sentence on added requirements: `The tests that differ from the list the person saw are named with why, from the findings row that begins "Tests changed:"; where they saw no list, the tests stand here, a line each. This step runs no tests.`
5. In N1. `part_check_return`: `and run again what you changed;` becomes `and run again the tests you changed and those that use a shared part you changed, not the whole set, whatever your page says;`; there too `run the joined test, give the links to it, then end the old row.` becomes ``run the joined test, give the links to it, end the old row, and say it in the `findings` row that begins `Tests changed:` (revise it, or add it).`` `part_answer_list`, the row of `story_test` alone (the row with `stage` null is the free request's and stays): `and they are run.` becomes `and they are run, with the tests that use a shared part you changed, not the whole set.`
6. In N1: `part_check_again`, point 3, at its end: `; is a test joined or dropped by the repair named after "Tests changed:", and is what it proved still proved?`

## 6. Nodes

Node A is part A whole with point 1 of 5.5 and is built first; then these three on `w/story-road`, one after another in this order, since they share files; each is green by itself.

**N1, the second reading.** owns: `factory/tools/free/back.go`, `run.go` (the call in `withList`), `story_gate.go` (`askIn`, `storyAsks`, `askClosed`), `factory/tools/rows/free_stages.go`, `factory/tools/record/story.go` (`Since`), `factory/data/free-stages.yaml`, `factory/data/assignments.yaml` (rows of 3.4, and 5.5.5, 5.5.6), `factory/docs/story.md`, `factory/README.md` (3.5), tests `back_test.go`, `story_walk_test.go`, `free_stages_test.go`, `story_rows_test.go`.
estimate: 105 lines of Go, 80 of tests.

- test: TestCheckReturn "still wrong after the first mend": the critic's second row with `send_back` goes back alone, the second mend's brief has line 1, the report follows with no third reading, its brief names the finding, its answer and the rows. Guards the limit and what nobody read.
- test: same, "a reading cut": the second reading adds a row with no `closes`; the gate gives it back though the first closing row stands. Guards S8.
- test: same, "a ceiling at the second return": the ceiling set to the number used; `go_on`, then the same `check_return` row is handed, two rows in all. Guards S3.
- test: same, "an older package's return": `rows` cut out of the row in `stages.jsonl` between the mend and `next`; the report is handed and names the finding. Guards S6 and the mark.
- test: same, "the reading asks": `ask` in the second reading, answered, the answer turn's brief holds "Your second reading" and the words, then the report. Guards S7; a finding neither closed nor sent back is named in the report's brief here.
- Present tests that change: TestCheckReturn, all rows with a return (the road gets `tale_check/2 p2/2 tale_again`, `gate tale_check` after the first mend, the table row gets `"returns":2`, the test's `part_check_return` gets two `lines` and `%(reader)s`, the shipped `part_check_again` and `part_report_counts` serve the tale as they are, the count of `check_return` rows is the case's own, and the words of the "cut before the hand-out" refusal become `the part_check_return row needs its 2 lines`); "nothing goes back" stays as it is and guards the ordinary road. One row of it keeps no `returns` and today's road. TestShippedStoryWalk (after the mend the walk closes the reading: `story_check 2`, `gate story_check`; the lack `not closed` is owed once more). TestFreeStages' table: one refused row, `"returns":2` with no `back`. TestStoryRowsWriteOnlyWhatTheirStepMay: `{"part_check_again", "", "story_check"}`.

**N2, the stops and the evidence.** owns: `factory/tools/free/stop.go`, `flow.go` (`storyPlan`), `factory/tools/record/story.go` (`Seen`, `reads`), `factory/data/record-schema.yaml` (`instead_of`), `factory/data/assignments.yaml` (`part_stop_again`, the three rows of `part_stop`, 5.5.2, 5.5.3), `factory/docs/story.md` (4.6), tests `stop_test.go`, `flow_test.go`.
estimate: 60 lines of Go, 60 of tests.

- test: TestStopHoldsForWhatWasSeen, a repeat: after words at the first look the corrected list is printed once, the next step is handed in the same call, no `waiting` row is written, the second stop shows none of these rows, and the reason in the record is the constant. Guards that a change is never silent and a correction is never lost.
- test: TestStopHoldsForWhatWasSeen, new steps after a `go_on`: the source of a shown requirement replaced by another, no new question; the same requirement made an assumption, a new question; a row changed to B, shown, changed back to A, shown. Guards that consent never covers words the person did not see.
- test: same test: the repeat's line ends `in place of REQ-1`; the section `checks` ends with `autotests proposed: <n>`.
- test: same test: a change after a repeat in the same step (its own question answered) is shown; a repeat left open by a cut is shown and carried by the next `next`; with nobody asked a repeat keeps today's words. Guards F1 and F2 of the plan critic.
- test: TestFlowRefusalsAndCuts "delivery": an `evidence` file outside the places is not asked about, a file only a `findings` row names is, a deleted evidence file is.
- Present tests that change: every row that waits at a repeat now goes on (the builder names them; TestShippedStoryWalk's first correction and TestFlowRefusalsAndCuts "a question and words at a stop" among them, TestStopLiftedByTheirWord); otherwise none by reading (`requirements\nREQ-2; ` and `"a shown source reworded"` hold, since `read` is text); the builder says so if a run shows otherwise.

**N4, words while a step works.** Stands whole in part C; built between N2 and N3.

**N3, the numbers.** owns: `factory/tools/free/story_gate.go` (`askSixResults`), `back.go` (`addedLine`, the slot), `factory/tools/record/edit.go`, `factory/tools/rows/schema.go`, `factory/data/record-schema.yaml` (`bugs`, `reds`), `factory/data/assignments.yaml` (5.3, 5.4, 5.5.4), `factory/docs/story.md` (5.4), tests `story_gate_test.go`, `record_test.go`, `story_walk_test.go`.
estimate: 45 lines of Go, 35 of tests.

- test: TestStoryAsks "six_results", a second row: two defects of one file over one bug row gives the line with the second title; adding the row as `story_report` clears it. Guards the reverse check and its door together.
- test: record, one test: `story_report` adds a bug, revises its own, and is refused to revise and to end the tester's, with the words "only adds here". Guards the bug list of the tester.
- test: TestShippedStoryWalk: the report's brief holds `of 3` with REQ-3 counted from question 3 (the list agreed to after the first correction). Guards the list the number is counted from.
- Present tests that change: TestStoryAsks "six_results" stays; TestShippedStoryWalk gets the check above; TestSchemaForm only if it holds the report step's form (estimate: not read; section 10).

DoD of each node: the named tests green, `go_checks.py staticcheck`, the walk of RULES by the headings of section 7, no Cyrillic, the present free-request tests unchanged and green (in `free`: "a free request beside the flow").

## 7. RULES walk, a line a heading

- Minimal code: without N1 a wrong mend passes unseen, without N2 a person is stopped for nothing, without N3 a bug has no row; the order of questions needed no code and got none.
- Refusals and doors: each new line names `factory record add` or a row of one's own; both doors are walked by a test.
- Text shown to a person: the stop says what it does not repeat; no new question is asked by code.
- Contracts between code and roles: fields only (`send_back`, `about`, `closes`, `answers`); no wording is read.
- Identity and evidence: "read by nobody" is counted from rows, never from a claim.
- Delivery and reporting: a mend nobody read is named under its own words, not under "confirmed".
- Measurement and money: the ordinary road adds one short part to the report's brief; a reading and a second mend are priced in section 1 as estimates.
- Writing factory code: standard library, `card:` lines as they are, no control bytes.
- Universality: section 1; a number and a list of steps live in data.
- One action, one way: the return keeps its one writer `keepReturn` and one place of decision `checkReturn`; twin roads: fork F1.
- Continuity: `rows`, `returns`, `add_only`, `instead_of` each have writer and reader in one node.
- Changing the factory: this section and section 1 go into the commit text.

## 8. otherwise

| choice | a case it does not name | what happens |
|---|---|---|
| what is sent back | the critic neither closes nor sends back a finding | named in the report's brief as read by nobody |
| | a finding with a remark and no `send_back` | the report names it, as today |
| | the critic revises a sent finding and keeps `send_back` | it goes back under its new id; the old answer passes the gate's ask, so his text asks for a new row |
| number of returns | `returns` absent | one return and no reading, today's road |
| | a third one wanted | none; the report names it |
| the mark `rows` | absent, or larger than the record | no reading; everything sent is named as read by nobody |
| who reads again | one checker in the row | that one reads |
| the reading | cut, or the person asked, or `without` | given back once, or waits, or goes on with the question open |
| mode | comparison, night | the same steps; questions are carried, as today |
| the person's answer | after the report | the tester, then the report; no reading |
| what a stop compares | a section or field a later schema adds | compared when it is `shown` and no reference |
| evidence | a file no row names | asked about, as today |
| `defects` | no file, or an address | left to the present gate of `save.json` |
| list of added requirements | no list was agreed to | said in words, no number |

## 9. Readers and seams

Readers of each changed name (Grep `checkReturn|check_return|returnOpen|withReturn|SendBacks|afterGate|openStop|stopShown|stands\(|exitChanges|madeHere|askSixResults|Back\b|Dangling\(` over `factory/**/*.go`; the hits in `back.go` itself are the positive control):

| name | reader | |
|---|---|---|
| row `check_return` | `dashboard/factory.go` (two places), its two tests | unchanged: counts each as a return, now up to two; the new field is not read |
| `gate` rows of the last checker | `dashboard/factory.go` | unchanged: a second hand-in is counted, which is true |
| | `state.go::judgedAgain` | unchanged; a debt "not closed" of the first reading is no more printed once the second passed its gate; it stays in `stages.jsonl` |
| | `run.go::afterGate`, `ceiling.go::doneSteps` | unchanged; a step is named once |
| `returnOpen` | `next.go::hand` | unchanged; true for the second mend too |
| `Back` | `ask.go::takerOf`, `run.go::returnDue` | unchanged |
| `SendBacks` | `askAnswers` | unchanged: both returns' findings owe an answer |
| | `trace_test.go` | unchanged |
| `story.own` | `replace`, `Stale`, `Dangling` | N3 |
| `Section.Steps` | `fields.go::mayWrite`, `Form`, `story_rows_test.go` | data changes, code does not |
| `Plan.Outputs` | `changes.go::madeHere` | unchanged |
| `free-stages.yaml` keys | `rows::freeData` | N1; an older package refuses or drops an unknown key only if its files are mixed, which an install does not do |
| `part_*` rows | `flow_test.go::addRows` renames the shipped `part_check_return` | the tale's own row gets `lines` (N1) |

Blind spots of the search: a name built from strings (`storyAskOf` is a table, read whole); the package's texts (Grep `one return|sent back|go back` over `factory/**/*.md`: `docs/story.md`, `README.md`, changed; `docs/free-request.md`, `docs/collect.md` speak of the gate's return, unchanged). `forge/tools/dispatch.py::READER_ROOTS` was not opened: the brief came with no readers list. For the Lead: section 10, command 3.

Producers: `check_return.rows` by `checkReturn` (N1); `instead_of` by whoever writes the row, told by the form itself (N2); a bug row by `story_report` (N3).

**For part A** (you write these, this part does not):
1. `story_plan`, step 6: one sentence, "When evidence will be kept in the project, outside `.light-factory`, name that place too, as a row whose `doc` is evidence." The schema takes it (`known` is open), `askDelivery` asks only the six. Without it a file of evidence no row names is asked about at the end.
2. Your edits of the critic's text leave alone the two sentences of 3.4 and "question 3 above", which `part_check_again` names; if its number changes, change it there.
3. `checks`: your field for planned tests, if `shown`, is compared by `reads` too: a changed list of tests is then shown again at the second stop. That is meant.
4. The one whole run is yours to place in `story_test`; a mend has none (5.5.5).
5. `assignments.yaml`, `record-schema.yaml` and `docs/story.md` are written by both parts: by rows and sentences, one builder after the other.

## 10. For the Lead to run (estimates of this draft)

1. Lines: `git diff -U0 9d1f75236...HEAD -- 'factory/tools/*.go' ':!*_test.go' | grep -vE '^([+]{3}|---) ' | grep -cE '^[+].*[^[:space:]]'` after each node. Total estimate 195 lines of Go and 150 of tests; the plan's "about 25" for point 7 leaves out the add-only rule and the number's list.
2. `go test ./factory/tools/free ./factory/tools/record ./factory/tools/rows` from the worktree, before N1 and after each node; it also settles TestSchemaForm.
3. The readers list by the line in `.claude/agents/critic.md` for `check_return`, `Outputs`, `SendBacks`.

## 11. Forks and the Lead's rulings (29.12.2026)

F1: (a), the free request keeps its road. F2: the owner's word. F3: a repair never runs the whole set (5.5.5); part A's rule on the whole run is for the testing itself. F4: (a), a row the answer only confirmed is not shown.

- **F1. The free request.** (a) recommended: it keeps its road. Its checkers write prose files with no field that sends back, and its last stage mends what they found; to join, it would need a block in the checks file with a reader (about 25 to 35 lines, estimate), the stage `free_execute` handed again and a reading, so one to three more steps on every request with a finding. The mechanism stays one: `back` and `returns` in a row; the day the free road has a typed finding, `flowRowProblem` lets the keys in. (b) build it now, as a node N4 after N1. The default you named was one mechanism; it is met for the code and not for the free row, so this is yours to rule.
- **F2. The owner's answer on W-894CWD.** Ruled by the owner, W-953CWD: shown, not waited for; section 4.5.
- **F3. One whole run after a mend.** Which text says it: part A's (recommended) or `part_check_return`.
- **F4. A row their answer only confirmed** (its words the same) is not shown. (a) recommended, by your sentence; (b) shown when a source of the kind `question <n>` came in: 3 lines in `reads`, and it brings back part of the 27 rows of story-2.

## 12. Small choices closed

The reader is the last checker of the row, not a new key: the row has two, and the critic is last. The mark is a count of rows, not a time: rows hold no time. The second reading is a part added to the critic's brief, not a second performer row: the aims, the form and the words on questions stay in one place. The number of added requirements stands in the brief and not in `--chain`: that print goes whole into a file for a person and holds no row numbers. `reds` opens with `bugs`. The forward check of bugs stays by file.

## 13. Trail

Read whole: the plan, its review, `factory/RULES.md`, the frame plan, ROLES.md; in the worktree `back.go`, `next.go`, `run.go`, `stop.go`, `story_gate.go`, `flow.go`, `changes.go`, `ask.go`, `state.go`, `ceiling.go`, `record/{story,edit,fields,trace}.go`, `free-stages.yaml`, `record-schema.yaml`, `docs/story.md`, `back_test.go`, `stop_test.go`, `flow_test.go`, `story_gate_test.go`, `story_walk_test.go`, `story_rows_test.go`. In part: `assignments.yaml` (the shared parts and every story row), `free_stages.go`, `schema.go`, `record_cli.go`, `trace_test.go`, `README.md` by search. Not read: `free_stages_test.go`, `schema_test.go`, `record_test.go`, `dashboard/factory.go` beyond its matches, `paths`.
Facts added by this draft, each from its carrier: no `back` on a free row (`flowRowProblem`); rows are only appended (`Story.add`, `Stale`); a first closing row passes a second reading today (`askClosed`); T6 has no file, so a cut reading is not handed again by `handCut` (it is for steps with `ownFile`; estimate: `ownFile` was not opened); the consent of a carried stop does not count (`looks`).
