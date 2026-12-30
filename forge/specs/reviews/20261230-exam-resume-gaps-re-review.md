# t-11675ZSB: re-review of w/t-11671ZSB (L-687VTL), a303ac7c3..c887b7b54

verdict: fit_with_fixes
blocking the merge: 0; to fix in this round, before the merge: 4 (R1 to R4), one patch below, `git apply` on c887b7b54

F2, F4 and F5 hold; F3 holds but for two sentences (R4). F1 and its page leave three gaps.

## Findings

R1. **A part of a task's carried runs is still launched again with no word** (`seeded.py::arm_rows`: `lost = [] if kept`). Runs: of two finished runs, one from another harness version, or one with a failed judge -> exit 0, launches `new, judge`, no line; a `--repeat 5` cut with five finished runs -> two launched again, no line (`reusable` stops at 3). The commit says "whatever changed". Patch: the line counts every run not taken. The cap of 3 stays; it is now said.

R2. **Changed rules pass `check_drift`** (it allows `rules_bundle` as "a task's own field"). `build` makes it from the arm's rule files and drop list, no task in it; 33 committed folders with `new` runs, none with two values. Run with the real `build`, the `new` row's `remove` changed: exit 0, all launched again, the line printed only as each launch starts. Re-pinning arms.yaml between cut and resume does this. Patch: `rules_of`, split out of `build`, compared before any launch.

R3. **A failed version command is reported as a changed harness** (`check_drift`). Run, `version_command` exit 1: "have another harness than this step ... without --resume every new run is launched", which sends the reader to pay for all runs again. Patch: its own refusal.

R4. **Untested halves and stale sentences.** Mutants 1 and 2 survived: no row resumes a mixed folder, none checks that a full take prints nothing. `child_env`'s docstring and arm.py's header still say "the parent's environment". Patch: `test_resume_counts_the_runs_it_does_not_take`, two table rows, two sentences.

## Edges

- edge 1 check_drift: fit_with_fixes -- R2, R3. Rightly taken by a run: unchanged; one matching run of two; an unchanged gateway; three arms; no finished `new` run. Rightly refused: a changed gateway (`endpoint`). Codex, read only: `codex_arm.py::version` uses neither cwd nor role. It stands after every other refusal and before `claim_dir`: no refused trial launched anything.
- edge 2 the resume line: fit_with_fixes -- R1. Not said on a full take; once per task (`arm_rows` runs once per task and arm); with two tasks, only for the changed one.
- edge 3 resumed_name: fit -- two readers, both through it; no file -> None; the four committed files read clean, chains too; CRLF passes; a BOM, a path or an empty file refuses and names the file. One odd file bars every resume of its set: free, and safer than paying twice.
- edge 4 environment: fit -- run: PATH and USERPROFILE stay on all three roads; `GIT_DIR` goes on all; `GIT_CONFIG_*` stays on the prepared road, goes on the exam's. No fingerprint field reads the environment names (`env_dropped` is outside it), so older runs compare equal.
- siblings: fit_with_fixes -- `prior_rows`, `judge_why`, `resume_why`, `resume_runs`, `judge_models` read earlier runs.jsonl; only the reuse road pays (R1, R2).

class completeness: what differs (harness, effort, rules, gateway, key, judge, version unknown, cap) x how much (none, part, all); launch row and export tree read, not run.

## Standing questions

Q1 fit_with_fixes (R1, R2). Q2 fit. Q3 fit. Q4 fit_with_fixes (R1 to R3). Q5 tests: fit_with_fixes (R4). Q6 duplication: none found (grep `GIT_COMMON_DIR`: one list). Q7 quality: none found, longest changed function 34 lines. Q8 fit. Q9 no ratchet row in the diff. Q10, Q11, Q12: fit. factory node: n/a, an exam tool. otherwise: version unknown -> R3.

replacement texts: R1 to R4 re-read; not re-read: none. Traced by runs: every case above, and `build` old against new on three arms (same parts, same git tree).

## Needed before the accept

No builder layer or CI run of c887b7b54 came with the dispatch. The patch was not put through the ratchets.

## Probe

mutate_once.py, clean clone at c887b7b54, control `-k resume`: 20 passed. Test for all: `test_resume_says_what_it_would_launch_again`.
1. `if any(fields):` (a mixed folder refused): survived.
2. `lost` without `kept or`: survived.
3. The unreadable-neighbour refusal off: killed (1 failed, 3 passed).

## Trail

Read: the diff, the first verdict, seeded.py and arm.py by symbol, codex_arm.py::version, the resume rows. Stand-ins only; the worktree is untouched.
With the patch: `-k "resume or tree_per_arm or build or bundle or snapshot or git"` plus the trials `112 passed` (the trial file imports the suite's rows, so many count twice); last run, patch re-applied to a clean clone, `-k "resume or git or tree_per_arm"`: `28 passed, 405 deselected`. That the new rows kill mutants 1 and 2 is traced, not run.

## Patch (R1 to R4)

```diff
diff --git a/measure/seeded/EXAMS.md b/measure/seeded/EXAMS.md
index 3b9f2bb7c..8c81619f4 100644
--- a/measure/seeded/EXAMS.md
+++ b/measure/seeded/EXAMS.md
@@ -110,7 +110,7 @@ When and why: run the single exam when forge/calibration.md calls for it (a role
 
 The protocol of the regular exam is Part B steps 3 to 5; the rules every run obeys:
 
-- **Command.** `python -B <task worktree>/measure/tools/seeded.py run --set <set> [--role <role>] [--model <id>] [--arm <id>]... [--repeat N] [--resume <result folder>] [--root D]` from a forge 2 tree. A set is a `sets` row of sets.yaml (the regular exam: `main`, 49 tasks of the six folders, listed in its `tasks` field; `positive`, 15 tasks; `all`, the 62 tasks of the exam of 02.12.2026, kept as its record) or one folder under `measure/seeded/forge/`; tasks: every task of the set; rules: the role's (W-257); `--role` defaults to the folder's name for a one-folder set, else it is required. A task id is `<folder>/<task>`. The model is `--model`, else the role's `bound` in `measure/seeded/forge/sets.yaml`, else the arms rows' model, a family of arms.yaml `launch.family_names` or an exact id, printed as `model: <exact id> (<source>)` or, for a family, `model: <exact id> (<source> <family>)`. A family is resolved once per step, after the free checks and before the first launch, by one short `judge_command` call, to the one id of it the harness reports (grammar `<vendor>-<family>-<version>`; an id of another grammar is refused). A probe error, no id of the family or several refuse the step with no result folder; a probe that exits on a `limit_exit` prints `cut by a limit before any launch:` and exits 3. Exact ids and `endpoints` models pass unprobed. The probe's files stay under copies_root: its `collected.json` holds its tokens and `harness_cost` but no `price`, so status.py's total does not count it. Each run is its own result folder. It builds the trees, launches through `measure/tools/arm.py`, judges and writes score rows. A step a limit cut (arms.yaml `limit_exit`: an exit or a list of them, a model's `endpoints` row's own key first) writes `cut.txt` in place of `finished.txt` and exits 3. `--resume <its folder>` reuses that folder's finished `new` runs, and the new folder's `resumed.txt` names the folder. It refuses a folder holding `finished.txt` or no `cut.txt`, one already resumed, one holding no `new` run, another model's or role's folder, one whose runs or judges (its own or those of any folder it resumed, by `resumed.txt`) ran on another id than the step's, one whose finished `new` runs all differ from the step in harness version, effort, launch row, export tree or gateway, any folder while a `resumed.txt` of its chain or set cannot be read, and a step that runs no `new` arm. A task none of whose finished `new` runs can be taken (another fingerprint, key or judge head, or a failed judge) is launched again with a `resume:` line.
+- **Command.** `python -B <task worktree>/measure/tools/seeded.py run --set <set> [--role <role>] [--model <id>] [--arm <id>]... [--repeat N] [--resume <result folder>] [--root D]` from a forge 2 tree. A set is a `sets` row of sets.yaml (the regular exam: `main`, 49 tasks of the six folders, listed in its `tasks` field; `positive`, 15 tasks; `all`, the 62 tasks of the exam of 02.12.2026, kept as its record) or one folder under `measure/seeded/forge/`; tasks: every task of the set; rules: the role's (W-257); `--role` defaults to the folder's name for a one-folder set, else it is required. A task id is `<folder>/<task>`. The model is `--model`, else the role's `bound` in `measure/seeded/forge/sets.yaml`, else the arms rows' model, a family of arms.yaml `launch.family_names` or an exact id, printed as `model: <exact id> (<source>)` or, for a family, `model: <exact id> (<source> <family>)`. A family is resolved once per step, after the free checks and before the first launch, by one short `judge_command` call, to the one id of it the harness reports (grammar `<vendor>-<family>-<version>`; an id of another grammar is refused). A probe error, no id of the family or several refuse the step with no result folder; a probe that exits on a `limit_exit` prints `cut by a limit before any launch:` and exits 3. Exact ids and `endpoints` models pass unprobed. The probe's files stay under copies_root: its `collected.json` holds its tokens and `harness_cost` but no `price`, so status.py's total does not count it. Each run is its own result folder. It builds the trees, launches through `measure/tools/arm.py`, judges and writes score rows. A step a limit cut (arms.yaml `limit_exit`: an exit or a list of them, a model's `endpoints` row's own key first) writes `cut.txt` in place of `finished.txt` and exits 3. `--resume <its folder>` reuses that folder's finished `new` runs, and the new folder's `resumed.txt` names the folder. It refuses a folder holding `finished.txt` or no `cut.txt`, one already resumed, one holding no `new` run, another model's or role's folder, one whose runs or judges (its own or those of any folder it resumed, by `resumed.txt`) ran on another id than the step's, one whose finished `new` runs all differ from the step in harness version, effort, launch row, export tree, rules or gateway, any folder while `version_command` gives no version, any folder while a `resumed.txt` of its chain or set cannot be read, and a step that runs no `new` arm. A task with finished `new` runs that are not taken (another fingerprint, key or judge head, a failed judge, or over the three reused a task) gets one `resume:` line with their count; what the step still needs of it is launched again.
 - **The positive set** (`--set positive`, L-107, W-298): the 15 tasks every participant solved in every run of both exams of 02.12.2026 with no false alarm on their intact passages. Run it when a new model or harness enters and after every third `main` exam; a miss there is an alarm, not a ranking.
 - **The Lead set** (`--set lead`): the Lead has no agent file, so an arm row's `role_from` (role -> path in that row's source; new `forge/COORDINATOR.md`, old `COORDINATOR.md`) builds `.claude/agents/lead.md`: front matter (no `model:`), then the file's bytes, or the row's `body` (bare). `role_from` wins over an agent file of the same role; an absent path or an empty file is refused.
 - **One effort (W-363, L-137).** Compared models run at one effort, read from arms.yaml `launch.effort` (flag `--effort`, in `command` and `judge_command`); `launch.effort_levels` lists the allowed levels (`claude --help` 2.1.341) and load refuses any other; reuse refuses a row at another effort, and the snapshot line prints the efforts of the table's runs (one line). The flag is the only source: shape_role drops a front-matter `effort:` line and arm.py::run_cmd removes CLAUDE_CODE_EFFORT_LEVEL and CLAUDE_EFFORT from the child env. The prepared road (`arm.py launch --prepared`) holds the same value: read from the same row at `prepare`, passed by the flag, kept in the fingerprint, both variables dropped (L-578PUV).
diff --git a/measure/tests/test_seeded.py b/measure/tests/test_seeded.py
index 3995a9559..a1d424ece 100644
--- a/measure/tests/test_seeded.py
+++ b/measure/tests/test_seeded.py
@@ -757,6 +757,7 @@ def test_append_after_a_missing_line_feed(tmp_path, before, rows):
 # t-2126: repetitions (W-200) and cleanup (W-203)
 def stubbed(world, monkeypatch, name):
     monkeypatch.setattr(seeded, "build", fake_build)
+    monkeypatch.setattr(seeded, "rules_of", lambda doc, row, role: ({}, (), row["id"] + row.get("body", "")))  # fake_build's rules
     monkeypatch.setattr(seeded, "call_arm", arm_in_process)
     monkeypatch.setattr(arm, "run_cmd", fake_cmd)
     return world[1], lay(world[0], world[1], name=name)
@@ -1893,16 +1894,34 @@ def test_a_dated_id_and_a_chain_of_two_judges(tmp_path):  # expected from: edges
 
 @pytest.mark.parametrize("name,word,code,said", [  # expected from: L-687VTL's class, no carried run is launched again with no word
     ("harness", None, 2, "have another harness than this step"), ("effort", None, 2, "have another effort than this step"),
-    ("key", None, 0, "resume: critic/T1: 2 finished new run(s) not taken"), ("other", b"\xff", 2, "names no result folder; restore it")])
+    ("rules", None, 2, "have another rules_bundle than this step"), ("version", None, 2, "gave no harness version"),
+    ("key", None, 0, "resume: critic/T1: 2 of 2 finished new run(s) not taken"), ("other", b"\xff", 2, "names no result folder; restore it")])
 def test_resume_says_what_it_would_launch_again(world, monkeypatch, capsys, name, word, code, said):
     root, cut = cut_run(world, monkeypatch, "resume drift " + name)
     launch = dict(world[1]["launch"], **({"effort": "high"} if name == "effort" else {}))
-    lay(world[0], dict(world[1], launch=launch), key=dict(KEY, canary=KEY["canary"] + "x") if name == "key" else KEY, name="resume drift " + name)
-    if name == "harness":
-        monkeypatch.setattr(arm, "run_cmd", lambda argv, cwd, env=None: (0, "fixture 2") if "-c" in argv else fake_cmd(argv, cwd))
+    arms = [dict(r, body="Other rules.") if (r["id"], name) == ("new", "rules") else r for r in world[1]["arms"]]
+    lay(world[0], dict(world[1], launch=launch, arms=arms), key=dict(KEY, canary=KEY["canary"] + "x") if name == "key" else KEY, name="resume drift " + name)
+    if name in ("harness", "version"):
+        found = (0, "fixture 2") if name == "harness" else (1, "")
+        monkeypatch.setattr(arm, "run_cmd", lambda argv, cwd, env=None: found if "-c" in argv else fake_cmd(argv, cwd))
     if word:
         shutil.copytree(cut, cut + "-7")
         seeded.put_file(cut + "-7", "resumed.txt", word)
     capsys.readouterr()
     assert seeded.main(["run", "--set", "critic", "--root", root, "--arm", "new", "--resume", cut]) == code
     assert said in capsys.readouterr().out
+
+
+@pytest.mark.parametrize("old", [0, 1])  # expected from: L-687VTL's class; a folder with one run of this step's harness is taken
+def test_resume_counts_the_runs_it_does_not_take(world, monkeypatch, capsys, old):
+    root, cut = cut_run(world, monkeypatch, "resume part %d" % old)
+    rows = seeded.read_jsonl(os.path.join(cut, "runs.jsonl"))
+    kept = [r["run"] for r in runs_of(cut)][old:]
+    for r in rows:
+        if r["arm"] == "new" and r["run"] not in kept:
+            r["fingerprint"]["harness"] = "fixture 0"
+    seeded.put_file(cut, "runs.jsonl", "".join(json.dumps(r) + "\n" for r in rows).encode())
+    capsys.readouterr()
+    assert seeded.main(["run", "--set", "critic", "--root", root, "--arm", "new", "--resume", cut]) == 0
+    assert ("resume: critic/T1: 1 of 2 finished new run(s) not taken" in capsys.readouterr().out) == bool(old)
+    assert len({r["run"] for r in runs_of(folders(root)[-1])} - set(kept)) == old
diff --git a/measure/tools/arm.py b/measure/tools/arm.py
index 03d57d951..e388e1aa4 100644
--- a/measure/tools/arm.py
+++ b/measure/tools/arm.py
@@ -17,7 +17,7 @@ unmeasured: <why>`). A key matching cost|usd|price is dropped before anything is
 Exit 0 a row printed (measured or not), 2 refused: spec or folder absent or malformed (the caller records `unmeasured`).
 A spec may also carry `env` (name -> template, `{env:NAME|default}` resolved here), `unset` (names stripped from the examinee's
 environment) and `endpoint` (a 64-hex digest of the checked gateway, in the fingerprint), all three or none; the key is never in
-a spec. run_cmd's env is None for the version and judge calls: the parent's environment (Savant gateway N2).
+a spec. run_cmd's env is None for the version and judge calls: the parent's environment less GIT_* (Savant gateway N2).
 arm.py collect --spec <launch.json> --out <dir>
   Reads <dir>/run.json and <dir>/raw.txt of a launch and writes ONE row to <dir>/collected.json (also the last stdout line):
   run, arm, mode, fingerprint, start, end, wall_s, status (from run.json), tokens (per model {in, out, cache_read, cache_write,
@@ -339,7 +339,7 @@ def endpoint_why(row):
 
 def child_env(spec):
     """(env, None) for the examinee's process, (None, None) without `env`, (None, why) when a value does not resolve or is not
-    local. The parent's environment less the `unset` names (case-insensitive) plus the resolved values."""
+    local. The parent's environment less GIT_* and the `unset` names (case-insensitive) plus the resolved values."""
     if "env" not in spec:
         return None, None
     values = {}
diff --git a/measure/tools/seeded.py b/measure/tools/seeded.py
index 43e5d64ca..caa8fb6e2 100644
--- a/measure/tools/seeded.py
+++ b/measure/tools/seeded.py
@@ -543,22 +543,27 @@ def drops(doc, row, role):
     return always(doc) + tuple(fill(p, role) for p in row["remove"])
 
 
-def build(doc, row, role, task_dir, dest):
-    """One throw-away arm tree; returns the fingerprint parts it fixes: tree (the export sha), task, rules_bundle (I1:
-    the overlay files and the drop list, L-125: another list is another tree under one export sha)."""
+def rules_of(doc, row, role):
+    """(the overlay files as they enter the tree, the drop list, rules_bundle: the digest of both, I1; L-125: another list is
+    another tree under one export sha). One value for every task of a step."""
     files, dropping = overlay(doc, row, role), drops(doc, row, role)
-    export(doc["export"], dest, dropping)
     role_path = fill(doc["host_paths"]["role"], role)
     if role_path in files:
         built = lead_role if role in row.get("role_from", {}) else None
         files[role_path] = built(files[role_path], row, role) if built else shape_role(files[role_path], row)
+    listed = ("\0drops", json.dumps(sorted(set(dropping))).encode("utf-8"))  # no path holds NUL: no file collides
+    return files, dropping, digest(sorted(files.items()) + [listed])
+
+
+def build(doc, row, role, task_dir, dest):
+    """One throw-away arm tree; returns the fingerprint parts it fixes: tree (the export sha), task, rules_bundle (rules_of)."""
+    files, dropping, rules = rules_of(doc, row, role)
+    export(doc["export"], dest, dropping)
     for rel, data in files.items():
         put_file(dest, rel, data)
     pairs = copy_task(task_dir, dest)
     snapshot(dest)
-    listed = ("\0drops", json.dumps(sorted(set(dropping))).encode("utf-8"))  # no path holds NUL: no file collides
-    return {"tree": doc["export"]["sha"], "rules_bundle": digest(sorted(files.items()) + [listed]),
-            "task": digest(pairs)}
+    return {"tree": doc["export"]["sha"], "rules_bundle": rules, "task": digest(pairs)}
 
 
 def inside_repo(path):
@@ -752,13 +757,17 @@ def resume_runs(root, name, value, doc, role, model, arms):
     return tuple(r["run"] for r in read_jsonl(os.path.join(folder, "runs.jsonl"))), os.path.basename(folder)
 
 
-def check_drift(ex, value, model):
-    """--resume: when no finished new run has this step's harness, effort, launch, tree and endpoint, all would be launched
-    again with no word: refused before any launch. A mixed folder (the harness updated mid-step) and a task's own fields are
-    arm_rows' line."""
-    spec = spec_for(ex, model, "resume", CANDIDATE, {"tree": ex.doc["export"]["sha"], "task": "", "rules_bundle": ""}, "command")
-    step = arm.fingerprint(spec, arm.harness_version(spec, ex.root))
-    fields = [arm.compare(r["fingerprint"], step, ("task", "rules_bundle")) for r in (ex.prior[0][rid] for rid in ex.resume)
+def check_drift(ex, value, row):
+    """--resume: when no finished new run has this step's harness, effort, launch, tree, rules and endpoint, all would be
+    launched again: refused before any launch. A mixed folder (the harness updated mid-step) and a task's own fields are
+    arm_rows' line. `row`: the step's new row."""
+    parts = {"tree": ex.doc["export"]["sha"], "task": "", "rules_bundle": rules_of(ex.doc, row, built_role(row, ex.role))[2]}
+    spec = spec_for(ex, row["model"], "resume", CANDIDATE, parts, "command")
+    harness = arm.harness_version(spec, ex.root)
+    if not harness:  # not a drift: every run would be unmeasured, and the folder spent
+        raise Refuse("--resume %r: launch.version_command gave no harness version, nothing was compared; run the same command again when it does" % value)
+    step = arm.fingerprint(spec, harness)
+    fields = [arm.compare(r["fingerprint"], step, ("task",)) for r in (ex.prior[0][rid] for rid in ex.resume)
               if r["arm"] == CANDIDATE and r["status"] == "measured"]
     if fields and None not in fields:
         raise Refuse("--resume %r: its finished new runs have another %s than this step: all would be launched again; without --resume every new run is launched"
@@ -1325,10 +1334,12 @@ def arm_rows(ex, task, row):
     probe = call_arm(spec_for(ex, row["model"], built[0], row["id"], built[2], "command", built_role(row, ex.role)), built[1],
                      side(ex, "probe", built[0]), dry=True)
     kept = reuse(ex, task, row, probe.get("fingerprint"))
-    lost = [] if kept or row["id"] != CANDIDATE else [r for r in (ex.prior[0][rid] for rid in ex.resume)
-                                                      if (r["arm"], r.get("task"), r["status"]) == (CANDIDATE, task, "measured")]
-    if lost:
-        print("resume: %s: %d finished new run(s) not taken (their fingerprint, key or judge head differs, or a judge failed): launched again" % (task, len(lost)))
+    carried = {r["run"] for r in (ex.prior[0][rid] for rid in ex.resume) if row["id"] == CANDIDATE
+               and (r["arm"], r.get("task"), r["status"]) == (CANDIDATE, task, "measured")}
+    lost = carried - {s["run"] for s in kept}
+    if lost:  # a part of them too: the missing repetition is launched again
+        print("resume: %s: %d of %d finished new run(s) not taken (their fingerprint, key or judge head differs, a judge failed, or over the %d reused a task): what the step still needs is launched again"
+              % (task, len(lost), len(carried), RUNS))
     return kept or run_once(ex, task, row, built)
 
 
@@ -1550,7 +1561,7 @@ def run(a):
     ex.limits = limit_exit(doc["launch"], model)
     ex.endpoint = endpoint_check(doc, model)  # a refusal here leaves no result folder
     if ex.resumed:
-        check_drift(ex, a.resume, model)
+        check_drift(ex, a.resume, row_by_id(rows, CANDIDATE))
     ex.out = claim_dir(os.path.join(a.root, RUNS_REL, name), ex.stamp[:8])  # claimed by creating it, after every refusal
     ex.repeat = a.repeat
     put_file(ex.out, "residual.txt", doc["launch"]["residual"].encode("utf-8") + b"\n")  # score reads it here (R1)
```
