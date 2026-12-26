# Spec: one `tests` launch per stand (card L-672CWD, first half)

Brief: `forge/specs/20261226-story-finish-cost-brief.md`. Task t-11112PEF, role designer.
designer: this file is the draft; no code is written before the plan critic has read it.
Plan review: `forge/specs/reviews/20261226-story-finish-cost-plan-review.md`, verdict blocker (its F1, F2). Its fixes F1 to F7 are applied in this revision by the Lead, with its replacement texts R1 to R3 word for word.
Память: not searched: cloud host

**In one paragraph.** The leader already launches `tests` once per group name. So the launches fall to one per stand if the planner makes one group per stand. That takes two sentences of data, one number (`groups_max` 2 -> 1) and the tests that pin them. No Go statement changes. A launch still leads exactly one group. The alternative, one launch leading several groups, is fork F1.

## 1. Meaning, direction of error, invariants

### 1.1 The new meaning

> On a story row, `groups_max` is the most groups of checks the planner may name for one stand; the shipped value is 1. The leader hands the stage once per group, whatever their number.

| | before | after |
|---|---|---|
| `groups_max` on the story's `tests` row | the most groups the planner may name in the story (2) | the most groups it may name for one stand (1) |
| `check_group` | a set of checks that share something | the stand the checks run on, or the stands joined in one group |
| key present or absent | the stage is grouped or not | the same |
| three stands | squeezed into two groups by the text | three groups, three launches |

The key stays. `record/fields.go::body` accepts a row with a group only while `GroupsMax > 0`, so removing the key would make every `tests` row of a story in flight unreadable.

**The `unknowns:` question: does code hold a story's planner to `groups_max`? No.** `story_gate.go` reads `GroupsMax` twice (`groupsLeft`, `notLed`), both times only as "is this stage grouped". Exit G3 has one predicate, S2.1 (each required section has a row or its empty word), which reads no group. `story.go::groupsOf` leads every name it finds; `TestStoryGroups` already leads three and four groups over a limit of 2. Only the free request's plan is held to the number, by `gates.go`. This spec adds no such hold (F2).

### 1.2 Direction of error (written before any code)

**Who decides.** The planner decides which stand a check belongs to. The leader never does: it compares group names for equality and nothing else.

**The planner cannot tell: it errs to FEWER launches.** Stands it cannot show to be separate share one group. This is the safe way because:
- no check is lost: the brief lists every check id of the group, and each run row still names its own `stand`;
- checks that may share an account or data stay in one pair of hands, one after another;
- the wrong case costs one fuller conversation, while the opposite error pays the launch floor again and may split checks that share data.

**The names differ and nobody noticed (`QA`, `qa stand`): the code errs to MORE launches.** Two names are two groups. Folding them would be code judging meaning. The wrong case costs money; no check is dropped and nothing is refused.

**What neither error can do** is turn an unrun check into a pass. The report performer's text judged requirements only, so a requirement with one passed and one unrun check slipped through; 4.3a adds the sentence that names every live check with no result of its own as not run.

### 1.3 Variety walk (axes of the frame spec, section 1)

- axis 7 (stand): held by role. The planner names the stand in the project's own words; an unknown word is kept as the group's name. No stand: one group.
- axis 11 (grouping): held by role, with the number in a data row. "Unknown value -> one group" is the frame's own rule and is kept. The person's word or project knowledge replaces the number.
- axis 9 (who answers): not touched; no question is added.
- axes 1 to 6, 8, 10, 12, 13: no value of theirs is read or written by this node.
- narrows: none. Stands beyond two are no longer squeezed together, which widens.

### 1.4 Invariants touched, each with its change check

| Invariant | How it is kept | Check in the DoD |
|---|---|---|
| Frame axis 11: checks that share an account, data or a results folder without proven isolation stand in one group | the planner's sentence says so, across stands too. The axis's first words, "stage 4 by requirement group", change with this node (LD-10) | D2 |
| AR-29, P27; RULES "A detector never reads wording": code never judges meaning | no code reads a stand's name | D5 |
| AR-1; RULES "Closed variety lives in data" | the number stays in `stages.yaml` and reaches the text by its slot | D1, D3 |
| RULES "Every choice has an otherwise" | section 5 | the critic |
| RULES "a story in flight is never refused because an earlier artifact lacks a new field" | no field is added or removed, the key stays | D4 |
| RULES "A producer and its readers change in one commit" | data, tests and golden go in one commit | D3 |
| RULES "text is added tersely"; added text should remove as much | about 112 words net are added to two briefs; `stage_start_load` is not set, so nothing measures this. The launches saved are the justification | the critic |
| One action, one way | one road for one stand, many and none; no branch | D5 |

**Checks.** This spec adds no check and alters none. G4 (S2.1: owner data, class presence) still runs once per group.

### 1.5 The two required answers

- `project differs:` the number of groups for one stand: the person's word or project knowledge replaces it (the planner's sentence says so; `craft/stand.md` already calls this number a knowledge row with the stage's default behind it). The name of a stand: the project's own word, kept as written. Several stands, one or none: the same sentence covers all three. Paths, formats and lists: n/a -- package-internal.
- `free agent:` would the factory do worse than a free agent with the same rights and tools? No. A free agent tests one stand in one conversation; this node stops the factory from paying for a second one. Outside a flow the node gives nothing and asks nothing: a free request reads neither the `tests` row nor these texts.
- A harness no package file names (W-662LOQ): works. No launch mechanism is touched; the brief is a file the leading agent hands on as today. A harness whose conversation cannot hold a stand's whole list is an ordinary case: the tester moves the checks it has not begun to a new group, which is led next (4.3, E18).

## 2. Awkward inputs

"Existing" means today's code already behaves so and a test holds it.

| # | Input | Behaviour after the change | Invariant kept |
|---|---|---|---|
| E1 | One stand | One group, one launch. | One launch per stand |
| E2 | Several stands | One group each, led one after another in the order the names first appear among live checks. Three stands give three launches; the number 1 bounds groups per stand, never stands. Existing: `TestStoryGroups`. | No check is lost to a limit |
| E3 | No stand (`stand` is `none: <why>`), or no run at all (`no_runs`) | One group. If the planner leaves `check_group` out, `groupOf` gives `all`. Existing. Checks that need no stand (unit level) beside checks of a stand join any group and never get one of their own (4.2). | The stage is always handed; the gate runs once |
| E4 | One check needs two stands, or checks on two stands share an account or data | Those stands join in one group; `executable_where` names each check's stand. One launch reaches both. Run rows name the stand each run used. | Sharing checks stay in one group |
| E5 | A late check, same stand, added by the tester in flight | It takes the tester's own group name. The same launch owes its result. | No new launch for a stand already being led |
| E6 | A late check only another stand can run | It takes a name no check has yet, so `groupsOf` gives it the next number and it is led next. Existing: `TestStoryGroups`, the late check `mail`. If that stand's group was still to come, this is one launch too many: the cheap error. | A late check is led, not lost |
| E7 | A late check with no `check_group` while the group in flight has a name | It falls into `all`. `all` not led yet: it is led next, a launch of its own. `all` already led (an earlier check had no name): it is not led again and no gate names it. The tester's text (4.3) says to write the group's name, and the brief prints that name, `all` included; what still slips is named by the report as not run (4.3a). | Never a pass; a late check is led or named |
| E8 | A late check put into a group whose gate has passed | Not led again, as today. It has no result, so the report names it as not run (4.3a). The tester's text steers away from this. | Never a pass |
| E9 | A check added at `reds` under a new name | `tests` is not reopened; the report's exit names the group once and then records a debt. Existing: `TestStoryEndReadsEveryGroup`, "never led". | A step never goes back silently |
| E10 | A `tests` launch cut with no row written | `handCut` hands the same brief once more. One launch is one group, so the group is whole. Existing. | No return is spent on a cut |
| E11 | A `tests` launch cut with some rows written | The gate runs. A missing section is returned once. If every section has a row but some checks have no result, the gate passes, as today. Before it ends the tester moves the checks it has not begun to a new group (E18); those it leaves are named by the report as not run (4.3a). A fuller launch makes this case heavier: F3. | Never a pass |
| E12 | `resume --choice retry` after a dead end at `tests` | The dead end holds the group number; the same group is handed again with the person's words, then the groups not yet led. Existing: `TestStoryDeadEndInAGroup`. | Words reach their own group only |
| E13 | A story in flight across the package change, its plan already written with two groups on one stand | Both groups are led by name, each with its own gate row; nothing is merged or refused. That story keeps the old price. A brief already handed stays as written; the next one has the new text. | No story is refused or rewritten |
| E14 | The package put back while a new story runs | The same: names decide, and the key is present in both versions. | As E13 |
| E15 | A stand word nobody named before | Kept verbatim as the group's name, compared for equality, shown on one line by `named`. | Every choice has an otherwise |
| E16 | One stand spelled two ways | Two groups, two launches (1.2). | No meaning is judged by code |
| E17 | The planner ignores the text and splits one stand | All groups are led; nobody is refused. It shows as extra `tests` hand-outs (section 7, acceptance). | A cost miss is never a blocked story |
| E18 | A stand's list too long for one launch (120 checks, a small window) | The tester revises the checks it has not begun to one new `check_group` name, their other fields kept; `groupsOf` leads that group next and its brief lists those checks alone. Run by the plan critic: checks `a, a, b`, CHK-2 revised to `a rest`: led `tests/a`, `tests/b`, `tests/a rest`, the story ends `done`. Only checks not begun move: revising a check cascades to the rows that rest on it. A launch that ends without moving them: E11. | No check is lost to the size of a conversation |

## 3. Rows and groups

**How rows keep their group.** Unchanged. `StepOf` reads the `stage_start` row in flight and `record add` stamps its `group_name` on each row. A launch leads one group, so the stamp is right for every row, including `runs` and `evidence` rows, which name no check.

**What the gate reads per group.** Unchanged. `storyProblems` passes the group's name; S2.1 counts the rows of that stage and group in each required section. At the end `groupsLeft` asks the same of every group.

**For the critic of `tests` (LD-5).** "The groups a launch led" is the one name in `group_name` of its `stage_start` row. Its planned checks are the live `checks` rows whose `groupOf` is that name, the list `groupSlot` already prints. Once per launch and once per group are the same thing, so the critic's node needs no list of groups.

**What the record loses.** Two themes on one stand (say, login and cart) no longer have two group names. Their results, runs and evidence are still separate rows tied to checks and requirements. What sharing a group used to say, "these checks share an account or data", moves to the check's `why`.

## 4. The change: one node, one builder

`owns:` `factory/data/stages.yaml`, `factory/data/assignments.yaml`, `factory/tools/rows/rows.go` (one comment), `factory/tools/rows/rows_test.go`, `factory/tools/free/story_test.go`, `factory/tools/free/testdata/story/golden.json`.

Order (LD-4): built after items 2 and 3 of the track, by the same single writer of these files. Find each place by its quoted words, not by a line number: items 2 and 3 move the lines.

### 4.1 `factory/data/stages.yaml`, row `tests`

`"groups_max": 2,` becomes `"groups_max": 1,`. Nothing else in the file changes. `free-stages.yaml` keeps its 2.

### 4.2 `factory/data/assignments.yaml`, `performer` of `plan`

Replace this sentence:

> Put checks that share an account, data or a stand you cannot show to be separate into one group, named in `check_group`; name at most %(groups_max)s groups, one when nothing calls for more.

with:

> Put all checks of one stand into one group, named by the stand in `check_group`: the tests stage is launched once per group. The most groups for one stand is %(groups_max)s, unless the person or project knowledge asks for several launches there. Stands you cannot show to be separate, or that one check needs together, share a group, as do checks that share an account or data; checks that need no stand join any group, and with no stand at all there is one. In a group of several stands `executable_where` names each check's stand. A check that shares an account or data names it in `why`.

The later sentence "In each check give `check_group`, ..." stays.

### 4.3 `factory/data/assignments.yaml`, `performer` of `tests`

Replace these two sentences:

> Revise or stale only the rows of your own group: a group whose gate has passed is not judged again. Every check of the group gets a result.

with:

> Revise or stale only the rows of your own group: a group whose gate has passed is not judged again. A check you add takes your group's name in `check_group`; one that needs a stand outside your group takes a name no check has yet, and gets its own launch. If this launch cannot hold the whole list, revise the checks you have not begun, all to one such name and with their other fields kept: the next launch takes them. Checks whose `why` names the same account or data run one after another. Every check left in the group gets a result; go through this brief's list and the checks you added before you end.

The opening "You are the tester of one group of checks." stays: it is still true.

### 4.3a `factory/data/assignments.yaml`, `performer` of `report`

After the sentence that ends "a requirement with no result and an unknown result are not proven." add:

> A live check with no result of its own is named as not run, with its reason or that none was given, also where its requirement has another result.

Nothing else of that row is this node's: the texts spec (items 2 and 3) edits other sentences of it first, by the same single writer (LD-4).

### 4.4 `part_story` and its `lines`

Unchanged. The group line "This brief is for the group `%(group)s` of the checks: %(checks)s." reads right with a stand's name in it, and it is the list 4.3 points to.

### 4.5 `factory/tools/rows/rows.go`, the comment on `Stage.GroupsMax`

`// GroupsMax 0 means ungrouped, as on FreeStage.` becomes `// GroupsMax 0 means ungrouped, as on FreeStage; else the most groups of checks the planner names for one stand.` No statement changes.

### 4.6 Tests that pin the old text or number

- `rows_test.go::TestLoadShippedStory`: `"tests G4 2 cases ..."` becomes `"tests G4 1 cases ..."`.
- `rows_test.go::TestLoadRefusesBrokenStory`, row "groups_max 0": the text to replace, `"groups_max": 2`, becomes `"groups_max": 1`.
- `story_test.go::TestStoryBriefs`, the wants of `plan`: `"at most 2 groups"` becomes `"The most groups for one stand is 1,"`.
- `story_test.go::TestStoryBriefs`, before its `assignments.yaml` swap (about 5 lines): swap `"groups_max": 1` to `3` in the package copy, make a new runner and expect "The most groups for one stand is 3,". With the shipped value 1, `story_brief.go::groupsMax`, which starts from 1, prints 1 whether or not the row is read: the plan critic's mutant `n = max(n, btoi(st.GroupsMax > 0))` survived `TestStoryBriefs` and `TestStoryGolden`, and this case kills it.
- `golden.json`: in `plan` the sentence of 4.2 with `1` in place of the slot; in `tests` the sentences of 4.3; in `report` the sentence of 4.3a. The new words hold no quote, backslash or line break, so they go in as they stand. Change these passages only.

## 5. `otherwise:` table

| Choice held or read | Known cases | Any other case |
|---|---|---|
| `check_group` word | a stand's name | any word is a group and is led under that word; none is the group `all` |
| The stand of a check | one stand, several, none | needs no stand: joins any group; cannot tell: the planner joins it to a group (1.2); nothing is refused |
| `stand` on a run row | the project's name, `none: <why>` | kept as written; the grouping never reads it |
| `groups_max` | an integer of 1 or more | absent: ungrouped, as today; 0 or less: a package defect that names the row, as today |
| The number of groups the plan names | one per stand | more: all are led, no debt, no return |
| The person's word on groups | "two groups on this stand" | any wording reaches the planner in the request or as project knowledge; the planner reads it, not code |
| A late check | same stand; another stand | E7, E8: led under `all` while `all` is still to come; else named by the report as not run |
| How a launch ends | rows written, no rows, dead end, the list not finished | E10 to E12, E18; no new state is added |

## 6. Readers

### 6.1 The Lead's list, `forge/specs/recon/20261226-story-finish-readers.md` (its command and head fb293331 stand there)

**`factory/data/stages.yaml`, 56 outside owns there.**
- `record-schema.yaml`, `free/free.go`, `record/contract.go`, `record/edit.go`, `record/storage.go`, `record/story.go`, `rows/package.go`: unchanged. A search for `groups_max` and `GroupsMax` hits none of them, so they read other cells or only name the file.
- `exit_check/check_test.go`, `free/story_end_test.go`, `record/record_test.go`, `rows/walk_check_test.go`, `rows/walk_test.go`: unchanged. Where they touch the number they read "above 0", or they use `free-stages.yaml`.
- `free/story_brief_test.go`: unchanged; its pinned file `golden.json` changes (4.6). `free/story_test.go`, `rows/rows_test.go`: change (4.6).
- `forge/FACTORY.md`: F4. `forge/mechanisms.json`: unchanged, its row speaks of order, routes and craft.
- the files under `forge/archive/`: unchanged, history.

**`factory/data/assignments.yaml`, 20 outside owns there.**
- `free/story_test.go`: changes (4.6). `free/story_brief_test.go`: unchanged; its section and word checks still hold. The new sentences order no section's row, and they stand before the passages that `TestStoryLinesName` reads.
- `collect/collect_test.go`, `exit_check/check_test.go`, `free/ask.go`, `free/brief_test.go`, `free/ceiling_test.go`, `free/run_test.go`, `free/state_test.go`, `rows/assignments.go`, `rows/assignments_test.go`, `rows/free_stages_test.go`, `rows/package.go`, `rows/rows_test.go`, `rows/walk_check_test.go`: unchanged. The old words stand in no Go file but `story_test.go`.
- `forge/mechanisms.json`: unchanged. `forge/universality-names.json`: unchanged; the new words hold none of its tokens. The three files under `forge/archive/`: unchanged, history.

**`factory/tools/rows/rows.go`, 1 outside owns:** `forge/archive/20261215-pr101-piece2-integration-node.md`, history. A comment alone changes.

**The other files of that list** (`gate-rules.yaml`, `craft-pages.yaml`, `story*.go`, `next.go`, `run.go`, `fields.go`) are not changed, so their readers owe nothing.

### 6.2 Readers of the old meaning, by name

The Lead's second command ended in a usage error (`--changes` is not taken there), so I searched by hand: Grep `groups_max|GroupsMax|check_group|group_name|groupsMax|\.Group\b` over `factory/`.

| Reader | What it takes from it | Answer |
|---|---|---|
| `rows/rows.go::readRoutes`, `rows/free_stages.go::cellProblem` | an integer of 1 or more | unchanged: 1 passes |
| `record/fields.go::body` | above 0: a row needs its group | unchanged |
| `free/lead.go` | copies the number | unchanged |
| `free/story.go::groupName`, `::leadStory`; `free/run.go::afterGate`; `free/story_gate.go::groupsLeft`, `::notLed` | above 0: grouped | unchanged |
| `free/story_brief.go::groupsMax`, `::storyOwn` | the number for the planner's slot | unchanged code; prints 1 |
| `free/run.go::stageGroups`, `free/gates.go`, `free/brief.go` | the free table's own number | unchanged: `free-stages.yaml` |
| `free/story.go::groupOf`, `free/story_gate.go::groupNames` | `check_group` as a word | unchanged |
| `free/entry.go`, `free/state.go`, `free/story_rows.go` | `group_name` for a label or a row | unchanged: they show the stand's name |
| `data/record-schema.yaml`, `checks.check_group` | type `text` | unchanged |
| `cmd/factory/record_cli_test.go` | a check in the group `login` | unchanged: any word is legal |
| `craft/stand.md`, "How many groups of checks run at once ... else the stage's default" | another number: groups running at once | unchanged, and not the same number as `groups_max`: groups are always led one after another, so a knowledge row "three at once" must not become three launches. For that 4.2's exception reads "asks for several launches there" |
| `craft/stand.md`, `craft/check-selection.md`, `craft/test-data.md`: sharing checks get one `check_group` | the rule for sharing | unchanged and still true: 4.2 keeps sharing checks in one group |
| `craft/test-code.md`, "a test file another group of this stage is changing" | several groups may exist | unchanged: true with several stands |
| `data/assignments.yaml`, the idle rows for the case author and the tests critic ("of one group") | one group per step | unchanged: still true; the critic's row belongs to item 4 |

### 6.3 Blind spots (`.claude/agents/critic.md`, Review form and plan gate)

- Search over READER_ROOTS less RECORDS, outside `factory/`: `groups_max|GroupsMax|check_group|groupsMax`, case-insensitive, over `forge/*`, `forge/tools`, `forge/tests`, `forge/hooks`, `.claude`, `.github`, `measure/tools`, `CLAUDE.md`, `AGENTS.md`: 3 hits in 2 files. `forge/FACTORY.md` has 1, the free request's row, which stays true. `forge/tools/ci.py` has 2, its own function `check_groups`, unrelated. These hits are also the positive control.
- Transitive readers: the planner's brief carries the number to the planner's `checks` rows, and those to `groupsOf`; covered in 6.2.
- A built path or name: the slot name `groups_max` is matched as `"%("+name+")s"` in `storyOwn`; the name does not change.
- Pinned value: `"groups_max": 2` or its print stands in `rows_test.go` (2 places), `story_test.go` (1) and `golden.json` (1); all in 4.6. `free_stages_test.go` and `walk_test.go` pin the free table's 2 and stay.
- Short stem: `group` alone is a common word and owes nothing; I read its hits in `craft/` and `assignments.yaml`.
- Prose with the old meaning, found by the plan critic's search `by requirement group|групп\S* требований` (field names alone missed it): `forge/BOOT.md`, Stages (1); `forge/FACTORY.md` (3: the diagram and the row of section 3, the paragraph "Тупик"), beside its row of section 11; the frame spec, section 1, axis 11 (its first words, and the key `parallel_max`). All are answered in LD-10. The older parts of the story flow spec are history.
- Stale base: `base fb293331 is origin/main: no` -- it is the track's own branch (LD-1). Whether the branch has moved since is `estimate`: `git log --oneline fb293331..HEAD -- factory/`.

## 7. Size, tests, DoD

**Size.** 0 nonblank lines of Go statements; 1 comment line; 1 number in data. Words (counted by `split()` over the replacement texts): `plan` 33 -> 107, `tests` 28 -> 116, `report` 29 more; net about 191 words (the old counts are the plan critic's; for the Lead: `git diff --word-diff factory/data/assignments.yaml`). Test edits: 3 literals, about 5 lines in `TestStoryBriefs` and 3 passages of the golden. No lock, error return or caller comes with it.

**`test:` lines, strongest first.** No new test function: the behaviour that code owns is already held, and a table longer than the change would be a defect.
- test: `TestStoryBriefs` -> the planner's brief says "The most groups for one stand is 1,", and "... is 3," with the row's number swapped to 3 (4.6). The second case alone guards that the number of the `tests` row reaches the text of `plan`.
- test: `TestLoadRefusesBrokenStory`, "groups_max 0" -> refused, the row named. Its search text must follow the new value, or `edit` finds nothing to break.
- test: `TestLoadShippedStory` -> the row reads `tests G4 1 ...`: the shipped default.
- test: `TestStoryGolden` -> both briefs word for word.
- held with no edit: `TestStoryGroups` (E2, E3, E6), `TestStoryDeadEndInAGroup` (E10, E12), `TestStoryEndReadsEveryGroup` (E9).

**DoD.**
- D1. `grep -c '"groups_max": 1' factory/data/stages.yaml` prints 1; `git diff --stat factory/data/free-stages.yaml` prints nothing.
- D2. `grep -c 'as do checks that share an account or data' factory/data/assignments.yaml` prints 1.
- D3. In `factory/`: `go test ./tools/free ./tools/rows ./tools/record` passes; data, tests and golden stand in one commit.
- D4. `TestStoryGroups`, `TestStoryDeadEndInAGroup`, `TestStoryEndReadsEveryGroup` and every free request test pass with their files unedited, except, in `story_test.go`, the one literal and the case of 4.6 in `TestStoryBriefs`.
- D5. `git diff` over `factory/**/*.go` less `*_test.go` shows the comment of 4.5 and nothing else.
- D6. No Cyrillic and no number of the measured runs in the `factory/` diff.
- D7. The commit names the invariants of 1.4 (RULES, Changing the factory).
- D8. `grep -c 'is named as not run' factory/data/assignments.yaml` prints 1; `grep -c 'asks for several launches there' factory/data/assignments.yaml` prints 1.

**Acceptance of the aim.** Unit tests cannot show that a planner follows a text. The third pass does (A4 of the analysis): in each story's `stages.jsonl`, the distinct `group_name` values of the `stage_start` rows of stage `tests` equal the number of stands, one on MyBooks; a name beyond the stands is read (a late group, the moved rest of a list). Rows are not counted: a retry after a dead end has none of `returned`, `cut`, `answer` either. If a planner still splits one stand, F2 is opened with that case.

**A premise the Lead should confirm (`estimate, not verified`).** The carriers say pass2-story-2 had two `tests` conversations. They do not say these were two groups; a gate's return or a cut also makes a second conversation, and this node would not remove that one. The run's rows are not in the repository. For whoever holds that run: `grep '"kind":"stage_start"' stages.jsonl | grep '"stage":"tests"'`, then read `group_name`, `returned` and `cut`. The design does not depend on the answer; the expected saving does.

**Why the free request's `free_check` is not the same class.** Its groups are sets of craft pages, each given to a separate judge so that two looks at one result stay independent. Its number bounds judges, `gates.go` enforces it, and `run.go::stageGroups` walks the plan by number. No group there stands for a place where checks run, so "one per stand" has no meaning for it.

## 8. Forks

**F1. How launches become one per stand.**
- (a) The group is the stand, by data and text (this spec). 0 lines of Go. The record loses the names of themes inside one stand (section 3). It rests on the planner following a sentence.
- (b) Groups stay themes and one launch leads all groups of a stand. It needs a stand on each check, a list of groups on the `stage_start` row, a group for each written row (`runs` and `evidence` rows name no check, so the tester would have to say it), and a gate, return, dead end and retry per group inside one launch: `story.go`, `story_gate.go`, `next.go`, `run.go`, `record_cli.go`. About 90 to 130 lines, `estimate`. It keeps theme names and a gate per theme, and it rests on the planner naming the stand just as (a) does.
- Recommended: (a). It holds on every input of section 2, and (b) buys only finer labels.

**F2. Should code hold the planner to one group per stand?**
- (a) No; the third pass shows whether the text is enough.
- (b) A debt at the plan's exit when groups outnumber the stands named by run rows. About 25 lines, `estimate`, and a new gate row, which the brief excludes. It would compare spellings of stands and could return a right plan.
- Recommended: (a).

**F3. A launch that ends early with a row in every section but without results for some checks (E11).** The gate passes today; the report names those checks not proven. One fuller launch puts more checks at stake.
- (a) Leave the gate; the tester's text now ends with "go through this brief's list before you end".
- (b) G4 also asks a result for each obligation of the group. That is a gate predicate, outside this brief, and belongs to the later node N6.
- Recommended: (a), and count checks without a result in the third pass.

**F4. `forge/FACTORY.md`, the owner's design document, says otherwise in three places.** Section 11 has the row "Параллельных групп на стадии тестов | 2 | `stages.yaml`, `parallel_max`"; no such field exists and groups run one after another. Section 3 says "по группам требований" in the diagram and in the row of stage 4.
- (a) The Lead corrects them in the same pull request. The row of section 11: "Групп проверок на один стенд на стадии тестов | 1 (группы идут по очереди) | `stages.yaml`, `groups_max`"; in section 3, "по стендам" in both places. The promise of two performers per group (S1-8) is not touched.
- (b) Leave the document until the owner reads it.
- Recommended: (a), shown to the owner as a change of her document.

## 9. Small choices closed by the designer

- The number goes to 1 and keeps its slot, rather than a fixed "one" in the text: a project or a later card can change it as data, and no idle number is left in the file.
- The key is not renamed: a rename would touch both tables' readers for no gain.
- A joined group's name is the planner's choice; no form for it is given.
- Craft pages are not edited: their sharing rule stays true, and they serve both roads.
- `executable_where`, an existing field of `checks`, carries a check's own stand; no field is added.

## 10. What I noticed in the brief

- Its goal speaks of results "written per group" and of "the groups a launch led", which assumes several groups in one launch. Under F1 (a) a launch leads one group, so points 3 and 4 of the brief are met by existing code. LD-5 stays right in substance; its list has one entry.
- The readers file has no search by changed name (a usage error stands in its place); 6.2 supplies it.

## 11. Reading trail

- Read whole: the brief, `.claude/agents/designer.md`, the analysis, the readers file, the Lead's decisions, `factory/RULES.md`, `stages.yaml`; `story.go`, `story_gate.go`, `story_brief.go`, `next.go`, `run.go`; `story_test.go`, `story_brief_test.go`, `story_end_test.go`; `exit_check/story_rules.go`, `trace.go`, `predicates.go`; `craft/stand.md`, `craft/check-selection.md`; the briefs of items 2 and 3 and of item 4.
- Read in part: `assignments.yaml` (performers, critics, `part_story`, `part_proof`), `record-schema.yaml` (`checks` to `reds`), `gate-rules.yaml` (G1 to G5), `rows.go`, `rows_test.go`, `record/fields.go` (`body`), `story_gate_test.go` (to `TestStoryGroups`), `forge/FACTORY.md` (sections 3, 10, 11), the frame spec (section 1), `checks.txt` and `README.md` of the repeated pass, `universality-names.json`.
- Searched: the names of 6.2 over `factory/`; the search of 6.3; `Every check of the group gets a result|Put checks that share|name at most|tester of one group` over `factory/`: 4 matching lines, 2 in `assignments.yaml` and 2 in `golden.json`; `group` over `craft/`.
- Not run: no shell. No test was run and no hash taken; the line and word counts are estimates.
