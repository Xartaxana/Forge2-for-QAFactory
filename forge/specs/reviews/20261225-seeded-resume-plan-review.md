# Review t-11044JHC: edge (d') of the fix round of t-11043JHC (plan read)

(d'): blocks -- failure_class: spec (the edge keys on a new-arm row and on any limit row); F1 and F4 block, F2, F3, F5 fix before merge.
(1) every cut taken, every completed step refused: no -- F1, F2, F3.
(2) G12 kept: in part -- the cut rows stay in their folder and `record` copies only reused measured rows forward; but the cut folder holds finished.txt, so five readers treat it as finished (siblings).
(3) simpler marker: yes -- finished.txt itself (S1).
one road: blocks -- F4.
factory node: n/a -- measure/tools is the forge's exam tool, not factory/.
otherwise: bare-only limit rows (F1), a limit then a measured relaunch (F2), a second resume (F3), another role's folder (F5), a limit the adapter missed (never caught: refused, the step repeated whole -- safe direction, no finding).
probe: none -- plan gate, no edit, test: none.
replacement texts: none.

## Findings

F1 (blocks) seeded.py::resume_runs as (d') states it. The key is a NEW-arm limit row. run_exam.py::main launches a participant step as `--arm new --arm bare`; per task, run_task runs new, then bare. Scenario: last task, new reps 1-3 measured; bare rep 2 is launched again (its earlier run's score rows hold `catch: unmeasured`, so `reusable` excludes it); the limit cuts it; run_once's retry fails fast. The folder holds two bare rows `unmeasured: harness exit 23` and no new one, so (d') refuses it as a completed step. The Lead reruns without --resume and every new run of the step is launched again, against G12's "its finished runs stay and are reused". A cut bare step (`--arm bare`) is refused with the same false reason. Fix: any arm row except `judge`.

F2 (fix) ::resume_runs, against ::run_once and ::repeated. A limit row followed in the same folder by a measured run of the same (task, arm, rep) belongs to a COMPLETED step. This happens when resets_at passes mid-step, or when the Lead removes paused.json (G12's refused.json path): run_once's retry, or repeated's top-up (rep = measured_runs + 1, the same rep), is then measured. (d') takes the folder; the resume reuses every run and writes a duplicate folder, which --table then reads instead. Fix: key on a (task, arm, rep) whose rows hold the limit status and no measured row.

F3 (fix) ::resume_runs, a folder resumed twice. A is cut, then B = resume A finishes. A still holds its limit rows, so a later `--resume A` is taken. The pool is A's ids only, so B's measured new runs are launched again: a window lost. The marker is already in the files: `record` copies A's reused rows into B, so a later folder of the base whose runs.jsonl holds an id of A means A was resumed. Fix: refuse, naming that folder.

F4 (blocks, one road) ::resume_runs. The literal `unmeasured: harness exit 23` is the Codex adapter's exit (spec part 7 table) in seeded.py, which every launch row shares. The Claude launch row has no limit exit, so a Claude step cut by its own limit is never resumable: a harness is left outside. Fix: a launch data key (e.g. `limit_exit`) read by (d'); with no key, no folder holding finished.txt is taken, and the refusal names the missing key.

F5 (fix, G12 one step at a time) ::resume_runs checks the set only. run_exam.py::main runs every role's new step at once on set `main`, all into one base, so role R1's command can name R2's cut folder. (d') takes it. The fingerprint compare in `reusable` stops any reuse, so every run is launched again and no line says why. Fix: refuse a folder whose score rows' `role` or run rows' `fingerprint.model` differ from this step's.

## Seam and class notes

S1 (simpler marker). run() writes finished.txt after run_tasks whatever happened, so a step cut throughout ends with rc 0 and finished.txt (the builder's probe; seeded.py::run agrees). Alternative: write finished.txt only when no (task, arm, rep) ended on the limit unrelaunched (the F2 rule, in one place). The first round's (d) then stands unchanged. score refuses the cut folder, --table skips and lists it, status.py says `running`: G12's "never scored" holds with no reader changed. Cost: D-16 G's comment changes. The choice is the Lead's.

Siblings a cut folder holding finished.txt misleads (named, not fixed):
- seeded.py::score: the latest folder is scored as a whole exam.
- seeded.py::latest_rows (--table): the cut folder is the participant's result until a resume lands, and stays so if the queue stops after a second cut.
- main-20261225/status.py: prints `finished`.
- run_exam.py::step and ::main: rc 0 plus a folder starts the next step.
- summarise.py::own: prices the cut folder as the participant's.

## Spot-checks
- Judges run on `judge_command` (claude), so excluding arm `judge` in F1 loses nothing; seeded.py::keep_judge records them in runs.jsonl.
- `reusable` reads `ex.prior[0][rid]` for each pool id, and prior_rows reads every day folder of the base, so every resumed id is present.

## Trail
- Read at b5980747 in worktree t-11043JHC: seeded.py resume_runs, prior_rows, record, keep_judge, attempt, run_once, reusable, arm_rows, repeated, adaptive, run_task, run, latest_rows, score; arm.py::outcome; arms.yaml; main-20261225 run_exam.py, status.py, summarise.py; spec G12.
- `git diff 9c0ac01e --stat`: seeded.py +29 -4, test_seeded.py +67.
- `grep -rln "finished.txt|FINISHED"` over measure, forge/tools, factory: seeded.py plus exam scripts of all-20261202, all-20261222, main-20261225 (positive control: seeded.py's own FINISHED hits).
