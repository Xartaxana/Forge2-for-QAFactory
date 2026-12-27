# Code review: story road, landing node: the fixes of A6 and C1, D-163CWD, A7 (t-11248JHC)

Under review: 75fb85324, 7186214da, 8b69786df, 13bc82ab7, aa0f9eff2, b1957b5ff on w/t-11241JHC, read at b1957b5ff. "Run" means run on a clone; the worktree was not changed.

fixes of A6: fit -- that review's F3, F4, F5 are closed
fixes of C1: fit -- that review's F1, F2 are closed
D-163CWD (a fresh worker): fit_with_fixes -- F3, F4, F6: the door is right in every case tried; three texts leave a newcomer short
node A7: blocker -- F1, F2: the stop is lifted as the spec asks, but the person's word that takes it back is lost
tests CI asked for: fit -- the dashboard's flow stands beside the shipped one; `TestVerb` has a row per refusal
fit to the spec (Q1): fit -- as A7 says
silent points (Q2): fit -- only the `project` row counts, documented; an unknown step id is kept as text and the stop stays, the safe side; a row ended late reopens nothing, but see F2
seams (Q3): fit -- additions are local, nothing reordered
class completeness: axes walked: each hand-out after a done step; the lift with a debt, a question beside, the word mid-story, taken back, wrong source, value or step, broken store; neighbours: `areas`, `secret_patterns`; left over: none (Q4)
tests (Q5): fit_with_fixes -- F6: two mutants survived, one row can no longer fail; no row to cut
duplication and consistency (Q6): fit -- none found: `grep "permits(\|StopLifted\|\"carried\""`: one read of the store, the known `carried` row
code quality (Q7): fit -- no long function, no dead branch
hygiene (Q8): fit -- gofmt clean, line ends kept
ratchets (Q9): fit -- no baseline raised; `gate:T6` is a new row of mechanisms, not a ratchet
architecture (Q10): fit_with_fixes -- F7
VARIETY: fit -- a broken store, an unknown step or value stops for the person, never past them
judgment in code (Q11): fit -- none: whether a wish is for all stories is the report writer's to read
one road (Q12): fit -- the lift reads `stops.<step>` for any step; no flow, language or project named in code; the two step ids stand in the key table, a data row
factory node: fit -- `project differs:` is the node itself; `free agent:` no; no harness read
otherwise: blocker -- cases tried: "lifted, but show me this plan" (F2), "I want the stop back" (F1), a story tested by hand only (F4), `stops.other` (kept as text), store broken mid-story (stops)
product pages: fit_with_fixes -- F5
failure_class: spec (F1, F2: part A names no way back), capability (F3 to F7)
replacement texts: F1 to F6 re-read in their place and run; not re-read: none

## The A6 review's findings

- F1 closed: the report loads `targets` and `checks`.
- F2 closed: the sentence stands in all five rows.
- F3 closed: "no account of 'the cancel': ...".
- F4 closed: all eight places.
- F5 closed: the pattern catches an empty aim.

## Findings

**F1. Blocks. `assignments.yaml`, performer `story_report`, `knowledge`: a stop taken back in a story stays lifted.**
Input, run: both stops lifted; in the next story the person answers a question with "... and give me back the stop after the plan". The report's brief shows these words and the row `KN-3: stops.story_plan: lifted`, and tells only how to write `lifted`. The form that ends a row (`stale`) is nowhere in it; `part_answer` has it, but only the step that asked gets that, and it leaves such things to the last step.
Result: at best a text row beside the live key; every later story still runs past the stop. `docs/story.md`, `docs/knowledge.md` and the key's own refusal all promise that the word in a request ends it. The saver does take a `stale` row (run).

**F2. Blocks. Performers `story_sources`, `story_plan`: "show me this time" is dropped.**
Input, run: as F1, the word said before the plan step. Result: `next` prints "The stop after story_plan is lifted ..." and hands the testing, the dearest part, in the same call. The request's own text fares the same: no step is told what to do with it.
The step can read the wish and has a command for asking. Run: a question asked by the plan step under a lifted stop parks the request, and the answer goes back to that step.

**F3. Fix before merge. `part_check_return`, `part_answer_list` of `story_test`: a fresh tester gets ten bare paths and no word on them.** Briefs 17 and 21.
"Your craft" is a list of ten file names. Nobody tells the new worker whether to open none or all. All ten are about 143 KB (part A, section 12), which eats into what D-163CWD saves; none means a test repaired with no craft.
Two smaller points in the same sentence. The brief opens with "your pages come in parts ... the next part follows it" and closes with "End this part ...": nothing says that this is the last one. And `requirements` is not in the load list, though the text says "never make a test check less than its source asks".

**F4. Fix before merge. `record-schema.yaml`, `evidence.stand`: in a story tested by hand the way to bring up the stand is recorded nowhere.**
Input: every check `manual`. There is no launch, so no `runs` row; `evidence.stand` asks for the name alone. The fresh tester is told "look yourself" and that `runs` holds the stand. D-163CWD point 1: such a gap is mended in the record.

**F5. Fix before merge. Three sentences the program no longer keeps.**
- `START.md` and `qa-story` in `craft-pages.yaml`: "stops twice for the person".
- `docs/knowledge.md`: "Two exceptions". Run: `stops.other` with a page as its source is refused too.
- `docs/story.md`: goes with F1 and F2.

**F6. Fix before merge. Tests and one text.**
- `back_test.go:47`: "to a subagent with a fresh context" stands in both doors ("Otherwise give the file to a subagent with a fresh context"), so this row passes whichever is printed.
- The other half of the condition has no witness: probe 2, always a fresh worker in a flow, survived, and `grep "goes on from work"` over the tests finds nothing.
- Probe 3: a store that cannot be read lifts the stop: survived. The commit claims the contrary.
- `part_final_again`: "both lists" means nothing to a newcomer, whose step 2 above says "write the two results nobody has written yet".

**F7. Fix before merge, in the landing commit's message.** 75fb85324 and 8b69786df name no invariant. Touched: AR-3 (a key has its default and its meaning when absent) and AR-25 (a stop has a move); both hold.

## Replacement texts

| where | now | new |
|---|---|---|
| `story_report`, `knowledge`, after "a wish for this story only is no row." | | `When an answer wants a lifted stop back in every story, end its row instead: {"stale": "<the KN-<n> of that row above>", "why": "<what they said>", "source": "answer:%(task_id)s/<n>"}.` |
| `story_sources`, after "change only the rows their words touch." | | ``When a row of project knowledge above lifts the stop after this step (`stops.story_sources`), and the request or an answer in it asks to look here all the same, ask before you end, if the end of this brief tells how: say what you recorded and where it stands, and offer to go on or to change it.`` |
| `story_plan`, after the same words | | the same with `stops.story_plan` |
| `part_check_return` | "the record says what was done. Load `checks,tests,...` first: `tests` and `cases` name the files, `runs` the commands, the stand and the build." | ``the record says what was done, and no other part follows. Load `requirements,checks,tests,cases,runs,results,links,evidence,reds,bugs,findings,delivery` first: `tests` and `cases` name the files, `runs` the commands, `runs` and `evidence` the stand and the build. Of the files named under Your craft read those on what you repair.`` |
| `part_answer_list`, `story_test` | "load `checks,tests,...` first, for what was done stands there." | ``no other part follows; load `requirements,checks,tests,cases,runs,results,links,evidence,reds,bugs,findings,delivery` first, for what was done stands there, and of the files named under Your craft read those on what an answer changes.`` |
| `part_final_again`, `story_report` | "Bring the report, both lists and" | `Bring the report, the two results of step 2 (they are written already) and` |
| `record-schema.yaml`, `evidence.stand` | "the stand's name; or none and why" | `for a look by hand: the stand's name, and how to bring it up when this work did; or none and why` |
| `START.md`; `craft-pages.yaml`, `qa-story` | "after the sources and after the check plan:" | `after the sources and after the check plan, unless they lifted a stop for good:` |
| `docs/story.md` | "To get the stop back, say so in a request: only a new answer of yours ends that row." | `To get the stop back, say so in a request: on an answer of yours that row ends, and the next story stops again. For one story alone, ask for the look in its request: the step puts it to you as a question.` |
| `docs/knowledge.md` | "Two exceptions: ... and `areas.<name>` is refused unless" | ``Three exceptions: `secret_patterns.<name>` is refused with any source, and `areas.<name>` and `stops.<name>` are refused unless`` |

```diff
--- a/factory/tools/free/back_test.go
+++ b/factory/tools/free/back_test.go
@@ -47 +47 @@
-			holdsAll(t, out, []string{"to a subagent with a fresh context"})
+			holdsAll(t, out, []string{"Give this brief file to a subagent with a fresh context"})
--- a/factory/tools/free/story_walk_test.go
+++ b/factory/tools/free/story_walk_test.go
@@ func (w *walker) owes
-	holdsAll(w.t, out+brief, []string{lacks})
+	holdsAll(w.t, out+brief, []string{lacks, "This step goes on from work of the stage"}) // the worker that lives
--- a/factory/tools/free/stop_test.go
+++ b/factory/tools/free/stop_test.go
@@ TestStopLiftedByTheirWord, at the end of the loop
+		testpkg.Must(t, os.WriteFile(filepath.Join(r.s.Work, "knowledge.yaml"), []byte("{"), 0o600))
+		if knowledge.StopLifted(r.s, step) {
+			t.Error("a store that cannot be read lifts the stop")
+		}
```

All of it, no product code line among them, in one clone: gofmt clean; `./tools/pages_check`, `rows`, `host_adapter`, `record` ok; `./tools/free -run "TestShippedStoryWalk|TestCheckReturn|TestStop"` ok. Inputs traced: a stop taken back (the row ends), a look asked for under a lifted stop, a returned step with a question and a gate's return. The two survivors were not mutated again: the three runs were spent.

## The three fresh briefs, written by the walk

| brief | verdict |
|---|---|
| 17, the tester after the check | fits, with F3 and F4. The end forbids testing again and says that what stands above is how it was done; files, commands, stand and build are found through the record |
| 21, the tester after the final list | fits, with F3. The same ban stands there |
| 22, the report after it | fits, with F6. It names its page and the old `save.json` |

## Spot-checks

- Doors, run on the shipped story: return after the check, fresh; a question inside it and its answer, the living worker; the gate's return inside it, the living worker; the report, fresh; the tester after the list and the report after it, fresh. After a cut only the report, the one step with a file of its own, is handed again: to the living worker (read, not run).
- A returned step that is the one just before: none, the checkers always stand between. The free request: `st.Flow == ""` comes first, doors as they were.
- The lifted stop, run through `next`: with a gate's debt left it is carried and the walk goes on; a blocking question beside it still parks; a stop already open when the word is stored stays open.
- `story_report`'s row as written passes the gate and is saved: both keys stored, both stops lifted in the next story.
- Refused: a page as the source; `off`. A row edited by hand to a page source, or to `off`, lifts nothing. Store broken while the story runs: the stop opens.

## Probes

`mutate_once.py`, clean clone, status empty after each; control green.

1. `next.go`, `door`: the step condition always true. `TestShippedStoryWalk`: `outcome: killed`.
2. `next.go`, `door`: `st.Flow == ""` alone. `TestShippedStoryWalk`: `outcome: survived` (F6).
3. `knowledge.go`, `StopLifted`: `err != nil || ok`. `TestStopLiftedByTheirWord`: `outcome: survived` (F6).

## Trail

- Read: the six commits (`factory/` alone of the first range), part A's A7 and F1, D-163CWD, `next.go`, `flow.go`, `stop.go`, `back.go`, `keys.go`; parts of `knowledge.go`, `save.go`, `run.go`, `ask.go`; `record-schema.yaml`, story.md, knowledge.md; briefs 17, 21, 22.
- Two scratch tests on clones: stories in a row in one project, a look asked for, a broken store.
- Not run: the whole `./tools/free`, clone, product_docs (the Lead's word at 13bc82ab7). Part C was not read again.
