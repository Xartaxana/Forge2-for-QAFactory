# Brief to the designer: story flow part S, the seam with the free request's fixes (pull request 283)

Written by the coordinator of the story-nodes track, 25.12.2026. Basis: D-131CWD (a decision of the Architect, until the owner's word; `forge/owner-words.yaml`), which rests on W-814CWD (the fixes first, then the repeated thin pass). The draft goes to `forge/specs/20261225-story-flow-part-S.md`.

## Why

The repeated thin pass compares two runs of the free request with two runs of the story flow. Pull request 283 (the sibling track; head 496e82eb, being landed on `main`) changed three things on the free route that the story flow either copies or lacks. Without the seam the pass would compare a story that carries a second text of one rule and a change check that behaves otherwise than on the free route.

## Two trees to read

- The story branch with nodes 1 to 3 and `origin/main` f7add755 merged: the main checkout, `/home/user/Forge2-for-QAFactory`.
- The sibling's head 496e82eb: `/home/user/wt/pr283` (read only). Its own decisions: `/home/user/wt/pr283/forge/specs/20261225-free-fixes-lead-decisions.md` (D4 to D6), its spec and reviews beside it.
- Node 5 (ruling Q51 as a warning) is built and under review in `/home/user/wt/t-11091JOR`; it changes `story_gate.go`, `run.go` (`gate`, `overGate`, `gateRow`), `story_rows.go`. The seam is built over it; say where the two meet.

## What is asked: four items

**S0. The merge.** `main` with 283 merged into the story branch is the coordinator's act. A trial merge of 496e82eb over the story branch conflicts in seven files, one hunk each: `factory/data/assignments.yaml` (the row `free_plan`), `factory/tools/free/brief_test.go`, `changes.go`, `changes_test.go`, `run.go`, `factory/tools/rows/testdata/briefs/amend-rows.txt`, `forge/mechanisms.json`. Write the merge table: per file, what each side changed, which text stands and why. Known: on the story branch `changes` and `lastOnRoute` already take a `leadStage` (the story is led through them), 283 keeps `rows.FreeStage` and adds the guard `if !r.lastOnRoute(st) { return nil }` at the top of `changes`; `free_plan` was cut on the story branch (part T moved the targets rule into the row `part_targets`): take main's row and cut again.

**S1. One home for the build rule.** 283 adds the row `part_build` (kind `part_build` of `factory/data/assignments.yaml`), handed by `brief.go` in the `runs` slot of the free stages that touch the product. Node 1 (part T) wrote its own build sentences into the story's rows: `performer`/`product`, `performer`/`report` and `part_proof`. The story's stages that meet the product render `part_build`; the story keeps only what is the story's own: the record's fields `build` and `build_from` and who fills them. Give a table: every build sentence of the story's rows, and for each: goes (said by `part_build`), stays (the record's own), or reworded, with the new text. `part_build` speaks the free route's words ("its record file", "a need row", "`questions_open`"): say for each such word how a story stage reads it, and whether one neutral wording serves both routes better than a story sentence beside the row (recommended: change `part_build` only where both routes then read right, and name the free route's golden slots that move).

**S2. The story under the same change check.** D-131CWD: one keep or undo question at the route's last exit; the story's own outputs (cases, tests, bug files, the report, evidence) are not asked about; a deletion is always asked. On the free route the plan names the request's outputs (`outputs` of `plan.json`, read by `changes.go::madeHere`). A story has no `plan.json`. Design where a story's outputs are named, in this order of preference: (a) from what the story's record already holds, if its rows carry the project paths of what the story wrote (measure it: which sections carry a path, in which field); (b) a named block in a `findings` row, as the list of targets is carried; (c) anything else, with its price. Errors go toward asking: an unreadable record names no place, a path that begins with a wildcard is no place, a deletion and a file with no hash are always asked. Say what the end print shows for a story (283's `lineMade`), and what a story stopped at a dead end prints.

**S3. The common safety block.** 283 appends the row `part_safety` to every free brief (`run.go`, after the rendered performer text, before `part_factory`). It must reach every story brief the same way, by the same code where possible, and no story row may repeat a sentence of it. Give a table: every sentence of the story's rows (`performer` and `part_*` rows a story renders) that says what `part_safety` says, with the verdict goes or stays (stays only when it says more than the block: say what).

## Rulings before the draft (do not return these as forks)

- No new gate, no new row kind, no new file in the request's folder. A brief line and the existing checks.
- The free route's behaviour and its rows do not change, but for a neutral wording under S1 that both routes share.
- Ruling Q62 stays out. The late answer (node 4) and nodes 1 to 3 are not reopened.
- The three questions of `forge/BOOT.md` are answered for each of S1 to S3: what if the project does it otherwise; not worse than the free agent; what it gives an agent outside a flow.
- Brief sizes: give the bytes of each story brief before and after (the command and its output), since S1 removes text and S3 adds the block.

## Facts measured for this brief

| claim | command | result |
|---|---|---|
| the trial merge conflicts in seven files, one hunk each | `git merge --no-commit --no-ff 496e82eb` in a scratch worktree of the story branch, then `grep -c '^<<<<<<<'` per file | 7 files, 1 hunk each, 5 to 15 lines |
| `lastOnRoute` on the story branch takes a `leadStage` and answers for a story by the last led stage | `grep -n "func (r \*runner) lastOnRoute" -A4 factory/tools/free/ask.go` | `if st.Story != nil { return st.ID == r.led[len(r.led)-1].ID }` |
| 283's `changes` returns at once unless the stage is last on the route | `git diff origin/main...496e82eb -- factory/tools/free/changes.go` | `if !r.lastOnRoute(st) { // once, at the request's last exit, before its answer goes out (D-126CWD)` |
| `part_build` and `part_safety` stand only in 283 | `grep -n "part_build\|part_safety" factory/data/assignments.yaml` in both trees | 283: lines 100 and 238; story branch: none |
| the story's build sentences stand in three rows | search of `the product names no build` in the story branch's `factory/data/assignments.yaml` | rows `performer`/`product`, `performer`/`report`, `part_proof` |
| readers of the touched files outside them | `python -B forge/tools/dispatch.py context --all --owns factory/data/assignments.yaml factory/tools/free/story_brief.go factory/tools/free/changes.go factory/tools/free/run.go factory/tools/free/ask.go` | `assignments.yaml`: 19 (tests and goldens of `collect`, `exit_check`, `free`, `rows`); `run.go`: 3 (`gates.go`, `onboard_test.go`, an archived draft); `ask.go`: 1 (`next.go`); `story_brief.go`, `changes.go`: 0; `assignments.yaml` is a MECH path |

## What the draft holds

Per item: the files and functions, the exact new text of every changed brief row, the edges with the invariant each protects, the tests (name, what they assert, red before), the `otherwise` of every choice, the owns for one builder (or the split, if it does not fit one), an estimate of nonblank code lines, and the forks you could not decide, each as a question with a recommendation. At most 40,000 bytes.
