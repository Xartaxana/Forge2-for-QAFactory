# Brief to the designer: the story's critic, node N8 redrafted (card L-335JGZ, its critic part only)

Source: node N8 of `forge/specs/20261224-story-flow-part-S2-later.md` ("each node is redrafted before it is built"), with N9 only as far as the tests critic's brief needs it; `forge/specs/20261224-story-flow-frame-plan.md` point 5 of "What stays one" (the critic is a datum of a stage row; three critics: after the plan, the tests and the report); `forge/FACTORY.md` section 3. Asked by a message of the Architect's session of 26.12.2026 on the owner's word W-837CWD and decision D-142CWD (cited by id; neither stands in this branch): the critic is built for release 2.0.0. Her word W-834CWD: the performers of a story do not talk to each other, everything passes through the story record; the critic reads through the record like every performer. Her word W-794CWD: no harness, little code.

## Goal

With a stage's gate met, the leader hands the critic's brief as a step of its own to a fresh subagent; the critic writes findings into the story record; open findings go back to the stage's performer for a fix round, a bounded number of times; what stays open travels on and is named in the report. The critic stands at `plan`, `tests` and `report`; one cell of a stage row removes it.

## What is NOT built now (the Architect's scope)

N5 (limits and reasons as a whole), N6 (other predicates), N7 (second return, `without`), N10 (stops), N11 (late requirement), N12, N13 (back from the report), D.2 (`document_as_read`, the `documents` digests of N8's step row), S1-12 (`next --self`, row `self_done`). Where N8 as written leans on one of them, the redraft says what stands in its place now, in the smallest form, or drops the line and says so.

## Facts (the Lead's, with their carrier)

- the `critic` cell is `none` on all six story rows | `grep -c '"critic": "none"' factory/data/stages.yaml` | 6
- the reader refuses any other value today | `factory/tools/rows/rows.go`, near `s.Critic != "none"` | `critic %q names no defined row`
- the leader's stage type carries the cell | `factory/tools/free/lead.go` (`Critic, Stop string`) | read by the Lead
- three critic brief stubs stand in data | `factory/data/assignments.yaml`, rows of kind `critic` for `plan`, `tests`, `report` (443, 557 and 459 characters) | read by the Lead
- the record's `findings` section already has the fields `gate`, `mark`, `probe`, `method` | `factory/data/record-schema.yaml`, section `findings` | read by the Lead
- `factory/data/gate-rules.yaml` holds rows G1 to G5 and T1 to T5, all `when: exit`; its reader matches a rule by `when` and the gate id or its dotted prefix | `factory/tools/pages_check/due.go` | read by the Lead
- the gate and its one return | `factory/tools/free/run.go::gate`, `factory/tools/free/next.go::sendBack`, `::startRow` (extra fields of a `stage_start` row) | read by the Lead
- craft pages carry `critic_criteria` | `grep -c critic_criteria factory/data/craft-pages.yaml` | 9 or more
- the report performer's text says "Say in one line that no critic has read this work when none has."; the texts spec of this track (drafted apart, `forge/specs/20261226-story-finish-texts-spec.md`, may not exist yet) rewrites that line in the story's terms so that it holds with and without a critic
- cost, the part file's own estimate, not verified: four critic reads about 900 s and 2.6 USD a story, a fix round 250 s and 0.7 USD, on a story measured at 6.08 and 7.35 times the free agent against a ceiling of five | `forge/specs/20261224-story-flow-part-S2-later.md`, "Cost"; the analysis, section 1

## Seams ruled by the Lead (`forge/specs/20261226-story-finish-lead-decisions.md`)

- LD-5: the tests critic's unit is the launch, never the group of checks. Item 1 of the track (drafted in parallel: `forge/specs/20261226-story-finish-cost-spec.md`, may not exist yet) makes one `tests` launch lead several groups. The critic of `tests` is handed once per launch, after that launch's gates are met; its brief lists the planned checks of every group the launch led, under each group's name; a finding names its group. Write the draft against "the groups the launch led, as its `stage_start` row names them"; how that row names them is item 1's, and the Lead joins the two drafts.
- LD-4: one writer at a time; this node is built last, on the tree that holds items 1 to 3.

## What the draft must hold

1. The step: when the critic is handed (after which gate result), by which rows (`stage_start` with the critic's round), how a retry, a cut and a resume of a critic's step go (`next.go::handCut`, `resume`), and how the leader knows a critic's step ended (what it left in the record). No harness is named; where no subagent can be started the leading agent does the step, and the record says the critic was not independent, in the smallest form that needs no new verb.
2. The data: the value of the `critic` cell per stage and the rows it names (G3.C, G4.C, T4.C in `gate-rules.yaml`, `when: critic`), the reader's change, and the number of fix rounds as a datum with a small default (the third pass is read by round). An unknown `critic` name is a package defect naming the row (the part file's `otherwise`).
3. The three briefs, whole, terse (the stubs are the start): the goal; the pages with their `critic_criteria`; the commands that print the sections; the findings travelling here; at `tests` the planned checks per group and the probe's order (N9: break the test, never the product; on a copy; bytes restored); "you change nothing; quote the line; a defect is a finding with mark `open`; what you did not look at is a note; leave at least one note".
4. Where the critic writes and who else may not: the four fields, the marks, and how "only a critic's step writes them" is held (by the step in flight), with the refusal's door.
5. Rounds and travelling findings: the loop, its bound, what a fresh critic reads in a later round, when a finding travels, who may set `fixed`, what the report lists. Silence (no finding and no note): handed once more, then named in the report, never shown as approval. A finding is never a dead end.
6. Direction of error, before code: when the leader cannot tell whether a critic read the work, it says "not read", never "approved".
7. Edges with invariants: a stage with `critic: none`; a comparison or night run; a critic that changes a file; a critic's finding about an earlier stage's row; a fix round that changes rows of a group whose gate had passed; a story in flight when the package changes (rows with no critic field); the report's critic after `save.json` is written; two critics' findings on one row.
8. The cost per story as this draft builds it (reads, rounds), next to the part file's estimate.
9. `project differs:`, `free agent:`, the `otherwise:` table, the variety walk, invariants touched; an estimate of nonblank code lines and data words (the part file says 120 code, 110 brief); `test:` lines strongest first.

## Constraints

- Minimum code: the step reuses the leader's existing moves (`hand`, `startRow`, `sendBack`, the gate); no new verb, no new tool, no registry. A gate row per critic is data.
- The free request's road does not change: its tests pass unchanged.
- English, no Cyrillic in `factory/`. No number of the measured runs goes into `factory/`.

## Readers

`forge/specs/recon/20261226-story-finish-readers.md`. The draft quotes it and answers every reader of a file it changes.

## Память

not searched: cloud host (`forge/tools/memory.py find` is refused there).
