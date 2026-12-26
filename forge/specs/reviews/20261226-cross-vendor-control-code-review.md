# Code review (blind second pass, t-11127VTL, L-681YTF): w/t-11115JHC 042f4969 against spec 20261226-exam-model-family r1

Tree: the export of 042f4969 (`scratchpad/L-681YTF-1/code-tree`). The first review was not opened.

## Verdict lines

- w/t-11115JHC 042f4969: fit_with_fixes -- the resolution road, refusals, limit exit and resume checks do what the spec says; 0 blocking findings, 8 non-blocking.
- E1 one resolution per step, exact id everywhere: fit -- `run` replaces `rows` and `doc` after `step_models`; real arm.py run gave one probe for arm and judge; mutant 2 killed.
- E2 exact id unprobed: fit -- a non-family name returns unchanged.
- E3 refusals before any launch, no folder: fit -- `claim_dir` stands after `step_models`, `resume_runs`, `endpoint_check`.
- E4 judge family in `run` and `judge`: fit_with_fixes -- F1, F2.
- E5 endpoints and Codex ids unprobed: fit_with_fixes -- F1.
- E6 resume across versions: fit_with_fixes -- both sides refuse with the spec's texts; F2, F7.
- probe at a limit, exit 3, no folder: fit_with_fixes -- code right; the guide promises it where committed data cannot give it (F4).
- due / `same_model`: fit -- 169 value pairs old vs new, 0 differences; the five role files that name a model match their family bound.
- data rows: fit -- the DoD data check prints `[]`; 4 values in arms.yaml, 6 bounds in sets.yaml, no `exams` row touched.
- Q1 spec fit: fit -- parts 2, 3, 5, 6 read line by line against the code.
- Q2 silent points: fit -- the four extra helpers add no behaviour.
- Q3 seams: fit -- arm.py unchanged; additions local.
- Q4 class: fit_with_fixes -- F1, F8.
- Q5 tests: fit_with_fixes -- F2 (2 of 3 mutants survive); expected values come from spec part 8; 92 added test lines against 116 code lines, within TESTING item 5; no duplicate row found.
- Q6 DUPLICATION AND CONSISTENCY: fit_with_fixes -- F6.
- Q7 CODE QUALITY: fit_with_fixes -- F7; no new function over 60 lines or 3 levels, no dead branch.
- Q8 hygiene: fit -- the five files are LF in index and worktree; no package file.
- Q9 ratchets: none raised -- the diff holds no baseline file.
- Q10 architecture / VARIETY: fit -- one road through `call_arm`; an unknown grammar refuses with the exact id as the way out, as spec part 1 rules. The commit message is not in the export, so its AR naming is not checked.
- Q11 judgment in code: fit -- shape and presence only.
- Q12 one road: fit -- arm and judge share `served_model`; the grammar and harness limits are the spec's named ones (fork F5).
- otherwise: fit_with_fixes -- cases tried: another grammar -> refused; two ids -> refused; a harness exit no row names -> refused; an endpoints key equal to a family -> F1.
- factory node: n/a -- measure/tools only (spec part 0, manifest-skip).

## Findings

**F1. `served_model`: the endpoints test also exempts the judge, and it is case-sensitive.** `measure/tools/seeded.py:1004`. Non-blocking (needs an endpoints key that is a family name; today's three are `subq-*`). The code follows spec step 1 literally, so the spec needs the same correction.
- (a) `launch.endpoints` has a row `opus`, `judge_model` is `opus`, `--model claude-sonnet-5-6`. Measured: 0 probes, the step keeps judge `opus`; the judge spec has no `env` (`spec_for` gives gateway env to `command` only), and its row is `unmeasured: model (row opus, reported ...)`. Every arm is paid and every judge fails, against I-1 and I-2. E5's reason (the env is the examinee's gateway) does not hold for a judge.
- (b) Same row, `--model Opus`. Measured: 1 probe, id `claude-opus-5-6`, `endpoint_check` returns None. The arms run on the default provider and not on the gateway; `--model opus` gets the gateway check.
- Fix: apply the endpoints exemption to the arm's name only, and compare that key as `family_name` compares.

**F2. Two new behaviours have no failing test.** `forge/tests/test_seeded.py`, `test_resume_refuses_a_folder_of_another_version` and `test_judge_subcommand_resolves_the_judge_family`. Non-blocking.
- Mutant 1 (`resume_why`, `seeded.py:675`, the "row with no fingerprint is not counted" filter removed) survives. With it, a cut folder holding one judge row of `arm.py refused` is refused as `its judges ran on none, ...`, and its finished `new` runs are lost. Spec part 1 lists this case as adversarial; part 8 gives it no row.
- Mutant 3 (`judge`, `seeded.py:1058`, the `arms.yaml rows` fallback removed) survives. With it, `judge` on a family arms row and no `judge_model` asks the judge on `opus`: unmeasured after payment. This is spec F11's case.
- Fix: one row in each test; the volume rule leaves about 24 lines.

**F3. Free refusals now come after a paid call.** `run`, `seeded.py:1465-1469`. Non-blocking.
- `--model subq-savant-1.5` with the gateway down: before, `endpoint_check` refused at no cost; now the judge family `opus` is probed first, on every retry. An endpoints model is never resolved, so its check needs no probe result.
- `--resume <typo or finished folder>`: `resume_folder` needs no model id, yet it also runs after the probe. Spec C5 justifies the order only for the version comparison.
- The order is the spec's (part 3, steps 4-8), but `run_model`'s docstring ("after every free check", `:214`) and EXAMS.md section 6, Command ("after the free checks") are untrue.
- Fix: run both checks before `step_models`, or correct the two texts. For EXAMS.md: "after the free checks (all but the `--resume` folder's and the gateway's) and before the first launch".

**F4. The guide promises exit 3 at a probe limit; with committed data it is exit 2.** `measure/seeded/EXAMS.md:101` (Part B step 6). Non-blocking.
- arms.yaml names no `limit_exit` (0 hits; `family_names` hits). Measured with the committed row's keys and a harness exiting 23: `Refuse ... the probe failed (unmeasured: harness exit 23)`, which `main` maps to exit 2; with `limit_exit: 23` added, `Limit`, exit 3. An operator following step 6 waits for a code that never comes, and the driver logs `STOP 2`.
- Fix, replacing "A step cut at its model probe exits 3 ... stops there.": "Where the launch row names `limit_exit`, a step cut at its model probe exits 3 with no folder and no `cut by a limit: <folder> holds` line: a driver waits for the reset and runs the same command again (with the same `--resume`, if any); a driver that resumes only from a printed folder stops. With the committed row, which names none, a limit at the probe is an ordinary refusal (`the probe failed (unmeasured: harness exit <n>)`), exit 2."

**F5. A misplaced sentence in the budget step.** `measure/seeded/EXAMS.md:97` (Part B step 2). Non-blocking. "A newly served version of a family ends it too" stands before the sentence that introduces the reuse, right after "claude-haiku-5-5 arm runs unpriced", so "it" points at nothing. Fix: move it after "... every bare step runs whole." as "A newly served version of a family ends that reuse too (`fingerprint.model` differs): budget the bare step whole."

**F6. A second copy of the neutral judge-command launch.** `probe_models` (`seeded.py:982-988`) repeats `ask_judge` (`seeded.py:926-932`): folder under copies, `task.md`, the `tree none / rules_bundle none` parts, `spec_for(..., "judge_command")`, `call_arm`. Non-blocking. A change to the neutral-folder form must be made twice. Fix: one helper that takes id, arm word, model and prompt and returns row and out folder.

**F7. A docstring understates what the judge check prevents.** `resume_why`, `seeded.py:664`: "would relaunch every judge with no word". `reusable` drops the whole run when `judged_now` fails, so `arm_rows` relaunches the arm runs too (spec part 5: "all relaunched"). Non-blocking. Fix: "would relaunch every new run with no word".

**F8. One reader outside the road.** `measure/runs/forge-roles/all-20261222/run_savant15.py`, mode `judge`: it takes `load_arms` of its own tree and calls `judge_critic` directly, so after the data move it would launch the judge as `opus` and stop at the first unmeasured one. Non-blocking: its header says "kept as run, not as a tool". The spec's readers list leaves measure/runs out except driver copies. Fix: name it in spec part 11 as a record, unchanged.

Observation on the spec, no fix asked of the builder: a probe reporting the family's id beside another model's passes (E3, tested), while a judge session through the same command reporting both would be `unmeasured: model`. If the first real probe names two models, stop before paying for the step.

replacement texts: F3, F4, F5, F7 re-read; not re-read: none

## Seam and class notes

class completeness: surface = "a model name reaching a launch". Walked: arm name, judge name, `judge` fallback, dry-run spec, role file `model:` line (`shape_role` gets the exact id), reuse, resume, limit codes, endpoints, case, whitespace, id grammar, scripts importing seeded. Open: F1, F8.

Behaviour for an exact id: arm rows, print line and fingerprints unchanged. Two changes, both from the spec: a resume with another judge id is refused, and the judge probe costs one call per step.

## Spot-checks

- Real `arm.py` with a fake harness script (no Claude call): family arm and judge -> `('claude-opus-5-6', 'claude-opus-5-6')`, 1 probe; `collected.json` has `harness_cost` and `price: unmeasured: run unmeasured`, as spec part 2 says.
- Paid roads in seeded.py: every `call_arm` caller (`probe_models`, `ask_judge`, `attempt`, `arm_rows`) read; in `run` and `judge` all but the probe run after resolution.
- "16 failed" red-before: attached as a count only, no FAIL lines; it equals the red rows part 8 implies (4 + 7 + 2 + 2 + 1). Not re-run.
- Not verified: what the live harness reports for each family; no harness was called. CI and ratchets: not read, no PR named.

## Trail

- Read: task.md, the spec, change.diff, dod-run.txt, TESTING.md; seeded.py (model, load, Exam, resume, launch, judge, reuse, run, close, due, main); arm.py (fill to collect); arms.yaml; EXAMS.md changed lines; test_seeded.py fixtures and changed tests; all-20261202 run_exam.py and status.py; run_savant15.py. CLAUDE.md and critic.md came as my standing rules; in the tree only their heads were opened.
- DoD: `113 passed, 299 deselected in 72.73s (0:01:12)`.
- `refs.py check`: red with 2 findings, both on `input/before/*.py` (review inputs, not the branch); none on a branch file.
- Probes, `mutate_once.py --root <tree> --target measure/tools/seeded.py`, each with a green control:
  1. fingerprint filter in `resume_why` removed, `test_resume_refuses_a_folder_of_another_version`: control 2 passed, mutant 2 passed, `outcome: survived`.
  2. `ex.served` lookup removed, `test_family_resolves_once_for_the_whole_run`: control 2 passed, mutant 1 failed (`assert (2 == 1)`), `outcome: killed`.
  3. `judge` fallback removed, `test_judge_subcommand_resolves_the_judge_family`: control 1 passed, mutant 1 passed, `outcome: survived`.
- Tree left clean: `git status --porcelain --ignored` empty; sha256 of seeded.py equals HEAD's (7896c7a7...).
