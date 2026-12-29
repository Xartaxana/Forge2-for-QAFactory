# Review: the critics judge test runs, not test names (t-11654CWD, on w/t-11650CWD at 75d8263a9)

**w/t-11650CWD: blocker -- T1 lets a grid stay for the very reason that kept it in the sixth pass and is not reached when the person's answers change the plan; T4 contradicts step 5 of the same brief.** failure_class: spec. Blocking: F1, F2, F3. Before merge, not blocking: F4 to F8.

- T1 (plan reader): blocker -- F1, F2
- T2 (critic): fit -- it holds each run against the page itself, which joins places as steps
- T3 (second reading): fit_with_fixes -- F4
- T4 (last report turn): blocker -- F3
- story.md: fit_with_fixes -- F7

## Edges

- **K1: T1 no, T2 yes.** Walked by the words alone:

| grid | plan reader, T1 | finished-test critic, T2 |
|---|---|---|
| C21, 3 ways x 3 moments | Each way has add code of its own, each moment can be called a class. Read strictly 5 runs stay, read loosely 9 | "A fault is one test that walks these places, a step for each"; the moments share one expected result: join |
| D33, deactivated account x 3 pages | Each page has its own error handling: all 3 stay, though the judge cuts all 3 | One test, three steps; or left out, naming the API test (D3): join or drop |
| D36, card and book page x at once and late | Ways and moments stay as in C21. It never met this reader: `story_test` wrote CHK-48 | Join: one test walks both places |

- **K2: no.** T1 is too wide and too narrow. It keeps a run for "work of its own" or "the class", while the page makes the place a step and the class data of the same test. It gives no ground to a browser the project asks for, nor to the page's exceptions for a bug. A role the product tells apart and a boundary's second side do survive, the latter as a run where the page wants data. T2 agrees with all three rules.
- **K3: cheap, but homeless and partly double.** One row. A join already owes a `Plan changed:` row (step 3), so a changed name is told twice. The new row has no opening words, and no brief names it; the critic is sent to `Plan changed:` rows. F1 puts the count there, or into the closing row.
- **K4: not paid.** The branch adds 389, 134, 139 and 137 characters (exact, code points of the four `text` fields against origin/main), 799 in all. Cuts C1 to C11 are below. With all texts of this file the entries stand against main at: plan reader +298, critic +87, `part_check_again` +135 (its brief carries the critic's entry too: +222), last report turn +148; outside the four, `story_plan` +17 and `part_check_return` +73. The report brief as a whole falls by 37, since C11 cuts 185 from `performer` of `story_report`, which the same brief carries. In the four entries I found no more that is said twice; the rest of the debt is the Lead's to accept.
- **K5: no.** See F3. For an assumption, T4 is also too wide: "every question the report still names as open" breaks step 5's limit of ten entries.
- **K6: yes, both new sentences are true**, also after F1 to F4. One effect is missing: F7.
- **K7:** `performer` of `story_plan` makes the grids and is not told to count runs: F6. `part_check_return` lets a repair add tests with no word on joining: F5. `story_test`, its `part_answer_list` and the second tester: none needed (the counts did not grow after the last answers, 76 and 92). Free request: none needed (32 runs on 31 places; its entries hold no sentence on judging new tests, search `how many|join|new test`, control `questions_open` hits; its `part_final_again` already says `questions_open` is what is open now).

## Findings

1. **F1, blocks.** `performer` of `story_plan_check`, step 2. T1 sets a second, weaker measure beside the page. Input: C21. The critic of story-1 kept it because "places and recovery moments are separate handlers" (FND-153); story-2's kept 44 names as "one value or place each with its own work" (FND-136). Both answers satisfy T1 as written. By the judge's table the page's own measure gives about 46 and 53 runs, the pass line; "own work or class" gives about 59 and 72. The commit's "one rule one home -- kept" is not so for T1.
2. **F2, blocks.** Same entry, the paragraph on answers. C21 grew from 3 runs to 9 in the reader's second turn: CHK-27 (three places) was replaced by CHK-41 (three places x three moments), both rows of `story_plan_check`, after answer 4 asked for "a reload or the next visit". That turn is told "change only the rows their words touch" and to go on from there, so step 2 is not walked again. The judge counts 16 of story-1's 19 added runs from these answers.
3. **F3, blocks.** `part_final_again` of `story_report`. The cause is not a lost entry. Step 5 of the same brief says a question put to the person before the report and left undecided "is no entry", so the empty list obeyed it. In both stories the list put to the person (questions 8 and 7) holds one item, the build's name; the guest cart was never in it and has no "number" to keep. T4 now orders the opposite with no word on step 5 and no number to give. Asking again is no danger: `openList` asks once a stage.
   **Left over:** a story whose first report leaves nothing to ask never gets this turn, and closes with an empty list beside an open question. Text cannot mend it: an entry there would be asked again. Proposed node, id and executor from the Lead: `questions_open` takes an entry marked as already asked, `openEntries` (`factory/tools/free/ask.go`) skips it, status and dashboard show it.
4. **F4.** `part_check_again`, step 4 sends back only what changes a result, a bug or the verdict. A surplus run changes none, so T3's question has no road for its answer.
5. **F5.** `part_check_return`: five of story-2's surplus runs came in the return (judge, B6).
6. **F6.** `performer` of `story_plan`: joining at the source is cheaper than in the second reading.
7. **F7.** `factory/docs/story.md`, end of "The check, the return and the second reading": the person now sees undecided questions in the closing lines and no page says so. After "both by fresh subagents." add: `A question you left open before the report then joins the open questions the request closes with; you are not asked it again.`
8. **F8.** The spec and the commit give no harness answer and no `otherwise:` line, which forge/project/ROLES.md asks of a factory node. Ready lines: `harness: words of briefs only; they name no program and work on any harness.` `otherwise: a run apart for a reason nobody named stays by a line of the page or for who asked for it; a question with any reply that settles nothing is left open.`

## Standing lines

- class completeness: walked the plan (first turn, turn after answers), the tests, the return, its reading, the last answers, the report (first and last turn), a free request; left over: the node under F3
- project differs: answered; true for T2, for T1 only with F1 (as written T1 has no "who asked for it")
- free agent: answered, no worse; a free request is untouched
- one road: fit -- no language, runner or project is named; one brief for all
- otherwise: tried a browser grid (T1 drops it, F1 mends), a reply "no decision" and going on without (F3 covers both), a surplus run found last (no road, F4)
- variety: fit with F1 -- no code reads the words, nothing stops a stage
- DUPLICATION AND CONSISTENCY: T1 restates How many tests with another measure (F1)
- CODE QUALITY: none -- no code. Tests (Q5): none -- no test changed. Ratchets: none seen; the branch has no pull request, so no CI run was there to read
- hygiene: LF kept in both files; docs line present, its page read: F7
- probe: none -- texts only, no new behaviour in code
- replacement texts: F1 to F8, C1 to C11 re-read in place; not re-read: none. F1 to F6 and C1 to C11 were put into a scratch copy, each old passage found exactly once in its entry, and `./tools/rows` passed there. F1 traced on C21, D33, a role, a browser, a boundary, a bug that blocks the use; F3 on an undecided reply, going on without, an assumption

## Replacement texts

Each replaces the passage as it stands on the branch, in the `text` of the entry named (decoded; in the file quotes and line ends are escaped). The number is the change in characters.

**F1** `performer story_plan_check` (+16)
old:
```
Judge the runs, not the names: where one name makes several (places by faults, roles, moments, values), each run names the work of its own in the product, or the class, that it alone tries; one that can name neither becomes a step or a value of a run that stays. Where the list held such a name, one `findings` row says how many runs it held and holds now, and what keeps each that stays.
```
new:
```
Judge the runs, not the names. Where one name makes several, a place is a step and a value is data of one run, also when each has work or a class of its own; a run apart stays by a line of that page, or of the page it sends to on values and roles, or for who asked for it. The `Plan changed:` row, or your closing row when nothing changed, says how many runs the name held and holds, and what keeps each.
```

**F2** `performer story_plan_check` (+70)
old:
```
When they change the plan, change only the rows their words touch; what they asked for needs no `Plan changed:` row.
```
new:
```
When they change the plan, change only the rows their words touch; what they asked for needs no `Plan changed:` row. A place, a fault or a moment they add is judged by runs as in step 2.
```

**F4** `part_check_again` (+108)
old:
```
What you cannot decide is said without `send_back`; the report names it as open.
```
new:
```
A test or a run that only joins another goes back when something else does; else your closing row names it. What you cannot decide is said without `send_back`; the report names it as open.
```

**F3** `part_final_again story_report` (+48)
old:
```
What stays open keeps its "number" in `questions_open`, also when the reply left it undecided and an assumption stands for it meanwhile: every question the report still names as open is there; nobody is asked again.
```
new:
```
What stays open keeps its "number" in `questions_open`; nobody is asked again, so a question put to the person before the report and left open, which step 5 kept out, is now an entry too, with the next free number, also when an assumption stands for it meanwhile.
```

**F5** `part_check_return` (+73)
old:
```
An assert that finds no place there keeps its test: say so.
```
new:
```
An assert that finds no place there keeps its test: say so. A test you add is first tried as a step or a value of one that is there.
```

**F6** `performer story_plan` (+17)
old:
```
by How many tests of your page on automation, its rule on waits too:
```
new:
```
by How many tests of your page on automation, counted in runs, its rule on waits too:
```

**C1** `performer story_plan_check` (+0)
old:
```
Then five questions more:
```
new:
```
Then four questions more:
```

**C2** `performer story_plan_check` (-69)
old:
```
- Does a requirement on an assumption have its check like any other?
```
new:
```
(nothing)
```

**C3** `performer story_plan_check` (+27)
old:
```
What to automate of `%(task)s/pages/automate.md`, a requirement on an assumption like any other: an `auto`
```
new:
```
What to automate of `%(task)s/pages/automate.md`; a requirement on an assumption has its check and its mode like any other. An `auto`
```

**C4** `performer story_plan_check` (-59)
old:
```
 and says what stood there, what stands now and why; it is for the later steps, and the person is not shown it.
```
new:
```
 and says what stood there, what stands now and why.
```

**C5** `performer critic` (-47)
old:
```
A second value of a class already tried is no gap when it is missing; a class nobody tried is one, and so is a value the check names that no parameter, assert or evidence takes.
```
new:
```
A value the check names that no parameter, assert or evidence takes is a gap too; a second value of a class already tried is none.
```

**C6** `part_check_again` (-65)
old:
```
You read evidence and files; you do not test the product, and the second tester does not look again, so a finding of the second tester is judged by the new evidence.
```
new:
```
The second tester does not look again: a finding of the second tester is judged by the new evidence.
```

**C7** `part_check_again` (-47)
old:
```
 Files of yours stand under `%(task)s/checks/`.
```
new:
```
(nothing)
```

**C8** `part_final_again story_report` (-37)
old:
```
 in line, and print the requirements anew over their file, last of all; `%(task)s/save.json` is whole,
```
new:
```
 in line, with step 6 last of all; `%(task)s/save.json` is whole,
```

**C9** `performer story_plan_check` (-52)
old:
```
The next step gets nothing from you but the record. Write rows
```
new:
```
Write rows
```

**C10** `performer story_plan_check` (-24)
old:
```
 With none, ask nothing. With no way
```
new:
```
 With no way
```

**C11** `performer story_report` (-185)
old:
```
 Every row you add to bugs or reds, also after this step was given back, changes the chain: load it again and bring the report, the verdict and save.json in line with it before you end.
```
new:
```
(nothing)
```

C2 removes the whole line with its line end; C3 carries its content.

What each cut rests on: C2 and C3, the same thing asked twice; C4, step 5 and the critic's brief say it; C5, the sentence before it asks for untried classes; C6, the critic's opening lines say he does not test; C7, question 3 names the folder; C8 and C11, step 6 of the report brief orders the same print and comparison; C9, the entry's first lines say the tester works from the rows alone; C10, step 4 says to invent nothing.

## Trail

- Read whole: the spec, the judge's file, `automate.md`, `story.md`, the four entries, `performer` of `story_report`, `part_check_return`, `part_answer_list` of `story_test`. In part: `factory/RULES.md` (start load, Universality), `forge/FACTORY.md`, `test-code.md` (values, roles, placing asserts), `check-selection.md` (self-check), `free-stages.yaml` (pages of the steps), `ask.go`, `run.go`, `state.go`, `dashboard/testing.go` (readers of `questions_open`).
- The stories' folders, by script: `save.json` (`questions_open` is `[]` in both; 9 and 6 `answers`), the questions and replies, rows CHK-27, 41, 47 of story-1 and CHK-39, 44, 48 of story-2, FND-136 and 153, the last report briefs (both hold "is no entry" and `keeps its "number"`), `out/questions.md` (both name the guest cart as open).
- `go -C factory test -count=1 ./tools/rows` in the worktree: `ok  	factory/tools/rows	2.963s`; in the scratch copy with the texts: `ok  	factory/tools/rows	5.623s`. `./tools/free` was not run.
- `git status --porcelain` of the worktree before and after: nothing printed.
