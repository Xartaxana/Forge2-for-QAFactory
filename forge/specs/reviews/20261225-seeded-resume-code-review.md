# Review t-11045JHC: code gate of t-11043JHC (seeded.py limit cut and --resume) at 51c7050b

seeded.py limit cut and resume (S1, F4, F3, F5): blocker -- failure_class: spec (S1 is keyed on (task, arm, rep), which is not unique in a folder). F1 blocks; F2 to F5 are fixed in this round.
S1: blocker -- F1: a reused measured row with the same rep hides a cut run, so finished.txt is written and exit is 0. Otherwise as built: the cut writes no finished.txt, prints the cut line, exits 3, and `run`'s exit line names 3.
F4: fit_with_fixes -- `limit_exit` comes from the launch row or the model's endpoint row, and the endpoint row wins (seeded.py::limit_exit). It is stripped before arm.endpoint_why (::check_endpoint). F3 (bool), F4 (the spec does not ask for the key) and F5 (a missing test row) are fixed in this round.
F3 as built: fit_with_fixes -- the check reads new-arm ids only. One real case is left (F2): a cut folder that no later folder took a new row from is never refused. It costs a window, not data.
F5: fit -- the role is built per arm. Judge rows are skipped. fingerprint.model is the asked id even on an `unmeasured: model` row (arm.py:421), so the step's own folder is never refused.
tests: fit_with_fixes -- all 3 probe mutants were killed. One row is missing (F5) and the F1 row is owed.
readers of a cut folder: fit -- score refuses it, --table skips it and lists it, and the drivers stop. Three driver lines mislead (siblings).
class completeness: walked the repetition key across both reuse pools (resume pool and the `reuse: true` pool: F1 hits both); limit exits (23, 15: F4); the type of `limit_exit` (bool: F3); readers of finished.txt and of `harness exit` (siblings).
one road: fit -- `limit_exit` is a data row with a default (None), read by the launch or endpoint key. No harness is named in code.
factory node: n/a -- measure/tools is the forge's exam tool, not factory/.
DUPLICATION AND CONSISTENCY: F1 -- cut_runs keys a repetition as (task, arm, rep), a second form beside seeded.py::repetition's (stamp, rep). The rebuilt literal `unmeasured: harness exit %d` (arm.py:470 writes it) is joined by the tests through arm.py's real outcome (limited() fakes only run_cmd), so it is no finding.
CODE QUALITY: none found: no new function is over 60 lines or 3 levels of nesting. crap_ratchet --local --list gives resume_why 11, cut_runs 6, resume_runs 6, resume_folder 6, close 4, check_endpoint 4, limit_exit 1.
VARIETY: an absent `limit_exit` defaults silently to "no limit row", which is the Lead's adopted edge. The spec's queue gate does not ask for the key (F4).
otherwise: case tried at each choice --
- reused rep equal to a new rep: F1.
- a limit seen as exit 15: F4.
- `limit_exit: true`: F3.
- a resume of a folder none of whose new rows was copied forward: F2.
- a judge row cut on the arm's own limit (seam S2).
- a non-dict endpoint row: refused by endpoint_why first, fine.
- a running folder named by --resume: the Launch once rule covers it.
architecture: the commit names no AR-n. D-16 G's producer (::close) and its readers (score, latest_rows, the three drivers) were walked both ways. The positive control is test_limit_cut_writes_no_finished row 2 (a measured relaunch is finished).
probe: 3 runs, all killed; the controls passed in the same tree, and git status was empty before and after (Trail).
replacement texts: F1, F3 re-read; not re-read: none.

## Findings

F1 (blocks; spec plus code) seeded.py::cut_runs. A rep is numbered in its own exam (measured_runs + 1). A reused row keeps its own rep, and record() copies it into the new folder.

Scenario: cut folder A holds new reps 1, 2 and 3 of task T. Rep 2 has one score row with catch `unmeasured` because its second judge failed. measured_runs counted rep 2, so adaptive went on to rep 3. Then `--resume A`:
- ::reusable skips rep 2 (`failed`) and returns reps 1 and 3.
- measured_runs is 2, so ::adaptive launches the next run at rep 3.
- That run hits the limit and its retry fails fast. Folder B now holds A's measured rep 3 and two limit rows of rep 3.
- cut_runs returns set(), close writes finished.txt and the exit is 0.

The cut repetition is never launched. Q5's majority of 3 is decided on 2 runs, and the folder can't be resumed.

The same holds with no --resume: `--arm new --arm bare` has no old arm, so bare is the reference, and bare's reuse pool (`reuse: true`) can hold reps 1 and 3 of an earlier exam.

Reproduced: scratchpad/t-11045JHC-1/test_gap.py chains the real ::reusable, ::once, ::measured_runs and ::cut_runs. It passes, with a control that shows B's rows alone are a cut.

The edge says "(task, arm, rep) ... in the folder", which is what admits this. Fix: key on the repetition as ::repetition defines it, so only this exam's rows can clear a cut:
`ended.setdefault((r["run"].split("-", 1)[0], r["task"], r["arm"], r["rep"]), set()).add(r["status"])`.
A retry shares its stamp and rep, so row 2 of test_limit_cut_writes_no_finished stays finished. Add a row: a resumed folder whose reused reps are 1 and 3, with the run at rep 3 cut, gives exit 3. In G12 sentence 5, "of the same task, arm and repetition" becomes "launched by the same step".

F2 (fix in round) seeded.py::resume_why. The F3 marker is "a later folder holds one of A's new ids". It is silent when no new row of A was copied forward:
- A was cut before any new run was measured. This is likely, because run_exam.py::main starts every role's participant step at once on one window.
- Or B's reuse checks rejected all of A's runs.

Then after B finishes, a second `--resume A` is accepted. The whole step is launched again (one window), and the Lead never sees "already resumed in B". Fix: the resumed folder records the folder it resumed (one line in a file of its own, one writer), and ::resume_why reads that line as well as the ids. Add a test row for a cut with no new measured row.

F3 (fix in round) seeded.py::check_endpoint and LAUNCH_TYPES. `types` uses isinstance, so `"limit_exit": true` loads as 1. Every `unmeasured: harness exit 1` row (an outage) then reads as a limit: the step exits 3 and is resumed instead of going by EXAMS.md section 7. Fix: refuse a bool (`type(v) is int`) at both sites. Add a test row.

F4 (fix in round; spec) forge/specs/20261224-codex-exam-adapter-spec.md, part 10:
(a) The queue gate before the first participant ("the edited arms.yaml in the worktree only") does not ask for `limit_exit` 23 in the edited launch row. Without it a Codex cut writes finished.txt as before, silently: the row is the only switch.
(b) G12 names two limit exits: 23, and 15 before the form is known. The key holds one int, so a 15 on the step's last repetition ends finished.

Fix: the gate names `limit_exit`. Either the key takes a list of ints (a 15 read as a cut errs safe: no score, the Lead reads refused.json), or G12 says a 15 at a step's tail is checked by hand before scoring. The choice is the Lead's.

F5 (fix in round; tests) forge/tests/test_seeded.py::test_limit_cut_writes_no_finished. No row sets the key to an exit the harness does not give. The mutant `"unmeasured: harness exit %d" % code in got` -> `any(g.startswith("unmeasured") for g in got)` would make every outage a cut, and no row kills it (read, not run: 3 probes were used). Add the row ("new", 99, {"limit_exit": 7}, 0).

## Seam and class notes

S1. Siblings that a cut folder misleads (named, not fixed: drivers are a non-goal):
- main-20261225/run_exam.py::main: a cut bare step (exit 3, no `written:` line) is reported "STOP 2: the bare step failed". A cut participant is reported "exit 3, folder None" and folds into worst 2. It stops, which is the safe direction, but the text calls a limit a failure.
- main-20261225/status.py prints `running` for a cut folder whose process has ended.
- main-20261225/summarise.py::own opens finished.txt unconditionally. A cut folder named in PARTS crashes it (loud). It is the 02.12 copy that card C4 replaces.
- seeded.py::score: "incomplete exam" for a cut, accurate.
- `harness exit` readers: arm.py:1765, test_score.py not misled; C4's summarise copy is not built.

S2. The judge rows excluded by S1 are safe for Codex (its judges run on judge_command, under another limit). If a launch row ever names a Claude `limit_exit`, a judge cut on the step's last task, with no arm launch after it, leaves that run's catches `unmeasured` in a finished folder. The run is then excluded from later reuse. This is the edge as adopted, and the premise is the plan review's spot-check. No Claude limit exit exists today (arms.yaml has no key).

## Spot-checks
- The witness passes, and the gap test passes on the real functions (Trail).
- No arm row without `rep` can be reused: across the committed runs.jsonl files, 47 of 3822 arm rows have no rep, all in critic/20261126 and 20261126-2. Those rows have no `head` and keyed() fails closed. The positive control is the 3822 rows counted.
- fingerprint.model of a mismatch row is the asked id: arm.py:421 `"model": spec["model"]`.
- arms.yaml has no `limit_exit`: merging changes no current behaviour.
- Mechanical layer: the builder's hand-back (DoD tails, red-before of S1, similar:, friction:) is not in my dispatch. This is a request to the coordinator. No PR exists for w/t-11043JHC (`gh pr list` returned []), so no CI run of the ratchets: open a draft PR.

## Trail
- `git diff origin/main...51c7050b` on the 4 owned files plus the plan review. `dispatch.py header t-11043JHC` was read from the main checkout (the worktree has no header).
- Read seeded.py (resume_*, limit_exit, cut_runs, close, the reuse, repetition and adaptive path, judging, latest_rows, score, endpoint_check, types); arm.py endpoint_why, 421, 448-452, 470; the main-20261225 drivers.
- Witness, run before the probes: `29 passed, 369 deselected in 42.26s`.
- mutate_once (root = this worktree; status was empty before each):
  - 1, `' and "measured" not in got}'` -> `'}'`, against ::test_limit_cut_writes_no_finished: the control passed; the mutant gave `FAILED ...[new-1-launch1-0] 1 failed, 3 passed`; `outcome: killed`.
  - 2, F3 `>` -> `<`, against ::test_resume_refuses_an_already_resumed_folder: the control gave `1 passed in 3.24s`; the mutant gave `1 failed in 3.04s`; `outcome: killed`.
  - 3, `.get("limit_exit", launch...` -> `.get("limit_exitX", ...`, against ::test_limit_exit_of_the_endpoint_row_wins: the control gave `1 passed in 1.02s`; the mutant gave `AssertionError ... 1 failed`; `outcome: killed`.
- Gap test: `SEEDED_TREE=<tree> pytest scratchpad/t-11045JHC-1/test_gap.py` gave `1 passed in 0.12s`.
- `git ls-files --eol`: all 4 files are i/lf w/lf, the same as main.
- `git fetch -q origin` once (remote refs only).
