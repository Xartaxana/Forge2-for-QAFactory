# Review t-11050JHC: code gate of L-648JHC (w/t-11043JHC at 2e9348d0), round 4

seeded.py limit cut and --resume (spec 20261225-seeded-limit-resume-spec.md with part 17): fit_with_fixes -- no defect of behaviour found; 0 blocking; 6 fixes (F1 to F3 tests, F4 a stale neighbour sentence, F5 the CI run, F6 the AR naming). No fix adds logic to seeded.py.
part 2 (stamp in the key, measured_reps): fit -- test_gap.py's scenario on the built functions gives {(T, new, (B, 3))}; test_spec_trace.py's R6 and healed-limit scenarios give the cut (scratch test_built_trace.py, 8 passed).
part 3 (cut.txt, exit 3, the cut line): fit -- `::close` writes resumed.txt, then cut.txt or finished.txt after the loop, prints the line of 3.5, returns 3; R1 pins the stamp line, the cut row and both halves of the cut line.
part 4 (--resume, eight refusals, resumed.txt at close): fit -- order 1, 2-5 (`::resume_folder`), 6-8 (`::resume_why`); suffix on every row; resumed.txt written whether finished or cut.
part 5 (limit_exit typing): fit -- `type(c) is not int or not c`, empty list refused, out of LAUNCH_TYPES, stripped before `arm.endpoint_why`, endpoint row first. Untested now: F2.
part 17 F1 as widened: fit -- `::run_once` stops the arm when its run or retry hit a listed exit and the iteration holds no measured catch; a limit then a measured retry does not stop (traced, 6 rows); untested: F1.
part 8 texts (8.1 to 8.5, with F3 "a step that runs no `new` arm"): fit_with_fixes -- every New text stands verbatim; F4 is a neighbour in EXAMS.md section 6.
part 8.3 drivers' duties: fit -- C4 carries launched, status.py, summarise's PARTS and result.md; run_exam.py::main moot (part 17 F5 a, part 10).
rows not written for volume: fit_with_fixes -- F1, F2: three cut rows reproduce critic-proven holes and their mutants survive; the place battery and the six resume rows leave a low risk (Spot-checks).
tests: fit_with_fixes -- 3 of 3 mutants survived (F1, F2); numstat 140 test / 141 code holds; no duplicate row; no subprocess; dead helper parts (F3).
class completeness: keys of a run by (task, arm, rep) alone in seeded.py: none left -- `::cut_runs` and `::measured_reps` key on `::repetition` (stamp, rep); the one (task, arm, rep[1]) form is cut.txt's text inside one stamp (S6). Neighbours: both top-up loops, both reuse pools, finished.txt and cut.txt readers, EXAMS.md section 6 (F4).
DUPLICATION AND CONSISTENCY: `::limit_statuses` rebuilds arm.py::outcome's status text, no shared constant; spec part 10's choice, arm.py outside owns (Seam). `MEASURED` beside five inline copies: spec S3. Grepped `harness exit`, `in ("caught", "missed")`, `"rep"` forms in seeded.py and arm.py.
CODE QUALITY: none found in seeded.py (new functions under 25 lines, nesting 2); test helpers carry dead parts (F3).
one road: fit -- limit_exit is a data row with a default (absent: no cut), read by key at the launch or endpoint row; no harness name in code.
factory node: n/a -- measure/tools is the forge's exam tool, not factory/.
VARIETY: fit -- axis 8 by key; an unknown limit exit leaves the key out and the step finishes as before (Claude, L-654JHC).
architecture: I-a to I-d (AR-1 at I-d) named in the spec; producer cut_runs and reader close walked both ways, positive control R1; the commits name none (F6).
otherwise: limit then measured retry (no stop); limit then outage, outage then limit, limit then judge-failed retry (stop, cut); a stopped arm in ::adaptive (break) -- all traced; exit not listed and bare-only limit (F2); --jobs (set adds only); a resume that raised (A resumable, FK2 a).
probe: 3 run, 3 survived (F1, F2); control green beside each; tree clean before and after.
replacement texts: F4 re-read; not re-read: none.

## Findings

F1 (fix before merge, test, does not block behaviour; adds no logic) forge/tests/test_seeded.py::test_a_limit_ends_the_arms_loop. The half of part 17 F1 the Lead widened most carefully, "a limit then a measured retry must NOT stop the arm", has no row since R3 row 2 was cut. Mutant 1 (`and not measured_runs(scores)` dropped in seeded.py::run_once) survived. Scenario under the mutant, Codex `[23, 15]`, repeat 2: rep 1's run exits 23, its retry is measured, the arm stops; `cut_runs` is empty (rep 1 measured), so finished.txt, exit 0, and the arm is scored on 1 repetition of W-200's 2. That is code-review F1's harm, unflagged. The built code gives 3 launches, 2 measured (scratch row `[23, 0, 0]`). Fix: one row of the same table with a no-cut expectation, e.g. `([23, 0], None)`: exit 0, finished.txt, 3 `new` runs. The table's expected column admits None (about 2 lines).

F2 (fix before merge, test, does not block behaviour; adds no logic) D-108CWD order. The cut commit db2d0fbd says "the proved holes (R1, R6, R8) stay". Three cut rows also reproduce critic-proven holes, and each mutant survives:
- R4, code-review t-11045JHC F3 (`"limit_exit": true` loads as exit 1, so every outage becomes a cut). Mutant 2 (`type(c) is not int` -> `not isinstance(c, int)` in seeded.py::check_limit_exit) survived. No row feeds check_limit_exit a bad value.
- R3 row 5, code-review t-11045JHC F5 (an exit the list does not name is no cut). Mutant 3 (`r["status"] in limit` -> `r["status"].startswith("unmeasured")` in seeded.py::cut_runs) survived. Under it an all-outage (exit 1) `new` arm exits 3 instead of finishing.
- R3 row 3, plan review t-11044JHC F1 (bare-only limit rows are a cut). No row limits bare: the 3 `limited(` calls all name "new". A `r["arm"] == CANDIDATE` filter in cut_runs would pass every row, and a bare step then finishes on a missing repetition.
Written rows that rank below them (spec edges, not proven holes): test_limit_exit_of_the_endpoint_row_wins (R7), test_resume_refuses_another_steps_folder (row 7, built in an earlier round), test_resume_refuses_a_folder_not_this_steps_cut (R5). Fix: the three proven-hole rows first, edge rows cut to fit 141 lines (F3 frees about 8); R4's values can join R7's load_arms world, the bare and exit-7 cases the F1 table (an arm column). Which edge rows go is the builder's; the hand-back names them.

F3 (fix before merge, test quality; adds no logic) forge/tests/test_seeded.py helpers carry dead parts left by the cut:
- `cut_run`: it runs `main` twice and returns `aside`. Its one caller (test_resume_refuses_another_steps_folder) drops `aside`, so each row pays for a second exam. The docstring says both folders lack finished.txt, but the first keeps it.
- `runs_of(arm_id=)`: never passed.
- `limited(code=23)`: never passed. The docstring still says "limit_exit 23 unless given".
Fix: `cut_run` runs once (as R5's body does), and the two parameters go.

F4 (fix in round, text; adds no logic) measure/seeded/EXAMS.md section 6, "Twice at least": "new is launched at every exam." Since --resume this no longer holds, and the Command bullet of the same section says --resume reuses a cut folder's `new` runs. It is outside the two owned sentences, so the Lead widens owns by this one sentence. Replacement: "new is launched at every exam, except the finished `new` runs of the cut folder `--resume` names (Command)."

F5 (fix before merge, process) Spec part 0's DoD item "a draft PR opened so the ratchets run on CI" is not met. `gh pr list --head w/t-11043JHC --state all` returns []. No ratchet has run on this branch, so this verdict does not cover them. Under the dispatch's write limit the critic opened no PR. The Lead or the builder opens the draft PR and reads its CI run before the merge.

F6 (fix in round, hand-back; adds no logic) The branch's commits name no invariant. The spec names I-a to I-d and AR-1 (I-d). The builder's hand-back or the merge commit names them.

## Seam and class notes

- run_savant15.py and rejudge_old_head.py build Exam by its constructor: `limits=()` keeps them stopless. The D-16 H fake gained `"stopped": ()`, behaviour unchanged.
- `ex.stopped` is (task, arm): the next task's first launch fails fast under Codex (G12) and is cut in turn; one `--resume` relaunches all.
- The status text: arm.py writes it at `::outcome` (`%d`) and `::run_row` (`%s`). Reworded there, cut_runs and the loop stop go silent in the unsafe direction (finished.txt); a shared constant needs arm.py in owns; spec part 10 chose the rebuild. R1 is the control that the text matches today.

## Spot-checks

- Builder's numstat claim: `git diff --numstat origin/main...2e9348d0 -- measure/tools forge/tests` prints 140 and 141. It holds. The base 21ce3c4a is origin/main after a fetch.
- Rows not written, traced against today's rows:
  - Place battery (refusal rows 2 to 4): row 4 is shadowed by row 5, since a finished folder holds no cut.txt. Rows 2 and 3 are unguarded, but a regression still meets resume_why's model and role check and reusable's task, key and head checks. Low risk.
  - Six resume rows: edges a, b (catch) and c are killed through R1. Under a pool of every folder, B would reuse folder 1's reps and finish with exit 0, not 3. The resumed.txt fact is covered by R2. new is not reused without --resume: test_only_the_old_arm_is_reused (on main). The id-check row is moot (S2).
  - R3 row 4 (a listed 15): untested; low risk, two 15s make the next launch exit 23, which stops and cuts.
  - R3 row 6 (no key): R7's `limit_exit(doc["launch"], MODEL) == ()` guards it.
- R8's second row runs without reuse (`[0, 1, 1, 23, 23]`; part 17 said reused); it pins the same ::adaptive cut at rep 2.
- 8.1 to 8.5 New texts against the diff: each verbatim, with part 17 F3 applied in 8.1 and 8.4. Part 10's sentence carries "fewer when a limit ends an arm's loop".
- "No row limits bare": Grep `limited(` -> the def plus 3 calls, all "new" (the def is the positive control).

## Trail

- Read: the four-file diff whole; seeded.py verdicts_for to run_task, run, prior_rows, record; arm.py endpoint_why, outcome, run_row lines; db2d0fbd's removed rows; the spec whole; spec review t-11048JHC; code review t-11045JHC by grep; both scratch traces; D-108CWD (forge/owner-words.yaml, main checkout).
- Witness: `python -B -m pytest forge/tests/test_seeded.py -q -p no:cacheprovider -k "resume or limit or cut or measured or repetition or reuse"` -> `64 passed, 321 deselected in 33.89s`.
- Scratch trace: `SEEDED_TREE=<tree> python -B -m pytest C:/Users/i_mas/AppData/Local/Temp/claude/s/236103067267/scratchpad/t-11050JHC-1/test_built_trace.py -q` -> `8 passed in 0.14s`. It holds the test_gap scenario, six run_once/repeated rows (one of them the limit then measured retry) and the adaptive cut at rep 2.
- Probes: `python -B forge/tools/mutate_once.py --root C:/QAFactory/forge2-wt/t-11043JHC --target measure/tools/seeded.py --old <a> --new <b> --test <t>`; `git status --porcelain` empty before and after; old and new texts are those of F1 and F2:
  1. run_once's `and not measured_runs(scores)` dropped; t = test_seeded.py::test_a_limit_ends_the_arms_loop -> control `4 passed in 6.23s`, mutant `4 passed in 6.96s`, `outcome: survived`.
  2. check_limit_exit's `type(c) is not int` -> `not isinstance(c, int)`; t = ::test_limit_exit_of_the_endpoint_row_wins -> `1 passed`, `1 passed`, `outcome: survived`.
  3. cut_runs' `r["status"] in limit` -> `r["status"].startswith("unmeasured")`; t = ::test_a_limit_ends_the_arms_loop -> `4 passed in 6.74s`, `4 passed in 6.69s`, `outcome: survived`.
- `gh pr list --head w/t-11043JHC --state all --json number,state,isDraft,headRefOid` -> `[]`.
- CRLF: `grep -c $'\r'` on the seeded.py diff and origin/main's file -> 0, 0.
