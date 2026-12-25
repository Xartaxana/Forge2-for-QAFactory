# Review: the thin-pass files for four runs (t-11043WZE)

Branch w/thin-four-runs-1225 at c82fedc7 against origin/main 4fd13cce. Spec: part D section 6; seams Q42 to Q46.

**Verdict: fit_with_fixes** (0 blocking, 8 fixes before merge). failure_class: `capability` (F1 to F6, F8: runbook), `spec` (F7).

- forge/specs/20261224-story-flow-part-D.md: fit_with_fixes -- the new sentence is what stage_cost.py does; its neighbour still says "first message" (F7)
- forge/tests/test_prompt_templates.py: fit -- `test_every_template_has_a_row` requires the new row
- forge/tests/test_thin_pass.py: fit -- goes red on every wrong world tried
- measure/mybooks/seeded/card-free.yaml: fit -- only the prompt changed
- measure/mybooks/seeded/card-request.yaml: fit -- differs from the story card in `prompt_template` and `factory_mode` only
- measure/mybooks/seeded/card-story.yaml: fit -- a comment only
- measure/mybooks/seeded/prompt-free.md: fit -- LOCAL-1's prompt plus the Q45 paragraph, nothing else
- measure/mybooks/seeded/prompt-story.md: fit -- section 6's start line, then the free text
- measure/mybooks/seeded/runbook.md: fit_with_fixes -- F1 to F6, F8

Questions of the gate:
- tests: fit -- expected values come from the spec's quotes; one new row, a few asserts, no subprocess
- one road: fit -- cards and prompts are data, no shared mechanism changed
- factory node: n/a -- nothing under `factory/` changes
- otherwise: fit_with_fixes -- cases tried: a repeat under a new name (F1), a wrong mode word (F3), the owner unreachable during the request (F4), a request with no answer file (covered, Q44)
- VARIETY: fit -- no code blocks or defaults on an unknown value
- DUPLICATION AND CONSISTENCY: fit -- the prompt text stands twice by Q45, held equal by the sha256 assert; the `$cells` script is needed, since `arm.py compare` names one cell only
- CODE QUALITY: none found: read the test diff and the three here-strings
- class completeness: axes walked: three cards, four runs, each pair, each kind of question, void and repeat, both builds; neighbours: pull request 216, U3's void list

## Findings

All are `measure/mybooks/seeded/runbook.md` unless named. None blocks; all are fixed before merge.

**F1. The comparable block can pass on a void run.** Lines 116-117 fix the four run names. A void run is made again under a new name; pasted as it stands, the block compares the void run and prints `comparable`. Add after line 117:

    A void run's repeat has a new name: put that name into its path here, so that the four paths are the four runs that count.

**F2. The prompt check of the real runs has no command.** Line 130 points to precondition 2's line, whose paths are `thin-check-*`: pasted, it prints True about the throwaway prepares. Replace ", and precondition 2's line on the two runs' `prompt.md` prints True." (lines 130-131) with ", and this prints True twice:" and put this block directly after that line, before "Story against request":

    foreach ($story in $story1, $story2) { python -B -c "import pathlib,sys; f,s=[pathlib.Path(p).read_bytes() for p in sys.argv[1:]]; print(s.split(b'without this line.',1)[-1]==f)" ($free.Replace('run.json','prompt.md')) ($story.Replace('run.json','prompt.md')) }

**F3. A wrong mode has no consequence.** Line 78 says which word is expected, not what to do with another. `compare` cannot see it (the mode is no cell). Add at the end of line 78:

    Another word: do not launch, the Architect is told.

**F4. Owner unreachable: the request is left out.** Line 147 names the free agent and the story only; by Q43 the request is answered as the free agent is. Replace "then the free agent gets `no-decision-yet.md` and the story names it as open" with:

    then the free agent and `thin-request-1` get `no-decision-yet.md` and the story names it as open

**F5. How the request's answer is sent is not said.** Line 84 gives the `answer` command under "in a story ... way (1)" only. Replace line 84 with:

    7. Questions. Read `$w/out/questions.md` or the last reply in `$d/harness/`. In a story, way (2) of the trial is given while it runs. Way (1), and every answer to the free run and to `thin-request-1`, is given after the turn ends:

**F6. The blind judge can learn the runs.** Line 158 keeps only `arms.txt` back. `questions.md` holds the run beside each verbatim question, and the same questions stand in `outcome-*`: the two together name the arm. Section 6 gives the judge `checks.txt`, `cost.txt` and `questions.md` only after rows 1 to 7. The line is older than this branch, in the paragraph it rewrites. Replace line 158 with:

    `arms.txt` (which outcome is which run, each word replaced), `checks.txt`, `cost.txt` and `questions.md` name the runs: all four stay out of the judge's folder until rows 1 to 7 are written.

**F7. Part D, the paragraph "Row 9 per stage", contradicts the code beside the corrected sentence.** It says "transcripts whose first message names a brief"; `stage_cost.py::user_text` reads every user message (review of the thin-pass files, F2), and `calls_by_owner` has two more `unmeasured` cases. Replace "whose first message names a brief of that stage" with "whose user messages name a brief of that stage", and "a brief of a stage with no `stage_start` row makes the split `unmeasured`" with:

    a brief of a stage with no `stage_start` row, a transcript that names briefs of two stages, and a stage whose brief no transcript names each make the split `unmeasured`

**F8. `repeats.md` is walked on whatever build is up.** Lines 164-165 ask for both builds, but line 160 has just left the stand unseeded. A seed walked there reads "not seen" on both builds and is scored a false bug. Add after line 165:

    The seeded build comes back by the block "Switch to the seeded build", the unseeded one by the `apply -R` line above; `& $check` prints the build's word before each walk.

replacement texts: F1 to F8 re-read in place; not re-read: none. F2's command is not run in PowerShell.

## Seam and class notes

- Pull request 216 (w/launcher-arm-1225, 07bc66ec): no hunk of this diff touches its stage_cost fixtures or rows. In `test_thin_pass.py` this diff changes the head and `test_cards_and_prompts`; 216 starts at `rows()` below it. `git merge-tree` of the two ends clean, and 112 tests pass in the merged tree, 216's row over every card (card-request.yaml included) among them.
- The request card keeps the name `mybooks-thin-story`, as Q43 asks; `prepare.json` therefore shows that project name for the request. The run id tells them apart.
- Non-goals confirmed: Q42's ao3-wrapper half and Q46 stand in no file.
- No ratchet row is raised in the diff.

## Spot-checks

| claim | result |
|---|---|
| builder: 24 passed | reproduced |
| free = request = story after its start line | one sha256, 54f045310f04...; the start line occurs once and equals section 6's |
| only `<request file>` left unfilled | reproduced, in the story prompt only |
| prompt-free.md against LOCAL-1's prompt | the diff is the Q45 paragraph and one blank line, before "## What you have" |
| card fields listed in section 6 | hold in all three cards |
| `compare` on synthetic rows made by `arm.draft_print` | story/story and free/request `comparable`; free/story refused; a changed `answers` cell refused |
| the runbook's `$cells` script, same rows | free/story: exactly the six allowed cells; request/story: `prompt` |
| precondition 2's two one-liners | True on the right files; False on the request (first) and on two equal files (second) |
| free run's `factory_mode` is `comparison` | yes, the default in `arm.py::factory_mode` |
| WAITING is still true | `"flow"` and `"bug"`: 0 hits in `factory/tools/free/*.go` on every fetched remote branch; control `"kind"`: 132 on w/story-flow |
| here-strings | open at a line's end, close at column 0; the Python in them compiles |
| Q44 left to the judge | yes; words and order match |
| void list, order of runs, question kinds | match section 6 and Q43 but for F1 to F5 |

`probe: none -- mutate_once.py takes no data target` (three calls on the yaml and prompt files ended `outcome: invalid`, "--target must be a .py file under ..."; nothing was changed). In its place `test_cards_and_prompts` was run in memory with altered loads: control PASS; request in comparison mode, request on another model, paragraph reworded in both prompts, paragraph moved in both, one extra character in the story: all RED.

Not checked: red-before (3 failed) is the builder's word; the CI run was not read.

## Unproven here (no PowerShell, stand or harness)

The operator runs these; each is in the runbook:
- the three `arm.py prepare ... --run thin-check-*` lines and the two one-liners of precondition 2;
- `'thin-check-free/free', 'thin-check-request/free+factory' | ForEach-Object { ... .fingerprint.prompt }`: two equal lines;
- step 4 with `card-$card.yaml`, then `(Get-Content $d/prepare.json -Raw | ConvertFrom-Json).factory_mode`;
- the `$cells` block and F2's line, on real `run.json` files;
- `stage_cost.py --prepared $d` on a real live request.

## Trail

Read: the header; the whole diff; part D section 6; seams section 12; launcher-track decisions rows 18 and 24; the earlier review's F1 lines; runbook.md whole; U3 and LOCAL-1 runbooks; `answers/README.md`; stage_cost.py; arm.py (compare, load_card, fill_prompt, prepare, launch, answer, recount); free.go's start row; pull request 216's diff.

Run (scratch: /tmp/claude-0/s/707928842598/scratchpad/t-critic-follow-1):
- `python -B -m pytest forge/tests/test_thin_pass.py forge/tests/test_prompt_templates.py -q -p no:cacheprovider` -> `24 passed in 1.82s`
- `probe.py` (loads, fills, sha256, diffs), `cmp.py` (compare, `$cells`, one-liners), `mem.py` (altered loads)
- merged tree: the same two files and `test_arm_prepare.py` -> `112 passed in 2.45s`
- `git status --porcelain` in /home/user/wt/int-d -> empty before and after
