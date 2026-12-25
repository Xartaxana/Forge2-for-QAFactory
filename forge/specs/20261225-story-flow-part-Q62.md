# Story flow, part Q62: the way out of ruling Q51's refusal

Task t-11062EEQ, designer's draft for a plan critic. Rulings: Q51 and Q62, section 13 of the seams file at 66e8463d. Code read: `/home/user/wt/q51`, head 4d33942c; every path below is under its `factory/`. Nothing was run (no shell); a line marked `by reading` rests on the code's text alone.

manifest-skip: designer -- this file is the draft itself

## Revision r1

After the plan review `forge/specs/reviews/20261225-Q62-plan.md`. Finding -> change -> section.

- B1 -> a dropped group is not asked at its own gate; `stepWorked` is true for it -> N2 (owns, `storyProblems`, test), Input E, the review's table, sections 4 and 5
- B2 -> a withdrawn row stays named unless its replacement is this group's -> N2 (`withdrawn`, the refusal's line, test), the review's table
- B3 -> `written` is the record as stored -> N1 (`admit`), N2 (`corrected`, test), Input G, the review's table, section 4
- F1 -> step 2 and R1 -> N1, the review's table
- F2 -> the order `goOn`, savers, claim -> N5
- F3 -> stops after a refusal already given -> section 6, question 3
- F4 -> `stopped` or `dead_end` -> N6
- F5 -> the name `byOwner` -> N2
- F6 -> the test row is deleted -> N2
- F7 -> a check that names REQ-1 in `from` -> N3 (test), section 4
- F8 -> the last clause at the last stage only -> N2 (the refusal's line), N4
- Lead's decisions on questions 1, 2, 4 -> section 6

## Revision r2

After the re-review `forge/specs/reviews/20261225-Q62-plan-r2.md`: G1 -> N2 (`groupsOf`, test), Input E, section 4; G2 -> sections 4 and 5.

## 1. What is built

Words used here. A group is **open** while a live, non-empty `checks` row has it in `check_group` (`all` when the field is absent). "The refusal" is the report's last exit check naming a needed row of an open group. A row **answers** a group when the last exit check counts it for that group.

1. Need: only open groups are asked for rows. A group that is no longer open needs nothing and is named to the person.
2. Carrier: a draft row may hold `for_group` (the group it answers) and `replaces` (the withdrawn row it stands for). Any step from the grouped stage on may write such a row, the report's step included.
3. Stop: at the refusal, a stop runs the savers first and leaves `unfinished.md` with the refusal's lines and no delivery verdict.

variety: none -- the only project values read are group words, kept as written and compared for equality; no list of words is held.

Direction of error, per rule:

| Rule | Errs toward | What limits it |
|---|---|---|
| 1 | `done`: an agent can withdraw a check to be let through (possible today for a group with no rows left, input D) | the end print and the report's brief name every such group, and say when no words of the person stand behind it |
| 2 | counting a row for the group it names although another step wrote it | the add refuses a group that is not open and a section the group does not need; a load shows `stage` (the writer) beside `for_group` |
| 3 | saving something of a request that did not finish | its own file, its own row, no verdict |

Invariants of `factory/RULES.md` touched, with the check the change must pass:

- Contracts between code and roles (a required field has a command that writes it): `for_group` and `replaces` go through `factory record add` and `revise`; checked by the CLI row in N1.
- Every choice has an otherwise: table in section 4.
- One action, one way: one reader of a row's owner (`Item.Owner`), one of open groups (`Story.OpenGroups`); checked by grep: `check_group` is read in no Go file but `tools/record/answers.go` (tests apart).
- Every state has a way out: `unfinished` is part of `stopped`, which is closed; no new state.
- One artifact, one writer: code never edits `save.json` or the answer file; it writes `unfinished.md`.

project differs: `n/a -- package-internal` (record fields, a file in the request's own folder). A project's group words are kept as they are.
free agent: no worse. The refusal gets a move at every step, and a stop keeps the work. A free request gets nothing new and loses nothing: `for_group` and the refusal exist only where a story's record does.
Harness: no profile is read; the node works on a harness no package file names.

## 2. Nodes

Build order N1, N2, N3, N4, N5, N6. N1 owns `tools/record` and `cmd/factory` tests; N2 to N5 share `tools/free` and go to one builder; N6 is `tools/dashboard`. Test tables are strongest first.

### N1. The carrier (`tools/record`)

owns: `tools/record/answers.go` (new), `story.go`, `edit.go`, `fields.go`, `history.go`, `answers_test.go` (new), `cmd/factory/record_cli_test.go`

**Fields.**

- `story.go::Draft` gains `ForGroup string json:"for_group,omitempty"` and `Replaces string json:"replaces,omitempty"`. Its comment ("no ... launch group ... can come from an add packet") is rewritten: a packet may name the group a row answers; the writer's stage and group still come from the step.
- `story.go::Item` gains `ForStage string json:"for_stage,omitempty"`, set by code only.
- `Replaces` is input only. `edit.go::append` moves it into `Supersedes` and clears it, so a stored row has one field for "stands in place of", and `Live`, `checkLinks`, `rowIndex.replaced` and `corrected` read it as they do today. A stored row with `replaces` filled is refused at a load.

**`answers.go`**, the one home:

- `func CheckGroup(check Item) string`: `check_group`, or `all`. `free/story.go::groupOf` is deleted and its callers use this.
- `func (d Story) OpenGroups() []string`: the groups of the live, non-empty checks, in order of first appearance; nil when there are none.
- `func (row Item) Owner() (stage, group string)`: `ForStage, ForGroup` when `ForGroup` is set, else `Stage, Group`.
- `func (v validation) answer(row *Item) error`: called by `append` before `body`, for a write only. In this order:
  1. `replaces` set: the row must exist, be `stale`, be of the same section, not be the factory's and not be replaced already.
  2. `replaces` names a row whose `Owner` has a non-empty group, other than the step in flight's own, that is open, and `for_group` is absent: refused (text R6).
  3. `for_group` absent: done, the row is the step's own.
  4. `ForStage` is the last stage of the route, up to and including the writer's, with `GroupsMax > 0`. None: refused (R3).
  5. `for_group` not in `OpenGroups()`: refused (R1). The section not in that stage's `Required`: refused (R2).
  6. `ForStage` and `for_group` equal the writer's own stage and group: both are cleared; the row is a plain one.

**Changed functions.**

- `fields.go::body`: for a row with `ForGroup` the section must be in `Required` of `ForStage`, in place of the writer's own leaves; and `ForStage` must be a grouped stage of the route. This part is judged at a load too. Whether the group is open is judged at the write only: a later withdrawal must not make a record unreadable (the principle of Q56, A3).
- `history.go::admit`: the key is `row.Owner()` plus the section. An empty word and a live row of one `Owner()` and section are refused together whoever wrote them, with today's text. A row that is the group's by the revision chain alone is not seen here; `corrected` (N2) settles that pair.
- `edit.go::Revise`: a draft with `replaces` is refused (R7: `--id` already names the row). A draft with no `for_group` takes that of the row it revises, without step 5's open-group test.
- `edit.go`: the words `source revised: ` become a constant, read by N3.

**Refusals**, each behind today's `refused: row <n>: `. The supplied word is never echoed.

| Id | Text |
|---|---|
| R1 | `for_group: no live check is planned for this group; open groups: a, c; name one of them, or leave for_group out, and replaces with it if that row is of this group` (with none open: `open groups: none; leave for_group out, and replaces with it if that row is of this group`) |
| R2 | `for_group: a group of the stage tests needs no findings row; it needs cases, tests, links, runs, results, evidence; open groups: a, c; leave for_group out` |
| R3 | `for_group: no stage with groups comes before this step; leave for_group out` |
| R4 | `replaces: name an existing row of this section` (unknown id, or another section) |
| R5 | live: `replaces: TST-1 is live; correct it with factory record revise --id TST-1`; already replaced: `replaces: CASE-1 was already written again as CASE-2; ` then, for a stale last row, `name CASE-2`, else `leave replaces out` |
| R6 | `replaces: CASE-1 is a row of the group a; name the group too: "for_group": "a"` |
| R7 | `replaces: --id already names the row this one replaces; leave replaces out` |

A factory row in `replaces` gets today's `errFactoryRow`.

test: `TestARowAnswersTheGroupItNames` (shipped tables, groups a and b planned and written by `tests`, step `reds`)

| Row | Act | Expected |
|---|---|---|
| not open | b's check staled; add `cases` with `for_group` b | R1, names `a`, not b; nothing written |
| not needed | add `findings` with `for_group` a | R2 |
| input F | CHK-1 revised, CASE-1 stale; add `cases`, `for_group` a, `replaces` CASE-1 | CASE-n live, `stage` reds, `for_stage` tests, `for_group` a, `supersedes` CASE-1, no `replaces` stored |
| twice | the same add again | R5, already replaced |
| live row | `replaces` a live row | R5, live |
| no group | `replaces` CASE-1 without `for_group` | R6 |
| both words | add `cases` empty word with `for_group` a while a case of a is live | today's `revise the empty outcome or stale` text |
| still readable | after input F, a's last check staled; `Load` | no error |

test: CLI row in `record_cli_test.go`: a packet with `for_group` and `replaces` passes `factory record add`; `factory record load` shows both facts.

Check class: R1 to R7 shape and xref; owner data.

### N2. Need follows the plan (`tools/free/story_gate.go`)

owns: `tools/free/story_gate.go`, `story.go`, `story_brief.go`, `next.go`, `story_end_test.go`

- `groupNames` is deleted. `stageLeft` walks `d.OpenGroups()`. With none open it asks nothing, so a story with no check ever written, which leads `all`, is not asked at the report.
- `groupsOf` takes its names from `d.OpenGroups()` too. With none open it leads `all`, as built, but only while the stage has handed no group of another name (its `stage_start` rows, which it reads already). So a story whose every planned group was dropped in the grouped stage goes on to the next stage.
- `byOwner(d) Story` (new, small): a copy of the record in which each row's `Stage` and `Group` are its `Owner()`. It is the only place where `free` applies the name a row carries.
- `corrected` starts from `byOwner(d)` in place of `d`; `written` stays the record as stored: an empty word beside a live row of the group gets back its writer's label. The chain test changes to: a row with no `ForGroup` whose `Supersedes` is the group's own is read as the group's. A row that names a group answers that group alone. The loop for finding N1 stays as it is.
- `storyProblems` passes `byOwner(d)` to `Check`, so a row tests/b writes for a is not counted for b at b's own gate.
- `storyProblems` asks nothing of a group in flight that some `checks` row of any state carries and `OpenGroups` lacks (N3's own test, one function). A group nobody planned (`all`) is still asked. `next.go::stepWorked` is true for such a group, or the brief is handed once more.
- `withdrawn` leaves out a stale row only when the row that replaces it is read as this group's. The refusal's `replaces` clause takes only an id that no row replaces; with none it is left out.

So there is one reading: `Owner()` says what a row names, `corrected` adds the revision chain of findings F1 and N1. `replaces` needs no reading of its own, because it is stored as `Supersedes`.

**The refusal's line** (`way` becomes a function of the group and the withdrawn ids). For input F with nothing written again:

`tests a: Each required section needs a live row from this stage or a declared empty outcome. cases (withdrawn: CASE-1); way out: write it again for this group: factory record add, the row with "for_group": "a" and "replaces": "CASE-1"; or, when the group is dropped or its check no longer holds, withdraw its check: factory record stale, with the person's own words as the reason if they dropped it; if neither can be done, give the verdict "not decided" and say in the answer that this row is missing`

With several withdrawn rows the first that no row replaces is put in `replaces`. With none, ` and "replaces": ...` is left out. The last clause (`; if neither can be done, ...`) is added at the last stage only.

test: rows added to `TestStoryEndReadsEveryGroup` and `TestStoryEndAfterAChangeAtReds`

| Row | Expected |
|---|---|
| F: reds withdraws FND-1, adds a finding with `for_group` a, `replaces` FND-1 | `done`, no return |
| F, written at the report's step after the return, the check still live | `done`, one return |
| the row written for a at tests/b, and b leaves none of its own | b's gate refuses `findings` |
| E: check and row of b staled | `done` |
| E at tests/b: b's check staled by b's own step | `done`, no return |
| the only group a, its check staled by a's own step | `done`, no return, `all` not handed |
| Mine 2: reds revises TST-1 plainly, then adds the empty word with `for_group` a | `done` |
| Mine 1: a's TST-1 staled, written again with `for_group` b by mistake | a refused, TST-1 named, no `replaces` clause |
| F, then the new row withdrawn | refused, names the new row alone |
| the group never led (c), rows added with `for_group` c | `done` |

The existing row `stale with its check` of `TestStoryEndReadsEveryGroup` asserts a refusal that rule 1 ends: the row is deleted; E in `TestStoryEndAfterAChangeAtReds` holds its behaviour. The rows `stale`, `never led`, A, C, D, `the correction withdrawn` and the four rows of finding N1 stay unedited: D's `factory record stale` still stands in the new line.

Check class: presence; owner data.

### N3. Naming a group that is no longer open (`tools/free/story_dropped.go`, new)

owns: `tools/free/story_dropped.go`, `story_dropped_test.go` (new), `story_brief.go`, `state.go`, `data/assignments.yaml`, the brief goldens the row touches

`func dropped(d storyrecord.Story, said []saidWords, label string) []string`: one line per group word that some `checks` row of any state carries and `OpenGroups` lacks. A group nobody planned (`all` with no check row) has no line.

**Where the person's words are read from.** Every withdrawn row keeps the `--reason` of `factory record stale` in `why`; that is the only text tied to the check. It is the person's when it stands, whole and at word borders, whitespace joined, inside something the person said in this request. `said` holds exactly two kinds:

- every reply to a question: `questionsOf(...).Replies` (the files behind the record's `questions` rows);
- `words` of every `resumed` row of `stages.jsonl` (a `retry` at a dead end, a `go_on` at a ceiling).

Both exist today; no new store. The request's text is left out: a stage's plain reason ("out of scope") could stand in it by chance. This is an equality test on stored text; no wording is judged. A reason too short to tell (`no`, `b`) can still match by chance; the line then shows that word itself, so the reader sees it.

For a group with several withdrawn checks, equal lines are joined and different ones all printed. In this order, first match:

| Case | Line |
|---|---|
| the reason is in `said` | `dropped from the plan: tests b -- the person: "<reason>"` |
| the check went with the row it rests on: a row of its `from` is stale for the same `why`, or `why` is `source revised: <that row>` | `not in the plan any more: tests b -- its check CHK-2 was withdrawn with REQ-1; nobody dropped the group` |
| the check's revision chain ends in a check of another group | `moved in the plan: tests a -- its check CHK-1 is now CHK-3 of the group c` |
| any other reason | `dropped from the plan: tests b -- no words of the person in the record; the reason given: "<reason>"` |

Words first: when the person drops a requirement in their own words, the cascade carries that reason to the check, and the group is theirs.

**Where it is printed**, each line through `knowledge.OneLine`:

- the report's brief, only when there is a line: new row `part_dropped` in `assignments.yaml`, after `part_story`: `## Groups the plan no longer holds\n\n%(groups)s\n\nName each of them in the answer, with these words as they stand. What it was to check is not proven.`
- `state.go::view`, at every end of a story, after `stoppedNote`. So a group dropped inside the report's own step, after its brief was made, is still named, by code.

No gate asks the report for these words: an honest story must not stop over a sentence, and the print does not depend on the agent.

**One clause of a brief.** In `part_story`, after `--reason "<why>"`: `, in the person's own words when they dropped it`. Without it a performer is not told to quote. This changes the text of every story brief: question 2.

test: `TestDroppedGroupIsNamed`

| Row | Expected |
|---|---|
| E: `retry` with the words "drop group b, we ship without it"; b's check staled with "drop group b" | end print `the person: "drop group b"`; `done` |
| the same by a reply to a question, before the report | the report's brief holds the line |
| no words | `no words of the person in the record; the reason given: "out of scope"` |
| REQ-1 revised, a check that names REQ-1 in `from` gone with it | the `nobody dropped the group` line |
| no group dropped | brief and print hold no new line |

### N4. The step that can repair it sees it (`story_gate.go::storyExit`)

owns: with N2

At a stage that is not the last, `storyExit` adds to `r.seen` (the existing block `Seen, not owed:`, printed by `factory exit check` and in a return):

- the lines of `groupsLeft` for open groups: all of them at a stage after the grouped one; inside the grouped stage, only groups with a gate row, since the rest are still to be led. The clause on the verdict "not decided" is not in them: the last clause is added at the last stage only;
- N3's `nobody dropped the group` lines, each followed by `; if it still stands, add its check again: factory record add`.

Nothing is owed there and no gate is run again, so Q51's sentence holds. It matters because `reds` can run a test and write a check, and the report's step can only write rows. With nothing withdrawn, nothing is printed. A step that skips `exit check` still has the way out at the report (N1 lets that step write the row).

test: input F at reds before the case is written again: `exit check` prints CASE-1's line under `Seen, not owed:` and exits 0; at tests/a with b not led: no line about b.

### N5. A stop at the refusal saves (`tools/free`)

owns: `story_gate.go::storyLeft`, `run.go`, `free.go::endRequest`, `endRow`, `save.go`, `state.go::view`, `data/assignments.yaml` (`part_unfinished`), `story_end_test.go`

- `storyLeft`: at the last stage it calls `groupsLeft()` itself (also right after a cut, when `overGate` took the problems from the gate row). A non-empty result goes through `deadAsk` into the row deadEnd writes, as `unmet: [lines]`. This field alone marks "this refusal"; no text is searched.
- `run.go::deadEnd`: its test for "stops with no question" becomes a named function that `storyLeft` also calls. When it holds and `unmet` is not empty, `storyLeft` calls `saveUnfinished` before `deadEnd` writes `stopped`: a closed request takes no write.
- `free.go::endRequest`: for a `dead_end` row with `unmet`, after `again` holds: `goOn`, then `saveUnfinished` (on a runner it makes), then the claim. The savers end the request in the journal, which then takes no mark of the chat that stops it. `endRow` copies `unmet` into the `stopped` row.
- `save.go::saveUnfinished(lines []string) error`:
  1. nothing to do when a `saved` row with `unfinished` stands after the last `gate` row;
  2. writes `unfinished.md` in the request's folder;
  3. runs `r.save()`: the knowledge rows and the path line of `save.json`, as at `done`;
  4. appends `{"kind": "saved", "unfinished": lines}`.
- A saver that fails never holds the stop: its error becomes one `save_note` row (`what`: `unfinished report`) and the stop goes on.
- `run.go::saveOnce` counts only a `saved` row without `unfinished`, so a request that does reach `done` later saves its final report.

`unfinished.md`, from the new row `part_unfinished`, each problem on one line and masked:

```
# Unfinished report

The request stopped before its report passed the last check, so it gives no delivery verdict.

Not met:
- %(problems)s

%(dropped)s
What the report stage had written: %(answer)s. It is a draft; a delivery word in it does not hold.
The record: %(task)s/record.yaml
```

`%(dropped)s` is N3's lines or empty. `%(answer)s` is the `answer` of `save.json`, or `no file` when it names none or cannot be read.

`view` for a `stopped` row with `unmet` prints, in place of the `answer:` line:

```
unfinished: tests a: ... cases (withdrawn: CASE-1); way out: ...
unfinished report, no delivery verdict: .light-factory/free/<id>/unfinished.md
draft of the answer: <answer of save.json>
```

`stopped at: test report` stands above it as today. So the answer names the group and the row.

test: `TestStopAtTheRefusalSaves` (FND-1 of a withdrawn, nothing written again, `save.json` with one knowledge row and the verdict `ready`)

| Row | Expected |
|---|---|
| night | `stopped`; one `saved` row with `unfinished`; one path line; the knowledge row written; `unfinished.md` holds `tests a` and FND-1 and not `ready`; `status` prints the `unfinished:` line |
| comparison | the same |
| live, `resume --choice stop` | the same, and no `save_note` of the kind `path` |
| live, `retry`, the row written for a | `done`, one `saved` row without `unfinished` |
| `saved` with `unfinished` left by a cut stop, then `retry` to `done` | a second `saved` row; one path line |
| `save.json` gone before the stop | `stopped`, `save_note`, `unfinished.md` there |
| a stop at another dead end of the report (no `verdict`) | as built: nothing saved (question 3) |

### N6. The page shows no verdict of an unfinished report (`tools/dashboard`)

owns: `tools/dashboard/testing.go::verdict`, its text table, `testing_test.go`

When the request's last state row is `stopped` or `dead_end`, with `unmet`, the verdict cell shows a new text `unfinished, no verdict` in place of the word of `save.json`. The stage rows come from the page's present reader of them. Without this node the page would show `ready` for an unfinished report, against rule 3.

test: `save.json` with `ready` and a `stopped` or a `dead_end` row with `unmet`: the cell shows the new text; the same without `unmet`: `ready`.

## 3. The play

Shipped tables: a group of `tests` needs `cases`, `tests`, `links`, `runs`, `results`, `evidence`. The groups' gates have passed before the act. "Reads" is what `stageLeft` sees at the report.

### Input A
One group a; reds revises its only `tests` row.
- Writes: reds: TST-2, `stage` reds, `supersedes` TST-1.
- Reads: open: a. `corrected`: TST-1 is a's, so TST-2 is a's. `tests` filled.
- Outcome: `done`, as built. The carrier is not used.

### Input B
tests/b revises a's row.
- Writes: tests/b: TST-3, `stage` tests, `group` b, `supersedes` TST-1; and b's own rows.
- Reads: open: a, b. For a, TST-3 is a's by the chain; for b, it is b's by its own label. Both filled.
- Outcome: `done`, as built.

### Input C
Every check withdrawn, a's rows live.
- Writes: reds: `stale` CHK-1, reason "out of scope"; the cascade withdraws a's case. No new row.
- Reads: open: none. Nothing is asked, whether a's other rows are live or not.
- Outcome: `done`. Brief and end print: `dropped from the plan: tests a -- no words of the person in the record; the reason given: "out of scope"`. New against the build: the group is named, and it stays `done` when a's rows are withdrawn too.

### Input D
reds adds a check of group c.
- Writes: reds: CHK-2 with `check_group` c.
- Reads: open: a, c. c has no row: six lines, already seen at reds (N4).
- Outcome, first way: the check is withdrawn at reds or in the report's returned step; open: a; `done`; c is named as dropped.
- Outcome, second way (new): the check is meant, and reds does its work and adds the six kinds with `for_group` c and no `replaces`; c is filled; `done`.
- With neither: the refusal; a stop saves (N5).

### Input E
The person drops group b; its check and test row are staled.
- Writes: the step in flight: `stale` CHK-2 with the person's words; the cascade withdraws b's case; `stale` TST-2. No new row.
- Reads: open: a. a is filled; b is not asked.
- Outcome when the step in flight is reds or the report's: `done`, no return; b's gate has passed before, and the last exit does not ask b.
- Outcome when it is b's own step, tests/b: its gate asks nothing of b (`storyProblems`), the step counts as worked (`stepWorked`), and the story goes on to `done`, no return. The same when b was the only open group: `all` is not led in its place.
- Named in both: `dropped from the plan: tests b -- the person: "<words>"`.
- If the words are not quoted: also `done`, with the `no words of the person` line.
- If only TST-2 is staled and the check stands: b is still open; refused; the line offers both ways. This is Q51's own case.

### Input F
reds revises CHK-1; the cascade stales a's case; reds writes the case again.
- Writes: reds: CHK-2 (group a, `supersedes` CHK-1); CASE-1 stale, `why` `source revised: CHK-1`; `exit check` shows CASE-1's line; then CASE-2: `stage` reds, `for_stage` tests, `for_group` a, `supersedes` CASE-1.
- Reads: open: a, by CHK-2. `Owner()` of CASE-2 is tests, a. `cases` filled; the other five kinds are live (by reading: `tests`, `links`, `runs`, `results` and `evidence` take no derived `from` to a check).
- Outcome: `done`, no return.
- If reds wrote CASE-2 with neither field (as today): the report's exit check refuses and names CASE-1. The report's step adds the row with `for_group` a, `replaces` CASE-1 and the same file; N1 admits `cases` there because group a needs it. `done` after one return. reds' unnamed CASE-2 stays live beside it, a double row; the step may withdraw it.
- If the draft names b, which is dropped: R1, `open groups: a`.

### Input G
a wrote TST-1 and TST-2; reds revises TST-1 into the empty word.
- Writes: reds: TST-3, `empty` `no_autotests_planned`, `supersedes` TST-1, no `for_group`.
- Reads: open: a. TST-3 is a's by the chain, but TST-2 is a live row of the section, so TST-3 gets its written label back. One live row, no empty word.
- Outcome: `done`, live and at night, as built.
- If TST-3 is written with `for_group` a: the record refuses it at once, because it names a beside the live TST-2 (`admit`). Without the field it is taken.

### Inputs of the plan review

Outcomes after the fixes. "Played": the critic's prototype with B1 to B3; "by reading": not run.

| Input | Outcome | How |
|---|---|---|
| E at tests/b: b's own step stales CHK-2 | b's gate asks nothing; `done` (was `dead_end`) | played without the `stepWorked` clause: one needless hand-out; with it none, by reading (B1) |
| Mine 1: a's TST-1 staled, written again with `for_group` b by mistake | a refused, and the line names TST-1; with no id free for `replaces`, that clause is left out | played; the clause by reading (B2) |
| Mine 2: reds revises TST-1 plainly, then adds the empty word with `for_group` a | both are stored; at the report the empty word gets back its writer's label; `done` (was `dead_end`) | played (B3) |
| Mine 3: a's launch withdrawn, its capture and result with it; the report's step writes all three by name | all admitted; `done` | played |
| Mine 4: `replaces` a row of the dropped group b, no `for_group` | b is not open, so no R6: taken as the step's own row | by reading (F1) |
| Mine 5: at tests/b, `replaces` the plan's stale CHK-2 | CHK-2 has no group of its own, so no R6: judged as the step's own row | by reading (F1) |
| F, named at the report, reds' unnamed CASE-2 beside it | admitted; `done` | played; the return itself by reading |
| G with `for_group` a | refused at the add; `done` without the field | played |

**Does an honest story still end at the refusal?** None was found in this play. A row that cannot be made again (the stand is gone) still has a word: a `results` row `not run` with `why`, or the section's empty word, each with `for_group`. What remains is a performer who takes neither way, and then the stop saves.

## 4. Pairs, empty and absent, otherwise

Pairs that can conflict:

| Pair | What happens |
|---|---|
| rule 1 and Q51: the check is dropped, its rows live | nothing is asked; the live rows stay in the record and the report may cite them; the group is named |
| rule 1 and the group's own gate: b is dropped while tests/b is in flight | the gate asks nothing of b, as the last exit does; input E |
| rule 1 and Q51: a check that names REQ-1 in `from` went by a cascade (REQ-1 revised), no new check | the group is not open, so not asked; shown at the step in flight (N4) and in the end print as `nobody dropped the group`. The report's form already lists the requirement as not proven, having no result. Question 1 |
| the same, and the check is written again with the group | the group is open; its withdrawn rows are asked; as input F |
| the check is revised into another group (a to c) | a is `moved`; c is open and asked. a's withdrawn rows: `for_group` c with `replaces`; a's live rows: `revise` with `for_group` c |
| rule 2 and `admit` | one key, the owner; input G's last line. A live row that is the group's by the chain alone passes `admit` beside a named empty word; the report then gives the empty word back its writer's label (Mine 2) |
| rule 2 and the capture rules (Q47, Q56): a `runs` row with `replaces` | `files.go::takes` reads `Supersedes`, so it is judged as the correction of that launch (decision 24); changed bytes are still refused |
| rule 3 and a later resume | a `stopped` request is closed: `resume` refuses, as built, and a new request is started. Only a stop cut between the savers and its own row can go on; then `saveOnce` saves the final report, the store refuses a repeated knowledge row, and the journal takes no second path line |
| rule 3: a `retry` given in the moment the stop saves | the stop's claim refuses, as built; the early save stands as unfinished, and the final one still runs |

Empty and absent:

- no check ever written: `all` is led and gated as built; the report asks nothing of it and names nothing. The build asked it again at the report; by rule 1's words it no longer does. `all` is not led after a planned group was handed and dropped.
- a group that never existed in `for_group`: R1.
- `for_group` absent or empty: the row is the step in flight's, as today.
- `for_group` equal to the step's own group: stored as a plain row.
- two grouped stages on one route: `ForStage` is the later one, so after it a row for a group of the earlier one cannot be named. No shipped route has two.

otherwise:

| Choice | Not named by it |
|---|---|
| the group word | any word, compared as written; no list |
| the reason of a withdrawn check | the last row of N3's table: printed as given |
| the section of a named row | R2; the row can be added without `for_group` |
| the mode at the refusal | `deadEnd` as built: a mode nobody knows stops with no question, and the savers run |
| a saver's fault | a `save_note`, and the stop goes on |
| an answer at the dead end in the person's own words | as built: `retry` with the words in the brief |

Otherwise lines of the dispatch: one group: the same rules with one name. No group dropped and no row withdrawn: gates, rows and prints as built; the briefs too, except the clause of question 2. A free request: no code path of its own changes; `saveOnce` differs only for a row it never has.

## 5. Readers of a row's stage and group

| Reader | Change |
|---|---|
| `record/history.go::admit` | yes, N1: by `Owner()` |
| `record/fields.go::body` | yes, N1: the section of a named row |
| `record/edit.go::revision` (a case kept at its path), `staleEmpty` (tool rows only) | no: they ask who wrote the row |
| `record/files.go`, `record/proof.go`, `record/trace.go` | no: they read links and files; `takes` reads `Supersedes`, see section 4 |
| `free/story_gate.go::corrected`, `storyProblems`, `stageLeft`, `withdrawn` | yes, N2 |
| `free/story.go::groupsOf`, `groupOf`; `story_brief.go::groupSlot` | yes, N2: the shared readers, same result, but `all` is not led after a planned group was handed and dropped |
| `free/next.go::stepWorked` | yes, N2: true for a group dropped in its own step; for a named row no change: it asks whether the step in flight did anything, so the writer's label is right |
| `free/story_rows.go` | no: factory rows never name a group to answer |
| `exit_check` (`leavesFilled`, `owns`, `sees`, `checkTrace`) | no: they get a record already read by owner |
| `cmd/factory/record_cli.go` | no code: `Draft` carries the fields; `load` prints them |
| `tools/dashboard` | reads no record row (its `Stage` is a time window's); N6 is for the verdict only |

Readers of a `saved` row: `run.go::saveOnce` alone outside tests. Of `verdict` in `save.json`: the gates of `gates.go` and `dashboard/testing.go::verdict`. Of the `stopped` and `dead_end` rows: `state.go::view`, `stoppedNote`, `free.go::answerAt`, the dashboard's `factory.go`, `changes.go::changesNote`, `save.go::endedFirst` and `dashboard/capture.go`; a new key changes none of them but `view`.

Blind spot: a record holding `for_group` is refused or misread by an older installed program. Records move forward only; `estimate, not verified`; for the Lead: `go test ./tools/record -run Load` on a record with an unknown key.

## 6. Questions

The questions keep their numbers.

### Decided

Option (a) of each, decided by the Lead until the Architect's word.

**Question 1. A group with no live check that the person did not drop** (withdrawn by a cascade, or by an agent on its own). Rule 1's first sentence lets it pass; its second speaks only of the person.
(a) It passes and is named as such, as drafted. (b) It is refused until its check is back or the person's words stand.
Decided: (a). Input C is ruled `done` with no person in it, the report's step cannot write a check, and at night (b) has no way out. For the Architect to know: a group nobody dropped passes with only a printed line.

**Question 2. One clause in `part_story`** telling a performer to give the person's own words as the reason. It changes the text of every story brief, against the dispatch's "byte for byte" for a story with nothing dropped.
(a) Take it. (b) Leave the briefs alone; most drops are then printed as `no words of the person`.
Decided: (a). Rule 1 asks for the words, and a rule needs a producer. The golden briefs change once.

**Question 4. "The report is saved as unfinished with the refusal's lines in it."** Code cannot take a verdict word out of an agent's prose, and the answer may stand in the project's own place.
(a) A file of the factory's own, `unfinished.md`, points to the draft and says a delivery word there does not hold; the refusal also tells the report's step to write `not decided`. (b) Code rewrites `save.json` and the answer.
Decided: (a), as drafted. (b) breaks one artifact, one writer, and edits a project's file.

### For the Architect

**Question 3. Other stops that save nothing, the same class** (by reading: `saveOnce` has the one caller `finish`, and every stop goes through `deadEnd` or `endRequest`):

- S1. the report's gate refuses for another reason (form of `save.json`, no verdict, no story row): live stop, night, comparison;
- S2. a ceiling reached at the report: comparison stops at once; live and night by the choice `stop`;
- S3. any earlier stage of a story at a dead end, or stopped by a ceiling;
- S4. `stop` while a step runs or waits for an answer;
- S5. `stop` at the final list when the record cannot be read (`closeList`);
- S6. a free request: the plan's dead end, a ceiling, `stop` at any state, the onboarding included.

In two of these the refusal of rule 3 had already been given, it still stands, and nothing is saved, because `unmet` lives only in the dead end's row:

- in S4: the report was refused, the person says `retry`, then `stop` before or while the step runs;
- in S2: a ceiling stops the report that was returned with the refusal.

(a) Extend rule 3 to S1 and S2 of a story whose `save.json` reads, and to the two inputs above. (b) Leave all as they are. (c) Extend to all.
Recommended: (a), as a node of its own after this one; the plan's critic supports it with the two inputs included. There a report exists and is lost; `unmet` would carry that gate's lines. In S3, S5 and the rest of S4 no finished report exists, and the record and files stay on disk. S6 is the free road, outside this task.

### Small choices

Small choices closed here, for the critic's eye:

- `replaces` is stored as `supersedes`, not as a second field.
- `replaces` is asked for by the refusal's text but not forced when `for_group` stands alone: a group never led has nothing to replace.
- Only the kinds a group needs (`required`) take `for_group`, not the optional ones, as the ruling says.
- Naming a dropped group is printed by code and asked by the brief; no gate holds it.
- `for_group` is open to the report's step. Without that, a row forgotten at reds would still have no way to `done`.

## 7. Size and trail

Estimate, not measured: code about 260 lines (N1 95, N2 25 net, N3 65, N4 15, N5 50, N6 10), tests about 230. If the tests outgrow the code, the lowest rows of each table fall first. Two builders at most: N1 first, then N2 to N6. Local run: `go test ./tools/record ./tools/free ./tools/exit_check ./tools/dashboard ./cmd/factory` from `factory/`.

Which finding of the plan review changed which section: `## Revision r1`, at the top. Read for it: the verdict; `story_gate.go`; `next.go::stepWorked`, `story.go::groupsOf`, `free.go::endRequest`.

Read whole: the dispatch; Q51 to Q63 in section 13; `story_gate.go`, `story.go`, `story_rows.go`, `story_brief.go`, `save.go`, `run.go`, `next.go`, `lead.go`, `state.go`, `story_end_test.go`; `record/edit.go`, `history.go`, `fields.go`, `story.go`, `contract.go`; `exit_check/check.go`, `predicates.go`, `story_rules.go`, `trace.go`, `result.go`; `record_cli.go`; `record-schema.yaml`; `stages.yaml` (its story rows); the three code verdicts. In part: `free.go` (resume to endRequest), `gates.go` (T4), `files.go` (measure, takes), `assignments.yaml`, `RULES.md`, `dashboard/testing.go`, `story_test.go`. Parts S1 and P: searched by grep only.

Greps, all over `/home/user/wt/q51/factory`:

- `corrected\(`: one definition, one caller, both in `story_gate.go`.
- `\.Group\b|\.Stage\b|check_group`: the readers of section 5 come from its hits; the output was cut at 150 lines, so the builder repeats it before N1.
- `for_group|\breplaces\b|unfinished` over `*.go` and `*.md`: no field of these names; the word `replaces` does occur in comments, so the pattern works.
- `"saved"`: the one writer and the one reader in `run.go`, else tests.
- `"verdict"` outside tests: `gates.go` and `dashboard/testing.go`.

Not done: nothing was run; the inputs are played on the text and the code's reading, as the dispatch asks. The dispatch's own facts are cited from it. Goldens and tables that list the kinds of `assignments.yaml` rows will need the new rows `part_dropped` and `part_unfinished`; which files those are was not searched.
