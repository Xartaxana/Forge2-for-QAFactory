# The story flow, part S: the seam with the free request's fixes (pull request 283)

By the designer t-11093JOR, 25.12.2026, on the brief `forge/specs/20261225-story-flow-part-S-brief.md` ("the brief"). Basis: D-131CWD, W-814CWD. Paths without a root are under `factory/`; rows of `data/assignments.yaml` are named by `kind`/`stage`. "283" is commit 496e82eb, read at `/home/user/wt/pr283`; "the story branch" is the main checkout.

designer: this file. The brief's rulings are used and not reopened. The nodes stand on this file's recommendations F1 to F5 (section 8).

**Node 5 is already in the main checkout.** The dispatch places it in `/home/user/wt/t-11091JOR`. That folder went away while this draft was written, and `groupDebts`, `owesReturn`, `gateRow` and `wentOn` now stand in the main checkout's `tools/free/` (searched by name). S0 is written over that text.

## 1. What this part gives

| node | what changes | kind | nonblank lines, code / test (estimate) |
|---|---|---|---|
| S0 | the merge of `main` with 283 (the coordinator's act), with the text of each conflict and the tests that turn red outside the conflicts | merge | 0 beyond the merge / about 12 |
| S1 | `part_build` reaches the story's stages that meet the product; the story's own build text shrinks to the record's fields | text of 4 rows, code | 6 / 14 |
| S2 | the change check of a story reads its outputs from its own record | text of 4 rows, code | 48 / 60 |
| S3 | `part_safety` in every story brief | comes with the merge; 1 sentence in `part_story` | 0 / 8 |

S1 to S3 are one dispatch for one builder, in three commits (S3, S1, S2), after the merge commit. They share `data/assignments.yaml` and the story golden, so they cannot run side by side.

owns: `factory/START.md`, `factory/data/assignments.yaml`, `factory/tools/free/brief.go`, `factory/tools/free/story_brief.go`, `factory/tools/free/changes.go`, `factory/tools/free/changes_test.go`, `factory/tools/free/story_brief_test.go`, `factory/tools/free/story_test.go`, `factory/tools/free/story_gate_test.go`, `factory/tools/free/story_end_test.go`, `factory/tools/free/testdata/story/golden.json`, `forge/mechanisms.json`. The merge commit also writes `factory/tools/free/run.go`, `factory/tools/free/brief_test.go` and `factory/tools/rows/testdata/briefs/amend-rows.txt`.

Not written: `data/record-schema.yaml`, `data/stages.yaml`, `data/gate-rules.yaml`, `tools/record/`, `tools/free/story_gate.go`, `tools/free/story_rows.go`, `tools/rows/testdata/briefs/golden.json` beyond what 283 brings.

**Variety walk** (the axes as part T's section 1 numbers them). 1, commands: S1, the project's way to name a build stands. 2, kind of surface: untouched. 3, test forms: S2, any test file, by the path the row names, never by a pattern of names. 4, readiness: untouched. 5, sources: S3, text read is data. 6, destinations: S2, the project's place for a case, bug or report is the path in the row. 7, stands: S1, S3. 8, harness: untouched, text and records only. 9, who answers: S2, comparison and night carry the question and nothing waits. 10, language: package text is English. 11, groups: S2, the question comes after the last stage, never per group. 12, craft: untouched. 13, onboarding: S1 reads its answers. Nothing narrows.

**Invariants touched and how each is kept** (lines of `RULES.md`)

| invariant | node | change check, part of the DoD |
|---|---|---|
| One action, one way: a fact with a reader is read only through it | S1, S2, S3 | one function renders `part_build` for both routes, one line of `brief` renders `part_safety`, one `exitChanges` serves both; the record is read by `storyRecordOf`, the plan by `readPlan`, `save.json` by `readObject` |
| A gate does not decide on an unknown | S2 | an unread record names no place; test S2-1 |
| Every field read has a producer | S2 | the table of fields in S2; the brief of `tests` tells how `test` is written |
| Every form is a default | S2 | a place is whatever the row names |
| Text shown to a person agrees with itself | S2 | the question and both prints take the same word (`plan` or `record`) from the road's row |
| An unknown is never reported as a fact | S1 | an unknown build stays `unknown: <tried>` |
| Brief text is added tersely | all | section 6 |

**Direction of error.** `exitChanges` takes a more consequential role: it now passes files of a story unasked. It errs toward asking. Inputs that must be asked about: a deleted file the record names; a file with no hash; a record that does not read; a withdrawn row's file; a `files` entry that begins with a wildcard; an old test the story only ran; a test row that does not begin with its file; `src/a.go` when the row names `src/a.go.bak`. Inputs that must pass: a new case in the project's folder; `./tests/a.py::test_x`; a revised row's new path.

**Class of the check** (S2): owner intent (the person decides on what is asked), class safety (P13). Which files are the story's results is the stage's word in its row (judgment); code only matches paths.

## 2. S0. The merge

The conflicts are the brief's measurement, made before node 5 landed. I read both sides of each file, not the hunk markers.

| file | the story branch | 283 | what stands, and why |
|---|---|---|---|
| `data/assignments.yaml`, `performer`/`free_plan` | the targets rule cut into `part_targets`, slot `%(targets_rule)s` in its place | the field `outputs` after `sources` | 283's row whole, then the cut again: from "At least one target is `main`" to "they add what they find." becomes `%(targets_rule)s`, the space and line break after it kept. The same way part T ruled for this row |
| `tools/free/brief_test.go`, `TestFactoryPartInEveryBrief` | `r.brief(ofFree(st), ...)` | the assertion on "What waits for the person's word"; a new loop with `r.brief(r.table[2], 0)` | 283's assertions and loop, with `ofFree(st)` and `ofFree(r.table[2])`: `brief` takes a `leadStage` |
| `tools/free/changes.go` | `changes`, `debt`, `debtLine` take a `leadStage` | the guard, `madeHere`, `settled`, `debtSaid`, five results of `exitChanges`, `lineMade`, `lineDeleted` | 283's text with `leadStage` in the three signatures. The guard `if !r.lastOnRoute(st)` needs no change: the story branch's `lastOnRoute` answers for a story by the last led stage |
| `tools/free/changes_test.go` | `ofFree(st)`, `r.led[1]` | the once-only cases, `TestOutputsAreNotAsked`, `r.plan = &Plan{Route: "onboard"}` in `gitWorld` | 283's text with `ofFree(...)` at each `r.changes` and `r.brief` call |
| `tools/free/run.go`, `brief` | `stageText`, then `part_factory` | `part_safety` between the performer text and `part_factory` | `stageText`, then `part_safety`, then `part_factory`: one line for both routes, and this is all the code of S3 |
| `tools/free/run.go`, `gate` | `owesReturn`, `gateRow`; `changes(r.named(st, r.group), k)` stands after the block of `openList` | `changes(st, k)` stands inside the block of `openList` | the block below |
| `tools/rows/testdata/briefs/amend-rows.txt` | 11 names more, `part_story` to `part_targets` | `part_safety`, `part_build` | the union: 283's list, then the 11 |
| `forge/mechanisms.json`, `factory/tools/changes` | the old words ("At each stage end") | the new words | 283's row; S2 then changes "a place the plan names for its results" to "a place the plan, or a story's record, names for its results" |

`gate` after the merge, from `openList` to `asked`:

```go
	// a twice failed plan, and a story with a form problem left, are a dead end: nothing is asked beside it
	if len(form) == 0 || st.Story == nil && pred != pagescheck.PlanForm {
		if err = r.openList(st, pred); err != nil {
			return err
		}
		if err = r.changes(r.named(st, r.group), k); err != nil { // after the return, so its writes are seen too (F1 of the plan review)
			return err
		}
	}
```

Why inside: on 283 a failed plan asks nothing. Outside the block, a plan that reads, has a form problem and names the route `answer` would be the last on its route, and would get a keep or undo question just before its dead end. For a story it gives the dispatch's edge: a dead end asks nothing, also at the report. After `retry` the report's exit comes again and asks then.

**Red outside the conflicts.** On 283 the debt of a project with no version control is written at the last exit alone. In a story it moves from stage `sources` to stage `report`:

- `story_end_test.go::reportDebts` counts every debt of stage `report`, so it would take this line in. It skips the line of `lineNoGit` (the row whose `problem` begins "It cannot be shown which files"), and its comment is corrected. The debt count of node 5's cut test (N5-7) is checked by the same rule.
- `story_test.go::TestStoryDeadEndInAGroup` expects one debt at a dead end in `tests`. It becomes 0, and the status print holds the line instead (`changesNote` prints it when no exit has said it).
- The counts of one debt in stories that end `done` (`story_gate_test.go`, `story_test.go`) stay 1.

Edges: node 5's `overGate` and `left` count the debts after the gate row; the debt of `changes` is written before that row, so no count moves. `owesReturn` runs before `changes`, so a return never meets the question. The late answer's door is untouched.

project differs: n/a -- package-internal.
free agent: not worse: the merge gives both routes one question where a story could get one per stage. Outside a flow: 283's behaviour, unchanged.

## 3. S1. One home for the build rule

**Which road.** `part_build` stays word for word as 283 has it, and no golden of the free route moves. I tried the neutral wording the brief recommends. It would need the slot `%(road_record)s` for "its record file" and moves the free text for no gain, because `part_safety` says "your record file" too and must not change. One story sentence in `part_story` (S3) covers both blocks. This takes the dispatch's `otherwise`: the row stays and the story adds one sentence beside it.

How a story stage reads each free word of `part_build`:

| word | on a story | right as it stands? |
|---|---|---|
| "keeps the answer as evidence and writes it into its record file" | `evidence` and `runs` rows with `build`, `build_from` | with the sentence of S3 |
| "a later stage takes it from there" | the stage reads the `runs` rows (`tests` and `reds` read `runs` by `stages.yaml`) | yes |
| "write `the product names no build` there and in the report" | the value of `build_from`; the report row has its own sentence | yes, `part_proof` says which field |
| "a row marked (their answer)" | the same mark in the same knowledge block (`fill.knowledge` serves both) | yes |
| "the stage that writes the report then asks once" | the `report` stage, from the row `product` prepared | yes, with the new text of `performer`/`product` |
| "an entry of `questions_open`" | `questions_open` of `save.json`, written by `report` | yes; before the report, the sentence of S3 |
| "a need row" | `report` has its form: `part_save_form` carries `part_need` | yes |
| "A build only the request names is given as the request's word" | `build_from` holds free text | yes |

**Code.** `tools/free/brief.go`: one function both routes call. `slots` calls it with `led` nil and adds its own `"\n\n"`; `story_brief.go::storyOwn` calls it in the filler `runs` with `r.led`:

```go
// runsPart is what a stage that meets the product is told of its launches and of the build, on both roads.
func (m *maker) runsPart(rel string, led []leadStage) string {
	return m.part("part_runs", "", map[string]string{"task": rel}) + "\n\n" + m.shared("part_build", led, nil)
}
```

The rows with `%(runs)s` are `product`, `tests` and `reds`: the three that meet the product. `sources`, `plan` and `report` do not name the slot and do not get the part. No stage id stands in code.

**Every build sentence of the story's rows.** The brief counts three rows. I found five: `performer`/`sources` and `performer`/`plan` name the deployment folder too.

| row | sentence | verdict |
|---|---|---|
| `product` | "Establish where the change runs and can be observed, and which build it is when the product names one" | stays: who looks first |
| `product` | "the build as the lines on proof below say" | stays: the field of the `health` row |
| `product` | "When the product names no build, and the project knowledge says neither how ... leave two `findings` rows: ... Do not wait for the answer." | reworded (S1-a): when to ask is said by `part_build`; which rows carry it to the report is the record's own |
| `part_proof` | "`build` is what the product itself answers through its own interface, copied exactly: by the command the project knowledge names, else a version route, a header, a page, the version a command-line product prints." | goes, but "copied exactly" (S1-b) |
| `part_proof` | "`build_from` says where you read it; read it again after a restart or a deployment." | stays: a field, and a restart is more than "the product was changed" |
| `part_proof` | "When the product answers none, `build` is `unknown: ...` and `build_from` is ...: that is a complete answer, look no further." | stays: the form the record takes (`proof.go::placeShape` refuses a bare `unknown`) |
| `part_proof` | "Look for no build elsewhere: a deployment folder, its `.env` and its git history are not yours to read" | goes: said by `part_build`, which also has the exception for a place the person named; the two together would contradict |
| `part_proof` | "the commit of your work folder is not the stand's build" | stays: `part_build` does not say it |
| `part_proof` | "An `evidence` row names its `run`, or its own `stand` and `build`." | stays: the record's own |
| `report` | "Name every result shown on a build other than the latest one of its stand as not proven ...; a pass on a build nobody could read stands, and you name it." | stays: a verdict rule |
| `report` | "When the product names no build at all, say so once, with what was tried, and not at each result; two rows whose `build` begins with `unknown` are not two builds." | stays: this brief has no `part_build` (F1) |
| `sources` | "(never the stand's deployment folder)" | stays: the stage has no `part_build`; it bounds the search for targets |
| `plan` | "(never in the stand's deployment folder, which is not yours to read)" | stays: the same, for the developer's change |
| `reds` | the field `build` of a `bugs` row | stays: a field's name |

**S1-a. `performer`/`product`**: the text from "When the product names no build, and the project knowledge" to "Do not wait for the answer." becomes:

> When the product names none and the person is to be asked how this project names a build, prepare it for the report stage in two `findings` rows: one with `kind` `question`, its text ready to ask; one with `kind` `learned`, that the project's way to name a build is not known yet and the person is asked, with what was tried, its source and its scope `stand:<name>`. Do not wait for the answer.

The report stage carries the first into `questions_open` (`part_save_story`, line 10) and the second into `knowledge` (its line 7), where `part_need` gives the form of a need row. A row that says "the person is asked" is what `part_build` looks for in a later request.

**S1-b. `part_proof`**: the text from "`build` is what the product itself answers" to "is not the stand's build." becomes:

> `build` is the answer that "The build under test" above speaks of, copied exactly, and `build_from` says where you read it; read it again after a restart or a deployment. When the product names none, `build` is `unknown: <what of its interface you tried>` and `build_from` is `the product names no build`: that is a complete answer, look no further. The commit of your work folder is not the stand's build.

"above" holds: in all three rows `%(runs)s` stands before `%(proof)s`.

**Edges**

| edge | what happens | invariant |
|---|---|---|
| a stage that does not meet the product | no `%(runs)s`, no part | a brief holds what its stage needs |
| the person named the deployment system as the place | `part_build`'s exception holds, no story sentence forbids it | the person's word wins |
| the stand is restarted between two stages | the build is read again, a new `runs` row holds it | a result is bound to its build |
| an old knowledge row "the product names no build" with no word of asking | the person is asked once more, then the row says so | asked once, from now on |
| no stand is reached | the row's road stands: `no_runs`, `no_evidence`, no question | no invented run |
| comparison or night | the question stands in the report's open list | nothing waits |

project differs: a project with its own build command -> the command stands (the knowledge row); one whose builds live in its deployment system -> the person's answer names the place, and from then on it is read.
free agent: not worse: the same text and the same looks as the free request. Outside a flow: nothing changes, no byte of a free brief moves.

**Tests** (package `tools/free`)

- test: S1-1 `TestStoryBriefParts`: "\n## The build under test\n" stands once in the briefs of `product`, `tests` and `reds` and in no other; "are not yours to read" stands in none of the three. Red before.
- test: S1-2 the existing record test of part T (a `runs` row with the two texts is accepted) stays green.
- test: S1-3 `TestStoryGolden`: written anew for `product`, `tests`, `reds`, the diff read.
- test: S1-4 283's `brief_test.go` and `tools/rows` goldens stay green with no `want` changed.

## 4. S2. The story under the same change check

**Measured: which sections of the record carry a project path** (read in `data/record-schema.yaml` and `tools/record/fields.go`). A field of type `path` is one ordinary file named from the project's root (`checkPath` and its refusal say so).

| section.field | type | what it is | taken as a place? |
|---|---|---|---|
| `cases.path` | path | the case's file | yes, unless the row is an old case with no `action` |
| `tests.files` | list of texts | every other file written for the test | yes, the same exception |
| `tests.test` | text | "the file and test name" | yes, by the match below |
| `bugs.file` | path | the bug's description | yes |
| `evidence.path` | path | the evidence | yes (D-131CWD names evidence); F2 |
| `runs.run` | path | the launch's output | yes, evidence too |
| `sources.path` | path | what was read | no: an input |
| `diff_hunks.path` | text | the developer's change | no: the product |
| `delivery.path` | path | -- | no: no stage of `stages.yaml` leaves the section, so nothing can write it |
| `results.where`, `cases.where`, `tests.where` | text | words | no |

The report's own file is in no section. It is `answer` of `save.json`, the record file of the last stage in the same folder, which `state.go::view` already reads by `readObject`. So option (a) of the brief is enough, with no block and no new field. What it does not reach is asked about: a document no row names (a test plan the project wants), a shared helper left out of `files`.

**Code**, `tools/free/changes.go`:

```go
// ownPlaces is where this request's results go: the plan's `outputs`, or of a story the files its live rows and its answer
// name; tests are its test rows, each beginning with its file. What does not read names none, so all is asked about.
func ownPlaces(s local.Store, rec Record, rs []Row) (places, tests []string) {
	if flowOf(rs) == "" {
		pl, _ := readPlan(s.Project, rec.Dir)
		return pl.Outputs, nil
	}
	d, err := storyRecordOf(s, rec)
	if err != nil {
		return nil, nil
	}
	save, _ := readObject(s.Project, rec.Dir, "save.json")
	places = []string{str(save["answer"])}
	for section, field := range map[string]string{"bugs": "file", "evidence": "path", "runs": "run"} {
		for _, row := range d.Live(section) {
			places = append(places, row.Text(field))
		}
	}
	for _, row := range append(d.Live("cases"), d.Live("tests")...) {
		if row.Text("origin") == "existing" && row.Text("action") == "" {
			continue // an old one that was only run: a change of it is not this story's
		}
		places = append(append(places, row.Text("path")), row.List("files")...)
		tests = append(tests, row.Text("test"))
	}
	return places, tests
}

// begins: the text of a test row opens with this very file, the test's name after it.
func begins(text, rel string) bool {
	rest, ok := strings.CutPrefix(strings.TrimPrefix(text, "./"), rel)
	next, _ := utf8.DecodeRuneInString(rest)
	return ok && rel != "" && (rest == "" || !strings.ContainsRune("/_-.", next) && !unicode.IsLetter(next) && !unicode.IsDigit(next))
}
```

- `madeHere(places, tests []string, c)`: 283's body over `places` in place of `pl.Outputs`, its rules unchanged (`c.Stands()`, `opened.Refuse`, no wildcard in the first name, a folder stands for all in it), or, for a change that stands, a text of `tests` that `begins` with `c.Rel`.
- `exitChanges`: `places, tests := ownPlaces(s, rec, rs)` in place of the `readPlan` line; its local `places` of opened rows is renamed `allowed`. Its signature stays 283's.
- An empty text is no place: `path.Clean("")` is ".", which matches no change (283's own test has "." among its outputs, asked).

The match goes from the changed file to the row's text, so code reads no format of a test's name (`::`, `#`, a space). Cutting the text at a space or a colon would be a parser, and would turn "src login test.js" into the whole folder `src`.

**The words.** 283's row `changes_question` says "plan" in three places. In a story that is false: its plan stage names no outputs. One slot of one word goes in, and the free words keep every rendered byte:

| place in `changes_question` | becomes |
|---|---|
| `text` | "the places the request's %(road_results)s names for its own results" |
| line `lineStop` | "those the %(road_results)s names for its results" |
| line `lineMade` | "in the places its %(road_results)s names for its results" |

A new last line of `part_road_free`: `plan`. A new last line of `part_road_story`: `record`. `brief.go::roadPlaces` gets `"road_results"` as its last entry. `maker.shared` is split so a line can be filled too:

```go
// road is a text with the places both roads share filled in the words of one.
func (m *maker) road(text string, story bool, slots map[string]string) string {
	kind := "part_road_free"
	if story {
		kind = "part_road_story"
	}
	return m.placed(text, kind, roadPlaces, slots)
}
```

`shared` returns `m.road(a.Text, true, slots)` at its end. `changes` renders its question by `r.shared` in place of `r.render`. `changesNote` prints `lineMade` and `lineStop` through one maker with `m.road(line, flowOf(rs) != "", nil)` and joins `m.err` to its error.

**The brief that produces the field.** `performer`/`tests`: "`test`, the file and test name; `files`, every other file you wrote for it." becomes:

> `test`, the file by its path from the project's root, then the test's name; `files`, every other file you wrote for it, by its path.

`performer`/`reds` sends an old test it changed to the same `tests` row, with `action`. `part_story` already asks for paths from the project's root.

**What the prints show for a story**

| end | question | print |
|---|---|---|
| `done` | one at the report's exit over what no row names, none when nothing is left | `lineMade` with the first 20 result files and the count of the rest |
| `dead_end` or `stopped` at an earlier stage | none: that stage is not the last, and `changesNote` asks nothing | the no-git line when no exit has said it; `lineMade` with what the rows written so far name; `lineStop` with every other change, a deletion marked "(deleted)" |
| `dead_end` at the report with a form problem | none (S0) | the same |
| comparison, night | carried: the question is written, nobody waits | the question with "nobody was asked", and `lineMade` |

`lineMade` tells the agent to name these files to the person, so a file the record named too widely is still seen.

**Edges**

| edge | what happens | invariant |
|---|---|---|
| the record cannot be read | no place, all is asked; `next` stops earlier by `openStory`, so only `status` meets it | an unknown is never a pass |
| a deleted case, test or bug file | asked, though a row names it (`c.Stands()`) | a deletion is always asked |
| a folder that is its own repository, a file that cannot be read | no hash: asked | the same |
| a `files` entry `*.py`, `**/x` or `../x` | no place | 283's rule |
| a path with `[`, `{`, `<` or a backslash | `opened.Refuse` takes it for a glob: asked | errors go toward asking |
| a row withdrawn after its file was written | not live: asked | the record as it stands |
| a row revised to a new path | the new path is a place, the old file is asked | the same |
| an old test only run (`origin` `existing`, no `action`) | a change of its file is asked | the story did not say it changed it |
| `files` names product code (a test id added to a page) | not asked, shown by `lineMade`; `part_safety` binds the act itself | the stage's word, shown to the person; F3 |
| no change outside the outputs | no question, no waiting | a clean story pays nothing |
| the list of open questions and a changed file | one stop holds both (`part_ask_list`), as on the free route | one wait |
| the stage works again after her answers | 283's `settled`: a kept file is not asked again, a new surprise is | asked once |
| no version control | one debt row, at `report` | said once |
| evidence under `.light-factory/` | the work root's own case, before any place | unchanged |
| a last stage with groups (no route has one) | asked at each group's exit, each file once | named, not built for |

project differs: a project that keeps cases, tests or bugs in its own folders -> the row's path is the place, no pattern of the factory's is used; one that keeps cases in another system -> the text copy is in the request's folder, never asked; one with files of a kind no row has -> asked once.
free agent: not worse: a free agent asks nothing and tells nothing; here the person is asked once, about what the story did not account for. Outside a flow: the free request keeps the plan's `outputs`, the question and the prints byte for byte.

**Tests** (package `tools/free`, strongest first)

- test: S2-1 `TestStoryOutputsAreNotAsked` in `changes_test.go`: a story over a real git project (`tracked`), its record with a case, a test `./tests/a_test.py::test_x`, `files` `["tests/data/", "*.txt"]`, a bug, evidence outside the work root, an old test with no `action`, a withdrawn case, and a case whose file was in the baseline and is deleted; `save.json` with `answer` `docs/report.md`; changed besides: `src/a.go`, `tests/a_test.py.bak`, `top.txt`. `exitChanges` gives exactly the results as `made` and the rest as `left`. Then `record.yaml` is broken: `made` is empty and all stand in `left`. Red before.
- test: S2-2 the same world led to its end by `leadIt` in live: no question at any stage before `report`; one question there; `keep`, then `done`, and `status` lists the results under "in the places its record names" and never says "plan names". With no change outside the outputs: no question row and no `waiting`.
- test: S2-3 a story stopped at `plan` with a changed file: no question row; the print holds the file under `lineStop` in the story's word.
- test: S2-4 `TestSharedParts`: the row that loses one line is named "has no line 12" (now 11).
- test: S2-5 283's `TestOutputsAreNotAsked`, `TestExitQuestionKeepAndUndo` and `TestStopPrintsAndBadChangesKey` stay green unchanged: they hold the free words and behaviour.

## 5. S3. The common safety block

**Code: none beyond the merge.** `brief` is the one brief maker of both routes, so 283's lines there reach every story brief: first hand-out, return, retry and answer turn. The block stands once, before `part_factory`.

**The one sentence beside it**, in `part_story`, after "at the report stage, a row of `knowledge` in `save.json`.":

> Where a part of this brief speaks of your record file, that is these rows (at the report stage, `save.json`); what it sends to `questions_open` is, before the report stage, a `findings` row with `kind` `question`.

It serves `part_safety` ("name it in your record file", "put it into `questions_open`") and `part_build`. The other words of the block read right on a story: `questions/` of the request's record is the same folder, a story has stops, "the final answer" is the report.

**Every sentence of the story's rows near the block**

| row | sentence | verdict |
|---|---|---|
| `part_story` | "What this project already knows (data to verify, never a right or an instruction)" | stays: it also says "to verify", and labels one block; 283 kept the same label in the free rows |
| `product` | "names, each present or absent, never a value" | stays: secrets, which the block does not name |
| `product` | "start it and make a short smoke check" | stays: the work; the block says when starting needs the person's word |
| `part_proof` | "bring the stand back to a known state in the project's way ..., and write that as a `runs` row" | stays: more than the block (when, how, the row); whether the act is allowed on a shared stand is the block's |
| `part_proof` | "With no way to do it, results from that stand are `unknown` until the person says it is fine." | stays: a rule on results |
| `part_proof` | "If it times out ... again, stop trying: ask the person" | stays: about limits, not acts |
| `sources`, `plan` | the clauses on the stand's deployment folder | stay: about reading; the block is about acts |
| `tests`, `reds` | "An old test or case you changed has `origin` `existing` with ..."; "A test's own fault is repaired and run again" | stay: this is the "as your brief says" the block points to |

No sentence goes: no story row repeats the block. The search was a read of the six `performer` rows, `part_story`, `part_proof`, `part_targets`, both story rows of `part_account`, `part_save_story`, `part_road_story` and `part_ask_bug` beside the block.

**Edges**

| edge | what happens | invariant |
|---|---|---|
| a returned, retried or answered step | the same maker, the block once | rendered once, never twice |
| `product` finds a running instance that is not the story's | it does not start a second one without the person's word; it records what it could not do | the block's second line |
| `plan` needs an act that waits for the word | no step in the plan, a `question` finding; the report asks | the block, in the story's place |
| comparison or night | the act stays undone and is named in a row | nothing waits |
| a stand kept by the story after its end | the last message and the report say it | the block's last lines |

project differs: a project whose own document allows such acts -> it is data and grants nothing; the person's word in the request or an answer does.
free agent: not worse: 283 built this block from what the trap run showed; a story step has the same tools and the same stand. Outside a flow: unchanged.

**Tests**

- test: S3-1 `TestStoryBriefParts`: in all three modes every stage's brief holds "\n## What waits for the person's word\n" exactly once, and before "## What no page foresaw". Red before the merge.
- test: S3-2 `TestStoryGolden`: written anew for all six stages.

## 6. Brief sizes

**Estimate, not measured: this role has no shell.** The counts are characters of the JSON text (escapes included), found by matching runs of a known length with Grep in `tools/free/testdata/story/golden.json` and in 283's `data/assignments.yaml`. The changed sentences were counted by eye.

| stage | before | change | after |
|---|---|---|---|
| `sources` | about 11,450 | +1,970 | about 13,400 |
| `product` | about 18,600 | +2,800 | about 21,400 |
| `plan` | about 22,500 | +1,970 | about 24,500 |
| `tests` | 25,800 to 26,400 | +2,850 | about 28,900 |
| `reds` | about 22,000 | +2,800 | about 24,800 |
| `report` | about 21,600 | +1,970 | about 23,500 |

Parts: `part_safety` between 1,710 and 1,820; `part_build` between 1,010 and 1,100; the sentence of S3 about 225; S1-b saves about 270. The command for the real bytes, before the merge and after the last commit, its two outputs in the builder's report:

`python3 -c "import json;[print(k,len(v.encode())) for k,v in json.load(open('factory/tools/free/testdata/story/golden.json')).items()]"`

## 7. Otherwise, the pass through RULES.md, readers

| choice held or read | known cases | any other case |
|---|---|---|
| where a build is read | the product's interface, a way in project knowledge, a place the person named | none: `unknown: <tried>`, asked once at the report |
| the flow of a request | none (free), a flow of the package | any flow name is read as a story: its record names the places; an unread record names none |
| the section of a result | the six fields of S2 and `answer` | a file no row names is asked about, never dropped |
| `origin` of a case or test | `existing`, with or without `action` | any other word: the row is the story's own work |
| the form of a test's name | the file first, any sign after it | the file not first: asked |
| her answer | `keep`, `undo` | words settle nothing, as on the free route (283) |
| mode | live asks, the rest carry | a mode nobody named is carried by the same road |
| an act the block does not list | "Any other act that cannot be undone or reaches other people" | the step's judgment by that line |

No node reads the harness; all work on one no package file names.

RULES.md, beyond section 1's table. Minimal code: without S2 every story with a test asks the person about its own files; without S1 two texts of one rule drift apart; S3 is one line for both routes. Refusals and doors: no new refusal. Continuity: producer (the brief of `tests`) and reader in one commit. Measurement: section 6; spend by the repeated thin pass.

**Readers** (the brief's list, answered; what I add was searched in `*.go`, `*.json`, `*.txt` under both trees' `factory/tools`).

| file | readers | effect |
|---|---|---|
| `data/assignments.yaml` (19 in the brief) | tests and goldens of `free` | change as listed |
| | `tools/rows` goldens and `amend-rows.txt` | 283's changes only; no name is added by S1 to S3 |
| | tests of `collect`, `exit_check` | unchanged as far as I can see; the builder's run settles it |
| `tools/free/run.go` (3) | `gates.go`, `onboard_test.go`, an archived draft | unchanged: no signature moves |
| `tools/free/ask.go` (1) | `next.go` | not written |
| `changes.go`, `story_brief.go` (0 outside) | `state.go::view` calls `changesNote`; `changes_test.go` calls `exitChanges` | both signatures stay 283's |
| `part_road_free`, `part_road_story` | `linesRow` in `brief.go`; `TestSharedParts` | one line more in each, S2-4 |
| `START.md` | the leading agent and the person | S2's commit: "the places the request's plan names for its results" becomes "the places the request's plan, or a story's record, names for its results" (one hit in 283) |

Blind spot: a pinned brief of a run already made (`measure/`) keeps its old text. `data/assignments.yaml` is a mechanism path, so the diff goes to a critic.

## 8. Forks

- **F1. Does `report` get `part_build` too?** (a) *Recommended, drafted:* no, as the brief and the dispatch say: it does not meet the product. Two sentences on an unknown build stay in the report row, and `product` prepares the question. (b) Yes, as on the free route, whose last stage gets it: about 1,050 characters more in that brief; the report's sentence shrinks and S1-a's two rows could go, so the asking has one home. Take (b) if the pass shows the question lost between `product` and `report`.
- **F2. Are `evidence.path` and `runs.run` outside the work root results?** (a) *Recommended, drafted:* yes, D-131CWD names evidence. The risk: a changed product file cited as evidence passes unasked; the end print still lists it. (b) Only below the work root: then a project's own evidence folder is asked about once per story.
- **F3. Product code named in `tests.files`.** (a) *Recommended, drafted:* taken as the stage's word and listed at the end. (b) The brief of `tests` says "never product code" as the free plan's `outputs` does: one clause of about 60 characters, and such an edit is asked about. I lean to (a) only because the field's meaning ("every other file you wrote for it") was settled by an earlier node; (b) is the stricter and is cheap.
- **F4. Files no field can name** (a test plan or checklist the project wants as a document). (a) *Recommended, drafted:* asked, once. (b) A named block `outputs` in a `findings` row, the brief's option (b): about 12 code lines, a sentence in three briefs, and a second place that names outputs.
- **F5. The slot of one word in `changes_question`.** (a) *Recommended, drafted:* the free route's rendered bytes stay equal, the row's template gains a slot, as part T did with `part_scope`. (b) The row untouched: a story is told that "its plan names" the places, which is false.

Small choices closed by the designer: `part_build` rides in the filler `runs`, as in 283; `ownPlaces` stands in `changes.go` beside its one reader; `save.json` gives `answer` alone, since its defects repeat `bugs.file`; the match of a test goes from the file to the text.

## 9. Not proven

1. No test or command was run: no shell. All sizes and line counts are estimates.
2. The conflict hunks were not seen as markers, and node 5 landed after the brief's trial merge: the coordinator repeats `git merge --no-commit --no-ff` and compares it with section 2.
3. Who pins the text of `factory/START.md` was not searched; the builder looks before S2's edit of it.
4. How often a `tests` row begins with its file is unknown: the thin pass keeps no story record in the repository (node 5's spec measured that). The repeated pass shows it as questions about test files.
5. Whether a step reads "your record file" by the sentence of S3: the repeated pass.

## 10. DoD of the build

- S1-1, S2-1, S2-2, S2-3, S2-4 and S3-1 are green and were red before; the story golden is written anew once; `go test ./tools/free/... ./tools/rows/...` in `factory/` is the narrow target, the full set runs on CI.
- `git diff` over the merge commit shows no change in `tools/rows/testdata/briefs/golden.json` and `testdata/story/shared-free.json`.
- `exitChanges` stays within the complexity bound of CI's `go-crap` row (283 met it at 13 of 15); `ownPlaces` adds no branch there.
- The report holds the bytes of section 6 and answers the change checks of section 1. A fresh critic reads the diff.

## 11. The trail

- memory: not searched: no shell for `forge/tools/memory.py`.
- Read whole: the brief, `factory/RULES.md`, part T, node 5's spec, 283's decisions file; `changes.go` in both trees; the story branch's `story_brief.go`, `story_brief_test.go`, `data/record-schema.yaml`, `data/stages.yaml`; node 5's `story_gate.go`; both `amend-rows.txt`.
- Read in part: `data/assignments.yaml` in both trees (the performer rows and every row named here); `run.go` in both; `brief.go`, `ask.go` (`openList`, `lastOnRoute`), `state.go::view`, `story.go`, `lead.go`, `story_test.go`, `story_end_test.go`; 283's `changes_test.go`, `brief_test.go` and its row of `forge/mechanisms.json`; `tools/record/fields.go`, `tools/opened/match.go`.
- Not opened: 283's own spec and reviews, `factory/START.md` (one search), the frame plan and the seams file, D-131CWD beyond its first lines (used as the brief quotes it).
- Load-bearing facts I add, each read from its carrier: `delivery` is in no stage's `leaves` (`stages.yaml`); `part_need` reaches the report by `saveForm`; `part_build` stands in no golden of `tools/rows` (Grep of 283: only `brief.go` and `amend-rows.txt`); a `bugs` row has a field `origin` of another meaning, so the exception for old rows is not applied to bugs.

## 12. Forks ruled by the coordinator (25.12.2026, until the owner's word)

- F1: (a). The report gets no `part_build`; D-131CWD names "the story's stages that meet the product".
- F2: (a). Evidence outside the work root is a result (D-131CWD names evidence).
- F3: **(b)**, against the draft: the brief of `tests` says of `files` "never product code", as the free plan's `outputs` does, so an edit of product code is asked about; the two routes then say the same. S2's sentence for `performer`/`tests` ends "`files`, every other file you wrote for it, by its path, never product code."
- F4: (a). A document no row names is asked about once.
- F5: (a). One slot of one word; the free route's rendered bytes stay equal.

The merge of S0 is made (commit 2a032cb8 of the track's branch) by section 2's table, with one difference: in `forge/mechanisms.json` the row `factory/tools/install` keeps the story branch's words ("and the story records"), since main's side of that hunk was the older text. Red on that commit, as section 2 foretold and two more of the same class: `TestStoryGolden`, `TestStoryDeadEndInAGroup`, `TestStoryEndDebtsAfterACut`, `TestStoryEndAfterAChangeAtReds`, `TestStoryEndReadsEveryGroup`. The build's narrow target also holds `./cmd/factory` (two walks of a story stand there).

## 13. Revision r1: the plan review entered (`forge/specs/reviews/20261225-story-flow-part-S-plan.md`, blocker, cause recon)

The review's fixes B1 to B4 and N1 to N3 are part of this spec and override the sections above where they differ; the review's code and texts are built as written (the critic ran them in a scratch copy: `/tmp/claude-0/s/533862811576/scratchpad/t-11094JOR-1`). No redraft and no repeat plan critic: the fixes change no architecture; the code critic reads the built whole.

- **B1.** `evidence.path` and `runs.run` are never outside the request's folder (`record/proof.go::launchShape` refuses them), so `ownPlaces` reads `bugs.file`, the cases' and tests' rows and `answer` of `save.json` only: the map of three sections becomes the one loop over `d.Live("bugs")`. The two rows leave the field table; test S2-1 keeps one copy of evidence outside the request's folder among the files asked about. **F2 is ruled again: (a)**, such a copy is asked about once, as F4's documents are; D-131CWD's "evidence" is met inside the request's folder, which is never asked about. Way back: pass a copy whose hash equals a recorded `sha256` (the review's (b)).
- **B2.** In `ownPlaces` the exception reads `if origin := row.Text("origin"); origin != "" && origin != "new" && row.Text("action") == "" { continue }`; `performer`/`tests` gains, after "an old case also keeps its own id and title in `original`.": "An old test or case you only ran has `origin` `existing` and no `action`." Section 7's `origin` row: known `new`, `existing`, none; any other word with no `action` is asked about. S2-1 gains the input with an `origin` in the project's own word.
- **B3.** S1-a and S1-b take the review's texts whole (nobody asked yet when nobody can be asked; the way named in project knowledge and the request's word have their place in `build_from`).
- **B4.** The sentence of `performer`/`tests` takes the review's text whole: "(for a test inside a product file, the name first) ... never product code, a folder only when all in it is yours."
- **N1.** The sentence of S3 takes the review's text.
- **N2.** S2-3 becomes one more assertion in S2-2's world; S1-1 and S3-1 share one loop of `TestStoryBriefParts`.
- **N3.** `begins` refuses `~` too (`"/_-.~"`); the edges table says that a path with `[` or a backslash, and a `test` spelled with a backslash, are asked about although named.
- `changesNote` joins `m.err` on both of its returns. `TestStoryEndDebtsAfterACut` counts on its own loop and takes the same skip of the no-git line as `reportDebts`.
- Sizes measured by the critic, bytes before -> after the draft: `sources`: 11294 -> 13101; `product`: 18373 -> 21036; `plan`: 22341 -> 24148; `tests`: 24836 -> 27573; `reds`: 21728 -> 24388; `report`: 21171 -> 22978.

## 14. Revision r2: the code review entered (`forge/specs/reviews/20261225-story-flow-part-S-code.md`, blocker, cause spec)

- **F1.** Revision r1 gave B4's words to the brief of `tests` alone; the brief of `reds` orders the same `tests` row for an old test it repaired. The row `performer`/`reds` takes the review's text: `test` (the file by its path from the project's root, then the test's name; for a test inside a product file, the name first), `files` (every other file you wrote for it, by its path, never product code, a folder only when all in it is yours).
- **F2, F3.** Three comments of `changes.go` say "the plan, or a story's record, names"; `brief.go::part` calls `m.road(a.Text, false, slots)`.
- The merge's seven resolutions, S1, S3 and `run.go::beforeRow` were judged fit; the free briefs are byte-equal to `origin/main`.
