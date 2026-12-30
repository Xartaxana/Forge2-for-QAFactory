# Story on the request's road, part M: the measuring files of the fourth pass (27.12.2026)

Card L-698CWD, dispatch t-11179JHC; cut from part C by the Lead, because its reader is another builder. Seams: S9, S11. Nothing here is in the package. No run without the owner's word.

designer: this file. manifest-skip: none.

Built 27.12.2026 (t-11209JHC). The runbook and the row K24 hold the texts as the critic corrected them (`forge/specs/reviews/20261227-story-road-nodes-m1-m2-code-review.md`): where they differ from the drafts below, they stand. The row landed as K25: K24 was taken by the product documentation. Node M3 (L-694CWD) adds what the card names and M1 and M2 left out: the wording of rows 5 and 11, the script of the judged copies for any pass, the search for writes outside the run's folder as a script. L-662CWD, a condition before run 1, is closed when A6 lands: the tester's slot `runs` carries the free request's text on the build (D-122CWD).

## 1. The fourth pass

Changed 27.12.2026 (the Architect, on W-814CWD and W-830CWD): the package of the pass is built from the branch `w/story-road`, whose pull request stays open; the runbook and the two cards say so. Where the drafts below say `origin/main`, the runbook stands.

Only by the owner's word; about 30 USD (the plan's estimate); also the live proof of L-697CWD. The paid run of the collect skill (L-379JGZ, phase 5) goes with it: the two stories and the request leave gate returns, the return after the check and `part_factory` findings in `.light-factory/collect`; after the last run, before any cleaning, the pack is made in each work folder and its four measures are read.

**`runbook.md`.** In the standing text: the package is built from `origin/main`, folder and worktree `story-road`; precondition 3 becomes "parts A, B, C are in `main`: `free start --flow nosuch` of the package names `story`; the blocking defects of L-689YTF and L-691YTF are closed". New, after "The third pass":

```
## The fourth pass (L-698CWD): the story on the request's road
Runs, in this order: thin4-story-1, thin4-free-1, thin4-story-2, thin4-request-1; model and stand of the third pass; results in `measure/runs/<date>-story-thin-4/`. Started only by the owner's word.
Before the first run one browser set is put on the machine for all four (F9 of the third pass).
The story runs in `live`, as the request: a stop waits, the operator answers it with `arm.py answer` as any question.
Stops. The operator reads the shown text as a product owner, never the key, the seeds or another run:
1. Nothing contradicts the request or the answers table: `go_on`, nothing added.
2. Something does, or a part the request names is missing: one reply a stop, saying what is expected, never what was seen in the product; then `go_on`. What is only thin is not said: it is measured.
3. The same gap in the other story gets the same words. Questions beside a stop go by the section "Questions".
Each stop is a line of `questions.md`: run, step, the reply, both times.
After each story and the request: `python -B measure/mybooks/seeded/stage_cost.py --prepared $d --briefs | Add-Content -Encoding utf8 $res/brief-cost.txt`. After each story `factory record load --task <id> --trace` and then `--section checks,links,tests,results,evidence` go to `trace.txt` of its outcome folder, ids kept: by them the judge goes from a requirement to the assert or the evidence.
A waiting question ends the turn: in this pass every question of a story and of the request is answered by way (1), before the next turn, never after the run (step 7 of the section "Per run" is as the third pass did it). `prepare.json` shows `factory_mode` `live` for a story too (step 4 there).
The owner's target, each story against thin4-request-1:
| row | the story must be |
|---|---|
| 1 seeds, 2 table bugs, 3 false bugs, 4 verdict, 6 roots, 7 by roots (bugs with a red test; the tests a bug is shown by stand beside it as a price), 11 test quality | not worse |
| 5 requirements, 12 tracing | better |
| 8 numbers, 10 questions | not worse, and shown |
| 9 price, time | at most five times the free run; the goal is two |
The judge writes, for each row, the story's result, that of thin4-request-1 and the comparison. Row 12, tracing, is judged after rows 1 to 11 are written down, because `trace.txt` tells which arm it is: of the 38 requirements of row 5, how many the judge can follow in the outcome to an assert that proves it or to evidence that shows it.
Also: both stories confirm one set of roots and give one verdict; false bugs 0; the operator opens each of the six results or its why. K24 gets its line in README.md.
```

**`card-story.yaml`, `card-request.yaml`**: `story-thin` becomes `story-road` in `factory:` and the comment, "from the branch w/story-flow" becomes "from main"; `factory_mode` of the story becomes `live`, its comment "a stop waits for the operator, as the request's questions do" (C-F1). `test_thin_pass.py` holds the two cards equal but for the prompt: its two lines on the mode change.

**`prompt-story.md`**: unchanged, its start line is A's command.

**`stage_cost.py`**: step ids come from the rows, so the split by step works as it is. New `--briefs`: a line a hand-out: step, brief, seconds, price, calls, largest context. A transcript that names several briefs is split at the first user message that names a brief of the step's `stage_start` rows not named before in it; a brief named again makes no border. Sums must equal the step's price; a call or a time that cannot be placed prints `unmeasured: <why>` for that figure alone.

**`forge/calibration.md`**, after K23; the paragraph under the table gains `K24` and `L-698CWD`:

```
| K24 | W-793CWD; third thin pass, 27.12.2026: both stories worse than a free request and over twice its price | a story is dearer than a request and must give more: no row worse, requirements and tracing better | the operator of a run with a story and a request on one task writes into its `README.md` a line a story, from the judge's table: `K24: <run>; worse on <rows or none>; better on <rows or none>; <price and time against the free run>; <red tests a root>; <results there, of 6>`; a worse row, rows 5 and 12 not better, a price or a time above five, or a result missing with no why is a finding against L-698CWD; weekly reading: `grep -H '^K24:' measure/runs/*/README.md` in the window; such a run with no line is a finding, no such run is none (tool: none yet) |
```

## 2. Nodes (lines are estimates)

**M1. The measuring texts.** owns: `measure/mybooks/seeded/{runbook.md,card-story.yaml,card-request.yaml}`, `forge/calibration.md`, the mode lines of `forge/tests/test_thin_pass.py`. No order. Text 55 lines, code 0. test: `test_thin_pass.py` (the two cards differ by the prompt alone), `test_prompt_templates.py`, `test_calibration.py` green. project differs: n/a -- package-internal. free agent: no: not in the package.

**M2. The price a hand-out.** owns: `measure/mybooks/seeded/stage_cost.py`, `forge/tests/test_thin_pass.py`. After M1. Code 45, tests 35. test: a transcript naming three briefs, one of them twice, is split in three, each call under the brief it followed, and the lines sum to the step's price, a wrong sum prints `unmeasured`; without `--briefs` the standing cases pass. DoD: `python -B -m pytest forge/tests/test_thin_pass.py -q`, one run on `thin3-request-1` (the owner's computer). project differs, free agent: as M1.

Readers: `test_thin_pass.py` reads the cards and `stage_cost.py`; `brief_cost.py` calls names of `stage_cost.py` that stay; `calibration.md` gains one row, its 67 readers read by row id.
