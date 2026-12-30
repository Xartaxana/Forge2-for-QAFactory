# t-11677ZSB: re-review 3 of w/t-11671ZSB (L-687VTL), c887b7b54..93dffbf2a

verdict: fit_with_fixes
blocking the merge: 0; to fix before the merge: 1 (S1, tests only)

No wrong refusal, no silent relaunch and no moved fingerprint was found.

## Finding

S1. **Two load-bearing halves have no test** (`test_seeded.py::test_resume_counts_the_runs_it_does_not_take`). The code is right today; both mutants survive.
- `check_drift` given the arms.yaml row instead of the step's row. arms.yaml says `opus`, the runs carry the exact id, so that slip would refuse every `--resume` of a real exam. No row resumes with a row model other than the step's.
- `carried` without its task filter: a task with no carried run would get a false line. No resume row has two tasks.

Patch below.

## Edges

- edge 1 rules_of: fit -- old and new `build` run on the real arms.yaml, one critic task: `new` and `old` for critic, lead, builder, designer, scout, and `bare` (as worker): all parts and the git tree equal in 11 of 11; `rules_of` alone gives the same `rules_bundle`.
- edge 2 the new row: fit, test missing (S1) -- one caller, `run`; `resume_runs` refuses a step without `new` before it. Real `build`: unchanged rules taken, also with `--model` over another row model; a changed `remove` or `closure` refused, no folder made.
- edge 3 the line: fit -- `--repeat` first/then: 5/5 says 2 of 5, launches 2; 5/3 and 5/2 say 2 of 5, launch none (true: nothing is needed); 3/3, 2/5, 3/2 say nothing. One failed judge: 1 of 2, launches 1.
- edge 4 no version: fit -- refused with no folder made, also when no `new` run was measured (each launch would be unmeasured); the same command then resumes.
- siblings: fit -- `overlay` is called by `preflight` and `rules_of`, `drops` by `rules_of`, `build` by `fresh`.

class completeness: rules (put, remove, closure, role_from, body, model) x arm; runs not taken (none, part, all, over the cap) x repeat; launch row and gateway not rerun.

## Standing questions

Q1, Q2, Q3, Q4: fit. Q5 tests: fit_with_fixes (S1). Q6 duplication: none found (grep of `build|overlay|drops|rules_of|check_drift` calls under measure). Q7 quality: none found. Q8 fit. Q9 no ratchet row in the diff. Q10, Q11, Q12: fit. docs: EXAMS.md's `--resume` sentences match the code.

replacement texts: S1 re-read; not re-read: none. Run in the clone: `-k resume` 24 passed. That it kills mutants 1 and 2 is traced, not run (three mutant runs are the cap).

No CI run of 93dffbf2a came with the dispatch.

## Probe

mutate_once.py, clean clone, control `-k "resume or tree_per_arm or git"`: 28 passed.
1. `row_by_id(rows, ...)` -> `row_by_id(doc["arms"], ...)`, test_resume_says_what_it_would_launch_again: survived.
2. `carried` without `task`, test_resume_counts_the_runs_it_does_not_take: survived.
3. `rules_bundle` allowed again in `check_drift`, test_resume_says_what_it_would_launch_again: killed (1 failed, 5 passed).

## Trail

Read: the diff, the second verdict, the touched symbols of seeded.py and arm.py, the resume rows. Trials: scratchpad/exam-gaps-critic-3/trial (equal.py; test_trial.py, 13 cases; one first failed on my own setup, passed once corrected). Stand-ins only; the worktree is untouched.

## Patch (S1)

```diff
diff --git a/measure/tests/test_seeded.py b/measure/tests/test_seeded.py
index a1d424ece..40be02347 100644
--- a/measure/tests/test_seeded.py
+++ b/measure/tests/test_seeded.py
@@ -1915,6 +1915,8 @@ def test_resume_says_what_it_would_launch_again(world, monkeypatch, capsys, name
 @pytest.mark.parametrize("old", [0, 1])  # expected from: L-687VTL's class; a folder with one run of this step's harness is taken
 def test_resume_counts_the_runs_it_does_not_take(world, monkeypatch, capsys, old):
     root, cut = cut_run(world, monkeypatch, "resume part %d" % old)
+    lay(world[0], dict(world[1], arms=[dict(r, model="claude-opus-5-6") for r in world[1]["arms"]]), name="resume part %d" % old)
+    shutil.copytree(os.path.join(root, seeded.SETS_REL, "critic", "T1"), os.path.join(root, seeded.SETS_REL, "critic", "T2"))  # no carried run
     rows = seeded.read_jsonl(os.path.join(cut, "runs.jsonl"))
     kept = [r["run"] for r in runs_of(cut)][old:]
     for r in rows:
@@ -1922,6 +1924,7 @@ def test_resume_counts_the_runs_it_does_not_take(world, monkeypatch, capsys, old
             r["fingerprint"]["harness"] = "fixture 0"
     seeded.put_file(cut, "runs.jsonl", "".join(json.dumps(r) + "\n" for r in rows).encode())
     capsys.readouterr()
-    assert seeded.main(["run", "--set", "critic", "--root", root, "--arm", "new", "--resume", cut]) == 0
-    assert ("resume: critic/T1: 1 of 2 finished new run(s) not taken" in capsys.readouterr().out) == bool(old)
-    assert len({r["run"] for r in runs_of(folders(root)[-1])} - set(kept)) == old
+    assert seeded.main(["run", "--set", "critic", "--root", root, "--arm", "new", "--model", MODEL, "--resume", cut]) == 0  # the step's model, not the rows'
+    out = capsys.readouterr().out
+    assert ("resume: critic/T1: 1 of 2 finished new run(s) not taken" in out) == bool(old) and "resume: critic/T2" not in out
+    assert len({r["run"] for r in runs_of(folders(root)[-1]) if r["task"] == "critic/T1"} - set(kept)) == old
```
