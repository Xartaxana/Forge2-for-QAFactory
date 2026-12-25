# The story flow, part T: the build fields, the targets with their account, a look on the page

By the designer t-11077JOR, 25.12.2026, on the brief `forge/specs/20261225-story-flow-part-T-brief.md` ("the brief"), at d66de041. Records L-662CWD, L-665CWD; decisions D-122CWD, D-123CWD. Paths without a root are under `factory/`. Rows of `data/assignments.yaml` are named by `kind`/`stage`.

designer: this file. T1 to T10 are the Lead's rulings, "decided by the Lead, until the owner's word"; they are used here and not reopened. The nodes stand on this file's own recommendations F-a to F-f (section 8). Two of them the Lead reads first: **F-d** (the record refuses D-122CWD's words as they are written) and **F-b** (the account check can stop a story).

## Revision r1 (25.12.2026, fixes applied by the Lead)

By the plan review `forge/specs/reviews/20261225-story-flow-part-T-plan.md` (t-11080JOR, blocker, failure_class: spec; fixes 1 to 12), all twelve entered in place, and by the Lead's rulings on the forks (`forge/specs/20261225-story-nodes-lead-decisions.md`): F-a (1), F-c (1), F-d (1) as drafted; F-e NOT taken; F-f taken (N2-a item 7); F-b changed by review fix 3: the list at `sources` is a form problem as on the free route, and a missed account at `product` or `plan` costs one return and then stands as a `debt` row while the story goes on, exactly the free route's outcome for `work.json` and a checker's file. No story is stopped by an account. Where a sentence below still disagrees with this paragraph, this paragraph wins.

Seams: `origin/w/story-flow-q51` also edits `tools/free/story_gate.go`, so the new functions go in as one block at that file's end. The cut of the rule text out of `performer`/`free_plan` is its own commit; on a later conflict with `main` in that row, `main`'s row is taken and the cut made again, and the free golden proves it. The commits name the frame's invariants AR-9, AR-10, AR-19, AR-25 and AR-27 beside the lines of `RULES.md`.

## 1. What this part gives

| node | what changes for a story | kind | nonblank lines, code / test (estimate) |
|---|---|---|---|
| N1 | the build comes from the product's own interface or is unknown; no stage searches a deployment folder | text of 4 rows | 0 / 8 |
| N2 | `sources` leaves the list of targets, `product` and `plan` get it in their brief and close an account per target | text of 11 rows (3 of them new), code | 65 / 105 |
| N3 | `plan` gives what a person sees a look by hand on the page; `plan` and `tests` get the two tied pages | text of 2 rows, code | 3 / 28 |

**One dispatch, four commits in the order N1, the cut of the rule text (N2-a item 1 with its slots in the free golden), the rest of N2, N3.** All three write `data/assignments.yaml` and the story's `golden.json`, so they cannot run side by side, and a second dispatch would only read the same rows again.

owns: `factory/data/assignments.yaml`, `factory/tools/free/brief.go`, `factory/tools/free/story_brief.go`, `factory/tools/free/story_gate.go`, `factory/tools/free/story_brief_test.go`, `factory/tools/free/story_gate_test.go`, `factory/tools/free/story_test.go`, `factory/tools/free/story_rows_test.go`, `factory/tools/free/testdata/story/golden.json`, `factory/tools/free/run.go`, `factory/tools/rows/testdata/briefs/golden.json` (slots only), `factory/tools/rows/testdata/briefs/amend-rows.txt`.

Not written: `data/record-schema.yaml`, `data/stages.yaml`, `data/gate-rules.yaml`, `data/free-stages.yaml`, `tools/free/gates.go`, `tools/record/`. The free route's rendered briefs keep every byte (test N2-5).

**Variety walk** (the axes of `forge/specs/20261125-forge2-light-factory-spec.md`, section 1). Axis 1, commands: N1, the command that names a build is the project's. Axis 2, kind of surface: N2 and N3, a target is a page, call, command, role or scenario; a story with no page owes no look. Axis 3, test forms: untouched. Axis 4, readiness: untouched. Axis 5, sources: N2, a norm is named only where a source or common practice gives it. Axis 6, destinations: untouched. Axis 7, stands: N1 and N3, no stand is an edge of both. Axis 8, harness: untouched, text and records only. Axis 9, who answers: N1, the question is carried and nothing waits (T9). Axis 10, language: package text is English. Axis 11, groups: N3, a group with no look needs neither page. Axis 12, craft: the two pages that exist. Axis 13, onboarding: N1 reads its answers. Nothing narrows.

**Invariants touched and how each is kept** (lines of `RULES.md`)

| invariant | node | change check, part of the DoD |
|---|---|---|
| One action, one way: a fact with a reader function is read only through it | N2, N3 | the list is read by `readTargets`, a block by `journal.NamedBlock`, the account is judged by `accountProblems`, the pages come from `rows.FreeStage`; the diff adds no second parser |
| A gate does not decide on an unknown | N2 | the table of states in N2; tests N2-1, N2-2 |
| A story in flight is never refused because an earlier artifact lacks a new field | N2 | test N2-3 |
| A stage may not require what nothing can produce; the door is one the refused party can use | N2 | every refusal ends with a row the stage may write by `factory record add`; test N2-1 |
| Every field read has a producer | N2 | list: `sources`; accounts: `product` and `plan`; each told in its brief; test N2-4 |
| An unknown is never reported as a fact | N1 | test N1-1 |
| Every form is a default | N1, N3 | the project's build command and its word for a mode or a level stand |
| A role's brief text is added tersely | all | N1 replaces text; N2 and N3 add about 2,900 characters to `sources`, 3,900 to `product`, 5,100 to `plan`, 400 to `tests` (estimate; command for the Lead: `wc -c` of each brief in `golden.json` before and after) |

**Direction of error.** `targetProblems` and `accountProblems` take a new role: they judge a story too. They err toward naming an omission, and never say that a look was good, enough or real. Inputs that must not pass: a list written as prose without the block; a block left unclosed or that is not JSON; `looks` given as the string "3"; a target renamed in the account; a target left out because "it behaves like another"; a list with no `main`; a withdrawn row that held the block. Inputs that must pass: `not_looked` with any reason; a target of the stage's own; a weight in the project's own word.

**Class of the check** (N2): owner data (code), class presence and xref, the same as the free route's T1, T2 and T3. Whether the list is complete and whether the looks were good is judgment and stays with the roles; no critic is added (T7).

## 2. N1. The build is what the product itself says (L-662CWD, D-122CWD)

**The contradiction met.** D-122CWD and T1 say that the fields "read `unknown` and `the product names no build`". `tools/record/proof.go::placeShape` refuses a `build` that is the bare word `unknown` ("build: say what was tried: unknown: <what was tried>"), and `tools/record/proof_test.go` pins that refusal. With the bare word in the brief every such row would be refused. The node writes `build` as `unknown: <what of its interface was tried>` and `build_from` as `the product names no build`: the first opens with the word `unknown`, the second is the decision's phrase, the record takes both as it is, and "what was tried" (T3) has its place. This is F-d.

**N1-a. Row `part_proof`.** Replace the text from "Copy `build` exactly from the product itself" to "What you cannot establish is `unknown: <what you tried>`." (three sentences) by:

> `build` is what the product itself answers through its own interface, copied exactly: by the command the project knowledge names, else a version route, a header, a page, the version a command-line product prints. `build_from` says where you read it; read it again after a restart or a deployment. When the product answers none, `build` is `unknown: <what of its interface you tried>` and `build_from` is `the product names no build`: that is a complete answer, look no further. Look for no build elsewhere: a deployment folder, its `.env` and its git history are not yours to read, and the commit of your work folder is not the stand's build.

The next sentence ("An `evidence` row names its `run`, or its own `stand` and `build`.") stands. The row reaches `product`, `tests` and `reds` by the slot `%(proof)s` and no free brief (`story_brief.go::storyOwn` is its one caller).

**N1-b. Row `performer`/`product`.** Three edits:

1. "Establish which build carries the change and where it runs and can be observed;" becomes "Establish where the change runs and can be observed, and which build it is when the product names one;"
2. "the stand's name, the build." becomes "the stand's name, the build as the lines on proof below say."
3. After that sentence add:

> When the product names no build, and the project knowledge says neither how this project names one nor that the product names none, leave two `findings` rows: one with `kind` `question`, its text ready to ask, how this project names a build; one with `kind` `learned`, that the product names no build, with what was tried, its source and its scope `stand:<name>`. Do not wait for the answer.

**N1-c. Row `performer`/`report`.** In the last paragraph "a pass on a build nobody could read stands, and you name it and say the build is not known." becomes:

> a pass on a build nobody could read stands, and you name it. When the product names no build at all, say so once, with what was tried, and not at each result; two rows whose `build` begins with `unknown` are not two builds.

"and you name it" stays: seams Q22 rules it, for a story where one stand names its build and another does not.

**N1-d. Row `performer`/`plan`.** After the words "to the one under test" add: " (never in the stand's deployment folder, which is not yours to read)". D-122CWD says "no stage": `part_proof` reaches `product`, `tests` and `reds`; this clause covers `plan`, which reads the developer's change, and N2-a item 2 covers `sources`.

The last clause guards the sentence before it, which calls a result on "a build other than the latest one of its stand" not proven: two stages may write two different `unknown:` texts.

**Asked once and remembered (T2): no new key.**

- The question: a `findings` row of `kind` `question`, the way every stage leaves one (`part_road_story`, line 1); the report stage carries it into `questions_open` (`part_save_story`, line 10). `product` is the only row that asks and the first stage that has `part_proof`, so it is asked once per story.
- The answer: by `part_save_form` and `part_save_story` it becomes a row of `knowledge` citing `answer:<task>/<n>`. A command goes under the existing key as `commands.<name>`. A place goes under `stand` (its observed fields `build_identity` and `variants.*.build_identity` in `data/knowledge-keys.yaml`) where the brief already carries that key, else into a text row with scope `stand:<name>`: those are the forms `part_save_form` allows today.
- "The product names none": the `learned` row goes into `knowledge` by `part_save_story`, line 7. The next story reads it and does not ask.

**Siblings looked at** (fact 3 of the brief). `craft/bug.md` ("when either cannot be read, write `build: unknown` and why") agrees with N1; the `build` field of `bugs` has no shape rule, so its bare word is taken. `craft/regression.md` ("name the build or commit and the stand, as the `stand` page asks"), `craft/stand.md` ("the build under test is the one the stand runs") and `craft/test-code.md` name no place to search. None sends a stage to a deployment folder, and the pages serve the free route too: no page changes. `craft/compatibility.md` is in no stage's `craft` list. `cases`, `critic` and `explore` rows hold no build text (read).

**Edges**

| edge | what happens | invariant |
|---|---|---|
| the product names no build | `unknown: <tried>` and `the product names no build`; one question; the report says it once | an unknown is never a fact and never a failure of the stage |
| the project knowledge names a build command | the command is run as it stands and `build_from` names it, whatever that command reads | the project's way wins; the border binds the stage's own search |
| the knowledge says that the product names none | the fields as above, no question | asked once, remembered |
| no stand is reached | the row's existing road: `no_runs`, `no_evidence`, a finding `unavailable`; no build row is owed and no question about a build is left | no invented run |
| comparison or night | the question stands in the report's open list | nothing waits (T9) |
| two stands, one names a build | each row speaks of its own stand | a build belongs to its stand |

project differs: a project with its own build command or page -> its command stands (the knowledge row); one that keeps builds only in its deployment system -> the person's answer names the command, and from then on it is run; a library or a command-line product -> the version it prints, else unknown.
free agent: not worse. The free agent and the free request of the thin pass never opened the deployment folder, and the story now does as they did. One loss is possible, a product started from the stage's own work folder: F-e. Outside a flow: nothing changes, since the text is in no free brief.

**Tests** (package `tools/free`)

- test: N1-1 `TestStoryBriefParts`: the briefs of `product`, `tests` and `reds` each hold "`the product names no build`", "its `.env` and its git history are not yours to read" and "`unknown: <what of its interface you tried>`"; no story brief holds "the commit the stand was started from".
- test: N1-2 new case in `story_gate_test.go`: `storyrecord.Add` at `product` of a `runs` row with exactly those two texts is accepted, so the brief never tells a stage to write what the record refuses.
- test: N1-3 `TestStoryBriefParts`: "how this project names a build" stands in the brief of `product` alone; "the answer says so once" in `report` alone.
- test: N1-4 `TestStoryGolden`: the golden is written anew, and its diff read, for `product`, `tests`, `reds`, `report`.

## 3. N2. The list of targets with its account, as the free route's plan has them (D-123CWD, node 2)

**Shape.** Each of the first three stages leaves one `findings` row with `about` `plan:targets`, whose `text` is a fenced ```` ```targets ```` block. At `sources` the block is the free plan's list (`name`, `weight`); at `product` and `plan` it is the free checker's account (`target`, `looks`, `not_looked`). `findings` is optional at all three stages, `product` and `plan` already read it, the tag `plan` is allowed, and a text field takes line breaks: no schema change (F-a). Code finds the block by the row's stage and the fence, never by `about`, so a wrong `about` loses nothing.

### N2-a. Rows of `data/assignments.yaml`

1. **New row `part_targets`**, stage null. Its text is cut word for word out of the row `performer`/`free_plan`, where the slot `%(targets_rule)s` takes its place, so the rule stays one text for both routes (T4):

> At least one target is `main`, the part or parts the person named as mattering most, else the one the request leans on most; more than one only when they matter equally; the rest are `ordinary`. Name each so a tester can find it. The list is the least the testers look at, never a limit: they add what they find.

In `free_plan` the characters before it ("a scope of one part is one target. ") and after it (a space, a line break, "A document the project wants") stay as they are.

2. **Row `performer`/`sources`**: after the sentence "Then write the understanding: ..., and why any other will not." add:

> Then list the story's targets: every part of its scope in this product and every way into the changed behaviour, each page, call, command, role or scenario from which a person or a program reaches it; the same page in another state (filtered, searched, a later part of a list) is another way in. Look for them in the sources and in the product's code (never the stand's deployment folder), not from memory. The changed act made twice, and two of them made at once, are targets too; where a source, or the common practice of such a product, says what comes of them, that is a requirement whose `sources` row names the source or the practice. %(targets_rule)s Leave the list as one `findings` row with `about` `plan:targets`, its `text` this block and nothing else; it is checked when you end (inside a JSON string a line break is `\n` and a quote is `\"`):
> ```targets
> [{"name": "<the target>", "weight": "main | ordinary"}]
> ```

3. **Row `part_scope`**: the words "The plan lists" become the slot `%(road_scope)s`. A new last line of `part_road_free`: `The plan lists`. A new last line of `part_road_story`: `The story's first stage listed`.

4. **New row `part_account`/`product`**:

> Write it after your last look as one `findings` row with `about` `plan:targets`, its `text` this block and nothing else; it is checked when you end. Leave the list's row as it is: a target you add stands in your account. A first look is enough at this stage; for a target you leave to the checks `not_looked` says so.
> ```targets
> [{"target": "<the name as listed, or one you added>", "looks": <the number of your looks at it>, "not_looked": "<why, when it got none>"}]
> ```

5. **New row `part_account`/`plan`**:

> At this stage a look is a check you plan: `looks` is the number of your checks that look at the target, and `not_looked` is `not planned:` with why. The account before yours is the `findings` row about `plan:targets` of the stage before you; a target it added is on your list too. Write yours after your last check as one `findings` row with `about` `plan:targets`, its `text` this block and nothing else; it is checked when you end. Leave the list's row as it is: a target you add stands in your account.
> ```targets
> [{"target": "<the name as listed, or one you added>", "looks": <the number of your checks that look at it>, "not_looked": "<not planned: why, when it got none>"}]
> ```

6. **Rows `performer`/`product` and `performer`/`plan`**: the slot `%(scope)s` at the end, after a blank line (in `product` before `%(runs)s`).

7. **Row `performer`/`report`** (fork F-f, taken): in the first paragraph, directly after "a requirement with no result and an unknown result are not proven." add:

> The `findings` rows about `plan:targets`, when there are any, hold the story's list of targets and two accounts of it. A target with no look in the product stage's account and no passed or failed result is named among what was not checked, with its reason or that none was given; in the plan stage's account `looks` counts planned checks, not looks made.

### N2-b. Code

`tools/free/brief.go`:

- `roadPlaces` gets `"road_scope"` as its last entry.
- `planner` fills `f.out["targets_rule"] = f.part("part_targets", "", nil)`.
- The body of `fill.scope` after its guard moves into `func (m *maker) scopeBlock(targets []Target, stage, rel string, led []leadStage, acct map[string]string) string`, with `m.shared("part_scope", led, ...)` in place of `f.part("part_scope", "", ...)`. `fill.scope` keeps its guard and calls it with `led` nil: `maker.shared` then goes to `part`, which already takes `part_road_free`.

`tools/free/story_brief.go`: `storyOwn(m, st, text)` takes the stage (its callers: `storyText` and `TestStorySectionsToWrite`), and its map gets two fillers:

- `"targets_rule"`: `m.part("part_targets", "", nil)`
- `"scope"`: `r.storyScope(m, st)`: loads the record by `storyRecordOf` (an error joins `m.err`), reads `storyPlan`, gives "" when it has no targets, else `strings.TrimRight(m.scopeBlock(p.Targets, st.ID, r.rec.Rel, r.led, nil), "\n")`.

`tools/free/story_gate.go`, one block at the file's end. `storyBlock` reads what the stage itself last left, so a later stage that revises the list's row (`record/edit.go::Revise` writes the new row with the reviser's stage) cannot remove the list unseen:

```go
func storyBlock(d storyrecord.Story, stage string) (v any) {
	replaced := map[string]bool{}
	for _, row := range d.Rows {
		if row.Stage == stage {
			replaced[row.Supersedes] = true
		}
	}
	for _, row := range d.Rows {
		if row.Section != "findings" || row.Stage != stage || row.State != "live" || replaced[row.ID] {
			continue
		}
		if b, found := journal.NamedBlock([]byte(row.Text("text")), "targets"); found {
			v = b
		}
	}
	return v
}

// storyPlan is the first stage's list in the free plan's form, for the free route's own checks and brief block.
func (r *runner) storyPlan(d storyrecord.Story) Plan {
	p := Plan{Route: "story"}
	p.Targets, p.TargetsSet = readTargets(storyBlock(d, r.led[0].ID))
	return p
}

// targetGate: the first stage owes the list, a form problem; a stage whose own row names the slot `scope` owes the account, a
// leftover that becomes a debt after the one return, as on the free route; any other stage opens no record.
func (r *runner) targetGate(st leadStage) (form []string, know []leftover, err error) {
	row, _ := rows.FindAssignment(r.items, "performer", st.ID)
	first := r.led[0].ID
	account := strings.Contains(row.Text, "%(scope)s")
	if st.ID != first && !account {
		return nil, nil, nil
	}
	d, err := storyRecordOf(r.s, r.rec)
	if err != nil {
		return nil, nil, err
	}
	p := r.storyPlan(d)
	if !account {
		for _, problem := range targetProblems(p, true) {
			form = append(form, problem+wayOut+targetDoor)
		}
		return form, nil, nil
	}
	for _, problem := range accountProblems(p, "findings of "+first, storyBlock(d, st.ID), "findings of "+st.ID, "no ```targets block holding a JSON list") {
		know = append(know, leftover{problem: problem + wayOut + targetDoor, debt: true})
	}
	return nil, know, nil
}
```

`targetDoor` is a constant: "the plan named here is the first stage's list; leave one `findings` row of this stage whose `text` is the ```targets block your brief shows (factory record add), or put your own row right (factory record revise)". (`accountProblems` says "of the plan" to `product` before any plan exists; the door explains it.)

`tools/free/run.go` (about 10 lines; review fix 3):

- `exitProblems` calls `targetGate` after `storyExit`, inside `if st.Story != nil`, appends its `form` and keeps its `know`; the branch `pred != pagescheck.PlanForm` returns `form, know, nil`. `storyExit` itself is not changed.
- `left`, for a story: `storyLeft` when `form` is not empty; else one `r.debt(st, k, l.problem)` per entry of `know[min(len(know), len(kindRows(after, "debt"))):]`.
- `overGate`: the condition `pred == pagescheck.PlanForm && len(form) > 0` becomes `(pred == pagescheck.PlanForm || st.Story != nil) && len(form) > 0`, or a cut between the gate row and the debt would turn the debt into a dead end.
- The comments of `gate` and `left` that say a story has no debt are corrected.

Invariant of the position: the same lines stand in `factory exit check` and in the gate's one return; a form problem of a story still ends as before (`storyLeft`); an account problem never reaches `storyLeft`. Seams R1 kept the free route's debt away from a story for the report's exit (T4); this debt is of the first three stages' exits and is named in the Lead's decisions file.

**What the check does in every state of its input**

| state | `sources` | `product`, `plan` |
|---|---|---|
| no block, an unclosed block, no JSON | named: "route story needs `targets` ..." | named: "`findings of <stage>` has no ```targets block ..." |
| an empty list | named, the same line | every target named |
| a list with no `main`, a blank name, a name twice, no weight | named, one line each | - |
| a weight in another word | kept and printed as written, read as ordinary | - |
| the story has no list (it passed `sources` on an older package) | - | no block in the brief and no check, as for a free plan without a list |
| a listed target missing in the account, or `looks` not a number of 1 or more and `not_looked` blank | - | named, one line per target |
| a target only in the account | - | kept, never a problem |
| two blocks of one stage | the last live one counts | the same |
| a later stage revises the list's row | the list is still read from the first stage's own last live row | the reviser's row is its own; its account is still owed |
| the record cannot be read | `next` and `exit check` stop there already | the same |

A list problem left after the one return ends as every gate problem of a story does (`storyLeft`): `dead_end` in live, `stopped` in comparison; without a list the rest of N2 is absent, and the free route ends a plan with no list the same way. An account problem left after the one return is a `debt` row and the story goes on: no new stop (T7).

**Edges**

| edge | what happens | invariant |
|---|---|---|
| a story with one target | a list of one, `main`; both accounts have one entry | a scope of one part is one target |
| a target a stage adds | it stands in that stage's account; `part_account`/`plan` puts it on the planner's list too | the list is the least, never a limit |
| a target no stage looked at | its reason stands in both accounts, in `findings`, which the report stage reads whole; code never drops it | no loss is silent in the record; whether the answer names it: F-f |
| no stand | `product` writes `not_looked` with that reason for each target and passes; `plan` still plans the checks | a gate never forces an invented look |
| comparison mode | nobody is asked: the account's door is the stage's own | T9 |
| a target in the account under another name | the listed one is named as missing | names match trimmed and without case, never by paraphrase (`journal.SameTarget`) |
| a double act no source speaks of | a target with no requirement; what is seen goes the road of a bug-or-not question | an expectation has a source |

project differs: a product with no page (a service, a library, a job) -> its targets are calls, commands and roles; a project that keeps its own scope list (a feature map, a checklist) -> the performer finds it as a source and lists from it, in its names; a project's word for a weight -> kept.
free agent: not worse: the list says the least to look at and leaves the way to the stage. Outside a flow: the free request keeps its list, block and gates byte for byte, and the rule of the list becomes one row both routes read.

**Tests** (package `tools/free`, strongest first)

- test: N2-1 `TestStoryTargets`, a table over the stage and the text of its row, each case through `ExitCheck`: the states of the table above, with two cases more: a list row revised at `product` (the list is kept, the account still owed), and an account missing twice in comparison mode (the story ends `done` with one `debt` row more, never `stopped`); each named case holds the target's name or "needs `targets`" and `targetDoor`; the cases that must pass print "nothing is missing". It walks the door: after the row is added as the door says, the check passes.
- test: N2-2 the same table: a withdrawn row that held a good block, and a second live block that is broken after a good one, are both named (a stale or a broken last block is never a pass).
- test: N2-3 a story whose `sources` rows hold no block and whose step in flight is `plan`: the brief holds no "## The request's targets", and the exit names no target.
- test: N2-4 `TestStoryGolden`: the fixture of `briefs` gets a list of two targets at `sources`; `product` and `plan` pin the block with both lines, their weights, the story's opening words and their own `part_account`; `sources` pins the rule and the form. `TestStoryBriefParts` holds as it is: no story brief says `plan.json`, `work.json` or "checker", and every page named is in the folder (`red-analysis`, named by `part_scope`, included).
- test: N2-5 the free route: in `tools/rows/testdata/briefs/golden.json` only the slots change (`targets_rule` as the part `part_targets` in the three planner cases, `road_scope` as the text `The plan lists` in the two scope cases) and no `want` changes; `testdata/story/shared-free.json` is unchanged; `tools/rows/testdata/briefs/amend-rows.txt` gains `part_targets` (`tools/rows/brief_test.go::TestGoldenBriefs` and `TestPartRows` read them).
- test: N2-7 `TestStoryGolden`: the golden of `report` holds the two sentences of N2-a item 7.
- test: N2-6 `TestSharedParts`, its missing-line case: with an eleventh line in `part_road_story`, a row that loses one line is named "has no line 11" (now "line 10").

Order and volume (review fix 11): write N2-1, N2-2, N2-3, N3-1, N1-2, N2-6 first, then the one rewrite of the story golden (N1-4, N2-4, N3-3, N2-7) and N2-5. The pins on role text that the golden already holds whole, N1-1, N1-3 and N3-2, are not written. Against the whole branch over `main` the test lines stay under the code lines (3815 to 4299 by the review's count).

Fixtures the check reaches: `story_test.go::leadIt` leaves the list at `sources` and an account at `product` and `plan` in its default batches; `TestExitCheck` adds the list where it expects "nothing is missing"; a test of `story_gate_test.go` or `story_rows_test.go` that writes these stages' rows itself gets the same two drafts from one helper. No assertion is loosened.

## 4. N3. What a person sees gets a look on the page (D-123CWD, node 3)

**N3-a. Row `performer`/`plan`**: after "name the regression the change could break." add (the place stands before "Read the developer's change", the span `TestStoryLinesName` reads):

> Where a requirement or a target has something shown to a person who uses the product (a screen, a page, a message, an email, a document; output only a program reads is not), at least one of its checks is a look by hand on the page itself, with the steps that person makes, beside any check through the API and any automated one. A refusal or a message is looked at where the person meets it, and for how long it can be read. Read `%(task)s/pages/%(test_page)s.md` and `%(task)s/pages/%(view_page)s.md` before you choose these checks. With no stand the look stays in the plan.

**N3-b. Row `performer`/`tests`**: after the sentence "Automate the checks marked automated, walk those marked by hand on the stand ..." add:

> Before the first check that is a look on the page read `%(task)s/pages/%(test_page)s.md` and `%(task)s/pages/%(view_page)s.md` whole, and make the look by them, as a person does, on the page itself: a call to the API or an automated test is not that look.

**N3-c. Code**, `tools/free/story_brief.go::storyOwn`, two fillers: `"test_page"` gives `r.table[0].TestPage`, `"view_page"` gives `r.table[0].ViewPage`. `r.table` is loaded by `newRunner` for every request through `freeTable`, the same reader and the same row that `planner` and `checkPlan` use (fact 9). The slots in a stage's own row say that it is handed the pages, never a stage id in code. Every craft page is already copied into the request's folder (`tools/free/record.go`).

**Not done.** The two ids are not added to `craft` in `data/stages.yaml`: a second place would then name the tied pages. No code checks that a look was planned: that is meaning (T7).

**Edges**

| edge | what happens | invariant |
|---|---|---|
| a story whose behaviour no person sees | no look is owed: the rule's first words bound it | N3 asks for looks where there is a person |
| no stand | the look stays in the plan; `tests` records `not run` with `why`, its existing road | a missing stand never shrinks the plan |
| the project has its own word for the mode or the level | its word stands in `mode` or `level` (both keep unknown words), the look is still on the page | the form is the project's, the look is the craft's |
| only a person can make the look (a device, a paper) | `mode` `person` with `why`, the row's existing road | nothing is dropped |
| a refusal seen on two pages | each page where the person meets it is a way in, a target of N2 | the look is where the person is |
| comparison mode | the stage makes the look itself | nobody is asked |

project differs: a project with no manual checks at all -> the look is the factory's own evidence for the story, recorded in its record; it adds no manual case to the project's set; a project whose automated tests drive the page -> they stay, the look stands beside them.
free agent: not worse: in the thin pass it looked at the page and found the message that vanishes, which one story did not. Outside a flow: the free request has the same two pages tied already; nothing changes there.

**Tests** (package `tools/free`)

- test: N3-1 `TestStoryBriefParts`: with the first row of the package copy's `free-stages.yaml` changed to two other page ids of the index (by `swap`), the briefs of `plan` and `tests` name those two pages: the names come from that one row.
- test: N3-2 the same test on the shipped package: the briefs of `plan` and `tests` name `pages/deep-look.md` and `pages/manual-pass.md`; `sources` and `product` name neither; "on the page itself" stands in both.
- test: N3-3 `TestStoryGolden`: the golden is written anew for `plan` and `tests`.

## 5. Otherwise

| choice held or read | known cases | any other case |
|---|---|---|
| where a build is read | the command of the project knowledge; a version route, a header, a page, a printed version | any other answer of the product through its interface is taken, `build_from` names it; none -> unknown, the question |
| the value of `build` | the product's own identifier; `unknown: ...` | kept as written, code compares nothing |
| what a target is | page, call, command, role, scenario | any part the stage names; code reads the name only to match it |
| `weight` | main, ordinary | kept and printed as written, read as ordinary; none is `main` -> named |
| `not_looked` | any reason | kept; never judged |
| a norm of a double act | a source, common practice | none -> a target with no requirement; what is seen becomes a question, never a verdict |
| shown to a person | screen, page, message, email, document | the planner judges by the meaning of the sentence; in doubt a look costs little and is planned |
| `mode` of a look | manual, person | the project's own word, kept |
| the tied pages | the two of the free table's first row | another id of the index is followed; an id outside the index is refused where the free table is read today |
| the answer on how a build is named | a command, a place, "it has none" | any words go verbatim into a text row of knowledge |
| mode of the run | live, comparison, night | none of the three nodes asks at a stop of its own |

## 6. The three questions of BOOT and the pass through RULES.md

The three answers stand at the end of each node (`project differs:`, `free agent:`). On a harness no package file names, all three nodes work: nothing in them reads the harness.

| heading of RULES.md | node | answer |
|---|---|---|
| Minimal code | all | what gets worse without it: N1, a story reads a protected folder and the run is void; N2, seed S-D2 was lost in both stories and card 20 in one; N3, S-D3 was lost in one. N1 and N3 are text with two fillers; N2 calls functions that exist |
| Refusals and doors | N2 | the door is the stage's own `factory record add`; every input state has a move |
| Text shown to a person | N1 | the question goes by the one list, in the stage's words |
| Contracts between code and roles | N2, N3 | code reads a fence and field names, never wording; paths are given |
| Identity and evidence | N2 | a count of looks is the stage's word, never shown as coverage |
| Delivery and reporting | N1 | an unknown build is said once and blocks nothing |
| Measurement and money | all | spend per stage: `cost.txt` holds the before, the repeated pass the after |
| Writing factory code | all | `assignments.yaml` holds `\n` and `\"`: written with Edit, never through a shell string |
| Universality across projects | all | `project differs:` per node, section 5 |
| One action, one way, everywhere | N2, N3 | one form, one rule text, one block, one place for the pages. Twins: the free stages keep theirs |
| Continuity between stages | N2 | producer and reader in one commit; the empty outcome is a `not_looked` reason |
| Changing the factory | all | the table of invariants goes into the commit or the report |

## 7. Readers of what changes

From the brief's list, measured there at d66de041; I add what I read or searched.

| file | readers | effect |
|---|---|---|
| `data/assignments.yaml` (19 readers in the brief) | `tools/free` brief makers | changed in this part |
| | `tools/free/story_brief_test.go` with `testdata/story/golden.json` | changes: N1-1, N1-3, N1-4, N2-4, N2-6, N3-1 to N3-3 |
| | `tools/rows/brief_test.go` (`TestGoldenBriefs`, `TestPartRows`) with `tools/rows/testdata/briefs/golden.json` and `amend-rows.txt`; `testdata/story/shared-free.json` | the golden's slots change and no `want`, `amend-rows.txt` gains one name, `shared-free.json` is unchanged: that is the proof for the free route (N2-5) |
| | `tools/rows/assignments.go` and its tests | unchanged: a kind is any identifier, and a pair of kind and stage stands once; the three added are new |
| | tests of `collect`, `exit_check` and the rest of the 19 | unchanged as far as I can see: a search for the changed sentences finds only the files named here and forge documents; the builder's run settles it |
| `tools/free/story_brief.go`, `story_gate.go`, `brief.go` (0 outside) | their own package | `storyOwn` has two callers, both in this part |
| `data/stages.yaml` (57), `data/record-schema.yaml` (48), `forge/FACTORY.md` (46) | - | not written: no reader is reached. `forge/FACTORY.md` holds none of the words changed here (my search; an estimate: that search had no positive control) |
| `findings` rows with a block | the report stage (it reads all sections); `part_save_story` reads only `kind` `learned` and `question` | unchanged: the block rows carry no `kind`, so they are neither knowledge nor a question |

Blind spots: a reader that pins a brief of a run already made (`measure/`) holds old text and is not run again. `data/assignments.yaml` is a mechanism path, so the diff goes to a critic.

## 8. Forks

Returned; the draft stands on each recommendation.

- **F-a. Where the list and the accounts live.** (1) *Recommended:* the ```` ```targets ```` block in the `text` of a `findings` row, one per stage. 0 schema files; about 10 lines of reader; list and account keep the free route's exact forms and readers. Its weak side: JSON inside a JSON string, which a weaker model may escape wrongly (then `factory record add` refuses the batch and says so). (2) `understanding.affected` for the list, `findings` for the accounts: no schema file, but the list becomes strings, a second form with a second parser of about 8 lines, and the meaning of an existing field shifts (against T4). (3) A new section `targets` with `name`, `weight`, `looks`, `not_looked`: `record-schema.yaml`, `stages.yaml`, `empty-outcomes.yaml`, `record_test.go`, `schema_test.go`, the golden; about 25 data lines, 15 of code, 30 of tests and a critic on the schema. It reads best and is the way to go if the repeated pass shows trouble with (1).
- **F-b. The account check at the exits.** (1) *Recommended:* call `accountProblems` at `product` and `plan`, and `targetProblems` at `sources` (without a list the rest of N2 is silently absent). About 25 lines. A miss costs one return; a second miss ends the story as any gate problem does, which in comparison means `stopped`. The free route carries the same risk with the same check, and the stage sees the same lines in `factory exit check` before it ends. (2) The same call shown under "Seen, not owed": the same lines of code, no return and no stop, but the heading tells the stage that nothing is owed. This is the way back if the Lead reads T7 as "no new way to stop". (3) Text only: about 25 lines less; nothing notices a lost list, which is the failure this node answers.
- **F-c. How `plan` learns that a person sees a behaviour.** (1) *Recommended:* the planner's own judgment, by the words the free planner's `person_sees` has: 0 code. (2) A field per target from `sources`: it changes the free list's form or forks it. (3) A word per requirement: a schema change, and `sources` has not seen the product yet.
- **F-d. The exact words of an unknown build.** (1) *Recommended, drafted:* `build` `unknown: <what was tried>`, `build_from` `the product names no build`: no code. (2) The bare `unknown` of D-122CWD: one condition in `tools/record/proof.go::placeShape` (a bare `unknown` is taken when `build_from` is given), its message and 2 test rows; what was tried then needs another place (`why` of the `runs` row; `evidence` has none).
- **F-e. A product the stage itself started from its own work folder** (a library, a local start; no version route). T1 as ruled gives `unknown`, though the commit is in the work folder and a free agent would name it. Drafted as ruled. *Recommended:* add to N1-a after "the version a command-line product prints": "; for a product you started yourself from your own work folder, that folder's commit, and whether it has changes of its own". One clause, inside D-122CWD's border, but beyond its words "only what the product itself answers". The risk: a stage gives its own commit for a stand it did not start; the words "you started yourself" are the guard.
- **F-f. A target no stage looked at, in the answer to the person.** The record keeps it, but the report row counts by requirement, so the answer may not name it. T10 leaves only T3's words of the report stage in scope, so this is not drafted. *Recommended:* one sentence in `performer`/`report`: "A target of the first stage's list that no look and no result covers is named among what was not checked, with its reason." It costs one sentence and one test line, in N2's commit.

Small choices closed by the designer: the rule text moves into `part_targets` instead of being written twice; `about` is `plan:targets`, beside the existing `plan:change`; the last block of a stage wins, as `NamedBlock` takes the last one in a file; `scopeBlock` belongs to `maker`, since a story has no `Plan`; the pages are read by path.

## 9. Not proven

No stage was run on a stand by this track; I have no shell, and no test or command was run. Open until the repeated thin pass by the Architect (two free requests with the factory against two story runs, `measure/mybooks/seeded/runbook.md`):

1. Whether `sources`, told to list the ways in, names adding from a category or a later page (S-D2) and a double or simultaneous add (card 20), and whether `product` and `plan` then look there.
2. Whether `plan` gives the refusal at the stock limit a look on the book page (S-D3), and whether `tests` sees how long the message stands.
3. The price. The stories stood at 4.93 and 4.43 times the free agent's price; the ceiling is 5. N2 adds looks and checks, N3 adds two pages and walks at `tests`, the dearest stage (3.02 and 2.70 USD). Going over 5 is a real possibility, and I have no number for it (row 9 of the same pass). The measured part of the added reading: `craft/deep-look.md` 9,657 bytes and `craft/manual-pass.md` 13,279 bytes, read at `plan` and in each group of `tests` that looks.
4. Whether a stage keeps to the border of N1 with text alone (F1 of the pass: 27 tool inputs in one run). D-122CWD asks for a live run of the stage as proof of N1: the same pass gives it.
5. Whether the weaker model writes a block inside a JSON string without a return (F-a, F-b): count the `gate_return` rows of the first three stages.
6. All line counts and character counts here are estimates.

## 10. DoD of the build

- The test rows of the order line in section 3 are green (N1-1, N1-3 and N3-2 are not written); `go test ./tools/free/... ./tools/rows/... ./tools/record/...` in `factory/` is the narrow target, the full set runs on CI.
- `git diff --stat` holds only the files of `owns`; in `tools/rows/testdata/briefs/golden.json` only slots change, no `want`.
- The report answers the change checks of section 1, with the length of each stage's brief before and after.
- A fresh critic reads the diff.

## 11. The trail

- memory: thin pass; targets and account; build -- not searched: `python -B forge/tools/memory.py find` is refused on this cloud host (no memory archive).
- Read whole: the brief, `factory/RULES.md`, `forge/BOOT.md`, the review, the pass's `README.md`, `data/record-schema.yaml`, `data/stages.yaml`, `tools/free/story_brief.go`, `story_gate.go`, `story_brief_test.go`, `tools/record/fields.go`, `proof.go`, `tools/journal/account.go`, `tools/exit_check/story_rules.go`.
- Read in part: `data/assignments.yaml` (lines 1 to 136 and 278 to 429), `data/gate-rules.yaml` (G1 to G5), `data/free-stages.yaml`, `tools/free/brief.go`, `gates.go`, `run.go`, `state.go`, `story_test.go` (`leadIt`), `story_gate_test.go`, `forge/owner-words.yaml` (D-122CWD, D-123CWD), `forge/specs/20261224-story-flow-part-S2.md` (to N1), the axes of the frame spec's section 1.
- Not opened: `forge/specs/20261224-story-flow-frame-plan.md`, `20261224-story-flow-seams.md` and `20261224-story-flow-part-S1.md`, except one search in S1. The seams' rulings R1 to R12 were seen only as part S2 cites them: a clash with a ruling S2 does not cite is not excluded.
- Load-bearing facts I add, each read from its carrier: the bare `unknown` is refused (`proof.go::placeShape`, `proof_test.go`); a list field holds strings only (`fields.go::field`); a stage's text may not say `plan.json`, `work.json` or "checker" (`TestStoryBriefParts`), which closes the road of a second plan file; `r.table` is loaded for every request (`newRunner`); an unsolved gate problem ends a comparison story as `stopped` (`atDeadEnd`).
