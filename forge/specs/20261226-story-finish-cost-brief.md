# Brief to the designer: one `tests` launch per stand (card L-672CWD, first half)

Source: `forge/specs/reviews/20261226-story-finish-analysis.md`, item A1 and section 1 point 2. The owner said yes to building it (W-835CWD, cited by id; not in this branch yet). Her narrowing W-834CWD: the performers of a story do not talk to each other, everything passes through the story record; so the second half of A1 (one performer for `sources`, `product` and `plan`) is NOT designed. Her standing word W-794CWD: we do not build a harness, we do not control the agent fully, and we still do not want much code.

## Goal

One launch of the stage `tests` per stand, in place of one per group of checks. A story's price is a floor per performer launch, not per check. Results stay written per group of checks in the story record; the gate still judges every group's obligations; only the number of launches changes.

## What is measured (facts: the Lead's, with their carrier)

- 58 checks in one `tests` launch cost 3.20 USD; 57 checks in two launches cost 4.98 USD; 16 and 27 checks in two launches each cost 3.02 and 2.70 USD | the table in section 1 point 2 of the analysis; `measure/runs/20261225-story-thin-2/cost.txt` | `tests: 2085.6 s, 3.201552 USD` (story 1), `tests: 1896.4 s, 4.977192 USD` (story 2)
- MyBooks, the measured project, has one stand; the same package gave one group in one story and two in the other | `measure/runs/20261225-story-thin-2/checks.txt`, stage_cost lines | as above
- the `tests` row of `factory/data/stages.yaml` holds `"groups_max": 2` and is the only grouped story row | `grep -n groups_max factory/data/stages.yaml` | `47:      "groups_max": 2,`
- the planner's text tells how groups are made today | `factory/data/assignments.yaml`, the `performer` row of `plan` | "Put checks that share an account, data or a stand you cannot show to be separate into one group, named in `check_group`; name at most %(groups_max)s groups, one when nothing calls for more."
- the leader hands a grouped stage once per group name of the live checks, with a gate row per group | `factory/tools/free/story.go::groupsOf`, `::owed`, `::leadStory`; `factory/tools/free/run.go::afterGate` | read by the Lead
- code that reads `GroupsMax` of a story stage | `grep -n 'GroupsMax' factory/tools/free/story*.go factory/tools/free/run.go factory/tools/record/fields.go factory/tools/rows/rows.go` | story.go 105, 166; story_brief.go 96; story_gate.go 108, 262; run.go 294; record/fields.go 196 (`grouped := stage.GroupsMax > 0`); rows.go 36 to 43, 148
- a check row has `check_group` and `executable_where`; a run row has `stand`; no check field is named `stand` | `factory/data/record-schema.yaml`, sections `checks`, `runs` | read by the Lead
- no code holds the story's planner to `groups_max` (the free request's planner is held by `gates.go`) | `estimate, not verified`: the designer reads `story_gate.go` and says

## What the draft must hold

1. The new meaning of `groups_max` on a story row (or of what replaces it), stated as one sentence, with every reader of the old meaning answered (the readers file below).
2. Direction of error, written before any code: when the leader cannot tell which stand a group belongs to, which way it errs (fewer launches or more), and why that way is the safe one.
3. The awkward inputs, each with its behaviour and the invariant it keeps: a project with several stands; a project with none (`stand` is `none: <why>`, or no run at all); a group whose checks need different stands; a group or a stand named after the launch started (a late check); a retry or a cut step of a launch that led several groups (`next.go::handCut`, `resume --choice retry`); a story in flight when the package changes (a record with gate rows per group already written must go on, never be refused); a word for a stand nobody named before.
4. How rows written by one launch keep their group (today a row takes the group of the step in flight: `story.go::StepOf`, `stepInFlight`), and what the gate reads per group.
5. The planner's and the tester's texts as they must read after the change (`factory/data/assignments.yaml`: `performer` of `plan` and of `tests`, the `lines` of `part_story`), whole sentences, terse.
6. `project differs:` and `free agent:` answers (factory/RULES.md, Universality across projects), the `otherwise:` table, the variety walk, the invariants touched with their change checks.
7. An estimate of nonblank code lines and of data words, counted as `.claude/agents/designer.md` says, and `test:` lines strongest first.

## Constraints

- Minimum code: no new mechanism, gate row, registry, tool or verb. A design that reaches the aim by data and text alone, or by the fewest changed lines of `story.go`, wins; if two designs stand, return the fork with a recommendation and what each costs in lines and in what the record loses.
- The free request's road does not change: its tests pass unchanged.
- The tests critic (item 4, drafted apart) is handed once per launch; this draft only has to make "the groups a launch led" readable from the `stage_start` row.
- `factory/` texts are English, no Cyrillic. No number of the measured runs goes into `factory/`.

## Not in scope

The second half of A1; S1-8 (two performers per group); the critic; stops; any change of gate predicates beyond what the launch unit forces.

## Readers

`forge/specs/recon/20261226-story-finish-readers.md` (the files and the changed names, each with its command). The draft quotes it and answers every reader of a file it changes.

## Память

not searched: cloud host (`forge/tools/memory.py find` is refused there).
