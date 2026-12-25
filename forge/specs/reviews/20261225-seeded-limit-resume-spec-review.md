# Review t-11048JHC: plan gate of the re-spec 20261225-seeded-limit-resume-spec.md (t-11046JHC) at 2a459ed2

spec (L-648JHC re-spec): blocker -- failure_class: spec; 1 blocking (F1: a limit that heals inside one top-up loop leaves an arm one repetition short with no cut), 4 fix in round (F2 to F5).
part 2 closes code-review F1: fit -- traced on test_gap.py's scenario with the spec's functions over the branch's real ::reusable, ::once, ::repetition: `cut_runs` gives {(T, new, (B, 3))}; as-built measured_runs and the spec's agree (2).
part 2 closes R6 (measured retry, judge failed): fit -- all catches unmeasured gives {(T, new, (S, 2))}; one `caught` gives set().
part 4 refusal rows reachable: fit -- rows 1 (R5c), 2 to 4 (test_resume_refuses), 5 (R5a), 6 (R2), 7 (test_resume_refuses_another_steps_folder), 8 (R5b) each reached; row 8 does not fire on R2's A (it holds `new` limit rows).
FK2 (a) against a resume that fails midway: fit_with_fixes -- B raised leaves no marker: A stays resumable (row 6 reads resumed.txt only), B is refused (row 5); F4 corrects the stated reason.
cut.txt readers (FK1 a): fit_with_fixes -- F5.
limit_exit typing: fit -- int not 0, non-empty list of them, bool by `type(v) is int`, endpoint row wins, no union; null and `[23, 0]` fall under the helper's refusal.
R1 to R7 buildable without a question: fit_with_fixes -- F2 (the red-before exceptions are incomplete).
part 8 rewrites, G12 "at most once" under FK3 (a): fit_with_fixes -- F3; "at most once" stays prose, the code takes `--resume B`, the cut line and 8.1's kept "Cut again" sentence carry the stop: consistent.
silent edges: blocker -- F1.
class completeness: keys of a run by (task, arm, rep) alone: one, `::cut_runs` (seeded.py l.660 at 2a459ed2), named by the spec; the hit is the grep's own positive control. Neighbours walked: both top-up loops (::repeated, ::adaptive: F1), both reuse pools, the measured-catch definition across run-judged items (consistent, I-c), readers of cut.txt and of finished.txt (F5).
one road: fit -- `limit_exit` is a data row with a default (absent: no cut), read by the launch or endpoint key; no harness name reaches code.
factory node: n/a -- measure/tools is the forge's exam tool, not factory/.
VARIETY: fit -- axis 8 held by key; an unknown limit exit (Claude) leaves the key out and the step finishes as an outage, named in part 12.
tests: fit_with_fixes -- F2; each row's expected value has its source (code-review F1/F2/F3/F5, plan-review F1, G12).
otherwise: a limit healed inside the step (F1); a resume that raises (covered, F4); two resumes at once (covered by the gate); close failing between resumed.txt and the marker (window of two small writes, no finding); a negative exit (allowed, arm.py writes `%d`); a no-rep limit row (unreachable: ::attempt always sets rep; reused rows are measured).
probe: none -- plan gate, no new behaviour built; the trace ran in a scratch test against the branch's functions (Trail).
replacement texts: F3, F4 re-read; not re-read: none.

## Findings

F1 (blocks; spec parts 1 direction of error, 2, 9; I-b) A limit that heals inside one top-up loop is never a cut, and the arm ends a repetition short.
`::repeated` fixes its iteration count once (`range(repeat - measured_runs(scores))`) and numbers each iteration `measured_runs(scores) + 1`. A cut iteration measures nothing, so the next iteration reuses its rep. Scenario (repeat 2, Codex `[23, 15]`): iteration 1 at rep 1 ends 23, its retry 23. The reset passes, or the Lead removes paused.json (plan review F2 names both as reachable), and iteration 2 runs at rep 1 again and is measured. Then `hit` {(T, new, (B, 1))} minus `measured_reps` {(T, new, (B, 1))} is empty: `finished.txt`, exit 0, and the arm holds 1 measured repetition of W-200's 2. Measured: scratch test_limit_healed_inside_the_step (the real ::repeated, the spec's functions) asserts `calls == [1, 1]`, `measured_runs == 1`, `cut_runs == set()`. The same happens in `::adaptive`: new holds 1 measured, so `range(3 - 1)` gives iteration 1 at rep 2 cut and iteration 2 at rep 2 healed. That is 2 runs where Q5 asks 3, which is code-review F1's harm, and no cut. The spec's own direction of error ("a missed cut lets a folder with a missing repetition be scored as whole") says this must be a cut. Part 9 has no row for it. `limit_exit` is open to any gateway row (I-d), so a harness whose limit heals within minutes meets this often.
Fix: part 9 names the case and the spec closes it one way. The choice is the Lead's. Candidates: (a) a top-up iteration whose run_once ended on a limit exit ends that arm's loop. The repetition then stays cut, exit 3, and `--resume` relaunches it. This needs the codes in `Exam` and changes part 10's "up to 8/12 launches" sentence. (b) Accept it as an outage's shortfall, with the why, and amend part 1's direction-of-error paragraph. In both cases a part 7 row pins the result.

F2 (fix in round; part 0 DoD, part 7) The DoD's list of rows passing both ways ("R3 rows 2 and 6") is incomplete. A builder cannot show red-before for:
- R3 row 5 `("new", 99, 23, {"limit_exit": 7}, 0)`: as built, `"harness exit 7"` is not among the statuses, so the run gives exit 0, finished.txt and no cut.txt. Read, not run.
- R4's launch `[23, true]`, `[]` and `"23"`: as built `types()` already refuses them with "field limit_exit must be a int", which holds `limit_exit`. Measured: scratch test_r4_as_built, 7 rows.
- R6 called with three arguments on the as-built two-parameter `cut_runs` raises TypeError. That shows a signature, not the claimed effect. Its behavioural red is the as-built call `cut_runs(runs, 23) == set()`, which returns set() because "measured" is in the statuses.
Fix: the DoD line reads "except the controls that pass both ways: R3 rows 2, 5 and 6; R4 launch `[23, true]`, `[]`, `"23"`; R6's red-before is the as-built `cut_runs(runs, 23)` giving set()".

F3 (fix in round; parts 8.1, 8.4) "and a step without `--arm new`" claims more than row 1 checks. A step with no `--arm` picks every arm, `new` included, and is not refused. Replacement in both: "and a step that runs no `new` arm".

F4 (fix in round; part 4, the paragraph after the table) "which now always writes `resumed.txt`" is false for a resume that raises. `::record` copies A's ids into B at reuse time, and `::close` never runs. The decision to drop the id check stands, and is in fact required by FK2 (a): with the id check kept, a raised B would refuse A for good. Replacement: "which writes `resumed.txt` when it closes; a resume that raised holds A's ids with no marker, and the id check would then refuse A for good (FK2 (b)'s cost), so it is dropped, not kept beside `resumed.txt`."

F5 (fix in round; parts 3, 8.3, 10) Readers.
(a) Part 3 gives `run_exam.py::main` a duty (log `cut by a limit`, stop the model without counting a failure) and says the drivers' duties go into 8.3. 8.3 does not carry it. The adapter spec's part 10 says the copy is used "for its function `launched` only". Fix: part 3 says main's duty is moot for the Codex exam (part 10) and the Claude copy never meets a cut.
(b) Part 10's `cut.txt` readers omit EXAMS.md's by-hand stamp reads (Part B steps 4 and 8, section 7), which 8.4's last sentence sends to `cut.txt`'s first line. They also leave unsaid who names the cut folder in result.md (summarise or the Lead).
(c) The import search omits measure/runs/forge-roles/all-20261222/rejudge_old_head.py (Exam, load_arms, judge_critic, keep_judge, new_id). It is unaffected, since its arms.yaml names no key and Exam keeps its constructor. Add it to part 10's seeded.py readers.

## Seam and class notes

- `measured_runs` keeps its values: within one stamp, at most one run per (task, arm, rep) holds a measured catch, because a run with none does not raise the count, so the next iteration reuses its rep. This holds for a retry (its catches are the status word before `:`, ::verdicts_for), a judge-failed top-up and a void run. F1's healed case also keeps one measured run per rep. Reused rows differ by stamp.
- `measured_reps` uses `.get` for task and arm while `hit` uses `r["task"]`: run rows always carry both (`::attempt`, `::score_rows`), and the D-16 H fixture feeds score rows with no arm. Consistent.
- `judged_by: run` items give caught/missed when the critic judge failed. Such a repetition counts as measured in both readers (I-c holds), as built.

## Spot-checks

- The old texts of 8.1, 8.2 (both), 8.3, 8.4 (both) and 8.5 each match their carrier once (grep -c 1 each, Trail).
- Section 12 of the adapter spec is "Forks" and holds the history list (the D-98CWD and fix-round rows): 8.3's "Section 12's history list" is right.
- finished.txt readers: `finished\.txt|FINISHED` over *.py, case-insensitive, gives 86 in 23 files, as part 16 says. The forge/tools, board and archive hits are other words. judge_cal.py prints "finished".
- The test world holds the one task T1 (`lay`), so R1's `cut.txt` = `[<B>, "critic/T1 new 2"]` and R3's single cut line hold.
- R2 traced: A gets 10 cut `new` sessions (repeated 2x2, then adaptive 3x2 against bare), below 99. The first `--resume A` passes rows 1 to 8, and B reuses A's bare runs through `reuse`. As built, the second resume is taken: B holds no `new` id of A.

## Trail

- Read: the spec (whole); code review t-11045JHC (whole); plan review t-11044JHC (verdict and F1 to F3); test_gap.py; seeded.py at 2a459ed2: header and docstring, LAUNCH/LAUNCH_TYPES, fields, types, check_endpoint, load_arms, Exam, claim_dir, day_key, resume_folder, resume_why, resume_runs, limit_exit, cut_runs, days_of, prior_rows, record, verdicts_for, score_rows, attempt, run_once, reusable, once, reuse, arm_rows, repeated, repetition, outcomes, every, measured_runs, adaptive, run_task, run, close, score (folder check); arm.py::outcome (a non-zero exit wins); test_seeded.py: lay, stubbed, the D-16 H repeated test, and the resume and limit block (cut_run to the end); adapter spec part 10's limit paragraph, C4, the G12 bullet and section 12; EXAMS.md steps 4 and 8 and the section 6 lines.
- `git status --porcelain` in the worktree: only `?? forge/specs/reviews/20261225-seeded-resume-code-review.md`. `git diff --stat 51c7050b 2a459ed2`: the spec alone.
- Greps: `\brep\b|"rep"|'rep'` in seeded.py gives cut_runs l.660 as the only (task, arm, rep) key. `seeded\.(close|cut_runs|limit_exit|resume_*|measured_runs|Exam)` outside test_seeded.py gives run_savant15.py and rejudge_old_head.py (Exam only). The old texts of part 8 give 1 each.
- Scratch: C:/Users/i_mas/AppData/Local/Temp/claude/s/236103067267/scratchpad/t-11048JHC-1/test_spec_trace.py (the spec's part 2 copied verbatim over the branch's seeded). `SEEDED_TREE=<worktree> python -B -m pytest test_spec_trace.py -q -p no:cacheprovider` gives `10 passed in 0.17s`: the F1 scenario, R6 both ways, the healed limit (F1 of this review), and R4 as built (7 rows).
- Witness: `python -B -m pytest forge/tests/test_seeded.py -q -p no:cacheprovider -k "resume or limit"` gives `29 passed, 369 deselected in 57.88s`.
