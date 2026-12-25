# seeded.py: a step cut by a limit, and --resume (L-648JHC re-spec, t-11046JHC)

Card L-648JHC (W-799CWD; spec 20261224-codex-exam-adapter-spec.md item G12 and part 10). Re-spec after two spec rejects: the plan review 20261225-seeded-resume-plan-review.md (t-11044JHC) and the code review 20261225-seeded-resume-code-review.md (t-11045JHC). Base: branch w/t-11043JHC at 51c7050b (read from .git/refs/heads/w/t-11043JHC). The code there is the starting point; part 6 says what stays and what changes. The Lead's choices taken as given: S1 (no `finished.txt` and exit 3 on a cut); `limit_exit` from launch data, an int or a list of ints, Codex `[23, 15]`.

## 0. Manifest

- designer: forge/specs/20261225-seeded-limit-resume-spec.md (this file, t-11046JHC)
- owns (the builder): `measure/tools/seeded.py`; `forge/tests/test_seeded.py`; `measure/seeded/EXAMS.md` (the two sentences of part 8.4); `forge/specs/20261224-codex-exam-adapter-spec.md` (G12 sentence 5, part 10's gate and limit paragraph, C4, the history list: part 8.1 to 8.3).
- not owned: the exam drivers (run_exam.py, status.py, summarise.py copies): their duty is written into C4's text (part 8.3) and done by C4 at the exam.
- test: (strongest first; part 7 holds each row's exit and files)
  - test: forge/tests/test_seeded.py::test_resume_cut_at_a_reused_rep_is_a_cut
  - test: forge/tests/test_seeded.py::test_resume_of_a_cut_with_no_measured_new_run
  - test: forge/tests/test_seeded.py::test_limit_cut_writes_no_finished
  - test: forge/tests/test_seeded.py::test_limit_exit_types
  - test: forge/tests/test_seeded.py::test_resume_refuses_a_folder_not_this_steps_cut
  - test: forge/tests/test_seeded.py::test_cut_runs_reads_the_measured_catch
  - test: forge/tests/test_seeded.py::test_limit_exit_of_the_endpoint_row_wins
- DoD: `python -B -m pytest forge/tests/test_seeded.py -q -k "resume or limit or cut or measured or repetition or reuse"` green, its tail in the hand-back; every row of part 7 red before the code change and green after (the red-before run named per row), except the controls that pass both ways: R3 rows 2 and 6; `python -B forge/tools/refs.py check` green after the spec text edits; a draft PR opened so the ratchets run on CI (the code review found none); `git diff --stat origin/main...HEAD` touches only the owns above; the commit text read for Cyrillic.
- manifest-skip: factory invariants -- measure/tools is the forge's exam tool, not factory/; no line of factory/RULES.md is touched.

## 1. Scope, invariants, variety, owners, direction of error

Scope: one builder card covering edges 1 to 6 (parts 2 to 8). Non-goals: no driver edit (8.3 names their duty), no live run, no change of the reuse checks, scoring or the table.

Invariants this card holds:
- I-a (D-16 G): a folder is scored only when it holds `finished.txt`; a folder a limit cut never holds it.
- I-b (G12): a cut repetition is launched anew in a later window; a measured run is never launched twice for want of a marker.
- I-c (one definition): "a measured repetition" is one function, read by `::measured_runs` (how many repetitions an arm has) and by `::cut_runs` (which limit-hit repetitions stayed unmeasured).
- I-d (one road): the limit is a data row with a default (absent: no cut check), read by key, never by a harness name (AR-1). Every harness reaches the cut check by that key; Claude has no value yet (part 12).

Variety walk (frame spec section 1): axes 1 to 7 and 9 to 13 none -- measure/tools serves no project, no surface, no stand. Axis 8 (the harness): held by key -- `launch.limit_exit` and an `endpoints.<model>.limit_exit`; unknown value (Claude's limit exit) -> the key is left out, and a cut there finishes as an outage, as before L-648JHC (part 12).

Owners and classes of the checks this card adds or alters:
- `::cut_runs` (gates `finished.txt`): owner data (code); class presence (a measured repetition for every limit-hit one).
- `limit_exit` type check: data (code); shape.
- `--resume` refusals: data (code); place and command: shape; `finished.txt`, `cut.txt`, a `new` run: presence; already resumed, another step: xref.
- "a second cut stops the queue": judgment of the Lead (G12), the owner's word to go on; not code (fork FK3).

Direction of error. `::cut_runs` changes from advice to a gate on scoring, so its errors are stated. A false cut costs one `--resume` in a fresh window, which relaunches only the cut repetitions; nothing is scored wrong. A missed cut lets a folder with a missing repetition be scored as whole: Q5's majority decided on fewer runs, a wrong table. The design errs toward the cut. Adversarial inputs, each a row of part 7 or of the otherwise table (part 9): a reused row with the same `rep` as the cut one (F1); a cut repetition with no measured `new` row at all (F2); a limit row then a measured retry (same stamp and rep); a retry measured by status whose judge failed; a limit seen as 15; `limit_exit: true`, `0`, `[]`, `"23"`; a judge row ending on the arm's limit exit; a row without `rep`.

## 2. The repetition of the cut check (edge 1)

Definition, one function for run rows and score rows alike (both carry `run` and `rep`): `::repetition(r)` = `(r["run"].split("-", 1)[0], r["rep"])`, the run id's exam stamp and its `rep`; a row with no `rep` is its own repetition (`r["run"]`). The body stays as built. Its docstring says "a run or score row's".

A measured repetition, one function:

```python
MEASURED = ("caught", "missed")

def measured_reps(scores):
    """(task, arm, repetition) of every score row holding a measured catch: the one reading of a measured repetition,
    for measured_runs (how many an arm has) and cut_runs (which limit-hit ones stayed unmeasured)."""
    return {(s.get("task"), s.get("arm"), repetition(s)) for s in scores if s["catch"] in MEASURED}

def measured_runs(scores):
    return len(measured_reps(scores))
```

`.get`: the D-16 H test feeds `::repeated` score rows with no `arm`. `measured_runs` keeps its values: a repetition holds two runs only by `::run_once`'s retry after an unmeasured run (whose catches are its status word, `::verdicts_for`) or by a top-up at `measured_runs + 1` after a run whose judge failed on every item; neither first run has a measured catch, so repetitions and run ids count alike.

The cut check:

```python
def cut_runs(runs, scores, codes):
    """(task, arm, repetition) an arm run of which ended on a limit exit, with no measured catch in the folder."""
    limit = {"unmeasured: harness exit %d" % c for c in codes}
    hit = {(r["task"], r["arm"], repetition(r)) for r in runs if r["arm"] != "judge" and r["status"] in limit}
    return hit - measured_reps(scores)
```

Why both parts:
- The stamp in the key (code-review F1). Folder B resumes A and holds A's reused rep-3 row (stamp A), then cuts its own rep 3 (stamp B). The keys (A,3) and (B,3) differ, so the reused row clears nothing. The same holds for bare's `reuse: true` pool. A retry shares its stamp and rep, so a limit then a measured retry is no cut.
- Measured by catch, not by run status. A repetition whose run is `measured` but whose judge failed on every item, topped up at the same rep and cut, holds no measured catch. Read by status it was "measured" and the folder finished on a missing repetition. Read by catch it is cut, the safe direction. A limit row is still required, so a judge failure alone stays what it was: a finished folder with that repetition unmeasured (D-16 H).
- Judge rows stay out: `limit_exit` is the arm harness's exit; judges run on `judge_command`, another harness.
- The scenario of code-review F1 (A: new reps 1, 2, 3, rep 2 with one unmeasured catch; `--resume A` reuses 1 and 3, `measured_runs` 2, the next run at rep 3 is cut): `cut_runs` gives `{(T, "new", (B, 3))}`, exit 3. The test is part 7 row R1, its smaller form (reused rep 2, launched rep 2).

Rep numbering stays `measured_runs + 1` (`::repeated`, `::adaptive`): with the stamp in every key a collision with a reused rep no longer hides anything. A collision inside one exam is a retry of that repetition by definition.

## 3. The cut marker, exit 3, and the readers of a cut folder (edge 2)

`::close(ex, codes)` (codes: `::limit_exit`'s tuple, part 5):

1. `cut = cut_runs(<out>/runs.jsonl rows, <out>/scores.jsonl rows, codes)`.
2. When this step resumed a folder: write `resumed.txt` = that folder's name + `\n` (part 4; fork FK2).
3. Cut: write `cut.txt` (fork FK1): line 1 `ex.stamp`, then one line per cut repetition `<task> <arm> <rep>`, sorted by task, arm, rep; no `finished.txt`. Not cut: `finished.txt` = `ex.stamp` + `\n` as built (D-16 G: after the loop, so an exception leaves neither marker).
4. `cleanup(ex)` as built.
5. Print. Cut: `cut by a limit: <rel folder> holds <n> cut repetition(s), listed in cut.txt; go on with --resume <rel folder> after the reset`, plus ` -- this step resumed <set>/<name>: a second cut stops the queue (G12)` when it resumed one. Not cut: `written: <rel folder>` as built.
6. Return 3 when cut, else 0. `main` returns it; the module docstring's exit line says so (part 8.5).

Constants: `CUT = "cut.txt"`, `RESUMED = "resumed.txt"`, each with a one-line comment naming G12; `FINISHED`'s comment stays.

Readers of a cut folder (each answered):
- `seeded.py score --date <cut>` and `score` with the cut folder latest: refuses `incomplete exam (run did not finish)`, exit 2. Unchanged; accurate.
- `seeded.py score --table` (`::latest_rows`): skips it and lists it on the first line, `skipped (run did not finish): <day>`; the participant is read from its latest finished folder (the resume's). Unchanged.
- `::prior_rows` (reuse pool, `::judge_models`, `::outage_ids`): reads every day folder, the cut one too. Its measured bare runs are reused by the bare rerun, and a resume's reused rows find their judge rows there. Unchanged; the cut folder is never deleted.
- `::resume_folder`/`::resume_why`: part 4.
- The drivers (not built here; their duty goes into C4's text, part 8.3):
  - `run_exam.py::launched` reads the stamp from `finished.txt` and crashes on a cut folder: it must take the stamp from `finished.txt`, else from line 1 of `cut.txt`.
  - `run_exam.py::main` reads exit 3 as `STOP 2: the bare step failed` and, for a participant, `exit 3, folder None`. Where a launch row names `limit_exit`, it must log `cut by a limit` with the folder from the cut line and stop the model without counting it a failure. Today no Claude row names the key, so the 25.12 copy is never cut (unchanged there).
  - `status.py` prints `running` for an ended cut folder: it must print `cut` when `cut.txt` stands.
  - `summarise.py::own` opens `finished.txt` unconditionally: PARTS lists finished folders only; a cut folder is named in result.md (G12 "name the cut one").
  - The 02.12 copies (all-20261202) and all-20261222/run_savant15.py are records: unchanged.

## 4. --resume (edge 3)

What it takes: `--resume <folder>`, a path relative to the root (as the cut line prints it) or absolute. As built, the pool is every run id in the folder's `runs.jsonl`; `::reusable` takes from it, for the `new` arm only, the runs that pass bare reuse's checks: measured, the same fingerprint, key and head, judged on today's judge model, no unmeasured catch, at most 3. `::record` copies them into the new folder. Reused arms (`reuse: true`) read every folder as before.

`::resume_runs(root, name, value, doc, role, model, arms)` returns `(ids, folder name)`, `((), None)` without the flag. `arms`: the ids of the step's picked rows. `run()` sets `ex.resume, ex.resumed`; `Exam.resumed = None` beside `resume = ()`. Checks, before any tree, folder or launch, in this order, the first refusal winning. Each is `Refuse("--resume %r: <why>; without --resume every new run is launched")`, exit 2, as built:

| # | refused when | why text | as built? |
|---|---|---|---|
| 1 | `new` not among the step's arms | `this step runs no new arm (--arm new)` | new |
| 2 | empty value, not a `<yyyymmdd>[-n]` folder directly in this set's base, outside the run root | `not a result folder measure/runs/forge-roles/<set>/<yyyymmdd>[-n]` | stays |
| 3 | no such folder | `no such folder` | stays |
| 4 | it holds `finished.txt` | `holds finished.txt, that run finished` | stays |
| 5 | it holds no `cut.txt` (running, killed, failed) | `holds no cut.txt: not cut by a limit (still running, killed or failed)` | new (FK1) |
| 6 | another day folder of the base holds `resumed.txt` naming it | `already resumed in <set>/<day>` | text stays, source changes |
| 7 | a non-judge run row's `fingerprint.model` is not this step's model, or a score row's `role` is not the role built for its arm | `another step's folder (its model or role differs)` | stays |
| 8 | no run row of arm `new` | `holds no new run: a bare step is repeated without --resume (G12)` | new |

Row 6 replaces the id check as built ("a later folder holds one of its new ids"). The id check missed a cut folder no later folder took a `new` row from: cut before any measured `new` run, or every run refused by the reuse checks (code-review F2). It is dropped, not kept beside `resumed.txt`: under this card a folder's `new` ids reach a later folder only through a resume, which now always writes `resumed.txt`, so the two would be two roads to one fact. `::resume_why` reads `text_at(<base>/<day>/resumed.txt).strip() == <name>` for every day of `::days_of(base)` other than the folder itself.

The record of the resumed folder: B (the step run with `--resume A`) holds A's reused `new` rows and their score rows (`::record`, as built) and `resumed.txt` = `A`, written by `::close` whether B finished or was cut (FK2). B cut again holds `cut.txt` and `resumed.txt`. `--resume B` is taken (it is not named by any `resumed.txt`). B's pool holds A's reused rows too, so nothing is lost. The cut line says a second cut stops the queue (FK3).

## 5. limit_exit (edge 4)

- Type: an int other than 0, or a non-empty list of such ints; a bool is refused (`type(v) is int`, never `isinstance`); 0 is refused (exit 0 is a success; arm.py writes `harness exit %d` for a non-zero exit only).
- Where read: the launch row `launch.limit_exit`, and the step model's gateway row `launch.endpoints.<model>.limit_exit`. Both are checked at load (`::load_arms`, `::check_endpoint`) by one helper, before any tree is built. Refusal: `<where>: limit_exit <json>: an exit (an int, not 0, not a bool) or a non-empty list of them`, exit 2. `limit_exit` leaves `LAUNCH_TYPES` (its `isinstance` check let `true` through: code-review F3). It stays in `LAUNCH` (allowed keys). `::check_endpoint` still strips it before `arm.endpoint_why` (as built).
- Which wins: the model's endpoint row's key when present, else the launch row's (as built: a gateway is its own backend with its own exits). No union.
- `::limit_exit(launch, model)` returns a tuple: `()` without a key, `(n,)` for an int, `tuple(list)` for a list. `()` gives `cut_runs` an empty limit set: no cut, `finished.txt` as before L-648JHC.
- Codex: `[23, 15]` (the Lead's choice). 23 is the adapter's limit exit; 15 is a limit seen before its form is known (G12). A 15 that is an outage, left with no measured retry, also reads as a cut: exit 3, no score. That is the safe direction, and it matches the adapter, where two 15s in a row write `paused.json` and every later session exits 23. Before `--resume` the Lead reads that run's raw.txt, refused.json or paused.json (G12).
- Claude: no key (part 12).

## 6. What stays and what changes on the branch

- Stay: `::repetition` (docstring: "a run or score row's"), `::reusable`, `::reuse`, `::record`, `::repeated`, `::adaptive`, `::run_once`, `::score`, `::latest_rows`, refusal rows 2 to 4 and 7.
- Change: `::measured_runs` (part 2, same values); `::cut_runs` (part 2); `::close` (part 3); `::limit_exit` (a tuple, part 5); `LAUNCH_TYPES`, `::load_arms`, `::check_endpoint` (part 5); `::resume_folder` (row 5); `::resume_why` (rows 6, 8); `::resume_runs` (row 1, `arms`, returns `(ids, name)`); `::run` and `Exam` (pass the arm ids, keep `resumed`); the module docstring (8.5).
- New: `measured_reps`, `MEASURED`, `CUT`, `RESUMED`, the `limit_exit` check helper.

## 7. Tests (edge 5)

The fixtures change first. `cut_run` writes `cut.txt` (the stamp, one line) where it removes `finished.txt`. So does `test_resume_after_another_step_reused_the_folders_old_runs`. `limited(...)` takes the harness's exit (default 23) and returns a handle that sets how many sessions are still cut, so one root can run healthy and then limited. Rows, strongest first; "files" are those of the newest folder of the base unless named:

- R1 `test_resume_cut_at_a_reused_rep_is_a_cut` (code-review F1). Root `limited(..., "new", 0)`, launch `limit_exit` 23. Two runs `--arm new`, exit 0 each; the newer becomes A, a cut folder (fixture). Every score row of A's rep-1 `new` run gets `catch: unmeasured`. Then every `new` session exits 23, and `main(argv + ["--resume", A])` gives exit 3. Files: no `finished.txt`; `cut.txt` = `[<B stamp>, "critic/T1 new 2"]`; `resumed.txt` = A's name. `runs.jsonl` holds A's measured rep-2 `new` row (the collision is real). The cut line names B and A. As built this gives exit 0 and `finished.txt`.
- R2 `test_resume_of_a_cut_with_no_measured_new_run` (code-review F2). Root `limited(..., "new", 99)`. `--arm new --arm bare` gives exit 3 (A, no measured `new` row). The harness is healed. `--resume A` gives exit 0: B holds `finished.txt` and `resumed.txt` = A. `--resume A` again gives exit 2, output `already resumed in critic/<B>`, and the base listing is unchanged. As built the second resume is taken.
- R3 `test_limit_cut_writes_no_finished` (as built, rows added; argv `--arm new --arm bare`). Columns: arm cut, sessions cut, harness exit, launch extra, exit:
  - `("new", 99, 23, {}, 3)`: no `finished.txt`; `cut.txt` line 1 the stamp, then 1 line `critic/T1 new 1`; one cut line naming the folder and `1 cut repetition(s)`.
  - `("new", 1, 23, {}, 0)`: a limit then a measured retry of the same launch (same stamp and rep): `finished.txt`, no `cut.txt`, no cut line.
  - `("bare", 99, 23, {}, 3)`: bare-only limit rows are a cut (plan-review F1): `cut.txt` names `critic/T1 bare 1`.
  - `("new", 99, 15, {"limit_exit": [23, 15]}, 3)`: a listed second exit is a cut.
  - `("new", 99, 23, {"limit_exit": 7}, 0)`: an exit the harness does not give is no cut (code-review F5): `finished.txt`.
  - `("new", 99, 23, {"residual": "r"}, 0)`: no key: `finished.txt` as before L-648JHC.
- R4 `test_limit_exit_types` (code-review F3). The site, the value, whether it is refused. Refused at `seeded.load_arms` (`main` exit 2, output holds `limit_exit`): launch `true`, launch `[23, true]`, launch `[]`, launch `"23"`, launch `0`, endpoint `true`. Loaded: launch `23`, launch `[23, 15]`, endpoint `[7]`.
- R5 `test_resume_refuses_a_folder_not_this_steps_cut`. Each row gives exit 2, its why text from part 4, and the base listing unchanged:
  - (a) the cut folder with its `cut.txt` removed: row 5;
  - (b) a `--arm bare` run made a cut folder (fixture), named by a `--arm new --arm bare` step: row 8;
  - (c) `--arm bare --resume <cut>`: row 1.
- R6 `test_cut_runs_reads_the_measured_catch`, pure, rows built by hand. Runs: one `new` row `S-critic.T1-new-1` with rep 2 and status `unmeasured: harness exit 23`; one `S-critic.T1-new-2` with rep 2 and status `measured`. Scores of the second, every catch `unmeasured` (its judge failed): `cut_runs(runs, scores, (23,)) == {("critic/T1", "new", ("S", 2))}`. With one catch `caught`: `set()`.
- R7 `test_limit_exit_of_the_endpoint_row_wins` (as built, values now tuples): the endpoint row's 7 against the launch row's 23 gives `((7,), (23,))` for models `m` and MODEL; a launch with no key gives `()`.

The rows kept as built pass unchanged once the fixture writes `cut.txt`: `test_resume_reuses_the_cut_folders_new_runs`, `test_resume_launches_an_unmeasured_run_anew`, `test_resume_takes_no_other_folders_runs`, `test_resume_records_the_reused_rows`, `test_resume_refuses` (the place battery; `@/{aside}` is row 4), `test_resume_refuses_an_already_resumed_folder` (now through `resumed.txt`), `test_resume_after_another_step_reused_the_folders_old_runs`, and `test_resume_refuses_another_steps_folder` (row 7). The critic's scratch `test_gap.py` calls `cut_runs(rows, 23)`; R1 replaces it and the scratch file is not ported.

## 8. Text rewrites (edge 6), old -> new, verbatim

8.1 Adapter spec, G12 sentence 5 (the bullet beginning "A participant step's"). Old:

> A participant step's `new` runs cut by a limit are reused (L-648JHC, built): when an arm run ended on the launch row's `limit_exit` and no measured run of the same task, arm and repetition is in the folder, `seeded.py run` writes no `finished.txt`, names the folder and exits 3. After the reset the step's command is repeated, at most once, with `--resume <that folder>`, which reuses its finished `new` runs under the checks of bare reuse and refuses a finished, already resumed or another step's folder.

New:

> A participant step's `new` runs cut by a limit are reused (L-648JHC). A cut is an arm run of the step that ended on an exit its `limit_exit` names (an int or a list of ints in the launch row, the model's `endpoints` row's own key first; Codex `[23, 15]`), while no score row of the same task, arm and repetition holds a measured catch. A repetition is `seeded.py::repetition`, the run id's exam stamp and its `rep`, so only a run launched by the same step clears a cut. On a cut, `seeded.py run` writes `cut.txt` (the stamp, then one line per cut repetition) in place of `finished.txt`, names the folder and exits 3. After the reset the step's command is repeated, at most once, with `--resume <that folder>`. It reuses the folder's finished `new` runs under the checks of bare reuse, and the new folder's `resumed.txt` names the folder. It refuses a folder holding `finished.txt` or no `cut.txt`, a folder another folder's `resumed.txt` names, a folder holding no `new` run, another model's or role's folder, and a step without `--arm new`.

The rest of that bullet ("Cut again: ..." onward) stays.

8.2 Adapter spec, part 10, "Before the queue". Old:

> the edited arms.yaml in the worktree only, its byte copy in the report folder;

New:

> the edited arms.yaml in the worktree only, its launch row holding `"limit_exit": [23, 15]` (G12: without it a cut step writes `finished.txt` and is scored as whole), its byte copy in the report folder;

Part 10, "A limit hit in the middle of a step". Old:

> with the launch row's `limit_exit` set it writes no `finished.txt`, names the cut folder and exits 3 (G12, L-648JHC).

New:

> with the launch row's `limit_exit` set it writes `cut.txt` in place of `finished.txt`, names the cut folder and exits 3 (G12, L-648JHC).

8.3 Adapter spec, C4 "Behaviour". After the sentence

> The summarise copy counts `unmeasured: harness exit 23` rows as `paused: limit`, apart from outages (G12).

add:

> The launch row holds `"limit_exit": [23, 15]`. In the report folder's copies, `run_exam.py::launched` takes the stamp from `finished.txt`, else from line 1 of `cut.txt`, and `status.py` prints `cut` for a folder holding `cut.txt`. summarise's PARTS names finished folders only, and a cut folder is named in result.md.

Section 12's history list gains:

> - Re-spec of L-648JHC (t-11046JHC, after reviews t-11044JHC and t-11045JHC): G12 sentence 5, part 10's gate and limit paragraph, C4.

8.4 EXAMS.md, section 6, Command. Old:

> A step a limit cut (arms.yaml `limit_exit`) writes no `finished.txt` and exits 3; `--resume` with its folder reuses that folder's finished `new` runs.

New:

> A step a limit cut (arms.yaml `limit_exit`: an exit or a list of them, a model's `endpoints` row's own key first) writes `cut.txt` in place of `finished.txt` and exits 3. `--resume <its folder>` reuses that folder's finished `new` runs, and the new folder's `resumed.txt` names the folder. It refuses a folder holding `finished.txt` or no `cut.txt`, one already resumed, one holding no `new` run, another model's or role's folder, and a step without `--arm new`.

Section 6, Finished or nothing. Old:

> `run` writes `finished.txt` into the result folder when every task ran and no limit cut a run (else exit 3; the step goes on with `--resume`).

New:

> `run` writes `finished.txt` into the result folder when every task ran and no limit cut a run. A step a limit cut writes `cut.txt` instead and exits 3: its first line is the same stamp, then one `<task> <arm> <rep>` line per cut repetition. The step goes on with `--resume`. Wherever this guide reads the `finished.txt` stamp, a cut folder's stamp is that first line.

That last sentence answers every place that reads the stamp: Part B steps 4 and 8, section 7's denials read and the outage read. Their texts stay.

8.5 seeded.py module docstring. Old:

> Results: measure/runs/forge-roles/<set>/<yyyymmdd>[-n]/{runs.jsonl, scores.jsonl, lot.json, judges/, finished.txt}; raw logs in copies_root.

New:

> Results: measure/runs/forge-roles/<set>/<yyyymmdd>[-n]/{runs.jsonl, scores.jsonl, lot.json, judges/, finished.txt or cut.txt, resumed.txt after --resume}; raw logs in copies_root.

Old (it runs over two lines):

> 3 `run` was cut by a limit (a launch row's `limit_exit`) and wrote no finished.txt.

New:

> 3 `run` was cut by a limit (`limit_exit`) and wrote cut.txt in place of finished.txt.

The usage line "a folder without finished.txt (the run did not finish) is refused, never ranked" stays.

## 9. Otherwise (every choice the card holds or reads)

| choice / state | case not named elsewhere | what happens |
|---|---|---|
| `limit_exit` | absent at both sites | no cut check; `finished.txt`; limit rows read as outages (EXAMS.md section 7) |
| `limit_exit` | bool, 0, `[]`, non-int, a list holding one | refused at load, exit 2, nothing built |
| harness exit | not in the list | no cut; `::run_once`'s retry; an unmeasured repetition goes by the outage reading |
| harness exit | 15 from an outage, Codex | a cut, exit 3; the Lead reads raw.txt and refused.json/paused.json first (part 5) |
| limit row | on a judge row | ignored; the arm's catches go unmeasured, as for any failed judge |
| run row | no `rep` (rows written before rep) | its own repetition; never a limit row of a live exam (`::attempt` always sets rep) |
| retry | measured status, judge failed, after a limit | a cut (part 2); the resume relaunches it |
| step | raises before close | neither marker; `--resume` refuses (row 5); rerun without it |
| folder named | still running | refused (row 5); the queue's gate "no seeded.py run alive" holds the rest |
| two `--resume A` at once | both before either closes | both taken (FK2 (a)); the gate "no seeded.py run alive" (discipline) |
| B (a resume) | cut again | `cut.txt` + `resumed.txt`; the cut line says stop the queue; `--resume B` taken (FK3) |
| B (a resume) | raises | no `resumed.txt`; A may be resumed again; B's spend is lost, as for any failed step |
| a bare step | cut | `cut.txt`, exit 3; repeated without `--resume` (G12); `--resume` of it refused (row 8) |
| `cut.txt` | read by score or --table | not read; they key on `finished.txt` alone |
| a driver | meets exit 3 or `cut.txt` | the C4 copies (part 3); the 25.12 Claude copy never meets one (no key) |

## 10. Readers

The brief carries no readers list; this one is mine.
- `measure/tools/seeded.py`. Readers: `forge/tests/test_seeded.py` (changes in this card); `measure/runs/forge-roles/all-20261222/run_savant15.py` (calls load_arms, Exam, run_once, put_file, FINISHED: unchanged, since its arms.yaml has no `limit_exit` and Exam keeps its constructor); EXAMS.md's `python -c` commands (load_key, task_ids: unchanged); the scratch `test_gap.py` (not in the repo; replaced by R1).
- `finished.txt` (behaviour unchanged when no key is set). Readers: seeded.py score, latest_rows, resume_folder (part 3); the main-20261225 run_exam.py, status.py and summarise.py (C4, part 8.3); the all-20261202 copies (records: unchanged); EXAMS.md Part B steps 4 and 8, section 7, the canary step (one sentence, 8.4).
- `cut.txt`, `resumed.txt` (new). Readers: seeded.py resume_folder and resume_why; the C4 copies (status, launched).
- arms.yaml `limit_exit`. Readers: seeded.py load_arms, check_endpoint, limit_exit. arm.py never sees it: `::spec_for` copies named keys only, and `::check_endpoint` strips it before `arm.endpoint_why`. The digest of `::endpoint_check` excludes it: unchanged. The arms.yaml in the repo has no key; C4 adds it in the exam worktree only.
- The adapter spec's part 10 and C4. Readers: C3 (EXAMS.md's Codex section, not built on this branch: Grep `Codex subscription run on main` gives 0, the control `Codex` gives 2) and C4: both change in their own streams.
- Search: Grep `finished\.txt|FINISHED|cut\.txt|resumed\.txt|limit_exit|cut_runs|measured_runs|resume_why|resume_runs` over READER_ROOTS less RECORDS and archive: forge/ 20 (test_seeded.py only), measure/tools 30 (seeded.py only), factory/.claude/.github/CLAUDE.md/AGENTS.md 0 (positive control: `\.py` in factory/ hits). `import seeded|seeded\.(...)` outside specs/archive/logs: test_seeded.py 12, run_savant15.py 1, EXAMS.md 3.
- Blind spots. Transitive: status.py and run_exam.py read the folders, answered above. Built name: `"unmeasured: harness exit %d"` is arm.py's text, rebuilt here as built; arm.py itself is unchanged. Pinned value: the Claude launch row has no `limit_exit` (arms.yaml, per the code review; not re-read). Short stem: `rep` searched as `["rep"]|get("rep")|'rep'` (part 11). Prose: EXAMS.md, answered in 8.4. Base: w/t-11043JHC is 51c7050b (ref file); whether origin/main moved since is not checked: no shell.

## 11. Siblings and analogs

- Keys of a run by (task, arm, rep) alone in seeded.py: one, `::cut_runs` (as built, l. 660 at 51c7050b), changed here. Grep `\["rep"\]|get\("rep"\)|'rep'` over *.py: seeded.py 3 hits (cut_runs, score_rows writing `rep`, repetition), test_seeded.py 1: the test of two folders' sessions asserts `(arm, rep)` over one first exam with no reuse, which is correct there and stays.
- Other readers of "measured" per row, not per repetition, use `catch in ("caught", "missed")` inline: `::measured_pair`, `::ruler`, `::passage_marks`, `::tally`, `::snapshot_line`. They read catches, not repetitions, and are unchanged. `MEASURED` is used by `measured_reps` only (small choice S3).
- `::repetition` is already shared by `::outcomes`; `::reusable` orders by stamp and run counter, not rep. Neither is affected.

## 12. Unknowns

- Claude's limit exit: not measured. The one exit seen in the committed runs.jsonl, Grep `unmeasured: harness exit -?[0-9]+`, is `exit 1`, 3 rows, in canary/20261222: generic, so not a limit sign. Without a key, a Claude step cut by its limit finishes with `finished.txt` and its rows go by the outage reading (as before L-648JHC). Measuring step M1 (not this card): find a Claude session ended by its usage limit, from the old forge's raw.txt or one provoked on a small plan, and record its exit and stdout. Only then a key; if the exit is 1, listing it would make every outage a cut, and that is a fork then (FK4).
- No folder in any base was resumed by the branch's code, so dropping the id check strands no record. This is an estimate, not verified: the branch is unmerged (`gh pr list` returned [] in the code review). The Lead checks `git log origin/main --oneline -- measure/tools/seeded.py | head -5` for a t-11043JHC commit.
- The worktree's working state (clean or not) is outside this role's tools: a tier with Bash is needed.

## 13. Forks

- FK1 The cut marker (edge 2). (a) Recommended: `cut.txt` in place of `finished.txt` (the stamp, then the cut repetitions). The code then refuses a running, killed or failed folder at `--resume` (row 5); the drivers get the stamp they read; result.md gets the cut list. Cost: one file, two lines in close, one refusal, a fixture line. (b) As built: the absence of `finished.txt` alone. `--resume` then takes a running or failed folder (Launch once is discipline), status.py cannot tell cut from running, and `launched()` has no stamp for a cut folder.
- FK2 When `resumed.txt` is written (edge 3). (a) Recommended: at close, finished or cut. A resume that fails midway leaves A resumable, and a running resume does not block a second one (the gate holds that). (b) Right after the folder is claimed: a concurrent second resume is refused in code. But a resume that fails leaves A refused for good, and the line must be removed by hand.
- FK3 A resume of a resume (a second cut). (a) Recommended: taken, and the cut line says the queue stops (G12). The stop is the Lead's, and the owner's word may continue. (b) Refused in code (a folder holding `resumed.txt`): G12's "at most once" is in code, and going on needs a run without `--resume`, a whole window.
- FK4 Claude's limit exit (another pile's zone: the Claude exam). (a) Recommended: a worklist row, measuring step M1, then the key in the Claude launch row. (b) Leave Claude without a key. The road is the same either way; only the value is missing.

- Taken (decided by the Lead, until the owner's word, 25.12.2026): FK1 (a), FK2 (a), FK3 (a), FK4 (a) -- the measuring step M1 is its own work-list record (a live limit hit is outside this card's reach).

## 14. Small choices closed

- S1 0 refused as a limit exit (arm.py records only non-zero exits).
- S2 The id check of "already resumed" is dropped for `resumed.txt` (one road to one fact; part 4).
- S3 `MEASURED` serves `measured_reps` only; the five score-side inline copies stay (no behaviour change, out of reach).
- S4 `score` and `--table` messages unchanged; their texts stay accurate for a cut folder.
- S5 `resumed.txt` holds the folder's name only (resume_folder already pins it to this set's base).
- S6 `cut.txt` lines `<task> <arm> <rep>`, sorted; the stamp first, as `finished.txt`'s one line.
- S7 Rep numbering stays `measured_runs + 1` (part 2).
- S8 Refusal row 1 (no `new` arm) runs before any folder is read.
- S9 The refusal suffix `without --resume every new run is launched` stays on every row.

## 15. Contradictions met

- The brief's S1 says only "no finished.txt"; a positive marker (`cut.txt`) is added as FK1, not silently.
- Code review F2 asked that `resumed.txt` be read "as well as the ids"; the ids are dropped (S2, one road).
- G12 says "at most once", and FK3 (a) leaves a second resume to the Lead.
- The brief's non-goal "drivers stay out" against edge 2's "what each reader does": answered by C4's text (8.3), no driver edit.

## 16. Trail

Read: the adapter spec at 51c7050b (parts 7, 10, 11 C3 and C4, items G9 to G13, sections 12 to 16); both reviews; the critic's test_gap.py; seeded.py (header, check_endpoint, load_arms, Exam, claim_dir, resume_folder, resume_why, resume_runs, limit_exit, cut_runs, read_jsonl, days_of, prior_rows, record, new_id, spec_for, endpoint_check, text_at, ask_judge, marks_of, keep_judge, settle, judge_critic, verdicts_for, score_rows, fresh, attempt, run_once, matches, judged_now, keyed, reusable, once, reuse, arm_rows, repeated, repetition, outcomes, every, majority, measured_runs, adaptive, run_task, run_tasks, run, close, latest_rows, judge_models, snapshot_line, outage_ids, score, the argparse lines of `run`); test_seeded.py (the resume and limit block, the two folders' sessions test); main-20261225 run_exam.py and status.py in full, summarise.py by Grep; EXAMS.md Part B steps 2 to 12 and section 6 lines; the frame spec's variety walk; critic.md's readers line; dispatch.py READER_ROOTS and RECORDS; the worklist row L-648JHC by Grep; the worktree's .git and the branch ref.

Greps (pattern, hits): `finished\.txt|FINISHED` over *.py, 86 in 23 files (seeded.py 16, test_seeded.py 25, the exam copies, free-path and memory scripts; the forge/tools hits are other words); the reader-roots Grep and `import seeded` (part 10); `["rep"]` forms (part 11); `in \("caught", "missed"\)` in seeded.py, 7 lines; `unmeasured: harness exit -?[0-9]+` over runs.jsonl, 3 (part 12); `Codex subscription run on main` in EXAMS.md, 0, with the control `Codex`, 2.

Not measured: every run (no shell); test names and fixture lines are from reading, not running. Derived, not run: R1's next rep of 2 comes from `measured_runs(kept) + 1` with the rep-1 run excluded by `failed`, as in the as-built `test_resume_launches_an_unmeasured_run_anew`, whose assertion `len(got) == 2` shows the same collision on a healthy harness.

## 17. Fixes of the plan review t-11048JHC (taken by the Lead, until the owner's word; they override the parts named)

Review: forge/specs/reviews/20261225-seeded-limit-resume-spec-review.md (committed with this part).

- F1, choice (a). In `seeded.py::repeated` and `::adaptive`, an iteration that measured nothing for this arm (no score row with a measured catch for its repetition) while any of its attempts (the run or its retry) ended on one of the arm's limit exits ends that arm's loop for this task (widened by the Lead after the build: a limit then a failed or judge-less retry is a cut too): no further iteration of this (task, arm) is launched in the step. The repetition stays without a measured row, so it is a cut (part 2): `cut.txt`, exit 3, and `--resume` relaunches it. `Exam` carries the step's limit exits per arm (the tuple of part 5) so the loops can read them. Part 10's "up to 8/12 launches" sentence reads "up to 8/12 launches, fewer when a limit ends an arm's loop". Part 9 gains the row: a limit that heals inside one top-up loop -> without this stop the arm ends a repetition short and no cut is flagged (the harm of code-review F1). Part 1's direction of error is unchanged and now holds for this case.
- New test row R8 `test_a_limit_ends_the_arms_loop` (part 7): repeat 2, launch `limit_exit` `[23, 15]`, a fake harness that exits 23 on its first two calls for `new` and 0 after. `run --arm new --arm bare` gives exit 3; `cut.txt` lists `new` rep 1 of the task; the `new` arm was launched twice for the task (the run and its retry), never a third time. A second row with the adaptive mode (Q5 majority of 3, one measured `new` repetition reused): the cut iteration at rep 2 ends the loop; exit 3; `cut.txt` lists rep 2. Red-before: as built both rows give exit 0 and `finished.txt`.
- F2. Part 0's DoD exceptions read: "except the controls that pass both ways: R3 rows 2, 5 and 6; R4 launch `[23, true]`, `[]`, `"23"`; R6's red-before is the as-built `cut_runs(runs, 23)` giving set()".
- F3. In parts 8.1 and 8.4 "and a step without `--arm new`" becomes "and a step that runs no `new` arm".
- F4. In part 4, the paragraph after the table, "which now always writes `resumed.txt`" becomes "which writes `resumed.txt` when it closes; a resume that raised holds A's ids with no marker, and the id check would then refuse A for good (FK2 (b)'s cost), so it is dropped, not kept beside `resumed.txt`".
- F5 (a). Part 3's duty for `run_exam.py::main` is moot: the Codex exam uses its copy for `launched` only (adapter spec part 10), and the Claude copy never meets a cut while the Claude launch row has no `limit_exit` (L-654JHC). (b) Part 10's `cut.txt` readers add EXAMS.md's by-hand stamp reads (Part B steps 4 and 8, section 7); the Lead names a cut folder in result.md (summarise lists finished folders only). (c) Part 10's seeded.py readers add measure/runs/forge-roles/all-20261222/rejudge_old_head.py (Exam, load_arms, judge_critic, keep_judge, new_id): unaffected, its arms.yaml names no key and Exam keeps its constructor's existing arguments (the limit exits are a new keyword with an empty default).
