reviewed:793da737
verdict: fit_with_fixes

Leg B1 of story flow step 2 (diff 471cde89..793da737). Seven fixes, none blocks the merge: no shipped road reaches F1 to F4 before leg B2. All belong in this fix round, before B2 builds on them.

## Findings

**F1. A request whose flow left the package stops every start of the project.** `free/entry.go::standsAt` and `state.go::stepLine` return the error of `ledTable`; `openOthers` passes it up. Probe: a story with a step in flight, its start row's `flow` changed to a word `stages.yaml` lacks. Then `free status`, `free start` of a plain free request and `free start --new` all answer "factory package defect: stages.yaml names no route gone". Only `resume --choice stop` works, and the refusal names neither it nor the request. S1 section 7: "work in flight is not refused"; `ledLabel` already falls back to the id.
Fix: `lead.go::ledTable` returns an empty table for an unknown flow, so labels fall back to the id; `run.go::newRunner` refuses an empty `r.led` with the defect, naming the request. One test row: the list and a new free start still work.

**F2. The brief offers fields the record refuses.** `rows/schema.go::SectionForm` prints `sha256` for `cases`, `runs` and `evidence`. `record/fields.go::checkContent` refuses a caller's `sha256` in any section. Probe: a `cases` row with it -> "unknown or writer-owned field; use record-schema.yaml", and the whole batch is lost; without it, taken. `bytes` is printed too; R6 has it refused from a caller once P2 lands.
Fix: `SectionForm` leaves out the fields code writes. One home for that list, read by `checkContent` too, not a second literal. A key in the schema's data is the cleaner form, if the Lead opens that file.

**F3. Closed words of `about` are not printed (edge 9).** The brief says `- about: about` and `- obligation: obligation`. `fields.go::about` takes only a stage id, a row id or a tag of `about_tags`. Probe: a `findings` row with `about` "the cart page" -> refused, batch lost; `file:a.go` -> taken. The tag list is in `Schema.AboutTags`, unused here, since no field names it by `known_from`.
Fix: in `SectionForm`, for type `about` print "a row id, a stage, or <tag>:<name>, the tag one of: ..." from `s.AboutTags`; for `obligation` print "<check id>.<number of the item of its `then`>".

**F4. A group's brief loses its group silently.** `story_brief.go::groupSlot` takes the name from an earlier `stage_start` row of the same number. The brief is made before that row is written, so every first hand-out at `tests` gets an empty slot and no error; only a return would show it. The test hides this by writing the row by hand first.
Fix: give the name to `groupSlot` (from the caller or one runner field that B2's `leadStory` sets), drop the row loop, and answer a grouped stage with no name by an error.

**F5. Two adapters are kept for ceiling.go alone.** `lead.go::leadStage.freeRow` (its name also shadows the function `free.go::freeRow`) and `state.go::stageLabel`. They also leave `ceiling.go::doneSteps` on `r.table`, so a story's ceiling question would name stages by id. I tried the cut by overlay: five lines in `ceiling.go` (`ceiling`, `stopAtCeiling`, `doneSteps` take `leadStage`; `r.led`; `ledLabel`), `deadEnd` takes `leadStage`, both adapters go. The package builds; one test line changes (`ceiling_test.go:489`, `r.table[0]` to `r.led[0]`). `ceiling.go` and its test are identical on `origin/main` and here.
Fix: make that cut once the Lead confirms the other session is done with the file. Else B2 owns it by name.

**F6. A copied read, a second read and a dead branch in story_brief.go.** (a) `storySlots` copies the read of `request.md`, message included, from `brief.go::slots`. (b) `pageLines` reads the craft index again, though `newRunner` has just read it and kept ids only, and builds a second `fill` beside the one in `storySlots`. (c) The `len(out) == 0` branch of `exitText` cannot be reached: `rows.go::Stage.doors` refuses such a stage by the same `Family` call, and mutant m13 survives.
Fix: (a) one helper `Record.request(s)`, called by both; (b) the runner keeps the index's pages, `pageLines` takes the existing `fill`; (c) delete the branch.

**F7. Four load-bearing mutants survive the whole free and rows packages.** m5 `ledTable` with no refusal of an unknown flow; m6 closed words not printed (edge 9); m7 empty words not printed (S1-5 `leaves`); m8 `bug_answer` dropped from the `stage_start` row (S2 N2).
Fix: in `TestStoryBriefs` add "one of: passed, failed, not run, unknown" and "the empty word no_cases" to `tests`; give `TestStartRowExtra` a runner with `bugs` and pass `r.delivered()`; m5 goes with F1's row. No new test function.

## Edges

1. No `--flow`: fit. No `flow`, no `record.yaml` (tested); the free golden and testdata blobs are identical to 471cde89.
2. Unknown word, `--onboard`: fit; m1 and m3 killed. An empty value is refused as a missing value.
3. No onboarding mark: fit; the same guard, first in order, no folder.
4. Failed Init: fit; m2 killed; no start row, not listed. The folder and the journal entry stay, as with a failed baseline today.
5. Ticket: fit; header and start row agree.
6. Mode: fit; `Init` gets the mode, nothing of Q34 or Q38 done.
7. `ledTable` alone chooses: fit; m4 killed; the unknown flow is F1.
8. Slots: fit for filling; the empty group is F4.
9. `SectionForm`: not whole: F2, F3, F7. Known words with "or your own word" are right; nothing is compared.
10. No performer row: fit; m10 killed.
11. An added field appears: fit, tested.

`part_story` stands word for word in S1-5, `part_why_gate` text and line in S2 N1 (compared by script). `startRow` panics on a set key: m9 killed.

## Verdict lines

- tests: fit_with_fixes -- F7. Three functions, no duplicate row, sources named.
- class completeness: axes walked: unknown value (flow, stage, `about`), absent file, empty value, first against repeated hand-out; neighbours `slots`, `craftFiles`, `ceiling.go`. Leftovers are F1 to F7 or B2's list.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F5, F6.
- CODE QUALITY: fit_with_fixes -- F4, F6(c). No function over 60 lines or 3 levels; the largest is `storySlots`, 33.
- one road: fit -- one maker, one runner, one stage type; code holds no route's name.
- factory node: fit -- `project differs:` and `free agent:` stand in the dispatch and hold; the brief is a file, so an unnamed harness works.
- VARIETY: fit_with_fixes -- F1 stops work on an unknown value; F3 refuses a word the brief never warned of.
- otherwise: `--flow nosuch` -> refused with the list; `--flow` empty -> refused; flow gone from the package -> F1; own word in an open field -> kept; `about` in own words -> F3; no `flow` -> free.
- ratchets, exclusions: no file under `forge/` changed, nothing raised. The `record` allow row of `verbs_test.go` goes, as S1-2 asks.
- architecture: one writer per artifact kept; `shown` of `knowledge` has no reader until B2, as ordered.

## Size audit

445 nonblank added lines, 41 of them comments: 404 of code against 195 (limit 390).

| share | added | estimate | judged |
|---|---|---|---|
| S1-3 (`free.go`, `onboard.go`) | 44 | 45 | on estimate |
| type of S1-4 (`lead.go`, `next.go`, `run.go`, `state.go`, `ask.go` and four more) | 186 | 70 | about 80 are signature or call lines replaced one for one, which the estimate missed |
| step-2 share of S1-5 (`story_brief.go`, `schema.go`, `story_rows.go`) | 215 | 80 | eight slots, each asked by S1-5; the estimate was too low |

Cuts (line counts are estimates but for the first, measured by overlay):
- `lead.go::freeRow`, `state.go::stageLabel`: 10 lines, 7 of them code (F5).
- `story_brief.go::groupSlot`, the row loop: about 6 (F4).
- `story_brief.go::pageLines`, `storySlots`: index read, second `fill`, request read: about 12 (F6).
- `story_brief.go::exitText`, the dead branch: 3 (F6).
- `next.go::walkNotBuilt`: 7, ordered by the dispatch; B2 deletes it.

That is about 31 now, to about 376 lines of code; F1 to F3 add back about 8, so it ends just under twice the estimate. The rest is asked for: `leadStage`, `ofFree`, `ofStory`, `ledTable` (S1-4); `ledLabel` (S1-4, a story's label adds the group); `delivered`, `bugs`, `story_rows.go` (S2 N2, Q7); `startRow`'s merge (Q25); `groupsMax`, `recordCommands`, `leaves`, `exitText`, `pageLines` (S1-5). No test is a cut.

## The builder's choices

- Unknown `--flow` refused with the list: right (S1-3). `--onboard` refused before the onboarding's guards: right.
- No `flow` is a free request: right (edge 7). A flow the package lost is a defect: right for `next`, wrong for lists and starts (F1).
- `*` prints only sections with live rows: right; `rows.go::Stage` defines `*` as "all live sections".
- Tool-written sections not offered: right (R6: a caller's row is refused).
- No grouped stage -> `groups_max` 1: right; the slot must be filled.
- No `check_group` -> `all`: right (S1-4); m11 killed.
- Unreadable record -> no brief: right (Q17); no test holds it (m12 survives), B2's Q17 test must.
- `part_factory` in a story's brief: right; S1-4 has one maker, and the fault road is not the free request's alone.
- `SectionForm` as a method, the import name `storyrecord`: right.
- Group name from the `stage_start` row: wrong (F4). `stageLabel`, `freeRow()`: forced by the ownership ban, not by the design (F5).

## What leg B2 must know

1. `brief(st, k)` has no road for the group's name in, or for `shown` out; the `stage_start` row needs `group_name`, `knowledge` and `seq`. `storySlots` drops `shown`.
2. Take the group of a check (`check_group`, else `all`) from one function, shared by `leadStory` and `groupSlot`.
3. `ask.go::lastOnRoute` reads the plan, then slices `r.table` with an index of `r.led`.
4. `next.go::gateHanded` reads the plan at any stage past the first and dereferences `st.Free` for a group; `handOut` compares with the last row of `r.table`; `lead` after `retry` calls `stages` with group 0.
5. `run.go::predicate` finds no free gate for G1 to G5, so `gateFinds` (a `status` of a waiting story) fails with it.
6. `free.go::closeList` reads the plan; with none it ends a story plainly, without `saveStory`.
7. `listPart` hands a story `part_final_again` and `part_answer_list`, which name `work.json`; `part_ask` speaks of a checker (step 4's test bans both).
8. Delete `walkNotBuilt` and its assertion in `TestStartFlow`.
9. For B3: `TestNamedVerbsAreShipped` does not see that `factory exit check` in `part_story` is no command yet (a row's text is read as prose); B3's own test must run it.

## Trail

- Read whole: both dispatches, the report, the diff, S1, S1-later, seams, `factory/RULES.md`, `brief.go`, `ceiling.go`, `data/stages.yaml`, `data/empty-outcomes.yaml`; in part S2 (N1, N2, N4 by grep), the other touched `free` files, `rows/schema.go`, `record/`, `verbs_test.go`. Not read: the frame plan.
- DoD on 793da737: build and vet silent; `ok` free 16.341s, rows 0.359s, record 1.589s, exit_check 0.594s, pages_check 0.269s, cmd/factory 0.931s.
- Story briefs rendered by overlay; read: `plan`, `tests`, `report`.
- probe: 13 mutants by `go test -overlay`, as the dispatch orders (not `mutate_once.py`); unmutated control: the DoD run. Killed: m1, m2, m3, m4, m9, m10, m11. Survived both whole packages: m5, m6, m7, m8, m12, m13. m10's first form did not compile and was rerun.
- Behaviour probes, same way: a story stopped by the door `next` names -> `stopped`; F1, F2, F3 as quoted.
- CI: none; the branch is on no remote. Its ratchet result is not known here.
- Worktree after all runs: `git status --porcelain` prints nothing. Scratch: /tmp/claude-0/s/647587854664/scratchpad/t-11023EEQ-1.
