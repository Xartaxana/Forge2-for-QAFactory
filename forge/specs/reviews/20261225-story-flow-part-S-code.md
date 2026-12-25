# Code review: story flow part S (t-11096JOR)

Reviewed: 2a032cb8 (the merge) and 1e076c3c, fb9b4f9a, 0c756fda, af3018a7 on `w/t-11095JOR`, against `forge/specs/20261225-story-flow-part-S.md` with sections 12 and 13. Paths without a root are under `factory/`.

**Verdict: blocker**, failure_class: spec. One blocking fix, F1, a clause in one brief row: the plan review's B4 was closed in the brief of `tests` and left open in the brief of `reds`, which writes the same rows. The code itself is right as built; F2 and F3 are small and go in the same round.

## Verdict lines

- merge 2a032cb8: fit -- all seven resolutions hold, nothing lost outside the hunks.
- S1 build rule: fit -- the part stands once in `product`, `tests`, `reds`; S1-a and S1-b are r1's words.
- S2 change check: blocker -- F1. The code passes and asks as the spec's Direction of error says.
- S3 safety block: fit -- once in each of the six briefs in three modes; no story row repeats it.
- af3018a7 `beforeRow`: fit -- open list, then change check, then `asked`, then the gate row: the order of 2a032cb8.
- free route: fit -- bytes equal, see Spot-checks.
- spec fit (Q1): blocker -- F1 only.
- silent points (Q2): fit -- the builder's reading of `begins` is the spec's; its limit is note 1.
- seams (Q3): fit -- additive; `next`, `late.go` and `story_gate.go` untouched.
- class completeness (Q4): axes walked -- path spelling, folder, wildcard, deletion, withdrawn, own word in `origin`, mode, dead end, retry, a cut step, a missing road line; neighbours -- the other writer of `tests` rows (F1), the other place that picks a road (F3), the comments beside the changed code (F2).
- tests (Q5): fit -- three mutants killed; the made and asked lists come from the spec, not from the code; no duplicate row. Volume: see note 2.
- duplication and consistency (Q6): fit_with_fixes -- F3. For `begins` none found: grepped `CutPrefix(`, `sameName`, `TrimPrefix(.., "./")` over `tools`; nearest is `paths.Place`, which cuts `#`, `::` and `:<n>` only, so it could not take "file, then a space, then the name".
- code quality (Q7): fit_with_fixes -- F2. `ownPlaces` is about 25 lines at 2 levels.
- hygiene (Q8): fit -- no CR in the diff, English only.
- ratchets (Q9): none raised; under `forge/` the build touches `mechanisms.json` alone.
- architecture and VARIETY (Q10): fit -- one reader each for record, plan and `save.json`; an unread record names no place and everything is asked; nothing stops on an unknown value.
- judgment in code (Q11): fit -- code matches paths; which file is a result is the stage's word.
- one road (Q12): fit -- one `runsPart`, one safety line, one `exitChanges`; the only fork is plan or record. No language, tool or project name in code.
- factory node: fit -- section "RULES.md and BOOT" below.
- otherwise: fit -- cases tried: an `origin` in the project's own word (asked); a test not opening with its file (asked); an `answer` that is no path (names nothing); a folder as `answer` (the report's gate refuses it, `gates.go::gateSave`); night and comparison (carried); no version control (one debt).
- replacement texts: F1, F2, F3 re-read; not re-read: none.

## Findings

**F1 (blocks). An old test repaired by `reds` passes product code unasked.** `data/assignments.yaml`, row `performer`/`reds` (line 27): it orders a `tests` row for an old test the stage changed and names the field `test` with no form. Only the brief of `tests` says "for a test inside a product file, the name first" and "never product code"; the `reds` brief holds neither (checked in `testdata/story/golden.json`), and its form lists only `test: text`, `files: list`. The natural spelling is file first.

Input, a story led to its end in a scratch copy, `src/lib.rs` edited at `reds`:

| the row's `test` (`origin` `existing`, `action` `changed`) | outcome |
|---|---|
| `src/lib.rs::tests::adds` | `done`, 0 questions, `made [src/lib.rs]` |
| `tests::adds in src/lib.rs` | `waiting`, 1 question, `left [src/lib.rs]` |

So every edit of that product file goes unasked, against ruling F3 (b) and B4. The end print still lists the file.

Fix: in that row replace "new or revised: `what`, `test`, `origin` `existing`" with

> new or revised: `what`, `test` (the file by its path from the project's root, then the test's name; for a test inside a product file, the name first), `files` (every other file you wrote for it, by its path, never product code, a folder only when all in it is yours), `origin` `existing`

and write the `reds` entry of the story golden anew. Tried in the scratch copy: `tools/rows` and `cmd/factory` green, `tools/free` red in `TestStoryGolden` alone.

**F2 (does not block, same round). Three comments of `tools/free/changes.go` say less than the code now does.** `madeHere` ("a place the plan names"), `exitChanges` ("in a place the plan names for the request's own results") and `changesNote` ("the results in the places the plan names"): for a story it is the record. In each, "the plan names" becomes "the plan, or a story's record, names".

**F3 (does not block, same round). The free road is picked in two places.** `tools/free/brief.go::part` still calls `m.placed(a.Text, "part_road_free", roadPlaces, slots)`, which is what the new `road` does. Replace that line's call with `m.road(a.Text, false, slots)`. Tried: all 20 free briefs of the dump below stay equal.

## The merge, resolution by resolution

Read by `git show --remerge-diff 2a032cb8`, which repeats the merge and prints what the hand changed: seven files, nothing outside the hunks but one needed `ofFree` in `brief_test.go`.

1. `data/assignments.yaml`, `free_plan`: right -- main's row with part T's cut, equal by script; the cut text stands in `part_targets`. No other row was changed by both sides, and none of either side is lost (all rows compared over base, both parents and the merge).
2. `brief_test.go`: right -- main's assertion and loop, with `ofFree`.
3. `changes.go`: right -- `leadStage` with main's guard; `lastOnRoute` answers for a story by its last led stage.
4. `changes_test.go`: right -- main's once-only cases, with `ofFree`.
5. `run.go`, `gate`: right -- the change check inside the block, with `r.named(st, r.group)` kept from the story side; a dead end asks nothing.
6. `amend-rows.txt`: right -- the union.
7. `forge/mechanisms.json`: right -- the `changes` row is main's, the `install` row the story side's, which only adds "and the story records".

## Seam and class notes

1. `begins` takes any sign but letters, digits and `/_-.~` as the end of the file's name. So a row `tests/a test.py::x` also covers a changed file `tests/a`, and `src/app+x.ts` covers `src/app`. It needs a changed file with no extension whose name opens another file's name; the file is still listed at the end. The spec chose this match over a parser of names; no change asked.
2. Volume, `.go` lines added over `origin/main`: all lines, test 4807, code 4975; nonblank only, test 4590, code 4582. forge/TESTING.md item 5 does not say which count; by the first the branch is inside the rule, by the second 8 over. No cut asked; the next node of this branch has no room for a test without its code.
3. The estimate: 62 against 55 is explained by `beforeRow` and the wider `madeHere`; no line repeats another but F3's.
4. Node 5: the change check's debt stands before the gate row, so `left`'s count does not move; its two test counters skip the no-git line, as r1 says.

## RULES.md and BOOT

The spec's pass (sections 1 and 7) was checked against the diff. Minimal code: each piece has a stated loss without it. Every field read has a producer: `tests.test` has two, and F1 is the second. Closed variety: no list of names entered code. Text agrees with itself: question and prints take one word from the road's row. One action, one way: F3 aside, kept.

The three questions of forge/BOOT.md: S1 -- a project's own way to name a build wins (project knowledge or the person's answer); not worse than a free agent; outside a flow no byte moves. S2 -- the path in the row is the place, whatever folder the project uses; the person is asked once, about what the story did not account for; the free request keeps its `outputs`. S3 -- a document of the project grants nothing, the person's word does; the same block as on the free route. No node reads the harness.

## Spot-checks

- **Free bytes.** One dump test was run in the build and in `git archive origin/main` (6760b843): every free stage, live and not, with and without product tests, then the changes question and two end prints. 20 of 20 briefs are identical; the question and the dead-end print are equal but for the request id; the `done` print has one line more, node 4's late answer, not this part's. The 22 `want` texts of `tools/rows` goldens equal main's.
- **Modes**, `src/s.go` changed at `sources`. Live: 1 question, stage `report`, `waiting`. Night and comparison: 1 question at `report`, `carried`, "nobody was asked: unattended", state `done`. None earlier in any mode.
- **Dead end at the report, then retry.** 0 questions, the file under the stop line in the word `record`; after `retry` 1 question; after `undo` with the file still there a second one, as on the free route.
- **No git.** To the end: 1 debt, at `report`. Dead end at `plan` and at `report`: 0 debts, the line once in `status`. Rows cut right after the debt, then `next`: `done`, still 1 debt.
- **`answer`**: "", ".", "../x", "*", "final message" name nothing; "./docs/report.md" names the file.
- **Missing line 12 of `part_road_story`**: `status` ends in "the row part_road_story has no line 12" after `done` and after `dead_end` alike, so both returns of `changesNote` join the error. No test holds this; the plan asked none.
- Brief bytes, before -> after: sources 11294 -> 13113, product 18373 -> 21203, plan 22341 -> 24160, tests 24836 -> 27842, reds 21728 -> 24493, report 21171 -> 22990: the builder's numbers reproduce.

## Probe

`mutate_once.py --root` in a clean clone at af3018a7, `tools/free/changes.go`, control green each time; the tree was clean after.

| mutant | test | outcome |
|---|---|---|
| `origin != "" && origin != "new"` -> `origin == "existing"` | `TestStoryOutputsAreNotAsked` | killed |
| `"/_-.~"` -> `"/_-~"` | the same | killed |
| `lineStop` in the free word | `TestStoryAsksOnceAtTheReport` | killed |

## Trail

- Read: the spec, its brief and the plan review; the build diff whole, rows by word diff; the merge; `changes.go`, parts of `brief.go`, `run.go`, `ask.go`, `gates.go`, `state.go`, `record-schema.yaml`, `opened/match.go`, `paths.go`; the story's performer rows and shared parts; RULES.md (its long lines cut at 700 characters, Universality whole); BOOT by search.
- `cd factory && go test ./tools/free -run 'TestStory|TestOutputs|TestExitQuestion|TestStopPrints|TestSharedParts'` in the worktree: `ok  	factory/tools/free	39.580s`; the tree stayed clean.
- Scratch: `/tmp/claude-0/s/533862811576/scratchpad/t-11096JOR-1` (`factory` with F1 and F3 applied, `main`, `repo`).
- Not run: CI, Windows, a stage by a model; `universality.py` answered "not judged here: python 3.13, basis 3.12", so its result is CI's.
- The builder's red-before lines were taken as reported, not reproduced; no `similar:` or `friction:` line reached this review.
