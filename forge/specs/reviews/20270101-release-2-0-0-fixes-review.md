t-11839CWD | critic | reviewed: 12620c68b | verdict: blocker

`failure_class: capability`. 1 blocks by the dispatch's rule; 2 makes CI red; the rest before the merge, none blocks.

## Findings

1. **Blocks. The gate's advice leads a defect to another bug's file.** `story_gate.go::askSixResults`, last line. Real case: `mybooks-runs/thin5-story-2`, request r-c3e1a43d. Row BUG-22 holds the file `BUG-21-...`, and the report used the file's number as `id`: file and title are right, the id is not. Six defects are now returned (one before) with "give it that file". Whoever obeys swaps the files, and the gate passes. 1 of 18 finished stories here. Text after "already says it":
   `; where its id names a row of bugs with another file, find the row that tells this defect (factory record load --section bugs) and give the defect that row's id and file`

2. **CI red: `TestShippedStoryWalk` fails on this commit**, in the worktree too: `story_walk_test.go:121: lacks "A second reader who did not write the plan"`. The Lead's `-run` filter missed it. Text for `part_stop` of `story_plan_check` (green with it):
   `A second reader who did not write the plan has held it against the sources, unless the agent that shows you this says that nobody else has read it, or a line under \"Still open\" says that this reading was not closed.`

3. **A wish to stop at a write question still meets the old order first.** `craft-pages.yaml`, `command_text`, fifth item. The `allow`/`deny` question has a `For the agent only:` line; for a reply with neither word the text says "show them the offered words once more and wait". The new clause stands later, under "Otherwise", and does not part "no" from "stop"; a stop is final. Delete the new clause; after "Their next message is their reply." put:
   `When it asks to stop or end this request, and does not only refuse what the question asks, run <factory> free resume --task <id> --choice stop before anything else and show them what it prints; if it may mean either, ask them in one line which, and wait. If the question has a "For the agent only:" line, run its command ...` (on as now; the golden follows).
   `START.md`: `when they ask to end the request, at a stop or at any question (a no to the question alone is not that), run ...`

4. **The lost question that matters most is still not seen: the open one with the highest number.** `ask.go::lastNumber` reads file names only. Run: request waiting, its only question file removed: `status` says "answers in; continue", `next` hands the step out. The `waiting` row holds `open: [1]`. And a person's own `2027.01.01 notes.md` there stops the request (run). Pass `rs` to `lastNumber`:
   ```go
   number, kind, _ := strings.Cut(f.Name(), ".") // in the loop over files
   if n, err := strconv.Atoi(number); err == nil && slices.Contains([]string{"json", "answer.md", "txt"}, kind) {
   	last = max(last, n)
   }
   for _, r := range kindRows(rs, "waiting") { // after it
   	for _, n := range list(r["open"]) {
   		if f, ok := n.(float64); ok {
   			last = max(last, int(f))
   		}
   	}
   }
   ```
   Refusal: `is missing, and a later question, or a reply, a list or a wait of this one, is still there`.

5. **The new masking shows what the old one hid.** `record_cli.go::masked`. A key header with U+200E after its colon and the value on the next line: the raw pass takes the mark for the value, so the value is printed; before, it was hidden (`knowledge::view` has this hole too). Of 400,000 random strings, 351 show more than before. Hide what either reading hides (0 worse than either; `TestRecordVerb` green):
   ```go
   shown := local.ModelView(text)
   view := func(v string) string { return s.RedactJoined(s.RedactText(v)) }
   return local.Masked(shown, append(local.HiddenSpans(shown, view(shown)), local.HiddenSpans(shown, view(local.ModelView(s.RedactText(text))))...))
   ```

6. **`--chain` and `--trace` keep the defect of mark 4.** `trace.go::flat` drops the invisible characters before `masked` sees them. Run: `--section` hides the value, `--chain` prints it, and that print becomes the requirements file. In `recordLoad`, before the two calls, mask `None`, `Ended` and each field of every `d.Rows[i]` (the field loop of `rowObject` as one helper). Tried: hidden, `TestRecordVerb` green.

7. **`docs/story.md`, "with no answer".** On silence the request waits. Text:
   `A source that could not be read whole is put to you before the first step ends, and you accept the gap in your own words; no gate checks this. When you go on without an answer, or where nobody is asked, the gap is recorded as accepted by nobody, and what rests on it stays unproven.`

8. **Words said during the last step, where no message reaches a worker and no question was asked, have no way on.** The old text kept them for "the end". `START.md`, after "give them with that brief": `; when the request ends first, say with the answer that these words came too late for the work, and offer a new request with them`. Command text: `or the next one will, if one is left`. Notes: `or else to the next one, if one is left`.

9. **Notes, `qa-collect`:** a path such as `/srv` stays (`docs/collect.md`). Text: `your own user name and the paths of your home and project folders hidden where it recognises them`.

10. **Notes, "Owed", item 2** still says "Not run yet". Text: `Run 01.01.2027, four sessions, c25d104e6: blocker in each part; marks in forge/specs/reviews/20270101-release-2-0-0-other-vendor-review.md. Not read: the package files unchanged since 1.3.0, and the tests.`

## Draft notes, the changed lines
All hold against the package and the measure summaries but words at work (8) and `qa-collect` (9).

## Marks that are not `real`
- Record 2, taste: right; the same words were agreed to.
- Record 3, taste: right; `START.md` says a typed secret is not guarded.
- Record 5, taste: right; one missing value shifts the pairs and is refused.
- Record 6, taste: right; the fact stands on at its place.
- Walk 3, dropped: right; and a lost `.json` beside its `.txt` is now refused.
- Texts 1, false: right; the refusal names the copy.
- Texts 3, false: right; the brief overrides the page in words.
- Dashboard 6, taste: right; the table counts what it holds back.
- Real, but fixed in part: record 4, walk 1, walk 2, dashboard 2 and 3.

## Standing questions
- Tests: run on the old code, the new rows of all four files go red for their own reason: they would have shown the effect failing. Missing rows: the last question lost; an id that is the file's own number.
- Edges: asked during a read: no false gap; one defect names both bugs: passes; lost file: ended (run); wish to stop: 3.
- Duplication: a third order of masking beside `view` and `Redacted` (5); else none found. Code quality: none found.
- One road, VARIETY: fit. No subagents: the agent says so at the stop and takes words in at once. Nobody to ask: the gap is recorded.
- otherwise: a foreign file name (4), a project's own bug number (1), no step left (8).
- class completeness: lost file (middle, last, stray), masking (row, chain, trace), ids (swapped, shifted, shared), stop (write question, story stop, list, dead end).
- replacement texts: 1 to 10 re-read; 2, 4, 5, 6 also run; not re-read: none.

## Trail
Read: the diff whole; code, briefs and pages around each change and mark.
Ran in `scratchpad/t-11839CWD-1`: narrow Go tests; the 94 real `questions/` folders (0 false gaps); the 18 real stories against the old and new rule (by a script, not the gate itself). With 2 and 4 the filtered `free` tests are green. Last run: `TestShippedStoryWalk` on the worktree, FAIL.
probe: none -- three runner calls ended `invalid` (my copy had no `forge/project/project.json`), the limit; the red run on the old code stands in its place.
