# Plan review: exam model families (forge/specs/20261226-exam-model-family-spec.md at eaf574d1)

task: t-11126VTL, critic, blind second pass (L-681YTF). Read only in the plan-tree export; the stored reviews of this change were not opened. "Part n" is a part of the reviewed spec. The Lead's rulings F1 (a), F2 (a), F3 (a), F4 (a) are taken as decided.

verdict: blocker -- 3 blocking findings (1, 2, 3), each closed by a text edit of the spec; the mechanism (probe, exact id for the whole step, order in `run`) is sound
failure_class: spec

## Findings

1. **The stated way back from a version-changed resume does not work.** Blocks: yes. Place: part 5, "The way back for the Lead: `--model <the folder's id>`"; the refusal text of the judge side; part 8 row 2.
   - Input: a cut folder with arms and judges on claude-opus-5-5; `opus` now serves 5-6; `run --arm new --model claude-opus-5-5 --resume <cut>`.
   - Trace: the arm name is exact and passes unprobed. `judge_model` is `opus` (part 7.1), is probed, gives 5-6. The new judge check of `resume_why` meets judge rows on 5-5 and refuses, exit 2. `--model` never sets the judge, and `run` has no judge flag. Since the data move makes the judge `opus` for every role, this is the ordinary case, and it also hits a sonnet or haiku folder when only opus moved.
   - Fix: write the road that works: `--model <the folder's arm id>` AND `launch.judge_model` set to the folder's judge id in the exam worktree's arms.yaml, not committed (both exact, no probe; the judge id is not in arm.py's fingerprint). Name it in the judge-side refusal and in EXAMS.md's `--resume` sentence. Add the passing case to row 2 in place of control (c) or beside it.

2. **The regular exam's own command still pins 5.5.** Blocks: yes. Place: part 7.2 (no bullet for Part B step 6, nor for the `--model <id>` of steps 3 and 5).
   - EXAMS.md Part B step 6 is the live launch instruction: `run_exam.py <model id> <role...>` with the example `'claude-opus-5-5','critic,designer,lead'`. The driver always passes `--model` (main-20261225/run_exam.py `command`), so `bound` is never read on this road. Followed as written after this card, the next exam runs on 5-5, unprobed: W-838CWD is not met. Part 7.2 lists only dated records as staying, and this line is not one, so the builder has no instruction for it.
   - Fix: add a bullet: step 6 takes `<model: a family or an exact id>`, its example becomes `'opus','critic,designer,lead'`; steps 3 and 5 say `--model <family or exact id>`.

3. **Ruling F2 (a) has no place in the builder's work.** Blocks: yes. Place: part 7.2 against part 10 F2 and part 0 owns ("the sentences of part 7").
   - The ruling is: leave `due` blind to a new version and say so in EXAMS.md. No bullet of 7.2 carries that sentence; today EXAMS.md mentions `due` only in step 11. By the letter of owns the builder does not write it, and `not due` reads as "the served version was examined".
   - Fix: add to the step 11 bullet: "`due` does not see a new version served under the same family; compare the last `exams[].model` with the `model:` line of a run."

4. **An id of another family beside the right one is passed, though arm.py will reject such runs.** Blocks: no (strongly advised). Place: part 2 step 6, part 1 Direction of error, part 8 row 4 case 1.
   - `arm.py::model_status` accepts only `reported == [model]`. Input `{claude-opus-5-6, claude-haiku-5-5}`: the probe passes; an arm run reporting the same is `unmeasured: model (row claude-opus-5-6, reported claude-haiku-5-5, claude-opus-5-6)` (reproduced), and `run_once` pays for it twice. Reverse case: probe `haiku`, main model served from another family, a haiku side call: the side id is taken as the served one. Part 1 says any doubt refuses; this doubt passes.
   - Likelihood is low: every measured row of the tree's runs.jsonl files reports exactly one id. Hence not blocking.
   - Fix: refuse unless the report holds exactly one id and it is of the family; an exact `--model` stays the way round. Row 4 case 1 then moves to row 1 as a refusal.

5. **The probe's `price` can never be a number.** Blocks: no. Place: part 2 (command shape; "priced in its `collected.json`"), part 7.2 first bullet.
   - A good probe has status `unmeasured: model (row opus, reported claude-opus-5-6)`; `arm.py::run_why` then returns `unmeasured: run unmeasured`. Reproduced: `price` unmeasured, `harness_cost` a number. The guide would state a false fact.
   - Fix: "its cost is `harness_cost` in its `collected.json`; `price` is unmeasured there".

6. **A judge row with no fingerprint breaks the new resume check.** Blocks: no. Place: part 5, judge side.
   - `call_arm` returns a row with no `fingerprint` when arm.py is absent or refuses (`unmeasured()`); `keep_judge` records it as is (only arm rows get a default in `attempt`). Its model reads None: a false "ran on another id", and `<sorted ids>` over None and a string raises TypeError. The spec is silent. In the tree 0 of 3778 judge rows lack it.
   - Fix: the check reads only judge rows that carry `fingerprint.model`; such a failed row gave no verdict, and its run is not reused anyway (`reusable`, `failed`).

7. **"After every free check" is untrue.** Blocks: no. Place: part 3 steps 4 to 8, the `run_model` docstring, part 7.2 first bullet.
   - `endpoint_check` (gateway down, key in the shell) and the free resume refusals (no cut.txt, already resumed) run after the probe. Input: `--model subq-savant-1.5`, gateway dead: a paid opus judge probe, then a refusal, at every retry.
   - Fix: run `endpoint_check(doc, model)` between steps 4 and 5 (a gateway model is never probed, so its id is already known); say "after every free check but those of `--resume`" (C5).

8. **The mid-exam stop condition cannot see the judge.** Blocks: no. Place: part 7.2, steps 2 and 7 (F4 (a)).
   - status.py prints the model of the first non-judge row only. If opus moves between a sonnet model's bare step and its participants, every folder shows one sonnet id, while `judged_now` voids all bare runs and each parallel participant relaunches bare. Step 2's sentence names only the arm's fingerprint, though a new judge version voids the bare reuse of every model.
   - Fix: step 7 also compares `fingerprint.model` of the `judge` rows of runs.jsonl across the exam's folders; step 2 adds "or of the judge's family, for every model"; step 5's list of causes gains "model or judge version".

9. **`judge` never says which id judged.** Blocks: no. Place: part 3, `seeded.py::judge(a)`; C7.
   - Only `run` is given a `judge model:` line. A calibration is one `judge` process per answer (judge_cal.py), so each resolves anew, the version can change within one pass, and its output shows nothing. Also, with `judge_model` unset, the source text says "arms.yaml launch judge_model" for a name taken from the arms row.
   - Fix: `judge` prints the same line; the source is "arms.yaml rows" in the fallback.

10. **The test table exceeds the volume rule by the spec's own estimate.** Blocks: no. Place: part 8 last line, part 0 estimate.
    - forge/TESTING.md item 5 counts lines: about 110 test lines against about 70 code lines (80 with the data values); the branch adds none yet. The spec compares "8 tests" with "70 lines".
    - Cut, weakest first: row 8 (green before and after; exact equality already has a row); row 4 case 3 (repeats row 6 `--model Opus`); row 5's exact id case (row 6's unchanged `m-x` row).

11. **Smaller points for the same edit.** Blocks: no.
    - Part 2 step 4: `digest([("task.md", PROBE_TASK)])` with a str raises TypeError (reproduced); `put_file` needs bytes too. Say `PROBE_TASK.encode("utf-8")`.
    - Part 2 step 2: `ex.served` must be set in `Exam.__init__`; a class-level `{}`, the style of its neighbours, would share ids between exams of one process.
    - Part 3 step 1: `run_model`'s refusal text still says "or a family name"; give the new text, keeping the `not an exact model id` fragment RUN_MODEL pins or changing that row.
    - Part 3 step 3: `Exam.__init__`'s `limits` parameter loses its only caller; drop it.

## The questions asked

- **`unmeasured: model (` accepted (step 5): fit.** `outcome` returns the exit, no-output and no-text failures before `model_status`, so that prefix means exit 0, a JSON object and a text answer; the only open part is which ids, and step 6 reads those. With `measured` the harness reported the family name itself, which step 6 refuses.
- **Side id mistaken through `family_of`: not by the parse, yes by the filter** (finding 4). Unknown forms fail closed (`claude-3-5-haiku-...` gives `3`). A versionless `claude-opus` or `claude-opus-latest` would pass as exact; none was seen in the data.
- **Moving `Exam(...)` before the probe: fit.** `call_arm`, `side` and a `judge_command` `spec_for` read `stamp`, `copies`, `trees`, `doc` only; `endpoint` is read only for `command`; `limits`, `resume`, `resumed`, `out`, `repeat` have defaults and are set before `run_tasks`. One residue: `ex.prior` is now read before `resume_runs`, so a folder that receives its last rows and cut.txt during the probe could give a run id absent from `ex.prior` (KeyError in `reusable`); a window of seconds, no fix asked.

## Verdict lines

- E1 family resolved once per step: fit -- one `ex.served`, before the task threads start; rows, judge and limits take the exact id
- E2 exact id: fit_with_fixes -- passes unprobed; finding 2 on the guide's command
- E3 fail closed: fit_with_fixes -- error, no id, several ids, id that is a family all refuse before `claim_dir`; finding 4
- E4 judge family on `run` and `judge`: fit_with_fixes -- both resolve through one function; finding 9
- E5 endpoint and Codex ids: fit_with_fixes -- unprobed by data; finding 7 on order
- E6 resume, arm side: fit -- the exact id makes today's check refuse the mix
- E6 resume, judge side: blocker -- the refusal is right, its way back is not (1); 6
- E6 `due`, `same_model`: fit_with_fixes -- the rewrite equals the old expression on a 12 x 12 grid, 0 differences; finding 3 on the guide (blocking)
- data move: fit -- bounds, arms models and `judge_model` move with the code; the six families match the role files; no `exams` row touched
- guide text (7.2): blocker -- 2, 3; also 5, 7, 8
- tests (Q5): fit_with_fixes -- the probe is faked in every row; red-before is stated truly for rows 1 to 3 and 7; 1, 4, 10
- Q1 fit to D-143CWD (b): blocker -- finding 2
- Q2 silent points: fit_with_fixes -- 6, 9, 11
- Q3 seams: fit -- arm.py unchanged; refusal prefix `another step's folder` kept
- Q4 class completeness: fit_with_fixes -- axes walked: arm and judge, `run` and `judge`, resume and reuse, guide steps 2 to 11, 10.1 to 10.3; the misses are 2, 3, 8, 9
- Q6 duplication: fit -- the probe uses `call_arm`, `spec_for`, `side`, `put_file`; the family parse moves to one helper
- Q7 code quality: fit_with_fixes -- 11
- Q10 architecture: fit -- the probe row stays out of runs.jsonl, whose readers take a non-judge row for an arm run
- VARIETY: fit -- a refused probe has a door, an exact `--model` (for the judge, an exact `judge_model`)
- Q11 role's judgment in code: fit -- shape and joins only
- Q12 one road: fit -- what is probed is decided by `family_names` and `endpoints`, no model name in code
- factory node: n/a -- measure/tools, no factory path
- otherwise: fit_with_fixes -- cases tried: unknown id form (refuses), family with an endpoints row (unprobed), foreign id beside the right one (4), judge row with no fingerprint (6), gateway down (7)
- readers (part 11): fit_with_fixes -- the changed names have no further code reader; the per-exam drivers' `--model` and status.py's first-row read are the misses behind 2 and 8; `base eaf574d1 is origin/main: not checked` (one-commit export)

class completeness: surface = every place that names or compares a model id in an exam (launch, judge, reuse, resume, table, due, guide, drivers); all walked, leftovers are the findings above
replacement texts: 1, 2, 3, 5, 7, 8 re-read; not re-read: none. Finding 1's road traced for both exact ids (passes) and for an exact arm id with a family judge (refused).
probe: none -- plan gate, no new code to mutate

## Trail

- Read whole: task.md, the spec, input/words-D-143CWD.txt, input/canary-20261226-runs.jsonl, measure/seeded/arms.yaml, forge/tests/fixtures/harness.py, main-20261225/run_exam.py and status.py.
- Read in part: seeded.py (constants, `run_model`, `load_arms`, `overlay` to `build`, `preflight`, `Exam` to `judge`, `side` to `arm_rows`, `cleanup`, `run`, `close`, table functions, `same_model`, `due`, `main`); arm.py (header, `fill` to `collect`); test_seeded.py (fixtures, RUN_MODEL, REFUSALS, due, data rows, judge, resume and limit tests); EXAMS.md Part B, section 6, 10.1 to 10.3; TESTING.md item 5; judge_cal.py.
- `python -B -c` over the tree's own modules, output:
  - `digest(str): TypeError Strings must be encoded before hashing`
  - `same_model diffs []`
  - `opus ['claude-opus-5-6'] | unmeasured: model (row opus, reported claude-opus-5-6) | unmeasured: run unmeasured | {'amount': 6e-05, 'currency': 'USD'}`
  - `claude-opus-5-6 ['claude-opus-5-6', 'claude-haiku-5-5'] | unmeasured: model (row claude-opus-5-6, reported claude-haiku-5-5, claude-opus-5-6) | unmeasured: run unmeasured`
- Count over measure/runs/forge-roles/*/*/runs.jsonl: 3778 judge rows, 0 without `fingerprint.model`; every `measured` row's `tokens` holds one id, equal to the fingerprint's.
- Premise re-run: the canary copy's bare rows hold fingerprint and `tokens` key `claude-opus-5-6`; reproduced. The one-word calls of D-143CWD were not repeated (no harness call allowed).
- Searches: 5.x ids in EXAMS.md (Part B step 6 found among them); `\bdue\b` in EXAMS.md, 1 hit (step 11); `judge_model|run_model|resume_why|seeded.Exam` in *.py outside seeded.py: test_seeded.py and two run records of 22.12.2026.
- Not done: no pytest run, no harness call.
